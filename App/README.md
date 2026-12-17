# WhiskeesFX app

A small Windows tray app for the VisualFX module: a window built around a drawing of your aircraft, automatic aircraft profiles,
test switches, live status, and automatic updates from GitHub Releases.

## How it runs

- **One background program, tiny and GPU-free.** `WhiskeesFX.exe` is a single Go program (about 13 MB of memory).
  It serves its settings page on `127.0.0.1:47821` and has a tray icon. It draws nothing and never touches
  the graphics card.
- **The window is opened on demand.** It's Edge in app mode with its own profile and `--disable-gpu`, so it's drawn
  by the CPU and takes no graphics memory, even while it's open. "Hide to tray", or closing it, shuts that window's
  processes completely, so they hold no memory at all.
- **While you fly** it checks file times every 2 s and reads a file only when it has changed. Twice a minute it
  checks start-with-Windows and the installed package versions, and every 6 hours it checks for updates.
- **The page itself** polls once a second, stops when the window is minimised, attaches its event listeners once,
  and only rebuilds the parts of the page whose data changed.

## Where things live

| What | Where |
|---|---|
| App settings, your tweaks | `%APPDATA%\WhiskeesFX\config.json` |
| Downloaded defaults + shipped profiles | `%APPDATA%\WhiskeesFX\defaults\` (replaced by updates) |
| Your own aircraft profiles | `%APPDATA%\WhiskeesFX\myprofiles\` (never touched by updates) |
| The settings window's Edge profile, downloads | `%LOCALAPPDATA%\WhiskeesFX\` |
| Live settings the module reads | `...\WASM\MSFS2024\whiskeesfx-visualfx\work\visualfx.ini` |

## The live file is always built the same way

`defaults` → `aircraft profile` → `your tweaks (all aircraft, then this aircraft)` → `Basic-view group switches and
strength` → `test switches`

- Updates replace the defaults, but your tweaks are applied on top, so they survive.
- Strength multiplies each effect's `gm_alpha`. It's skipped for any effect where adding the dial would take it over
  16, because the sim ignores all dials above that.
- Positions (`engine_*`, `main_gear_*`, `nose_gear_*`, `ground_y`, `var*`) changed in the app are saved for the
  current aircraft only.
- If someone edits the live file by hand, the app stops writing it and shows a Resume button.

## Developer mode (Will's PC)

On first run, if `C:\MSFS 2024 SDK\WhiskeesFX\VisualFX\visualfx.ini` exists, it becomes the source of the defaults.
Editing that master copy is picked up within 2 s, so live tuning works exactly as before. "Write my tweaks into the
defaults file" bakes your app tweaks into the master copy.

## Aircraft profiles

These are in `profiles/*.ini`, and the app picks one from the loaded aircraft's title (the longest `match=` wins).
Without a match it uses `generic.ini`, with the effects switched off until the aircraft has a profile. "New profile
for this aircraft" saves the current positions under the aircraft's title.

**Sharing:** "Copy to another aircraft" starts another aircraft's profile from an existing one, and "Export" and "Import"
turn a profile into one file and back. The format, shared with AudioFX, is described in [PROFILES.md](PROFILES.md).

## The window

`ui/index.html` is the whole window. The scene at the top is one of our own drawings (`ui/planes`, to scale from published
dimensions), chosen by the profile's `drawing=` line in its own colours, dimmed in the page for the dark theme. The
pointers and the spray, vapour and smoke use the measurements in `ui/planes/index.json`, so a new aircraft needs only its
drawings and its entry there. Nothing is animated: the sim needs the processor more than this does. The typeface is Manrope
(SIL Open Font License, `ui/fonts/LICENSE.txt`), built in so nothing is fetched from the internet.

## LightingFX

`lighting.go` (Fenix lights), `world.go` (car lights), `prebuilt.go` (ready-made packages: traffic lights, airport lights, distant aircraft)
and `lightroutes.go` (the page's requests). The light packages are built on the PC from the person's own sim and Fenix files
and never leave it; the release workflow stops if any such file is in the repo. `lights.ini` is written by the app.

## CameraFX

`camera/` is CameraFX (it used to be a separate program). `service.go` switches it on and off, `effects.go` turns what the
aircraft is doing into motion, `head.go` shapes head tracking, and the `*_windows.go` files talk to SimConnect, the Tobii
and MSFS's head-tracking input. `camerafx.go` joins it to the app. It's off until the person turns it on, and nothing of
it runs while it's off.

It needs `SimConnect.dll`, `NPClient64.dll` and (for a Tobii) `tobii_stream_engine.dll`. They belong to other companies,
so they're never included: `files.go` looks for them on the PC, and the Setup tab says what's missing. Settings stay in
`%APPDATA%\WhiskeesFX\CameraFX\settings.json`, where the old program kept them.

## Debug page and log

The Log page shows whether the sim is drawing frames, how many effects are playing and how many the sim dropped, and a
log of what the app did and what the module reported. "Save report" puts all of it, with your changes, in one text file
(never the GitHub token). The log is also kept in `%APPDATA%\WhiskeesFX\log\log.txt`, so it survives a freeze.

The app spots a freeze because the module rewrites `status.txt` every second while the sim draws frames. The counts of
dropped effects need module v15 or later.

## Releasing

1. Build the two Community packages with the SDK as usual.
2. Run `PUBLISH-RELEASE.bat 1.2.0 "What changed"`. It copies the packages into `packages\`, commits, tags and pushes.
3. GitHub Actions (`.github/workflows/release.yml`) builds `WhiskeesFX.exe` and publishes the release with
   `defaults.zip` and the package zips.
4. Installed apps pick it up on their next check:
   - Settings and profiles update straight away.
   - The packages update as soon as the sim is closed.
   - The app updates itself and restarts.

## Building by hand

```
cd App
cp ../VisualFX/visualfx.ini defaults/visualfx.ini
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=v0.1.0 -X main.defaultRepo=OWNER/REPO" -o WhiskeesFX.exe .
```

For testing on Linux, `go build` gives a version with no tray. Point `WFX_HOME`, `WFX_WORK` and `WFX_COMMUNITY`
at test folders.

## Opening with the sim, and updates

Settings > Open WhiskeesFX > With MSFS adds one entry to the sim's own `exe.xml` (a copy of the original is kept as `exe.xml.before-whiskeesfx`, and other add-ons' entries are never touched). The app then closes when the sim does. Updates install each time the app opens. Effect packages go in once the sim has closed, and only the ones that changed are downloaded (`packages.json` in the release).
