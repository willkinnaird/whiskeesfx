package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A made-up light file in the sim's .fx layout (not a copy of any sim file).
const sampleVehicleFx = "[Library Effect]\r\nLifetime=5\r\n\r\n[Particle.0]\r\nLifetime=0.0, 0.0\r\nX Scale=0.3, 0.3\r\nY Scale=0.3, 0.3\r\n\r\n" +
	"[ParticleAttributes.0]\r\nBlend Mode=2\r\nColor Start=255, 255, 255, 1\r\nColor End=255, 255, 255, 1\r\nNearFade= 10.0\r\n\r\n" +
	"[LightAttributes.0]\r\nType=spot\r\nRange=300.0\r\nIntensity=40000\r\nVolumetric=1\r\nScatDir=0.0\r\n"

func fakeSim(t *testing.T) string {
	sim := t.TempDir()
	dir := filepath.Join(sim, "fs-base-effects-legacy", "effects")
	os.MkdirAll(dir, 0o755)
	for _, tw := range worldTweaks {
		os.WriteFile(filepath.Join(dir, tw.File), []byte(sampleVehicleFx), 0o644)
	}
	return sim
}

func TestWorldFxHeadlight(t *testing.T) {
	out := worldFx(sampleVehicleFx, worldTweaks[0], defaultWorld())
	for _, want := range []string{"Color Start=255, 244, 229, 10\r\n", "X Scale=0.2, 0.2\r\n", "MinProjSize= 0.25\r\n",
		"Intensity=15000\r\n", "Range=80\r\n", "Volumetric=0\r\n", "NearFade= 10.0\r\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Count(out, "\n") != strings.Count(out, "\r\n") {
		t.Error("line endings changed")
	}
	// MinProjSize goes inside [ParticleAttributes.0], before the next section
	pa := out[strings.Index(out, "[ParticleAttributes.0]"):strings.Index(out, "[LightAttributes.0]")]
	if !strings.Contains(pa, "MinProjSize") {
		t.Errorf("MinProjSize not in its section:\n%s", pa)
	}
}

func TestWorldSliders(t *testing.T) {
	s := defaultWorld()
	s.Headlights, s.RoadLight, s.Beacons = 2, 0.5, 0.5
	head := worldFx(sampleVehicleFx, worldTweaks[0], s)
	if !strings.Contains(head, "Color Start=255, 244, 229, 20\r\n") || !strings.Contains(head, "Intensity=7500\r\n") {
		t.Errorf("headlight sliders not applied:\n%s", head)
	}
	var blue worldTweak
	for _, tw := range worldTweaks {
		if strings.Contains(tw.File, "gyrolight_blue") {
			blue = tw
		}
	}
	b := worldFx(sampleVehicleFx, blue, s)
	if !strings.Contains(b, "Color Start=40, 110, 255, 20\r\n") || !strings.Contains(b, "Intensity=80000\r\n") {
		t.Errorf("beacon slider not applied:\n%s", b)
	}
	// a beacon without its own tuned intensity scales the stock one
	var orange worldTweak
	for _, tw := range worldTweaks {
		if strings.Contains(tw.File, "orange") {
			orange = tw
		}
	}
	if o := worldFx(sampleVehicleFx, orange, s); !strings.Contains(o, "Intensity=20000\r\n") {
		t.Errorf("stock intensity not scaled:\n%s", o)
	}
}

func TestBuildWorldPackage(t *testing.T) {
	comm := t.TempDir()
	rep, err := buildWorldLights(comm, fakeSim(t), defaultWorld())
	if err != nil {
		t.Fatal(err)
	}
	if rep.Files != len(worldTweaks) {
		t.Fatalf("files %d", rep.Files)
	}
	root := filepath.Join(comm, worldPkgName)
	var man map[string]any
	b, _ := os.ReadFile(filepath.Join(root, "manifest.json"))
	json.Unmarshal(b, &man)
	if man["builder"] != "Microsoft Flight Simulator 2024" || man["minimum_compatibility_version"] != "9.21.0.251" || man["creator"] != "WhiskeesFX" {
		t.Errorf("manifest %v", man)
	}
	var lay struct{ Content []map[string]any }
	b, _ = os.ReadFile(filepath.Join(root, "layout.json"))
	json.Unmarshal(b, &lay)
	if len(lay.Content) != len(worldTweaks) {
		t.Errorf("layout %v", lay.Content)
	}
	sig, ok := installedWorldSig(comm)
	if !ok || sig != defaultWorld().sig() {
		t.Errorf("record %q %v", sig, ok)
	}
	if err := removeWorldLights(comm); err != nil || dirExists(root) {
		t.Errorf("remove: %v", err)
	}
}

func TestWorldNeverTouchesOthers(t *testing.T) {
	comm := t.TempDir()
	root := filepath.Join(comm, worldPkgName)
	os.MkdirAll(root, 0o755)
	os.WriteFile(filepath.Join(root, "manifest.json"), []byte(`{"creator": "Someone Else"}`), 0o644)
	if err := removeWorldLights(comm); err == nil || !dirExists(root) {
		t.Error("deleted a package WhiskeesFX didn't make")
	}
	if _, err := buildWorldLights(comm, fakeSim(t), defaultWorld()); err == nil {
		t.Error("built over a package WhiskeesFX didn't make")
	}
}

func TestBuildWorldNeedsSimFiles(t *testing.T) {
	if _, err := buildWorldLights(t.TempDir(), t.TempDir(), defaultWorld()); err == nil {
		t.Error("expected an error without the sim's files")
	}
}

func TestWorldSettingsNorm(t *testing.T) {
	s := WorldSettings{Headlights: -1, RoadLight: 99}.norm()
	if s.Headlights != 1 || s.RoadLight != 1 || s.TailLights != 1 || s.Beacons != 1 {
		t.Errorf("%+v", s)
	}
}

func TestInstallPolice(t *testing.T) {
	comm := t.TempDir()
	// the old hand-built test package is replaced
	old := filepath.Join(comm, policeTestPkg)
	os.MkdirAll(old, 0o755)
	os.WriteFile(filepath.Join(old, "manifest.json"), []byte("{\n  \"creator\": \"WhiskeesFX\"\n}"), 0o644)
	n, err := installPolice(comm)
	if err != nil || n < 10 {
		t.Fatalf("install %d %v", n, err)
	}
	if dirExists(old) {
		t.Error("old test package left behind")
	}
	root := filepath.Join(comm, policePkgName)
	pre := filepath.Join(root, "SimObjects", "GroundVehicles", "WFX_Police_Lightbar", "presets", "whiskeesfx", "Police", "config")
	b, _ := os.ReadFile(filepath.Join(pre, "sim.cfg"))
	if !strings.Contains(string(b), "title = "+PoliceBarTitle) {
		t.Errorf("title: %s", b)
	}
	b, _ = os.ReadFile(filepath.Join(pre, "attached_objects.cfg"))
	if strings.Count(string(b), "Gyrolight_blue.xml") != 2 || !strings.Contains(string(b), "attach_offset=0.45,1.30,0") {
		t.Errorf("beacons: %s", b)
	}
	var man map[string]any
	b, _ = os.ReadFile(filepath.Join(root, "manifest.json"))
	json.Unmarshal(b, &man)
	if man["package_order_hint"] != "CUSTOM_SIMOBJECTS" || man["builder"] != "Microsoft Flight Simulator 2024" {
		t.Errorf("manifest %v", man)
	}
	var lay struct{ Content []map[string]any }
	b, _ = os.ReadFile(filepath.Join(root, "layout.json"))
	json.Unmarshal(b, &lay)
	if len(lay.Content) != n {
		t.Errorf("layout lists %d of %d", len(lay.Content), n)
	}
	for _, c := range lay.Content {
		if strings.Contains(c["path"].(string), `\`) || c["size"].(float64) <= 0 {
			t.Errorf("layout entry %v", c)
		}
	}
	if err := removePolice(comm); err != nil || dirExists(root) {
		t.Errorf("remove: %v", err)
	}
}

// Nothing from Asobo or Fenix may ship inside the app.
func TestPoliceAssetsAreOurs(t *testing.T) {
	filepathWalk := func(dir string) (names []string) {
		filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
			if err == nil && !i.IsDir() {
				names = append(names, filepath.Base(p))
			}
			return nil
		})
		return
	}
	for _, n := range filepathWalk("assets") {
		u := strings.ToUpper(n)
		if strings.HasPrefix(u, "LIGHT_ASOBO") || strings.HasPrefix(u, "FNX") || strings.HasSuffix(u, ".KTX2") || strings.HasSuffix(u, ".BIN") {
			t.Errorf("assets contain %s", n)
		}
	}
}

func TestPrebuiltPacks(t *testing.T) {
	for _, p := range prebuilts {
		t.Run(p.ID, func(t *testing.T) {
			comm := t.TempDir()
			if !p.available() {
				if _, err := p.install(comm); err == nil {
					t.Fatal("install with no assets should fail")
				}
				t.Skip("no compiled package in assets/" + p.ID + " yet")
			}
			for _, a := range p.assets() { // our own: no sim or Fenix files, no textures
				l := strings.ToLower(a)
				if strings.Contains(l, "fnx") || strings.Contains(l, "light_asobo") || strings.HasSuffix(l, ".ktx2") || strings.HasSuffix(l, ".fx") {
					t.Fatal("unexpected file", a)
				}
			}
			for _, d := range p.Dev { // the dev PC's SDK test package is replaced
				os.MkdirAll(filepath.Join(comm, d), 0o755)
				os.WriteFile(filepath.Join(comm, d, "manifest.json"), []byte(`{"creator":"WhiskeesFX"}`), 0o644)
			}
			other := filepath.Join(comm, "someone-elses-package")
			os.MkdirAll(other, 0o755)
			n, err := p.install(comm)
			if err != nil || n == 0 {
				t.Fatal(n, err)
			}
			for _, d := range p.Dev {
				if dirExists(filepath.Join(comm, d)) {
					t.Fatal("dev package left behind", d)
				}
			}
			root := filepath.Join(comm, p.Pkg)
			for _, f := range []string{"manifest.json", "layout.json"} {
				if _, err := os.Stat(filepath.Join(root, f)); err != nil {
					t.Fatal(f, err)
				}
			}
			m, _ := os.ReadFile(filepath.Join(root, "manifest.json"))
			for _, want := range []string{`"` + p.Order + `"`, `"` + p.Type + `"`, `"Microsoft Flight Simulator 2024"`, `"WhiskeesFX"`} {
				if !strings.Contains(string(m), want) {
					t.Fatal("manifest missing", want, string(m))
				}
			}
			if !packViews(comm)[p.ID].Installed {
				t.Fatal("view says not installed")
			}
			if err := p.remove(comm); err != nil || dirExists(root) || !dirExists(other) {
				t.Fatal("remove", err)
			}
		})
	}
}

func TestAirportLightClashes(t *testing.T) {
	comm := t.TempDir()
	for _, n := range []string{"zz-photometric-airport-lights", "RunwayTaxiwayLightSpill", "z-whiskeesfx-lightingfx-airportlights", "fnx-aircraft-320"} {
		os.MkdirAll(filepath.Join(comm, n), 0o755)
	}
	got := airportLightClashes(comm)
	if len(got) != 2 {
		t.Fatal(got)
	}
}
