"""WhiskeesFX LightingFX: runway and taxiway lights with less glare and light on the ground.

The sim builds its runway edge and taxiway lights from small models in its global prop library (RUNWAY_Tips_*,
Taxi_Light_*). A Community package with models of the SAME GUIDs replaces them at every airport. Ours are our own:
a simple fitting, the lamp(s) aimed as the sim aims them (position, direction, colour, beam from
../data/airport_lights.json, read from the sim's library in Developer Mode's VFS on 16 Dec 2026), at a lower
brightness, plus a soft light shining down so each fitting leaves a small pool of light on the pavement.

    python airport_lights.py --out <airport-src>
"""
import argparse, json, os, sys

sys.path.insert(0, os.path.dirname(__file__))
from light_models import lamp, boxes_mesh  # noqa: E402

HERE = os.path.dirname(__file__)
DOWN = [0.70710678, 0.0, 0.0, 0.70710678]  # +90 deg about X: the light's +Z axis to straight down (sim street lamps)

# brightness (cd) of the visible lamp, and of the ground spill, by colour; the default lamps glare as big blobs
LAMP_CD = {"white": 150.0, "red": 100.0, "green": 60.0, "yellow": 70.0, "blue": 35.0}   # v3, 17 Dec: about 1/3 of v2, still blobs at 500
SPILL_CD = {"white": 18.0, "red": 11.0, "green": 9.0, "yellow": 10.0, "blue": 6.0}
SPILL_H = 1.2       # m above the fitting: a pool about 4 m across
SPILL_CONE = 140.0
# v2: a little light up onto aircraft passing over or beside the light (gear, belly, fuselage side), no glow sprite
UP = [-0.70710678, 0.0, 0.0, 0.70710678]   # -90 deg about X: the light's +Z axis straight up
UP_CD = {"white": 40.0, "red": 24.0, "green": 20.0, "yellow": 24.0, "blue": 12.0}   # x4 on 17 Dec: ~12 lux on an A320 belly at 1.8 m, like the pool on the ground (was ~3)
UP_CONE = 160.0
# 24 Dec: off for frame rate. It was a real light at every fitting (a third of all our lights) and rarely lit
# anything; the runway and taxiway fittings are shared by edge and centreline lights, so it can't be kept on
# centrelines only.
UP_LIGHT = False
# v2: warm white (about 3000 K, halogen) instead of the sim's pure white; linear RGB
WARM_WHITE = [1.0, 0.67, 0.40]


def colour_name(c):
    r, g, b = c
    if b > 0.5 and r < 0.3:
        return "blue"
    if r > 0.9 and g > 0.9 and b > 0.9:
        return "white"
    if r > 0.9 and g > 0.8:
        return "yellow"
    if r > 0.9:
        return "red"
    return "green"


def fitting(name):
    """(boxes, lamp height) for our own simple fitting."""
    if name.startswith("RUNWAY_Tips_"):          # inset runway edge/threshold light, flush: 42 cm disc as a low box
        return [(-0.2, -0.01, -0.2, 0.2, 0.025, 0.2)], 0.02
    if name == "Taxi_Light_02":                  # blue taxiway edge light: short stalk and a cap
        return [(-0.025, 0.0, -0.025, 0.025, 0.3, 0.025), (-0.06, 0.3, -0.06, 0.06, 0.38, 0.06)], 0.34
    return [(-0.15, -0.01, -0.15, 0.15, 0.03, 0.15)], 0.03   # in-pavement taxiway lights


def build(entry):
    boxes, h = fitting(entry["name"])
    nodes, seen = [], set()
    for i, l in enumerate(entry["lights"]):
        col = colour_name(l["color"])
        rgb = WARM_WHITE if col == "white" else l["color"]
        t = l["t"] or [0, 0, 0]
        n = lamp("Lamp%d" % i, (t[0], h, t[2]), rgb, LAMP_CD[col], cone=l["cone"] or 360.0,
                 symmetric=l["sym"], night_only=True)
        n["rotation"] = l["r"]
        # the visible point only: a flush lamp aimed along the ground paints long stripes on it (seen 16 Dec);
        # the pool on the pavement comes from the Spill light (the Up light onto aircraft is off: UP_LIGHT)
        n["extensions"]["ASOBO_street_light"]["flare_only"] = True
        nodes.append(n)
        if col not in seen:  # one pool per colour
            seen.add(col)
            s = lamp("Spill%d" % i, (0.0, h + SPILL_H, 0.0), rgb, SPILL_CD[col], cone=SPILL_CONE,
                     night_only=True, flare=False)
            s["rotation"] = DOWN
            nodes.append(s)
            if UP_LIGHT:
                u = lamp("Up%d" % i, (0.0, h + 0.05, 0.0), rgb, UP_CD[col], cone=UP_CONE, night_only=True, flare=False)
                u["rotation"] = UP
                nodes.append(u)
    data, views, acc = boxes_mesh(boxes)
    allnodes = [{"name": "Fitting", "mesh": 0, "extensions": {"ASOBO_unique_id": {"id": "Fitting"}}}] + nodes
    doc = {"asset": {"version": "2.0", "generator": "WhiskeesFX LightingFX airport_lights.py",
                     "extensions": {"ASOBO_normal_map_convention": {"tangent_space_convention": "DirectX"}}},
           "extensionsUsed": ["ASOBO_normal_map_convention", "ASOBO_street_light", "ASOBO_unique_id"],
           "scene": 0, "scenes": [{"nodes": list(range(len(allnodes)))}], "nodes": allnodes,
           "materials": [{"name": "WFX_Fitting", "pbrMetallicRoughness": {"baseColorFactor": [0.18, 0.18, 0.17, 1.0],
                          "metallicFactor": 0.6, "roughnessFactor": 0.5}}],
           "meshes": [{"name": "Fitting", "primitives": [{"attributes": {"POSITION": 0, "NORMAL": 1, "TEXCOORD_0": 2},
                                                           "indices": 3, "mode": 4, "material": 0}]}],
           "buffers": [{"uri": entry["name"] + ".bin", "byteLength": len(data)}], "bufferViews": views, "accessors": acc}
    return doc, data


def write(out):
    entries = json.load(open(os.path.join(HERE, "..", "data", "airport_lights.json")))
    d = os.path.join(out, "PackageSources", "modelLib", "WhiskeesFX")
    os.makedirs(d, exist_ok=True)
    for e in entries:
        doc, data = build(e)
        with open(os.path.join(d, e["name"] + ".gltf"), "w", newline="\r\n") as f:
            json.dump(doc, f, indent=1)
        with open(os.path.join(d, e["name"] + ".bin"), "wb") as f:
            f.write(data)
        with open(os.path.join(d, e["name"] + ".xml"), "w", newline="\r\n") as f:
            f.write('<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo guid="{%s}" version="1.1">\n'
                    '\t<LODS>\n\t\t<LOD minSize="0" ModelFile="%s.gltf"/>\n\t</LODS>\n</ModelInfo>\n' % (e["guid"], e["name"]))
    print(len(entries), "replacement models")


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    write(ap.parse_args().out)
