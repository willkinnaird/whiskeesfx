# LightingFX

Night lighting for MSFS 2024, built on the WhiskeesFX research doc
(https://claude.ai/artifact/H1cjiEwK3YffzUzUkihjVK). Goal: X-Plane-12-style nights - dark ground, small sharp
lights at real-world brightness, and light that scatters only when the air is wet.

## What's here (26 Nov 2026, untested in the sim)

| Part | Where | State |
| --- | --- | --- |
| Fenix exterior lights override, generated from the user's own Fenix files | `App/lighting.go`, LightingFX tab in the app | Built, unit-tested, tested on the real Fenix files |
| Same generator without the app | `LightingFX/tools/make_fenix_lights.py` | Output identical to the app's |
| Rain / fog / cloud light effects (strobe flash in cloud, beacon glow, rain and snow in the landing lights, beam in fog, taxi-light fog) | `VisualFX/visualfx.ini`, group LIGHTING, all `on=0` | Written, needs tuning in the sim |
| Night ReShade preset | `LightingFX/reshade/` | Starting values |
| UserCfg post-processing test | `LightingFX/UserCfg-PostProcess-test.txt` | To test |

## Fenix override: what changes

Only these values, in the 39 exterior beam files (fixture glows on the wing are left alone):

- `Intensity` x group multiplier (recommended: landing/taxi/turn-off/strobes x2, beacons/nav/logo x1.5)
- `Range` x sqrt(multiplier) - Range only cuts the reach off, so it grows with intensity
- `MinProjSize` x0.5 - smaller distant sprites (points, not blobs)
- `Volumetric` 0 - no foggy beams in clear air (the LIGHTING effects add them back when humid)
- `ForceFlare=0` - no starburst flare

Nothing from Fenix ships with WhiskeesFX: the app builds the package on the user's PC from their own files.

## First test in the sim

1. Install (app: LightingFX -> Build & install, or the prebuilt package + `INSTALL-LIGHTINGFX-FENIX.bat`).
2. Restart MSFS 2024. Night, clear weather, Fenix at the gate: lights brighter, no starbursts, no fog in front of
   the landing lights, small distant points from an outside view at 1-2 km.
3. Nothing changed? Load order: switch to `aaa-` and restart.
4. In AeroFX Advanced, switch the LIGHTING effects on one at a time in cloud/rain/fog at night and tune.
   If they never appear, the Fenix may not drive `A:LIGHT ... ON`; find its LVars with `lvar_search`.

## Next

- Map MSFS 2024's own airport / street / window / pitch light files (DevMode -> Tools -> Virtual File System).
- Airport lights at night intensity steps; UK street lights from OpenStreetMap (LED vs sodium, part-night).
- Wet-ground reflection streaks; city glow on cloud bases.

## World lights and police car (15 Dec 2026, in the app)

LightingFX page → **World lights** and **Police car** (App/world.go, App/police.go, App/spawn_windows.go).

- **World lights**: built on the user's PC from the sim's own `fs-base-effects-legacy\effects` vehicle light files
  (found under the Steam / Xbox install, or the folder set on the page). Road traffic headlights and tail lights get
  a minimum on-screen size and glow so they show as points from the air; the light thrown on the road is cut so
  motorways don't wash out; beacons are brighter and light the ground, blue is an LED blue. Four sliders scale the
  tuned values. Output is byte-identical to `tools/make_world_lights.py` at ×1. Nothing from Asobo ships.
- **Police car**: our own package (`assets/police`, the SDK's compiled output: plain text) adds an invisible ground
  vehicle `WFX_Police_Lightbar` carrying two of the sim's blue rotating beacons at roof height. Parked at the same
  spot as the sim's `Microsoft_Car_EUR_04_White` it makes a police car. "Park a police car ahead" uses SimConnect
  (needs `SimConnect.dll` next to the app, in `..\CameraFX`, or the SDK) and Clear removes it.
- Tested in the sim: road traffic points (test 2 values), beacon light reach, the rotating blue light bar (chosen
  over our own LED flasher, which also works as beacon-type lights; strobe-type lights can't be switched on).
- Not yet: police cars in road traffic (needs the default traffic car IDs from Developer Mode), airport light
  fixtures (need replacement models), traffic lights (OpenStreetMap placement).
