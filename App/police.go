package main

// LightingFX police light bar: our own Community package (no Asobo or Fenix files in it). It adds an invisible
// ground vehicle, WFX_Police_Lightbar, carrying two of the sim's blue rotating beacons (SimAttachments
// Gyrolight_blue) on a car roof line. Spawned at the same spot as a default white car it makes a police car;
// the beacon colour and brightness come from LIGHT_ASOBO_vehicle_gyrolight_blue.fx in the world lights package.
//
// The files in assets/police are the MSFS SDK's compiled output (fspackagetool, 15 Dec 2026): plain text, so the
// app writes the package itself and players don't need the SDK.

import (
	"embed"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
)

//go:embed all:assets/police
var policeFiles embed.FS

const (
	policePkgName  = "z-whiskeesfx-lightingfx-police"
	policeTestPkg  = "z-whiskeesfx-police-test" // the hand-built test package from 15 Dec, replaced by this one
	PoliceBarTitle = "WFX_Police_Lightbar"
	PoliceCarTitle = "Microsoft_Car_EUR_04_White" // a default white car from the sim
	policeVersion  = "0.2.0"
)

func installPolice(comm string) (int, error) {
	if err := removeOurPkg(comm, policeTestPkg); err != nil {
		return 0, err
	}
	if err := removeOurPkg(comm, policePkgName); err != nil {
		return 0, err
	}
	root := filepath.Join(comm, policePkgName)
	var rels []string
	err := fs.WalkDir(policeFiles, "assets/police", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := p[len("assets/police/"):]
		b, _ := policeFiles.ReadFile(p)
		dst := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		rels = append(rels, rel)
		return os.WriteFile(dst, b, 0o644)
	})
	if err != nil {
		return 0, err
	}
	sort.Strings(rels)
	var content []map[string]any
	for _, r := range rels {
		content = append(content, layoutEntry(root, path.Clean(r)))
	}
	if err := writeManifest(root, "WhiskeesFX LightingFX - Police light bar", policeVersion, "SCENERY", content,
		map[string]any{"package_order_hint": "CUSTOM_SIMOBJECTS"}); err != nil {
		return 0, err
	}
	return len(rels), nil
}

func removePolice(comm string) error {
	if err := removeOurPkg(comm, policeTestPkg); err != nil {
		return err
	}
	return removeOurPkg(comm, policePkgName)
}

func policeInstalled(comm string) bool { return dirExists(filepath.Join(comm, policePkgName)) }
