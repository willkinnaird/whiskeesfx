package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Balanced and Light ask for fewer particles from every effect that's playing, and nothing else changes.
func TestEffectDetail(t *testing.T) {
	base := "[preset.mist]\nparam=gm_rate 100\nparam=gm_alpha 0.5\n\n[effect.a]\npreset=mist\non=1\n\n[effect.b]\non=1\nparam=gm_rate (A:GROUND VELOCITY, knots) 2 *\nparam=gm_burst 50\n\n[effect.c]\non=0\nparam=gm_rate 100\n\n[effect.mark_x]\nparam=gm_rate 10\n"
	full := ParseIni(base)
	applyDetail(full, "")
	if full.String() != ParseIni(base).String() {
		t.Fatal("Full changed something")
	}
	f := ParseIni(base)
	applyDetail(f, "light")
	get := func(sec, k string) string { v, _ := f.Get(sec, "param:"+k); return v }
	if get("effect.a", "gm_rate") != "100 0.35 *" || !strings.HasPrefix(get("effect.a", "gm_alpha"), "0.5 1.5") {
		t.Errorf("a: %q %q", get("effect.a", "gm_rate"), get("effect.a", "gm_alpha"))
	}
	if get("effect.b", "gm_rate") != "(A:GROUND VELOCITY, knots) 2 * 0.35 *" || get("effect.b", "gm_burst") != "50 0.35 *" {
		t.Errorf("b: %q %q", get("effect.b", "gm_rate"), get("effect.b", "gm_burst"))
	}
	if get("effect.c", "gm_rate") != "100" || get("effect.mark_x", "gm_rate") != "10" {
		t.Error("an effect that's off, or a marker, was changed")
	}
	if v, _ := f.Get("preset.mist", "param:gm_rate"); v != "100" {
		t.Error("the preset itself changed")
	}
}

// The module is asked for a live status only while the window is open; the app waits longer for one while it isn't.
func TestAskForStatus(t *testing.T) {
	a := &App{}
	a.cfg.WorkDir = t.TempDir()
	defer func() { quietAfter = statusQuick }()
	a.askForStatus() // sys_other: the window always counts as open
	b, err := os.ReadFile(filepath.Join(a.cfg.WorkDir, "status_wanted.txt"))
	if err != nil || len(b) == 0 {
		t.Fatal("didn't ask", err)
	}
	quietAfter = statusSlow
	a.askForStatus()
	if quietAfter != statusSlow {
		t.Error("went quick before a fresh status came in")
	}
	a.statusMod = time.Now().Add(time.Second)
	a.askForStatus()
	if quietAfter != statusQuick {
		t.Error("didn't go quick after a fresh status")
	}
}
