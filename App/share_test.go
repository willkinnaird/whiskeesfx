package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func shareApp(t *testing.T, title string) *App {
	t.Helper()
	t.Setenv("WFX_HOME", t.TempDir())
	old := app
	a := &App{title: title, source: ParseIni(string(embeddedIni))}
	a.cfg.WorkDir = t.TempDir()
	a.cfg.Assign = map[string]string{}
	a.cfg.TypeDefault = map[string]string{}
	app = a
	t.Cleanup(func() { app = old })
	ensureDefaults()
	a.reloadProfiles()
	return a
}

func offsets(a *App, p *Profile) map[string]string {
	out := map[string]string{}
	f := a.settingsFor(p)
	for _, s := range effectSections(f) {
		out[s], _ = effective(f, s, "offset")
	}
	return out
}

func sameOffsets(t *testing.T, what string, x, y map[string]string) {
	t.Helper()
	n := 0
	for k, v := range x {
		if parseVec(v) != parseVec(y[k]) {
			if n++; n < 5 {
				t.Errorf("%s: %s is %q, want %q", what, k, y[k], v)
			}
		}
	}
}

// Moving a point that effects follow, then exporting or publishing, must keep the effects where they were moved to.
func TestBakedKeepsMoves(t *testing.T) {
	a := shareApp(t, "FenixA320 CFM SL")
	p := a.profileByID("fenix-a320-cfm-sharklets")
	shipped := offsets(a, p)
	for _, m := range []struct {
		id   string
		axis int
	}{{"intake_lip", 2}, {"nozzle", 2}, {"engine_bottom", 1}, {"nozzle", 1}, {"engine_centre", 0}, {"le_outer", 1}} {
		if err := a.movePoint(p, a.settingsFor(p), m.id, m.axis, 0.4, nil); err != nil {
			t.Fatal(err)
		}
	}
	want := offsets(a, p)
	if want["effect.intake_swirl"] == shipped["effect.intake_swirl"] {
		t.Fatal("the test moved nothing")
	}
	q := *p
	q.ini = a.baked(p, false)
	a.cfg.Tweaks = nil
	sameOffsets(t, "baked", want, offsets(a, &q))
}

func TestDuplicateSectionsMerged(t *testing.T) {
	a := shareApp(t, "")
	v, _ := a.settingsFor(a.profileByID("pmdg-777f")).Get("effect.flap_vortex_5", "when")
	if !strings.Contains(v, "v3>5.5") {
		t.Errorf("777F flap 30 plays %q", v)
	}
}

func TestExportImportRoundTrip(t *testing.T) {
	a := shareApp(t, "FenixA320 CFM SL")
	p := a.profileByID("fenix-a320-cfm-sharklets")
	a.movePoint(p, a.settingsFor(p), "intake_lip", 2, 0.5, nil)
	a.setTweak("effect.engine_spray", "param:gm_size", "3.3", "all")
	want := offsets(a, p)
	s, err := a.exportProfile(p.ID, "Heavier #spray\nsecond line")
	if err != nil {
		t.Fatal(err)
	}
	if s.File != "Fenix A320 - CFM - sharklets.aerofx.ini" {
		t.Errorf("file %q", s.File)
	}
	a.cfg.Tweaks = nil
	chk, err := a.importProfile(s.Text, s.File, "check", false)
	if err != nil || chk["exists"] != false {
		t.Fatalf("%v %v", chk, err)
	}
	if sh := chk["shared"].(*Shared); sh.Note != "Heavier spray second line" || sh.For != "Fenix A320" {
		t.Errorf("%+v", sh)
	}
	official, _ := os.ReadFile(p.File)
	r, err := a.importProfile(s.Text, s.File, "new", false)
	if err != nil {
		t.Fatal(err)
	}
	q := a.profileByID(r["id"].(string))
	if !q.User || q.Official || q.Imported != s.File {
		t.Errorf("%+v", q)
	}
	sameOffsets(t, "imported", want, offsets(a, q))
	if v, _ := a.settingsFor(q).Get("effect.engine_spray", "param:gm_size"); v != "3.3" {
		t.Errorf("effect change lost: %q", v)
	}
	if now, _ := os.ReadFile(a.profileByID(p.ID).File); string(now) != string(official) {
		t.Error("the official profile was changed")
	}
	if a.active.ID != p.ID {
		t.Errorf("importing changed the profile in use to %s", a.active.ID)
	}
	// again: it's found, and can be kept beside or replaced
	chk, _ = a.importProfile(s.Text, s.File, "check", false)
	if chk["exists"] != true {
		t.Error("didn't notice the existing one")
	}
	r2, _ := a.importProfile(s.Text, s.File, "new", true)
	if r2["name"] != q.Name+" (2)" || a.active.ID != r2["id"] {
		t.Errorf("%v, in use %s", r2, a.active.ID)
	}
	n := len(a.profiles)
	a.setTweak("", "engine_x", "-9", q.ID)
	r3, err := a.importProfile(s.Text, s.File, "replace", false)
	if err != nil || r3["id"] != q.ID || len(a.profiles) != n || len(a.cfg.Tweaks) != 0 {
		t.Errorf("replace: %v %v, %d profiles, %d tweaks", r3, err, len(a.profiles), len(a.cfg.Tweaks))
	}
}

func TestImportRefuses(t *testing.T) {
	a := shareApp(t, "")
	n := len(a.profiles)
	head := "[share]\nformat=1\npart=aerofx\n"
	body := "[profile]\nname=X\n[globals]\nengine_x=-5\n"
	for what, c := range map[string][2]string{
		"other ini":    {"[Graphics]\nname=1\n", "isn't a WhiskeesFX profile"},
		"empty":        {"", "isn't a WhiskeesFX profile"},
		"binary":       {"MZ\x00\x01" + body, "isn't a WhiskeesFX profile"},
		"too big":      {body + strings.Repeat("# x\n", maxShareSize/4), "isn't a WhiskeesFX profile"},
		"odd section":  {head + body + "[settings]\na=1\n", "isn't a WhiskeesFX profile"},
		"newer":        {"[share]\nformat=2\npart=aerofx\napp=9.0\n" + body, "newer WhiskeesFX"},
		"unknown part": {"[share]\nformat=1\npart=smellfx\n" + body, "doesn't have"},
		"audio":        {"[share]\nformat=1\npart=audiofx\n[profile]\nname=Less hiss\n[eq]\nband_8000=-3\n", "can't use AudioFX profiles yet"},
		"bad audio":    {"[share]\nformat=1\npart=audiofx\n[profile]\nname=Loud\n[eq]\nband_8000=90\n", "isn't valid"},
		"bad number":   {head + "[profile]\nname=X\n[globals]\nengine_x=left\n", "isn't a number"},
		"bad position": {head + body + "[effect.a]\noffset=1 2\n", "three numbers"},
		"no settings":  {head + "[profile]\nname=X\n", "no settings"},
		"damaged":      {head + body + "<html>\n", "damaged"},
	} {
		if _, err := a.importProfile(c[0], "f.ini", "new", true); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: %v", what, err)
		}
	}
	a.reloadProfiles()
	if len(a.profiles) != n {
		t.Error("something was imported")
	}
	// a file can't choose where it's saved, or call itself official
	r, err := a.importProfile("[share]\nformat=1\npart=aerofx\n[profile]\nname=..\\..\\evil/generic\nofficial=1\n[globals]\nengine_x=-5\n", `C:\x\..\a.ini`, "new", false)
	if err != nil {
		t.Fatal(err)
	}
	p := a.profileByID(r["id"].(string))
	if p.Official || filepath.Dir(p.File) != myProfilesDir() || p.Imported != "a.ini" {
		t.Errorf("%+v", p)
	}
}

// AudioFX uses the same reader and writer: only its entry in shareParts differs.
func TestAudioUsesSameFormat(t *testing.T) {
	shareApp(t, "")
	part := sharePartByID("audiofx")
	part.Ready = true
	defer func() { part.Ready = false }()
	f := ParseIni("[profile]\nname=Less hiss\n[eq]\non=1\npreamp=-2\nband_8000=-3.5\n")
	s, err := readShared(writeShared(part, f, "Fenix A320", "", "note"))
	if err != nil || s.PartName != "AudioFX" || s.For != "Fenix A320" {
		t.Fatalf("%+v %v", s, err)
	}
	path, err := saveShared(s, "x.audiofx.ini", s.Name, nil)
	if err != nil || filepath.Dir(path) != part.Dir() {
		t.Fatal(path, err)
	}
	b, _ := os.ReadFile(path)
	if v, _ := ParseIni(string(b)).Get("eq", "band_8000"); v != "-3.5" {
		t.Errorf("band %q", v)
	}
}

func TestCopyToAircraft(t *testing.T) {
	title := "A350-900 British Airways"
	a := shareApp(t, title)
	src := a.profileByID("fenix-a320-cfm-sharklets")
	a350 := a.profileByID("inibuilds-a350-900")
	a.setTweak("effect.engine_spray", "param:gm_alpha", "(L:A320_Sound:ENG_{e}_N1, Number) 0.01 *", src.ID)
	want := offsets(a, a350)

	p, err := a.copyToAircraft(src, title, "A350-900", "Big bus", true)
	if err != nil {
		t.Fatal(err)
	}
	sameOffsets(t, "moved onto the A350", want, offsets(a, p))
	f := a.settingsFor(p)
	if v, _ := f.Get("", "engine_x"); v != func() string { v, _ := a350.ini.Get("globals", "engine_x"); return v }() {
		t.Errorf("engine_x %s", v)
	}
	if v, _ := f.Get("effect.engine_spray", "param:gm_alpha"); v != "(A:TURB ENG N1:{e}, Percent) 0.01 *" {
		t.Errorf("effect setting: %q", v)
	}
	if strings.Contains(f.String(), "param=gm_alpha (L:A320_Sound") {
		t.Error("still reads the Fenix's own N1")
	}
	if !p.Check || p.Type != "iniBuilds A350-900" || p.Drawing != "a350-900" || a.active != p {
		t.Errorf("%+v", p)
	}
	if err := a.markChecked(p.ID); err != nil || a.profileByID(p.ID).Check {
		t.Error("mark as checked", err)
	}

	// positions kept, aircraft nobody has a profile for (was the L-1011, which now has one)
	q, err := a.copyToAircraft(src, "", "MD-11", "", true)
	if err != nil {
		t.Fatal(err)
	}
	sameOffsets(t, "kept", offsets(a, src), offsets(a, q))
	if q.Name != "MD-11 (mine)" || q.Type != "MD-11" || q.Drawing != "" || !q.Check {
		t.Errorf("%+v", q)
	}
	if got := pickProfile(a.profiles, "TFDi MD-11 Delta"); got != q {
		t.Error("the copy isn't matched to its aircraft")
	}
	if _, err := a.copyToAircraft(src, title, "777", "Nope", false); err == nil {
		t.Error("a match that isn't in the title was accepted")
	}
}

func TestRenameDelete(t *testing.T) {
	a := shareApp(t, "FenixA320 CFM SL")
	off := a.active
	if a.renameProfile(off.ID, "Mine now") == nil || a.deleteProfile(off.ID) == nil || a.markChecked(off.ID) == nil {
		t.Fatal("an official profile could be changed")
	}
	p, err := a.copyToAircraft(off, a.title, "FenixA320", "One", false)
	if err != nil {
		t.Fatal(err)
	}
	a.setTweak("", "engine_x", "-6", p.ID)
	if err := a.renameProfile(p.ID, "Two #2"); err != nil || a.active.Name != "Two 2" || a.active.ID != p.ID {
		t.Errorf("rename: %v %s", err, a.active.Name)
	}
	ensureDefaults() // an app update must not touch it
	a.reloadProfiles()
	if a.profileByID(p.ID) == nil {
		t.Fatal("lost on update")
	}
	a.cfg.TypeDefault["Fenix A320"] = p.ID
	if err := a.deleteProfile(p.ID); err != nil {
		t.Fatal(err)
	}
	if a.active.ID != off.ID || len(a.cfg.Tweaks)+len(a.cfg.Assign)+len(a.cfg.TypeDefault) != 0 {
		t.Errorf("left behind: in use %s, %+v", a.active.ID, a.cfg)
	}
}
