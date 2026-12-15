package main

// The other parts of the suite that have a place in the app. AeroFX is the app's own pages; AudioFX and LightingFX
// each have a page that shows whether their packages are in the Community folder.

import (
	"os"
	"path/filepath"
	"strings"
)

type SuitePkg struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// suiteNames: what a part's package folders have in their names. LightingFX's emergency lights are still built as
// "z-whiskeesfx-police-test".
var suiteNames = map[string][]string{"audiofx": {"whiskeesfx-audiofx"}, "lightingfx": {"whiskeesfx-lightingfx", "whiskeesfx-police"}}

// findSuite lists the Community packages of each part, by folder name ("whiskeesfx-audiofx-...",
// "z-whiskeesfx-lightingfx-...").
func findSuite(community string) map[string][]SuitePkg {
	out := map[string][]SuitePkg{"audiofx": {}, "lightingfx": {}}
	entries, _ := os.ReadDir(community)
	for _, e := range entries {
		n := strings.ToLower(e.Name())
		for part, names := range suiteNames {
			for _, s := range names {
				// Stat, not e.IsDir: add-on managers put links in Community
				if strings.Contains(n, s) && dirExists(filepath.Join(community, e.Name())) {
					out[part] = append(out[part], SuitePkg{e.Name(), installedPackageVersion(community, e.Name())})
					break
				}
			}
		}
	}
	return out
}
