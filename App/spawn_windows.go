//go:build windows

package main

// Test spawner for the police light bar: parks a default white car plus our light bar on the ground ahead of the
// user aircraft (SimConnect AICreateSimulatedObject), and keeps its lights switched on. SimConnect removes a
// client's objects when it disconnects, so "Clear" (or closing the app) takes the car away.

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"whiskeesfx/camera"
)

const (
	scRecvException = 1
	scRecvQuit      = 3
	scRecvSimObject = 8
	scRecvAssigned  = 12
	scFloat64       = 4
	scPeriodOnce    = 1
	scUnused        = 0xFFFFFFFF
	scPriority      = 1    // SIMCONNECT_GROUP_PRIORITY_HIGHEST
	scFlagPriority  = 0x10 // SIMCONNECT_EVENT_FLAG_GROUPID_IS_PRIORITY
)

type scInitPos struct {
	Lat, Lon, Alt, Pitch, Bank, Heading float64
	OnGround, Airspeed                  uint32
}

type spawner struct {
	mu     sync.Mutex
	stop   chan struct{}
	done   chan struct{}
	status string
}

var police spawner

func simConnectDLL() (*syscall.DLL, error) {
	for _, p := range camera.FindAll("SimConnect.dll") {
		if d, err := syscall.LoadDLL(p); err == nil {
			return d, nil
		}
	}
	return nil, fmt.Errorf("SimConnect.dll wasn't found. CameraFX's Setup page says where to get it.")
}

func (s *spawner) Status() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *spawner) set(f string, a ...any) {
	s.mu.Lock()
	s.status = fmt.Sprintf(f, a...)
	s.mu.Unlock()
}

// Clear removes a spawned car (closing the SimConnect connection removes its objects).
func (s *spawner) Clear() {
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

// Spawn parks the given titles together, dist metres ahead of the aircraft.
func (s *spawner) Spawn(titles []string, dist float64) error {
	s.Clear()
	dll, err := simConnectDLL()
	if err != nil {
		return err
	}
	pr := map[string]*syscall.Proc{}
	for _, n := range []string{"SimConnect_Open", "SimConnect_Close", "SimConnect_GetNextDispatch", "SimConnect_AddToDataDefinition",
		"SimConnect_RequestDataOnSimObject", "SimConnect_SetDataOnSimObject", "SimConnect_AICreateSimulatedObject",
		"SimConnect_MapClientEventToSimEvent", "SimConnect_TransmitClientEvent"} {
		if pr[n], err = dll.FindProc(n); err != nil {
			return fmt.Errorf("SimConnect.dll has no %s", n)
		}
	}
	call := func(n string, a ...uintptr) int32 { r, _, _ := pr[n].Call(a...); return int32(r) }
	var h uintptr
	name, _ := syscall.BytePtrFromString("WhiskeesFX LightingFX")
	if call("SimConnect_Open", uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0) < 0 {
		return fmt.Errorf("can't connect to the sim: is MSFS 2024 running and in a flight?")
	}
	def := func(id uint32, v, u string) {
		vn, _ := syscall.BytePtrFromString(v)
		un, _ := syscall.BytePtrFromString(u)
		call("SimConnect_AddToDataDefinition", h, uintptr(id), uintptr(unsafe.Pointer(vn)), uintptr(unsafe.Pointer(un)), scFloat64, 0, scUnused)
		runtime.KeepAlive(vn)
		runtime.KeepAlive(un)
	}
	def(1, "PLANE LATITUDE", "degrees")
	def(1, "PLANE LONGITUDE", "degrees")
	def(1, "PLANE HEADING DEGREES TRUE", "degrees")
	def(1, "GROUND ALTITUDE", "feet")
	def(2, "LIGHT GYROLIGHT INTENSITY", "percent over 100")
	def(2, "LIGHT HEADLIGHT INTENSITY", "percent over 100")
	def(2, "LIGHT BACKLIGHT INTENSITY", "percent over 100")
	ev, _ := syscall.BytePtrFromString("ENGINE_AUTO_START")
	call("SimConnect_MapClientEventToSimEvent", h, 1, uintptr(unsafe.Pointer(ev)))
	runtime.KeepAlive(ev)
	call("SimConnect_RequestDataOnSimObject", h, 1, 1, 0, scPeriodOnce, 0, 0, 0, 0)

	stop, done := make(chan struct{}), make(chan struct{})
	s.mu.Lock()
	s.stop, s.done = stop, done
	s.mu.Unlock()
	s.set("Connecting…")
	go func() {
		defer close(done)
		defer call("SimConnect_Close", h)
		var objs []uint32
		spawned := false
		var created, lastLights time.Time
		start := time.Now()
		for {
			select {
			case <-stop:
				return
			default:
			}
			var p uintptr
			var size uint32
			for call("SimConnect_GetNextDispatch", h, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&size))) >= 0 && p != 0 {
				buf := unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&p))), size)
				u32 := func(o int) uint32 { return *(*uint32)(unsafe.Pointer(&buf[o])) }
				switch u32(8) {
				case scRecvQuit:
					s.set("The sim closed.")
					return
				case scRecvAssigned:
					objs = append(objs, u32(16))
					created = time.Now()
					s.set("Police car parked %.0f m ahead.", dist)
				case scRecvSimObject:
					if spawned || size < 40+32 {
						break
					}
					spawned = true
					var u [4]float64
					for k := range u {
						u[k] = *(*float64)(unsafe.Pointer(&buf[40+8*k]))
					}
					hd := u[2] * math.Pi / 180
					ip := scInitPos{Lat: u[0] + dist*math.Cos(hd)/111320, Lon: u[1] + dist*math.Sin(hd)/(111320*math.Cos(u[0]*math.Pi/180)),
						Alt: u[3], Heading: u[2], OnGround: 1}
					for i, t := range titles {
						tp, _ := syscall.BytePtrFromString(t)
						// x64: a struct bigger than 8 bytes passed by value goes as a pointer to a copy.
						call("SimConnect_AICreateSimulatedObject", h, uintptr(unsafe.Pointer(tp)), uintptr(unsafe.Pointer(&ip)), uintptr(10+i))
						runtime.KeepAlive(tp)
					}
					runtime.KeepAlive(&ip)
				}
			}
			if !spawned && time.Since(start) > 10*time.Second {
				s.set("The sim didn't answer: is a flight loaded?")
				return
			}
			if len(objs) > 0 && time.Since(lastLights) > time.Second {
				lastLights = time.Now()
				for _, o := range objs {
					if time.Since(created) < 3*time.Second {
						call("SimConnect_TransmitClientEvent", h, uintptr(o), 1, 0, scPriority, scFlagPriority)
					}
					on := [3]float64{1, 1, 1}
					call("SimConnect_SetDataOnSimObject", h, 2, uintptr(o), 0, 0, 24, uintptr(unsafe.Pointer(&on)))
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
	}()
	return nil
}
