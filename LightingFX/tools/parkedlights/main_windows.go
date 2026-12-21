//go:build windows

// ParkedLights: test tool for WhiskeesFX LightingFX. Parked AI traffic (FSLTL, FS Traffic) is created by the sim with its
// electrics switched off (0 V), so no light switch works on it. An aircraft WE create with AICreateNonATCAircraft gets
// normal systems (24 V) and its own nav/logo/beacon lights work (proven with AILights8).
//
// The sim won't let us delete another app's traffic, so every parked AI aircraft within 3 km of the user that has sat
// still for 15 s gets our own lit copy placed exactly on top of it (same model, spot and heading; battery, nav, logo and
// beacon on). At most maxOwn copies. When the original moves, starts an engine or is gone, our copy is removed. Runs for 15 minutes or until the sim closes, then
// removes all our copies. Everything goes to parkedlights-log.txt beside the exe.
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
	recvException  = 1
	recvQuit       = 3
	recvDataByType = 9
	recvAssigned   = 12
	dtFloat64      = 4
	dtString128    = 8
	unused         = 0xFFFFFFFF
	defAI          = 1
	typeAircraft   = 2
	radiusM        = 30000
	swapRadiusM    = 3000
	maxOwn         = 25 // the sim crashed at ~45-60 extra objects in earlier tests
	evNavSet       = 10
	evBeaconSet    = 11
	evBattOn       = 12
	evLogoSet      = 15
	evEngOff       = 16
	groupPriority  = 1
	flagGroupID    = 0x10
	reqCreateBase  = 8000
)

var logw io.Writer = os.Stdout

func move(lat, lon, brg, d float64) (float64, float64) {
	b := brg * math.Pi / 180
	return lat + d*math.Cos(b)/111195, lon + d*math.Sin(b)/(111195*math.Cos(lat*math.Pi/180))
}

func dist(lat1, lon1, lat2, lon2 float64) float64 {
	n, e := (lat2-lat1)*111195, (lon2-lon1)*111195*math.Cos(lat1*math.Pi/180)
	return math.Hypot(n, e)
}

func logf(f string, a ...any) { fmt.Fprintf(logw, time.Now().Format("15:04:05 ")+f+"\n", a...) }

func findDLL() (*syscall.DLL, error) {
	exe, _ := os.Executable()
	for _, d := range []string{filepath.Dir(exe), `C:\MSFS 2024 SDK\SimConnect SDK\lib`} {
		if dll, err := syscall.LoadDLL(filepath.Join(d, "SimConnect.dll")); err == nil {
			return dll, nil
		}
	}
	return nil, fmt.Errorf("SimConnect.dll not found")
}

type ai struct {
	title                       string
	onGround, gs, eng           float64
	nav, navOn, beacon, batt, v float64
	lat, lon, hdg, user         float64
}

type own struct {
	id, orig uint32
	title    string
	lat, lon float64
	made     time.Time
	engOff   int
}

func main() {
	exe, _ := os.Executable()
	if f, err := os.Create(filepath.Join(filepath.Dir(exe), "parkedlights-log.txt")); err == nil {
		logw = io.MultiWriter(os.Stdout, f)
		defer f.Close()
	}
	logf("ParkedLights test: swaps parked AI within %d km for our own lit copies (max %d), for 15 minutes", swapRadiusM/1000, maxOwn)
	if err := run(); err != nil {
		logf("ERROR: %v", err)
	}
	fmt.Println("\nPress Enter to close.")
	fmt.Scanln()
}

func run() error {
	dll, err := findDLL()
	if err != nil {
		return err
	}
	pr := map[string]*syscall.Proc{}
	for _, n := range []string{"SimConnect_Open", "SimConnect_Close", "SimConnect_GetNextDispatch", "SimConnect_AddToDataDefinition",
		"SimConnect_RequestDataOnSimObjectType", "SimConnect_MapClientEventToSimEvent", "SimConnect_TransmitClientEvent",
		"SimConnect_AIRemoveObject", "SimConnect_AICreateNonATCAircraft"} {
		if pr[n], err = dll.FindProc(n); err != nil {
			return fmt.Errorf("SimConnect.dll has no %s", n)
		}
	}
	call := func(n string, a ...uintptr) int32 { r, _, _ := pr[n].Call(a...); return int32(r) }
	cstr := func(s string) *byte { p, _ := syscall.BytePtrFromString(s); return p }
	var h uintptr
	name := cstr("WhiskeesFX ParkedLights")
	if call("SimConnect_Open", uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0) < 0 {
		return fmt.Errorf("can't connect: is MSFS 2024 running with a flight loaded?")
	}
	defer call("SimConnect_Close", h)
	def := func(v, u string, dt uintptr) {
		vn, un := cstr(v), cstr(u)
		call("SimConnect_AddToDataDefinition", h, defAI, uintptr(unsafe.Pointer(vn)), uintptr(unsafe.Pointer(un)), dt, 0, unused)
		runtime.KeepAlive(vn)
		runtime.KeepAlive(un)
	}
	def("TITLE", "", dtString128)
	for _, v := range [][2]string{{"SIM ON GROUND", "bool"}, {"GROUND VELOCITY", "knots"}, {"GENERAL ENG COMBUSTION:1", "bool"},
		{"LIGHT NAV", "bool"}, {"LIGHT NAV ON", "bool"}, {"LIGHT BEACON", "bool"}, {"ELECTRICAL MASTER BATTERY", "bool"},
		{"ELECTRICAL MAIN BUS VOLTAGE", "volts"}, {"PLANE LATITUDE", "degrees"}, {"PLANE LONGITUDE", "degrees"},
		{"PLANE HEADING DEGREES TRUE", "degrees"}, {"IS USER SIM", "bool"}} {
		def(v[0], v[1], dtFloat64)
	}
	for id, e := range map[uint32]string{evNavSet: "NAV_LIGHTS_SET", evBeaconSet: "BEACON_LIGHTS_SET", evBattOn: "MASTER_BATTERY_ON", evLogoSet: "LOGO_LIGHTS_SET", evEngOff: "ENGINE_AUTO_SHUTDOWN"} {
		p := cstr(e)
		call("SimConnect_MapClientEventToSimEvent", h, uintptr(id), uintptr(unsafe.Pointer(p)))
		runtime.KeepAlive(p)
	}
	type initPos struct {
		Lat, Lon, Alt, Pitch, Bank, Heading float64
		OnGround, Airspeed                  uint32
	}
	ev := func(id uint32, e, v uintptr) {
		call("SimConnect_TransmitClientEvent", h, uintptr(id), e, v, groupPriority, flagGroupID)
	}

	ours := map[uint32]*own{}    // our copies by object id
	pending := map[uint32]*own{} // create request id -> copy waiting for its object id
	stillSince := map[uint32]time.Time{}
	stillAt := map[uint32][2]float64{}
	var reqCreate uint32 = reqCreateBase
	start := time.Now()
	var last time.Time
	var req uint32 = 100
	planes := map[uint32]ai{}
	removeAll := func(why string) {
		i := 0
		for id := range ours {
			call("SimConnect_AIRemoveObject", h, uintptr(id), uintptr(9000+i))
			i++
		}
		logf("%s: removed our %d copies", why, len(ours))
		time.Sleep(time.Second)
	}
	for {
		if time.Since(start) > 15*time.Minute {
			removeAll("15 minutes up")
			return nil
		}
		if time.Since(last) >= 5*time.Second && (len(planes) > 0 || last.IsZero() || time.Since(last) > 10*time.Second) {
			last = time.Now()
			var ulat, ulon float64
			for _, p := range planes {
				if p.user > 0 {
					ulat, ulon = p.lat, p.lon
				}
			}
			covered := map[uint32]bool{}
			for _, o := range ours {
				covered[o.orig] = true
			}
			// report
			theirsParked, theirsLit, oursLit, oursPow := 0, 0, 0, 0
			for id, p := range planes {
				if p.user > 0 {
					continue
				}
				if ours[id] != nil {
					if p.navOn > 0 {
						oursLit++
					}
					if p.v > 1 {
						oursPow++
					}
				} else if covered[id] {
					continue
				} else if p.onGround > 0 && p.gs < 1 {
					theirsParked++
					if p.navOn > 0 && p.v > 1 {
						theirsLit++
					}
				}
			}
			for id, o := range ours {
				if p, ok := planes[id]; ok {
					logf("  ours %-30.30s eng %.0f | batt %.0f bus %4.1f V | nav %.0f lit %.0f", o.title, p.eng, p.batt, p.v, p.nav, p.navOn)
				}
			}
			logf("%d aircraft in %d km | theirs parked uncovered %d (lit %d) | ours %d (powered %d, nav lit %d)",
				len(planes), radiusM/1000, theirsParked, theirsLit, len(ours), oursPow, oursLit)

			// the sim won't let us delete another app's traffic, so our copy sits exactly on top of the dark original.
			// When the original moves, starts an engine or is gone, our copy goes, and the original carries on as normal.
			covered = map[uint32]bool{}
			for _, o := range pending {
				covered[o.orig] = true
			}
			for oid, o := range ours {
				q, ok := planes[o.orig]
				if !ok || q.gs > 0.5 || q.eng > 0 || dist(o.lat, o.lon, q.lat, q.lon) > 2 {
					why := "gone"
					if ok {
						why = "starting to move"
					}
					logf("  original %s %s: removing our copy", o.title, why)
					call("SimConnect_AIRemoveObject", h, uintptr(oid), 7800)
					delete(ours, oid)
					continue
				}
				covered[o.orig] = true
			}
			// lights on our copies (re-sent every round: cheap, and covers any that missed the first)
			for id, o := range ours {
				// copies are created with engines running (noise): shut them down, keep the battery on
				if p, ok := planes[id]; ok && p.eng > 0 && o.engOff < 6 {
					ev(id, evEngOff, 0)
					o.engOff++
				}
				if time.Since(o.made) > 3*time.Second {
					ev(id, evBattOn, 0)
					ev(id, evNavSet, 1)
					ev(id, evLogoSet, 1)
					ev(id, evBeaconSet, 0) // parked: beacon off, as real aircraft at a stand
				}
			}
			// pick parked aircraft to swap, nearest first
			type c struct {
				id uint32
				d  float64
			}
			var cs []c
			for id, p := range planes {
				if ours[id] != nil || covered[id] || p.user > 0 || p.onGround == 0 || p.gs > 0.5 || p.eng > 0 {
					delete(stillSince, id)
					continue
				}
				if at, ok := stillAt[id]; !ok || dist(at[0], at[1], p.lat, p.lon) > 1 {
					stillSince[id], stillAt[id] = time.Now(), [2]float64{p.lat, p.lon}
					continue
				}
				d := dist(ulat, ulon, p.lat, p.lon)
				if d > swapRadiusM || time.Since(stillSince[id]) < 15*time.Second {
					continue
				}
				cs = append(cs, c{id, d})
			}
			sort.Slice(cs, func(i, j int) bool { return cs[i].d < cs[j].d })
			for _, x := range cs {
				if len(ours)+len(pending) >= maxOwn {
					break
				}
				p := planes[x.id]
				reqCreate++
				t, tail := cstr(p.title), cstr(fmt.Sprintf("WFX%d", reqCreate-reqCreateBase))
				ip := initPos{Lat: p.lat, Lon: p.lon, Heading: p.hdg, OnGround: 1}
				call("SimConnect_AICreateNonATCAircraft", h, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(tail)), uintptr(unsafe.Pointer(&ip)), uintptr(reqCreate))
				runtime.KeepAlive(t)
				runtime.KeepAlive(tail)
				runtime.KeepAlive(&ip)
				pending[reqCreate] = &own{orig: x.id, title: p.title, lat: p.lat, lon: p.lon}
				delete(stillSince, x.id)
				delete(stillAt, x.id)
				logf("  lit copy over %s, %.0f m from you", p.title, x.d)
			}
			planes = map[uint32]ai{}
			req++
			call("SimConnect_RequestDataOnSimObjectType", h, uintptr(req), defAI, radiusM, typeAircraft)
		}
		var p unsafe.Pointer
		var n uint32
		if call("SimConnect_GetNextDispatch", h, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&n))) < 0 || n == 0 {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		buf := unsafe.Slice((*byte)(p), n)
		u32 := func(o int) uint32 { return *(*uint32)(unsafe.Pointer(&buf[o])) }
		f64 := func(o int) float64 { return *(*float64)(unsafe.Pointer(&buf[o])) }
		switch u32(8) {
		case recvQuit:
			logf("sim closed")
			return nil
		case recvException:
			if u32(12) != 20 {
				logf("exception %d (send %d, index %d)", u32(12), u32(16), u32(20))
			}
		case recvAssigned:
			if o := pending[u32(12)]; o != nil {
				o.id, o.made = u32(16), time.Now()
				ours[o.id] = o
				delete(pending, u32(12))
			}
		case recvDataByType:
			id := u32(16)
			t := string(buf[40 : 40+128])
			if i := strings.IndexByte(t, 0); i >= 0 {
				t = t[:i]
			}
			o := 40 + 128
			planes[id] = ai{title: t, onGround: f64(o), gs: f64(o + 8), eng: f64(o + 16), nav: f64(o + 24), navOn: f64(o + 32),
				beacon: f64(o + 40), batt: f64(o + 48), v: f64(o + 56), lat: f64(o + 64), lon: f64(o + 72), hdg: f64(o + 80), user: f64(o + 88)}
		}
	}
}
