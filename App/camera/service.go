// Package camera is CameraFX: cockpit motion (runway bumps, braking lurch, touchdown thump) and head tracking.
//
// It reads a few values from MSFS through SimConnect and hands the sim a small head movement through its head-tracking
// input (FreeTrack shared memory, the way opentrack does it). Nothing runs until it's switched on: no thread, no key,
// no connection to the sim. Switching it off hands the camera back and stops everything.
package camera

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"
)

// Log is where messages go (the app's log).
var Log = func(warn bool, text string) {}

func logf(f string, a ...any) { Log(false, fmt.Sprintf(f, a...)) }

const oldApp = "127.0.0.1:47820" // the old separate CameraFX.exe listens here

type errMissing string

func (e errMissing) Error() string { return string(e) + " wasn't found on this PC" }

// TrackingStatus: can MSFS take camera movement?
type TrackingStatus struct {
	Level   string `json:"level"` // ok, warn, error
	Message string `json:"message"`
	Path    string `json:"path"`
	CanFix  bool   `json:"canFix"` // UseHook would put it right
}

type Service struct {
	life sync.Mutex // one start or stop at a time
	mu   sync.Mutex
	stop chan struct{}
	wg   *sync.WaitGroup // the loops of this run

	settings  Settings
	setup     *setup  // what's installed, looked up every few seconds
	profWheel float64 // nose-to-main distance of the aircraft's profile, 0 = unknown
	startErr  string

	tel       Telemetry
	lastData  time.Time
	connected bool
	simErr    string
	pose      Pose
	engine    *Engine

	head        HeadPose
	lastHead    time.Time
	headErr     string
	hotkeyErr   string
	joyBinding  string
	mixer       HeadMixer
	headDirect  bool
	tobiiOK     bool
	tobiiStatus string
	recenterReq bool
}

func New() *Service {
	return &Service{settings: LoadSettings(), engine: NewEngine(time.Now().UnixNano())}
}

func stopped(stop chan struct{}) bool {
	select {
	case <-stop:
		return true
	default:
		return false
	}
}

func wait(stop chan struct{}, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-stop:
	case <-t.C:
	}
}

// Begin starts CameraFX if it was left switched on.
func (a *Service) Begin() {
	a.mu.Lock()
	on := a.settings.On
	a.mu.Unlock()
	if on {
		if err := a.start(); err != nil {
			Log(true, "CameraFX: "+err.Error())
		}
	}
}

// SetOn switches CameraFX on or off, and remembers it.
func (a *Service) SetOn(on bool) error {
	var err error
	if on {
		err = a.start()
	} else {
		a.End()
	}
	a.mu.Lock()
	a.settings.On = on && err == nil
	s := a.settings
	a.mu.Unlock()
	if e := SaveSettings(s); err == nil {
		err = e
	}
	return err
}

func (a *Service) start() error {
	a.life.Lock()
	defer a.life.Unlock()
	if a.stop != nil {
		return nil
	}
	fail := func(err error) error {
		a.mu.Lock()
		a.startErr = err.Error()
		a.mu.Unlock()
		return err
	}
	if c, err := net.DialTimeout("tcp", oldApp, 300*time.Millisecond); err == nil {
		c.Close()
		return fail(fmt.Errorf("the old CameraFX program is still running. Close it first, or both will move the camera."))
	}
	out, err := openOutput()
	if err != nil {
		return fail(fmt.Errorf("couldn't open the head-tracking link: %w", err))
	}
	stop := make(chan struct{})
	wg := &sync.WaitGroup{}
	a.stop, a.wg = stop, wg
	a.mu.Lock()
	a.startErr, a.simErr, a.headErr, a.hotkeyErr, a.joyBinding = "", "", "", "", ""
	a.engine, a.mixer = NewEngine(time.Now().UnixNano()), HeadMixer{}
	a.mu.Unlock()
	wg.Add(1)
	go func() { defer wg.Done(); a.effectLoop(out, stop) }()
	for _, loop := range a.inputLoops() {
		wg.Add(1)
		go func() { defer wg.Done(); loop(stop) }()
	}
	logf("CameraFX is on")
	return nil
}

// End stops every loop and hands the camera back. It doesn't change the setting.
func (a *Service) End() {
	a.life.Lock()
	defer a.life.Unlock()
	if a.stop == nil {
		return
	}
	close(a.stop)
	done, wg := make(chan struct{}), a.wg
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(4 * time.Second): // a driver isn't answering: never hold the app up for it
		Log(true, "CameraFX: one of its parts was slow to stop")
	}
	a.stop = nil
	a.mu.Lock()
	a.connected, a.tel, a.pose, a.lastHead, a.tobiiOK = false, Telemetry{}, Pose{}, time.Time{}, false
	a.mu.Unlock()
	logf("CameraFX is off")
}

type output interface {
	Write(Pose)
	Close()
}

const freshFor = 250 * time.Millisecond

func (a *Service) wheelbase() float64 {
	if a.settings.WheelbaseAuto && a.profWheel > 0.5 {
		return a.profWheel
	}
	return a.settings.Wheelbase
}

func (a *Service) effectLoop(out output, stop chan struct{}) {
	defer out.Close()
	tick := time.NewTicker(time.Second / 90)
	defer tick.Stop()
	last := time.Now()
	for {
		var now time.Time
		select {
		case <-stop:
			return
		case now = <-tick.C:
		}
		dt := now.Sub(last).Seconds()
		last = now
		a.mu.Lock()
		s := a.settings
		s.Wheelbase = a.wheelbase()
		fresh := a.connected && time.Since(a.lastData) < freshFor
		p := a.engine.Update(a.tel, fresh, dt, s)
		headLive := time.Since(a.lastHead) < 500*time.Millisecond
		rg, mg := s.HeadRotGain, s.HeadMovGain
		if a.headDirect { // a directly connected Tobii is already scaled by the Tobii settings
			rg, mg = 1, 1
		}
		hp := a.mixer.Update(a.head.toFreeTrack(rg, mg), headLive, s.HeadEnabled, dt)
		a.pose = p
		a.mu.Unlock()
		out.Write(addPose(p, hp))
	}
}

type setup struct {
	at    time.Time
	track TrackingStatus
	files []File
}

// FixTracking points MSFS at the head-tracking DLL that was found.
func (a *Service) FixTracking() error {
	err := UseHook()
	a.mu.Lock()
	a.setup = nil
	a.mu.Unlock()
	return err
}

// State is what the page shows.
func (a *Service) State() map[string]any {
	a.mu.Lock()
	set := a.setup
	a.mu.Unlock()
	if set == nil || time.Since(set.at) > 5*time.Second {
		set = &setup{time.Now(), CheckTracking(), Files()}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.setup = set
	return map[string]any{
		"settings": a.settings, "on": a.settings.On, "startErr": a.startErr,
		"connected": a.connected, "fresh": a.connected && time.Since(a.lastData) < freshFor, "simErr": a.simErr,
		"telemetry": a.tel, "surface": a.engine.Surface, "active": a.engine.Active,
		"tracking": set.track, "files": set.files, "folder": Folder(), "wheelbase": a.wheelbase(), "profWheel": a.profWheel,
		"headLive": time.Since(a.lastHead) < 500*time.Millisecond, "headDirect": a.headDirect, "headErr": a.headErr,
		"hotkeyErr": a.hotkeyErr, "joyBinding": a.joyBinding, "tobiiOK": a.tobiiOK, "tobiiStatus": a.tobiiStatus,
	}
}

// Patch changes the settings named in raw (JSON) and leaves the rest.
func (a *Service) Patch(raw []byte) error {
	a.mu.Lock()
	s := a.settings
	if err := json.Unmarshal(raw, &s); err != nil {
		a.mu.Unlock()
		return err
	}
	s.On, s.JoyDevice, s.JoyButton = a.settings.On, a.settings.JoyDevice, a.settings.JoyButton // these have their own buttons
	s.JoyRecDevice, s.JoyRecButton = a.settings.JoyRecDevice, a.settings.JoyRecButton
	s.sanitize()
	a.settings = s
	a.mu.Unlock()
	return SaveSettings(s)
}

// Reset puts one page back to its defaults: "motion" or "head". Keys and buttons stay as they are.
func (a *Service) Reset(part string) error {
	a.mu.Lock()
	d, s := DefaultSettings(), a.settings
	n := s
	if part == "head" {
		n = d
		n.Enabled, n.OnlyInCockpit, n.InvertPitch, n.Master, n.GroundBob, n.Rumble, n.Bumps = s.Enabled, s.OnlyInCockpit, s.InvertPitch, s.Master, s.GroundBob, s.Rumble, s.Bumps
		n.TouchdownThump, n.BrakeLurch, n.AccelPush, n.SpeedbrakeLurch, n.SpeedbrakeBuffet = s.TouchdownThump, s.BrakeLurch, s.AccelPush, s.SpeedbrakeLurch, s.SpeedbrakeBuffet
		n.Wheelbase, n.WheelbaseAuto, n.HeadEnabled, n.HeadPort = s.Wheelbase, s.WheelbaseAuto, s.HeadEnabled, s.HeadPort
		n.HeadHotkey, n.RecenterHotkey, n.JoyDevice, n.JoyButton, n.JoyRecDevice, n.JoyRecButton = s.HeadHotkey, s.RecenterHotkey, s.JoyDevice, s.JoyButton, s.JoyRecDevice, s.JoyRecButton
		n.On = s.On
	} else {
		n.OnlyInCockpit, n.InvertPitch, n.Master, n.GroundBob, n.Rumble, n.Bumps = d.OnlyInCockpit, d.InvertPitch, d.Master, d.GroundBob, d.Rumble, d.Bumps
		n.TouchdownThump, n.BrakeLurch, n.AccelPush, n.SpeedbrakeLurch, n.SpeedbrakeBuffet = d.TouchdownThump, d.BrakeLurch, d.AccelPush, d.SpeedbrakeLurch, d.SpeedbrakeBuffet
		n.Wheelbase, n.WheelbaseAuto = d.Wheelbase, d.WheelbaseAuto
	}
	a.settings = n
	a.mu.Unlock()
	return SaveSettings(n)
}

// SetAircraft tells the bumps how far apart the aircraft's wheels are (from its profile; 0 = not known).
func (a *Service) SetAircraft(wheelbase float64) {
	a.mu.Lock()
	a.profWheel = wheelbase
	a.mu.Unlock()
}

func (a *Service) Test(kind string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.settings.On {
		return fmt.Errorf("turn CameraFX on first")
	}
	if kind == "lurch" {
		a.engine.TestLurch()
	} else {
		a.engine.TestBump()
	}
	return nil
}

func (a *Service) Recenter() {
	a.mu.Lock()
	a.recenterReq = true
	a.mu.Unlock()
}

func (a *Service) ToggleHead() {
	a.mu.Lock()
	a.settings.HeadEnabled = !a.settings.HeadEnabled
	s := a.settings
	a.mu.Unlock()
	logf("Head tracking %s", map[bool]string{true: "on", false: "off"}[s.HeadEnabled])
	SaveSettings(s)
}

// Bind waits for the next joystick button and gives it a job: "toggle" or "recenter". clear takes the button off it.
func (a *Service) Bind(target string, clear bool) error {
	a.mu.Lock()
	if !clear {
		on := a.settings.On
		if on {
			a.joyBinding = target
		}
		a.mu.Unlock()
		if !on {
			return fmt.Errorf("turn CameraFX on first")
		}
		return nil
	}
	if target == "recenter" {
		a.settings.JoyRecDevice, a.settings.JoyRecButton = -1, -1
	} else {
		a.settings.JoyDevice, a.settings.JoyButton = -1, -1
	}
	s := a.settings
	a.mu.Unlock()
	return SaveSettings(s)
}
