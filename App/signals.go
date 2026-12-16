package main

// LightingFX traffic lights: UK junction signals placed from OpenStreetMap, our own light models (no Asobo or
// Fenix files). Each pole runs the GB sequence (red, red+amber, green, amber) in one of three phases.
//
// The files in assets/signals are the MSFS SDK's compiled output (fspackagetool on the dev PC, built from
// LightingFX/models-src with LightingFX/tools/light_models.py and osm_traffic_signals.py), so the app writes the
// package itself and players don't need the SDK. Positions © OpenStreetMap contributors (ODbL).

import (
	"embed"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed all:assets/signals
var signalFiles embed.FS

const (
	signalsPkgName = "z-whiskeesfx-lightingfx-trafficlights"
	signalsDevPkg  = "z-whiskeesfx-lightingfx-models" // the SDK test build on the dev PC, replaced by this one
	signalsVersion = "0.1.0"
	SignalsNotice  = "Traffic light positions © OpenStreetMap contributors (ODbL)"
)

// signalAssets: the package's files, relative to its root ("scenery/whiskeesfx/modelLib.BGL", ...).
func signalAssets() []string {
	var rels []string
	fs.WalkDir(signalFiles, "assets/signals", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := p[len("assets/signals/"):]
		if rel != "README.txt" { // everything the SDK built, as it built it
			rels = append(rels, rel)
		}
		return nil
	})
	sort.Strings(rels)
	return rels
}

func signalsAvailable() bool {
	for _, r := range signalAssets() {
		if strings.HasSuffix(strings.ToLower(r), ".bgl") {
			return true
		}
	}
	return false
}

func installSignals(comm string) (int, error) {
	rels := signalAssets()
	if !signalsAvailable() {
		return 0, errf("This version of the app has no traffic lights in it yet.")
	}
	for _, p := range []string{signalsDevPkg, signalsPkgName} {
		if err := removeOurPkg(comm, p); err != nil {
			return 0, err
		}
	}
	root := filepath.Join(comm, signalsPkgName)
	var content []map[string]any
	for _, rel := range rels {
		b, _ := signalFiles.ReadFile("assets/signals/" + rel)
		dst := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return 0, err
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return 0, err
		}
		content = append(content, layoutEntry(root, path.Clean(rel)))
	}
	// after add-on airports, so an airport's exclusion area can't remove signals on roads beside it
	if err := writeManifest(root, "WhiskeesFX LightingFX - Traffic lights (UK)", signalsVersion, "SCENERY", content,
		map[string]any{"package_order_hint": "CUSTOM_AIRPORT",
			// what the SDK that compiled these BGLs (1.8.2) stamps on its own output
			"minimum_game_version": "1.9.37", "minimum_compatibility_version": "9.35.0.265"}); err != nil {
		return 0, err
	}
	return len(rels), nil
}

func removeSignals(comm string) error {
	for _, p := range []string{signalsDevPkg, signalsPkgName} {
		if err := removeOurPkg(comm, p); err != nil {
			return err
		}
	}
	return nil
}

func signalsInstalled(comm string) bool { return dirExists(filepath.Join(comm, signalsPkgName)) }
