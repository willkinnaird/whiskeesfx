package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func texts() string {
	var s []string
	for _, e := range book.since(0) {
		s = append(s, e.line())
	}
	return strings.Join(s, "\n")
}

func TestSimWatch(t *testing.T) {
	book.list = nil
	var w simWatch
	now := time.Now()
	up, asked := true, 0
	running := func() (bool, bool) { asked++; return up, true }
	at := func(s float64) time.Time { return now.Add(time.Duration(s * float64(time.Second))) }
	st := func(frames, sim float64, ev ...string) SimStatus {
		return SimStatus{Frames: frames, SimTime: sim, Events: ev}
	}
	w.heardFromSim(st(9000, 900, "1.0s  old"), at(-3600), now) // from yesterday's flight
	if texts() != "" || w.answering {
		t.Fatal("an old status was logged: " + texts())
	}
	w.heardFromSim(st(60, 1, "0.5s  module loaded"), at(1), at(1))
	w.heardFromSim(st(120, 2, "0.5s  module loaded", "1.5s  puff[0] on", "1.5s  puff[0] on", "1.5s  puff[0] on", "1.5s  puff[0] on"), at(2), at(2))
	if w.fps < 59 || w.fps > 61 {
		t.Errorf("fps %v", w.fps)
	}
	w.heardFromSim(st(180, 3, "1.5s  puff[0] on"), at(6), at(6)) // 4 s passed, the sim only ran 1
	w.quiet(at(9), running)
	if asked != 0 {
		t.Error("looked for the sim too early")
	}
	w.quiet(at(13), running)
	w.quiet(at(15), running)
	if asked != 1 {
		t.Errorf("asked %d times", asked)
	}
	up = false
	w.quiet(at(80), running)
	w.quiet(at(200), running)
	if asked != 2 {
		t.Errorf("asked %d times", asked)
	}
	got := texts()
	for _, want := range []string{"module is running", "puff[0] on: started 4 times", "stuttered: about 3.0 s", "No frames from the sim for 7 s, but it's still open", "Last effect event: puff[0] on", "closed without drawing another frame"} {
		if strings.Count(got, want) != 1 {
			t.Errorf("%q is in the log %d times:\n%s", want, strings.Count(got, want), got)
		}
	}
	w.heardFromSim(st(10, 0.2), at(300), at(300))
	if !w.answering || strings.Count(texts(), "module is running") != 2 {
		t.Error("restart not noticed")
	}
}

func TestDebugReport(t *testing.T) {
	a := shareApp(t, "FenixA320 CFM SL")
	a.cfg.GitHubToken, a.cfg.FeedbackURL = "github_pat_SECRET", "https://discord/SECRET"
	a.setTweak("", "engine_x", "-6", "all")
	h, _ := os.UserHomeDir()
	a.cfg.WorkDir = h + "/sim/work"
	r := a.debugReport()
	if strings.Contains(r.Text, "SECRET") || strings.Contains(r.Text, h+"/") {
		t.Error("private details in the report")
	}
	if !strings.Contains(r.Text, "engine_x = -6") || !strings.Contains(r.Text, "Fenix A320") {
		t.Error(r.Text)
	}
}

func TestStatusModuleLine(t *testing.T) {
	f := t.TempDir() + "/s.txt"
	os.WriteFile(f, []byte("WhiskeesFX VisualFX status\nframes=5737  time=47.6s  enabled=1\nmodule v15  effect starts=92  refused=36\nwet=0  runway water=0%\non ground=1  agl=1.0 ft  gs=12.0 kt  ias=3.0 kt  touchdown=0\n"), 0644)
	s := readStatus(f)
	if s.Frames != 5737 || s.SimTime != 47.6 || s.Module != "v15" || s.Starts != 92 || s.Refused != 36 || s.GS != 12 || !s.OnGround {
		t.Errorf("%+v", s)
	}
}

func TestChangedLines(t *testing.T) {
	for _, c := range []struct {
		a, b string
		n    int
	}{{"a\nb\nc", "a\nb\nc", 0}, {"a\nb\nc", "a\nx\nc", 1}, {"a\non=0\non=0", "a", 2}, {"a", "a\nb", 1}} {
		if n := changedLines(c.a, c.b); n != c.n {
			t.Errorf("%q -> %q: %d, want %d", c.a, c.b, n, c.n)
		}
	}
}

func TestStatusCloudFog(t *testing.T) {
	f := t.TempDir() + "/s.txt"
	line := func(c, g int) string {
		return "WhiskeesFX VisualFX status\nframes=5  time=1.0s  enabled=1\nmodule v16  effect starts=0  refused=0\n" +
			"humid=1  (in cloud=0, visibility 800 m, humid_force -1)  cloud=" + string(rune('0'+c)) + " fog=" + string(rune('0'+g)) + "  (fog below 1000 m, fog_force -1)\n"
	}
	os.WriteFile(f, []byte(line(0, 1)), 0644)
	if s := readStatus(f); s.Cloud || !s.Fog || !s.Humid {
		t.Errorf("fog only: %+v", s)
	}
	os.WriteFile(f, []byte(line(1, 1)), 0644)
	if s := readStatus(f); !s.Cloud || !s.Fog {
		t.Errorf("cloud: %+v", s)
	}
}
