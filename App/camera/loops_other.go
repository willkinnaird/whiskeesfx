//go:build !windows

package camera

// Stand-ins so the app can be built and tested on Linux. WFX_CAM_FAKE=1 pretends an aircraft is taxiing.

import (
	"os"
	"sync"
	"time"
)

type fakeOutput struct {
	mu     sync.Mutex
	n      int
	last   Pose
	most   float64
	closed bool
}

var lastFake *fakeOutput

func (f *fakeOutput) Write(p Pose) {
	f.mu.Lock()
	f.n++
	f.last = p
	f.most = max(f.most, p.Y, -p.Y)
	f.mu.Unlock()
}
func (f *fakeOutput) Close() { f.mu.Lock(); f.last, f.closed = Pose{}, true; f.mu.Unlock() }

func openOutput() (output, error) { lastFake = &fakeOutput{}; return lastFake, nil }

func (a *Service) inputLoops() []func(chan struct{}) {
	if os.Getenv("WFX_CAM_FAKE") != "1" {
		return nil
	}
	return []func(chan struct{}){func(stop chan struct{}) {
		for !stopped(stop) {
			a.mu.Lock()
			a.connected, a.lastData, a.lastHead, a.tobiiOK, a.headDirect = true, time.Now(), time.Now(), true, true
			a.tel = Telemetry{OnGround: 1, GroundSpeedKt: 18, SurfaceType: 4, CameraState: 2}
			a.mu.Unlock()
			wait(stop, 20*time.Millisecond)
		}
	}}
}

func CheckTracking() TrackingStatus {
	if os.Getenv("WFX_CAM_FAKE") == "1" {
		return TrackingStatus{"ok", "MSFS is set up to take camera movement.", "/opentrack/modules", false}
	}
	return TrackingStatus{"error", npDLL + " isn't on this PC.", "", false}
}
func UseHook() error { return errMissing(npDLL) }
