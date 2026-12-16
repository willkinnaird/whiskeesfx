"""LightingFX: build the Fenix A32x exterior-light override package without the app.

Same rules as App/lighting.go (the app's Build & install button). Reads the user's own Fenix .fx files and writes
<Community>\\z-whiskeesfx-lightingfx-fenix (or aaa-). Only light values change:
  Intensity x group multiplier, Range x sqrt(multiplier), MinProjSize x --small, Volumetric 0 (--beams-off),
  ForceFlare=0 (--no-flare). Restart the sim afterwards.

  py make_fenix_lights.py "C:\\...\\Packages\\Community"            recommended settings, installs in place
  py make_fenix_lights.py COMMUNITY --out D:\\temp                   build somewhere else
  py make_fenix_lights.py COMMUNITY --landing 2.5 --prefix aaa- --keep-flare --small 1
  py make_fenix_lights.py COMMUNITY --landing 2 --nav 2 --landing-kelvin 4000   live-brightness ceiling + neutral LED colour
"""
import argparse, json, math, os, re, shutil, sys, time

VPATH = "SimObjects/Airplanes/FNX_32X/common/effects"
BASE = "whiskeesfx-lightingfx-fenix"
GROUPS = [("landing", ["Landing_Wing", "Landing_Nose"], 1.0), ("taxi", ["Taxi"], 1.0), ("turnoff", ["TurnOff"], 1.0),
          ("strobe", ["Strobe"], 1.0), ("beacon", ["Beacon"], 1.0), ("nav", ["Navigation"], 1.0), ("logo", ["Logo"], 1.0)]
COLOURABLE = {"landing", "taxi", "turnoff", "strobe", "logo"}   # white lights; nav and beacon keep their colours
FIXTURE = re.compile(r"_Wing(_IAE)?(_[LR])?_C\d|Wing_(CFM|IAE)(_L)?(_LED)?_C\d")
KEY = re.compile(r"(?im)^([ \t]*)(intensity|range|minprojsize|volumetric|forceflare)([ \t]*=[ \t]*)([-0-9.]+)")

def group_of(name):
    if not name.lower().endswith(".fx") or FIXTURE.search(name):
        return None
    for gid, parts, _ in GROUPS:
        if any(p in name for p in parts):
            return gid
    return None

def num(v):
    s = ("%.6f" % v).rstrip("0").rstrip(".")
    return s or "0"

def transform(src, mult, small, beams_off, no_flare):
    def sub(m):
        k, v = m.group(2).lower(), float(m.group(4))
        if k == "intensity": v *= mult
        elif k == "range": v *= math.sqrt(mult)
        elif k == "minprojsize" and small > 0: v *= small
        elif k == "volumetric" and beams_off: v = 0
        elif k == "forceflare" and no_flare: v = 0
        return m.group(1) + m.group(2) + m.group(3) + num(v)
    out = KEY.sub(sub, src)
    if no_flare and not re.search(r"(?im)^[ \t]*forceflare[ \t]*=", out):
        nl = "\r\n" if "\r\n" in out else "\n"
        i = out.lower().find("[lightattributes")
        if i >= 0:
            j = out.find("\n[", i + 1)
            if j < 0:
                out = out.rstrip("\r\n") + nl + "ForceFlare=0" + nl
            else:
                out = out[:j] + nl + "ForceFlare=0" + out[j:]
    return out

def kelvin_rgb(k):
    """Colour of a light at a colour temperature (Tanner Helland's black-body fit), same as App/lighting.go."""
    t = max(1000.0, min(40000.0, k)) / 100
    if t <= 66:
        r = 255.0
        g = 99.4708025861 * math.log(t) - 161.1195681661
    else:
        r = 329.698727446 * math.pow(t - 60, -0.1332047592)
        g = 288.1221695283 * math.pow(t - 60, -0.0755148492)
    if t >= 66:
        b = 255.0
    elif t <= 19:
        b = 0.0
    else:
        b = 138.5177312231 * math.log(t - 10) - 305.0447927307
    c = lambda v: int(math.floor(max(0.0, min(255.0, v)) + 0.5))
    return c(r), c(g), c(b)

COLOUR = re.compile(r"(?im)^([ \t]*Color (?:Start|End)[ \t]*=[ \t]*)(\d+)[ \t]*,[ \t]*(\d+)[ \t]*,[ \t]*(\d+)")

def recolour(src, kelvin):
    if kelvin <= 0:
        return src
    r, g, b = kelvin_rgb(kelvin)
    def sub(m):
        c = (int(m.group(2)), int(m.group(3)), int(m.group(4)))
        if min(c) < 80:
            return m.group(0)   # red, green and other coloured lights keep their colour
        peak = max(c) / 255.0   # colours carry brightness too (strobes are 90,90,90): keep the line's peak
        rnd = lambda v: int(math.floor(v * peak + 0.5))
        return "%s%d, %d, %d" % (m.group(1), rnd(r), rnd(g), rnd(b))
    return COLOUR.sub(sub, src)

GLOW = re.compile(r"(?im)^([ \t]*Color (?:Start|End)[ \t]*=[ \t]*\d+[ \t]*,[ \t]*\d+[ \t]*,[ \t]*\d+[ \t]*,[ \t]*)([0-9.]+)")

def scale_glow(src, glow):
    """4th Color Start/End value: how bright the glow sprite on the light itself is drawn (1 = Fenix)."""
    if glow <= 0 or glow == 1:
        return src
    return GLOW.sub(lambda m: m.group(1) + num(float(m.group(2)) * glow), src)

def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("community", help="your MSFS 2024 Community folder (where fnx-aircraft-a32x-common is)")
    ap.add_argument("--src", help="Fenix effects folder, if not in the Community folder")
    ap.add_argument("--out", help="where to write the package (default: the Community folder)")
    ap.add_argument("--prefix", default="z-", choices=["z-", "aaa-"])
    ap.add_argument("--small", type=float, default=0.5, help="distant sprite size multiplier (1 = Fenix stock)")
    ap.add_argument("--keep-flare", action="store_true")
    ap.add_argument("--beams-off", action="store_true", help="Volumetric=0. Not recommended: it made every light much brighter on the ground")
    for gid, _, d in GROUPS:
        ap.add_argument("--" + gid, type=float, default=d)
        ap.add_argument("--" + gid + "-glow", type=float, default=1, help="glow on the light itself (1 = Fenix)")
        if gid in COLOURABLE:
            ap.add_argument("--" + gid + "-kelvin", type=float, default=0, help="colour temperature, e.g. 3200 (0 = Fenix colour)")
    a = ap.parse_args()
    src = a.src or os.path.join(a.community, "fnx-aircraft-a32x-common", *VPATH.split("/"))
    if not os.path.isdir(src):
        sys.exit("Fenix light files not found: " + src)
    out_root = a.out or a.community
    for p in ("z-", "aaa-"):
        old = os.path.join(out_root, p + BASE)
        if os.path.isdir(old):
            man = open(os.path.join(old, "manifest.json"), encoding="utf-8", errors="ignore").read() if os.path.exists(os.path.join(old, "manifest.json")) else ""
            if '"creator": "WhiskeesFX"' not in man:
                sys.exit(old + " wasn't made by WhiskeesFX; not touching it")
            shutil.rmtree(old)
    root = os.path.join(out_root, a.prefix + BASE)
    dst = os.path.join(root, *VPATH.split("/"))
    os.makedirs(dst, exist_ok=True)
    mults = {gid: getattr(a, gid) for gid, _, _ in GROUPS}
    ft = int((time.time() + 11644473600) * 1e7)
    layout = []
    for n in sorted(os.listdir(src)):
        g = group_of(n)
        if not g:
            continue
        raw = open(os.path.join(src, n), "rb").read().decode("latin-1")
        k = getattr(a, g + "_kelvin", 0) if g in COLOURABLE else 0
        out = scale_glow(transform(raw, mults[g], a.small, a.beams_off, not a.keep_flare), getattr(a, g + "_glow", 1))
        data = recolour(out, k).encode("latin-1")
        open(os.path.join(dst, n), "wb").write(data)
        layout.append({"path": VPATH + "/" + n, "size": len(data), "date": ft})
        print("%-44s %-8s x%s" % (n, g, num(mults[g])))
    # The light masks (Texture=...) must sit next to our .fx copies, or every light loses its shape and floods.
    want = set()
    for e in layout:
        t = re.search(r"(?im)^[ \t]*Texture[ \t]*=[ \t]*([^\r\n]+)", open(os.path.join(dst, e["path"].split("/")[-1]), "rb").read().decode("latin-1"))
        if t:
            want.add(t.group(1).strip().upper())
    tsrc = os.path.join(src, "Texture")
    if os.path.isdir(tsrc):
        for n in sorted(os.listdir(tsrc)):
            base = n.upper()
            for suf in (".JSON", ".KTX2"):
                if base.endswith(suf):
                    base = base[:-len(suf)]
            if base not in want:
                continue
            os.makedirs(os.path.join(dst, "Texture"), exist_ok=True)
            data = open(os.path.join(tsrc, n), "rb").read()
            open(os.path.join(dst, "Texture", n), "wb").write(data)
            layout.append({"path": VPATH + "/Texture/" + n, "size": len(data), "date": ft})
    if not layout:
        shutil.rmtree(root)
        sys.exit("no Fenix exterior light files found in " + src)
    json.dump({"content": layout}, open(os.path.join(root, "layout.json"), "w"), indent=2)
    json.dump({"dependencies": [], "content_type": "MISC", "title": "WhiskeesFX LightingFX - Fenix exterior lights",
               "manufacturer": "", "creator": "WhiskeesFX", "package_version": "0.3.0", "minimum_game_version": "1.9.24",
               # MSFS 2024 builder flags: without them the sim treats this as a 2020 package and the lights flood
               "minimum_compatibility_version": "9.21.0.251", "export_type": "Community", "builder": "Microsoft Flight Simulator 2024",
               "release_notes": {"neutral": {"LastUpdate": "", "OlderHistory": ""}}, "package_order_hint": "CUSTOM_SIMOBJECTS",
               "total_package_size": "%020d" % sum(e["size"] for e in layout)}, open(os.path.join(root, "manifest.json"), "w"), indent=2)
    print("%d files -> %s\nRestart the sim to see the change." % (len(layout), root))

if __name__ == "__main__":
    main()
