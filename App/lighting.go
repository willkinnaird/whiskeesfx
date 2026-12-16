package main

// LightingFX: aircraft light overrides.
//
// MSFS 2024 lets a Community package replace another package's files by copying their folder path. The Fenix
// A319/A320/A321 keep every exterior light in plain-text .fx files (common package), so we read the user's own
// copies, change only the light values and write them into a small override package. Nothing of Fenix's is
// shipped with WhiskeesFX: the package is generated on the user's PC from their installed files.
//
// What each setting changes in an .fx file (MSFS 2024 SDK, Light FX Properties):
//   Intensity  (candela)        x group multiplier
//   Range      (metres)         x sqrt(multiplier): Range only cuts the reach off, so it must grow with intensity
//   MinProjSize (sprite size far away)  x SmallPoints: smaller = sharper distant points instead of blobs
//   Volumetric: left at the Fenix's value. Setting 0 to hide clear-air beams made the lights much brighter
//   on the ground (seen 28 Nov 2026), so BeamsOff is kept off
//   ForceFlare=0 (no lens-flare starburst) when NoFlare
//
//   Color Start/End 4th value x Glow: brightness of the glow sprite you see on the aircraft (not the light it throws)
//   Color Start/End (light colour) set from a colour temperature, white lights only (nav red/green and the red
//   beacon keep their colours)
//
// The sim reads Community packages at start-up, so file changes need a full sim restart. Brightness can also be
// LIVE: every Fenix light is tied to a potentiometer (systems.cfg PotentiometerIndex) that the Fenix sets to 100 %
// when its switch is on, and the light shows intensity x potentiometer. With Live on, groups that have known
// potentiometers are built at the Ceiling (e.g. 2x stock) and visualfx.wasm (v14) scales the potentiometer to
// slider/ceiling while the light is on, from \work\lights.ini, which this file writes. Colour can't be live: no
// sim variable changes a light's colour, so colour changes need Build & install and a restart.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type LightingSettings struct {
	Groups      map[string]float64 `json:"groups"`      // light group -> intensity multiplier (1 = Fenix stock)
	NoFlare     bool               `json:"noFlare"`     // ForceFlare=0
	SmallPoints float64            `json:"smallPoints"` // MinProjSize multiplier (1 = stock)
	BeamsOff    bool               `json:"beamsOff"`    // Volumetric=0
	Prefix      string             `json:"prefix"`      // "z-" or "aaa-" (MSFS 2024 load order is disputed; z- worked for other light mods)
	Live        bool               `json:"live"`        // live brightness through the aircraft's light potentiometers
	Ceiling     float64            `json:"ceiling"`     // file brightness of live groups: sliders dim from here (2 = up to 2x stock)
	Kelvin      map[string]float64 `json:"kelvin"`      // light group -> colour temperature in K (0 or missing = Fenix stock colour)
	RGB         map[string]string  `json:"rgb"`         // light group -> exact colour "#rrggbb" (wins over Kelvin)
	Glow        map[string]float64 `json:"glow"`        // light group -> glow brightness (the visible sprite, 1 = Fenix)
	Dimmers     map[string][]int   `json:"dimmers"`     // light group -> potentiometer numbers
	ShowPots    bool               `json:"showPots"`    // list every potentiometer that's on in status.txt (to find numbers)
	Built       *BuiltLights       `json:"built,omitempty"`
}

// BuiltLights records what the installed package was built with, so the app knows what a slider can do live and
// when a restart is needed.
type BuiltLights struct {
	Sig     string             `json:"sig"`     // file-affecting settings
	Ceiling float64            `json:"ceiling"` // 0 = no live groups
	Live    map[string]float64 `json:"live"`    // group -> brightness in the files (live groups only)
}

// lightGroups: order shown in the app, the name parts that select each group's files, and the default multiplier.
var lightGroups = []struct {
	ID, Label string
	Match     []string
	Default   float64
}{
	{"landing", "Landing lights", []string{"Landing_Wing", "Landing_Nose"}, 1},
	{"taxi", "Taxi and wing lights", []string{"Taxi"}, 1},
	{"turnoff", "Runway turn-off lights", []string{"TurnOff"}, 1},
	{"strobe", "Strobes", []string{"Strobe"}, 1},
	{"beacon", "Beacons", []string{"Beacon"}, 1},
	{"nav", "Navigation lights", []string{"Navigation"}, 1},
	{"logo", "Logo lights", []string{"Logo"}, 1},
}

// Potentiometers from the Fenix systems.cfg files (A319/A320/A321 common + A320 packages, read 28 Nov 2026):
//
//	landing   25 left wing, 26 right wing, 24 nose        taxi     23 (shared with the wing lights, see below)
//	turn-off  14, 21                                       strobes  18 wing + tail, 28 wing secondary
//	beacon    15 (the lower beacon's C3/C4 glow is on 3, which the cockpit also uses: left alone)
//	nav       16, 17                                       logo     19, 20
//
// Strobes and beacons flash by switching their potentiometer: each flash is a fresh "light on" that the module scales.
var defaultDimmers = map[string][]int{
	"landing": {25, 26, 24}, "taxi": {23}, "turnoff": {14, 21}, "strobe": {18, 28},
	"beacon": {15}, "nav": {16, 17}, "logo": {19, 20},
}

// Files that share a live group's potentiometer without being part of the group: the short-range glow around the
// wing landing lights (25/26) and the wing lights (23, the same potentiometer as the taxi light). When the group is
// live they're built at the ceiling too, so everything on that potentiometer is exactly stock at x1 and moves with
// the slider. Only their brightness changes.
var companionOf = []struct {
	re    *regexp.Regexp
	group string
}{
	{regexp.MustCompile(`Landing_Wing(_IAE)?(_R)?_C\d`), "landing"},
	{regexp.MustCompile(`^FNX32[01]_Light_(LED_)?Wing_.*C\d+\.fx$|^FNX3(19|21)_Light_Wing_.*C\d+\.fx$`), "taxi"},
}

// stockWhenLive: files in a group whose potentiometer isn't the group's (scaling them would touch something else).
var stockWhenLive = regexp.MustCompile(`Beacon_Lower_C[34]`)

// filePlan: which group a light file belongs to, the brightness to build it at, and whether only its brightness
// changes (companions). ok=false: leave the file out (stock).
func filePlan(name string, s LightingSettings) (group string, mult float64, onlyBrightness bool, ok bool) {
	if !strings.HasSuffix(strings.ToLower(name), ".fx") {
		return "", 0, false, false
	}
	if g := lightGroupOf(name); g != "" {
		if s.isLive(g) && stockWhenLive.MatchString(name) {
			return g, 1, false, true
		}
		return g, s.fileMult(g), false, true
	}
	for _, c := range companionOf {
		if c.re.MatchString(name) && s.isLive(c.group) && s.fileMult(c.group) != 1 {
			return c.group, s.fileMult(c.group), true, true
		}
	}
	return "", 0, false, false
}

// colourSlots: what can be recoloured. White-light groups change only their white-ish colour lines and can use a
// colour temperature; nav and beacon change every colour line of their own files (exact colour only).
// Colour values also carry brightness in the Fenix files (the strobes are 90,90,90), so a new colour keeps each
// line's original peak: #ffffff = the Fenix's own brightness, a darker pick = dimmer.
type colourSlot struct {
	ID, Group, Label, Stock string
	Match                   *regexp.Regexp // nil = every file of the group
	AllLines                bool           // false = white-ish lines only (min channel >= 80)
}

var colourSlots = []colourSlot{
	{"landing", "landing", "", "#ffffff", nil, false},
	{"taxi", "taxi", "", "#ffffff", nil, false},
	{"turnoff", "turnoff", "", "#ffffff", nil, false},
	{"strobe", "strobe", "", "#ffffff", nil, false},
	{"logo", "logo", "", "#ffffff", nil, false},
	{"beacon", "beacon", "Red", "#ff0100", nil, true},
	{"nav_red", "nav", "Left", "#ff0000", regexp.MustCompile(`Navigation_Left`), true},
	{"nav_green", "nav", "Right", "#02ff00", regexp.MustCompile(`Navigation_Right`), true},
	{"nav_white", "nav", "Tail", "#ffffff", regexp.MustCompile(`Navigation_Tail`), true},
}

// colourable: groups with a colour-temperature choice (white lights).
var colourable = map[string]bool{"landing": true, "taxi": true, "turnoff": true, "strobe": true, "logo": true}

func slotFor(name, group string) *colourSlot {
	for i := range colourSlots {
		c := &colourSlots[i]
		if c.Group == group && (c.Match == nil || c.Match.MatchString(name)) {
			return c
		}
	}
	return nil
}

func defaultLighting() LightingSettings {
	g := map[string]float64{}
	for _, d := range lightGroups {
		g[d.ID] = d.Default
	}
	dm := map[string][]int{}
	for k, v := range defaultDimmers {
		dm[k] = append([]int(nil), v...)
	}
	return LightingSettings{Groups: g, NoFlare: true, SmallPoints: 0.5, BeamsOff: false, Prefix: "z-",
		Live: true, Ceiling: 2, Kelvin: map[string]float64{}, RGB: map[string]string{}, Glow: map[string]float64{}, Dimmers: dm}
}

// isLive: this group's brightness is set through its potentiometers rather than the files.
func (s LightingSettings) isLive(id string) bool {
	return s.Live && s.Ceiling > 0 && len(s.Dimmers[id]) > 0
}

// fileMult: the brightness written into the group's .fx files.
//
// Live groups are built at the slider value but never below x1 (the Fenix's exact numbers): the potentiometer
// isn't linear (28 Nov 2026: x2 files at 50 % looked like x2, while 0-1 % removed the light), so x1 must never
// depend on it. Sliders below x1 dim live from stock; above x1 the files are rebuilt at that brightness.
func (s LightingSettings) fileMult(id string) float64 {
	m, ok := s.Groups[id]
	if !ok || m < 0 {
		m = 1
	}
	if s.isLive(id) && m < 1 {
		return 1
	}
	return m
}

// fileSigMult: what a group contributes to the files' signature. A live group only needs a rebuild when its
// slider goes above what's installed, which needsBuild checks separately.
func (s LightingSettings) fileSigMult(id string) string {
	if s.isLive(id) {
		return "live"
	}
	return lfxNum(s.fileMult(id))
}

// glowOf: glow brightness of a group (1 = Fenix).
func (s LightingSettings) glowOf(id string) float64 {
	if v, ok := s.Glow[id]; ok && v >= 0 {
		return v
	}
	return 1
}

// fileSig: everything that changes the files. Different from the installed package = Build & install needed.
func (s LightingSettings) fileSig() string {
	var b strings.Builder
	for _, d := range lightGroups {
		fmt.Fprintf(&b, "%s=%s/%s;", d.ID, s.fileSigMult(d.ID), lfxNum(s.glowOf(d.ID)))
	}
	for _, c := range colourSlots {
		if r, g, bl, ok := s.colourOf(c.ID); ok {
			fmt.Fprintf(&b, "%s#%02x%02x%02x;", c.ID, r, g, bl)
		}
	}
	fmt.Fprintf(&b, "f%v b%v p%s %s", s.NoFlare, s.BeamsOff, lfxNum(s.SmallPoints), s.Prefix)
	return b.String()
}

// kelvinRGB: colour of a light at a colour temperature (Tanner Helland's fit of the black-body curve),
// e.g. 2700 K sodium-warm halogen, 4000 K neutral LED, 5600 K daylight LED, 6500 K cold white.
func kelvinRGB(k float64) (int, int, int) {
	t := math.Max(1000, math.Min(40000, k)) / 100
	var r, g, b float64
	if t <= 66 {
		r = 255
		g = 99.4708025861*math.Log(t) - 161.1195681661
	} else {
		r = 329.698727446 * math.Pow(t-60, -0.1332047592)
		g = 288.1221695283 * math.Pow(t-60, -0.0755148492)
	}
	switch {
	case t >= 66:
		b = 255
	case t <= 19:
		b = 0
	default:
		b = 138.5177312231*math.Log(t-10) - 305.0447927307
	}
	c := func(v float64) int { return int(math.Round(math.Max(0, math.Min(255, v)))) }
	return c(r), c(g), c(b)
}

var fxColour = regexp.MustCompile(`(?im)^([ \t]*Color (?:Start|End)[ \t]*=[ \t]*)(\d+)[ \t]*,[ \t]*(\d+)[ \t]*,[ \t]*(\d+)`)

// parseHex reads "#rrggbb".
func parseHex(h string) (int, int, int, bool) {
	h = strings.TrimPrefix(strings.TrimSpace(h), "#")
	if len(h) != 6 {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return int(v >> 16), int(v >> 8 & 255), int(v & 255), true
}

// colourOf: the colour a slot is built with (ok=false: the Fenix's own).
func (s LightingSettings) colourOf(id string) (int, int, int, bool) {
	if r, g, b, ok := parseHex(s.RGB[id]); ok {
		return r, g, b, true
	}
	if k := s.Kelvin[id]; k > 0 && colourable[id] {
		r, g, b := kelvinRGB(k)
		return r, g, b, true
	}
	return 0, 0, 0, false
}

// recolour sets every white-ish Color Start/End to the colour temperature (red, green and other coloured lights
// are left alone), keeping each line's peak brightness. The 4th value stays.
func recolour(src string, kelvin float64) string {
	if kelvin <= 0 {
		return src
	}
	r, g, b := kelvinRGB(kelvin)
	return recolourRGB(src, r, g, b, false)
}

// recolourRGB: new colour on each Color Start/End line, scaled so its brightest channel matches the line's
// original brightest channel (the Fenix uses dimmer colours for dimmer lights). allLines=false skips coloured
// lines (any channel below 80).
var fxColour4 = regexp.MustCompile(`(?im)^([ \t]*Color (?:Start|End)[ \t]*=[ \t]*\d+[ \t]*,[ \t]*\d+[ \t]*,[ \t]*\d+[ \t]*,[ \t]*)([0-9.]+)`)

// scaleGlow multiplies the 4th Color Start/End value: how bright the glow sprite is drawn.
func scaleGlow(src string, glow float64) string {
	if glow < 0 || glow == 1 {
		return src
	}
	return fxColour4.ReplaceAllStringFunc(src, func(m string) string {
		p := fxColour4.FindStringSubmatch(m)
		v, err := strconv.ParseFloat(p[2], 64)
		if err != nil {
			return m
		}
		return p[1] + lfxNum(v*glow)
	})
}

func recolourRGB(src string, r, g, b int, allLines bool) string {
	return fxColour.ReplaceAllStringFunc(src, func(m string) string {
		p := fxColour.FindStringSubmatch(m)
		cr, _ := strconv.Atoi(p[2])
		cg, _ := strconv.Atoi(p[3])
		cb, _ := strconv.Atoi(p[4])
		if !allLines && (cr < 80 || cg < 80 || cb < 80) {
			return m
		}
		peak := float64(max(cr, cg, cb)) / 255
		sc := func(v int) int { return int(math.Round(float64(v) * peak)) }
		return fmt.Sprintf("%s%d, %d, %d", p[1], sc(r), sc(g), sc(b))
	})
}

const lightingPkgBase = "whiskeesfx-lightingfx-fenix"
const builtFile = "whiskeesfx-lighting.json" // BuiltLights of the installed package (not in layout.json: the sim ignores it)
const fenixFxVPath = "SimObjects/Airplanes/FNX_32X/common/effects"

// fixtureGlow: the short-range "_C<n>" lights that only glow on the wing/nacelle round each fixture. Left at stock,
// except the nose landing lights and lower beacon, whose _C files are the real beams.
var fixtureGlow = regexp.MustCompile(`_Wing(_IAE)?(_[LR])?_C\d|Wing_(CFM|IAE)(_L)?(_LED)?_C\d`)

func lightGroupOf(name string) string {
	if !strings.HasSuffix(strings.ToLower(name), ".fx") || fixtureGlow.MatchString(name) {
		return ""
	}
	for _, d := range lightGroups {
		for _, m := range d.Match {
			if strings.Contains(name, m) {
				return d.ID
			}
		}
	}
	return ""
}

func fenixEffectsDir(comm string) string {
	return filepath.Join(comm, "fnx-aircraft-a32x-common", filepath.FromSlash(fenixFxVPath))
}

var fxTexture = regexp.MustCompile(`(?im)^[ \t]*Texture[ \t]*=[ \t]*([^\r\n]+)`)

var fxKey = regexp.MustCompile(`(?im)^([ \t]*)(intensity|range|minprojsize|volumetric|forceflare)([ \t]*=[ \t]*)([-0-9.]+)`)

func lfxNum(v float64) string {
	s := strconv.FormatFloat(v, 'f', 6, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "-" {
		return "0"
	}
	return s
}

// transformFx changes only the light values of one .fx file. Line endings and everything else stay byte for byte.
func transformFx(src string, mult float64, s LightingSettings) string {
	out := fxKey.ReplaceAllStringFunc(src, func(m string) string {
		p := fxKey.FindStringSubmatch(m)
		v, err := strconv.ParseFloat(p[4], 64)
		if err != nil {
			return m
		}
		switch strings.ToLower(p[2]) {
		case "intensity":
			v *= mult
		case "range":
			v *= math.Sqrt(mult)
		case "minprojsize":
			if s.SmallPoints > 0 {
				v *= s.SmallPoints
			}
		case "volumetric":
			if s.BeamsOff {
				v = 0
			}
		case "forceflare":
			if s.NoFlare {
				v = 0
			}
		}
		return p[1] + p[2] + p[3] + lfxNum(v)
	})
	if s.NoFlare && !regexp.MustCompile(`(?im)^[ \t]*forceflare[ \t]*=`).MatchString(out) {
		nl := "\n"
		if strings.Contains(out, "\r\n") {
			nl = "\r\n"
		}
		// add it at the end of the [LightAttributes.0] block
		if i := strings.Index(strings.ToLower(out), "[lightattributes"); i >= 0 {
			j := strings.Index(out[i+1:], "\n[")
			if j < 0 {
				out = strings.TrimRight(out, "\r\n") + nl + "ForceFlare=0" + nl
			} else {
				at := i + 1 + j
				out = out[:at] + nl + "ForceFlare=0" + out[at:]
			}
		}
	}
	return out
}

type LightingReport struct {
	When     string   `json:"when"`
	Package  string   `json:"package"`
	Files    int      `json:"files"`
	Textures int      `json:"textures"`
	Lines    []string `json:"lines"`
}

// buildFenixLights writes the override package into the Community folder. It never touches Fenix's own folders.
func buildFenixLights(comm string, s LightingSettings) (*LightingReport, error) {
	src := fenixEffectsDir(comm)
	ents, err := os.ReadDir(src)
	if err != nil {
		return nil, fmt.Errorf("couldn't find the Fenix light files (%s): is the Fenix A32x installed in this Community folder?", src)
	}
	prefix := s.Prefix
	if prefix != "aaa-" {
		prefix = "z-"
	}
	name := prefix + lightingPkgBase
	root := filepath.Join(comm, name)
	if err := removeLightingPkgs(comm); err != nil {
		return nil, err
	}
	dst := filepath.Join(root, filepath.FromSlash(fenixFxVPath))
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return nil, err
	}
	type entry struct {
		Path string `json:"path"`
		Size int    `json:"size"`
		Date int64  `json:"date"`
	}
	var layout []entry
	wantTex := map[string]bool{}
	rep := &LightingReport{When: time.Now().Format("2 Jan 15:04"), Package: name}
	ft := (time.Now().Unix() + 11644473600) * 10000000 // Windows FILETIME
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		g, mult, onlyBright, ok := filePlan(e.Name(), s)
		if !ok {
			continue
		}
		b, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			continue
		}
		ts := s
		if onlyBright { // companions: brightness only, everything else stays Fenix's
			ts.NoFlare, ts.BeamsOff, ts.SmallPoints = false, false, 1
		}
		out := transformFx(string(b), mult, ts)
		if !onlyBright {
			out = scaleGlow(out, s.glowOf(g))
		}
		if sl := slotFor(e.Name(), g); sl != nil && !onlyBright {
			if cr, cg, cb, ok := s.colourOf(sl.ID); ok {
				out = recolourRGB(out, cr, cg, cb, sl.AllLines)
			}
		}
		if err := os.WriteFile(filepath.Join(dst, e.Name()), []byte(out), 0o644); err != nil {
			return nil, err
		}
		layout = append(layout, entry{fenixFxVPath + "/" + e.Name(), len(out), ft})
		if m := fxTexture.FindStringSubmatch(out); m != nil {
			wantTex[strings.ToUpper(strings.TrimSpace(m[1]))] = true
		}
	}
	// The light masks (Texture=...) live in the Fenix's effects\Texture folder. The sim looks for them next to
	// the .fx it loaded, so without copies here every light loses its beam/pool shape and floods at full
	// strength (28 Nov 2026: our package at stock intensity was far brighter than the plain Fenix).
	// Copied from the user's own Fenix install, like the .fx files.
	if len(layout) > 0 {
		texSrc := filepath.Join(src, "Texture")
		tents, _ := os.ReadDir(texSrc)
		for _, t := range tents {
			up := strings.ToUpper(t.Name())
			base := strings.TrimSuffix(strings.TrimSuffix(up, ".JSON"), ".KTX2")
			if t.IsDir() || !wantTex[base] {
				continue
			}
			b, err := os.ReadFile(filepath.Join(texSrc, t.Name()))
			if err != nil {
				continue
			}
			if err := os.MkdirAll(filepath.Join(dst, "Texture"), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(filepath.Join(dst, "Texture", t.Name()), b, 0o644); err != nil {
				return nil, err
			}
			layout = append(layout, entry{fenixFxVPath + "/Texture/" + t.Name(), len(b), ft})
			rep.Textures++
		}
	}
	if len(layout) == 0 {
		os.RemoveAll(root)
		return nil, fmt.Errorf("no Fenix exterior light files found in %s", src)
	}
	sort.Slice(layout, func(i, j int) bool { return layout[i].Path < layout[j].Path })
	total := 0
	for _, l := range layout {
		total += l.Size
	}
	lj, _ := json.MarshalIndent(map[string]any{"content": layout}, "", "  ")
	mj, _ := json.MarshalIndent(map[string]any{
		"dependencies": []any{}, "content_type": "MISC", "title": "WhiskeesFX LightingFX - Fenix exterior lights",
		"manufacturer": "", "creator": "WhiskeesFX", "package_version": "0.3.0", "minimum_game_version": "1.9.24",
		// Without these MSFS 2024 treats the package as a 2020 one and converts its lights with 2020's units:
		// byte-identical copies of the Fenix's .fx came out ~2.6x brighter (28 Nov 2026, measured screenshots).
		"minimum_compatibility_version": "9.21.0.251", "export_type": "Community", "builder": "Microsoft Flight Simulator 2024",
		"release_notes":      map[string]any{"neutral": map[string]string{"LastUpdate": "", "OlderHistory": ""}},
		"package_order_hint": "CUSTOM_SIMOBJECTS", "total_package_size": fmt.Sprintf("%020d", total),
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(root, "layout.json"), lj, 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(root, "manifest.json"), mj, 0o644); err != nil {
		return nil, err
	}
	// The build record lives in the package itself, so it's always the truth about what's installed (the
	// app's config can be saved by another copy of the app, e.g. an older one in the tray).
	if bj, err := json.MarshalIndent(builtRecord(s), "", "  "); err == nil {
		os.WriteFile(filepath.Join(root, builtFile), bj, 0o644)
	}
	rep.Files = len(layout) - rep.Textures
	for _, d := range lightGroups {
		l := fmt.Sprintf("%s ×%s", d.Label, lfxNum(s.fileMult(d.ID)))
		if s.isLive(d.ID) {
			l += " (live ceiling)"
		}
		if gl := s.glowOf(d.ID); gl != 1 {
			l += " glow ×" + lfxNum(gl)
		}
		for _, c := range colourSlots {
			if r, g, bl, ok := s.colourOf(c.ID); ok && c.Group == d.ID {
				l += fmt.Sprintf(" #%02x%02x%02x", r, g, bl)
			}
		}
		rep.Lines = append(rep.Lines, l)
	}
	if s.NoFlare {
		rep.Lines = append(rep.Lines, "Starbursts off")
	}
	if s.SmallPoints > 0 && s.SmallPoints != 1 {
		rep.Lines = append(rep.Lines, fmt.Sprintf("Distant points ×%s", lfxNum(s.SmallPoints)))
	}
	if s.BeamsOff {
		rep.Lines = append(rep.Lines, "Clear-air beams off")
	}
	return rep, nil
}

// removeLightingPkgs deletes our own override package (both load-order spellings). Only folders we made.
func removeLightingPkgs(comm string) error {
	for _, p := range []string{"z-", "aaa-"} {
		root := filepath.Join(comm, p+lightingPkgBase)
		if !dirExists(root) {
			continue
		}
		mb, err := os.ReadFile(filepath.Join(root, "manifest.json"))
		if err != nil || !strings.Contains(string(mb), `"creator": "WhiskeesFX"`) {
			return fmt.Errorf("%s exists but wasn't made by WhiskeesFX, so it was left alone", root)
		}
		if err := os.RemoveAll(root); err != nil {
			return err
		}
	}
	return nil
}

type LightingView struct {
	Settings   LightingSettings `json:"settings"`
	Groups     []map[string]any `json:"groups"`
	FenixFound bool             `json:"fenixFound"`
	Installed  string           `json:"installed"` // package folder name, "" = none
	Report     *LightingReport  `json:"report"`
	NeedsBuild bool             `json:"needsBuild"` // settings differ from the installed package
	Wasm       string           `json:"wasm"`       // what the module reports about the dimmers (status.txt)
	Pots       string           `json:"pots"`       // potentiometers that are on right now (when ShowPots)
	SimFresh   bool             `json:"simFresh"`
}

func (a *App) lightingSettings() LightingSettings {
	s := a.cfg.Lighting
	d := defaultLighting()
	if s.Groups == nil { // never saved: the recommended settings
		s = d
	}
	for k, v := range d.Groups {
		if _, ok := s.Groups[k]; !ok {
			s.Groups[k] = v
		}
	}
	if s.SmallPoints == 0 {
		s.SmallPoints = d.SmallPoints
	}
	if s.Prefix == "" {
		s.Prefix = d.Prefix
	}
	if s.Ceiling == 0 {
		s.Ceiling = d.Ceiling
	}
	if s.Kelvin == nil {
		s.Kelvin = map[string]float64{}
	}
	if s.RGB == nil {
		s.RGB = map[string]string{}
	}
	if s.Glow == nil {
		s.Glow = map[string]float64{}
	}
	s.Dimmers = d.Dimmers // the Fenix's own numbers (there's no UI to change them)
	s.Live = true         // always: sliders are live wherever a dimmer is known
	s.Built = a.installedBuilt()
	return s
}

// installedBuilt reads the build record from the installed package (nil = nothing installed, or a package
// built before live brightness, which needs Build & install once).
func (a *App) installedBuilt() *BuiltLights {
	name := a.lightingInstalled()
	if name == "" {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(a.cfg.Community, name, builtFile))
	if err != nil {
		return nil
	}
	var r BuiltLights
	if json.Unmarshal(b, &r) != nil || r.Sig == "" {
		return nil
	}
	return &r
}

// liveScale: the potentiometer scale for a live group against the INSTALLED package (0..1), ok=false if the
// group isn't live in the installed package.
func liveScale(s LightingSettings, id string) (float64, bool) {
	if s.Built == nil || !s.Live || len(s.Dimmers[id]) == 0 {
		return 0, false
	}
	top, ok := s.Built.Live[id]
	if !ok || top <= 0 {
		return 0, false
	}
	v := s.Groups[id] / top
	return math.Max(0, math.Min(1, v)), true
}

// lightsIni is \work\lights.ini for visualfx.wasm v14 (see its "live light dimmers" section).
func lightsIni(s LightingSettings, installed bool) string {
	var b strings.Builder
	b.WriteString("# Written by the WhiskeesFX app (LightingFX). Live light brightness: the module scales each listed\n")
	b.WriteString("# potentiometer while the aircraft has that light on. Changes here apply within half a second.\n")
	b.WriteString("aircraft = fenix, fnx\n")
	if s.ShowPots {
		b.WriteString("show = 1\n")
	}
	if installed {
		for _, d := range lightGroups {
			sc, ok := liveScale(s, d.ID)
			if !ok {
				continue
			}
			for _, n := range s.Dimmers[d.ID] {
				fmt.Fprintf(&b, "dimmer.%d = %.2f   # %s\n", n, sc, d.Label)
			}
		}
	}
	return b.String()
}

// writeLights updates lights.ini (caller holds a.mu). With no package installed it lists no dimmers, which makes
// the module hand every light back to the aircraft.
func (a *App) writeLights() {
	if a.cfg.WorkDir == "" || !dirExists(a.cfg.WorkDir) {
		return
	}
	s := a.lightingSettings()
	out := lightsIni(s, a.lightingInstalled() != "")
	p := filepath.Join(a.cfg.WorkDir, "lights.ini")
	if cur, err := os.ReadFile(p); err == nil && string(cur) == out {
		return
	}
	writeFileAtomic(p, []byte(out))
}

func (a *App) lightingInstalled() string {
	for _, p := range []string{"z-", "aaa-"} {
		if dirExists(filepath.Join(a.cfg.Community, p+lightingPkgBase)) {
			return p + lightingPkgBase
		}
	}
	return ""
}

// builtRecord: what a package built from s can do live.
func builtRecord(s LightingSettings) *BuiltLights {
	b := &BuiltLights{Sig: s.fileSig(), Live: map[string]float64{}}
	for _, d := range lightGroups {
		if s.isLive(d.ID) {
			m := s.fileMult(d.ID)
			b.Live[d.ID] = m
			if m > b.Ceiling {
				b.Ceiling = m
			}
		}
	}
	return b
}

// lightingView: caller holds a.mu.
func (a *App) lightingView() LightingView {
	v := LightingView{Settings: a.lightingSettings(), Report: a.lightReport}
	st := v.Settings
	_, err := os.Stat(fenixEffectsDir(a.cfg.Community))
	v.FenixFound = err == nil
	v.Installed = a.lightingInstalled()
	v.NeedsBuild = v.Installed == "" || st.Built == nil || st.Built.Sig != st.fileSig()
	if !v.NeedsBuild {
		for _, d := range lightGroups {
			if top, ok := st.Built.Live[d.ID]; st.isLive(d.ID) && (!ok || st.Groups[d.ID] > top+1e-6) {
				v.NeedsBuild = true // brighter than the installed files can go
			}
		}
	}
	for _, d := range lightGroups {
		g := map[string]any{"id": d.ID, "label": d.Label, "value": st.Groups[d.ID], "dimmers": st.Dimmers[d.ID],
			"colourable": colourable[d.ID], "kelvin": st.Kelvin[d.ID], "glow": st.glowOf(d.ID)}
		var slots []map[string]any
		for _, c := range colourSlots {
			if c.Group != d.ID {
				continue
			}
			sw := c.Stock
			if r, gg, bl, ok := st.colourOf(c.ID); ok {
				sw = fmt.Sprintf("#%02x%02x%02x", r, gg, bl)
			}
			slots = append(slots, map[string]any{"id": c.ID, "label": c.Label, "colour": sw, "custom": st.RGB[c.ID] != ""})
		}
		g["slots"] = slots
		if sc, ok := liveScale(st, d.ID); ok && v.Installed != "" {
			g["live"] = true
			g["scale"] = sc
			g["max"] = st.Built.Live[d.ID]
		}
		v.Groups = append(v.Groups, g)
	}
	// What the module says (status.txt): its dimmer lines and, if asked, the potentiometers that are on.
	if b, err := os.ReadFile(a.statusPath()); err == nil {
		txt := string(b)
		if i := strings.Index(txt, "\nlight dimmers"); i >= 0 {
			blk := txt[i+1:]
			if j := strings.Index(blk, "\n\n"); j >= 0 {
				blk = blk[:j]
			}
			for _, l := range strings.Split(blk, "\n") {
				if strings.HasPrefix(l, "potentiometers above 0:") {
					v.Pots = strings.TrimSpace(strings.TrimPrefix(l, "potentiometers above 0:"))
				} else if strings.TrimSpace(l) != "" {
					v.Wasm += strings.TrimSpace(l) + "\n"
				}
			}
		}
	}
	v.SimFresh = a.status.Fresh
	return v
}
