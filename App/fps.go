package main

// LightingFX frame rate: switch our packages off and on without uninstalling them, and set how many parked aircraft
// get lights. Switched off, a package is moved out of Community into a folder beside it (same drive, so it's a quick
// rename), where the sim doesn't look; switched on, it's moved back. Either way it counts from the next sim start, and
// the sim must be closed, as it holds the package's files.

import (
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
)

// FpsItem: one thing that costs frame rate, as the Frame rate page shows it.
type FpsItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Cost  string `json:"cost"`  // what it adds to the scene, in a few words
	State string `json:"state"` // "on", "off" (switched off here) or "none" (not installed)
	pkgs  []string
}

func fpsItems() []FpsItem {
	return []FpsItem{
		{ID: "airport", Title: "Runway and taxiway lights", Cost: "A real light at every light fitting, for the pool of light on the ground. The most at big airports.",
			pkgs: []string{"z-whiskeesfx-lightingfx-airportlights"}},
		{ID: "signals", Title: "Traffic lights (UK)", Cost: "Models with lights at real junctions: a lot in towns and cities.",
			pkgs: []string{"z-whiskeesfx-lightingfx-trafficlights"}},
		{ID: "sky", Title: "Sky traffic (UK)", Cost: "Far-off aircraft lights in the sky at night. Light: they're only points of light.",
			pkgs: []string{"z-whiskeesfx-lightingfx-skytraffic"}},
		{ID: "emergency", Title: "Emergency vehicles", Cost: "About 1 in 190 road vehicles. Light.",
			pkgs: []string{"z-whiskeesfx-lightingfx-emergencyvehicles"}},
		{ID: "world", Title: "Car and road lights", Cost: "Changes to the sim's own lights. Costs about the same as the sim's.",
			pkgs: []string{worldPkgName}},
		{ID: "ai", Title: "Brighter AI aircraft lights", Cost: "Changes to FSLTL and FS Traffic's own lights. Costs about the same as theirs.",
			pkgs: []string{aiTrafficPkg}},
	}
}

func pausedDir(comm string) string {
	return filepath.Join(filepath.Dir(comm), "WhiskeesFX-switched-off")
}

func fpsView(comm string) []FpsItem {
	items := fpsItems()
	for i := range items {
		items[i].State = "none"
		for _, p := range items[i].pkgs {
			switch {
			case comm != "" && dirExists(filepath.Join(comm, p)):
				items[i].State = "on"
			case comm != "" && dirExists(filepath.Join(pausedDir(comm), p)) && items[i].State == "none":
				items[i].State = "off"
			}
		}
	}
	return items
}

// fpsSwitch moves an item's packages out of Community (off) or back in (on).
func fpsSwitch(comm, id string, on bool) error {
	if comm == "" {
		return errf("The Community folder isn't set.")
	}
	var it *FpsItem
	for _, x := range fpsItems() {
		if x.ID == id {
			x := x
			it = &x
		}
	}
	if it == nil {
		return errf("bad request")
	}
	if simRunning() {
		return errf("Close the sim first: it holds the files while it's open. This counts from the next time it starts.")
	}
	for _, p := range it.pkgs {
		in, out := filepath.Join(comm, p), filepath.Join(pausedDir(comm), p)
		from, to := in, out
		if on {
			from, to = out, in
		}
		if !dirExists(from) {
			continue
		}
		if !on {
			if _, err := os.Stat(filepath.Join(from, "manifest.json")); err != nil || !ourPkg(from) {
				return fmt.Errorf("%s wasn't made by WhiskeesFX, so it was left alone", p)
			}
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if dirExists(to) {
			os.RemoveAll(to) // an older copy: the one being moved is the one in use
		}
		if err := os.Rename(from, to); err != nil {
			return fmt.Errorf("Couldn't move %s: %v", p, err)
		}
	}
	return nil
}

// dropSwitchedOff deletes a switched-off copy: when the package is uninstalled, or installed afresh.
func dropSwitchedOff(comm, name string) {
	if comm != "" && ourPkg(filepath.Join(pausedDir(comm), name)) {
		os.RemoveAll(filepath.Join(pausedDir(comm), name))
	}
}

// How many parked aircraft get lights (parked_windows.go): each one is a whole extra aircraft in the scene.
var parkedMax atomic.Int32

var parkedChoices = []int{5, 10, 20}

func setParkedMax(n int) int {
	ok := false
	for _, c := range parkedChoices {
		ok = ok || c == n
	}
	if !ok {
		n = 10
	}
	parkedMax.Store(int32(n))
	return n
}
