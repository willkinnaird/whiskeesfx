package main

// Opening with the sim and closing with it. MSFS starts the programs listed in exe.xml (next to its UserCfg.opt), so
// nothing has to wait in the background for it. Other add-ons use the same file: only our own entry is ever added or
// removed, the rest is left exactly as it was, and a file that can't be read is left alone.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
)

const simEntryName = "WhiskeesFX"

const newExeXML = "<?xml version=\"1.0\" encoding=\"utf-8\"?>\r\n<SimBase.Document Type=\"Launch\" version=\"1,0\">\r\n  <Descr>Launch</Descr>\r\n  <Filename>EXE.xml</Filename>\r\n  <Disabled>False</Disabled>\r\n  <Launch.ManualLoad>False</Launch.ManualLoad>\r\n</SimBase.Document>\r\n"

// simConfigDirs: the folders MSFS 2024 keeps its settings in on this PC (Steam, and Microsoft Store / Xbox app).
func simConfigDirs() []string {
	if d := os.Getenv("WFX_SIMCONFIG"); d != "" {
		return []string{d}
	}
	var out []string
	for _, d := range []string{
		filepath.Join(os.Getenv("APPDATA"), "Microsoft Flight Simulator 2024"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), `Packages\Microsoft.Limitless_8wekyb3d8bbwe\LocalCache`),
	} {
		if fileExists(filepath.Join(d, "UserCfg.opt")) {
			out = append(out, d)
		}
	}
	return out
}

// textFile remembers how a file was written, so it goes back the same way.
type textFile struct {
	text string
	kind string // "utf8", "utf8bom", "utf16le", "utf16be", "latin"
}

func decodeText(b []byte) textFile {
	wide := func(le bool) string {
		u := make([]uint16, 0, len(b)/2)
		for i := 2; i+1 < len(b); i += 2 {
			if le {
				u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
			} else {
				u = append(u, uint16(b[i])<<8|uint16(b[i+1]))
			}
		}
		return string(utf16.Decode(u))
	}
	switch {
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		return textFile{string(b[3:]), "utf8bom"}
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
		return textFile{wide(true), "utf16le"}
	case bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		return textFile{wide(false), "utf16be"}
	}
	head := strings.ToLower(string(b[:min(len(b), 120)]))
	if strings.Contains(head, "windows-1252") || strings.Contains(head, "iso-8859-1") {
		r := make([]rune, len(b)) // each byte kept as itself, so every other entry goes back byte for byte
		for i, c := range b {
			r[i] = rune(c)
		}
		return textFile{string(r), "latin"}
	}
	return textFile{string(b), "utf8"}
}

func (t textFile) bytes() ([]byte, error) {
	switch t.kind {
	case "utf8bom":
		return append([]byte{0xEF, 0xBB, 0xBF}, t.text...), nil
	case "utf16le", "utf16be":
		out := []byte{0xFF, 0xFE}
		if t.kind == "utf16be" {
			out = []byte{0xFE, 0xFF}
		}
		for _, u := range utf16.Encode([]rune(t.text)) {
			if t.kind == "utf16le" {
				out = append(out, byte(u), byte(u>>8))
			} else {
				out = append(out, byte(u>>8), byte(u))
			}
		}
		return out, nil
	case "latin":
		var out []byte
		for _, r := range t.text {
			if r > 0xFF {
				return nil, fmt.Errorf("the app's folder has letters in its name that the sim's exe.xml can't hold")
			}
			out = append(out, byte(r))
		}
		return out, nil
	}
	return []byte(t.text), nil
}

// wellFormed: can the sim read it? It has to be one SimBase.Document, properly closed.
func wellFormed(text string) error {
	if i := strings.Index(text, "?>"); i >= 0 && strings.HasPrefix(strings.TrimSpace(text), "<?xml") {
		text = text[i+2:] // the encoding has been dealt with already
	}
	d := xml.NewDecoder(strings.NewReader(text))
	depth, root := 0, ""
	for {
		t, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch e := t.(type) {
		case xml.StartElement:
			if depth == 0 {
				if root != "" {
					return fmt.Errorf("more than one document in it")
				}
				root = e.Name.Local
			}
			depth++
		case xml.EndElement:
			depth--
		}
	}
	if !strings.EqualFold(root, "SimBase.Document") {
		return fmt.Errorf("it isn't a SimBase.Document")
	}
	return nil
}

// withoutOurEntry takes out every Launch.Addon called WhiskeesFX.
func withoutOurEntry(text string) string {
	const open, shut = "<Launch.Addon>", "</Launch.Addon>"
	from := 0
	for {
		i := strings.Index(text[from:], open)
		if i < 0 {
			return text
		}
		i += from
		j := strings.Index(text[i:], shut)
		if j < 0 {
			return text
		}
		j += i + len(shut)
		var e struct {
			Name string `xml:"Name"`
		}
		if xml.Unmarshal([]byte(text[i:j]), &e) != nil || strings.TrimSpace(e.Name) != simEntryName {
			from = j
			continue
		}
		for i > 0 && (text[i-1] == ' ' || text[i-1] == '\t') { // its indent and its line end go with it
			i--
		}
		if strings.HasPrefix(text[j:], "\r\n") {
			j += 2
		} else if strings.HasPrefix(text[j:], "\n") {
			j++
		}
		text, from = text[:i]+text[j:], i
	}
}

func withOurEntry(text, exe, args string) (string, error) {
	text = withoutOurEntry(text)
	end := strings.LastIndex(text, "</SimBase.Document>")
	if end < 0 {
		return "", fmt.Errorf("it has no end")
	}
	nl := "\n"
	if strings.Contains(text, "\r\n") {
		nl = "\r\n"
	}
	esc := func(s string) string {
		var b bytes.Buffer
		xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	if end > 0 && text[end-1] != '\n' {
		text, end = text[:end]+nl+text[end:], end+len(nl)
	}
	entry := strings.Join([]string{"  <Launch.Addon>", "    <Name>" + simEntryName + "</Name>", "    <Disabled>False</Disabled>",
		"    <Path>" + esc(exe) + "</Path>", "    <CommandLine>" + esc(args) + "</CommandLine>", "  </Launch.Addon>", ""}, nl)
	return text[:end] + entry + text[end:], nil
}

// setStartWithSim adds our entry to the sim's exe.xml (or takes it out).
func setStartWithSim(on bool, exe string) error {
	dirs := simConfigDirs()
	if len(dirs) == 0 {
		if !on {
			return nil
		}
		return fmt.Errorf("MSFS 2024's settings folder wasn't found. Start the sim once, then try again")
	}
	for _, d := range dirs {
		p := filepath.Join(d, "exe.xml")
		old, err := os.ReadFile(p)
		if os.IsNotExist(err) {
			if !on {
				continue
			}
			old = nil
		} else if err != nil {
			return err
		}
		t := textFile{newExeXML, "utf8"}
		if len(bytes.TrimSpace(old)) > 0 {
			t = decodeText(old)
			if err := wellFormed(t.text); err != nil {
				if !on {
					continue
				}
				return fmt.Errorf("the sim's list of add-ons to start (%s) is damaged, so it was left alone: %v", p, err)
			}
		}
		if on {
			if t.text, err = withOurEntry(t.text, exe, "--with-sim"); err != nil {
				return fmt.Errorf("the sim's list of add-ons to start (%s) couldn't be changed: %v", p, err)
			}
		} else {
			t.text = withoutOurEntry(t.text)
		}
		if err := wellFormed(t.text); err != nil {
			return fmt.Errorf("the sim's list of add-ons to start was left alone: %v", err)
		}
		b, err := t.bytes()
		if err != nil {
			return err
		}
		if bytes.Equal(b, old) {
			continue
		}
		if bak := p + ".before-whiskeesfx"; len(old) > 0 && !fileExists(bak) {
			if err := os.WriteFile(bak, old, 0644); err != nil {
				return err
			}
		}
		if err := writeFileAtomic(p, b); err != nil {
			return err
		}
	}
	return nil
}

// setOpenWith: "sim" (and close with it), "windows" (in the tray) or "manual". The caller holds a.mu.
func (a *App) setOpenWith(how string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if how == "sim" { // the new way first: if it fails, the old one still works
		if err := setStartWithSim(true, exe); err != nil {
			return err
		}
		setStartWithWindows(false, exe)
	} else {
		if err := setStartWithSim(false, exe); err != nil {
			return err
		}
		if err := setStartWithWindows(how == "windows", exe); err != nil {
			return err
		}
	}
	a.startsWin = how == "windows"
	a.cfg.OpenWith = how
	logf("app", false, "Opens: %s", map[string]string{"sim": "with MSFS, and closes with it", "windows": "with Windows", "manual": "when you open it"}[how])
	return nil
}

func (a *App) openWith() string {
	if a.cfg.OpenWith != "" {
		return a.cfg.OpenWith
	}
	if a.startsWin {
		return "windows"
	}
	return "manual"
}

// simClosing notices the sim closing. The sim has to have been seen first, so the app can be opened without it.
type simClosing struct {
	seen      bool
	refreshed bool // installed LightingFX packages checked against this app, once per run
	gone      int
}

// closed is asked every 10 s and is true from the second time running that a sim we saw isn't there.
func (w *simClosing) closed(running bool) bool {
	if running {
		w.seen, w.gone = true, 0
		return false
	}
	if w.seen {
		w.gone++
	}
	return w.gone >= 2
}

// watchSim, every 10 s: puts waiting effects in once the sim has closed, then closes the app too if it opened with it.
func (a *App) watchSim(w *simClosing) {
	a.mu.Lock()
	pending, follow := a.cfg.PendingPkgs != "", a.cfg.OpenWith == "sim"
	a.mu.Unlock()
	if !pending && !follow && w.refreshed {
		return
	}
	running, sure := simState()
	if !sure { // can't tell: never act on a guess
		return
	}
	closed := w.closed(running)
	if running {
		return
	}
	if !w.refreshed {
		w.refreshed = true
		a.mu.Lock()
		refreshPacks(a.cfg.Community)
		cleanLFXLeftovers(a.cfg.Community) // LightingFX test builds that are finished with
		a.mu.Unlock()
	}
	if pending {
		a.installPendingPackages(setProgress)
		a.mu.Lock()
		pending = a.cfg.PendingPkgs != ""
		a.mu.Unlock()
	}
	if follow && closed && getUpdate().Busy == "" && (!pending || w.gone > 12) { // 2 minutes for the sim to let go of its files
		logf("app", false, "The sim has closed, so WhiskeesFX is closing too")
		shutdown()
	}
}

// updateAtStart: the one time the app updates by itself. Later checks only say there's something new, because an
// update restarts the app and nobody wants that on final approach.
func (a *App) updateAtStart(justUpdated bool) {
	for try := 0; try < 6; try++ {
		a.mu.Lock()
		auto, agreed := a.cfg.AutoUpdate, a.cfg.AcceptedTerms == termsVersion
		a.mu.Unlock()
		if !auto {
			return
		}
		u := a.checkUpdate()
		if u.Error == "" {
			if !justUpdated && agreed && (u.AppNew || u.DataNew) && u.Busy == "" {
				logf("app", false, "Updating to %s", u.Latest)
				a.runUpdate()
			}
			return
		}
		select { // no internet yet
		case <-stopTicker:
			return
		case <-time.After(2 * time.Minute):
		}
	}
}

func (a *App) runUpdate() {
	setBusy("Updating…")
	if err := a.applyUpdate(setProgress); err != nil {
		setProgress("Update failed: " + err.Error())
		logf("app", true, "Update failed: %v", err)
	}
	setBusy("")
	a.checkUpdate()
}
