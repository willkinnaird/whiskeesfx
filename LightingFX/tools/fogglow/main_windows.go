//go:build windows

// FogGlow: test tool for WhiskeesFX LightingFX. Puts a light-only helper with a volumetric light (WFX_FogGlow_Red /
// _White, from LightingFX/fogglow-src) on each box of the PAPI nearest the aircraft, coloured red or white from the
// aircraft's angle to that box, only in fog (visibility under 1 km) or cloud. Doesn't touch the sim's own PAPI.
//
//	FogGlow.exe EGKK            run, glows only in fog (under 1 km) or cloud
//	FogGlow.exe EGKK -always    glows whatever the weather (for looking at them)
//	FogGlow.exe EGKK -bench     frame rate: 30 s off, 30 s on, twice; glows forced on during "on"
//	FogGlow.exe EGKK -fps       frame rate only, nothing placed: the average over 60 s (to compare other builds)
//
// Everything it reads and decides goes to fogglow-log.txt beside the exe.
package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	recvException     = 1
	recvQuit          = 3
	recvEventFrame    = 7
	recvSimObject     = 8
	recvAssigned      = 12
	recvFacility      = 28
	recvFacilityEnd   = 29
	dtFloat64         = 4
	periodSecond      = 4
	unused            = 0xFFFFFFFF
	defPlane          = 1
	defFacility       = 10
	reqPlane          = 1
	reqFacility       = 2
	evFrame           = 1
	evBatteryOn       = 20
	evBeaconSet       = 21
	evStrobesSet      = 22
	evFreezeLatLon    = 23 // v9: the helpers are ground vehicles and the sim slowly drifts them: hold them still
	evFreezeAlt       = 24
	evFreezeAtt       = 25
	groupPriority     = 1               // SIMCONNECT_GROUP_PRIORITY_HIGHEST
	eventFlagGroupID  = 0x10            // SIMCONNECT_EVENT_FLAG_GROUPID_IS_PRIORITY
	fogVisM           = 1000.0          // v6: glows on in fog (visibility below this) or in cloud, as VisualFX's lights in weather
	fogHold           = 3 * time.Second // ...and stay on this long after, so the edge of a fog bank doesn't flicker
	maxGlows          = 8               // PAPI glows; never more objects than maxGlows+maxEdge (the sim crashed at ~45-60)
	maxEdge           = 12              // runway edge glows, the ones nearest the aircraft
	edgeSpacingM      = 60.0            // edge lights every 60 m (ICAO max), from each runway end
	edgeOutM          = 1.5             // edge lights stand just outside the runway width
	hysteresisDeg     = 0.02
	papiBoxLampHeight = 1.0 // m above the runway
)

type initPos struct {
	Lat, Lon, Alt, Pitch, Bank, Heading float64
	OnGround, Airspeed                  uint32
}

type vasi struct {
	Side                         string // PRIMARY_LEFT etc.
	Type                         int32
	BiasX, BiasZ, Spacing, Angle float32
}

type runway struct {
	Lat, Lon, Alt          float64
	Heading, Length, Width float32
	Number                 int32
	uid                    uint32
	Vasis                  []vasi
}

type box struct {
	Lat, Lon, AltM, Angle float64
	Land                  float64 // landing direction, deg true
	Red                   bool
	Edge                  bool   // a runway edge light: always white, no PAPI angle
	Title                 string // fixed title (diagnostic glows)
	obj                   uint32
	pending               bool
	cancel                bool // removed while its spawn was in flight: remove it as soon as it arrives
	req                   uint32
}

var logw io.Writer = os.Stdout

var diag bool // -diag: four test glows (WFX_FogGlow_DiagA-D) in a row before the PAPI, nothing else

var wet bool // -wet: wet-ground test, puddles and a damp patch on the runway ahead of the aircraft

var papiOnly bool // -papionly: no runway edge glows

// look (v8): which glow to place. "Fx" = the particle effects of v1-v7 (never drew); otherwise one of the model
// looks from tools/fog_beams.py: WFX_FogPapi_<look> on each PAPI box, WFX_FogEdge_<look> on edge lights.
var look = "Bands"

// fpsOnly (-fps): place nothing, just measure: 5 s to settle, then the average frame rate over 60 s. For comparing
// builds of other packages (airport lights, street lights) at the same spot.
var fpsOnly bool

func logf(f string, a ...any) {
	fmt.Fprintf(logw, time.Now().Format("15:04:05 ")+f+"\n", a...)
}

func findDLL() (*syscall.DLL, error) {
	exe, _ := os.Executable()
	for _, p := range []string{filepath.Join(filepath.Dir(exe), "SimConnect.dll"), `C:\MSFS 2024 SDK\SimConnect SDK\lib\SimConnect.dll`,
		`C:\MSFS 2024 SDK\WhiskeesFX\CameraFX\SimConnect.dll`, `C:\MSFS 2024 SDK\WhiskeesFX\App\SimConnect.dll`} {
		if d, err := syscall.LoadDLL(p); err == nil {
			logf("SimConnect.dll: %s", p)
			return d, nil
		}
	}
	return nil, fmt.Errorf("SimConnect.dll not found: put it beside FogGlow.exe")
}

// move: lat/lon moved d metres on bearing brg (degrees true).
func move(lat, lon, brg, d float64) (float64, float64) {
	r := 6371000.0
	b := brg * math.Pi / 180
	return lat + d*math.Cos(b)/r*180/math.Pi, lon + d*math.Sin(b)/(r*math.Cos(lat*math.Pi/180))*180/math.Pi
}

func dist(lat1, lon1, lat2, lon2 float64) float64 {
	dy := (lat2 - lat1) * 111195
	dx := (lon2 - lon1) * 111195 * math.Cos((lat1+lat2)/2*math.Pi/180)
	return math.Hypot(dx, dy)
}

// papiBoxes: the 4 boxes of one PAPI. Primary VASIs serve landings in the runway heading's direction, secondary
// the other way. BiasZ is measured from the runway CENTRE back towards the landing threshold (EGHQ 12: 1063.5 m
// from the centre of a 2737 m runway = 305 m in, a normal PAPI spot), BiasX out from the centreline to the inner
// box (left/right of the landing direction from the name). Boxes go outwards 9 m apart (the data's Spacing is the
// VASI bar spacing, ~91 m, not a PAPI's); the box nearest the runway is set highest (angle +0.5, +1/6, -1/6, -0.5).
func papiBoxes(r runway, v vasi) []box {
	land := float64(r.Heading)
	if strings.HasPrefix(v.Side, "SECONDARY") {
		land += 180
	}
	side := 90.0
	if strings.HasSuffix(v.Side, "LEFT") {
		side = -90
	}
	aLat, aLon := move(r.Lat, r.Lon, land+180, math.Abs(float64(v.BiasZ)))
	const sp = 9.0
	offs := []float64{0.5, 1.0 / 6, -1.0 / 6, -0.5}
	var out []box
	for k := 0; k < 4; k++ {
		la, lo := move(aLat, aLon, land+side, math.Abs(float64(v.BiasX))+float64(k)*sp)
		out = append(out, box{Lat: la, Lon: lo, AltM: r.Alt + papiBoxLampHeight, Angle: float64(v.Angle) + offs[k], Land: land})
	}
	return out
}

// edgeLights: both edges of a runway, a light every edgeSpacingM from one end to the other.
func edgeLights(r runway) []*box {
	var out []*box
	half := float64(r.Length) / 2
	h := float64(r.Heading)
	for _, side := range []float64{-90, 90} {
		for z := -half; z <= half+0.1; z += edgeSpacingM {
			la, lo := move(r.Lat, r.Lon, h, z)
			la, lo = move(la, lo, h+side, float64(r.Width)/2+edgeOutM)
			out = append(out, &box{Lat: la, Lon: lo, AltM: r.Alt + papiBoxLampHeight, Edge: true})
		}
	}
	return out
}

// ahead: true if the aircraft is on the approach side of the box (hasn't flown past it in the landing direction).
func ahead(b box, plat, plon float64) bool {
	n, e := (plat-b.Lat)*111195, (plon-b.Lon)*111195*math.Cos(b.Lat*math.Pi/180)
	h := b.Land * math.Pi / 180
	return n*math.Cos(h)+e*math.Sin(h) < 0
}

func main() {
	exe, _ := os.Executable()
	lf, err := os.Create(filepath.Join(filepath.Dir(exe), "fogglow-log.txt"))
	if err == nil {
		logw = io.MultiWriter(os.Stdout, lf)
		defer lf.Close()
	}
	args := os.Args[1:]

	icao, always, bench := "", false, false
	for _, a := range args {
		switch strings.ToLower(a) {
		case "-always":
			always = true
		case "-bench":
			bench = true
		case "-fps":
			bench, fpsOnly = true, true
		case "-wet":
			wet, always = true, true
		case "-diag":
			diag, always = true, true
		case "-papionly":
			papiOnly = true
		case "bands", "bandsbright", "beadsa", "beadsd", "fx":
			look = map[string]string{"bands": "Bands", "bandsbright": "BandsBright", "beadsa": "BeadsA", "beadsd": "BeadsD", "fx": "Fx"}[strings.ToLower(a)]
		default:
			icao = strings.ToUpper(a)
		}
	}
	if icao == "" {
		fmt.Print("Airport ICAO (e.g. EGKK): ")
		fmt.Scanln(&icao)
		icao = strings.ToUpper(strings.TrimSpace(icao))
	}
	logf("FogGlow v11: airport %s look %s always=%v bench=%v", icao, look, always, bench)
	if err := run(icao, always, bench); err != nil {
		logf("ERROR: %v", err)
	}
	fmt.Println("\nPress Enter to close.")
	fmt.Scanln()
}

func run(icao string, always, bench bool) error {
	dll, err := findDLL()
	if err != nil {
		return err
	}
	pr := map[string]*syscall.Proc{}
	for _, n := range []string{"SimConnect_Open", "SimConnect_Close", "SimConnect_GetNextDispatch", "SimConnect_AddToDataDefinition",
		"SimConnect_RequestDataOnSimObject", "SimConnect_AICreateSimulatedObject", "SimConnect_AIRemoveObject",
		"SimConnect_SubscribeToSystemEvent", "SimConnect_AddToFacilityDefinition", "SimConnect_RequestFacilityData",
		"SimConnect_SetDataOnSimObject", "SimConnect_MapClientEventToSimEvent", "SimConnect_TransmitClientEvent"} {
		if pr[n], err = dll.FindProc(n); err != nil {
			return fmt.Errorf("SimConnect.dll has no %s", n)
		}
	}
	call := func(n string, a ...uintptr) int32 { r, _, _ := pr[n].Call(a...); return int32(r) }
	cstr := func(s string) *byte { p, _ := syscall.BytePtrFromString(s); return p }
	var h uintptr
	name := cstr("WhiskeesFX FogGlow")
	if call("SimConnect_Open", uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0) < 0 {
		return fmt.Errorf("can't connect: is MSFS 2024 running with a flight loaded?")
	}
	defer call("SimConnect_Close", h)

	def := func(id uint32, v, u string) {
		vn, un := cstr(v), cstr(u)
		call("SimConnect_AddToDataDefinition", h, uintptr(id), uintptr(unsafe.Pointer(vn)), uintptr(unsafe.Pointer(un)), dtFloat64, 0, unused)
		runtime.KeepAlive(vn)
		runtime.KeepAlive(un)
	}
	def(defPlane, "PLANE LATITUDE", "degrees")
	def(defPlane, "PLANE LONGITUDE", "degrees")
	def(defPlane, "PLANE ALTITUDE", "meters")
	def(defPlane, "AMBIENT VISIBILITY", "meters")
	def(defPlane, "AMBIENT PRECIP STATE", "mask")
	def(defPlane, "PLANE ALT ABOVE GROUND", "meters")
	def(defPlane, "AMBIENT IN CLOUD", "bool")
	def(3, "LIGHT GYROLIGHT INTENSITY", "percent over 100")
	def(4, "LIGHT BEACON", "bool")
	def(4, "LIGHT STROBE", "bool")
	// The glow is a beacon-type light (lightdef Type:1): it only shows with the object's battery and beacon switch
	// on, as with the police light bar. Map the events used to switch them on.
	for id, e := range map[uint32]string{evBatteryOn: "MASTER_BATTERY_ON", evBeaconSet: "BEACON_LIGHTS_SET", evStrobesSet: "STROBES_SET",
		evFreezeLatLon: "FREEZE_LATITUDE_LONGITUDE_SET", evFreezeAlt: "FREEZE_ALTITUDE_SET", evFreezeAtt: "FREEZE_ATTITUDE_SET"} {
		p := cstr(e)
		call("SimConnect_MapClientEventToSimEvent", h, uintptr(id), uintptr(unsafe.Pointer(p)))
		runtime.KeepAlive(p)
	}
	call("SimConnect_RequestDataOnSimObject", h, reqPlane, defPlane, 0, periodSecond, 0, 0, 0, 0)
	ev := cstr("Frame")
	call("SimConnect_SubscribeToSystemEvent", h, evFrame, uintptr(unsafe.Pointer(ev)))
	runtime.KeepAlive(ev)

	fac := func(s string) {
		p := cstr(s)
		if call("SimConnect_AddToFacilityDefinition", h, defFacility, uintptr(unsafe.Pointer(p))) < 0 {
			logf("facility definition refused: %s", s)
		}
		runtime.KeepAlive(p)
	}
	fac("OPEN AIRPORT")
	for _, f := range []string{"LATITUDE", "LONGITUDE", "ALTITUDE"} {
		fac(f)
	}
	fac("OPEN RUNWAY")
	for _, f := range []string{"LATITUDE", "LONGITUDE", "ALTITUDE", "HEADING", "LENGTH", "WIDTH", "PRIMARY_NUMBER"} {
		fac(f)
	}
	sides := []string{"PRIMARY_LEFT", "PRIMARY_RIGHT", "SECONDARY_LEFT", "SECONDARY_RIGHT"}
	for _, sd := range sides {
		fac("OPEN " + sd + "_VASI")
		for _, f := range []string{"TYPE", "BIAS_X", "BIAS_Z", "SPACING", "ANGLE"} {
			fac(f)
		}
		fac("CLOSE " + sd + "_VASI")
	}
	fac("CLOSE RUNWAY")
	fac("CLOSE AIRPORT")
	ic, rg := cstr(icao), cstr("")
	call("SimConnect_RequestFacilityData", h, defFacility, reqFacility, uintptr(unsafe.Pointer(ic)), uintptr(unsafe.Pointer(rg)))
	runtime.KeepAlive(ic)
	runtime.KeepAlive(rg)

	var (
		rws                        []*runway
		byUID                      = map[uint32]*runway{}
		vasiN                      = map[uint32]int{}
		facDone                    bool
		boxes                      []*box
		edges                      []*box // every edge light of the airport; only the nearest maxEdge are lit
		lastEdgePick               time.Time
		plat, plon, palt, vis, agl float64
		precip, inCloud            float64
		lastFog                    time.Time
		havePlane                  bool
		frames                     float64
		frameN                     int
		lastLog                           = time.Now()
		nextReq                    uint32 = 100
		reqBox                            = map[uint32]*box{}
		start                             = time.Now()
		benchPhase                        = ""
		benchSum                          = map[string][]float64{}
	)
	spawn := func(b *box) {
		title := "WFX_FogEdge_" + look // runway edge light: a round glow
		if !b.Edge {
			title = "WFX_FogPapi_" + look // a PAPI box throws white and red beams back towards the approach
		}
		if look == "Fx" {
			title = map[bool]string{true: "WFX_FogGlow_White", false: "WFX_FogGlow_Beam"}[b.Edge]
		}
		if b.Title != "" {
			title = b.Title
		}
		ip := initPos{Lat: b.Lat, Lon: b.Lon, Alt: (b.AltM - papiBoxLampHeight) / 0.3048, Heading: b.Land, OnGround: 1}
		tp := cstr(title)
		nextReq++
		b.req, b.pending, b.cancel = nextReq, true, false
		reqBox[nextReq] = b
		call("SimConnect_AICreateSimulatedObject", h, uintptr(unsafe.Pointer(tp)), uintptr(unsafe.Pointer(&ip)), uintptr(nextReq))
		runtime.KeepAlive(tp)
		runtime.KeepAlive(&ip)
	}
	remove := func(b *box) {
		if b.pending {
			b.cancel = true
		}
		if b.obj != 0 {
			nextReq++
			call("SimConnect_AIRemoveObject", h, uintptr(b.obj), uintptr(nextReq))
			b.obj = 0
		}
	}
	clearAll := func() {
		for _, b := range boxes {
			remove(b)
		}
		for _, b := range edges {
			remove(b)
		}
	}
	defer clearAll()

	for {
		var p uintptr
		var size uint32
		for call("SimConnect_GetNextDispatch", h, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&size))) >= 0 && p != 0 {
			buf := unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&p))), size)
			u32 := func(o int) uint32 { return *(*uint32)(unsafe.Pointer(&buf[o])) }
			f32 := func(o int) float32 { return *(*float32)(unsafe.Pointer(&buf[o])) }
			f64 := func(o int) float64 { return *(*float64)(unsafe.Pointer(&buf[o])) }
			switch u32(8) {
			case recvQuit:
				logf("The sim closed.")
				return nil
			case recvException:
				if u32(12) != 20 { // 20: a light switch the helper doesn't have, every second: harmless
					logf("SimConnect exception %d (send %d, index %d)", u32(12), u32(16), u32(20))
				}
			case recvEventFrame:
				if size >= 28 {
					frames += float64(f32(24))
					frameN++
				}
			case recvSimObject:
				if size >= 40+56 {
					plat, plon, palt, vis, precip, agl, inCloud = f64(40), f64(48), f64(56), f64(64), f64(72), f64(80), f64(88)
					havePlane = true
				}
			case recvAssigned:
				if b := reqBox[u32(12)]; b != nil {
					b.obj, b.pending = u32(16), false
					if b.cancel {
						b.cancel = false
						remove(b)
						break
					}
					on := 1.0
					call("SimConnect_SetDataOnSimObject", h, 3, uintptr(b.obj), 0, 0, 8, uintptr(unsafe.Pointer(&on)))
				}
			case recvFacility:
				// SIMCONNECT_RECV_FACILITY_DATA is packed: 12 header, user/unique/parent ids, type, bool, index, size,
				// then the data. Find the data by its length (airport 24, runway 40, VASI 20 bytes).
				uid, parent := u32(16), u32(20)
				off := -1
				for _, o := range []int{37, 40} {
					if n := int(size) - o; n == 24 || n == 40 || n == 20 {
						off = o
					}
				}
				switch {
				case off < 0:
					logf("facility record of %d bytes (type %d) not understood", size, u32(24))
				case int(size)-off == 24:
					logf("airport %.6f %.6f %.1f m", f64(off), f64(off+8), f64(off+16))
				case int(size)-off == 40:
					r := &runway{Lat: f64(off), Lon: f64(off + 8), Alt: f64(off + 16), Heading: f32(off + 24), Length: f32(off + 28),
						Width: f32(off + 32), Number: int32(u32(off + 36)), uid: uid}
					rws = append(rws, r)
					byUID[uid] = r
					logf("runway %02d: centre %.6f %.6f alt %.1f m hdg %.1f len %.0f wid %.0f", r.Number, r.Lat, r.Lon, r.Alt, r.Heading, r.Length, r.Width)
				case int(size)-off == 20:
					r := byUID[parent]
					if r == nil && len(rws) > 0 {
						r = rws[len(rws)-1]
					}
					if r == nil {
						break
					}
					v := vasi{Side: sides[vasiN[r.uid]%4], Type: int32(u32(off)), BiasX: f32(off + 4), BiasZ: f32(off + 8), Spacing: f32(off + 12), Angle: f32(off + 16)}
					vasiN[r.uid]++
					r.Vasis = append(r.Vasis, v)
					logf("  runway %02d %s VASI: type %d biasX %.1f biasZ %.1f spacing %.1f angle %.2f", r.Number, v.Side, v.Type, v.BiasX, v.BiasZ, v.Spacing, v.Angle)
				}
			case recvFacilityEnd:
				facDone = true
				logf("facility data done: %d runways", len(rws))
			}
		}

		// choose the PAPI nearest the aircraft, once both are known
		if facDone && havePlane && boxes == nil {
			best, bd := []box(nil), math.Inf(1)
			for _, r := range rws {
				for _, v := range r.Vasis {
					if v.Type == 0 || v.Angle <= 0 || v.Angle > 10 {
						continue // no PAPI at this spot (type 0 = none)
					}
					bs := papiBoxes(*r, v)
					d := dist(plat, plon, bs[0].Lat, bs[0].Lon)
					if !ahead(bs[0], plat, plon) {
						d += 1e6 // already past it: only if nothing else
					}
					if d < bd {
						best, bd = bs, d
						logf("candidate runway %02d %s %.0f m away", r.Number, v.Side, d)
					}
				}
			}
			if best == nil {
				return fmt.Errorf("%s has no PAPI/VASI in the sim's data", icao)
			}
			for _, r := range rws {
				if !papiOnly && !diag && !wet {
					edges = append(edges, edgeLights(*r)...)
				}
			}
			logf("%d runway edge lights known; lighting the nearest %d", len(edges), maxEdge)
			boxes = []*box{}
			if wet {
				// along the landing direction of the PAPI's runway, measured from the aircraft: [ahead m, right m]
				land := best[0].Land
				for i, pl := range [][3]float64{{45, 0, 1}, {20, -5, 0}, {30, 6, 0}, {55, -8, 0}, {70, 4, 0}, {90, -3, 0}} {
					la, lo := move(plat, plon, land, pl[0])
					la, lo = move(la, lo, land+90, pl[1])
					t := "WFX_WetPuddle"
					if pl[2] == 1 {
						t = "WFX_WetSheen"
					}
					edges = append(edges, &box{Lat: la, Lon: lo, AltM: best[0].AltM, Edge: true, Title: t, Land: land})
					logf("wet %d: %s %.0f m ahead, %.0f m right", i, t, pl[0], pl[1])
				}
				best = nil
			}
			if diag {
				// A-D in a row 30 m apart, from 40 m before the PAPI's inner box towards the threshold, 5 m nearer the runway
				in := best[3]
				for i, t := range []string{"DiagA", "DiagB", "DiagC", "DiagD"} {
					la, lo := move(in.Lat, in.Lon, in.Land+180, 40+30*float64(i))
					b := &box{Lat: la, Lon: lo, AltM: in.AltM, Edge: true, Title: "WFX_FogGlow_" + t}
					edges = append(edges, b)
					logf("diag %s at %.6f %.6f", t, la, lo)
				}
				best = nil
			}
			for i := range best {
				if len(boxes) >= maxGlows {
					break
				}
				b := best[i]
				boxes = append(boxes, &b)
				logf("box %d at %.6f %.6f alt %.1f m, set at %.2f deg", i, b.Lat, b.Lon, b.AltM, b.Angle)
			}
		}

		// once a second: decide on/off and colours, log frame rate
		if boxes != nil && time.Since(lastLog) >= time.Second {
			for _, b := range append(append([]*box{}, boxes...), edges...) { // keep every glow's battery and beacon on
				if b.obj == 0 || b.pending {
					continue
				}
				call("SimConnect_TransmitClientEvent", h, uintptr(b.obj), evBatteryOn, 0, groupPriority, eventFlagGroupID)
				call("SimConnect_TransmitClientEvent", h, uintptr(b.obj), evBeaconSet, 1, groupPriority, eventFlagGroupID)
				call("SimConnect_TransmitClientEvent", h, uintptr(b.obj), evStrobesSet, 1, groupPriority, eventFlagGroupID)
				for _, e := range []uintptr{evFreezeLatLon, evFreezeAlt, evFreezeAtt} {
					call("SimConnect_TransmitClientEvent", h, uintptr(b.obj), e, 1, groupPriority, eventFlagGroupID)
				}
				onoff := [2]float64{1, 1}
				call("SimConnect_SetDataOnSimObject", h, 4, uintptr(b.obj), 0, 0, 16, uintptr(unsafe.Pointer(&onoff)))
				on := 1.0
				call("SimConnect_SetDataOnSimObject", h, 3, uintptr(b.obj), 0, 0, 8, uintptr(unsafe.Pointer(&on)))
			}
			if inCloud > 0 || (vis > 0 && vis < fogVisM) { // rain alone doesn't light up the air
				lastFog = time.Now()
			}
			lowVis := !lastFog.IsZero() && time.Since(lastFog) < fogHold
			want := always || lowVis
			if bench {
				t := time.Since(start).Seconds()
				switch {
				case t < 5:
					benchPhase = "settle"
					want = false
				case fpsOnly && t < 65:
					benchPhase = "off"
					want = false
				case fpsOnly:
					clearAll()
					s, n := 0.0, 0
					for _, v := range benchSum["off"] {
						s, n = s+v, n+1
					}
					if n > 0 {
						logf("FPS: %.1f average over %d s", s/float64(n), n)
						fpsResult(icao, os.Getenv("WFX_LABEL"), s/float64(n), n)
					}
					return nil
				case t < 35, t >= 65 && t < 95:
					benchPhase = "off"
					want = false
				case t < 65, t >= 95 && t < 125:
					benchPhase = "on"
					want = true
				default:
					clearAll()
					for _, ph := range []string{"off", "on"} {
						s, n := 0.0, 0
						for _, v := range benchSum[ph] {
							s += v
							n++
						}
						if n > 0 {
							logf("BENCH %s: %.1f fps average over %d s", ph, s/float64(n), n)
							fpsResult(icao, "fog glow "+look+" "+ph, s/float64(n), n)
						}
					}
					return nil
				}
			}
			for i, b := range boxes {
				d := dist(plat, plon, b.Lat, b.Lon)
				elev := math.Atan2(palt-b.AltM, d) * 180 / math.Pi
				red := b.Red
				if elev < b.Angle-hysteresisDeg {
					red = true
				} else if elev > b.Angle+hysteresisDeg {
					red = false
				}
				if !want {
					remove(b)
					continue
				}
				if b.pending {
					continue
				}
				if b.obj == 0 { // v7: the beam shows both colours, so a box no longer changes when you cross its angle
					b.Red = red
					spawn(b)
					logf("box %d: %s (you're at %.2f deg, box set at %.2f, %.0f m)", i, map[bool]string{true: "red", false: "white"}[red], elev, b.Angle, d)
				}
			}
			// edge lights: every 2 s, light the maxEdge nearest the aircraft and drop the rest
			if len(edges) > 0 && (time.Since(lastEdgePick) >= 2*time.Second || !want) {
				lastEdgePick = time.Now()
				type cand struct {
					b *box
					d float64
				}
				cs := make([]cand, len(edges))
				for i, e := range edges {
					cs[i] = cand{e, dist(plat, plon, e.Lat, e.Lon)}
				}
				sort.Slice(cs, func(i, j int) bool { return cs[i].d < cs[j].d })
				for i, c := range cs {
					if want && i < maxEdge {
						if c.b.obj == 0 && !c.b.pending {
							spawn(c.b)
						}
					} else if c.b.obj != 0 {
						remove(c.b)
					}
				}
			}
			fps := 0.0
			if frameN > 0 {
				fps = frames / float64(frameN)
			}
			if benchPhase == "off" || benchPhase == "on" {
				benchSum[benchPhase] = append(benchSum[benchPhase], fps)
			}
			lit, litEdge := 0, 0
			for _, b := range boxes {
				if b.obj != 0 {
					lit++
				}
			}
			for _, b := range edges {
				if b.obj != 0 {
					litEdge++
				}
			}
			logf("fps %.1f | glows %d PAPI + %d edge | visibility %.0f m precip %d in cloud %.0f fog %v | %.0f m AGL %s", fps, lit, litEdge, vis, int(precip), inCloud, !lastFog.IsZero() && time.Since(lastFog) < fogHold, agl, benchPhase)
			frames, frameN = 0, 0
			lastLog = time.Now()
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// fpsResult keeps a frame-rate result in C:\WFXBuild\fps-results.txt (beside this exe's folder).
func fpsResult(icao, label string, fps float64, n int) {
	exe, _ := os.Executable()
	if f, err := os.OpenFile(filepath.Join(filepath.Dir(exe), "..", "fps-results.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintf(f, "%s  %s  %-40s  %.1f fps (%d s)\r\n", time.Now().Format("2006-01-02 15:04"), icao, label, fps, n)
		f.Close()
	}
}
