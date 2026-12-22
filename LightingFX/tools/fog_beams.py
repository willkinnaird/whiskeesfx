#!/usr/bin/env python3
"""LightingFX fog glow, made of models (v8): what a PAPI and a runway edge light look like in fog.

The particle effects of tests v1-v7 never drew on the FogGlow helper objects, whatever their size or colour; a model's
own geometry and its ASOBO_street_light lamps do draw (the red test cube, every LightingFX lamp). So each "look" here
is a small SimObject whose model IS the glow. The FogGlow tool places them on the real lights, only in fog.

From photos of real PAPIs in fog: each box throws two flat beams back towards the approach, white on top rising like
a searchlight, red underneath along the ground, and the red lights the ground in front. An edge light is a round glow.

Looks (the box/light faces the landing direction, +Z; the approach is -Z):
  Fan        see-through glowing beam shapes, soft (emissive strength 4)
  FanBright  the same, stronger and shorter (strength 16)
  Lamp       no shapes: real lamps (ASOBO_street_light), white aimed back and up, red back and down onto the ground,
             with flares; tests whether the sim's own lights show in its fog
  FanLamp    Fan and Lamp together

    fog_beams.py --out ../fogglow-src       writes PackageSources/SimObjects/GroundVehicles/WFX_Fog{Papi,Edge}_<Look>/
                                            and lists the asset groups to add to the package definition
"""
import argparse, json, math, os, struct

WHITE = [1.0, 0.86, 0.68]
RED = [1.0, 0.05, 0.02]


class Model:
    def __init__(self):
        self.mats, self.prims, self.lamps = [], {}, []   # prims: material index -> (positions, normals, indices)
        self.images = []                                   # texture file names (PNG beside the model)

    def mat(self, rgb, alpha, strength, tex=None):
        key = (tuple(rgb), round(alpha, 3), strength, tex)
        for i, m in enumerate(self.mats):
            if m["_key"] == key:
                return i
        self.mats.append({"_key": key, "name": "WFX_Glow_%d" % len(self.mats), "doubleSided": True, "alphaMode": "BLEND",
                          "pbrMetallicRoughness": {"baseColorFactor": [0.0, 0.0, 0.0, round(alpha, 3)],
                                                   "metallicFactor": 0.0, "roughnessFactor": 1.0},
                          "emissiveFactor": list(rgb),
                          "extensions": {"KHR_materials_emissive_strength": {"emissiveStrength": float(strength)}}})
        if tex:   # the same soft texture makes it see-through (alpha) and glow (RGB) with a soft fade
            if tex not in self.images:
                self.images.append(tex)
            t = {"index": self.images.index(tex)}
            self.mats[-1]["pbrMetallicRoughness"]["baseColorTexture"] = dict(t)
            self.mats[-1]["pbrMetallicRoughness"]["baseColorFactor"] = [1.0, 1.0, 1.0, round(alpha, 3)]
            self.mats[-1]["emissiveTexture"] = dict(t)
        return len(self.mats) - 1

    def quad(self, m, a, b, c, d):
        P, N, I = self.prims.setdefault(m, ([], [], []))
        u = [b[k] - a[k] for k in range(3)]
        v = [d[k] - a[k] for k in range(3)]
        n = [u[1] * v[2] - u[2] * v[1], u[2] * v[0] - u[0] * v[2], u[0] * v[1] - u[1] * v[0]]
        ln = math.sqrt(sum(x * x for x in n)) or 1.0
        n = [x / ln for x in n]
        o = len(P)
        P += [a, b, c, d]
        N += [n] * 4
        I += [o, o + 1, o + 2, o, o + 2, o + 3]

    def lamp(self, name, pos, rgb, cd, cone, aim, flare=True):
        """aim: unit direction the cone points (the lamp points along +Z unrotated, as the traffic lights)."""
        q = quat_from_z(aim)
        self.lamps.append({"name": name, "translation": [round(x, 3) for x in pos], "rotation": q,
                           "extensions": {"ASOBO_street_light": {
                               "color": rgb, "intensity": float(cd), "day_night_cycle": False, "daytime_intensity": float(cd),
                               "cone_angle": float(cone), "has_symmetry": False, "flash_frequency": 0.0, "flash_duration": 0.2,
                               "flash_phase": 0.0, "rotation_phase": 0.0, "rotation_speed": 0.0, "random_phase": False,
                               "flare_enabled": flare, "flare_only": False},
                               "ASOBO_unique_id": {"id": name}}})

    def write(self, folder, name):
        if not self.prims:   # lamps only: a tiny dark speck so the model has bounds
            k = self.mat([0, 0, 0], 1.0, 0)
            self.mats[k]["alphaMode"] = "OPAQUE"
            s = 0.02
            self.quad(k, (-s, 0.5, 0), (s, 0.5, 0), (s, 0.5 + 2 * s, 0), (-s, 0.5 + 2 * s, 0))
        blob, views, accs, prims = b"", [], [], []
        lo = [1e9] * 3
        hi = [-1e9] * 3
        for m, (P, N, I) in self.prims.items():
            for p in P:
                lo = [min(lo[k], p[k]) for k in range(3)]
                hi = [max(hi[k], p[k]) for k in range(3)]
            pos = b"".join(struct.pack("<3f", *p) for p in P)
            nor = b"".join(struct.pack("<3f", *n) for n in N)
            uv = b"".join(struct.pack("<2f", (i % 4) in (1, 2), (i % 4) in (2, 3)) for i in range(len(P)))
            idx = b"".join(struct.pack("<I", i) for i in I)
            base = len(accs)
            for data, typ, ctype, count, target in ((pos, "VEC3", 5126, len(P), 34962), (nor, "VEC3", 5126, len(P), 34962),
                                                     (uv, "VEC2", 5126, len(P), 34962), (idx, "SCALAR", 5125, len(I), 34963)):
                views.append({"buffer": 0, "byteOffset": len(blob), "byteLength": len(data), "target": target})
                a = {"bufferView": len(views) - 1, "componentType": ctype, "count": count, "type": typ}
                if typ == "VEC3" and not accs[base:]:
                    a["min"] = [min(p[k] for p in P) for k in range(3)]
                    a["max"] = [max(p[k] for p in P) for k in range(3)]
                accs.append(a)
                blob += data + b"\0" * (-len(data) % 4)
            prims.append({"attributes": {"POSITION": base, "NORMAL": base + 1, "TEXCOORD_0": base + 2}, "indices": base + 3,
                          "mode": 4, "material": m})
        mats = [{k: v for k, v in m.items() if k != "_key"} for m in self.mats]
        nodes = [{"name": "Glow", "mesh": 0, "extensions": {"ASOBO_unique_id": {"id": "Glow"}}}] + self.lamps
        doc = {"asset": {"version": "2.0", "generator": "WhiskeesFX LightingFX fog_beams.py",
                         "extensions": {"ASOBO_normal_map_convention": {"tangent_space_convention": "DirectX"}}},
               "extensionsUsed": ["ASOBO_normal_map_convention", "ASOBO_street_light", "ASOBO_unique_id",
                                  "KHR_materials_emissive_strength"],
               "scene": 0, "scenes": [{"nodes": list(range(len(nodes)))}], "nodes": nodes, "materials": mats,
               "meshes": [{"name": "Glow", "primitives": prims}],
               **({"images": [{"uri": "../texture/" + n} for n in self.images], "samplers": [{"wrapS": 33071, "wrapT": 33071}],
                   "textures": [{"source": i, "sampler": 0} for i in range(len(self.images))]} if self.images else {}),
               "buffers": [{"uri": name + ".bin", "byteLength": len(blob)}], "bufferViews": views, "accessors": accs}
        with open(os.path.join(folder, name + ".gltf"), "w", newline="\r\n") as f:
            json.dump(doc, f, indent=1)
        with open(os.path.join(folder, name + ".bin"), "wb") as f:
            f.write(blob)


def quat_from_z(d):
    """Quaternion [x,y,z,w] turning +Z onto unit vector d."""
    z = (0.0, 0.0, 1.0)
    c = sum(z[k] * d[k] for k in range(3))
    if c < -0.9999:
        return [0.0, 1.0, 0.0, 0.0]
    ax = (z[1] * d[2] - z[2] * d[1], z[2] * d[0] - z[0] * d[2], z[0] * d[1] - z[1] * d[0])
    s = math.sqrt((1 + c) * 2)
    return [round(ax[0] / s, 6), round(ax[1] / s, 6), round(ax[2] / s, 6), round(s / 2, 6)]


def aim(back_up_deg):
    a = math.radians(back_up_deg)
    return (0.0, math.sin(a), -math.cos(a))


def beam(m, rgb, strength, y0, climb_deg, length, w0, spread, h0, hspread, alpha0, segs=12):
    """A flat beam towards the approach (-Z): a horizontal sheet (seen from above and the side) crossed with a
    vertical one (seen from the side). Each sheet: a narrow bright core and a wide faint edge, fading with distance."""
    t = math.tan(math.radians(climb_deg))
    for layer, wf, af in ((0, 0.35, 1.0), (1, 1.0, 0.45)):
        for i in range(segs):
            z0, z1 = length * i / segs, length * (i + 1) / segs
            fade = (1 - (i + 0.5) / segs) ** 1.6
            k = m.mat(rgb, alpha0 * af * fade, strength)
            ya, yb = y0 + z0 * t, y0 + z1 * t
            wa, wb = (w0 + spread * z0) * wf / 2, (w0 + spread * z1) * wf / 2
            m.quad(k, (-wa, ya, -z0), (wa, ya, -z0), (wb, yb, -z1), (-wb, yb, -z1))       # horizontal
            ha, hb = (h0 + hspread * z0) * wf / 2, (h0 + hspread * z1) * wf / 2
            m.quad(k, (0, ya - ha, -z0), (0, ya + ha, -z0), (0, yb + hb, -z1), (0, yb - hb, -z1))   # vertical


def ball(m, rgb, strength, y, radii_alpha):
    """A round glow seen from any side: three crossed octagons per size, faint and wide to small and bright."""
    for r, a in radii_alpha:
        k = m.mat(rgb, a, strength)
        pts = [(r * math.cos(2 * math.pi * i / 8), r * math.sin(2 * math.pi * i / 8)) for i in range(8)]
        for plane in range(3):
            def P(u, v):
                return [(u, y + v, 0.0), (u, y, v), (0.0, y + u, v)][plane]
            for i in range(0, 8, 2):   # the octagon as fans of quads around the centre
                c = P(0, 0)
                m.quad(k, c, P(*pts[i]), P(*pts[(i + 1) % 8]), P(*pts[(i + 2) % 8]))


LAMP_Y = 0.9   # PAPI lamp height above the ground, m

# v9 (from the v8 screenshots): plain see-through shapes look grey and hard-edged, and their glow is cut down by how
# see-through they are; the lamps' light on the ground looked right. So: lamps for the ground in every look, and the
# beams as soft-textured sheets that are nearly clear but very bright (alpha low, emissive high: close to adding light).
# Four sheets around each beam's axis give it body from any side.

def soft_beam(m, rgb, alpha, strength, y0, climb_deg, length, w0, w1, h0, h1, tex="WFX_FogBeam.png"):
    t = math.tan(math.radians(climb_deg))
    yL = y0 + length * t
    for th in (0, 45, 90, 135):
        c, s_ = math.cos(math.radians(th)), math.sin(math.radians(th))
        ra = math.hypot(w0 * c, h0 * s_) / 2
        rb = math.hypot(w1 * c, h1 * s_) / 2
        k = m.mat(rgb, alpha, strength, tex)
        # u across the sheet, v along the beam: the texture fades to the sides and with distance
        m.quad(k, (-ra * c, y0 - ra * s_, 0.0), (ra * c, y0 + ra * s_, 0.0),
               (rb * c, yL + rb * s_, -length), (-rb * c, yL - rb * s_, -length))


def soft_disc(m, rgb, alpha, strength, y, r, tex="WFX_FogGlow.png"):
    k = m.mat(rgb, alpha, strength, tex)
    m.quad(k, (-r, y - r, 0), (r, y - r, 0), (r, y + r, 0), (-r, y + r, 0))
    m.quad(k, (0, y - r, -r), (0, y - r, r), (0, y + r, r), (0, y + r, -r))
    m.quad(k, (-r, y, -r), (r, y, -r), (r, y, r), (-r, y, r))


def papi_lamps(m):
    m.lamp("White", (0, LAMP_Y + 0.1, 0), WHITE, 30000, 12, aim(5.0))
    m.lamp("Red", (0, LAMP_Y, 0), RED, 30000, 16, aim(-1.5))
    m.lamp("RedGround", (0, LAMP_Y, -1.0), RED, 3000, 120, aim(-35.0), flare=False)


SOFT = {  # look: (alpha, emissive strength, length m, white end width, white end height, red end width, red end height)
    "Soft": (0.12, 50, 60, 12, 5, 14, 2.5),
    "SoftBright": (0.18, 140, 60, 12, 5, 14, 2.5),
    "SoftWide": (0.12, 60, 90, 20, 8, 22, 3.5),
}


def papi(look):
    m = Model()
    if look in SOFT:
        a, st, L, ww, wh, rw, rh = SOFT[look]
        soft_beam(m, WHITE, a, st, LAMP_Y + 0.15, 4.0, L, 0.5, ww, 0.3, wh)
        soft_beam(m, RED, a, st, LAMP_Y - 0.05, 0.5, L, 0.5, rw, 0.2, rh)
    elif look == "Bands":   # no texture, in case textures don't come through: many faint bright bands
        for rgb, y0, climb, w1, h1 in ((WHITE, LAMP_Y + 0.15, 4.0, 12, 5), (RED, LAMP_Y - 0.05, 0.5, 14, 2.5)):
            beam(m, rgb, 80, y0, climb, 60, 0.5, (w1 - 0.5) / 60, 0.3, (h1 - 0.3) / 60, 0.06)
    papi_lamps(m)
    return m


def edge(look):
    m = Model()
    if look in SOFT:
        a, st = SOFT[look][:2]
        soft_disc(m, WHITE, a, st * 0.8, 0.4, 1.8)
    m.lamp("EdgeLamp", (0, 0.4, 0), WHITE, 600, 360, (0, 0, 1))   # not "Glow": that is the mesh node
    return m


def textures(folder, only):
    """The two soft textures, white with matching alpha: a beam (u across, v along) and a round glow."""
    import numpy as np
    from PIL import Image
    u = np.linspace(-1, 1, 64)[None, :]
    v = np.linspace(0, 1, 256)[:, None]
    beam_v = np.clip(v / 0.04, 0, 1) * (1 - v) ** 1.4
    a = np.exp(-(u / 0.45) ** 2 * 2.2) * beam_v
    if "WFX_FogBeam.png" in only:
        A = (np.clip(a, 0, 1) * 255).astype(np.uint8)
        Image.fromarray(np.dstack([A, A, A, A]), "RGBA").save(os.path.join(folder, "WFX_FogBeam.png"))
    x = np.linspace(-1, 1, 128)
    r = np.sqrt(x[None, :] ** 2 + x[:, None] ** 2)
    g = np.clip(np.exp(-(r / 0.42) ** 2 * 2.0) - np.exp(-2.0 / 0.42 ** 2), 0, 1)
    if "WFX_FogGlow.png" in only:
        A = (g * 255).astype(np.uint8)
        Image.fromarray(np.dstack([A, A, A, A]), "RGBA").save(os.path.join(folder, "WFX_FogGlow.png"))


LOOKS = ["Soft", "SoftBright", "SoftWide", "Bands"]


def write_simobject(out, name, model):
    root = os.path.join(out, "PackageSources", "SimObjects", "GroundVehicles", name)
    for d in ("common/config", "common/model", "presets/whiskeesfx/Main/config"):
        os.makedirs(os.path.join(root, d), exist_ok=True)
    w = lambda p, s: open(os.path.join(root, p), "w", newline="\r\n").write(s)
    w("common/config/sim.cfg", '[VERSION]\nMajor=1\nMinor=0\n\n[fltsim.0]\ntitle="%s Common"\nmodel=\ntexture=\n\n'
      "[General]\ncategory=GroundVehicle\n\n[contact_points]\nwheel_radius=1.0\nstatic_pitch=0.0\nstatic_cg_height=0\n\n"
      "[DesignSpecs]\nmax_speed_mph = 70\nacceleration_constants = 0.3, 0.4\ndeceleration_constants = 0.2, 0.4\n\n"
      "[WAYPOINT]\nFrontRadiusMeters = 2.5\nSlowDownOnLastWayPoint = 1\nStopDistance = 5\n" % name)
    w("common/model/model.cfg", "[model.options]\nwithExterior_showInterior=true\nwithExterior_showInterior_hideFirstLod=false\n"
      "withInterior_forceFirstLod=false\nwithInterior_showExterior=true\n\n[models]\ninterior = interior.xml\nexterior = exterior.xml\n")
    for x in ("exterior.xml", "interior.xml"):
        w("common/model/" + x, '<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo>\n\t<LODS>\n\t\t<LOD ModelFile="Glow.gltf"/>\n\t</LODS>\n</ModelInfo>\n')
    model.write(os.path.join(root, "common", "model"), "Glow")
    if model.images:   # in the SimObject's usual texture folder; the model names them without a path
        os.makedirs(os.path.join(root, "common", "texture"), exist_ok=True)
        textures(os.path.join(root, "common", "texture"), model.images)
    w("presets/whiskeesfx/Main/config/sim.cfg", "[FLTSIM.0]\ntitle = %s\n\n[TAGS]\ntag.0 = traffic\n" % name)
    w("presets/whiskeesfx/Main/config/attached_objects.cfg", "; No attachments: the glow is the model.\n")
    w("presets/whiskeesfx/Main/config/systems.cfg", "[VERSION]\nmajor = 1\nminor = 0\n\n; No lights here: the glow is the model.\n")
    return ('\t\t<AssetGroup Name="%s">\n\t\t\t<Type Version="1">ModularSimObject</Type>\n\t\t\t<Flags>\n'
            "\t\t\t\t<FSXCompatibility>false</FSXCompatibility>\n\t\t\t</Flags>\n"
            "\t\t\t<AssetDir>PackageSources\\SimObjects\\GroundVehicles\\%s\\</AssetDir>\n"
            "\t\t\t<OutputDir>SimObjects\\GroundVehicles\\%s\\</OutputDir>\n\t\t</AssetGroup>\n" % (name, name, name))


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    out = ap.parse_args().out
    groups = ""
    for look in LOOKS:
        groups += write_simobject(out, "WFX_FogPapi_" + look, papi(look))
        groups += write_simobject(out, "WFX_FogEdge_" + look, edge(look))
    p = os.path.join(out, "PackageDefinitions", "z-whiskeesfx-lightingfx-fogglow.xml")
    s = open(p).read()
    a, b = "<!-- fog_beams.py: start -->", "<!-- fog_beams.py: end -->"
    if a in s:
        s = s[:s.index(a)].rstrip("\t") + s[s.index(b) + len(b):].lstrip("\r\n")
    s = s.replace("\t</AssetGroups>", "\t\t" + a + "\n" + groups + "\t\t" + b + "\n\t</AssetGroups>")
    open(p, "w", newline="\r\n").write(s.replace("\r\n", "\n"))
    print("looks:", ", ".join(LOOKS))
