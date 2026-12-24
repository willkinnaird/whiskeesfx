//go:build windows

package main

// Parked AI aircraft lights. The sim makes parked traffic (FSLTL, FS Traffic) with its electrics off (0 V), so no
// light switch works on it, and the sim won't let another app remove that traffic. An aircraft WE create with
// AICreateNonATCAircraft has normal systems, so: on top of each parked aircraft near the user we put our own copy
// (same model, spot and heading), shut its engines down (they start running), and switch its battery, nav, logo and
// cabin lights on, and the beacon on about 1 in 15 (as if getting ready to go). When the original starts to move,
// starts an engine or is gone, our copy goes and the original carries on as normal. SimConnect removes a client's objects when it disconnects, so switching off (or closing the app)
// takes every copy away. Tried in the sim with LightingFX/tools/parkedlights (21 Dec 2026).

import (
	"fmt"
	"math"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	plRecvDataByType = 9
	plTypeAircraft   = 2
	plString128      = 8
	plRadiusM        = 30000 // aircraft we look at
	plCoverM         = 1500  // parked aircraft we light, nearest first (24 Dec: was 6000; each copy is a full extra aircraft)
	plStillFor       = 15 * time.Second
	plEvNav          = 10
	plEvBeacon       = 11
	plEvBatt         = 12
	plEvLogo         = 13
	plEvEngOff       = 14
	plEvCabin        = 15
	plCreateBase     = 8000
)

type plService struct {
	mu     sync.Mutex
	stop   chan struct{}
	done   chan struct{}
	status string
}

var parkedLights plService

func (s *plService) Status() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *plService) set(f string, a ...any) {
	s.mu.Lock()
	s.status = fmt.Sprintf(f, a...)
	s.mu.Unlock()
}

func (s *plService) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stop != nil
}

// Start keeps the parked lights going until Stop: it waits for the sim and reconnects after it closes.
func (s *plService) Start() {
	s.mu.Lock()
	if s.stop != nil {
		s.mu.Unlock()
		return
	}
	stop, done := make(chan struct{}), make(chan struct{})
	s.stop, s.done = stop, done
	s.mu.Unlock()
	s.set("Waiting for the sim…")
	go func() {
		defer close(done)
		for {
			err := s.session(stop)
			select {
			case <-stop:
				return
			default:
			}
			if err != nil {
				s.set("Waiting for the sim… (%v)", err)
			} else {
				s.set("Waiting for the sim…")
			}
			select {
			case <-stop:
				return
			case <-time.After(15 * time.Second):
			}
		}
	}()
}

func (s *plService) Stop() {
	s.mu.Lock()
	stop, done := s.stop, s.done
	s.stop, s.done = nil, nil
	s.mu.Unlock()
	if stop != nil {
		close(stop)
		<-done
	}
	s.set("")
}

type plPlane struct {
	title                       string
	onGround, gs, eng, navOn, v float64
	lat, lon, hdg, user         float64
	tod                         float64 // the sim's time of day: 0 dawn, 1 day, 2 dusk, 3 night
}

type plCopy struct {
	id, orig uint32
	lat, lon float64
	made     time.Time
	engOff   int
}

func plDist(lat1, lon1, lat2, lon2 float64) float64 {
	n, e := (lat2-lat1)*111195, (lon2-lon1)*111195*math.Cos(lat1*math.Pi/180)
	return math.Hypot(n, e)
}

// session: one connection to the sim, until it closes or Stop. nil = the sim closed (or never answered).
func (s *plService) session(stop chan struct{}) error {
	dll, err := simConnectDLL()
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
	cstr := func(v string) *byte { p, _ := syscall.BytePtrFromString(v); return p }
	var h uintptr
	name := cstr("WhiskeesFX parked lights")
	if call("SimConnect_Open", uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0) < 0 {
		return nil // the sim isn't running (or not in a flight yet)
	}
	defer call("SimConnect_Close", h) // takes our copies away
	def := func(v, u string, dt uintptr) {
		vn, un := cstr(v), cstr(u)
		call("SimConnect_AddToDataDefinition", h, 1, uintptr(unsafe.Pointer(vn)), uintptr(unsafe.Pointer(un)), dt, 0, scUnused)
		runtime.KeepAlive(vn)
		runtime.KeepAlive(un)
	}
	def("TITLE", "", plString128)
	for _, v := range [][2]string{{"SIM ON GROUND", "bool"}, {"GROUND VELOCITY", "knots"}, {"GENERAL ENG COMBUSTION:1", "bool"},
		{"LIGHT NAV ON", "bool"}, {"ELECTRICAL MAIN BUS VOLTAGE", "volts"}, {"PLANE LATITUDE", "degrees"},
		{"PLANE LONGITUDE", "degrees"}, {"PLANE HEADING DEGREES TRUE", "degrees"}, {"IS USER SIM", "bool"}, {"TIME OF DAY", "enum"}} {
		def(v[0], v[1], scFloat64)
	}
	for id, e := range map[uint32]string{plEvNav: "NAV_LIGHTS_SET", plEvBeacon: "BEACON_LIGHTS_SET", plEvBatt: "MASTER_BATTERY_ON",
		plEvLogo: "LOGO_LIGHTS_SET", plEvEngOff: "ENGINE_AUTO_SHUTDOWN", plEvCabin: "CABIN_LIGHTS_SET"} {
		p := cstr(e)
		call("SimConnect_MapClientEventToSimEvent", h, uintptr(id), uintptr(unsafe.Pointer(p)))
		runtime.KeepAlive(p)
	}
	ev := func(id uint32, e, v uintptr) {
		call("SimConnect_TransmitClientEvent", h, uintptr(id), e, v, scPriority, scFlagPriority)
	}

	ours := map[uint32]*plCopy{}    // by our object id
	pending := map[uint32]*plCopy{} // by create request id, until the sim gives the object id
	stillSince := map[uint32]time.Time{}
	stillAt := map[uint32][2]float64{}
	planes := map[uint32]plPlane{}
	var reqCreate uint32 = plCreateBase
	var req uint32 = 100
	var last, heard time.Time
	heard = time.Now()
	s.set("Connected. Looking for parked aircraft…")
	for {
		select {
		case <-stop:
			return nil
		default:
		}
		if time.Since(heard) > 60*time.Second {
			return nil // nothing back for a minute: start again
		}
		if time.Since(last) >= 5*time.Second {
			last = time.Now()
			var ulat, ulon float64
			userFound, daytime := false, false
			for _, p := range planes {
				if p.user > 0 {
					ulat, ulon, userFound = p.lat, p.lon, true
					daytime = p.tod == 1 // in daylight parked aircraft are dark, as real ones are: lights from dusk to dawn
				}
			}
			if daytime {
				for oid := range ours {
					call("SimConnect_AIRemoveObject", h, uintptr(oid), 7800)
					delete(ours, oid)
				}
			}
			// our copies: gone when their original moves, starts an engine or is gone
			covered := map[uint32]bool{}
			for _, o := range pending {
				covered[o.orig] = true
			}
			if len(planes) > 0 {
				for oid, o := range ours {
					q, ok := planes[o.orig]
					// also when the user is now well away from it (taxied or flown off), so the nearest get the copies
					far := userFound && plDist(ulat, ulon, o.lat, o.lon) > plCoverM*1.25
					if !ok || far || q.gs > 0.5 || q.eng > 0 || plDist(o.lat, o.lon, q.lat, q.lon) > 2 {
						call("SimConnect_AIRemoveObject", h, uintptr(oid), 7800)
						delete(ours, oid)
						continue
					}
					covered[o.orig] = true
				}
			}
			// fewer allowed than we have (the number was lowered on the Frame rate page): the farthest go
			if extra := len(ours) - int(parkedMax.Load()); extra > 0 && userFound {
				type od struct {
					oid uint32
					d   float64
				}
				var all []od
				for oid, o := range ours {
					all = append(all, od{oid, plDist(ulat, ulon, o.lat, o.lon)})
				}
				sort.Slice(all, func(i, j int) bool { return all[i].d > all[j].d })
				for _, x := range all[:extra] {
					call("SimConnect_AIRemoveObject", h, uintptr(x.oid), 7800)
					delete(ours, x.oid)
				}
			}
			// copies start with engines running: shut them down, keep the battery; nav, logo and cabin on; beacon on
			// for about 1 in 15, picked by stand so the same aircraft keeps it
			for id, o := range ours {
				p, ok := planes[id]
				if ok && p.eng > 0 && o.engOff < 6 {
					ev(id, plEvEngOff, 0)
					o.engOff++
				}
				if time.Since(o.made) > 3*time.Second {
					ev(id, plEvBatt, 0)
					ev(id, plEvNav, 1)
					ev(id, plEvLogo, 1)
					ev(id, plEvCabin, 1)
					ev(id, plEvBeacon, uintptr(plBeaconFor(o.lat, o.lon)))
				}
			}
			// new parked aircraft to light, nearest first
			type cand struct {
				id uint32
				d  float64
			}
			var cs []cand
			if userFound && !daytime {
				for id, p := range planes {
					if ours[id] != nil || covered[id] || p.user > 0 || p.onGround == 0 || p.gs > 0.5 || p.eng > 0 {
						delete(stillSince, id)
						continue
					}
					if at, ok := stillAt[id]; !ok || plDist(at[0], at[1], p.lat, p.lon) > 1 {
						stillSince[id], stillAt[id] = time.Now(), [2]float64{p.lat, p.lon}
						continue
					}
					d := plDist(ulat, ulon, p.lat, p.lon)
					if d > plCoverM || time.Since(stillSince[id]) < plStillFor {
						continue
					}
					cs = append(cs, cand{id, d})
				}
			}
			sort.Slice(cs, func(i, j int) bool { return cs[i].d < cs[j].d })
			type initPos struct {
				Lat, Lon, Alt, Pitch, Bank, Heading float64
				OnGround, Airspeed                  uint32
			}
			for _, c := range cs {
				if len(ours)+len(pending) >= int(parkedMax.Load()) { // 5, 10 or 20 (fps.go); was 30 before 24 Dec. The sim crashed at ~45-60 extra objects in tests
					break
				}
				p := planes[c.id]
				reqCreate++
				t, tail := cstr(p.title), cstr(fmt.Sprintf("WFX%d", reqCreate-plCreateBase))
				ip := initPos{Lat: p.lat, Lon: p.lon, Heading: p.hdg, OnGround: 1}
				call("SimConnect_AICreateNonATCAircraft", h, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(tail)), uintptr(unsafe.Pointer(&ip)), uintptr(reqCreate))
				runtime.KeepAlive(t)
				runtime.KeepAlive(tail)
				runtime.KeepAlive(&ip)
				pending[reqCreate] = &plCopy{orig: c.id, lat: p.lat, lon: p.lon}
				delete(stillSince, c.id)
				delete(stillAt, c.id)
			}
			switch {
			case daytime:
				s.set("Daytime: parked aircraft lights come on at dusk.")
			case len(ours) == 0 && len(pending) == 0:
				s.set("Connected. No parked aircraft near you yet.")
			default:
				s.set("Lighting %d parked aircraft near you.", len(ours))
			}
			planes = map[uint32]plPlane{}
			req++
			call("SimConnect_RequestDataOnSimObjectType", h, uintptr(req), 1, plRadiusM, plTypeAircraft)
		}
		var p unsafe.Pointer
		var n uint32
		if call("SimConnect_GetNextDispatch", h, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&n))) < 0 || n == 0 || p == nil {
			time.Sleep(25 * time.Millisecond)
			continue
		}
		heard = time.Now()
		buf := unsafe.Slice((*byte)(p), n)
		u32 := func(o int) uint32 { return *(*uint32)(unsafe.Pointer(&buf[o])) }
		f64 := func(o int) float64 { return *(*float64)(unsafe.Pointer(&buf[o])) }
		switch u32(8) {
		case scRecvQuit:
			return nil
		case scRecvAssigned:
			if o := pending[u32(12)]; o != nil {
				o.id, o.made = u32(16), time.Now()
				ours[o.id] = o
				delete(pending, u32(12))
			}
		case plRecvDataByType:
			if n < 40+128+10*8 {
				continue
			}
			id := u32(16)
			t := string(buf[40 : 40+128])
			if i := strings.IndexByte(t, 0); i >= 0 {
				t = t[:i]
			}
			o := 40 + 128
			planes[id] = plPlane{title: t, onGround: f64(o), gs: f64(o + 8), eng: f64(o + 16), navOn: f64(o + 24), v: f64(o + 32),
				lat: f64(o + 40), lon: f64(o + 48), hdg: f64(o + 56), user: f64(o + 64), tod: f64(o + 72)}
		}
	}
}
