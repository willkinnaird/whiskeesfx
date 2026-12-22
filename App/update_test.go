package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// One release after another: packages wait while the sim is open, go in once it closes, and aren't fetched again if
// nothing in them has changed.
func TestUpdateWaitsForTheSimAndSkipsUnchanged(t *testing.T) {
	pack := func(name, ver string) []byte {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		w, _ := z.Create(name + "/manifest.json")
		w.Write([]byte(`{"package_version":"` + ver + `"}`))
		z.Close()
		return b.Bytes()
	}
	tag, modVer, modHash := "v1.0.0", "1.0.0", "aaa"
	fetched := map[string]int{}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Path)
		fetched[name]++
		switch name {
		case "latest":
			var as []map[string]string
			for _, n := range []string{"packages.json", "whiskeesfx-visualfx.zip", "whiskeesfx-aerofx-objects.zip"} {
				as = append(as, map[string]string{"name": n, "browser_download_url": srv.URL + "/" + n})
			}
			json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": as})
		case "packages.json":
			json.NewEncoder(w).Encode(map[string]string{"whiskeesfx-visualfx.zip": modHash, "whiskeesfx-aerofx-objects.zip": "wings"})
		default:
			v := "0.4.0"
			if strings.Contains(name, "visualfx") {
				v = modVer
			}
			w.Write(pack(strings.TrimSuffix(name, ".zip"), v))
		}
	}))
	defer srv.Close()
	oldBase, oldVer := apiBase, version
	apiBase, version = srv.URL, "v9.0.0" // newer than the release: the app itself stays
	defer func() { apiBase, version = oldBase, oldVer }()

	a := shareApp(t, "FenixA320 CFM SL")
	t.Setenv("WFX_HOME", t.TempDir())
	a.cfg.Community = t.TempDir()
	simFile := filepath.Join(t.TempDir(), "sim")
	t.Setenv("WFX_SIM_FILE", simFile)
	quiet := func(string) {}

	os.WriteFile(simFile, nil, 0644)
	if err := a.applyUpdate(quiet); err != nil {
		t.Fatal(err)
	}
	if a.cfg.PendingPkgs != "v1.0.0" || installedPackageVersion(a.cfg.Community, "whiskeesfx-visualfx") != "" {
		t.Fatal("packages went in while the sim was open", a.cfg.PendingPkgs)
	}
	os.Remove(simFile)
	a.installPendingPackages(quiet)
	if a.cfg.PendingPkgs != "" || installedPackageVersion(a.cfg.Community, "whiskeesfx-visualfx") != "1.0.0" || installedPackageVersion(a.cfg.Community, "whiskeesfx-aerofx-objects") != "0.4.0" {
		t.Fatal("packages didn't go in after the sim closed")
	}
	tag, modVer, modHash = "v1.1.0", "1.1.0", "bbb" // only the module changes
	if err := a.applyUpdate(quiet); err != nil {
		t.Fatal(err)
	}
	if installedPackageVersion(a.cfg.Community, "whiskeesfx-visualfx") != "1.1.0" || fetched["whiskeesfx-aerofx-objects.zip"] != 1 || fetched["whiskeesfx-visualfx.zip"] != 2 {
		t.Fatal("wrong packages fetched", fetched)
	}
	tag = "v1.2.0" // nothing changes
	if err := a.applyUpdate(quiet); err != nil || a.cfg.PendingPkgs != "" || fetched["whiskeesfx-visualfx.zip"] != 2 || a.cfg.Installed != "v1.2.0" {
		t.Fatal(err, a.cfg.PendingPkgs, fetched)
	}
}
