package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const othersXML = "<?xml version=\"1.0\" encoding=\"Windows-1252\"?>\r\n<SimBase.Document Type=\"SimConnect\" version=\"1,0\">\r\n\t<Descr>Launch</Descr>\r\n\t<Filename>EXE.xml</Filename>\r\n\t<Disabled>False</Disabled>\r\n\t<Launch.ManualLoad>False</Launch.ManualLoad>\r\n\t<Launch.Addon>\r\n\r\n</Launch.Addon>\r\n\t<Launch.Addon>\r\n\t\t<Name>Caf\xe9 & co</Name>\r\n\t\t<Path>C:\\x.exe</Path>\r\n\t</Launch.Addon>\r\n</SimBase.Document>"

func simDir(t *testing.T, content string) string {
	d := t.TempDir()
	t.Setenv("WFX_SIMCONFIG", d)
	if content != "" {
		os.WriteFile(filepath.Join(d, "exe.xml"), []byte(content), 0644)
	}
	return filepath.Join(d, "exe.xml")
}

func TestSimEntryAddedAndTakenOut(t *testing.T) {
	others := strings.Replace(othersXML, " & ", " &amp; ", 1)
	p := simDir(t, others)
	exe := `C:\Tom & Jerry\WhiskeesFX.exe`
	for i := 0; i < 2; i++ { // twice: still one entry
		if err := setStartWithSim(true, exe); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	if strings.Count(s, "<Name>WhiskeesFX</Name>") != 1 || !strings.Contains(s, `<Path>C:\Tom &amp; Jerry\WhiskeesFX.exe</Path>`) || !strings.Contains(s, "Caf\xe9 &amp; co") {
		t.Fatalf("%s", s)
	}
	if err := wellFormed(decodeText(b).text); err != nil {
		t.Fatal(err)
	}
	if bak, _ := os.ReadFile(p + ".before-whiskeesfx"); string(bak) != others {
		t.Error("no backup of the original")
	}
	if err := setStartWithSim(false, exe); err != nil {
		t.Fatal(err)
	}
	if b, _ = os.ReadFile(p); strings.TrimSpace(strings.Replace(string(b), "\r\n</Sim", "</Sim", 1)) != strings.TrimSpace(strings.Replace(others, "\r\n</Sim", "</Sim", 1)) {
		t.Errorf("the others' entries changed:\n%q\n%q", b, others)
	}
}

func TestDamagedListIsLeftAlone(t *testing.T) {
	for _, bad := range []string{"<SimBase.Document><Launch.Addon></SimBase.Document>", "hello", othersXML /* a bare & */, "<SimBase.Document></SimBase.Document><SimBase.Document></SimBase.Document>"} {
		p := simDir(t, bad)
		if setStartWithSim(true, "x.exe") == nil {
			t.Errorf("changed a damaged file: %.40s", bad)
		}
		if b, _ := os.ReadFile(p); string(b) != bad {
			t.Error("damaged file touched")
		}
	}
}

func TestNewAndWideLists(t *testing.T) {
	p := simDir(t, "")
	if err := setStartWithSim(true, `C:\a\WhiskeesFX.exe`); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if wellFormed(string(b)) != nil || !strings.Contains(string(b), "--with-sim") {
		t.Fatalf("%s", b)
	}
	wide, _ := textFile{newExeXML, "utf16le"}.bytes()
	p = simDir(t, string(wide))
	if err := setStartWithSim(true, `C:\a\WhiskeesFX.exe`); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(p)
	if d := decodeText(b); d.kind != "utf16le" || !strings.Contains(d.text, "<Name>WhiskeesFX</Name>") {
		t.Fatalf("%v %q", d.kind, d.text)
	}
}

func TestClosesOnlyAfterTheSimWasSeen(t *testing.T) {
	var w simClosing
	for i := 0; i < 5; i++ {
		if w.closed(false) {
			t.Fatal("closed without ever seeing the sim")
		}
	}
	w.closed(true)
	if w.closed(false) {
		t.Fatal("one miss isn't enough")
	}
	if !w.closed(false) {
		t.Fatal("should have closed")
	}
}
