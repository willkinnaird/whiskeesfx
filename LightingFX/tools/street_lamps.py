#!/usr/bin/env python3
"""LightingFX street lamps: two light-only models for tools/streetlights (UK street lights).

    street_lamps.py --out streetlights-src      writes PackageSources/modelLib/WhiskeesFX/WFX_StreetLamp_*.gltf/.bin/.xml

A lamp head 8 m up (a typical UK column), on at night only, omni so it reads as a point from the air and lights the
road under it. Colours: LED about 4000 K, high-pressure sodium about 2000 K. A tiny dark head gives the model real
bounds (light-only models get culled); no column, so nothing shows by day where the scenery has its own.
"""
import argparse, json, os
from light_models import lamp, gltf

GUIDS = {  # fixed: tools/streetlights/main.go places these
    "WFX_StreetLamp_LED": "{a4d1c7e2-3b58-4f0a-9c61-5e2b7f1d8a01}",
    "WFX_StreetLamp_Sodium": "{a4d1c7e2-3b58-4f0a-9c61-5e2b7f1d8a02}",
}
HEIGHT = 8.0
LED = [1.0, 0.64, 0.37]       # linear; ~ (255, 209, 163) sRGB, 4000 K
SODIUM = [1.0, 0.26, 0.012]   # linear; ~ (255, 140, 25) sRGB, high-pressure sodium
CD = 300.0                    # first guess: tune in the sim like the airport lamps (they went 450 -> 150)


def write(out):
    d = os.path.join(out, "PackageSources", "modelLib", "WhiskeesFX")
    os.makedirs(d, exist_ok=True)
    head = [(-0.15, HEIGHT + 0.05, -0.25, 0.15, HEIGHT + 0.2, 0.25)]
    for name, col in (("WFX_StreetLamp_LED", LED), ("WFX_StreetLamp_Sodium", SODIUM)):
        doc, data = gltf([lamp("Lamp", (0, HEIGHT, 0), col, CD, night_only=True)], name, head)
        with open(os.path.join(d, name + ".gltf"), "w", newline="\r\n") as f:
            json.dump(doc, f, indent=1)
        with open(os.path.join(d, name + ".bin"), "wb") as f:
            f.write(data)
        with open(os.path.join(d, name + ".xml"), "w", newline="\r\n") as f:
            f.write('<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo guid="%s" version="1.1">\n'
                    '\t<LODS>\n\t\t<LOD minSize="0" ModelFile="%s.gltf"/>\n\t</LODS>\n</ModelInfo>\n' % (GUIDS[name], name))
        print(name, GUIDS[name])


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    write(ap.parse_args().out)
