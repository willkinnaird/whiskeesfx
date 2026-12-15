//go:build windows

package camera

import (
	"time"
)

func openOutput() (output, error) {
	ft, err := OpenFreeTrack()
	if err != nil {
		return nil, err
	}
	return ft, nil
}

func (a *Service) inputLoops() []func(chan struct{}) {
	return []func(chan struct{}){a.simLoop, a.headUDPLoop, a.tobiiLoop, a.hotkeyLoop, a.joystickLoop}
}

func (a *Service) simLoop(stop chan struct{}) {
	set := func(on bool, msg string) {
		a.mu.Lock()
		a.connected, a.simErr = on, msg
		if on {
			a.lastData = time.Now()
		}
		a.mu.Unlock()
	}
	sc, err := LoadSimConnect(FindAll(simDLL))
	if err != nil {
		set(false, "SimConnect.dll is missing. See Setup.")
		Log(true, "CameraFX: "+err.Error())
		return
	}
	for !stopped(stop) {
		if err := sc.Connect("WhiskeesFX CameraFX"); err != nil {
			set(false, "")
			wait(stop, 5*time.Second)
			continue
		}
		logf("CameraFX connected to the sim")
		set(true, "")
		for !stopped(stop) {
			quit := sc.Poll(func(t Telemetry) {
				a.mu.Lock()
				a.tel, a.lastData = t, time.Now()
				a.mu.Unlock()
			})
			a.mu.Lock()
			silent := time.Since(a.lastData) > 20*time.Second
			a.mu.Unlock()
			if quit || silent {
				break
			}
			time.Sleep(4 * time.Millisecond)
		}
		sc.Close()
		set(false, "")
		wait(stop, 5*time.Second)
	}
}
