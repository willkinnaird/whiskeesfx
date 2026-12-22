package main

// LightingFX AI traffic (FSLTL and FS Traffic):
//
//  1. Brighter lights: a Community package built on Install from the person's OWN copies of FSLTL's and FS Traffic's
//     nav, beacon and strobe effect files (we never ship theirs). It loads after them and replaces those files by name.
//     Their visible bulbs are drawn almost see-through (alpha 10-15 of 255): those go to 180, and the nav lights get a
//     bigger bulb, a coloured glow and more light on the wingtip (tuned in the sim on 21 Dec 2026, see
//     LightingFX/tools/ai_bulbs.py and ai_navboost.py, which this follows).
//  2. Parked aircraft lights (parked_windows.go): the sim makes parked traffic with its electrics off, so no switch
//     lights it. While the app runs it puts our own copy on top of each parked aircraft, lit, and takes it away the
//     moment the original starts to move.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	aiTrafficPkg     = "z-whiskeesfx-lightingfx-aitraffic"
	aiTrafficTitle   = "WhiskeesFX LightingFX - AI traffic lights"
	aiTrafficVersion = "0.1.0"
)

var aiNavSteps = []float64{3, 0.6} // what looked right in the sim: 3x brighter, then "a bit less"

var aiTrafficDev = []string{"z-whiskeesfx-lightingfx-aibulbs", "z-whiskeesfx-lightingfx-navbulbs"} // test builds

var (
	aiLightFile   = regexp.MustCompile(`(?i)^LIGHT_.*(nav|beacon|strobe).*\.fx$`)
	aiNavFile     = regexp.MustCompile(`(?i)_nav`)
	aiTrafficPkgs = regexp.MustCompile(`(?i)^(fsltl-traffic-base|justflight-fstraffic-module)$`)
	fxColour4All  = regexp.MustCompile(`(?im)^([ \t]*Color (?:Start|End)[ \t]*=[ \t]*)([0-9.]+)[ \t]*,[ \t]*([0-9.]+)[ \t]*,[ \t]*([0-9.]+)[ \t]*,[ \t]*([0-9.]+)`)
	fxMinProj     = regexp.MustCompile(`(?im)^([ \t]*MinProjSize[ \t]*=[ \t]*)([0-9.]+)`)
	fxScaleXY     = regexp.MustCompile(`(?m)^([XY] Scale=)([0-9.]+), ([0-9.]+)`)
	fxIntensity   = regexp.MustCompile(`(?m)^(Intensity[ \t]*=[ \t]*)([0-9.]+)`)
	fxSection     = regexp.MustCompile(`(?m)^\[`)
)

func fxf(v float64) string { return strconv.FormatFloat(v, 'g', 3, 64) }

func atof(s string) float64 { v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64); return v }

// aiSourceDirs: the effects folders of FSLTL and FS Traffic, in Community or the sim's own Official folders.
func aiSourceDirs(comm string) []string {
	var out []string
	roots := []string{comm}
	for _, o := range []string{"OneStore", "Steam"} {
		roots = append(roots, filepath.Join(filepath.Dir(comm), "Official", o))
	}
	for _, r := range roots {
		entries, _ := os.ReadDir(r)
		for _, e := range entries {
			if aiTrafficPkgs.MatchString(e.Name()) {
				if d := filepath.Join(r, e.Name(), "effects"); dirExists(d) {
					out = append(out, d)
				}
			}
		}
	}
	return out
}

// aiBulbs: bright but near see-through particles (the visible bulbs) made solid; their minimum size doubled.
func aiBulbs(src string) string {
	src = fxColour4All.ReplaceAllStringFunc(src, func(m string) string {
		p := fxColour4All.FindStringSubmatch(m)
		r, g, b, a := atof(p[2]), atof(p[3]), atof(p[4]), atof(p[5])
		if math.Max(r, math.Max(g, b)) >= 100 && a < 100 {
			a = 180
		}
		return fmt.Sprintf("%s%d, %d, %d, %d", p[1], int(r), int(g), int(b), int(a))
	})
	return fxMinProj.ReplaceAllStringFunc(src, func(m string) string {
		p := fxMinProj.FindStringSubmatch(m)
		return p[1] + fxf(atof(p[2])*2)
	})
}

// sections splits an .fx file at each "[Section]" line, keeping every byte.
func sections(src string) []string {
	idx := fxSection.FindAllStringIndex(src, -1)
	var out []string
	last := 0
	for _, i := range idx {
		if i[0] > last {
			out = append(out, src[last:i[0]])
		}
		last = i[0]
	}
	return append(out, src[last:])
}

func scaleXY(s string, k float64) string {
	return fxScaleXY.ReplaceAllStringFunc(s, func(m string) string {
		p := fxScaleXY.FindStringSubmatch(m)
		return p[1] + fxf(atof(p[2])*k) + ", " + fxf(atof(p[3])*k)
	})
}

func brightColour(s string) (r, g, b float64, ok bool) {
	if p := fxColour4All.FindStringSubmatch(s); p != nil {
		r, g, b = atof(p[2]), atof(p[3]), atof(p[4])
		return r, g, b, math.Max(r, math.Max(g, b)) >= 100
	}
	return 0, 0, 0, false
}

// aiNav: nav lights only. A bigger bulb that stays a clear point far off, the faint glow around it coloured like
// the bulb, more light on the wingtip (ai_navboost.py); then the two steps tried in the sim: x3, and "a bit less" x0.6.
func aiNav(src string) string {
	parts := sections(src)
	var br, bg, bb float64
	found := false
	for _, p := range parts {
		if r, g, b, ok := brightColour(p); ok {
			br, bg, bb, found = r, g, b, true
			break
		}
	}
	for i, p := range parts {
		switch {
		case strings.HasPrefix(p, "[ParticleAttributes"):
			if _, _, _, bright := brightColour(p); bright {
				p = fxMinProj.ReplaceAllStringFunc(p, func(m string) string {
					q := fxMinProj.FindStringSubmatch(m)
					return q[1] + fxf(atof(q[2])*2.5)
				})
				if i > 0 {
					parts[i-1] = scaleXY(parts[i-1], 1.5)
				}
			} else if found {
				p = fxColour4All.ReplaceAllString(p, fmt.Sprintf("${1}%d, %d, %d, 70", int(br), int(bg), int(bb)))
				p = fxMinProj.ReplaceAllStringFunc(p, func(m string) string {
					q := fxMinProj.FindStringSubmatch(m)
					return q[1] + fxf(math.Max(atof(q[2]), 0.15))
				})
			}
		case strings.HasPrefix(p, "[LightAttributes"):
			p = fxIntensity.ReplaceAllStringFunc(p, func(m string) string {
				q := fxIntensity.FindStringSubmatch(m)
				return q[1] + fxf(atof(q[2])*3)
			})
		}
		parts[i] = p
	}
	out := strings.Join(parts, "")
	for _, f := range aiNavSteps {
		out = aiMore(out, f)
	}
	return out
}

// aiMore: f x brighter. Light x f, particle alpha x f (at most 255), bulb and glow area x f.
func aiMore(src string, f float64) string {
	parts := sections(src)
	k := math.Sqrt(f)
	for i, p := range parts {
		switch {
		case strings.HasPrefix(p, "[ParticleAttributes"):
			p = fxColour4All.ReplaceAllStringFunc(p, func(m string) string {
				q := fxColour4All.FindStringSubmatch(m)
				return fmt.Sprintf("%s%s, %s, %s, %d", q[1], q[2], q[3], q[4], int(math.Min(255, math.Round(atof(q[5])*f))))
			})
			p = fxMinProj.ReplaceAllStringFunc(p, func(m string) string {
				q := fxMinProj.FindStringSubmatch(m)
				return q[1] + fxf(atof(q[2])*k)
			})
			if i > 0 {
				parts[i-1] = scaleXY(parts[i-1], k)
			}
		case strings.HasPrefix(p, "[LightAttributes"):
			p = fxIntensity.ReplaceAllStringFunc(p, func(m string) string {
				q := fxIntensity.FindStringSubmatch(m)
				return q[1] + fxf(atof(q[2])*f)
			})
		}
		parts[i] = p
	}
	return strings.Join(parts, "")
}

func buildAITraffic(comm string) (int, error) {
	srcs := aiSourceDirs(comm)
	if len(srcs) == 0 {
		return 0, errf("Neither FSLTL nor FS Traffic was found. Install one of them first.")
	}
	if err := removeAITraffic(comm); err != nil {
		return 0, err
	}
	root := filepath.Join(comm, aiTrafficPkg)
	files := map[string]string{} // name -> source (first found wins)
	for _, d := range srcs {
		entries, _ := os.ReadDir(d)
		for _, e := range entries {
			if !e.IsDir() && aiLightFile.MatchString(e.Name()) && files[e.Name()] == "" {
				files[e.Name()] = filepath.Join(d, e.Name())
			}
		}
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	if err := os.MkdirAll(filepath.Join(root, "effects"), 0o755); err != nil {
		return 0, err
	}
	var content []map[string]any
	for _, n := range names {
		b, err := os.ReadFile(files[n])
		if err != nil {
			return 0, err
		}
		s := aiBulbs(string(b))
		if aiNavFile.MatchString(n) {
			s = aiNav(s)
		}
		if err := os.WriteFile(filepath.Join(root, "effects", n), []byte(s), 0o644); err != nil {
			return 0, err
		}
		content = append(content, layoutEntry(root, "effects/"+n))
	}
	err := writeManifest(root, aiTrafficTitle, aiTrafficVersion, "MISC", content, map[string]any{"package_order_hint": "SIMOBJECTS_PATCH"})
	if err != nil {
		return 0, err
	}
	return len(content), nil
}

func removeAITraffic(comm string) error {
	for _, n := range append([]string{aiTrafficPkg}, aiTrafficDev...) {
		if err := removeOurPkg(comm, n); err != nil {
			return err
		}
	}
	return nil
}

const plBeaconOneIn = 15 // about 1 parked aircraft in 15 is getting ready to go: beacon on

// plBeaconFor: 1 for about 1 stand in plBeaconOneIn (stands about 10 m apart get different answers), else 0.
func plBeaconFor(lat, lon float64) int {
	h := uint32(2166136261)
	for _, v := range []int64{int64(math.Round(lat * 1e4)), int64(math.Round(lon * 1e4))} {
		for i := 0; i < 8; i++ {
			h = (h ^ uint32(v>>(8*i)&0xff)) * 16777619
		}
	}
	if h%plBeaconOneIn == 0 {
		return 1
	}
	return 0
}

type AITrafficView struct {
	Found     []string `json:"found"`     // "FSLTL", "FS Traffic"
	Installed bool     `json:"installed"` // brighter lights package
	Parked    bool     `json:"parked"`    // parked aircraft lights switched on
	Status    string   `json:"status"`
}

func aiTrafficView(comm string, parked bool) AITrafficView {
	v := AITrafficView{Installed: dirExists(filepath.Join(comm, aiTrafficPkg)), Parked: parked, Status: parkedLights.Status()}
	for _, d := range aiSourceDirs(comm) {
		n := "FS Traffic"
		if strings.Contains(strings.ToLower(d), "fsltl") {
			n = "FSLTL"
		}
		v.Found = append(v.Found, n)
	}
	return v
}

// Test builds from LightingFX's development that are finished with: removed once, when the sim isn't running.
var lfxLeftovers = []string{"z-whiskeesfx-lightingfx-fogglow", "z-whiskeesfx-lightingfx-wetground", "z-whiskeesfx-lightingfx-navbulbs"}

const lfxFogPreset = "WhiskeesFX Fog Test.WPR" // a weather preset written for a shelved fog test

func cleanLFXLeftovers(comm string) {
	if comm == "" {
		return
	}
	for _, n := range lfxLeftovers {
		removeOurPkg(comm, n) // leaves anything not made by WhiskeesFX alone
	}
	p := filepath.Join(filepath.Dir(filepath.Dir(comm)), "Weather", "Presets", lfxFogPreset) // ...\Microsoft Flight Simulator 2024\Weather\Presets
	if b, err := os.ReadFile(p); err == nil && strings.Contains(string(b), "WhiskeesFX") {
		os.Remove(p)
	}
}
