#!/usr/bin/env python3
"""AI bulbs TEST: brighter nav/beacon/strobe bulbs for FSLTL and FS Traffic AI aircraft.

Their light effects draw the visible bulb at 4-6% opacity (alpha 10-15 of 255), so lit lights are near invisible
at a distance. This copies the user's OWN installed effect files (never shipped by us), and in each particle whose
colour is bright (max RGB >= 100) but nearly transparent (alpha < 100) sets alpha to 180, and doubles MinProjSize
so the bulb keeps a minimum size far away. Dim halo particles are left alone. The result is a Community package
that loads after FSLTL and FS Traffic and overrides those effect files by name.

    ai_bulbs.py <dir with source .fx files> <out package dir>
"""
import json, os, re, sys, time

ALPHA_MIN_RGB, NEW_ALPHA = 100, 180


def fix(text):
    def col(m):
        r, g, b, a = (int(float(x)) for x in m.group(2).split(","))
        if max(r, g, b) >= ALPHA_MIN_RGB and a < 100:
            a = NEW_ALPHA
        return f"{m.group(1)}{r}, {g}, {b}, {a}"
    text = re.sub(r"(Color (?:Start|End)\s*=\s*)([ \t\d.]+,[ \t\d.]+,[ \t\d.]+,[ \t\d.]+)", col, text)
    text = re.sub(r"(MinProjSize\s*=\s*)([\d.]+)", lambda m: f"{m.group(1)}{float(m.group(2)) * 2:g}", text)
    return text


def main(src, out):
    eff = os.path.join(out, "effects")
    os.makedirs(eff, exist_ok=True)
    content, n = [], 0
    for f in sorted(os.listdir(src)):
        if not f.lower().endswith(".fx"):
            continue
        t = open(os.path.join(src, f), encoding="latin-1", newline="").read()
        open(os.path.join(eff, f), "w", encoding="latin-1", newline="").write(fix(t))
        n += 1
    for f in sorted(os.listdir(eff)):
        st = os.stat(os.path.join(eff, f))
        content.append({"path": "effects/" + f, "size": st.st_size, "date": int(st.st_mtime * 1e7) + 116444736000000000})
    json.dump({"content": content}, open(os.path.join(out, "layout.json"), "w"), indent=1)
    total = sum(c["size"] for c in content)
    json.dump({"dependencies": [], "content_type": "MISC", "title": "WhiskeesFX LightingFX - AI aircraft bulbs (test)",
               "manufacturer": "", "creator": "WhiskeesFX", "package_version": "0.1.0", "minimum_game_version": "1.0.0",
               "minimum_compatibility_version": "9.21.0.251", "export_type": "Community",
               "builder": "Microsoft Flight Simulator 2024", "package_order_hint": "SIMOBJECTS_PATCH",
               "release_notes": {"neutral": {"LastUpdate": "", "OlderHistory": ""}}, "total_package_size": "%020d" % total},
              open(os.path.join(out, "manifest.json"), "w"), indent=1)
    print(n, "effects")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
