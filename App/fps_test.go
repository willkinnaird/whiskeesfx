package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFpsSwitch(t *testing.T) {
	comm := filepath.Join(t.TempDir(), "Community")
	pkg := filepath.Join(comm, "z-whiskeesfx-lightingfx-skytraffic")
	os.MkdirAll(pkg, 0o755)
	os.WriteFile(filepath.Join(pkg, "manifest.json"), []byte(`{"creator": "WhiskeesFX"}`), 0o644)
	state := func() string {
		for _, it := range fpsView(comm) {
			if it.ID == "sky" {
				return it.State
			}
		}
		return "?"
	}
	if state() != "on" {
		t.Fatal("want on, got", state())
	}
	if err := fpsSwitch(comm, "sky", false); err != nil {
		t.Fatal(err)
	}
	if state() != "off" || dirExists(pkg) {
		t.Fatal("want off and out of Community, got", state())
	}
	if err := fpsSwitch(comm, "sky", true); err != nil {
		t.Fatal(err)
	}
	if state() != "on" || !dirExists(pkg) {
		t.Fatal("want on again, got", state())
	}
	// uninstalling while switched off removes the switched-off copy
	fpsSwitch(comm, "sky", false)
	removeOurPkg(comm, "z-whiskeesfx-lightingfx-skytraffic")
	if state() != "none" {
		t.Fatal("want none after uninstall, got", state())
	}
	// someone else's package is left alone
	other := filepath.Join(comm, "z-whiskeesfx-lightingfx-airportlights")
	os.MkdirAll(other, 0o755)
	os.WriteFile(filepath.Join(other, "manifest.json"), []byte(`{"creator": "Someone"}`), 0o644)
	if fpsSwitch(comm, "airport", false) == nil || !dirExists(other) {
		t.Fatal("moved a package WhiskeesFX didn't make")
	}
	if setParkedMax(7) != 10 || setParkedMax(20) != 20 || parkedMax.Load() != 20 {
		t.Fatal("parked max")
	}
}
