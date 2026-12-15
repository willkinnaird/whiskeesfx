# Shared profile files

One format and one code path (`share.go`) for every part of WhiskeesFX. A shared file is the profile's own `.ini` with
a `[share]` section on top. It's named `<name>.<part>.ini`, for example `Winter A320.aerofx.ini`.

```ini
[share]
format=1                 ; raised only when older apps couldn't read the file properly
part=aerofx              ; which part of WhiskeesFX it belongs to: aerofx, audiofx
app=0.15.0               ; the app version that wrote it
made=2026-12-15
for=Fenix A320           ; the aircraft it's for
from=Fenix A320 · CFM · sharklets (Whiskee official v1.0)   ; only for a copy of an official profile
note=Heavier snow from the reversers

[profile]
name=Winter A320
type=Fenix A320
match=FenixA320          ; used only when no other profile fits the aircraft
```

The rest of the sections belong to the part:

| Part | Sections | Kept in `%APPDATA%\WhiskeesFX\` |
|---|---|---|
| `aerofx` | `[globals]` `[replace]` `[points]` `[effect.*]` `[preset.*]` | `myprofiles\` |
| `audiofx` | `[eq]`: `on` (0 or 1), `preamp` and `band_31` `band_62` `band_125` `band_250` `band_500` `band_1000` `band_2000` `band_4000` `band_8000` `band_16000`, in dB from -12 to 12 | `myaudio\` |

## Rules

- **Export** writes in the person's own changes (kept apart in `config.json`), including the ones made in Advanced for
  every aircraft, so whoever imports it gets the same effects.
- **Import** refuses a file that isn't a profile, has a section its part doesn't know, has bad numbers, or has a newer
  `format`. It always saves to the person's own folder, never over an official profile, and asks before replacing one of
  their own. `official`, `version` and the like are dropped.
- An imported profile never takes over an aircraft by itself if another profile fits it. The person chooses it, or ticks
  "Use it now".
- A "#" starts a comment in these files, so it's removed from names and notes.

## Adding a part

Add an entry to `shareParts` in `share.go`: its id, name, folder, which sections it has and a check for its values.
`writeShared`, `readShared` and `saveShared` do the rest. **AudioFX** is already there with `Ready: false`, so importing
one of its files says it can't be used yet. When its controls are in the app, set `Ready: true`, and have
`exportProfile` / `importProfile` list its profiles from `myaudio\`.
