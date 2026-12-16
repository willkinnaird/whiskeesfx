//go:build windows

// PoliceTest: LightingFX test tool. Lists every ground vehicle the sim has, picks an emergency vehicle
// (police first, then fire / ambulance / rescue) and parks it on the ground ahead of the user aircraft with its
// engine running, so its rotating beacons (LIGHT_ASOBO_vehicle_gyrolight_*.fx) light up.
//
// The vehicle exists only while this window is open (SimConnect removes a client's objects when it closes).
//
//	PoliceTest.exe                 list, then spawn the best emergency vehicle 250 m ahead
//	PoliceTest.exe "<title>"       spawn that exact title
//	PoliceTest.exe "<title>" 600   ... 600 m ahead
//	PoliceTest.exe "<a>+<b>" 40    spawn several titles at exactly the same spot (a car plus our light bar)
package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	recvException    = 1
	recvQuit         = 3
	recvSimObject    = 8
	recvAssigned     = 12
	recvEnumSimObj   = 38
	typeGround       = 5
	dataFloat64      = 4
	periodOnce       = 1
	unused           = 0xFFFFFFFF
	reqUser          = 1
	reqEnum          = 2
	reqCreate        = 3
	defUser          = 1
	defLights        = 2
	evEngineStart    = 1
	evStrobesOn      = 2
	evStrobesSet     = 3
	evBeaconSet      = 4
	evBatteryOn      = 5
	defOnOff         = 3
	groupPriority    = 1 // SIMCONNECT_GROUP_PRIORITY_HIGHEST
	eventFlagGroupID = 0x10
)

var procs = map[string]*syscall.Proc{}

func call(name string, a ...uintptr) int32 {
	r, _, _ := procs[name].Call(a...)
	return int32(r)
}

func cstr(s string) *byte { b, _ := syscall.BytePtrFromString(s); return b }

type initPos struct {
	Lat, Lon, Alt, Pitch, Bank, Heading float64
	OnGround, Airspeed                  uint32
}

var log *os.File

func logf(f string, a ...any) {
	s := fmt.Sprintf(f, a...)
	fmt.Println(s)
	if log != nil {
		fmt.Fprintln(log, time.Now().Format("15:04:05"), s)
	}
}

func main() {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	log, _ = os.Create(filepath.Join(dir, "PoliceTest-log.txt"))
	defer func() {
		fmt.Println("\nPress Enter to close (the vehicle disappears when this window closes).")
		bufio.NewReader(os.Stdin).ReadString('\n')
	}()

	var dll *syscall.DLL
	var err error
	for _, p := range []string{filepath.Join(dir, "SimConnect.dll"), `C:\MSFS 2024 SDK\SimConnect SDK\lib\SimConnect.dll`} {
		if dll, err = syscall.LoadDLL(p); err == nil {
			break
		}
	}
	if err != nil {
		logf("Can't load SimConnect.dll: %v", err)
		return
	}
	for _, n := range []string{"SimConnect_Open", "SimConnect_Close", "SimConnect_GetNextDispatch",
		"SimConnect_AddToDataDefinition", "SimConnect_RequestDataOnSimObject", "SimConnect_SetDataOnSimObject",
		"SimConnect_EnumerateSimObjectsAndLiveries", "SimConnect_AICreateSimulatedObject",
		"SimConnect_MapClientEventToSimEvent", "SimConnect_TransmitClientEvent"} {
		if procs[n], err = dll.FindProc(n); err != nil {
			logf("SimConnect.dll has no %s", n)
			return
		}
	}

	var h uintptr
	name := cstr("WhiskeesFX PoliceTest")
	if call("SimConnect_Open", uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0) < 0 {
		logf("Can't connect - is MSFS 2024 running and loaded into a flight?")
		return
	}
	runtime.KeepAlive(name)
	defer call("SimConnect_Close", h)

	addDef := func(def uint32, v, u string) {
		vn, un := cstr(v), cstr(u)
		call("SimConnect_AddToDataDefinition", h, uintptr(def), uintptr(unsafe.Pointer(vn)), uintptr(unsafe.Pointer(un)), dataFloat64, 0, unused)
		runtime.KeepAlive(vn)
		runtime.KeepAlive(un)
	}
	addDef(defUser, "PLANE LATITUDE", "degrees")
	addDef(defUser, "PLANE LONGITUDE", "degrees")
	addDef(defUser, "PLANE HEADING DEGREES TRUE", "degrees")
	addDef(defUser, "GROUND ALTITUDE", "feet")
	addDef(defLights, "LIGHT GYROLIGHT INTENSITY", "percent over 100")
	addDef(defLights, "LIGHT HEADLIGHT INTENSITY", "percent over 100")
	addDef(defLights, "LIGHT BACKLIGHT INTENSITY", "percent over 100")
	addDef(defOnOff, "LIGHT STROBE", "bool")
	addDef(defOnOff, "LIGHT BEACON", "bool")
	for id, ev := range map[uint32]string{evEngineStart: "ENGINE_AUTO_START", evStrobesOn: "STROBES_ON", evStrobesSet: "STROBES_SET", evBeaconSet: "BEACON_LIGHTS_SET", evBatteryOn: "MASTER_BATTERY_ON"} {
		e := cstr(ev)
		call("SimConnect_MapClientEventToSimEvent", h, uintptr(id), uintptr(unsafe.Pointer(e)))
		runtime.KeepAlive(e)
	}

	call("SimConnect_RequestDataOnSimObject", h, reqUser, defUser, 0, periodOnce, 0, 0, 0, 0)
	call("SimConnect_EnumerateSimObjectsAndLiveries", h, reqEnum, typeGround)

	titles := map[string]bool{}
	seenExc := map[string]bool{}
	var user [4]float64
	haveUser, enumDone := false, false
	var objs []uint32
	var created time.Time
	wantTitle := ""
	if len(os.Args) > 1 {
		wantTitle = os.Args[1]
	}
	dist := 250.0
	if len(os.Args) > 2 {
		if d, e := strconv.ParseFloat(os.Args[2], 64); e == nil {
			dist = d
		}
	}
	spawned := false
	enumStart := time.Now()
	lastLights := time.Time{}

	for {
		var p uintptr
		var size uint32
		for call("SimConnect_GetNextDispatch", h, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&size))) >= 0 && p != 0 {
			buf := unsafe.Slice((*byte)(unsafe.Pointer(p)), size)
			u32 := func(o int) uint32 { return *(*uint32)(unsafe.Pointer(&buf[o])) }
			switch u32(8) {
			case recvQuit:
				logf("Sim closed.")
				return
			case recvException:
				k := fmt.Sprintf("%d/%d", u32(12), u32(20))
				if !seenExc[k] {
					seenExc[k] = true
					logf("SimConnect exception %d (send %d, param %d) - shown once", u32(12), u32(16), u32(20))
				}
			case recvSimObject:
				if u32(12) == reqUser && size >= 40+32 {
					for k := range user {
						user[k] = *(*float64)(unsafe.Pointer(&buf[40+8*k]))
					}
					haveUser = true
				}
			case recvEnumSimObj:
				n := int(u32(16))
				for i := 0; i < n; i++ {
					o := 28 + i*512
					if o+256 > len(buf) {
						break
					}
					t := strings.TrimRight(string(buf[o:o+256]), "\x00")
					if i := strings.IndexByte(t, 0); i >= 0 {
						t = t[:i]
					}
					if t != "" {
						titles[t] = true
					}
				}
				if u32(20)+1 >= u32(24) {
					enumDone = true
				}
			case recvAssigned:
				objs = append(objs, u32(16))
				created = time.Now()
				logf("Spawned - object id %d. Look %0.f m ahead of the aircraft.", u32(16), dist)
			}
		}

		if !spawned && haveUser && (enumDone || time.Since(enumStart) > 8*time.Second) {
			spawned = true
			all := make([]string, 0, len(titles))
			for t := range titles {
				all = append(all, t)
			}
			sort.Strings(all)
			if f, e := os.Create(filepath.Join(filepath.Dir(exe), "PoliceTest-ground-vehicles.txt")); e == nil {
				fmt.Fprintln(f, strings.Join(all, "\r\n"))
				f.Close()
			}
			logf("The sim has %d ground vehicle titles (all listed in PoliceTest-ground-vehicles.txt).", len(all))
			title := wantTitle
			if title == "" {
				title = pick(all)
			}
			if title == "" {
				logf("No police / fire / ambulance vehicle found. Pick a title from the list and run:  PoliceTest.exe \"<title>\"")
				return
			}
			// Point dist metres ahead of the aircraft, on the ground, facing the same way.
			hd := user[2] * math.Pi / 180
			lat := user[0] + (dist*math.Cos(hd))/111320
			lon := user[1] + (dist*math.Sin(hd))/(111320*math.Cos(user[0]*math.Pi/180))
			groups := strings.Split(title, ";")
			reqN := 0
			for gi, g := range groups {
				// Side by side, 7 m apart, centred on the point ahead.
				side := (float64(gi) - float64(len(groups)-1)/2) * 7
				glat := lat + (side*math.Cos(hd+math.Pi/2))/111320
				glon := lon + (side*math.Sin(hd+math.Pi/2))/(111320*math.Cos(user[0]*math.Pi/180))
				ip := initPos{Lat: glat, Lon: glon, Alt: user[3], Heading: user[2], OnGround: 1}
				for _, one := range strings.Split(g, "+") {
					one = strings.TrimSpace(one)
					if !titles[one] {
						logf("Note: \"%s\" is not in the sim's ground vehicle list (package not loaded?) - trying anyway.", one)
					}
					t := cstr(one)
					logf("Spawning \"%s\" (group %d, %+.0f m sideways) ...", one, gi+1, side)
					// x64: a struct bigger than 8 bytes passed by value goes as a pointer to a copy.
					if call("SimConnect_AICreateSimulatedObject", h, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(&ip)), uintptr(reqCreate+reqN)) < 0 {
						logf("AICreateSimulatedObject failed.")
					}
					reqN++
					runtime.KeepAlive(t)
					runtime.KeepAlive(&ip)
				}
			}
		}

		// Keep its engine running (the vehicle's own logic turns the beacons on when the engine runs) and ask
		// for beacons, headlights and tail lights every second.
		if len(objs) > 0 && time.Since(lastLights) > time.Second {
			lastLights = time.Now()
			for _, obj := range objs {
				if time.Since(created) < 3*time.Second {
					call("SimConnect_TransmitClientEvent", h, uintptr(obj), evEngineStart, 0, groupPriority, eventFlagGroupID)
				}
				// Police light bars: strobe- or beacon-type lights (flash pattern in our own light files). Every way we know.
				if time.Since(created) < 3*time.Second {
					call("SimConnect_TransmitClientEvent", h, uintptr(obj), evBatteryOn, 0, groupPriority, eventFlagGroupID)
				}
				call("SimConnect_TransmitClientEvent", h, uintptr(obj), evStrobesOn, 0, groupPriority, eventFlagGroupID)
				call("SimConnect_TransmitClientEvent", h, uintptr(obj), evStrobesSet, 1, groupPriority, eventFlagGroupID)
				call("SimConnect_TransmitClientEvent", h, uintptr(obj), evBeaconSet, 1, groupPriority, eventFlagGroupID)
				onoff := [2]float64{1, 1}
				call("SimConnect_SetDataOnSimObject", h, defOnOff, uintptr(obj), 0, 0, 16, uintptr(unsafe.Pointer(&onoff)))
				on := [3]float64{1, 1, 1}
				call("SimConnect_SetDataOnSimObject", h, defLights, uintptr(obj), 0, 0, 24, uintptr(unsafe.Pointer(&on)))
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func pick(all []string) string {
	for _, pat := range []string{`(?i)polic|sheriff|patrol|gendarm|carabin|cop\b`, `(?i)fire|pompier|feuer`, `(?i)ambul|rescue|emergency|medic`} {
		re := regexp.MustCompile(pat)
		var m []string
		for _, t := range all {
			if re.MatchString(t) {
				m = append(m, t)
			}
		}
		if len(m) > 0 {
			logf("Emergency vehicles found: %s", strings.Join(m, " | "))
			return m[0]
		}
	}
	return ""
}
