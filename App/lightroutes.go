package main

// LightingFX: the page's requests (see lighting.go, world.go and prebuilt.go).

import (
	"net/http"
	"strings"
)

func lightRoutes(m *http.ServeMux, post func(path string, h func(r *http.Request) error)) {
	m.HandleFunc("/api/lighting", func(w http.ResponseWriter, r *http.Request) {
		app.mu.Lock()
		defer app.mu.Unlock()
		jsonOut(w, app.lightingView())
	})
	post("/api/lighting/settings", func(r *http.Request) error {
		var b LightingSettings
		if !readBody(r, &b) {
			return errf("bad request")
		}
		app.mu.Lock()
		defer app.mu.Unlock()
		cur := app.lightingSettings()
		for k, v := range b.Groups {
			if v >= 0 && v <= 4 { // 0 = off
				cur.Groups[k] = v
			}
		}
		cur.NoFlare, cur.BeamsOff, cur.Live, cur.ShowPots = b.NoFlare, b.BeamsOff, b.Live, b.ShowPots
		if b.SmallPoints >= 0.2 && b.SmallPoints <= 1.5 {
			cur.SmallPoints = b.SmallPoints
		}
		if b.Prefix == "z-" || b.Prefix == "aaa-" {
			cur.Prefix = b.Prefix
		}
		if b.Ceiling >= 1 && b.Ceiling <= 4 {
			cur.Ceiling = b.Ceiling
		}
		if b.Kelvin != nil {
			cur.Kelvin = map[string]float64{}
			for k, v := range b.Kelvin {
				if v == 0 || (v >= 1800 && v <= 10000) {
					cur.Kelvin[k] = v
				}
			}
		}
		if b.Glow != nil {
			cur.Glow = map[string]float64{}
			for k, v := range b.Glow {
				if v >= 0 && v <= 4 {
					cur.Glow[k] = v
				}
			}
		}
		if b.RGB != nil {
			cur.RGB = map[string]string{}
			for k, v := range b.RGB {
				if _, _, _, ok := parseHex(v); ok {
					cur.RGB[k] = strings.ToLower(v)
				}
			}
		}
		if b.Dimmers != nil {
			cur.Dimmers = map[string][]int{}
			for k, list := range b.Dimmers {
				for _, n := range list {
					if n >= 1 && n <= 99 {
						cur.Dimmers[k] = append(cur.Dimmers[k], n)
					}
				}
			}
		}
		cur.Built = nil // kept in the package, not the config
		app.cfg.Lighting = cur
		app.saveConfig()
		app.writeLights() // live sliders take effect within half a second
		return nil
	})
	post("/api/lighting/build", func(r *http.Request) error {
		app.mu.Lock()
		defer app.mu.Unlock()
		s := app.lightingSettings()
		rep, err := buildFenixLights(app.cfg.Community, s)
		if err != nil {
			return err
		}
		app.lightReport = rep
		logf("app", false, "Aircraft lights built: %d files. They load when the sim restarts", rep.Files)
		app.writeLights()
		return nil
	})
	post("/api/lighting/remove", func(r *http.Request) error {
		app.mu.Lock()
		defer app.mu.Unlock()
		app.lightReport = nil
		err := removeLightingPkgs(app.cfg.Community)
		app.writeLights() // no dimmers: the module gives every light back to the Fenix
		return err
	})
	// LightingFX car lights (see world.go)
	m.HandleFunc("/api/world", func(w http.ResponseWriter, r *http.Request) {
		app.mu.Lock()
		defer app.mu.Unlock()
		jsonOut(w, app.worldView())
	})
	post("/api/world/settings", func(r *http.Request) error {
		var b WorldSettings
		if !readBody(r, &b) {
			return errf("bad request")
		}
		app.mu.Lock()
		defer app.mu.Unlock()
		app.cfg.World = b.norm()
		app.saveConfig()
		return nil
	})
	post("/api/world/build", func(r *http.Request) error {
		app.mu.Lock()
		defer app.mu.Unlock()
		s := app.cfg.World.norm()
		sim := findSimPackages(s.SimPackages)
		if sim == "" {
			return errf("MSFS 2024's install folder wasn't found. Set it on LightingFX's Roads page.")
		}
		rep, err := buildWorldLights(app.cfg.Community, sim, s)
		if err != nil {
			return err
		}
		app.worldReport = rep
		logf("app", false, "Road and airport lights built: %d files. They load when the sim restarts", rep.Files)
		return nil
	})
	post("/api/world/remove", func(r *http.Request) error {
		app.mu.Lock()
		defer app.mu.Unlock()
		app.worldReport = nil
		return removeWorldLights(app.cfg.Community)
	})
	post("/api/pack/install", func(r *http.Request) error {
		var b struct{ ID string }
		readBody(r, &b)
		p, ok := findPrebuilt(b.ID)
		if !ok {
			return errf("bad request")
		}
		app.mu.Lock()
		defer app.mu.Unlock()
		n, err := p.install(app.cfg.Community)
		if err == nil {
			logf("app", false, "%s installed (%d files). It loads when the sim restarts", p.Title, n)
		}
		return err
	})
	post("/api/pack/remove", func(r *http.Request) error {
		var b struct{ ID string }
		readBody(r, &b)
		p, ok := findPrebuilt(b.ID)
		if !ok {
			return errf("bad request")
		}
		app.mu.Lock()
		defer app.mu.Unlock()
		return p.remove(app.cfg.Community)
	})
	post("/api/ai/install", func(r *http.Request) error {
		app.mu.Lock()
		defer app.mu.Unlock()
		_, err := buildAITraffic(app.cfg.Community)
		return err
	})
	post("/api/ai/remove", func(r *http.Request) error {
		app.mu.Lock()
		defer app.mu.Unlock()
		return removeAITraffic(app.cfg.Community)
	})
	// the Frame rate page (fps.go)
	m.HandleFunc("/api/fps", func(w http.ResponseWriter, r *http.Request) {
		app.mu.Lock()
		defer app.mu.Unlock()
		jsonOut(w, map[string]any{"items": fpsView(app.cfg.Community), "simOpen": simRunning(),
			"parked": map[string]any{"on": app.cfg.AIParked, "max": parkedMax.Load(), "choices": parkedChoices, "status": parkedLights.Status()}})
	})
	post("/api/fps/switch", func(r *http.Request) error {
		var b struct {
			ID string
			On bool
		}
		if !readBody(r, &b) {
			return errf("bad request")
		}
		app.mu.Lock()
		defer app.mu.Unlock()
		if err := fpsSwitch(app.cfg.Community, b.ID, b.On); err != nil {
			return err
		}
		logf("app", false, "Frame rate: %s switched %s (from the next sim start)", b.ID, map[bool]string{true: "on", false: "off"}[b.On])
		return nil
	})
	post("/api/ai/parkedmax", func(r *http.Request) error {
		var b struct{ N int }
		if !readBody(r, &b) {
			return errf("bad request")
		}
		app.mu.Lock()
		app.cfg.AIParkedMax = setParkedMax(b.N)
		app.saveConfig()
		app.mu.Unlock()
		return nil // the parked lights service drops the farthest copies if there are now too many
	})
	post("/api/ai/parked", func(r *http.Request) error {
		var b struct{ On bool }
		if !readBody(r, &b) {
			return errf("bad request")
		}
		app.mu.Lock()
		app.cfg.AIParked = b.On
		app.saveConfig()
		app.mu.Unlock()
		if b.On {
			parkedLights.Start()
		} else {
			parkedLights.Stop() // closing the connection takes our copies away
		}
		return nil
	})
}
