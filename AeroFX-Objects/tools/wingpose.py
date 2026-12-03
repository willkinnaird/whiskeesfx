"""Pose the Fenix wing model the way the sim shows it: wing-flex bones at a given animation frame, skinned meshes
skinned. Used only to MEASURE the top surface for our own objects - nothing of the Fenix model is copied out."""
import os, sys, numpy as np
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "..", "AeroFX-Fenix", "tools"))
from wingread import load

def quat(q):
    x, y, z, w = q
    return np.array([[1-2*(y*y+z*z), 2*(x*y-z*w), 2*(x*z+y*w)], [2*(x*y+z*w), 1-2*(x*x+z*z), 2*(y*z-x*w)],
                     [2*(x*z-y*w), 2*(y*z+x*w), 1-2*(x*x+y*y)]])

def sample(acc, s, t):
    T = acc(s["input"]).ravel(); V = acc(s["output"]).astype(float)
    if t <= T[0]: return V[0]
    if t >= T[-1]: return V[-1]
    i = np.searchsorted(T, t) - 1; f = (t - T[i]) / (T[i+1] - T[i])
    v = V[i] * (1 - f) + V[i+1] * f
    return v / np.linalg.norm(v) if len(v) == 4 else v

def posed_triangles(gl, bn, keys, skip, anim_frac=None, anim_prefix=("Wing_Flex",)):
    """anim_frac: {anim name prefix: 0..1 of its length} e.g. {"Wing_Flex": 0.25}."""
    g, acc = load(gl, bn); N = g["nodes"]
    trs = [dict(t=np.array(n.get("translation", [0, 0, 0]), float), r=np.array(n.get("rotation", [0, 0, 0, 1]), float),
                s=np.array(n.get("scale", [1, 1, 1]), float), m=np.array(n["matrix"]).reshape(4, 4).T if "matrix" in n else None) for n in N]
    for a in g.get("animations", []):
        name = a.get("name", "")
        frac = next((v for k, v in (anim_frac or {}).items() if name.startswith(k)), None)
        if frac is None: continue
        for c in a["channels"]:
            s = a["samplers"][c["sampler"]]; T = acc(s["input"]).ravel()
            v = sample(acc, s, T[0] + frac * (T[-1] - T[0])); p = c["target"]["path"]
            d = trs[c["target"]["node"]]
            if p == "rotation": d["r"] = v
            elif p == "translation": d["t"] = v
            elif p == "scale": d["s"] = v
    parent = {}
    for i, n in enumerate(N):
        for c in n.get("children", []): parent[c] = i
    def local(i):
        d = trs[i]
        if d["m"] is not None: return d["m"]
        M = np.eye(4); M[:3, :3] = quat(d["r"]) * d["s"]; M[:3, 3] = d["t"]; return M
    rest = [dict(d) for d in trs]
    for i, n in enumerate(N):   # rest = the node's own TRS (the bind pose: joint * inverse bind = identity there)
        rest[i] = dict(t=np.array(n.get("translation", [0, 0, 0]), float), r=np.array(n.get("rotation", [0, 0, 0, 1]), float),
                       s=np.array(n.get("scale", [1, 1, 1]), float), m=trs[i]["m"])
    def localof(d):
        if d["m"] is not None: return d["m"]
        M = np.eye(4); M[:3, :3] = quat(d["r"]) * d["s"]; M[:3, 3] = d["t"]; return M
    cache, rcache = {}, {}
    def world(i):
        if i not in cache: cache[i] = localof(trs[i]) if i not in parent else world(parent[i]) @ localof(trs[i])
        return cache[i]
    def rworld(i):
        if i not in rcache: rcache[i] = localof(rest[i]) if i not in parent else rworld(parent[i]) @ localof(rest[i])
        return rcache[i]
    out = []
    for ni, n in enumerate(N):
        if "mesh" not in n: continue
        name = g["meshes"][n["mesh"]].get("name", "")
        if not any(k in name for k in keys) or any(k in name for k in skip): continue
        for p in g["meshes"][n["mesh"]]["primitives"]:
            P = acc(p["attributes"]["POSITION"]).astype(float); P4 = np.c_[P, np.ones(len(P))]
            if "skin" in n:
                # raw positions are already where the rest pose puts them; apply only how far each bone moved from rest
                sk = g["skins"][n["skin"]]
                J = np.array([world(j) @ np.linalg.inv(rworld(j)) for j in sk["joints"]])
                jn = acc(p["attributes"]["JOINTS_0"]).astype(int); w = acc(p["attributes"]["WEIGHTS_0"]).astype(float)
                if w.max() > 1.5: w = w / 255.0 if w.max() <= 255 else w / 65535.0
                w = w / np.maximum(w.sum(1, keepdims=True), 1e-9)
                Q = np.zeros((len(P), 4))
                for k in range(4): Q += w[:, k:k+1] * np.einsum("nij,nj->ni", J[jn[:, k]], P4)
                P = Q[:, :3]
            else:   # rigid part: its rest placement (as before) plus how far its parent bones moved
                P = (P4 @ (world(ni)).T)[:, :3]
            I = acc(p["indices"]).ravel().astype(int)
            out.append(P[I].reshape(-1, 3, 3))
    T = np.concatenate(out)
    nrm = np.cross(T[:, 1]-T[:, 0], T[:, 2]-T[:, 0]); nrm /= np.linalg.norm(nrm, axis=1)[:, None] + 1e-12
    return T[np.abs(nrm[:, 1]) > 0.5]
