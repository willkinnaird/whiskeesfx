package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A made-up light in the Fenix layout (not a Fenix file), CRLF like the originals.
const sampleFx = "[Library Effect]\r\nLifetime=5\r\n\r\n[ParticleAttributes.0]\r\nBlend Mode=2\r\nTexture=fx_0.png\r\nMinProjSize= 0.4\r\n\r\n[LightAttributes.0]\r\nType=spot\r\nSize=0.1\r\nRange=400.0\r\nIntensity=100000\r\nSoftness=0.0\r\nVolumetric=0.4\r\nScatDir=0.0"

func TestTransformFx(t *testing.T) {
	s := LightingSettings{NoFlare: true, SmallPoints: 0.5, BeamsOff: true}
	out := transformFx(sampleFx, 4, s)
	for _, want := range []string{"Intensity=400000\r\n", "Range=800\r\n", "MinProjSize= 0.2\r\n", "Volumetric=0\r\n", "ForceFlare=0", "Texture=fx_0.png\r\n", "Blend Mode=2\r\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Count(out, "ForceFlare") != 1 {
		t.Error("ForceFlare added more than once")
	}
	// stock settings change nothing but intensity/range
	plain := transformFx(sampleFx, 1, LightingSettings{SmallPoints: 1})
	if plain != strings.Replace(strings.Replace(sampleFx, "Range=400.0", "Range=400", 1), "Volumetric=0.4", "Volumetric=0.4", 1) {
		t.Errorf("stock transform changed the file:\n%s", plain)
	}
	// an existing ForceFlare is flipped, not duplicated
	again := transformFx(out, 1, s)
	if strings.Count(again, "ForceFlare") != 1 {
		t.Error("ForceFlare duplicated on a second pass")
	}
}

func TestLightGroupOf(t *testing.T) {
	cases := map[string]string{
		"FNX320_Light_Landing_Wing_L.fx":        "landing",
		"FNX320_Light_Landing_Nose_C2.fx":       "landing",
		"FNX320_Light_LED_Taxi.fx":              "taxi",
		"FNX320_Light_TurnOff.fx":               "turnoff",
		"FNX320_Light_Strobe_Wing_LED.fx":       "strobe",
		"FNX320_Light_Beacon_Lower_C1_CFM.fx":   "beacon",
		"FNX320_Light_Navigation_Tail.fx":       "nav",
		"FNX320_Light_LED_Logo_R.fx":            "logo",
		"FNX320_Light_Landing_Wing_C1.fx":       "", // fixture glow
		"FNX320_Light_Wing_IAE_L_C4.fx":         "", // wing scan fixture glow
		"FNX319_Light_Wing_CFM_L_LED_C11.fx":    "",
		"FNX320_Light_Cabin_Bounce.fx":          "",
		"FNX320_Light_Landing_Wing_IAE_R_C3.fx": "",
	}
	for n, want := range cases {
		if got := lightGroupOf(n); got != want {
			t.Errorf("%s: got %q want %q", n, got, want)
		}
	}
}

func TestBuildAndRemove(t *testing.T) {
	comm := t.TempDir()
	src := fenixEffectsDir(comm)
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "FNX320_Light_Taxi.fx"), []byte(sampleFx), 0o644)
	os.WriteFile(filepath.Join(src, "FNX320_Light_Cabin_Bounce.fx"), []byte(sampleFx), 0o644)
	s := defaultLighting()
	rep, err := buildFenixLights(comm, s)
	if err != nil || rep.Files != 1 {
		t.Fatalf("build: %v %+v", err, rep)
	}
	pkg := filepath.Join(comm, "z-"+lightingPkgBase)
	if _, err := os.Stat(filepath.Join(pkg, filepath.FromSlash(fenixFxVPath), "FNX320_Light_Taxi.fx")); err != nil {
		t.Fatal("taxi light not written")
	}
	if _, err := os.Stat(filepath.Join(pkg, filepath.FromSlash(fenixFxVPath), "FNX320_Light_Cabin_Bounce.fx")); err == nil {
		t.Fatal("cabin light should not be overridden")
	}
	// switching load order replaces the old folder
	s.Prefix = "aaa-"
	if _, err := buildFenixLights(comm, s); err != nil {
		t.Fatal(err)
	}
	if dirExists(pkg) || !dirExists(filepath.Join(comm, "aaa-"+lightingPkgBase)) {
		t.Fatal("prefix switch didn't move the package")
	}
	// a foreign folder with our name is never deleted
	os.MkdirAll(pkg, 0o755)
	os.WriteFile(filepath.Join(pkg, "manifest.json"), []byte(`{"creator": "someone else"}`), 0o644)
	if err := removeLightingPkgs(comm); err == nil {
		t.Fatal("removed a package WhiskeesFX didn't make")
	}
	if !dirExists(pkg) {
		t.Fatal("foreign folder deleted")
	}
}

func TestKelvinAndRecolour(t *testing.T) {
	if r, g, b := kelvinRGB(6600); r != 255 || g < 245 || b < 245 {
		t.Fatalf("6600 K should be near white, got %d %d %d", r, g, b)
	}
	if r, g, b := kelvinRGB(2700); r != 255 || g > 180 || b > 120 {
		t.Fatalf("2700 K should be warm, got %d %d %d", r, g, b)
	}
	src := "[ParticleAttributes.0]\r\nColor Start=255, 255, 255, 1\r\nColor End=130, 150, 255, 1\r\n"
	out := recolour(src, 3200)
	r, g, b := kelvinRGB(3200)
	want := fmt.Sprintf("Color Start=%d, %d, %d, 1\r\nColor End=%d, %d, %d, 1\r\n", r, g, b, r, g, b)
	if !strings.Contains(out, want) {
		t.Fatalf("recolour:\n%q", out)
	}
	red := "Color Start=255, 1, 0, 10\nColor End=2, 255, 0, 10\n"
	if recolour(red, 3200) != red {
		t.Fatal("coloured lights must keep their colour")
	}
	if recolour(src, 0) != src {
		t.Fatal("0 K = stock colour")
	}
}

func TestLiveLights(t *testing.T) {
	s := defaultLighting()
	if s.fileMult("landing") != 1 || s.fileMult("taxi") != 1 {
		t.Fatal("x1 must build the Fenix's exact files")
	}
	if _, _, _, ok := filePlan("FNX320_Light_Landing_Wing_C7.fx", s); ok {
		t.Fatal("at x1 the glow companions stay untouched")
	}
	if strings.Contains(lightsIni(s, true), "dimmer.") {
		t.Fatal("no dimmers before a live package is built")
	}
	s.Built = builtRecord(s)
	if !strings.Contains(lightsIni(s, true), "dimmer.25 = 1.00") {
		t.Fatal("x1 = the module leaves the light alone")
	}
	s.Groups["landing"] = 0.5
	if !strings.Contains(lightsIni(s, true), "dimmer.25 = 0.50") {
		t.Fatalf("below x1 dims live:\n%s", lightsIni(s, true))
	}
	if s.fileMult("landing") != 1 {
		t.Fatal("dimming never changes the files")
	}
	sig := s.fileSig()
	s.Groups["landing"] = 0.7
	if s.fileSig() != sig {
		t.Fatal("a live slider below x1 must not ask for a rebuild")
	}
	s.Groups["landing"] = 1.5 // brighter than the installed files: rebuild at x1.5, then dims from there
	if s.fileMult("landing") != 1.5 || !strings.Contains(lightsIni(s, true), "dimmer.25 = 1.00") {
		t.Fatal("above x1 builds at that brightness")
	}
	s.Built = builtRecord(s)
	s.Groups["landing"] = 0.75
	if !strings.Contains(lightsIni(s, true), "dimmer.25 = 0.50") {
		t.Fatal("dims from the installed x1.5")
	}
	if strings.Contains(lightsIni(s, false), "dimmer.") {
		t.Fatal("no package installed = hand every light back")
	}
	s.Kelvin["landing"] = 4000
	if s.fileSig() == sig {
		t.Fatal("a colour change needs a rebuild")
	}
}

func TestBuiltRecordSurvivesConfig(t *testing.T) {
	comm := t.TempDir()
	src := filepath.Join(comm, "fnx-aircraft-a32x-common", filepath.FromSlash(fenixFxVPath))
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "FNX320_Light_Landing_Wing_L.fx"), []byte(sampleFx), 0o644)
	a := &App{}
	a.cfg.Community = comm
	a.cfg.Lighting = defaultLighting()
	if _, err := buildFenixLights(comm, a.lightingSettings()); err != nil {
		t.Fatal(err)
	}
	a.cfg.Lighting.Built = nil // another copy of the app saved the config
	s := a.lightingSettings()
	if s.Built == nil || s.Built.Live["landing"] != 1 {
		t.Fatalf("build record should come from the package: %+v", s.Built)
	}
	if !strings.Contains(lightsIni(s, true), "dimmer.25 = 1.00") {
		t.Fatal("live dimmers lost")
	}
	removeLightingPkgs(comm)
	if a.lightingSettings().Built != nil {
		t.Fatal("no package = no build record")
	}
}

func TestPrintRecord(t *testing.T) {
	if os.Getenv("LFX_PRINT") == "" {
		t.Skip()
	}
	b, _ := json.MarshalIndent(builtRecord(defaultLighting()), "", "  ")
	os.WriteFile(os.Getenv("LFX_PRINT"), b, 0o644)
}

func TestFreshConfigSeesInstalledPackage(t *testing.T) {
	comm := t.TempDir()
	src := filepath.Join(comm, "fnx-aircraft-a32x-common", filepath.FromSlash(fenixFxVPath))
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "FNX320_Light_Strobe_Wing.fx"), []byte(sampleFx), 0o644)
	a := &App{}
	a.cfg.Community = comm // never saved any lighting settings
	if _, err := buildFenixLights(comm, a.lightingSettings()); err != nil {
		t.Fatal(err)
	}
	s := a.lightingSettings()
	if s.Built == nil || !strings.Contains(lightsIni(s, true), "dimmer.18 = 1.00") {
		t.Fatalf("fresh config should still go live: %+v", s.Built)
	}
}

func TestFilePlanFenixNames(t *testing.T) {
	s := defaultLighting()
	for k := range s.Groups {
		s.Groups[k] = 2 // everything above stock: files at x2
	}
	cases := map[string]struct {
		g    string
		m    float64
		only bool
		ok   bool
	}{
		"FNX320_Light_Landing_Wing_L.fx":        {"landing", 2, false, true},
		"FNX320_Light_Landing_Wing_IAE_R_C3.fx": {"landing", 2, true, true}, // glow on 26
		"FNX320_Light_Landing_Wing_C7.fx":       {"landing", 2, true, true},
		"FNX320_Light_Landing_Nose_C2.fx":       {"landing", 2, false, true}, // nose on 24
		"FNX320_Light_LED_Taxi.fx":              {"taxi", 2, false, true},
		"FNX320_Light_LED_Wing_IAE_L_C9.fx":     {"taxi", 2, true, true}, // wing lights share 23
		"FNX320_Light_Wing_C1.fx":               {"taxi", 2, true, true},
		"FNX319_Light_Wing_CFM_L_LED_C11.fx":    {"taxi", 2, true, true},
		"FNX320_Light_Beacon_Lower_C3_CFM.fx":   {"beacon", 1, false, true}, // on 3 = cockpit too: stock
		"FNX320_Light_Beacon_Lower_C1_CFM.fx":   {"beacon", 2, false, true},
		"FNX320_Light_Strobe_Tail.fx":           {"strobe", 2, false, true},
		"FNX320_Light_LED_Logo_R.fx":            {"logo", 2, false, true},
		"FNX320_Light_Cabin_Bounce.fx":          {"", 0, false, false},
		"FNX320_Light_Parking_Brake.fx":         {"", 0, false, false},
	}
	for n, w := range cases {
		g, m, only, ok := filePlan(n, s)
		if g != w.g || m != w.m || only != w.only || ok != w.ok {
			t.Errorf("%s: got %s x%v only=%v ok=%v, want %+v", n, g, m, only, ok, w)
		}
	}
}

func TestColourKeepsBrightnessAndNavSlots(t *testing.T) {
	grey := "Color Start=90, 90, 90, 10\r\nColor End=90, 90, 90, 10\r\n"
	if out := recolourRGB(grey, 255, 0, 0, false); !strings.Contains(out, "Color Start=90, 0, 0, 10") {
		t.Fatalf("a 90-grey strobe must keep its peak: %q", out)
	}
	s := defaultLighting()
	s.RGB = map[string]string{"nav_red": "#ff2010", "beacon": "#ff4000", "nav_white": "#fff0e0"}
	red := "Color Start=255, 0, 0, 10\nColor End=255, 0, 0, 10\n"
	sl := slotFor("FNX320_Light_Navigation_Left.fx", "nav")
	if sl == nil || sl.ID != "nav_red" {
		t.Fatalf("left nav slot: %+v", sl)
	}
	r, g, b, _ := s.colourOf(sl.ID)
	if out := recolourRGB(red, r, g, b, sl.AllLines); !strings.Contains(out, "Color Start=255, 32, 16, 10") {
		t.Fatalf("nav red: %q", out)
	}
	if sl := slotFor("FNX320_Light_Navigation_Right.fx", "nav"); sl == nil || sl.ID != "nav_green" {
		t.Fatal("right nav slot")
	}
	if sl := slotFor("FNX320_Light_Navigation_Tail_LED.fx", "nav"); sl == nil || sl.ID != "nav_white" {
		t.Fatal("tail nav slot")
	}
	if sl := slotFor("FNX320_Light_Beacon_Upper.fx", "beacon"); sl == nil || sl.ID != "beacon" || !sl.AllLines {
		t.Fatal("beacon slot")
	}
	if _, _, _, ok := s.colourOf("nav_green"); ok {
		t.Fatal("unset slot = Fenix colour")
	}
	sig := s.fileSig()
	s.RGB["nav_green"] = "#00ff40"
	if s.fileSig() == sig {
		t.Fatal("a colour change needs a rebuild")
	}
}

func TestGlow(t *testing.T) {
	src := "Color Start=90, 90, 90, 10\r\nColor End=255, 255, 255, 1\r\n"
	out := scaleGlow(src, 0.5)
	if !strings.Contains(out, "Color Start=90, 90, 90, 5\r\n") || !strings.Contains(out, "Color End=255, 255, 255, 0.5\r\n") {
		t.Fatalf("glow: %q", out)
	}
	if scaleGlow(src, 1) != src {
		t.Fatal("x1 = untouched")
	}
	s := defaultLighting()
	sig := s.fileSig()
	s.Glow["strobe"] = 0.5
	if s.fileSig() == sig {
		t.Fatal("glow needs a rebuild")
	}
}

func TestBuildCopiesLightMasks(t *testing.T) {
	comm := t.TempDir()
	src := filepath.Join(comm, "fnx-aircraft-a32x-common", filepath.FromSlash(fenixFxVPath))
	os.MkdirAll(filepath.Join(src, "Texture"), 0o755)
	fx := strings.Replace(sampleFx, "Texture=fx_0.png", "Texture=LandingLight_L.tif", 1)
	os.WriteFile(filepath.Join(src, "FNX320_Light_Landing_Wing_L.fx"), []byte(fx), 0o644)
	os.WriteFile(filepath.Join(src, "Texture", "LANDINGLIGHT_L.TIF.KTX2"), []byte("ktx"), 0o644)
	os.WriteFile(filepath.Join(src, "Texture", "LANDINGLIGHT_L.TIF.KTX2.json"), []byte("{}"), 0o644)
	os.WriteFile(filepath.Join(src, "Texture", "DOME.TIF.KTX2"), []byte("cockpit"), 0o644)
	rep, err := buildFenixLights(comm, defaultLighting())
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(comm, "z-"+lightingPkgBase, filepath.FromSlash(fenixFxVPath), "Texture")
	for _, n := range []string{"LANDINGLIGHT_L.TIF.KTX2", "LANDINGLIGHT_L.TIF.KTX2.json"} {
		if _, err := os.Stat(filepath.Join(dst, n)); err != nil {
			t.Fatalf("mask %s not copied", n)
		}
	}
	if _, err := os.Stat(filepath.Join(dst, "DOME.TIF.KTX2")); err == nil {
		t.Fatal("only the masks our lights use")
	}
	lj, _ := os.ReadFile(filepath.Join(comm, "z-"+lightingPkgBase, "layout.json"))
	if !strings.Contains(string(lj), "effects/Texture/LANDINGLIGHT_L.TIF.KTX2\"") || rep.Textures != 2 || rep.Files != 1 {
		t.Fatalf("layout/report: %d files %d textures\n%s", rep.Files, rep.Textures, lj)
	}
}

func TestManifestIs2024(t *testing.T) {
	comm := t.TempDir()
	src := filepath.Join(comm, "fnx-aircraft-a32x-common", filepath.FromSlash(fenixFxVPath))
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "FNX320_Light_Taxi.fx"), []byte(sampleFx), 0o644)
	if _, err := buildFenixLights(comm, defaultLighting()); err != nil {
		t.Fatal(err)
	}
	m, _ := os.ReadFile(filepath.Join(comm, "z-"+lightingPkgBase, "manifest.json"))
	for _, w := range []string{`"builder": "Microsoft Flight Simulator 2024"`, `"minimum_compatibility_version"`, `"creator": "WhiskeesFX"`} {
		if !strings.Contains(string(m), w) {
			t.Fatalf("manifest lacks %s:\n%s", w, m)
		}
	}
}

// 0% has to be dark, not the stock brightness.
func TestGlowZeroIsDark(t *testing.T) {
	if out := scaleGlow("Color Start=255, 255, 255, 7\r\n", 0); out != "Color Start=255, 255, 255, 0\r\n" {
		t.Errorf("%q", out)
	}
}

// Nobody who hasn't installed anything gets their lights touched.
func TestNothingInstalledTouchesNothing(t *testing.T) {
	a := shareApp(t, "FenixA320 CFM SL")
	a.cfg.Community = t.TempDir()
	if s := lightsIni(a.lightingSettings(), a.lightingInstalled() != ""); strings.Contains(s, "dimmer.") {
		t.Error(s)
	}
}
