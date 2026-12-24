package main

import (
	"strings"
	"testing"
)

const aiTestFx = "[Particle.0]\r\nX Scale=0.1, 0.1\r\nY Scale=0.1, 0.1\r\n\r\n[ParticleAttributes.0]\r\nColor Start=255, 0, 0, 15\r\nColor End=255, 0, 0, 15\r\nMinProjSize= 0.12\r\n\r\n[LightAttributes.0]\r\nIntensity=5\r\n\r\n" +
	"[Particle.1]\r\nX Scale=0.8, 0.8\r\nY Scale=0.8, 0.8\r\n\r\n[ParticleAttributes.1]\r\nColor Start=15, 0, 0, 10\r\nColor End=15, 0, 0, 10\r\nMinProjSize= 0.02\r\n\r\n[LightAttributes.1]\r\nIntensity=0.0\r\n"

func TestAIBulbsAndNav(t *testing.T) {
	b := aiBulbs(aiTestFx)
	if !strings.Contains(b, "Color Start=255, 0, 0, 180") || !strings.Contains(b, "Color Start=15, 0, 0, 10") || !strings.Contains(b, "MinProjSize= 0.24") {
		t.Fatalf("bulbs: %q", b)
	}
	n := aiNav(b)
	for _, want := range []string{
		"Color Start=255, 0, 0, 153", // 180 -> 255 (x3, capped) -> 153 (x0.6)
		"Color Start=255, 0, 0, 126", // the glow takes the bulb's colour at 70 -> 210 -> 126
		"Intensity=27",               // 5 x3 x3 x0.6
		"X Scale=0.201, 0.201",       // 0.1 x1.5 x sqrt3 x sqrt0.6
		"\r\n",                       // CRLF kept
	} {
		if !strings.Contains(n, want) {
			t.Errorf("nav: no %q in %q", want, n)
		}
	}
	if !aiNavFile.MatchString("LIGHT_FSLTL_E170_NavRed.fx") || aiNavFile.MatchString("LIGHT_FSLTL_A320_BeaconTop.fx") {
		t.Error("nav file match")
	}
	if !aiLightFile.MatchString("LIGHT_Newlight_StrobetripleD.fx") || aiLightFile.MatchString("LIGHT_FSLTL_E170_Landing.fx") {
		t.Error("light file match")
	}
}

func TestBeaconOneIn15(t *testing.T) {
	on, n := 0, 0
	for i := 0; i < 60; i++ {
		for j := 0; j < 60; j++ {
			on += plBeaconFor(51.47+float64(i)*0.0003, -0.45+float64(j)*0.0004)
			n++
		}
	}
	if r := float64(n) / float64(on); r < 11 || r > 20 {
		t.Errorf("beacon on 1 in %.1f", r)
	}
	if plBeaconFor(51.4701, -0.4502) != plBeaconFor(51.47012, -0.45021) {
		t.Error("same stand, different answer")
	}
}
