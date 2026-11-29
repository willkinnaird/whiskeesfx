"""Snow lying on the Fenix A32x wings: a thin sheet that follows the top of the wing.

Reads the Fenix wing model (lowest LOD) only to sample the HEIGHT of the wing's upper surface on a grid, then writes
our own simple glTF: one sheet a few cm above the surface, matte white, edges fading out (vertex alpha). Attached to
the same 'Attach_Wings' node as the Fenix wing part, so it sits in the wing's own coordinates.
usage: make_snow.py <fenix wing LOD gltf> <out dir> <name>
"""
import json, os, struct, sys
import numpy as np
sys.path.insert(0, os.path.dirname(__file__))
from wingread import load

STEP = 0.15          # grid spacing (m)
ROOT_X = 1.95        # inside the fuselage below this
FADE = 0.35          # soft edge width (m)

def node_world(g):
    parent = {}
    for i, n in enumerate(g["nodes"]):
        for c in n.get("children", []): parent[c] = i
    def local(n):
        if "matrix" in n: return np.array(n["matrix"]).reshape(4, 4).T
        T = np.eye(4); T[:3, 3] = n.get("translation", [0, 0, 0])
        x, y, z, w = n.get("rotation", [0, 0, 0, 1])
        R = np.array([[1-2*(y*y+z*z), 2*(x*y-z*w), 2*(x*z+y*w)], [2*(x*y+z*w), 1-2*(x*x+z*z), 2*(y*z-x*w)],
                      [2*(x*z-y*w), 2*(y*z+x*w), 1-2*(x*x+y*y)]])
        M = np.eye(4); M[:3, :3] = R
        return T @ M @ np.diag(list(n.get("scale", [1, 1, 1])) + [1])
    def world(i):
        M = local(g["nodes"][i])
        while i in parent: i = parent[i]; M = local(g["nodes"][i]) @ M
        return M
    return world

WING_KEYS = ("Wings", "Slat", "Spoiler", "Flap_Inboard_A3", "Flap_Outboard_A3", "Aileron", "Wing_Left_Flap", "Wing_Right_Flap")
WING_SKIP = ("Pylon", "Lower", "Light", "Fairing", "Triangles")

def upper_triangles(gl, bn, keys=WING_KEYS, skip=WING_SKIP):
    g, acc = load(gl, bn); world = node_world(g)
    out = []
    for ni, n in enumerate(g["nodes"]):
        if "mesh" not in n: continue
        name = g["meshes"][n["mesh"]].get("name", "")
        if not any(k in name for k in keys): continue
        if any(k in name for k in skip): continue
        M = np.eye(4) if "skin" in n else world(ni)
        for p in g["meshes"][n["mesh"]]["primitives"]:
            P = acc(p["attributes"]["POSITION"]).astype(float)
            P = (np.c_[P, np.ones(len(P))] @ M.T)[:, :3]
            I = acc(p["indices"]).ravel().astype(int)
            out.append(P[I].reshape(-1, 3, 3))
    T = np.concatenate(out)
    nrm = np.cross(T[:, 1]-T[:, 0], T[:, 2]-T[:, 0]); nrm /= np.linalg.norm(nrm, axis=1)[:, None] + 1e-12
    return T[np.abs(nrm[:, 1]) > 0.5]   # either winding (x2_Wings is wound clockwise); heightfield keeps the highest = top skin

def heightfield(T, root_x=None, xr=17.0, zr=(-6.0, 6.0)):
    root_x = ROOT_X if root_x is None else root_x
    xs = np.arange(-xr, xr + 1e-6, STEP); zs = np.arange(zr[0], zr[1] + 1e-6, STEP)
    H = np.full((len(zs), len(xs)), -np.inf)
    for a, b, c in T:
        x0, x1 = min(a[0], b[0], c[0]), max(a[0], b[0], c[0]); z0, z1 = min(a[2], b[2], c[2]), max(a[2], b[2], c[2])
        i0, i1 = np.searchsorted(xs, x0), np.searchsorted(xs, x1, "right"); j0, j1 = np.searchsorted(zs, z0), np.searchsorted(zs, z1, "right")
        if i0 >= i1 or j0 >= j1: continue
        X, Z = np.meshgrid(xs[i0:i1], zs[j0:j1])
        d = (b[2]-c[2])*(a[0]-c[0]) + (c[0]-b[0])*(a[2]-c[2])
        if abs(d) < 1e-12: continue
        l1 = ((b[2]-c[2])*(X-c[0]) + (c[0]-b[0])*(Z-c[2])) / d
        l2 = ((c[2]-a[2])*(X-c[0]) + (a[0]-c[0])*(Z-c[2])) / d
        l3 = 1 - l1 - l2
        inside = (l1 >= -1e-6) & (l2 >= -1e-6) & (l3 >= -1e-6)
        Y = l1*a[1] + l2*b[1] + l3*c[1]
        sub = H[j0:j1, i0:i1]; H[j0:j1, i0:i1] = np.where(inside, np.maximum(sub, Y), sub)
    H[:, np.abs(xs) < root_x] = -np.inf
    return xs, zs, H

def build(gl, bn, outdir, name):
    T = upper_triangles(gl, bn)
    xs, zs, H = heightfield(T)
    have = np.isfinite(H)
    # distance (in cells) to the nearest gap -> soft edge
    from collections import deque
    dist = np.where(have, 1e9, 0.0); q = deque(zip(*np.nonzero(~have)))
    while q:
        j, i = q.popleft()
        for dj, di in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            jj, ii = j+dj, i+di
            if 0 <= jj < H.shape[0] and 0 <= ii < H.shape[1] and dist[jj, ii] > dist[j, i] + 1:
                dist[jj, ii] = dist[j, i] + 1; q.append((jj, ii))
    rng = np.random.default_rng(3)
    noise = rng.random(H.shape)
    for _ in range(3):   # smooth the bumpiness a little
        noise = (noise + np.roll(noise, 1, 0) + np.roll(noise, -1, 0) + np.roll(noise, 1, 1) + np.roll(noise, -1, 1)) / 5
    X, Z = np.meshgrid(xs, zs)
    lift = 0.035 + 0.025*np.clip(np.abs(X)/16, 0, 1) + 0.02*(noise - 0.5)   # a little more out at the tip (wing flex)
    alpha = np.clip(dist*STEP / FADE, 0, 1)**1.5 * np.clip(0.85 + 0.3*(noise-0.5), 0, 1)
    # vertices = covered grid points; quads where all 4 corners are covered
    vid = -np.ones(H.shape, int); pts = np.argwhere(have); vid[have] = np.arange(len(pts))
    P = np.c_[X[have], (H + lift)[have], Z[have]].astype(np.float32)
    # normals from the height field
    Hf = np.where(have, H, np.nan)
    gx = np.gradient(np.nan_to_num(Hf, nan=0.0), STEP, axis=1); gz = np.gradient(np.nan_to_num(Hf, nan=0.0), STEP, axis=0)
    N = np.c_[-gx[have], np.ones(have.sum()), -gz[have]]; N = (N / np.linalg.norm(N, axis=1)[:, None]).astype(np.float32)
    C = np.c_[np.full((len(P), 3), 1.0), alpha[have]].astype(np.float32)
    idx = []
    for j in range(H.shape[0]-1):
        for i in range(H.shape[1]-1):
            a, b, c, d = vid[j, i], vid[j, i+1], vid[j+1, i], vid[j+1, i+1]
            if min(a, b, c, d) < 0: continue
            if alpha[j, i] + alpha[j, i+1] + alpha[j+1, i] + alpha[j+1, i+1] <= 0: continue
            idx += [a, c, b, b, c, d]       # counter-clockwise seen from above (+y)
    I = np.array(idx, np.uint32)
    # make sure triangles face up
    tri = P[I.reshape(-1, 3)]; up = np.cross(tri[:, 1]-tri[:, 0], tri[:, 2]-tri[:, 0])[:, 1]
    if (up < 0).mean() > 0.5: I = I.reshape(-1, 3)[:, [0, 2, 1]].ravel()
    blob = P.tobytes() + N.tobytes() + C.tobytes() + I.tobytes()
    n = len(P); off = [0, P.nbytes, P.nbytes+N.nbytes, P.nbytes+N.nbytes+C.nbytes]
    gltf = {
        "asset": {"version": "2.0", "generator": "WhiskeesFX make_snow.py"},
        "scene": 0, "scenes": [{"nodes": [0]}],
        "nodes": [{"name": "WFX_Snow_Wings", "mesh": 0}],
        "meshes": [{"name": "WFX_Snow_Wings", "primitives": [{"attributes": {"POSITION": 0, "NORMAL": 1, "COLOR_0": 2}, "indices": 3, "material": 0}]}],
        "materials": [{"name": "WFX_Snow", "doubleSided": False, "alphaMode": "BLEND",
                       "pbrMetallicRoughness": {"baseColorFactor": [0.93, 0.95, 0.98, 1.0], "metallicFactor": 0.0, "roughnessFactor": 0.92}}],
        "buffers": [{"byteLength": len(blob), "uri": name + ".bin"}],
        "bufferViews": [{"buffer": 0, "byteOffset": off[0], "byteLength": P.nbytes, "target": 34962},
                        {"buffer": 0, "byteOffset": off[1], "byteLength": N.nbytes, "target": 34962},
                        {"buffer": 0, "byteOffset": off[2], "byteLength": C.nbytes, "target": 34962},
                        {"buffer": 0, "byteOffset": off[3], "byteLength": I.nbytes, "target": 34963}],
        "accessors": [{"bufferView": 0, "componentType": 5126, "count": n, "type": "VEC3", "min": P.min(0).tolist(), "max": P.max(0).tolist()},
                      {"bufferView": 1, "componentType": 5126, "count": n, "type": "VEC3"},
                      {"bufferView": 2, "componentType": 5126, "count": n, "type": "VEC4"},
                      {"bufferView": 3, "componentType": 5125, "count": len(I), "type": "SCALAR"}],
    }
    os.makedirs(outdir, exist_ok=True)
    open(os.path.join(outdir, name + ".gltf"), "w").write(json.dumps(gltf, indent=1))
    open(os.path.join(outdir, name + ".bin"), "wb").write(blob)
    print(f"{name}: {n} vertices, {len(I)//3} triangles, span x {P[:,0].min():.1f}..{P[:,0].max():.1f}, z {P[:,2].min():.1f}..{P[:,2].max():.1f}")
    return xs, zs, H

if __name__ == "__main__":
    build(sys.argv[1], sys.argv[2][:-5] + ".bin" if False else sys.argv[1][:-5] + ".bin", sys.argv[2], sys.argv[3])
