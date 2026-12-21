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
