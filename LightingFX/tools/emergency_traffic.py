"""WhiskeesFX LightingFX: police cars, ambulances and fire engines in the sim's road traffic.

Road traffic draws its vehicles from each Living World region's FreewayTraffic list (model GUIDs with weights). A
package's LWcfg replaces only the sections it contains (GSX's FSDT_LWcfg holds only airport lists, so the two don't
clash), but a section it contains replaces the sim's whole list. So ours carries every region's full default road
list (from the sim's Asobo_LWcfg, read on 17 Dec 2026 via Developer Mode's VFS + spb2xml24, kept in
../data/freeway_traffic.json) with each weight x SCALE, plus our three vehicles at weight 1 each: about 1 in 190 of
each.

The vehicles are our own simple models (no sim meshes): a body in plain colours and blue double-flash lights. The
sim adds head and tail lights to every road traffic vehicle itself.

    python emergency_traffic.py --out <emergency-src>
"""
import argparse, json, os, sys

sys.path.insert(0, os.path.dirname(__file__))
from light_models import lamp, boxes_mesh  # noqa: E402

HERE = os.path.dirname(__file__)
SCALE = 3
BLUE = [0.05, 0.25, 1.0]
FREQ, FLASH = 75.0, 0.08            # UK emergency LEDs: a quick double flash, left and right sides alternating
CD = 3000.0

# name, guid, body colour (linear), boxes (m; x across, y up, z along), light positions
VEHICLES = [
    ("WFX_Traffic_Police_UK", "{6c1d4e7a-91b2-4f3e-a8c5-2d7e9b0f1a01}", [0.85, 0.85, 0.85],
     [(-0.9, 0.3, -2.3, 0.9, 1.0, 2.3), (-0.8, 1.0, -1.0, 0.8, 1.45, 1.0), (-0.55, 1.45, -0.1, 0.55, 1.53, 0.1)],
     [(-0.45, 1.56, 0.0), (0.45, 1.56, 0.0), (-0.6, 0.75, 2.32), (0.6, 0.75, 2.32)]),
    ("WFX_Traffic_Ambulance_UK", "{6c1d4e7a-91b2-4f3e-a8c5-2d7e9b0f1a02}", [0.8, 0.75, 0.02],
     [(-1.0, 0.3, -2.8, 1.0, 2.5, 2.8)],
     [(-0.9, 2.55, 2.6), (0.9, 2.55, 2.6), (-0.9, 2.55, -2.6), (0.9, 2.55, -2.6), (-0.6, 0.9, 2.82), (0.6, 0.9, 2.82)]),
    ("WFX_Traffic_Fire_UK", "{6c1d4e7a-91b2-4f3e-a8c5-2d7e9b0f1a03}", [0.6, 0.02, 0.01],
     [(-1.2, 0.4, -4.0, 1.2, 3.0, 4.0)],
     [(-1.0, 3.05, 3.8), (1.0, 3.05, 3.8), (-1.0, 3.05, -3.8), (1.0, 3.05, -3.8), (-0.7, 1.0, 4.02), (0.7, 1.0, 4.02)]),
]


def model(name, colour, boxes, lights):
    nodes = []
    for i, (x, y, z) in enumerate(lights):
        side = 0.0 if x < 0 else 0.4   # left and right sides alternate
        for k, d in enumerate((0.0, 0.15)):  # double flash
            nodes.append(lamp("Blue%d_%d" % (i, k), (x, y, z), BLUE, CD, freq=FREQ, dur=FLASH, phase=side + d))
    data, views, acc = boxes_mesh(boxes)
    allnodes = [{"name": "Body", "mesh": 0, "extensions": {"ASOBO_unique_id": {"id": "Body"}}}] + nodes
    doc = {"asset": {"version": "2.0", "generator": "WhiskeesFX LightingFX emergency_traffic.py",
                     "extensions": {"ASOBO_normal_map_convention": {"tangent_space_convention": "DirectX"}}},
           "extensionsUsed": ["ASOBO_normal_map_convention", "ASOBO_street_light", "ASOBO_unique_id"],
           "scene": 0, "scenes": [{"nodes": list(range(len(allnodes)))}], "nodes": allnodes,
           "materials": [{"name": name + "_Body", "pbrMetallicRoughness": {"baseColorFactor": colour + [1.0],
                          "metallicFactor": 0.3, "roughnessFactor": 0.4}}],
           "meshes": [{"name": "Body", "primitives": [{"attributes": {"POSITION": 0, "NORMAL": 1, "TEXCOORD_0": 2},
                                                        "indices": 3, "mode": 4, "material": 0}]}],
           "buffers": [{"uri": name + ".bin", "byteLength": len(data)}], "bufferViews": views, "accessors": acc}
    return doc, data


def lwcfg():
    regions = json.load(open(os.path.join(HERE, "..", "data", "freeway_traffic.json")))
    out = ['<?xml version="1.0" encoding="utf-8"?>', '<SimBase.Document Type="AceXML" version="1,0">',
           '  <Descr>WhiskeesFX LightingFX: the default road traffic plus police cars, ambulances and fire engines</Descr>',
           '  <Filename>WFX_LWcfg.spb</Filename>', '  <LivingWorld.LivingWorldSettings>']
    for r in regions:
        out += ['    <LivingWorldRegion>', '      <RegionID>%s</RegionID>' % r["id"],
                '      <RightSideDrive>%s</RightSideDrive>' % ("true" if r["rhd"] else "false"),
                '      <FreewayTraffic>', '        <TrafficSpeed>%s</TrafficSpeed>' % r["speed"]]
        for guid, w in r["models"] + [(v[1], 1 / SCALE) for v in VEHICLES]:
            g = "{%s}" % guid.strip("{}").upper()
            out += ['        <ModelEntry>', '          <ModelID>%s</ModelID>' % g,
                    '          <EntryWeight>%d</EntryWeight>' % round(w * SCALE), '        </ModelEntry>']
        out += ['      </FreewayTraffic>', '    </LivingWorldRegion>']
    out += ['  </LivingWorld.LivingWorldSettings>', '</SimBase.Document>']
    return "\n".join(out) + "\n"


def write(root):
    d = os.path.join(root, "PackageSources", "modelLib", "WhiskeesFX")
    os.makedirs(d, exist_ok=True)
    for name, guid, colour, boxes, lights in VEHICLES:
        doc, data = model(name, colour, boxes, lights)
        with open(os.path.join(d, name + ".gltf"), "w", newline="\r\n") as f:
            json.dump(doc, f, indent=1)
        with open(os.path.join(d, name + ".bin"), "wb") as f:
            f.write(data)
        with open(os.path.join(d, name + ".xml"), "w", newline="\r\n") as f:
            f.write('<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo guid="%s" version="1.1">\n\t<LODS>\n'
                    '\t\t<LOD minSize="0" ModelFile="%s.gltf"/>\n\t</LODS>\n</ModelInfo>\n' % (guid, name))
    c = os.path.join(root, "PackageSources", "LivingWorld_Config")
    os.makedirs(c, exist_ok=True)
    with open(os.path.join(c, "WFX_LWcfg.xml"), "w", newline="\r\n") as f:
        f.write(lwcfg())
    print(len(VEHICLES), "vehicles; road traffic list for", len(json.load(open(os.path.join(HERE, "..", "data", "freeway_traffic.json")))), "regions")


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    write(ap.parse_args().out)
