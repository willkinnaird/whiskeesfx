#!/usr/bin/env python3
"""LightingFX: light-only MSFS 2024 models, written as glTF by hand (no Blender).

The MSFS 2024 Blender exporter (SDK Tools/Blender/addons/io_scene_gltf2_msfs_2024) stores a scenery light as a glTF
node with the ASOBO_street_light extension. Its fields (from msfs_lights.py, MSFS2024LightPropertiesEnum):

  color [r,g,b] linear 0..1      intensity (candela)        day_night_cycle (on only at night)
  daytime_intensity (cd, only when day_night_cycle is false)
  cone_angle (deg, 360 = omni)   has_symmetry (mirror the cone backwards)
  flash_frequency (per MINUTE)   flash_duration (s)          flash_phase (s)
  rotation_speed (RPM)           rotation_phase              random_phase (de-sync identical instances)
  flare_enabled, flare_only

So flashing police bars, cycling traffic lights and photometric airport lights are just data: a node per lamp.

Everything here is our own content. Models are built into a package with the SDK (fspackagetool) on the dev PC;
the output is plain files we can ship (like the police light bar).

  light_models.py --out <SDK project folder>      writes PackageSources/modelLib/*.gltf + *.xml
"""
import argparse
import struct, json, os, uuid

# Fixed GUIDs: placement files and the traffic list refer to these, so they must never change.
GUIDS = {
    "WFX_TrafficLight_UK_A": "{7c1e3a52-5d0b-4f8e-9a61-1f2b7e4c9d01}",
    "WFX_TrafficLight_UK_B": "{7c1e3a52-5d0b-4f8e-9a61-1f2b7e4c9d02}",
    "WFX_TrafficLight_UK_C": "{7c1e3a52-5d0b-4f8e-9a61-1f2b7e4c9d03}",
    "WFX_Police_Traffic_UK": "{3d9b0f6e-8a24-4c7d-b513-6e0a2f9c4b11}",
}

RED, AMBER, GREEN = [1.0, 0.04, 0.0], [1.0, 0.42, 0.0], [0.05, 1.0, 0.45]
LED_BLUE = [0.02, 0.18, 1.0]   # linear; ~ (40, 110, 255) sRGB, the blue tested on 15 Dec


def lamp(name, pos, color, cd, *, cone=360.0, symmetric=False, freq=0.0, dur=0.2, phase=0.0,
         random_phase=False, night_only=False, day_cd=None, flare=True):
    ext = {"color": color, "intensity": float(cd), "day_night_cycle": night_only, "cone_angle": float(cone),
           "has_symmetry": symmetric, "flash_frequency": float(freq), "flash_duration": float(dur),
           "flash_phase": float(phase), "rotation_phase": 0.0, "rotation_speed": 0.0,
           "random_phase": random_phase, "flare_enabled": flare, "flare_only": False}
    if not night_only:
        ext["daytime_intensity"] = float(day_cd if day_cd is not None else cd)
    return {"name": name, "translation": [round(v, 4) for v in pos],
            "extensions": {"ASOBO_street_light": ext, "ASOBO_unique_id": {"id": name}}}


def boxes_mesh(boxes):
    """Flat-shaded boxes (x0,y0,z0,x1,y1,z1) as one mesh: (bin bytes, accessors/bufferViews json bits)."""
    P, N, I = [], [], []
    for x0, y0, z0, x1, y1, z1 in boxes:
        faces = [((1, 0, 0), [(x1, y0, z0), (x1, y1, z0), (x1, y1, z1), (x1, y0, z1)]),
                 ((-1, 0, 0), [(x0, y0, z1), (x0, y1, z1), (x0, y1, z0), (x0, y0, z0)]),
                 ((0, 1, 0), [(x0, y1, z0), (x0, y1, z1), (x1, y1, z1), (x1, y1, z0)]),
                 ((0, -1, 0), [(x0, y0, z1), (x0, y0, z0), (x1, y0, z0), (x1, y0, z1)]),
                 ((0, 0, 1), [(x0, y0, z1), (x1, y0, z1), (x1, y1, z1), (x0, y1, z1)]),
                 ((0, 0, -1), [(x1, y0, z0), (x0, y0, z0), (x0, y1, z0), (x1, y1, z0)])]
        for n, q in faces:
            b = len(P)
            P += q; N += [n] * 4
            I += [b, b + 1, b + 2, b, b + 2, b + 3]   # counter-clockwise seen from outside
    pos = b"".join(struct.pack("<3f", *p) for p in P)
    nor = b"".join(struct.pack("<3f", *n) for n in N)
    uv = b"".join(struct.pack("<2f", (k % 4) in (1, 2), (k % 4) in (2, 3)) for k in range(len(P)))
    idx = b"".join(struct.pack("<H", i) for i in I)
    idx += b"\0" * (-len(idx) % 4)
    data = pos + nor + uv + idx
    lo = [min(p[k] for p in P) for k in range(3)]; hi = [max(p[k] for p in P) for k in range(3)]
    o = 0
    views = []
    for blob, stride in ((pos, 12), (nor, 12), (uv, 8), (idx, None)):
        v = {"buffer": 0, "byteOffset": o, "byteLength": len(I) * 2 if stride is None else len(blob)}
        if stride:
            v["byteStride"] = stride
        views.append(v); o += len(blob)
    acc = [{"bufferView": 0, "componentType": 5126, "count": len(P), "type": "VEC3", "min": lo, "max": hi},
           {"bufferView": 1, "componentType": 5126, "count": len(N), "type": "VEC3"},
           {"bufferView": 2, "componentType": 5126, "count": len(P), "type": "VEC2"},
           {"bufferView": 3, "componentType": 5123, "count": len(I), "type": "SCALAR"}]
    return data, views, acc


def gltf(nodes, name, boxes):
    """Lights plus a small dark housing, so the model has real bounds (light-only models get culled)."""
    data, views, acc = boxes_mesh(boxes)
    mesh_node = {"name": "Housing", "mesh": 0, "extensions": {"ASOBO_unique_id": {"id": "Housing"}}}
    allnodes = [mesh_node] + nodes
    doc = {"asset": {"version": "2.0", "generator": "WhiskeesFX LightingFX light_models.py",
                     "extensions": {"ASOBO_normal_map_convention": {"tangent_space_convention": "DirectX"}}},
           "extensionsUsed": ["ASOBO_normal_map_convention", "ASOBO_street_light", "ASOBO_unique_id"],
           "scene": 0, "scenes": [{"nodes": list(range(len(allnodes)))}], "nodes": allnodes,
           "materials": [{"name": "WFX_Housing", "pbrMetallicRoughness": {"baseColorFactor": [0.03, 0.03, 0.03, 1.0],
                          "metallicFactor": 0.0, "roughnessFactor": 0.8}}],
           "meshes": [{"name": "Housing", "primitives": [{"attributes": {"POSITION": 0, "NORMAL": 1, "TEXCOORD_0": 2},
                       "indices": 3, "mode": 4, "material": 0}]}],
           "buffers": [{"uri": name + ".bin", "byteLength": len(data)}], "bufferViews": views, "accessors": acc}
    return doc, data


# ---- UK traffic light ---------------------------------------------------------------------------------------------
# GB sequence: red, red+amber (2 s), green, amber (3 s), red (TAL 1/06). One 58 s cycle:
#   red 0-29 s, amber 27-29 s (with red), green 29-55 s, amber 55-58 s.
# flash_* repeats every 60/freq seconds, so each lamp is "flash once per cycle" with its own phase and length.
# Three variants offset by 1/3 cycle so neighbouring junctions don't change together (random_phase may de-sync the
# lamps of ONE head from each other, which would break the sequence, so it stays off until tested).
UK_CYCLE = 58.0


def uk_traffic_light(offset):
    f = 60.0 / UK_CYCLE
    o = lambda t: (t + offset) % UK_CYCLE
    x, y, z = 0.0, 3.2, 0.0       # head on a ~3 m pole at the model origin, lamps 0.25 m apart
    cd = 1000.0                   # real signals are ~400 cd; the sim needs a bit more to read at night
    # Beam along the road (+Z, the placement heading), both ways (has_symmetry), so one pole lights both approaches
    # and the grass beside the road stays dark.
    k = dict(cone=50.0, symmetric=True)
    return [
        lamp("Red", (x, y, z), RED, cd, freq=f, dur=29.0, phase=o(0), **k),
        lamp("Amber_RedAmber", (x, y - 0.25, z), AMBER, cd, freq=f, dur=2.0, phase=o(27), **k),
        lamp("Amber", (x, y - 0.25, z), AMBER, cd, freq=f, dur=3.0, phase=o(55), **k),
        lamp("Green", (x, y - 0.5, z), GREEN, cd, freq=f, dur=26.0, phase=o(29), **k),
    ]


# ---- Police car light bar for road traffic --------------------------------------------------------------------------
# Road traffic cars are plain models; the sim adds headlights/tail lights at night. A model that is only a blue bar
# rides along as its own "car" in the traffic list: at night from the air it reads as a police car.
# Double flash every 0.8 s (75/min), sides 0.4 s apart, grille lamps crossed over.
def police_traffic():
    f, d = 75.0, 0.08
    roof, grille = 1.55, 0.6
    L = []
    for side, x, base in (("L", 0.35, 0.0), ("R", -0.35, 0.4)):
        L += [lamp(f"Roof_{side}_1", (x, roof, -0.1), LED_BLUE, 3000, freq=f, dur=d, phase=base),
              lamp(f"Roof_{side}_2", (x, roof, -0.1), LED_BLUE, 3000, freq=f, dur=d, phase=base + 0.13)]
    for side, x, base in (("L", 0.45, 0.4), ("R", -0.45, 0.0)):
        L += [lamp(f"Grille_{side}_1", (x, grille, 2.2), LED_BLUE, 1500, cone=120, freq=f, dur=d, phase=base),
              lamp(f"Grille_{side}_2", (x, grille, 2.2), LED_BLUE, 1500, cone=120, freq=f, dur=d, phase=base + 0.13)]
    return L


# ---- Airport light replacements (item 2) ---------------------------------------------------------------------------
# A model shipped with the SAME GUID as a default airport light model replaces it everywhere (how the community
# airport-light and POI-light mods work). The default GUIDs come from Developer Mode (Scenery Editor model selector /
# VFS browse of the airport light library); fill AIRPORT_GUIDS with them, then these presets write the replacements.
# Values: ICAO Annex 14 Vol I App 2 average main-beam intensities (candela), scaled for the sim's exposure later.
# Bidirectional runway lights = symmetric cone along the runway; taxiway lights are omni.
AIRPORT_PRESETS = {
    "runway_edge_white":    dict(color=[1.0, 0.85, 0.6], cd=10000, cone=30, symmetric=True),
    "runway_edge_yellow":   dict(color=[1.0, 0.55, 0.05], cd=10000, cone=30, symmetric=True),
    "runway_centre_white":  dict(color=[1.0, 0.85, 0.6], cd=5000, cone=20, symmetric=True),
    "runway_centre_red":    dict(color=[1.0, 0.03, 0.0], cd=1250, cone=20, symmetric=True),
    "threshold_green":      dict(color=[0.05, 1.0, 0.35], cd=10000, cone=30),
    "runway_end_red":       dict(color=[1.0, 0.03, 0.0], cd=2500, cone=30),
    "tdz_white":            dict(color=[1.0, 0.85, 0.6], cd=5000, cone=20),
    "approach_white":       dict(color=[1.0, 0.85, 0.6], cd=20000, cone=25),
    "taxi_edge_blue":       dict(color=[0.02, 0.1, 1.0], cd=10, cone=360),
    "taxi_centre_green":    dict(color=[0.05, 1.0, 0.35], cd=200, cone=40, symmetric=True),
    "stopbar_red":          dict(color=[1.0, 0.03, 0.0], cd=250, cone=40),
}
AIRPORT_GUIDS = {}   # "{default model guid}": ("preset", height_m), filled from Developer Mode


def airport_light(preset, height=0.3):
    p = AIRPORT_PRESETS[preset]
    return [lamp("Lamp", (0, height, 0), p["color"], p["cd"], cone=p["cone"], symmetric=p.get("symmetric", False),
                 night_only=False, day_cd=p["cd"])]


HOUSINGS = {  # dark pole and head / bar, metres
    "traffic": [(-0.06, 0.0, -0.06, 0.06, 2.4, 0.06), (-0.18, 2.4, -0.12, 0.18, 3.45, 0.12)],
    "police": [(-0.6, 1.45, -0.25, 0.6, 1.53, 0.05)],
    "airport": [(-0.08, 0.0, -0.08, 0.08, 0.25, 0.08)],
}
HOUSING_OF = {"WFX_TrafficLight_UK_A": "traffic", "WFX_TrafficLight_UK_B": "traffic", "WFX_TrafficLight_UK_C": "traffic",
              "WFX_Police_Traffic_UK": "police"}

MODELS = {
    "WFX_TrafficLight_UK_A": lambda: uk_traffic_light(0.0),
    "WFX_TrafficLight_UK_B": lambda: uk_traffic_light(UK_CYCLE / 3),
    "WFX_TrafficLight_UK_C": lambda: uk_traffic_light(2 * UK_CYCLE / 3),
    "WFX_Police_Traffic_UK": police_traffic,
}


def write(out):
    for guid, (preset, h) in AIRPORT_GUIDS.items():   # same-GUID replacements, once the defaults are known
        name = "WFX_Airport_" + preset + "_" + guid.strip("{}")[:8]
        GUIDS[name] = guid
        MODELS[name] = (lambda pr=preset, hh=h: airport_light(pr, hh))
    d = os.path.join(out, "PackageSources", "modelLib", "WhiskeesFX")
    os.makedirs(d, exist_ok=True)
    for name, make in MODELS.items():
        doc, data = gltf(make(), name, HOUSINGS[HOUSING_OF.get(name, "airport")])
        with open(os.path.join(d, name + ".gltf"), "w", newline="\r\n") as f:
            json.dump(doc, f, indent=1)
        with open(os.path.join(d, name + ".bin"), "wb") as f:
            f.write(data)
        with open(os.path.join(d, name + ".xml"), "w", newline="\r\n") as f:
            f.write('<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo guid="%s" version="1.1">\n'
                    '\t<LODS>\n\t\t<LOD minSize="0" ModelFile="%s.gltf"/>\n\t</LODS>\n</ModelInfo>\n' % (GUIDS[name], name))
    return sorted(MODELS)


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    for n in write(ap.parse_args().out):
        print(n, GUIDS[n])
