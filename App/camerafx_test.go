package main

import "testing"

func TestWheelbaseFromProfile(t *testing.T) {
	a := shareApp(t, "A350-900 x")
	if d := a.wheelbaseOf(); d < 28 || d > 29 {
		t.Errorf("A350-900: %v", d)
	}
	a.active = a.profileByID("fenix-a320-cfm-sharklets")
	if d := a.wheelbaseOf(); d < 12 || d > 14 {
		t.Errorf("A320: %v", d)
	}
	a.active = a.profileByID("generic")
	if d := a.wheelbaseOf(); d != 0 {
		t.Errorf("generic: %v", d)
	}
}
