package camera

// The three DLLs CameraFX uses belong to other people, so they don't come with WhiskeesFX. They're looked for where they
// normally are on the PC, and in a folder of ours the person can put them in. Only full paths are ever loaded.

import (
	"os"
	"path/filepath"
)

const simDLL, npDLL, tobiiDLL = "SimConnect.dll", "NPClient64.dll", "tobii_stream_engine.dll"

// Folder is where missing files can be put.
func Folder() string { return filepath.Join(filepath.Dir(settingsPath()), "files") }

func isFile(p string) bool { fi, err := os.Stat(p); return err == nil && fi.Mode().IsRegular() }

// FindAll lists the copies of a file, best first.
func FindAll(name string) []string {
	dirs := []string{Folder()}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		dirs = append(dirs, d, filepath.Join(d, "..", "CameraFX"), filepath.Join(d, "CameraFX"))
	}
	var pf []string
	for _, e := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		if v := os.Getenv(e); v != "" {
			pf = append(pf, v)
		}
	}
	switch name {
	case simDLL:
		for _, e := range []string{"MSFS2024_SDK", "MSFS_SDK"} {
			if v := os.Getenv(e); v != "" {
				dirs = append(dirs, filepath.Join(v, "SimConnect SDK", "lib"))
			}
		}
		dirs = append(dirs, `C:\MSFS 2024 SDK\SimConnect SDK\lib`, `C:\MSFS SDK\SimConnect SDK\lib`)
	case npDLL, tobiiDLL:
		for _, p := range pf {
			dirs = append(dirs, filepath.Join(p, "opentrack", "modules"), filepath.Join(p, "opentrack"))
		}
		if name == tobiiDLL {
			for _, p := range pf {
				for _, g := range []string{`Tobii\*`, `Tobii\*\*`} {
					m, _ := filepath.Glob(filepath.Join(p, g))
					dirs = append(dirs, m...)
				}
			}
			dirs = append(dirs, filepath.Join(os.Getenv("SystemRoot"), "System32"))
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, d := range dirs {
		if !filepath.IsAbs(d) {
			continue
		}
		p := filepath.Join(d, name)
		if !seen[p] && isFile(p) {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

type File struct {
	Name  string `json:"name"`
	Path  string `json:"path"` // "" = not found
	Need  bool   `json:"need"` // nothing works without it
	What  string `json:"what"`
	Where string `json:"where"` // where to get it
}

// Files: what's there and what's missing, for the Setup page.
func Files() []File {
	out := []File{
		{simDLL, "", true, "Tells CameraFX what the aircraft is doing", "It's in the MSFS 2024 SDK, in SimConnect SDK\\lib"},
		{npDLL, "", true, "Lets MSFS take the camera movement", "It comes with opentrack, in its modules folder"},
		{tobiiDLL, "", false, "Only for a Tobii eye tracker", "It comes with some Tobii and head-tracking programs. It has to be the 64-bit one"},
	}
	for i := range out {
		if p := FindAll(out[i].Name); len(p) > 0 {
			out[i].Path = p[0]
		} else {
			os.MkdirAll(Folder(), 0755) // so there's somewhere to put it
		}
	}
	if out[1].Path == "" { // MSFS may already have one from another program
		if t := CheckTracking(); t.Level == "ok" {
			out[1].Path = filepath.Join(t.Path, npDLL)
		}
	}
	return out
}
