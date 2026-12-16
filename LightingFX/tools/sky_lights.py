"""WhiskeesFX LightingFX: far-off "aircraft" in the night sky.

A light-only scenery model whose "Aircraft" node flies a racetrack on a loop (glTF animation, AutoPlay): red
beacon, white double-flash wingtip strobes, red/green nav lights. Placed with scenery XML like the traffic lights.

The sim stops animating scenery that is under 1% of the screen, judged by the model's bounding sphere. So the
model also carries tiny dark boxes at the corners of the whole circuit: the sphere covers the circuit and the
animation keeps running when the lights are kilometres away.

    python sky_lights.py --out <models-src>
"""
import argparse, json, math, os, struct, sys

sys.path.insert(0, os.path.dirname(__file__))
from light_models import lamp, RED, GREEN  # noqa: E402

WHITE = [1.0, 1.0, 1.0]
FPS = 18  # the ModelInfo animation frame rate (SDK default)

# name -> guid, circuit: straight leg (m), turn radius (m), speed (m/s), light brightness (x)
SKY = {
    "WFX_SkyTraffic_A": ("{5b0e7f3a-2c41-4d6e-8a90-3f7b1c2d4e01}", 12000.0, 1500.0, 120.0, 1.0),   # Shoreham test
    "WFX_Sky_High_1": ("{5b0e7f3a-2c41-4d6e-8a90-3f7b1c2d4e02}", 40000.0, 4000.0, 230.0, 3.0),    # cruise
    "WFX_Sky_High_2": ("{5b0e7f3a-2c41-4d6e-8a90-3f7b1c2d4e03}", 55000.0, 5000.0, 245.0, 3.0),
    "WFX_Sky_Mid": ("{5b0e7f3a-2c41-4d6e-8a90-3f7b1c2d4e04}", 20000.0, 3000.0, 140.0, 2.0),       # arrivals/departures
    "WFX_Sky_Stack": ("{5b0e7f3a-2c41-4d6e-8a90-3f7b1c2d4e05}", 7000.0, 2000.0, 110.0, 1.5),      # holding pattern
}


def circuit(leg, r, speed, dt=1.0):
    """Racetrack in the model's X/Z plane (metres), as (t, x, z) samples, closed."""
    pts = []
    straight_t, turn_t = leg / speed, math.pi * r / speed
    total = 2 * straight_t + 2 * turn_t
    n = int(math.ceil(total / dt))
    for i in range(n + 1):
        t = min(i * dt, total)
        s = t * speed
        if s < leg:                                   # leg 1: west to east along z=0
            x, z = -leg / 2 + s, 0.0
        elif s < leg + math.pi * r:                   # turn north
            a = (s - leg) / r
            x, z = leg / 2 + r * math.sin(a), r - r * math.cos(a)
        elif s < 2 * leg + math.pi * r:               # leg 2: east to west along z=2r
            x, z = leg / 2 - (s - leg - math.pi * r), 2 * r
        else:                                         # turn back south
            a = (s - 2 * leg - math.pi * r) / r
            x, z = -leg / 2 - r * math.sin(a), r + r * math.cos(a)
        pts.append((t, x, z))
    return pts, total


def aircraft_lamps(k=1.0):
    """Local frame: nose along +X, up +Y, right wing +Z, left wing -Z (the Aircraft node turns to face its track)."""
    span = 18.0  # wingtip to centre, m
    return [
        lamp("Beacon", (0, 1.5, 0), RED, 6000 * k, freq=60, dur=0.12, phase=0.5),
        lamp("Strobe_L1", (0, 0, -span), WHITE, 15000 * k, freq=60, dur=0.05, phase=0.0),
        lamp("Strobe_L2", (0, 0, -span), WHITE, 15000 * k, freq=60, dur=0.05, phase=0.15),
        lamp("Strobe_R1", (0, 0, span), WHITE, 15000 * k, freq=60, dur=0.05, phase=0.0),
        lamp("Strobe_R2", (0, 0, span), WHITE, 15000 * k, freq=60, dur=0.05, phase=0.15),
        lamp("Nav_L", (-0.2, 0, -span), RED, 1500 * k),
        lamp("Nav_R", (-0.2, 0, span), GREEN, 1500 * k),
    ]


def headings(pts):
    """Unit quaternions (x, y, z, w) turning local +X onto each sample's direction of travel, sign-continuous."""
    qs = []
    for i in range(len(pts)):
        a, b = pts[max(i - 1, 0)], pts[min(i + 1, len(pts) - 1)]
        dx, dz = b[1] - a[1], b[2] - a[2]
        th = math.atan2(-dz, dx)            # rotation about +Y that takes +X to (dx, 0, dz)
        q = [0.0, math.sin(th / 2), 0.0, math.cos(th / 2)]
        if qs and sum(p * r for p, r in zip(q, qs[-1])) < 0:
            q = [-v for v in q]
        qs.append(q)
    return qs


def build(name, leg, r, speed, k=1.0):
    pts, total = circuit(leg, r, speed)
    tiny = 0.02
    cx0, cx1, cz0, cz1 = -leg / 2 - r - 50, leg / 2 + r + 50, -50, 2 * r + 50
    corners = [(x, 0.0, z) for x in (cx0, cx1) for z in (cz0, cz1)]
    boxes = [(x - tiny, y - tiny, z - tiny, x + tiny, y + tiny, z + tiny) for x, y, z in corners]

    # mesh (positions, normals, uvs, indices), then animation input (times) and output (translations)
    from light_models import boxes_mesh
    mesh, views, acc = boxes_mesh(boxes)
    blob = bytearray(mesh)
    blob += b"\0" * (-len(blob) % 4)
    t_off = len(blob)
    times = b"".join(struct.pack("<f", t) for t, _, _ in pts)
    blob += times
    v_off = len(blob)
    trans = b"".join(struct.pack("<3f", x, 0.0, z) for _, x, z in pts)
    blob += trans
    r_off = len(blob)
    qs = headings(pts)
    rots = b"".join(struct.pack("<4f", *q) for q in qs)
    blob += rots
    views = views + [{"buffer": 0, "byteOffset": t_off, "byteLength": len(times)},
                     {"buffer": 0, "byteOffset": v_off, "byteLength": len(trans)},
                     {"buffer": 0, "byteOffset": r_off, "byteLength": len(rots)}]
    acc = acc + [{"bufferView": len(views) - 3, "componentType": 5126, "count": len(pts), "type": "SCALAR",
                  "min": [0.0], "max": [total]},
                 {"bufferView": len(views) - 2, "componentType": 5126, "count": len(pts), "type": "VEC3"},
                 {"bufferView": len(views) - 1, "componentType": 5126, "count": len(pts), "type": "VEC4"}]

    lamps = aircraft_lamps(k)
    nodes = [{"name": "Bounds", "mesh": 0, "extensions": {"ASOBO_unique_id": {"id": "Bounds"}}},
             {"name": "Aircraft", "translation": [pts[0][1], 0.0, pts[0][2]], "rotation": qs[0],
              "children": list(range(2, 2 + len(lamps))), "extensions": {"ASOBO_unique_id": {"id": "Aircraft"}}}] + lamps
    doc = {"asset": {"version": "2.0", "generator": "WhiskeesFX LightingFX sky_lights.py",
                     "extensions": {"ASOBO_normal_map_convention": {"tangent_space_convention": "DirectX"}}},
           "extensionsUsed": ["ASOBO_normal_map_convention", "ASOBO_street_light", "ASOBO_unique_id"],
           "scene": 0, "scenes": [{"nodes": [0, 1]}], "nodes": nodes,
           "materials": [{"name": "WFX_Bounds", "pbrMetallicRoughness": {"baseColorFactor": [0.02, 0.02, 0.02, 1.0],
                          "metallicFactor": 0.0, "roughnessFactor": 1.0}}],
           "meshes": [{"name": "Bounds", "primitives": [{"attributes": {"POSITION": 0, "NORMAL": 1, "TEXCOORD_0": 2},
                                                          "indices": 3, "mode": 4, "material": 0}]}],
           "animations": [{"name": "Fly", "samplers": [{"input": 4, "output": 5, "interpolation": "LINEAR"},
                                        {"input": 4, "output": 6, "interpolation": "LINEAR"}],
                           "channels": [{"sampler": 0, "target": {"node": 1, "path": "translation"}},
                                        {"sampler": 1, "target": {"node": 1, "path": "rotation"}}]}],
           "buffers": [{"uri": name + ".bin", "byteLength": len(blob)}], "bufferViews": views, "accessors": acc}
    return doc, bytes(blob), total


def write(out):
    d = os.path.join(out, "PackageSources", "modelLib", "WhiskeesFX")
    os.makedirs(d, exist_ok=True)
    for name, (guid, leg, r, speed, k) in SKY.items():
        doc, blob, total = build(name, leg, r, speed, k)
        with open(os.path.join(d, name + ".gltf"), "w", newline="\r\n") as f:
            json.dump(doc, f, indent=1)
        with open(os.path.join(d, name + ".bin"), "wb") as f:
            f.write(blob)
        frames = int(round(total * FPS))
        anim_guid = guid[:-3] + "a" + guid[-2:]
        with open(os.path.join(d, name + ".xml"), "w", newline="\r\n") as f:
            f.write('<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo guid="%s" version="1.1">\n'
                    '\t<LODS>\n\t\t<LOD minSize="0" ModelFile="%s.gltf"/>\n\t</LODS>\n'
                    '\t<Animation name="Fly" guid="%s" length="%d" type="Standard" typeParam="AutoPlay,Random,FrameRate=%d"/>\n'
                    '</ModelInfo>\n' % (guid, name, anim_guid, frames, FPS))
        print(name, "loop %.0f s, %d frames" % (total, frames))


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    write(ap.parse_args().out)
