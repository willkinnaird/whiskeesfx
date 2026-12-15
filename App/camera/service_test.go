package camera

import (
	"net"
	"os"
	"testing"
)

func TestOldProgramRunning(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	l, err := net.Listen("tcp", oldApp)
	if err != nil {
		t.Skip(err)
	}
	defer l.Close()
	a := New()
	if a.SetOn(true) == nil || a.settings.On {
		t.Error("started beside the old program")
	}
}

func TestPatchAndReset(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	a := New()
	if err := a.Patch([]byte(`{"master":2,"tobiiSensYaw":0.5,"brakeLurch":99,"on":true,"joyButton":3,"headHotkey":"F9"}`)); err != nil {
		t.Fatal(err)
	}
	s := LoadSettings()
	if s.Master != 2 || s.TobiiSensYaw != 0.5 || s.BrakeLurch != 3 || s.On || s.JoyButton != -1 || s.Bumps != 1 {
		t.Errorf("%+v", s)
	}
	a.Reset("motion")
	if s = LoadSettings(); s.Master != 1 || s.TobiiSensYaw != 0.5 {
		t.Errorf("motion reset: %+v", s)
	}
	a.Reset("head")
	if s = LoadSettings(); s.TobiiSensYaw != 0.09 || s.HeadHotkey != "F9" {
		t.Errorf("head reset: %+v", s)
	}
	a.SetAircraft(28.7)
	if a.wheelbase() != 28.7 {
		t.Error("profile wheelbase not used")
	}
	a.Patch([]byte(`{"wheelbaseAuto":false,"wheelbase":13}`))
	if a.wheelbase() != 13 {
		t.Error("own wheelbase not used")
	}
}

func TestFindsFiles(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	if len(FindAll(npDLL)) != 0 {
		t.Skip("installed here")
	}
	os.MkdirAll(Folder(), 0755)
	os.WriteFile(Folder()+"/"+npDLL, nil, 0644)
	if p := FindAll(npDLL); len(p) != 1 {
		t.Error(p)
	}
}
