#!/usr/bin/env python3
"""LightingFX world lights: build the z-whiskeesfx-lightingfx-world package from the user's OWN MSFS 2024 files.

Nothing from Asobo ships with WhiskeesFX. This reads the sim's stock vehicle light effects from
  <MSFS 2024>\\Packages\\fs-base-effects-legacy\\effects
and writes changed copies into a Community package on the same PC.

What changes (per file, see TWEAKS):
  MinProjSize  added: the smallest size the glow sprite is drawn on screen. Stock vehicle lights have none, so
               they shrink to nothing with distance; aircraft lights use 0.3-0.4 and stay visible as points.
               This is what should make road traffic read as headlight/tail-light points from the air.
  glow         4th value of Color Start/End (sprite brightness). The stock car headlight is 1 (barely drawn).
  colour       RGB of the sprite.
  sprite       X/Y Scale (m): smaller = sharper point up close.
  range        LightAttributes Range (m): the rotating beacons only light 2 m around them in stock.

Usage:
  make_world_lights.py --sim "C:\\...\\MSFS2024\\Packages" --out "<Community>\\z-whiskeesfx-lightingfx-world"
"""
import argparse, json, os, re, sys, time

PKG = "z-whiskeesfx-lightingfx-world"
SRC_REL = os.path.join("fs-base-effects-legacy", "effects")

# Test 1 (15 Dec): deliberately visible so we can tell which sim objects use which file.
TWEAKS = {
    # Car / ground-vehicle headlights: warm-white points.
    # Test 2 (15 Dec, after the first in-sim look): the points showed, but each car's 300 m spotlight washed the
    # motorway white. Less light on the road (intensity /3, reach 300 -> 80 m, no haze), points kept.
    "LIGHT_ASOBO_vehicle_headlight_white.fx": dict(rgb=(255, 244, 229), glow=10, minproj=0.25, scale=0.20,
                                                   intensity=15000, range=80, volumetric=0),
    # Tail lights: red points.
    "LIGHT_ASOBO_vehicle_backlight_red.fx":   dict(glow=12, minproj=0.25, scale=0.20),
    # Rotating beacons on airport / emergency vehicles: brighter, and actually light the ground around them.
    "LIGHT_ASOBO_vehicle_gyrolight_orange.fx": dict(glow=15, minproj=0.30, range=12),
    # Blue: stock is pure 0,0,255, which renders dark. Emergency LED blue is lighter and much brighter.
    # 15 Dec: the police light bar's rotating beacons use this file too; brighter again on request.
    "LIGHT_ASOBO_vehicle_gyrolight_blue.fx":   dict(rgb=(40, 110, 255), glow=40, minproj=0.45, range=22,
                                                    intensity=160000),
    "LIGHT_ASOBO_vehicle_gyrolight_red.fx":    dict(glow=15, minproj=0.30, range=12),
    "LIGHT_ASOBO_Gyrophare.fx":                dict(glow=15, minproj=0.30),
}


def set_key(text, section, key, value):
    """Set key=value inside [section]; add it at the end of the section if missing."""
    nl = "\r\n" if "\r\n" in text else "\n"
    m = re.search(r"(?m)^\[" + re.escape(section) + r"\]\s*$", text)
    if not m:
        raise ValueError("no [%s]" % section)
    start = m.end()
    nxt = re.search(r"(?m)^\[", text[start:])
    end = start + nxt.start() if nxt else len(text)
    body = text[start:end]
    pat = re.compile(r"(?m)^" + re.escape(key) + r"\s*=.*$")
    line = "%s=%s" % (key, value)
    if pat.search(body):
        body = pat.sub(line, body, count=1)
    else:
        body = body.rstrip("\r\n") + nl + line + nl + (nl if nxt else "")
    return text[:start] + body + text[end:]


def colour(text, rgb, glow):
    def fix(m):
        vals = [v.strip() for v in m.group(2).split(",")]
        if rgb:
            vals[0:3] = [str(c) for c in rgb]
        if glow is not None:
            vals[3] = ("%g" % glow)
        return m.group(1) + ", ".join(vals)
    return re.sub(r"(?m)^(Color (?:Start|End)=)(.*)$", fix, text)


def tweak(text, t):
    text = colour(text, t.get("rgb"), t.get("glow"))
    if "minproj" in t:
        text = set_key(text, "ParticleAttributes.0", "MinProjSize", " %g" % t["minproj"])
    if "scale" in t:
        s = "%g, %g" % (t["scale"], t["scale"])
        text = set_key(text, "Particle.0", "X Scale", s)
        text = set_key(text, "Particle.0", "Y Scale", s)
    if "intensity" in t:
        text = set_key(text, "LightAttributes.0", "Intensity", "%g" % t["intensity"])
    if "volumetric" in t:
        text = set_key(text, "LightAttributes.0", "Volumetric", "%g" % t["volumetric"])
    if "range" in t:
        text = set_key(text, "LightAttributes.0", "Range", "%g" % t["range"])
    return text


def filetime(path):
    return int(os.path.getmtime(path) * 10_000_000) + 116444736000000000


def build(sim_packages, out):
    src = os.path.join(sim_packages, SRC_REL)
    if not os.path.isdir(src):
        sys.exit("Can't find %s" % src)
    os.makedirs(os.path.join(out, "effects"), exist_ok=True)
    content, done = [], []
    for name, t in TWEAKS.items():
        p = os.path.join(src, name)
        if not os.path.isfile(p):
            print("skip (not in this sim):", name)
            continue
        raw = open(p, newline="").read()
        dst = os.path.join(out, "effects", name)
        with open(dst, "w", newline="") as f:
            f.write(tweak(raw, t))
        content.append({"path": "effects/" + name, "size": os.path.getsize(dst), "date": filetime(dst)})
        done.append(name)
    manifest = {
        "dependencies": [], "content_type": "MISC",
        "title": "WhiskeesFX LightingFX - World lights", "manufacturer": "", "creator": "WhiskeesFX",
        "package_version": "0.2.0", "minimum_game_version": "1.0.0",
        # MSFS 2024 builder flags: without them the sim treats this as a 2020 package and lights flood.
        "minimum_compatibility_version": "9.21.0.251", "export_type": "Community",
        "builder": "Microsoft Flight Simulator 2024",
        "release_notes": {"neutral": {"LastUpdate": "", "OlderHistory": ""}},
    }
    with open(os.path.join(out, "manifest.json"), "w") as f:
        json.dump(manifest, f, indent=2)
    with open(os.path.join(out, "layout.json"), "w") as f:
        json.dump({"content": content}, f, indent=2)
    return done


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--sim", required=True, help="MSFS 2024 Packages folder (contains fs-base-effects-legacy)")
    ap.add_argument("--out", required=True, help="output package folder")
    a = ap.parse_args()
    for n in build(a.sim, a.out):
        print("built", n)
