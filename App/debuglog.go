package main

// The app's log and its Debug page: what the app did, what the effects module reported, and when the sim went quiet.
// Entries are kept in memory for the page and added to %APPDATA%\WhiskeesFX\log\log.txt, so they survive a freeze or
// a restart of the PC (the file is renamed to log-old.txt at 1 MB, so it never grows past 2 MB in all).

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type LogEntry struct {
	N    int       `json:"n"`
	T    time.Time `json:"t"`
	Kind string    `json:"kind"` // app, sim, effects, camera
	Warn bool      `json:"warn"`
	Text string    `json:"text"`
	key  string
}

const maxLog = 1500
const maxLogFile = 1 << 20

type logBook struct {
	mu   sync.Mutex
	list []LogEntry
	n    int
	file string // "" = memory only (tests)
}

var book logBook

func startLog() {
	book.mu.Lock()
	book.file = filepath.Join(appDir(), "log", "log.txt")
	book.mu.Unlock()
	logf("app", false, "WhiskeesFX %s (%s) started", strings.TrimPrefix(version, "v"), edition)
}

func logf(kind string, warn bool, format string, a ...any) {
	book.add(kind, warn, "", fmt.Sprintf(format, a...))
}

// logSame is for things that repeat while a slider moves: within 10 s it updates the last line instead of adding one.
func logSame(key, format string, a ...any) { book.add("app", false, key, fmt.Sprintf(format, a...)) }

func (b *logBook) add(kind string, warn bool, key, text string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.n++
	e := LogEntry{b.n, time.Now(), kind, warn, text, key}
	if l := len(b.list); key != "" && l > 0 && b.list[l-1].key == key && e.T.Sub(b.list[l-1].T) < 10*time.Second {
		b.list[l-1] = e
		return
	}
	b.list = append(b.list, e)
	if len(b.list) > maxLog {
		b.list = append([]LogEntry(nil), b.list[len(b.list)-maxLog:]...)
	}
	if b.file == "" {
		return
	}
	os.MkdirAll(filepath.Dir(b.file), 0755)
	if fi, err := os.Stat(b.file); err == nil && fi.Size() > maxLogFile {
		os.Rename(b.file, filepath.Join(filepath.Dir(b.file), "log-old.txt"))
	}
	if f, err := os.OpenFile(b.file, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644); err == nil {
		f.WriteString(e.line() + "\r\n")
		f.Close()
	}
}

func (e LogEntry) line() string {
	mark := " "
	if e.Warn {
		mark = "!"
	}
	return fmt.Sprintf("%s %s %-7s %s", e.T.Format("2006-01-02 15:04:05"), mark, e.Kind, e.Text)
}

func (b *logBook) since(n int) []LogEntry {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := []LogEntry{}
	for _, e := range b.list {
		if e.N > n {
			out = append(out, e)
		}
	}
	return out
}

// ---- watching the sim through the module's status file (rewritten every second while the sim draws frames) ----

// quietAfter: how long without a new status before the sim counts as silent. The module (v17) rewrites it every second
// while the app asks (its window is open), otherwise every 10 s, so the app allows for that (statusSlow).
var quietAfter = 6 * time.Second

const statusQuick, statusSlow = 6 * time.Second, 25 * time.Second

type simWatch struct {
	seen      bool // a status has been read since the app started
	answering bool
	heard     time.Time // when the module last wrote
	frames    float64
	simTime   float64
	fps       float64
	events    []string
	checked   time.Time // last look at whether the sim is still running
	simUp     bool
	wasUp     bool
}

// newEvents: the part of cur that comes after prev (the module keeps only its last 30 events).
func newEvents(prev, cur []string) []string {
	for k := min(len(prev), len(cur)); k > 0; k-- {
		same := true
		for i := 0; i < k && same; i++ {
			same = prev[len(prev)-k+i] == cur[i]
		}
		if same {
			return cur[k:]
		}
	}
	return cur
}

var reEventTime = regexp.MustCompile(`^\s*[0-9.]+s\s+`)

// saidOnce: warnings about the settings themselves come back each time they load, so they go in the log once.
var saidOnce = map[string]bool{}
var reSettingsEvent = regexp.MustCompile(`longer than \d+ characters|more than \d+ params|didn't understand|preset '.*' not found`)

var reBadEvent = regexp.MustCompile(`(?i)fail|exception|refused|too (big|many)|longer than|more than|not found|didn't understand|keeps resetting`)

// logEvents adds the module's new events, counting repeats instead of listing them.
func logEvents(evs []string) {
	var order []string
	count := map[string]int{}
	for _, e := range evs {
		t := strings.TrimSpace(reEventTime.ReplaceAllString(e, ""))
		if t == "" {
			continue
		}
		if count[t]++; count[t] == 1 {
			order = append(order, t)
		}
	}
	for _, t := range order {
		if reSettingsEvent.MatchString(t) {
			if saidOnce[t] {
				continue
			}
			saidOnce[t] = true
		}
		switch n := count[t]; {
		case n >= 4 && strings.Contains(t, " on"):
			logf("effects", true, "%s: started %d times in a moment, so the sim keeps dropping it", t, n)
		case n > 1:
			logf("effects", reBadEvent.MatchString(t), "%s (%d times)", t, n)
		default:
			logf("effects", reBadEvent.MatchString(t), "%s", t)
		}
	}
}

// heardFromSim: the module has just written its status.
func (w *simWatch) heardFromSim(st SimStatus, at time.Time, now time.Time) {
	if !w.seen && now.Sub(at) > quietAfter { // left over from an earlier flight
		w.seen, w.heard, w.events, w.frames, w.simTime = true, at, st.Events, st.Frames, st.SimTime
		return
	}
	gap := at.Sub(w.heard)
	restarted := w.seen && st.Frames < w.frames
	switch {
	case !w.seen || restarted:
		logf("sim", false, "The effects module is running in the sim")
	case !w.answering:
		logf("sim", false, "The sim is drawing frames again after %s", short(gap))
	default:
		dt := st.SimTime - w.simTime
		if lost := gap.Seconds() - dt; lost > 1.5 {
			logf("sim", true, "The sim stuttered: about %.1f s without a frame (normal while a flight loads)", lost)
		}
	}
	if w.seen && !restarted && w.answering && gap > 0 {
		w.fps = (st.Frames - w.frames) / gap.Seconds()
	}
	logEvents(newEvents(w.events, st.Events))
	w.seen, w.answering, w.heard, w.events, w.frames, w.simTime = true, true, at, st.Events, st.Frames, st.SimTime
}

// askSim looks for the sim's process in the background (it takes a Windows command, which can be slow on a struggling
// PC, and must never hold the app up). known is false until the answer is in; each answer is used once.
var askSim = func() func() (up, known bool) {
	var mu sync.Mutex
	var busy, have, up bool
	return func() (bool, bool) {
		mu.Lock()
		defer mu.Unlock()
		if have {
			have = false
			return up, true
		}
		if !busy {
			busy = true
			go func() {
				u := simRunning()
				mu.Lock()
				up, have, busy = u, true, false
				mu.Unlock()
			}()
		}
		return false, false
	}
}()

// quiet: nothing new from the module. The sim is looked for at most once a minute, and only while it's silent.
func (w *simWatch) quiet(now time.Time, running func() (up, known bool)) {
	if !w.seen || now.Sub(w.heard) < quietAfter {
		return
	}
	if w.answering {
		up, known := running()
		if !known {
			return
		}
		w.answering, w.fps = false, 0
		w.checked, w.simUp = now, up
		w.wasUp = w.simUp
		last := "nothing"
		if n := len(w.events); n > 0 {
			last = strings.TrimSpace(reEventTime.ReplaceAllString(w.events[n-1], ""))
		}
		if w.simUp && strings.Contains(last, "treating as a new flight") {
			logf("sim", false, "The flight ended or a new one is loading (no frames for %s)", short(now.Sub(w.heard)))
		} else if w.simUp {
			logf("sim", true, "No frames from the sim for %s, but it's still open: it's frozen, loading or in a menu. Last effect event: %s", short(now.Sub(w.heard)), last)
		} else {
			logf("sim", false, "The sim has closed. Last effect event: %s", last)
		}
		return
	}
	if w.wasUp && now.Sub(w.checked) > time.Minute {
		up, known := running()
		if !known {
			return
		}
		w.checked, w.simUp = now, up
		if !w.simUp {
			w.wasUp = false
			logf("sim", false, "The sim closed without drawing another frame (last one %s ago)", short(now.Sub(w.heard)))
		}
	}
}

func short(d time.Duration) string {
	switch s := d.Seconds(); {
	case s < 90:
		return fmt.Sprintf("%.0f s", s)
	case s < 5400:
		return fmt.Sprintf("%.0f min", s/60)
	default:
		return fmt.Sprintf("%.1f hours", s/3600)
	}
}

// changedLines: how many lines of the settings differ (for the log).
func changedLines(old, now string) int {
	n := map[string]int{}
	for _, l := range strings.Split(old, "\n") {
		n[l]++
	}
	added, removed := 0, 0
	for _, l := range strings.Split(now, "\n") {
		if n[l]--; n[l] < 0 {
			added++
		}
	}
	for _, k := range n {
		removed += max(k, 0)
	}
	return max(added, removed)
}

// ---- the page and the report ----

func (a *App) debugView(after int) map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	w := &a.watch
	sim := map[string]any{"state": "none", "fps": w.fps, "starts": a.status.Starts, "refused": a.status.Refused, "module": a.status.Module}
	if w.seen && !w.heard.IsZero() {
		sim["heard"] = short(now.Sub(w.heard))
		switch {
		case w.answering:
			sim["state"] = "ok"
		case w.simUp:
			sim["state"] = "quiet"
		default:
			sim["state"] = "closed"
		}
	}
	playing := 0
	for _, e := range a.status.Effects {
		playing += e.Playing
	}
	sim["playing"] = playing
	sent := ""
	if !a.sentAt.IsZero() {
		sent = a.sentAt.Format("15:04:05")
	}
	return map[string]any{"sim": sim, "sent": sent, "paused": a.paused, "entries": book.since(after), "file": tidyPath(filepath.Join(appDir(), "log", "log.txt"))}
}

// tidyPath leaves the person's Windows name out of anything they might share.
func tidyPath(s string) string {
	if h, err := os.UserHomeDir(); err == nil && len(h) > 3 {
		s = strings.ReplaceAll(s, h, "~")
	}
	return s
}

// debugReport: everything useful for finding a problem, in one text file. Never the GitHub token or feedback address.
func (a *App) debugReport() sharedFile {
	a.mu.Lock()
	defer a.mu.Unlock()
	var b strings.Builder
	p := func(f string, v ...any) { fmt.Fprintf(&b, f+"\r\n", v...) }
	prof := "none"
	if a.active != nil {
		prof = a.active.source()
	}
	p("WhiskeesFX debug report, %s", time.Now().Format("2006-01-02 15:04:05"))
	p("app %s (%s)   module %s   effects %s", version, edition, orDash(a.pkgMod), orDash(a.pkgFx))
	p("aircraft: %s", orDash(a.title))
	p("profile: %s   chosen by hand: %v", prof, a.cfg.ManualProfile != "" || a.cfg.Assign[a.title] != "")
	p("settings file: %s", a.livePath())
	for n, g := range a.cfg.Groups {
		if g != nil && (g.Off || g.Strength != 1) {
			p("group %s: off=%v strength=%.0f%%", n, g.Off, g.Strength*100)
		}
	}
	p("test switches: %+v", a.tests)
	p("")
	p("--- your changes (%d) ---", len(a.cfg.Tweaks))
	for _, t := range a.cfg.Tweaks {
		p("%s | %s | %s = %s", t.Scope, t.Section, t.Key, t.Value)
	}
	p("")
	p("--- log ---")
	for _, e := range book.since(0) {
		p("%s", e.line())
	}
	p("")
	p("--- what the module last reported ---")
	if s, err := os.ReadFile(a.statusPath()); err == nil {
		b.WriteString(strings.ReplaceAll(strings.ReplaceAll(string(s), "\r\n", "\n"), "\n", "\r\n"))
	} else {
		p("nothing yet")
	}
	return sharedFile{"WhiskeesFX debug " + time.Now().Format("2006-01-02 15-04") + ".txt", tidyPath(b.String())}
}
