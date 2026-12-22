package main

import "testing"

func TestPickProfile(t *testing.T) {
	ps := loadProfiles("profiles")
	cases := map[string]string{
		"FenixA321 CFM SL SC": "fenix-a321-cfm-sharklets",
		"FenixA320 IAE":       "fenix-a320-iae-fences",
		"FenixA319 CFM SL":    "fenix-a319-cfm-sharklets",
		"FenixA319 IAE SLOW":  "fenix-a319-iae-fences",
		"Fenix A320 CFM":      "fenix-a320-cfm-fences",
		"Some Bizjet":         "generic",
	}
	for title, want := range cases {
		if got := pickProfile(ps, title); got == nil || got.ID != want {
			id := "<nil>"
			if got != nil {
				id = got.ID
			}
			t.Errorf("%q: got %s, want %s", title, id, want)
		}
	}
}

// Aircraft without a profile fall back to generic (and get no effects); the starting profiles pick up their aircraft
// by the titles the sim uses (the preset titles and livery-style ones).
func TestPickOthers(t *testing.T) {
	ps := loadProfiles("profiles")
	for title, want := range map[string]string{
		"PMDG 737-800 Ryanair":                    "generic",
		"PMDG 777-300ER Emirates":                 "pmdg-777-300er",
		"777-300ER":                               "pmdg-777-300er",
		"PMDG 777F Lufthansa":                     "pmdg-777f",
		"777F":                                    "pmdg-777f",
		"iFly 737 MAX 8 Ryanair":                  "ifly-737-max8",
		"iFly 737-MAX8200":                        "ifly-737-max8",
		"iniBuilds A350-900 Finnair":              "inibuilds-a350-900",
		"A350-900 (Default Cabin)":                "inibuilds-a350-900",
		"iniBuilds A350-1000 Qatar":               "inibuilds-a350-1000",
		"A350-1000 (No Cabin)":                    "inibuilds-a350-1000",
		"FlyByWire A380-842 Emirates":             "generic",
		"L1011-500 Standard Cabin":                "inibuilds-l1011-500",
		"L-1011-500 Cabin w/ Lounge & Engine Pod": "inibuilds-l1011-500",
		"iniBuilds TriStar Airliner":              "inibuilds-l1011-500",
		"FenixA321 CFM SL SC":                     "fenix-a321-cfm-sharklets",
	} {
		if got := pickProfile(ps, title); got == nil || got.ID != want {
			t.Errorf("%q: got %v, want %s", title, got, want)
		}
	}
}
