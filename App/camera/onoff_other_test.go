//go:build !windows

package camera

import (
	"runtime"
	"testing"
	"time"
)

func TestOnOff(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("WFX_CAM_FAKE", "1")
	a := New()
	if a.settings.On {
		t.Fatal("on by default")
	}
	before := runtime.NumGoroutine()
	a.Begin()
	if runtime.NumGoroutine() != before || a.Test("bump") == nil {
		t.Error("something runs while it's off")
	}
	for i := 0; i < 3; i++ {
		if err := a.SetOn(true); err != nil {
			t.Fatal(err)
		}
		time.Sleep(700 * time.Millisecond)
		f := lastFake
		f.mu.Lock()
		if f.n < 40 || f.most == 0 {
			t.Errorf("wrote %d times, moved %v", f.n, f.most)
		}
		f.mu.Unlock()
		if !LoadSettings().On {
			t.Error("not remembered")
		}
		a.SetOn(false)
		n := f.n
		time.Sleep(60 * time.Millisecond)
		if !f.closed || f.n != n || f.last != (Pose{}) {
			t.Error("the camera wasn't handed back")
		}
	}
	time.Sleep(50 * time.Millisecond)
	if g := runtime.NumGoroutine(); g > before {
		t.Errorf("%d goroutines left behind", g-before)
	}
}
