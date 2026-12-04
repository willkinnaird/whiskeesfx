package main

import (
	"math"
	"os"
	"testing"
)

// world position of each engine point on the left engine (engine 0), the way the module places it
func engineWorld(a *App, p *Profile) map[string][3]float64 {
	b, _ := os.ReadFile("../VisualFX/visualfx.ini")
	a.source = ParseIni(string(b))
	f := a.settingsFor(p)
	applyOffsetAdjust(f)
	out := map[string][3]float64{}
	var c [3]float64
	pvs := a.pointViews(p, f)
	for _, v := range pvs {
		if v.ID == "engine_centre" {
			c = v.Value
		}
	}
	for _, v := range pvs {
		if v.Anchor != "engines" {
			continue
		}
		out[v.ID] = [3]float64{-(c[0] + v.Dot[0]), c[1] + v.Dot[1], c[2] + v.Dot[2]}
	}
	// and an effect that hangs off the intake lip
	s, _ := effective(f, "effect.intake_fog", "offset")
	o := parseVec(s)
	out["intake_fog effect"] = [3]float64{-(c[0] + o[0]), c[1] + o[1], c[2] + o[2]}
	return out
}

func TestEnginePointsIndependent(t *testing.T) {
	p, err := loadProfile("profiles/fenix-a320-iae-sharklets.ini", false)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{}
	a.active = p
	before := engineWorld(a, p)
	for axis, d := range []float64{0.3, -0.25, 0.5} {
		b, _ := os.ReadFile("../VisualFX/visualfx.ini")
		a.source = ParseIni(string(b))
		f := a.settingsFor(p)
		applyOffsetAdjust(f)
		if err := a.movePoint(p, f, "engine_centre", axis, d, nil); err != nil {
			t.Fatal(err)
		}
	}
	after := engineWorld(a, p)
	for id, w := range before {
		if id == "engine_centre" {
			continue
		}
		for k := 0; k < 3; k++ {
			if math.Abs(after[id][k]-w[k]) > 0.002 {
				t.Errorf("%s moved with the engine centre: %v -> %v", id, w, after[id])
			}
		}
	}
	if math.Abs(after["engine_centre"][2]-before["engine_centre"][2]-0.5) > 0.002 {
		t.Errorf("centre didn't move: %v -> %v", before["engine_centre"], after["engine_centre"])
	}
	// top and bottom are separate: moving the top leaves the bottom
	b, _ := os.ReadFile("../VisualFX/visualfx.ini")
	a.source = ParseIni(string(b))
	f := a.settingsFor(p)
	a.movePoint(p, f, "engine_top", 1, 0.2, nil)
	after2 := engineWorld(a, p)
	if math.Abs(after2["engine_bottom"][1]-after["engine_bottom"][1]) > 0.002 || math.Abs(after2["engine_top"][1]-after["engine_top"][1]-0.2) > 0.002 {
		t.Errorf("top/bottom not independent: top %v->%v bottom %v->%v", after["engine_top"], after2["engine_top"], after["engine_bottom"], after2["engine_bottom"])
	}
}
