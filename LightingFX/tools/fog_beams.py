#!/usr/bin/env python3
"""LightingFX fog glow, made of models (v11): what a PAPI and a runway edge light look like in fog.

History: the particle effects of tests v1-v7 never drew on the helper objects. v8 (model shapes) drew, but plain
see-through shapes look grey and hard-edged; the lamps' light on the ground looked right. v9's textures failed the
build: in a modular SimObject the SDK only accepts textures inside an attachment folder beside its model (as the SDK's
boarding stairs sample), each with a .png.xml naming its slot; and KHR_materials_emissive_strength is not supported, so
emissive can't go past 1.

So each look is a SimObject whose common model is only the lamps (light on the ground), and whose preset attaches the
glow model (beams / round glow) with its textures. From photos of real PAPIs in fog: each box throws two flat beams
back towards the approach, white on top rising like a searchlight, red underneath along the ground.

Looks (the box/light faces the landing direction, +Z; the approach is -Z):
  Soft         soft-textured see-through beams (standard material, blended)
  Ghost        the same shapes in the sim's Ghost material (made for glowing see-through things), even glow
  GhostEdge    Ghost with a fresnel edge glow: brighter where you look along the sheet, so it reads as a volume
  Bands        no texture: many faint bands (in case textures still don't come through)

    fog_beams.py --out ../fogglow-src
"""
import argparse, json, math, os, shutil, struct

WHITE = [1.0, 0.86, 0.68]
RED = [1.0, 0.05, 0.02]
LAMP_Y = 0.9   # PAPI lamp height above the ground, m


class Model:
    def __init__(self):
        self.mats, self.prims, self.lamps, self.images = [], {}, [], []

    def mat(self, rgb, alpha, tex=None, ghost=None):
        key = (tuple(rgb), round(alpha, 3), tex, json.dumps(ghost))
        for i, m in enumerate(self.mats):
            if m["_key"] == key:
                return i
        m = {"_key": key, "name": "WFX_Glow_%d" % len(self.mats), "doubleSided": True, "alphaMode": "BLEND",
             "pbrMetallicRoughness": {"baseColorFactor": [0.0, 0.0, 0.0, round(alpha, 3)], "metallicFactor": 0.0,
                                      "roughnessFactor": 1.0},
             "emissiveFactor": list(rgb), "extensions": {"ASOBO_material_shadow_options": {"noCastShadow": True}}}
        if ghost:
            m["extensions"]["ASOBO_material_ghost_effect"] = ghost
        if tex:   # base (alpha) and emissive (glow) are separate files: the SDK wants one slot per texture file
            for t in (tex + "_albd.png", tex + "_emis.png"):
                if t not in self.images:
                    self.images.append(t)
            m["pbrMetallicRoughness"]["baseColorTexture"] = {"index": self.images.index(tex + "_albd.png")}
            m["pbrMetallicRoughness"]["baseColorFactor"] = [1.0, 1.0, 1.0, round(alpha, 3)]
            m["emissiveTexture"] = {"index": self.images.index(tex + "_emis.png")}
        self.mats.append(m)
        return len(self.mats) - 1

    def quad(self, m, a, b, c, d):
        P, N, I = self.prims.setdefault(m, ([], [], []))
        u = [b[k] - a[k] for k in range(3)]
        v = [d[k] - a[k] for k in range(3)]
        n = [u[1] * v[2] - u[2] * v[1], u[2] * v[0] - u[0] * v[2], u[0] * v[1] - u[1] * v[0]]
        ln = math.sqrt(sum(x * x for x in n)) or 1.0
        o = len(P)
        P += [a, b, c, d]
        N += [[x / ln for x in n]] * 4
        I += [o, o + 1, o + 2, o, o + 2, o + 3]

    def lamp(self, name, pos, rgb, cd, cone, aim, flare=True):
        self.lamps.append({"name": name, "translation": [round(x, 3) for x in pos], "rotation": quat_from_z(aim),
                           "extensions": {"ASOBO_street_light": {
                               "color": rgb, "intensity": float(cd), "day_night_cycle": False, "daytime_intensity": float(cd),
                               "cone_angle": float(cone), "has_symmetry": False, "flash_frequency": 0.0, "flash_duration": 0.2,
                               "flash_phase": 0.0, "rotation_phase": 0.0, "rotation_speed": 0.0, "random_phase": False,
                               "flare_enabled": flare, "flare_only": False},
                               "ASOBO_unique_id": {"id": name}}})

    def write(self, folder, name, mesh_name):
        os.makedirs(folder, exist_ok=True)
        if not self.prims:   # lamps only: a tiny dark speck so the model has a mesh and bounds
            k = self.mat([0, 0, 0], 1.0)
            self.mats[k]["alphaMode"] = "OPAQUE"
            s = 0.02
            self.quad(k, (-s, 0.5, 0), (s, 0.5, 0), (s, 0.5 + 2 * s, 0), (-s, 0.5 + 2 * s, 0))
        blob, views, accs, prims = b"", [], [], []
        for m, (P, N, I) in self.prims.items():
            pos = b"".join(struct.pack("<3f", *p) for p in P)
            nor = b"".join(struct.pack("<3f", *n) for n in N)
            uv = b"".join(struct.pack("<2f", (i % 4) in (1, 2), (i % 4) in (2, 3)) for i in range(len(P)))
            idx = b"".join(struct.pack("<I", i) for i in I)
            base = len(accs)
            for data, typ, ctype, count, target in ((pos, "VEC3", 5126, len(P), 34962), (nor, "VEC3", 5126, len(P), 34962),
                                                     (uv, "VEC2", 5126, len(P), 34962), (idx, "SCALAR", 5125, len(I), 34963)):
                views.append({"buffer": 0, "byteOffset": len(blob), "byteLength": len(data), "target": target})
                a = {"bufferView": len(views) - 1, "componentType": ctype, "count": count, "type": typ}
                if data is pos:
                    a["min"] = [min(p[k] for p in P) for k in range(3)]
                    a["max"] = [max(p[k] for p in P) for k in range(3)]
                accs.append(a)
                blob += data + b"\0" * (-len(data) % 4)
            prims.append({"attributes": {"POSITION": base, "NORMAL": base + 1, "TEXCOORD_0": base + 2}, "indices": base + 3,
                          "mode": 4, "material": m})
        mats = [{k: v for k, v in m.items() if k != "_key"} for m in self.mats]
        used = sorted({e for m in mats for e in m.get("extensions", {})} | {"ASOBO_normal_map_convention", "ASOBO_unique_id"}
                      | ({"ASOBO_street_light"} if self.lamps else set()))
        nodes = [{"name": mesh_name, "mesh": 0, "extensions": {"ASOBO_unique_id": {"id": mesh_name}}}] + self.lamps
        doc = {"asset": {"version": "2.0", "generator": "WhiskeesFX LightingFX fog_beams.py",
                         "extensions": {"ASOBO_normal_map_convention": {"tangent_space_convention": "DirectX"}}},
               "extensionsUsed": used, "scene": 0, "scenes": [{"nodes": list(range(len(nodes)))}], "nodes": nodes,
               "materials": mats, "meshes": [{"name": mesh_name, "primitives": prims}],
               "buffers": [{"uri": name + ".bin", "byteLength": len(blob)}], "bufferViews": views, "accessors": accs}
        if self.images:
            doc["images"] = [{"uri": "../texture/" + n, "mimeType": "image/png"} for n in self.images]
            doc["samplers"] = [{"wrapS": 33071, "wrapT": 33071}]
            doc["textures"] = [{"source": i, "sampler": 0} for i in range(len(self.images))]
        with open(os.path.join(folder, name + ".gltf"), "w", newline="\r\n") as f:
            json.dump(doc, f, indent=1)
        with open(os.path.join(folder, name + ".bin"), "wb") as f:
            f.write(blob)


def quat_from_z(d):
    """Quaternion [x,y,z,w] turning +Z (the way an ASOBO_street_light cone points) onto unit vector d."""
    c = d[2]
    if c < -0.9999:
        return [0.0, 1.0, 0.0, 0.0]
    ax = (-d[1], d[0], 0.0)
    s = math.sqrt((1 + c) * 2)
    return [round(ax[0] / s, 6), round(ax[1] / s, 6), 0.0, round(s / 2, 6)]


def flip(d):
    return (d[0], d[1], FLIP * d[2])


def aim(back_up_deg):
    a = math.radians(back_up_deg)
    return (0.0, math.sin(a), -math.cos(a))


def sheets(m, k, y0, climb_deg, length, w0, w1, h0, h1):
    """A beam towards the approach (-Z): four sheets around its axis (body from any side); u across, v along."""
    yL = y0 + length * math.tan(math.radians(climb_deg))
    for th in (0, 45, 90, 135):
        c, s = math.cos(math.radians(th)), math.sin(math.radians(th))
        ra, rb = math.hypot(w0 * c, h0 * s) / 2, math.hypot(w1 * c, h1 * s) / 2
        m.quad(k, (-ra * c, y0 - ra * s, 0.0), (ra * c, y0 + ra * s, 0.0), (rb * c, yL + rb * s, -length), (-rb * c, yL - rb * s, -length))


def disc(m, k, y, r):
    m.quad(k, (-r, y - r, 0), (r, y - r, 0), (r, y + r, 0), (-r, y + r, 0))
    m.quad(k, (0, y - r, -r), (0, y - r, r), (0, y + r, r), (0, y + r, -r))
    m.quad(k, (-r, y, -r), (r, y, -r), (r, y, r), (-r, y, r))


def bands(m, rgb, y0, climb_deg, length, w1, h1, segs=12, gain=1.0):
    """Untextured: per sheet a narrow core and a wide faint edge, fading in steps with distance."""
    t = math.tan(math.radians(climb_deg))
    for wf, af in ((0.35, 1.0), (1.0, 0.45)):
        for i in range(segs):
            z0, z1 = length * i / segs, length * (i + 1) / segs
            k = m.mat(rgb, round(min(1.0, 0.22 * gain * af * (1 - (i + 0.5) / segs) ** 1.6), 3))
            ya, yb = y0 + z0 * t, y0 + z1 * t
            wa, wb = (0.5 + (w1 - 0.5) * z0 / length) * wf / 2, (0.5 + (w1 - 0.5) * z1 / length) * wf / 2
            m.quad(k, (-wa, ya, -z0), (wa, ya, -z0), (wb, yb, -z1), (-wb, yb, -z1))
            ha, hb = (0.3 + (h1 - 0.3) * z0 / length) * wf / 2, (0.3 + (h1 - 0.3) * z1 / length) * wf / 2
            m.quad(k, (0, ya - ha, -z0), (0, ya + ha, -z0), (0, yb + hb, -z1), (0, yb - hb, -z1))


GHOST = {"bias": 1.0, "scale": 0.0, "power": 1.0}   # v10: even Ghost glow drew the edge glows well
# v11 looks: the edge glow is the v10 Ghost disc in all of them; the PAPI beam is what changes.
# FLIP mirrors the PAPI model along the runway; v11 (mirrored) pointed away from the approach, so it is back to 1.
LOOKS = ["Bands", "BandsBright", "BeadsA", "BeadsD"]
FLIP = 1.0   # v11 test showed v10 was right: -Z is the approach


def blob(m, k, x, y, z, rx, ry):
    """A round/oval glow seen from any side: three crossed squares (rx across, ry up)."""
    m.quad(k, (x - rx, y - ry, z), (x + rx, y - ry, z), (x + rx, y + ry, z), (x - rx, y + ry, z))
    m.quad(k, (x, y - ry, z - rx), (x, y - ry, z + rx), (x, y + ry, z + rx), (x, y + ry, z - rx))
    m.quad(k, (x - rx, y, z - rx), (x + rx, y, z - rx), (x + rx, y, z + rx), (x - rx, y, z + rx))


def beads(m, rgb, y0, climb_deg, length, r0, r1, flat, fade, n):
    """A beam as a row of soft Ghost glows towards the approach, growing and fading with distance.
    fade "alpha": opacity falls; "dim": colour falls."""
    t = math.tan(math.radians(climb_deg))
    for i in range(n):
        f = (i + 0.5) / n
        d = length * f ** 1.3
        w = (1 - f) ** 1.5
        rx = r0 + (r1 - r0) * f
        if fade == "alpha":
            k = m.mat(rgb, round(max(0.05, w), 2), "WFX_FogGlow", GHOST)
        else:
            k = m.mat([round(c * max(0.05, w), 3) for c in rgb], 1.0, "WFX_FogGlow", GHOST)
        blob(m, k, 0.0, y0 + d * t, FLIP * -d, rx, rx * flat)


def mirror(m):
    for P, N, I in m.prims.values():
        P[:] = [(p[0], p[1], FLIP * p[2]) for p in P]
        N[:] = [(n[0], n[1], FLIP * n[2]) for n in N]


def papi_glow(look):
    m = Model()
    if look.startswith("Bands"):   # v10 look 4 (soft rays: the best yet), mirrored; Bright = twice as strong, wider
        g = 2.0 if look == "BandsBright" else 1.0
        bands(m, WHITE, LAMP_Y + 0.15, 4.0, 60, 12 * g ** 0.5, 5 * g ** 0.5, gain=g)
        bands(m, RED, LAMP_Y - 0.05, 0.5, 60, 14 * g ** 0.5, 2.5 * g ** 0.5, gain=g)
        mirror(m)
        return m
    fade = "dim" if look == "BeadsD" else "alpha"
    beads(m, WHITE, LAMP_Y + 0.15, 4.0, 60, 0.5, 5.0, 0.6, fade, 14)
    beads(m, RED, LAMP_Y - 0.05, 0.5, 60, 0.5, 6.0, 0.3, fade, 14)
    return m


def edge_glow(look):
    m = Model()
    blob(m, m.mat(WHITE, 1.0, "WFX_FogGlow", GHOST), 0.0, 0.4, 0.0, 1.5, 1.5)
    return m


def papi_lamps():
    m = Model()
    m.lamp("White", (0, LAMP_Y + 0.1, 0), WHITE, 30000, 12, flip(aim(5.0)))
    m.lamp("Red", (0, LAMP_Y, 0), RED, 30000, 16, flip(aim(-1.5)))
    m.lamp("RedGround", (0, LAMP_Y, FLIP * -1.0), RED, 3000, 120, flip(aim(-35.0)), flare=False)
    return m


def edge_lamps():
    m = Model()
    m.lamp("EdgeLamp", (0, 0.4, 0), WHITE, 600, 360, (0, 0, 1))
    return m


def write_textures(folder, names):
    """White textures whose alpha and brightness fall off: a beam (u across, v along) and a round glow."""
    import numpy as np
    from PIL import Image
    os.makedirs(folder, exist_ok=True)
    u = np.linspace(-1, 1, 64)[None, :]
    v = np.linspace(0, 1, 256)[:, None]
    beam = np.exp(-(u / 0.45) ** 2 * 2.2) * np.clip(v / 0.04, 0, 1) * (1 - v) ** 1.4
    x = np.linspace(-1, 1, 128)
    r = np.sqrt(x[None, :] ** 2 + x[:, None] ** 2)
    glow = np.clip(np.exp(-(r / 0.42) ** 2 * 2.0) - math.exp(-2.0 / 0.42 ** 2), 0, 1)
    for n in names:
        img = beam if n.startswith("WFX_FogBeam") else glow
        A = (np.clip(img, 0, 1) * 255).astype(np.uint8)
        Image.fromarray(np.dstack([A, A, A, A]), "RGBA").save(os.path.join(folder, n))
        slot = "MTL_BITMAP_EMISSIVE" if n.endswith("_emis.png") else "MTL_BITMAP_DECAL0"
        with open(os.path.join(folder, n + ".xml"), "w", newline="\r\n") as f:
            f.write("<BitmapConfiguration><BitmapSlot>%s</BitmapSlot></BitmapConfiguration>" % slot)


def write_simobject(out, name, lamps, glow):
    root = os.path.join(out, "PackageSources", "SimObjects", "GroundVehicles", name)
    shutil.rmtree(root, ignore_errors=True)

    def w(p, s):
        os.makedirs(os.path.dirname(os.path.join(root, p)), exist_ok=True)
        with open(os.path.join(root, p), "w", newline="\r\n") as f:
            f.write(s)
    w("common/config/sim.cfg", '[VERSION]\nMajor=1\nMinor=0\n\n[fltsim.0]\ntitle="%s Common"\nmodel=\ntexture=\n\n'
      "[General]\ncategory=GroundVehicle\n\n[contact_points]\nwheel_radius=1.0\nstatic_pitch=0.0\nstatic_cg_height=0\n\n"
      "[DesignSpecs]\nmax_speed_mph = 70\nacceleration_constants = 0.3, 0.4\ndeceleration_constants = 0.2, 0.4\n\n"
      "[WAYPOINT]\nFrontRadiusMeters = 2.5\nSlowDownOnLastWayPoint = 1\nStopDistance = 5\n" % name)
    w("common/model/model.cfg", "[model.options]\nwithExterior_showInterior=true\nwithExterior_showInterior_hideFirstLod=false\n"
      "withInterior_forceFirstLod=false\nwithInterior_showExterior=true\n\n[models]\ninterior = interior.xml\nexterior = exterior.xml\n")
    for x in ("exterior.xml", "interior.xml"):
        w("common/model/" + x, '<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo>\n\t<LODS>\n\t\t<LOD ModelFile="Lamps.gltf"/>\n\t</LODS>\n</ModelInfo>\n')
    lamps.write(os.path.join(root, "common", "model"), "Lamps", "Base")
    att = ""
    if glow.prims:
        a = os.path.join(root, "attachments", "whiskeesfx", "Glow")
        w("attachments/whiskeesfx/Glow/attachment.cfg", '[Version]\nmajor = 1\nminor = 0\n\n[Tags]\ntag.0 = "fog_glow"\n')
        w("attachments/whiskeesfx/Glow/model/Glow.xml", '<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo>\n\t<LODS>\n'
          '\t\t<LOD minSize="0" ModelFile="Glow.gltf"/>\n\t</LODS>\n</ModelInfo>\n')
        glow.write(os.path.join(a, "model"), "Glow", "GlowMesh")
        if glow.images:
            write_textures(os.path.join(a, "texture"), glow.images)
        att = ('[SIM_ATTACHMENT.0]\nattachment_root="SimObjects\\GroundVehicles\\%s\\attachments\\whiskeesfx\\Glow"\n'
               'attachment_file="model/Glow.xml"\nattach_to_model="exterior"\nattach_to_model_minsize=0\n' % name)
    w("presets/whiskeesfx/Main/config/sim.cfg", "[FLTSIM.0]\ntitle = %s\n\n[TAGS]\ntag.0 = traffic\n" % name)
    w("presets/whiskeesfx/Main/config/attached_objects.cfg", att or "; No attachments: lamps only.\n")
    w("presets/whiskeesfx/Main/config/systems.cfg", "[VERSION]\nmajor = 1\nminor = 0\n\n; No lights here: they are in the model.\n")
    return ('\t\t<AssetGroup Name="%s">\n\t\t\t<Type Version="1">ModularSimObject</Type>\n\t\t\t<Flags>\n'
            "\t\t\t\t<FSXCompatibility>false</FSXCompatibility>\n\t\t\t</Flags>\n"
            "\t\t\t<AssetDir>PackageSources\\SimObjects\\GroundVehicles\\%s\\</AssetDir>\n"
            "\t\t\t<OutputDir>SimObjects\\GroundVehicles\\%s\\</OutputDir>\n\t\t</AssetGroup>\n" % (name, name, name))


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    out = ap.parse_args().out
    gv = os.path.join(out, "PackageSources", "SimObjects", "GroundVehicles")
    for d in os.listdir(gv):   # earlier looks
        if d.startswith(("WFX_FogPapi_", "WFX_FogEdge_")):
            shutil.rmtree(os.path.join(gv, d))
    groups = ""
    for look in LOOKS:
        groups += write_simobject(out, "WFX_FogPapi_" + look, papi_lamps(), papi_glow(look))
        groups += write_simobject(out, "WFX_FogEdge_" + look, edge_lamps(), edge_glow(look))
    p = os.path.join(out, "PackageDefinitions", "z-whiskeesfx-lightingfx-fogglow.xml")
    s = open(p).read().replace("\r\n", "\n")
    a, b = "<!-- fog_beams.py: start -->", "<!-- fog_beams.py: end -->"
    if a in s:
        s = s[:s.index(a)].rstrip("\t") + s[s.index(b) + len(b):].lstrip("\n")
    s = s.replace("\t</AssetGroups>", "\t\t" + a + "\n" + groups + "\t\t" + b + "\n\t</AssetGroups>")
    open(p, "w", newline="\r\n").write(s)
    print("looks:", ", ".join(LOOKS))
