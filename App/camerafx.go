package main

// CameraFX inside the app: the page's requests, and telling it how far apart the aircraft's wheels are.
// The motion and head tracking themselves are in the camera folder.

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"whiskeesfx/camera"
)

var cam *camera.Service

func startCamera() {
	camera.Log = func(warn bool, text string) { logf("camera", warn, "%s", strings.TrimPrefix(text, "CameraFX: ")) }
	cam = camera.New()
	go cam.Begin() // looking for the old program and the DLLs mustn't hold the app up
}

func stopCamera() {
	if cam != nil {
		cam.End()
	}
}

// wheelbaseOf: nose gear to main gear from the profile in use, 0 if it doesn't say. Caller holds a.mu.
func (a *App) wheelbaseOf() float64 {
	if a.active == nil || a.active.Generic || a.source == nil {
		return 0
	}
	f := a.settingsFor(a.active)
	if f == nil {
		return 0
	}
	n, _ := f.Get("", "nose_gear_z")
	m, _ := f.Get("", "main_gear_z")
	nose, err1 := strconv.ParseFloat(n, 64)
	main, err2 := strconv.ParseFloat(m, 64)
	if d := nose - main; err1 == nil && err2 == nil && d > 1 && d < 40 {
		return d
	}
	return 0
}

func cameraRoutes(m *http.ServeMux, post func(path string, h func(r *http.Request) error)) {
	m.HandleFunc("/api/camera", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, cam.State()) })
	post("/api/camera/on", func(r *http.Request) error {
		var b struct{ On bool }
		if !readBody(r, &b) {
			return errf("bad request")
		}
		return cam.SetOn(b.On)
	})
	post("/api/camera/settings", func(r *http.Request) error {
		b, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		if err != nil {
			return err
		}
		return cam.Patch(b)
	})
	what := func(path string, do func(what string, clear bool) error) {
		post("/api/camera/"+path, func(r *http.Request) error {
			var b struct {
				What  string
				Clear bool
			}
			if !readBody(r, &b) {
				return errf("bad request")
			}
			return do(b.What, b.Clear)
		})
	}
	what("test", func(w string, _ bool) error { return cam.Test(w) })
	what("reset", func(w string, _ bool) error { return cam.Reset(w) })
	what("bind", cam.Bind)
	what("head", func(string, bool) error { cam.ToggleHead(); return nil })
	what("recenter", func(string, bool) error { cam.Recenter(); return nil })
	what("hook", func(string, bool) error { return cam.FixTracking() })
}
