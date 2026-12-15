package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const strengthIni = "# g\n[effect.a]\non=1\nparam=gm_alpha 0.5\n"

func strengthApp(groups map[string]*GroupSetting) *Ini {
	a := &App{source: ParseIni(strengthIni), cfg: Config{Groups: groups}}
	f := a.source.Clone()
	a.applyGroups(f)
	return f
}

func TestZeroStrengthIsOff(t *testing.T) {
	for _, name := range []string{"*", "Other"} {
		f := strengthApp(map[string]*GroupSetting{name: {Strength: 0}})
		if v, _ := f.Get("effect.a", "on"); v != "0" {
			t.Errorf("%s at 0%%: on=%q", name, v)
		}
	}
	f := strengthApp(map[string]*GroupSetting{})
	if v, _ := f.Get("effect.a", "on"); v != "1" {
		t.Errorf("untouched group: on=%q", v)
	}
	f = strengthApp(map[string]*GroupSetting{"*": {Strength: 0.5}})
	if v, _ := f.Get("effect.a", "param:gm_alpha"); v != "0.5 0.5 *" {
		t.Errorf("half strength: %q", v)
	}
}

// A 0 saved by an older version played at 100%, so it becomes 100% once; a 0 saved from now on stays.
func TestOldZeroStrengthTidiedOnce(t *testing.T) {
	d := t.TempDir()
	t.Setenv("WFX_HOME", d)
	write := func(c map[string]any) {
		b, _ := json.Marshal(c)
		os.WriteFile(filepath.Join(d, "config.json"), b, 0644)
	}
	g := map[string]any{"*": map[string]any{"strength": 0}}
	a := &App{}
	write(map[string]any{"groups": g})
	a.load()
	if s := a.cfg.Groups["*"].Strength; s != 1 {
		t.Errorf("old 0 became %v", s)
	}
	a = &App{}
	write(map[string]any{"groups": g, "zeroIsZero": true})
	a.load()
	if s := a.cfg.Groups["*"].Strength; s != 0 {
		t.Errorf("new 0 became %v", s)
	}
}

func TestFindSuite(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"whiskeesfx-audiofx", "z-whiskeesfx-lightingfx-fenix", "z-whiskeesfx-police-test", "whiskeesfx-visualfx"} {
		os.MkdirAll(filepath.Join(d, n), 0755)
	}
	s := findSuite(d)
	if len(s["audiofx"]) != 1 || len(s["lightingfx"]) != 2 {
		t.Errorf("%+v", s)
	}
}
