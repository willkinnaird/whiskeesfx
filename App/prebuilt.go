package main

// LightingFX's ready-made packages: compiled on the dev PC with the MSFS SDK (fspackagetool), carried in the app
// as they came out, and written to Community on Install, so players don't need the SDK. All our own files: no Asobo
// or Fenix files are in them (the airport lights reuse the sim's light-model GUIDs so they replace the default
// ones, with our own models).
//
//   signals  UK traffic lights at real junctions (LightingFX/models-src). Positions © OpenStreetMap contributors.
//   airport  runway and taxiway lights: less glare, warm white, light on the pavement
//            (LightingFX/airport-src, tools/airport_lights.py)
//   sky      far-off aircraft lights over the UK (LightingFX/sky-src, tools/sky_lights.py, tools/sky_places.py)
//   emergency police cars, ambulances and fire engines in the road traffic: our own vehicles, and a Living World
//            config holding only the road traffic lists (LightingFX/emergency-src, tools/emergency_traffic.py)

import (
	"bytes"
	"embed"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed all:assets/signals all:assets/airport all:assets/sky all:assets/emergency
var prebuiltFiles embed.FS

type prebuilt struct {
	ID, Pkg, Title, Version string
	Dev                     []string // our own test builds from the dev PC, replaced by this one
	Type, Order             string   // manifest content_type and package_order_hint, as the SDK made them
}

var prebuilts = []prebuilt{
	{"signals", "z-whiskeesfx-lightingfx-trafficlights", "WhiskeesFX LightingFX - Traffic lights (UK)", "0.1.0",
		[]string{"z-whiskeesfx-lightingfx-models"}, "SCENERY", "CUSTOM_AIRPORT"},
	{"airport", "z-whiskeesfx-lightingfx-airportlights", "WhiskeesFX LightingFX - Airport lights", "0.1.0",
		[]string{"z-whiskeesfx-lightingfx-airport"}, "SCENERY", "CUSTOM_AIRPORT"},
	{"sky", "z-whiskeesfx-lightingfx-skytraffic", "WhiskeesFX LightingFX - Sky traffic (UK)", "0.1.0",
		[]string{"z-whiskeesfx-lightingfx-sky"}, "SCENERY", "CUSTOM_AIRPORT"},
	{"emergency", "z-whiskeesfx-lightingfx-emergencyvehicles", "WhiskeesFX LightingFX - Emergency vehicles", "0.1.0",
		[]string{"z-whiskeesfx-lightingfx-emergency"}, "MISC", "CUSTOM_WORLD_SCENERY"},
}

const SignalsNotice = "Traffic light positions © OpenStreetMap contributors (ODbL)"

func findPrebuilt(id string) (prebuilt, bool) {
	for _, p := range prebuilts {
		if p.ID == id {
			return p, true
		}
	}
	return prebuilt{}, false
}

// assets: the package's files, relative to its root ("scenery/whiskeesfx/modelLib.BGL", ...).
func (p prebuilt) assets() []string {
	var rels []string
	base := "assets/" + p.ID
	fs.WalkDir(prebuiltFiles, base, func(q string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if rel := q[len(base)+1:]; rel != "README.txt" { // everything the SDK built, as it built it
			rels = append(rels, rel)
		}
		return nil
	})
	sort.Strings(rels)
	return rels
}

// available: this app carries the package (a placeholder README alone doesn't count).
func (p prebuilt) available() bool {
	for _, r := range p.assets() {
		if strings.HasSuffix(strings.ToLower(r), ".bgl") {
			return true
		}
	}
	return false
}

func (p prebuilt) installed(comm string) bool { return dirExists(filepath.Join(comm, p.Pkg)) }

func (p prebuilt) install(comm string) (int, error) {
	if !p.available() {
		return 0, errf("This version of the app doesn't have that in it yet.")
	}
	if err := p.remove(comm); err != nil {
		return 0, err
	}
	root := filepath.Join(comm, p.Pkg)
	var content []map[string]any
	for _, rel := range p.assets() {
		b, _ := prebuiltFiles.ReadFile("assets/" + p.ID + "/" + rel)
		dst := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return 0, err
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return 0, err
		}
		content = append(content, layoutEntry(root, path.Clean(rel)))
	}
	// scenery loads after add-on airports, so an airport's exclusion area can't remove ours; versions as the SDK
	// (1.8.2) that compiled the files stamps them
	err := writeManifest(root, p.Title, p.Version, p.Type, content, map[string]any{"package_order_hint": p.Order,
		"minimum_game_version": "1.9.37", "minimum_compatibility_version": "9.35.0.265"})
	if err != nil {
		return 0, err
	}
	return len(content), nil
}

func (p prebuilt) remove(comm string) error {
	for _, name := range append([]string{p.Pkg}, p.Dev...) {
		if err := removeOurPkg(comm, name); err != nil {
			return err
		}
	}
	return nil
}

// stale: it's installed, but not as this app carries it (the app has been updated since).
func (p prebuilt) stale(comm string) bool {
	if comm == "" || !p.available() || !p.installed(comm) {
		return false
	}
	for _, rel := range p.assets() {
		want, _ := prebuiltFiles.ReadFile("assets/" + p.ID + "/" + rel)
		have, err := os.ReadFile(filepath.Join(comm, p.Pkg, filepath.FromSlash(rel)))
		if err != nil || !bytes.Equal(want, have) {
			return true
		}
	}
	return false
}

// refreshPacks brings installed packages up to date with this app. Only with the sim closed, as it holds their files.
func refreshPacks(comm string) {
	for _, p := range prebuilts {
		if !p.stale(comm) {
			continue
		}
		if _, err := p.install(comm); err != nil {
			logf("app", true, "Couldn't update %s: %v", p.Title, err)
		} else {
			logf("app", false, "Updated %s to the one in this version of the app", p.Title)
		}
	}
}

// Other airport-light mods replace the same default light models: only one of them can win.
var otherAirportLights = regexp.MustCompile(`(?i)photometric|light.?spill|airport.?light|runway.?light`)

func airportLightClashes(comm string) []string {
	var out []string
	entries, _ := os.ReadDir(comm)
	for _, e := range entries {
		n := e.Name()
		if strings.Contains(strings.ToLower(n), "whiskeesfx") || !otherAirportLights.MatchString(n) {
			continue
		}
		out = append(out, n)
	}
	return out
}

type PackView struct {
	Ready     bool     `json:"ready"`     // this app carries it
	Installed bool     `json:"installed"` // in Community
	Off       bool     `json:"off"`       // switched off on the Frame rate tab (fps.go)
	Clashes   []string `json:"clashes,omitempty"`
}

func packViews(comm string) map[string]PackView {
	out := map[string]PackView{}
	for _, p := range prebuilts {
		v := PackView{Ready: p.available(), Installed: p.installed(comm), Off: comm != "" && dirExists(filepath.Join(pausedDir(comm), p.Pkg))}
		if p.ID == "airport" {
			v.Clashes = airportLightClashes(comm)
		}
		out[p.ID] = v
	}
	return out
}

// Packages from features that have been taken out of the app (the police car test, v0.18.0 and before).
var retiredPkgs = []string{"z-whiskeesfx-lightingfx-police", "z-whiskeesfx-police-test"}

// removeRetired deletes them if WhiskeesFX made them. One that's in use (the sim is open) goes next time.
func removeRetired(comm string) {
	if comm == "" {
		return
	}
	for _, name := range retiredPkgs {
		if dirExists(filepath.Join(comm, name)) && removeOurPkg(comm, name) == nil {
			logf("app", false, "Removed %s: the police car test is no longer part of WhiskeesFX", name)
		}
	}
}
