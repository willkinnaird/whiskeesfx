"""Snow lying on the Fenix A32x wings as smooth PATCHES (like real snow left on a wing): irregular, streaky white
islands with smooth edges and a slightly raised, lumpy middle, following the top of the wing.

Reads the Fenix wing model only to sample the HEIGHT of the wing's upper surface on a grid; everything written is our
own mesh. Patch edges are cut along smooth contours (triangles clipped where the patch field crosses zero), so they
are smooth at any distance instead of following the grid.
usage: make_snow_patches.py <fenix wing gltf> <out dir> <name> [coverage 0..1]
"""
import json, os, sys
import numpy as np
sys.path.insert(0, os.path.dirname(__file__))
import make_snow
from make_snow import upper_triangles

STEP = 0.04
SWEEP = np.radians(27)     # streaks run along the wing (quarter-chord sweep ~25 deg, a little more for the outer wing)

def value_noise(X, Z, scale_u, scale_v, seed):
    """smooth 2D value noise in the swept (span u, chord v) frame"""
    u = (X * np.cos(SWEEP) - Z * np.sin(SWEEP) * np.sign(X + 1e-9)) / scale_u
    v = (X * np.sin(SWEEP) * np.sign(X + 1e-9) + Z * np.cos(SWEEP)) / scale_v
    rng = np.random.default_rng(seed)
    lat = rng.random((512, 512))
    i0 = np.floor(u).astype(int); j0 = np.floor(v).astype(int); fu = u - i0; fv = v - j0
    s = lambda t: t * t * (3 - 2 * t)
    a = lat[i0 % 512, j0 % 512]; b = lat[(i0 + 1) % 512, j0 % 512]
    c = lat[i0 % 512, (j0 + 1) % 512]; d = lat[(i0 + 1) % 512, (j0 + 1) % 512]
    return (a + (b - a) * s(fu)) + ((c + (d - c) * s(fu)) - (a + (b - a) * s(fu))) * s(fv)

def field(X, Z, seed=7):
    n = (0.42 * value_noise(X, Z, 1.1, 0.40, seed) + 0.28 * value_noise(X, Z, 0.45, 0.17, seed + 1)
         + 0.18 * value_noise(X, Z, 0.18, 0.08, seed + 2) + 0.12 * value_noise(X, Z, 0.07, 0.04, seed + 3))
    return n

def clip_tri(p, f):
    """part of triangle p (3x3) where the linearly interpolated f >= 0 -> list of triangles"""
    inside = f >= 0
    if inside.all(): return [p]
    if not inside.any(): return []
    poly = []
    for k in range(3):
        a, b = k, (k + 1) % 3
        if inside[a]: poly.append(p[a])
        if inside[a] != inside[b]:
            t = f[a] / (f[a] - f[b]); poly.append(p[a] + t * (p[b] - p[a]))
    return [np.array([poly[0], poly[i], poly[i + 1]]) for i in range(1, len(poly) - 1)]

def build(gl, bn, outdir, name, coverage=0.45):
    make_snow.STEP = STEP
    T = upper_triangles(gl, bn)
    xs, zs, H = make_snow.heightfield(T)
    have = np.isfinite(H)
    X, Z = np.meshgrid(xs, zs)
    # fill tiny holes / smooth the surface so the snow doesn't follow facets
    Hf = np.where(have, H, 0.0); Wt = have.astype(float)
    for _ in range(2):
        Hs = sum(np.roll(np.roll(Hf, dj, 0), di, 1) for dj in (-1, 0, 1) for di in (-1, 0, 1))
        Ws = sum(np.roll(np.roll(Wt, dj, 0), di, 1) for dj in (-1, 0, 1) for di in (-1, 0, 1))
        Hf = np.where(have, np.maximum(H, Hs / np.maximum(Ws, 1e-9)), 0.0)   # never below the real surface
    # distance from the edge of the wing (cells)
    from collections import deque
    dist = np.where(have, 1e9, 0.0); q = deque(zip(*np.nonzero(~have)))
    while q:
        j, i = q.popleft()
        for dj, di in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            jj, ii = j + dj, i + di
            if 0 <= jj < H.shape[0] and 0 <= ii < H.shape[1] and dist[jj, ii] > dist[j, i] + 1:
                dist[jj, ii] = dist[j, i] + 1; q.append((jj, ii))
    n = field(X, Z)
    edge = np.clip(dist * STEP / 0.12, 0, 1)                  # no snow right at the wing's edges
    tip = np.clip((np.abs(X) - 2.0) / 1.0, 0, 1) * (1 - 0.25 * np.clip((np.abs(X) - 12) / 4, 0, 1))
    thr = np.quantile(n[have & (edge > 0.99)], 1 - coverage)
    F = (n - thr) * edge * tip - 0.004 * (1 - edge)
    F[~have] = -1
    inner = np.clip(F / 0.06, 0, 1)
    lift = 0.012 + 0.022 * inner ** 0.7 + 0.004 * (value_noise(X, Z, 0.05, 0.05, 11) - 0.5) * inner
    Y = Hf + lift
    tris = []
    for j in range(len(zs) - 1):
        for i in range(len(xs) - 1):
            f4 = F[j:j + 2, i:i + 2]
            if (f4 < 0).all() or not have[j:j + 2, i:i + 2].all(): continue
            P = np.array([[X[j, i], Y[j, i], Z[j, i]], [X[j, i + 1], Y[j, i + 1], Z[j, i + 1]],
                          [X[j + 1, i], Y[j + 1, i], Z[j + 1, i]], [X[j + 1, i + 1], Y[j + 1, i + 1], Z[j + 1, i + 1]]])
            fv = np.array([F[j, i], F[j, i + 1], F[j + 1, i], F[j + 1, i + 1]])
            for t in ((0, 2, 1), (1, 2, 3)):
                tris += clip_tri(P[list(t)], fv[list(t)])
    Tm = np.array(tris, np.float64)
    # weld vertices
    V = Tm.reshape(-1, 3); key = np.round(V / 1e-4).astype(np.int64)
    uniq, inv = np.unique(key, axis=0, return_inverse=True)
    P = np.zeros((len(uniq), 3)); np.add.at(P, inv, V); P /= np.bincount(inv, minlength=len(uniq))[:, None]
    I = inv.astype(np.uint32)
    tri = P[I.reshape(-1, 3)]; nf = np.cross(tri[:, 1] - tri[:, 0], tri[:, 2] - tri[:, 0])
    if (nf[:, 1] < 0).mean() > 0.5: I = I.reshape(-1, 3)[:, [0, 2, 1]].ravel(); nf = -nf
    N = np.zeros_like(P)
    for k in range(3): np.add.at(N, I.reshape(-1, 3)[:, k], nf)
    N /= np.linalg.norm(N, axis=1)[:, None] + 1e-12
    P = P.astype(np.float32); N = N.astype(np.float32)
    blob = P.tobytes() + N.tobytes() + I.tobytes()
    gltf = {
        "asset": {"version": "2.0", "generator": "WhiskeesFX make_snow_patches.py"},
        "scene": 0, "scenes": [{"nodes": [0]}],
        "nodes": [{"name": "WFX_Snow_Wings", "mesh": 0}],
        "meshes": [{"name": "WFX_Snow_Wings", "primitives": [{"attributes": {"POSITION": 0, "NORMAL": 1}, "indices": 2, "material": 0}]}],
        "materials": [{"name": "WFX_Snow", "doubleSided": False, "alphaMode": "OPAQUE",
                       "pbrMetallicRoughness": {"baseColorFactor": [0.92, 0.94, 0.97, 1.0], "metallicFactor": 0.0, "roughnessFactor": 0.85}}],
        "buffers": [{"byteLength": len(blob), "uri": name + ".bin"}],
        "bufferViews": [{"buffer": 0, "byteOffset": 0, "byteLength": P.nbytes, "target": 34962},
                        {"buffer": 0, "byteOffset": P.nbytes, "byteLength": N.nbytes, "target": 34962},
                        {"buffer": 0, "byteOffset": P.nbytes + N.nbytes, "byteLength": I.nbytes, "target": 34963}],
        "accessors": [{"bufferView": 0, "componentType": 5126, "count": len(P), "type": "VEC3", "min": P.min(0).tolist(), "max": P.max(0).tolist()},
                      {"bufferView": 1, "componentType": 5126, "count": len(P), "type": "VEC3"},
                      {"bufferView": 2, "componentType": 5125, "count": len(I), "type": "SCALAR"}],
    }
    os.makedirs(outdir, exist_ok=True)
    json.dump(gltf, open(os.path.join(outdir, name + ".gltf"), "w"), indent=1)
    open(os.path.join(outdir, name + ".bin"), "wb").write(blob)
    print(f"{name}: {len(P)} vertices, {len(I)//3} triangles")
    return xs, zs, H, F

if __name__ == "__main__":
    build(sys.argv[1], sys.argv[1][:-5] + ".bin", sys.argv[2], sys.argv[3], float(sys.argv[4]) if len(sys.argv) > 4 else 0.45)
