package main

// Sharing profiles: one file format and one code path for every part of WhiskeesFX (see PROFILES.md).
// A shared file is the profile's own .ini with a [share] section on top saying what it is. Each part says which
// sections its profiles have, how to check them, and where the person's own ones are kept.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const shareFormat = 1          // raise it when older apps couldn't read the file properly
const maxShareSize = 512 << 10 // a full profile is about 10 KB

type sharePart struct {
	ID, Name string
	Dir      func() string // where the person's own profiles live (never touched by updates)
	Ready    bool          // the app can use this part's profiles
	Section  func(sec string) bool
	Check    func(f *Ini) error
}

var shareParts = []*sharePart{
	{ID: "aerofx", Name: "AeroFX", Dir: myProfilesDir, Ready: true,
		Section: func(s string) bool {
			return s == "globals" || s == "replace" || s == "points" || strings.HasPrefix(s, "effect.") || strings.HasPrefix(s, "preset.")
		},
		Check: checkAero},
	// AudioFX's equaliser is still a separate test program: set Ready once the app can use its profiles.
	{ID: "audiofx", Name: "AudioFX", Dir: func() string { return filepath.Join(appDir(), "myaudio") }, Ready: false,
		Section: func(s string) bool { return s == "eq" }, Check: checkAudio},
}

func sharePartByID(id string) *sharePart {
	for _, p := range shareParts {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func checkAero(f *Ini) error {
	for _, kv := range f.Keys("globals") {
		if strings.HasPrefix(kv.Key, "var") { // which sim variable to read, not a number
			continue
		}
		if !isNumber(kv.Value) {
			return fmt.Errorf("%s isn't a number", kv.Key)
		}
	}
	for _, s := range f.Sections() {
		if !strings.HasPrefix(s, "effect.") {
			continue
		}
		if v, ok := f.Get(s, "offset"); ok {
			n := strings.Fields(v)
			if len(n) != 3 || !isNumber(n[0]) || !isNumber(n[1]) || !isNumber(n[2]) {
				return fmt.Errorf("the position of %s isn't three numbers", strings.TrimPrefix(s, "effect."))
			}
		}
	}
	for _, s := range []string{"globals", "points", "replace"} {
		if _, _, ok := f.sectionRange(s); ok {
			return nil
		}
	}
	if len(effectSections(f)) == 0 {
		return fmt.Errorf("it has no settings in it")
	}
	return nil
}

var audioBands = []string{"31", "62", "125", "250", "500", "1000", "2000", "4000", "8000", "16000"}

func checkAudio(f *Ini) error {
	if len(f.Keys("eq")) == 0 {
		return fmt.Errorf("it has no equaliser settings in it")
	}
	ok := map[string]bool{"preamp": true, "on": true}
	for _, b := range audioBands {
		ok["band_"+b] = true
	}
	for _, kv := range f.Keys("eq") {
		v, err := strconv.ParseFloat(kv.Value, 64)
		if !ok[kv.Key] || err != nil || !(math.Abs(v) <= 12) {
			return fmt.Errorf("the equaliser setting %s isn't valid", kv.Key)
		}
	}
	return nil
}

func isNumber(s string) bool {
	v, err := strconv.ParseFloat(s, 64)
	return err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) < 1e6
}

// oneLine makes typed text safe to keep as a value in an .ini (a "#" would start a comment there).
func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "#", " ")), " ")
	if r := []rune(s); len(r) > max {
		s = strings.TrimSpace(string(r[:max]))
	}
	return s
}

// ---- ini helpers ----

// put sets a value, adding the section at the end if it isn't there yet.
func (f *Ini) put(sec, key, value string) {
	if !f.Set(sec, key, value) {
		f.Lines = append(f.Lines, "", "["+sec+"]")
		f.Set(sec, key, value)
	}
}

func (f *Ini) deleteAll(sec string, keys ...string) {
	for _, k := range keys {
		for f.Delete(sec, k) {
		}
	}
}

func (f *Ini) removeSection(sec string) {
	for {
		a, b, ok := f.sectionRange(sec)
		if !ok || sec == "" {
			return
		}
		f.Lines = append(f.Lines[:a-1:a-1], f.Lines[b:]...)
	}
}

// mergeSections joins sections that appear more than once, so that every reader sees all of their lines.
func (f *Ini) mergeSections() {
	first, dup := map[string]bool{}, false
	for _, s := range f.Sections() {
		dup = dup || first[s]
		first[s] = true
	}
	if !dup {
		return
	}
	var order []string
	body := map[string][]string{}
	cur := ""
	for _, l := range f.Lines {
		if n, ok := sectionName(l); ok {
			if _, seen := body[n]; !seen {
				order = append(order, n)
				body[n] = []string{l}
			}
			cur = n
			continue
		}
		if cur == "" {
			body[""] = append(body[""], l)
		} else {
			body[cur] = append(body[cur], l)
		}
	}
	out := body[""]
	for _, n := range order {
		out = append(out, body[n]...)
	}
	f.Lines = out
}

// ---- baking: a profile with the person's own changes written into it ----

// baked gives the profile's file with the changes made to it in the app (those are kept apart, as tweaks). With
// all=true it also has the changes made for every aircraft in Advanced, so that somebody else gets the same effects.
// Caller holds a.mu.
func (a *App) baked(p *Profile, all bool) *Ini {
	f := p.ini.Clone()
	scopes := []string{p.ID}
	if all {
		scopes = []string{"all", p.ID}
	}
	var live *Ini
	if a.source != nil {
		live = a.source.Clone()
		p.apply(live)
	}
	for _, sc := range scopes {
		for _, t := range a.cfg.Tweaks {
			if t.Scope != sc {
				continue
			}
			switch t.Section {
			case "@points":
				f.put("points", t.Key, t.Value)
				continue
			case "":
				f.put("globals", t.Key, t.Value)
			default:
				f.put(t.Section, t.Key, t.Value)
			}
			if live != nil {
				live.Set(t.Section, t.Key, t.Value)
			}
		}
	}
	if live == nil {
		return f
	}
	// Effects that follow the intake lip, nozzle or engine bottom move by how far that point is from the profile's
	// own value. In the baked file that distance is zero, so their moved positions are written down instead.
	moved := live.Clone()
	a.applyStoredShifts(moved, p)
	for _, sec := range effectSections(moved) {
		was, _ := effective(live, sec, "offset")
		if now, ok := moved.Get(sec, "offset"); ok && now != was {
			f.put(sec, "offset", now)
		}
	}
	return f
}

// ---- export ----

type sharedFile struct {
	File string `json:"file"`
	Text string `json:"text"`
}

func shareFileName(name, part string) string {
	name = strings.ReplaceAll(name, " · ", " - ")
	var b strings.Builder
	for _, r := range name {
		if strings.ContainsRune(`\/:*?"<>|&#'`, r) || r < 32 {
			r = ' '
		}
		b.WriteRune(r)
	}
	n := strings.Trim(strings.Join(strings.Fields(b.String()), " "), ". ")
	if n == "" {
		n = "Profile"
	}
	return n + "." + part + ".ini"
}

// writeShared puts the [share] section on top of a profile. Used by every part.
func writeShared(part *sharePart, f *Ini, aircraft, from, note string) string {
	f = f.Clone()
	f.removeSection("share")
	f.deleteAll("profile", "official", "generic", "imported_from", "check_positions")
	head := []string{"# A WhiskeesFX profile. To use it: WhiskeesFX > " + part.Name + " > Import a profile.",
		"[share]", "format=" + itoa(shareFormat), "part=" + part.ID, "app=" + oneLine(strings.TrimPrefix(version, "v"), 30),
		"made=" + time.Now().Format("2006-01-02")}
	for _, kv := range [][2]string{{"for", aircraft}, {"from", from}, {"note", note}} {
		if v := oneLine(kv[1], 300); v != "" {
			head = append(head, kv[0]+"="+v)
		}
	}
	body := strings.Trim(f.String(), "\n")
	return strings.Join(head, "\n") + "\n\n" + body + "\n"
}

func (a *App) exportProfile(id, note string) (*sharedFile, error) {
	p := a.profileByID(id)
	if p == nil || p.Generic {
		return nil, fmt.Errorf("that profile isn't there any more")
	}
	from := ""
	if p.Official {
		from = p.source()
	}
	part := sharePartByID("aerofx")
	return &sharedFile{shareFileName(p.Name, part.ID), writeShared(part, a.baked(p, true), p.Type, from, note)}, nil
}

// ---- import ----

type Shared struct {
	Part     *sharePart `json:"-"`
	PartName string     `json:"part"`
	Name     string     `json:"name"`
	For      string     `json:"for"`
	App      string     `json:"app"`
	From     string     `json:"from"`
	Note     string     `json:"note"`
	Effects  int        `json:"effects"` // effects it changes
	Placed   int        `json:"placed"`  // positions it sets
	ini      *Ini
}

var errNotProfile = strErr("notprofile")

// readShared checks a file and reads it. Used by every part. Anything that isn't wholly a profile is refused.
func readShared(text string) (*Shared, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	if len(text) > maxShareSize || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		return nil, errNotProfile
	}
	f := ParseIni(text)
	name, _ := f.Get("profile", "name")
	if name = oneLine(name, 80); name == "" {
		return nil, errNotProfile
	}
	s := &Shared{Name: name}
	get := func(k string) string { v, _ := f.Get("share", k); return oneLine(v, 300) }
	s.App, s.For, s.From, s.Note = strings.TrimPrefix(get("app"), "v"), get("for"), get("from"), get("note")
	partID := "aerofx" // a plain profile file copied out of myprofiles has no [share]
	if _, _, ok := f.sectionRange("share"); ok {
		n, err := strconv.Atoi(get("format"))
		if err != nil || n < 1 {
			return nil, errNotProfile
		}
		if n > shareFormat {
			return nil, fmt.Errorf("This profile needs a newer WhiskeesFX. It was made with version %s and you have %s. Update the app, then import it again.", s.App, strings.TrimPrefix(version, "v"))
		}
		partID = get("part")
	}
	if s.Part = sharePartByID(partID); s.Part == nil {
		return nil, fmt.Errorf("This profile is for a part of WhiskeesFX that this version doesn't have. Update the app, then import it again.")
	}
	s.PartName = s.Part.Name
	if g, _ := f.Get("profile", "generic"); g == "1" {
		return nil, errNotProfile
	}
	for i, l := range f.Lines {
		t := strings.TrimSpace(l)
		if len(t) > 600 {
			return nil, errNotProfile
		}
		if t == "" || t[0] == '#' || t[0] == ';' {
			continue
		}
		if sec, ok := sectionName(l); ok {
			if sec != "profile" && sec != "share" && !s.Part.Section(sec) {
				return nil, errNotProfile
			}
		} else if !strings.Contains(t, "=") {
			return nil, fmt.Errorf("This profile is damaged: line %d isn't a setting. Nothing was imported.", i+1)
		}
	}
	f.mergeSections()
	if err := s.Part.Check(f); err != nil {
		return nil, fmt.Errorf("This profile can't be used: %s. Nothing was imported.", err.Error())
	}
	if s.For == "" {
		s.For, _ = f.Get("profile", "type")
	}
	for _, sec := range effectSections(f) {
		keys := f.Keys(sec)
		for _, kv := range keys {
			if kv.Key == "offset" {
				s.Placed++
			}
		}
		if len(keys) > 1 || len(keys) == 1 && keys[0].Key != "offset" {
			s.Effects++
		}
	}
	if !s.Part.Ready {
		return nil, fmt.Errorf("This is an %s profile. This version of the app can't use %s profiles yet, so nothing was imported.", s.PartName, s.PartName)
	}
	s.ini = f
	return s, nil
}

// saveShared writes an imported profile into its part's own folder: over `replace` (one of the person's own), or as
// a new file. Official profiles live in another folder and are never written to.
func saveShared(s *Shared, file string, name string, replace *Profile) (string, error) {
	f := s.ini.Clone()
	f.removeSection("share")
	f.deleteAll("profile", "official", "generic", "version", "changes", "check_positions", "imported_from", "based_on")
	f.put("profile", "name", name)
	f.put("profile", "imported_from", oneLine(filepath.Base(strings.ReplaceAll(file, `\`, "/")), 120))
	if s.From != "" {
		f.put("profile", "based_on", s.From)
	}
	if t, _ := f.Get("profile", "type"); t == "" && s.For != "" {
		f.put("profile", "type", s.For)
	}
	if s.Note != "" {
		a, _, _ := f.sectionRange("profile")
		f.Lines = append(f.Lines[:a:a], append([]string{"note=From whoever shared it: " + s.Note}, f.Lines[a:]...)...)
	}
	path := ""
	if replace != nil {
		path = replace.File
	} else {
		path = freeProfilePath(s.Part.Dir(), name)
	}
	return path, writeFileAtomic(path, []byte(strings.Trim(f.String(), "\n")+"\n"))
}

// freeProfilePath: "my-<name>.ini", numbered if taken. The "my-" keeps it apart from every shipped profile's id.
func freeProfilePath(dir, name string) string {
	os.MkdirAll(dir, 0755)
	id := strings.TrimSuffix("my-"+slug(name), "-")
	path := filepath.Join(dir, id+".ini")
	for i := 2; fileExists(path); i++ {
		path = filepath.Join(dir, fmt.Sprintf("%s-%d.ini", id, i))
	}
	return path
}

func (a *App) ownByName(name string) *Profile {
	for _, p := range a.profiles {
		if p.User && strings.EqualFold(p.Name, name) {
			return p
		}
	}
	return nil
}

// importProfile: mode "check" only looks; "new" adds it (numbering the name if it's taken); "replace" writes over the
// person's own profile of the same name. Caller holds a.mu.
func (a *App) importProfile(text, file, mode string, use bool) (map[string]any, error) {
	s, err := readShared(text)
	if err == errNotProfile {
		return nil, fmt.Errorf("“%s” isn't a WhiskeesFX profile, so nothing was imported.", file)
	}
	if err != nil {
		return nil, err
	}
	own := a.ownByName(s.Name)
	if mode != "new" && mode != "replace" {
		return map[string]any{"shared": s, "exists": own != nil}, nil
	}
	name := s.Name
	if mode == "replace" && own == nil {
		return nil, fmt.Errorf("your profile of that name isn't there any more")
	}
	if mode == "new" {
		for i := 2; a.ownByName(name) != nil; i++ {
			name = fmt.Sprintf("%s (%d)", s.Name, i)
		}
		own = nil
	}
	path, err := saveShared(s, file, name, own)
	if err != nil {
		return nil, err
	}
	id := strings.TrimSuffix(filepath.Base(path), ".ini")
	a.dropTweaks(id)
	if use && a.title != "" {
		a.useFor(a.title, id)
	}
	a.reloadProfiles()
	return map[string]any{"id": id, "name": name}, nil
}

// ---- the person's own profiles ----

func (a *App) dropTweaks(id string) {
	var keep []Tweak
	for _, t := range a.cfg.Tweaks {
		if t.Scope != id {
			keep = append(keep, t)
		}
	}
	a.cfg.Tweaks = keep
}

func (a *App) useFor(title, id string) {
	if a.cfg.Assign == nil {
		a.cfg.Assign = map[string]string{}
	}
	a.cfg.Assign[title] = id
	if title == a.title {
		a.cfg.ManualProfile = ""
	}
}

// reloadProfiles reads the profiles again straight away (instead of at the next 2 s check).
func (a *App) reloadProfiles() {
	a.saveConfig()
	a.profiles = loadProfiles(filepath.Join(defaultsDir(), "profiles"), myProfilesDir())
	a.profMod = profilesSignature()
	a.active = a.pickActive()
	a.composeLocked()
}

// ownProfile: one of the person's own, which are the only ones that can be renamed, deleted or marked.
func (a *App) ownProfile(id string) (*Profile, error) {
	p := a.profileByID(id)
	if p == nil {
		return nil, fmt.Errorf("that profile isn't there any more")
	}
	if !p.User || filepath.Dir(p.File) != filepath.Clean(myProfilesDir()) {
		return nil, fmt.Errorf("only your own profiles can be changed. Make a copy of this one first.")
	}
	return p, nil
}

func (a *App) renameProfile(id, name string) error {
	p, err := a.ownProfile(id)
	if err != nil {
		return err
	}
	if name = oneLine(name, 80); name == "" {
		return fmt.Errorf("type a name")
	}
	if o := a.ownByName(name); o != nil && o != p {
		return fmt.Errorf("you already have a profile called “%s”", o.Name)
	}
	p.ini.put("profile", "name", name)
	if err := p.save(); err != nil {
		return err
	}
	a.reloadProfiles()
	return nil
}

func (a *App) deleteProfile(id string) error {
	p, err := a.ownProfile(id)
	if err != nil {
		return err
	}
	if err := os.Remove(p.File); err != nil {
		return err
	}
	a.dropTweaks(id)
	for _, m := range []map[string]string{a.cfg.Assign, a.cfg.TypeDefault} {
		for k, v := range m {
			if v == id {
				delete(m, k)
			}
		}
	}
	if a.cfg.ManualProfile == id {
		a.cfg.ManualProfile = ""
	}
	a.reloadProfiles()
	return nil
}

func (a *App) markChecked(id string) error {
	p, err := a.ownProfile(id)
	if err != nil {
		return err
	}
	p.ini.deleteAll("profile", "check_positions")
	if err := p.save(); err != nil {
		return err
	}
	a.reloadProfiles()
	return nil
}

// ---- copy to another aircraft ----

// profileFor: the profile an aircraft title would use now, or nil if there's none of its own.
func (a *App) profileFor(title string) *Profile {
	p := a.profileByID(a.cfg.Assign[title])
	if p == nil {
		if p = pickProfile(a.profiles, title); p != nil && a.cfg.TypeDefault[p.Type] != "" {
			if d := a.profileByID(a.cfg.TypeDefault[p.Type]); d != nil {
				p = d
			}
		}
	}
	if p == nil || p.Generic {
		return nil
	}
	return p
}

// isPosition: keys in [globals] that say where things are on the aircraft.
func isPosition(key string) bool { return isGeometry(key) && !strings.HasPrefix(key, "var") }

var flapEffects = []string{"flap_vortex", "flap_vortex_2", "flap_vortex_3", "flap_vortex_4", "flap_vortex_5",
	"flap_vortex_ribs", "flap_vortex_2_ribs", "flap_vortex_3_ribs", "flap_vortex_4_ribs", "flap_vortex_5_ribs"}

// copyToAircraft starts another aircraft's profile from src. The effect settings come from src. What belongs to the
// aircraft (which N1 it reports, its flap lever, whether it has strakes) comes from the profile it has now, if any;
// with move, so do the positions: each shipped profile is already placed on its aircraft's own drawing.
func (a *App) copyToAircraft(src *Profile, title, match, name string, move bool) (*Profile, error) {
	match, name = oneLine(match, 120), oneLine(name, 80)
	if src == nil || src.Generic {
		return nil, fmt.Errorf("pick a profile to copy from")
	}
	if match == "" || matchScore(strings.ToLower(match), match) == 0 {
		return nil, fmt.Errorf("type part of the aircraft's title")
	}
	if title != "" && matchScore(strings.ToLower(title), match) == 0 {
		return nil, fmt.Errorf("“%s” isn't in that aircraft's title (%s)", match, title)
	}
	if name == "" {
		name = match + " (mine)"
	}
	if o := a.ownByName(name); o != nil {
		return nil, fmt.Errorf("you already have a profile called “%s”", o.Name)
	}
	if title == "" {
		title = match
	}
	to := a.profileFor(title)
	f := a.baked(src, false)
	f.deleteAll("profile", "name", "match", "generic", "official", "version", "note", "changes", "based_on", "imported_from", "type", "drawing", "check_positions")

	// engine N1 and the other sim variables the conditions read
	engine := to
	if engine == nil {
		for _, p := range a.profiles {
			if p.Generic {
				engine = p
			}
		}
	}
	for _, kv := range f.Keys("globals") {
		if strings.HasPrefix(kv.Key, "var") {
			f.deleteAll("globals", kv.Key)
		}
	}
	f.removeSection("replace")
	if engine != nil {
		for _, kv := range engine.ini.Keys("globals") {
			if strings.HasPrefix(kv.Key, "var") {
				f.put("globals", kv.Key, kv.Value)
			}
		}
		for _, r := range engine.replace { // the effect settings copied from src may name the old variable
			f.ReplaceAll(r[0], r[1])
		}
		if len(engine.replace) > 0 {
			f.Lines = append(f.Lines, "", "[replace]")
			for _, r := range engine.replace {
				f.Lines = append(f.Lines, r[0]+" => "+r[1])
			}
		}
	}
	typ, drawing := match, ""
	if to != nil {
		typ, drawing = to.Type, to.Drawing
		t := a.baked(to, false)
		take := func(sec, key string) {
			f.deleteAll(sec, key)
			if v, ok := t.Get(sec, key); ok {
				f.put(sec, key, v)
			}
		}
		for _, e := range flapEffects {
			take("effect."+e, "when")
		}
		take("effect.strake_vortex", "on")
		take("effect.strake_vortex_out", "on")
		take("points", "flap_labels")
		if move {
			for _, kv := range f.Keys("globals") {
				if isPosition(kv.Key) {
					f.deleteAll("globals", kv.Key)
				}
			}
			for _, kv := range t.Keys("globals") {
				if isPosition(kv.Key) {
					f.put("globals", kv.Key, kv.Value)
				}
			}
			f.removeSection("points")
			for _, kv := range t.Keys("points") {
				f.put("points", kv.Key, kv.Value)
			}
			for _, sec := range effectSections(f) {
				f.deleteAll(sec, "offset")
			}
			for _, sec := range effectSections(t) {
				if v, ok := t.Get(sec, "offset"); ok {
					f.put(sec, "offset", v)
				}
			}
		}
	}
	if typ == "" {
		typ = match
	}
	f.put("profile", "name", name)
	f.put("profile", "type", typ)
	f.put("profile", "match", match)
	f.put("profile", "based_on", src.source())
	if drawing != "" {
		f.put("profile", "drawing", drawing)
	}
	if to != src {
		f.put("profile", "check_positions", "1")
	}
	// the old file's opening comments describe the aircraft it was made for
	if a, _, ok := f.sectionRange("profile"); ok {
		f.Lines = append([]string{"# Copied from " + oneLine(src.Name, 80) + " for " + match + ", in the WhiskeesFX app"}, f.Lines[a-1:]...)
	}
	path := freeProfilePath(myProfilesDir(), name)
	if err := writeFileAtomic(path, []byte(strings.Trim(f.String(), "\n")+"\n")); err != nil {
		return nil, err
	}
	id := strings.TrimSuffix(filepath.Base(path), ".ini")
	a.dropTweaks(id)
	a.useFor(title, id)
	a.reloadProfiles()
	p := a.profileByID(id)
	if p == nil {
		return nil, fmt.Errorf("couldn't read the new profile back")
	}
	return p, nil
}

// source: how a copy names the profile it came from.
func (p *Profile) source() string {
	if p.Official {
		return p.Name + " (Whiskee official v" + p.Version + ")"
	}
	return p.Name
}

// ---- requests from the page ----

func shareRoutes(post func(path string, h func(body func(v any) bool) (map[string]any, error))) {
	locked := func(h func(body func(v any) bool) (map[string]any, error)) func(body func(v any) bool) (map[string]any, error) {
		return func(body func(v any) bool) (map[string]any, error) {
			app.mu.Lock()
			defer app.mu.Unlock()
			return h(body)
		}
	}
	bad := errf("bad request")
	post("/api/profile/export", locked(func(body func(v any) bool) (map[string]any, error) {
		var b struct{ ID, Note string }
		if !body(&b) {
			return nil, bad
		}
		s, err := app.exportProfile(b.ID, b.Note)
		if err != nil {
			return nil, err
		}
		return map[string]any{"file": s.File, "text": s.Text}, nil
	}))
	post("/api/profile/import", locked(func(body func(v any) bool) (map[string]any, error) {
		var b struct {
			Text, File, Mode string
			Use              bool
		}
		if !body(&b) {
			return nil, errf("That file is too big to be a profile, so nothing was imported.")
		}
		return app.importProfile(b.Text, b.File, b.Mode, b.Use)
	}))
	post("/api/profile/rename", locked(func(body func(v any) bool) (map[string]any, error) {
		var b struct{ ID, Name string }
		if !body(&b) {
			return nil, bad
		}
		return nil, app.renameProfile(b.ID, b.Name)
	}))
	post("/api/profile/delete", locked(func(body func(v any) bool) (map[string]any, error) {
		var b struct{ ID string }
		if !body(&b) {
			return nil, bad
		}
		return nil, app.deleteProfile(b.ID)
	}))
	post("/api/profile/checked", locked(func(body func(v any) bool) (map[string]any, error) {
		var b struct{ ID string }
		if !body(&b) {
			return nil, bad
		}
		return nil, app.markChecked(b.ID)
	}))
	// what the app knows about an aircraft title (for the copy dialog)
	post("/api/profile/target", locked(func(body func(v any) bool) (map[string]any, error) {
		var b struct{ Title string }
		if !body(&b) {
			return nil, bad
		}
		p := app.profileFor(strings.TrimSpace(b.Title))
		if p == nil {
			return map[string]any{}, nil
		}
		return map[string]any{"id": p.ID, "name": p.Name, "type": p.Type, "drawing": p.Drawing}, nil
	}))
	post("/api/profile/copy", locked(func(body func(v any) bool) (map[string]any, error) {
		var b struct {
			ID, Title, Match, Name string
			Move                   bool
		}
		if !body(&b) {
			return nil, bad
		}
		p, err := app.copyToAircraft(app.profileByID(b.ID), b.Title, b.Match, b.Name, b.Move)
		if err != nil {
			return nil, err
		}
		return map[string]any{"id": p.ID, "name": p.Name}, nil
	}))
}
