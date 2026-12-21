#!/usr/bin/env python3
"""Brighter AI nav lights: applied on top of ai_bulbs.py's output, to the Nav*/Navigation* effect files only.

Per particle block:
  bulb  (bright colour): MinProjSize x2.5 (stays a clear point far away), size x1.5
  halo  (dim colour, the soft glow around it): coloured like the bulb at HALO_A/255, MinProjSize at least 0.15
  light (LightAttributes Intensity > 0): x3, so it lights the wingtip and the ground under it

    ai_navboost.py <package dir>             (rewrites effects/*Nav*.fx and layout.json in place)
    ai_navboost.py <package dir> --more 3    (on top of an earlier run: about 3x brighter again)
"""
import json, os, re, sys

HALO_A = 70


def boost(text):
    parts = re.split(r"(?m)^(?=\[)", text)
    bulb = None
    for p in parts:  # bulb colour = first bright Color Start
        m = re.search(r"Color Start\s*=\s*([\d.]+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)", p)
        if m and max(float(x) for x in m.groups()) >= 100:
            bulb = tuple(int(float(x)) for x in m.groups())
            break
    out, prev = [], ""
    for p in parts:
        if p.startswith("[ParticleAttributes"):
            m = re.search(r"Color Start\s*=\s*([\d.]+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)", p)
            bright = m and max(float(x) for x in m.groups()) >= 100
            if bright:
                p = re.sub(r"(MinProjSize\s*=\s*)([\d.]+)", lambda k: f"{k.group(1)}{float(k.group(2)) * 2.5:g}", p)
                out[-1] = re.sub(r"(?m)^([XY] Scale=)([\d.]+), ([\d.]+)", lambda k: f"{k.group(1)}{float(k.group(2)) * 1.5:g}, {float(k.group(3)) * 1.5:g}", out[-1])
            elif bulb:
                p = re.sub(r"(Color (?:Start|End)\s*=\s*)[^\r\n]+", lambda k: f"{k.group(1)}{bulb[0]}, {bulb[1]}, {bulb[2]}, {HALO_A}", p)
                p = re.sub(r"(MinProjSize\s*=\s*)([\d.]+)", lambda k: f"{k.group(1)}{max(float(k.group(2)), 0.15):g}", p)
        elif p.startswith("[LightAttributes"):
            p = re.sub(r"(?m)^(Intensity\s*=\s*)([\d.]+)", lambda k: f"{k.group(1)}{float(k.group(2)) * 3:g}", p)
        out.append(p)
    return "".join(out)


def more(text, f):
    """f x brighter: light intensity x f, glow alpha x f (max 255), bulb and glow area x f (size x sqrt f)."""
    parts = re.split(r"(?m)^(?=\[)", text)
    k = f ** 0.5
    out = []
    for p in parts:
        if p.startswith("[ParticleAttributes"):
            p = re.sub(r"(Color (?:Start|End)\s*=\s*[\d.]+\s*,\s*[\d.]+\s*,\s*[\d.]+\s*,\s*)([\d.]+)",
                       lambda m: f"{m.group(1)}{min(255, round(float(m.group(2)) * f))}", p)
            p = re.sub(r"(MinProjSize\s*=\s*)([\d.]+)", lambda m: f"{m.group(1)}{float(m.group(2)) * k:.3g}", p)
            out[-1] = re.sub(r"(?m)^([XY] Scale=)([\d.]+), ([\d.]+)", lambda m: f"{m.group(1)}{float(m.group(2)) * k:.3g}, {float(m.group(3)) * k:.3g}", out[-1])
        elif p.startswith("[LightAttributes"):
            p = re.sub(r"(?m)^(Intensity\s*=\s*)([\d.]+)", lambda m: f"{m.group(1)}{float(m.group(2)) * f:g}", p)
        out.append(p)
    return "".join(out)


def main(pkg, factor=None):
    eff = os.path.join(pkg, "effects")
    n = 0
    for f in sorted(os.listdir(eff)):
        if re.search(r"_Nav", f) and f.lower().endswith(".fx"):
            path = os.path.join(eff, f)
            t = open(path, encoding="latin-1", newline="").read()
            open(path, "w", encoding="latin-1", newline="").write(more(t, factor) if factor else boost(t))
            n += 1
    lay = json.load(open(os.path.join(pkg, "layout.json")))
    for c in lay["content"]:
        fp = os.path.join(pkg, c["path"])
        if os.path.exists(fp):
            c["size"] = os.path.getsize(fp)
    json.dump(lay, open(os.path.join(pkg, "layout.json"), "w"), indent=1)
    man = json.load(open(os.path.join(pkg, "manifest.json")))
    man["total_package_size"] = "%020d" % sum(c["size"] for c in lay["content"])
    json.dump(man, open(os.path.join(pkg, "manifest.json"), "w"), indent=1)
    print(n, "nav effects boosted")


if __name__ == "__main__":
    main(sys.argv[1], float(sys.argv[3]) if len(sys.argv) > 3 and sys.argv[2] == "--more" else None)
