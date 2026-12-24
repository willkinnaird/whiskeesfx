package main

// LightingFX world lights: road traffic headlights / tail lights and vehicle beacons, built on the user's PC from
// the sim's OWN light files (fs-base-effects-legacy\effects). Nothing from Asobo ships with WhiskeesFX.
//
// The values below are the ones tuned in the sim on 15 Dec 2026 (see LightingFX/tools/make_world_lights.py):
//   - headlights: the stock car headlight has glow 1 (barely drawn) and no MinProjSize, so cars vanish from the
//     air. A minimum on-screen size + glow makes road traffic read as white points; the light thrown on the road is
//     cut (intensity /3, 300 -> 80 m, no haze) so motorways don't wash out white.
//   - tail lights: red points with a minimum size.
//   - beacons: the rotating beacons only lit 2 m around them; blue is an LED blue (stock 0,0,255 renders navy) and
//     is also what the WhiskeesFX police light bar uses.
// The four sliders scale those tuned values (×1 = as tuned).

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const worldPkgName = "z-whiskeesfx-lightingfx-world"

type WorldSettings struct {
	Headlights  float64 `json:"headlights"`  // white points on cars (glow), ×1 = tuned
	RoadLight   float64 `json:"roadLight"`   // light the headlights throw on the road, ×1 = tuned
	TailLights  float64 `json:"tailLights"`  // red points (glow), ×1 = tuned
	Beacons     float64 `json:"beacons"`     // rotating beacons (glow and light), ×1 = tuned
	SimPackages string  `json:"simPackages"` // MSFS 2024 install Packages folder ("" = find it)
}

func defaultWorld() WorldSettings {
	return WorldSettings{Headlights: 1, RoadLight: 1, TailLights: 1, Beacons: 1}
}

func (s WorldSettings) norm() WorldSettings {
	d := defaultWorld()
	fix := func(v *float64, dv float64) {
		if *v <= 0 || *v > 3 || math.IsNaN(*v) {
			*v = dv
		}
	}
	fix(&s.Headlights, d.Headlights)
	fix(&s.RoadLight, d.RoadLight)
	fix(&s.TailLights, d.TailLights)
	fix(&s.Beacons, d.Beacons)
	return s
}

func (s WorldSettings) sig() string {
	b, _ := json.Marshal([]float64{s.Headlights, s.RoadLight, s.TailLights, s.Beacons})
	return fmt.Sprintf("%x", sha1.Sum(b))[:12]
}

// worldTweak: what changes in one stock file. Zero / nil = leave alone. slider says which slider scales it.
type worldTweak struct {
	File       string
	RGB        []int
	Glow       float64
	MinProj    float64
	Scale      float64
	Range      float64
	Intensity  float64
	Volumetric *float64
	Slider     string // headlights, tail, beacons
}

func f64(v float64) *float64 { return &v }

var worldTweaks = []worldTweak{
	{File: "LIGHT_ASOBO_vehicle_headlight_white.fx", RGB: []int{255, 244, 229}, Glow: 10, MinProj: 0.25, Scale: 0.20,
		Intensity: 15000, Range: 80, Volumetric: f64(0), Slider: "headlights"},
	{File: "LIGHT_ASOBO_vehicle_backlight_red.fx", Glow: 12, MinProj: 0.25, Scale: 0.20, Slider: "tail"},
	{File: "LIGHT_ASOBO_vehicle_gyrolight_orange.fx", Glow: 15, MinProj: 0.30, Range: 12, Slider: "beacons"},
	{File: "LIGHT_ASOBO_vehicle_gyrolight_blue.fx", RGB: []int{40, 110, 255}, Glow: 40, MinProj: 0.45, Range: 22,
		Intensity: 160000, Slider: "beacons"},
	{File: "LIGHT_ASOBO_vehicle_gyrolight_red.fx", Glow: 15, MinProj: 0.30, Range: 12, Slider: "beacons"},
	{File: "LIGHT_ASOBO_Gyrophare.fx", Glow: 15, MinProj: 0.30, Slider: "beacons"},
}

// fxSetKey sets key=value in [section], adding it at the end of the section if missing. Keeps the file's line endings.
func fxSetKey(text, section, key, value string) (string, bool) {
	nl := "\n"
	if strings.Contains(text, "\r\n") {
		nl = "\r\n"
	}
	hdr := regexp.MustCompile(`(?m)^\[` + regexp.QuoteMeta(section) + `\][ \t]*\r?$`)
	m := hdr.FindStringIndex(text)
	if m == nil {
		return text, false
	}
	start := m[1]
	end := len(text)
	if n := regexp.MustCompile(`(?m)^\[`).FindStringIndex(text[start:]); n != nil {
		end = start + n[0]
	}
	body := text[start:end]
	line := key + "=" + value
	kre := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `[ \t]*=[^\r\n]*`)
	if kre.MatchString(body) {
		done := false
		body = kre.ReplaceAllStringFunc(body, func(s string) string {
			if done {
				return s
			}
			done = true
			return line
		})
	} else {
		trimmed := strings.TrimRight(body, "\r\n")
		tail := nl
		if end < len(text) {
			tail = nl + nl
		}
		body = trimmed + nl + line + tail
	}
	return text[:start] + body + text[end:], true
}

var worldColourLine = regexp.MustCompile(`(?m)^(Color (?:Start|End)=)([^\r\n]*)`)

func worldColour(text string, rgb []int, glow float64) string {
	return worldColourLine.ReplaceAllStringFunc(text, func(l string) string {
		m := worldColourLine.FindStringSubmatch(l)
		vals := strings.Split(m[2], ",")
		for i := range vals {
			vals[i] = strings.TrimSpace(vals[i])
		}
		if len(vals) < 4 {
			return l
		}
		if len(rgb) == 3 {
			for i := 0; i < 3; i++ {
				vals[i] = fmt.Sprint(rgb[i])
			}
		}
		if glow > 0 {
			vals[3] = lfxNum(glow)
		}
		return m[1] + strings.Join(vals, ", ")
	})
}

// worldFx: the changed copy of one stock file at these slider settings.
func worldFx(src string, t worldTweak, s WorldSettings) string {
	glowMul, lightMul := 1.0, 1.0
	switch t.Slider {
	case "headlights":
		glowMul, lightMul = s.Headlights, s.RoadLight
	case "tail":
		glowMul = s.TailLights
	case "beacons":
		glowMul, lightMul = s.Beacons, s.Beacons
	}
	out := worldColour(src, t.RGB, t.Glow*glowMul)
	if t.MinProj > 0 {
		out, _ = fxSetKey(out, "ParticleAttributes.0", "MinProjSize", " "+lfxNum(t.MinProj))
	}
	if t.Scale > 0 {
		v := lfxNum(t.Scale) + ", " + lfxNum(t.Scale)
		out, _ = fxSetKey(out, "Particle.0", "X Scale", v)
		out, _ = fxSetKey(out, "Particle.0", "Y Scale", v)
	}
	intensity := t.Intensity
	if intensity == 0 && lightMul != 1 {
		if m := regexp.MustCompile(`(?m)^Intensity=([0-9.]+)`).FindStringSubmatch(src); m != nil {
			fmt.Sscan(m[1], &intensity)
		}
	}
	if intensity > 0 {
		out, _ = fxSetKey(out, "LightAttributes.0", "Intensity", lfxNum(intensity*lightMul))
	}
	if t.Volumetric != nil {
		out, _ = fxSetKey(out, "LightAttributes.0", "Volumetric", lfxNum(*t.Volumetric))
	}
	if t.Range > 0 {
		out, _ = fxSetKey(out, "LightAttributes.0", "Range", lfxNum(t.Range))
	}
	return out
}

// simPackagesCandidates: where MSFS 2024's own (non-streamed) packages may be.
func simPackagesCandidates(override string) []string {
	var c []string
	if override != "" {
		c = append(c, override)
	}
	steamRoots := []string{filepath.Join(os.Getenv("ProgramFiles(x86)"), "Steam"), `C:\Program Files (x86)\Steam`, `C:\Program Files\Steam`}
	libs := map[string]bool{}
	for _, r := range steamRoots {
		libs[r] = true
		if b, err := os.ReadFile(filepath.Join(r, "steamapps", "libraryfolders.vdf")); err == nil {
			for _, m := range regexp.MustCompile(`"path"\s+"([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
				libs[strings.ReplaceAll(m[1], `\\`, `\`)] = true
			}
		}
	}
	for l := range libs {
		c = append(c, filepath.Join(l, "steamapps", "common", "MSFS2024", "Packages"))
	}
	for _, d := range []string{"C", "D", "E", "F"} {
		c = append(c, d+`:\XboxGames\Microsoft Flight Simulator 2024\Content\Packages`)
	}
	return c
}

func findSimPackages(override string) string {
	for _, p := range simPackagesCandidates(override) {
		if dirExists(filepath.Join(p, "fs-base-effects-legacy", "effects")) {
			return p
		}
	}
	return ""
}

type WorldReport struct {
	When  string   `json:"when"`
	Files int      `json:"files"`
	Lines []string `json:"lines"`
}

type worldRecord struct {
	Sig string `json:"sig"`
}

const worldRecordFile = "whiskeesfx-world.json"

func buildWorldLights(comm, simPkgs string, s WorldSettings) (*WorldReport, error) {
	s = s.norm()
	src := filepath.Join(simPkgs, "fs-base-effects-legacy", "effects")
	if !dirExists(src) {
		return nil, fmt.Errorf("MSFS 2024's own light files weren't found (looked for %s)", src)
	}
	root := filepath.Join(comm, worldPkgName)
	if dirExists(root) {
		if err := removeWorldLights(comm); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "effects"), 0o755); err != nil {
		return nil, err
	}
	rep := &WorldReport{When: time.Now().Format("15:04")}
	var content []map[string]any
	for _, t := range worldTweaks {
		b, err := os.ReadFile(filepath.Join(src, t.File))
		if err != nil {
			rep.Lines = append(rep.Lines, "not in this sim: "+t.File)
			continue
		}
		dst := filepath.Join(root, "effects", t.File)
		if err := os.WriteFile(dst, []byte(worldFx(string(b), t, s)), 0o644); err != nil {
			return nil, err
		}
		content = append(content, layoutEntry(root, "effects/"+t.File))
		rep.Files++
	}
	if rep.Files == 0 {
		os.RemoveAll(root)
		return nil, fmt.Errorf("none of the sim's vehicle light files were found in %s", src)
	}
	rec, _ := json.Marshal(worldRecord{Sig: s.sig()})
	os.WriteFile(filepath.Join(root, worldRecordFile), rec, 0o644)
	if err := writeManifest(root, "WhiskeesFX LightingFX - World lights", "0.2.0", "MISC", content); err != nil {
		return nil, err
	}
	rep.Lines = append(rep.Lines, fmt.Sprintf("headlights ×%s, road ×%s, tail ×%s, beacons ×%s",
		lfxNum(s.Headlights), lfxNum(s.RoadLight), lfxNum(s.TailLights), lfxNum(s.Beacons)))
	return rep, nil
}

func layoutEntry(root, rel string) map[string]any {
	st, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return map[string]any{"path": rel, "size": 0, "date": 0}
	}
	return map[string]any{"path": rel, "size": st.Size(), "date": st.ModTime().UnixNano()/100 + 116444736000000000}
}

// writeManifest: MSFS 2024 manifest (the builder fields matter: without them lights load as 2020 and flood) + layout.
func writeManifest(root, title, version, ctype string, content []map[string]any, extra ...map[string]any) error {
	man := map[string]any{
		"dependencies": []any{}, "content_type": ctype, "title": title, "manufacturer": "", "creator": "WhiskeesFX",
		"package_version": version, "minimum_game_version": "1.0.0",
		"minimum_compatibility_version": "9.21.0.251", "export_type": "Community", "builder": "Microsoft Flight Simulator 2024",
		"release_notes": map[string]any{"neutral": map[string]any{"LastUpdate": "", "OlderHistory": ""}},
	}
	for _, e := range extra {
		for k, v := range e {
			man[k] = v
		}
	}
	mb, _ := json.MarshalIndent(man, "", "  ")
	if err := os.WriteFile(filepath.Join(root, "manifest.json"), mb, 0o644); err != nil {
		return err
	}
	lb, _ := json.MarshalIndent(map[string]any{"content": content}, "", "  ")
	return os.WriteFile(filepath.Join(root, "layout.json"), lb, 0o644)
}

// removeOurPkg deletes a Community package only if WhiskeesFX made it.
func removeOurPkg(comm, name string) error {
	root := filepath.Join(comm, name)
	if !dirExists(root) {
		dropSwitchedOff(comm, name)
		return nil
	}
	if !ourPkg(root) {
		return fmt.Errorf("%s exists but wasn't made by WhiskeesFX, so it was left alone", root)
	}
	dropSwitchedOff(comm, name) // a copy switched off on the Frame rate page goes too
	return os.RemoveAll(root)
}

// ourPkg: a package folder WhiskeesFX made (its manifest says so).
func ourPkg(root string) bool {
	mb, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	return err == nil && strings.Contains(strings.ReplaceAll(string(mb), " ", ""), `"creator":"WhiskeesFX"`)
}

func removeWorldLights(comm string) error { return removeOurPkg(comm, worldPkgName) }

func installedWorldSig(comm string) (string, bool) {
	root := filepath.Join(comm, worldPkgName)
	if !dirExists(root) {
		return "", false
	}
	var r worldRecord
	if b, err := os.ReadFile(filepath.Join(root, worldRecordFile)); err == nil {
		json.Unmarshal(b, &r)
	}
	return r.Sig, true
}

type WorldView struct {
	Settings    WorldSettings       `json:"settings"`
	SimPackages string              `json:"simPackages"` // found install folder ("" = not found)
	Installed   bool                `json:"installed"`
	NeedsBuild  bool                `json:"needsBuild"`
	Report      *WorldReport        `json:"report"`
	Packs       map[string]PackView `json:"packs"` // ready-made packages: signals, airport, sky (prebuilt.go)
	AI          AITrafficView       `json:"ai"`    // FSLTL / FS Traffic lights (aitraffic.go)
}

// worldView: caller holds a.mu.
func (a *App) worldView() WorldView {
	s := a.cfg.World.norm()
	v := WorldView{Settings: s, SimPackages: findSimPackages(s.SimPackages), Report: a.worldReport}
	sig, ok := installedWorldSig(a.cfg.Community)
	v.Installed = ok
	v.NeedsBuild = !ok || sig != s.sig()
	v.Packs = packViews(a.cfg.Community)
	v.AI = aiTrafficView(a.cfg.Community, a.cfg.AIParked)
	return v
}
