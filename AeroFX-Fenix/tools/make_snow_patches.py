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

STEP = 0.03
LE_CLEAR = 0.45     # metres of bare leading edge
SWEEP = np.radians(27)     # streaks run along the wing (quarter-chord sweep ~25 deg, a little more for the outer wing)

def value_noise(X, Z, scale_u, scale_v, seed, sweep=None):
    """smooth 2D value noise in the swept (span u, chord v) frame"""
    sw = SWEEP if sweep is None else sweep
    u = (X * np.cos(sw) - Z * np.sin(sw) * np.sign(X + 1e-9)) / scale_u
    v = (X * np.sin(sw) * np.sign(X + 1e-9) + Z * np.cos(sw)) / scale_v
    rng = np.random.default_rng(seed)
    lat = rng.random((512, 512))
    i0 = np.floor(u).astype(int); j0 = np.floor(v).astype(int); fu = u - i0; fv = v - j0
    s = lambda t: t * t * (3 - 2 * t)
    a = lat[i0 % 512, j0 % 512]; b = lat[(i0 + 1) % 512, j0 % 512]
    c = lat[i0 % 512, (j0 + 1) % 512]; d = lat[(i0 + 1) % 512, (j0 + 1) % 512]
    return (a + (b - a) * s(fu)) + ((c + (d - c) * s(fu)) - (a + (b - a) * s(fu))) * s(fv)

def field(X, Z, seed=7, k=1.0, sweep=None):
    """streaky patch field. No fine octave (29 Nov: it made sharp, spiky edges); k scales the patch size."""
    n = (0.50 * value_noise(X, Z, 1.1 * k, 0.40 * k, seed, sweep) + 0.32 * value_noise(X, Z, 0.50 * k, 0.19 * k, seed + 1, sweep)
         + 0.18 * value_noise(X, Z, 0.24 * k, 0.10 * k, seed + 2, sweep) + 0.07 * value_noise(X, Z, 0.10 * k, 0.05 * k, seed + 3, sweep))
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

def blur(A, r):
    """separable box blur x3 (~gaussian), r cells"""
    for _ in range(3):
        for ax in (0, 1):
            A = sum(np.roll(A, d, ax) for d in range(-r, r + 1)) / (2 * r + 1)
    return A

def surface_patches(T, coverage=0.42, root_x=1.95, xr=17.0, zr=(-6.0, 6.0), sweep=None, k=1.0, seed=7, root_fade=1.0,
                    base=0.003, hump=0.020, lumps=0.0):
    """triangles (N,3,3) of the snow patches lying on top of the surfaces T"""
    make_snow.STEP = STEP
    xs, zs, H = make_snow.heightfield(T, root_x, xr, zr)
    have = np.isfinite(H)
    X, Z = np.meshgrid(xs, zs)
    # fill tiny holes / smooth the surface so the snow doesn't follow facets
    Hf = np.where(have, H, 0.0); Wt = have.astype(float)
    for _ in range(2):
        Hs = sum(np.roll(np.roll(Hf, dj, 0), di, 1) for dj in (-1, 0, 1) for di in (-1, 0, 1))
        Ws = sum(np.roll(np.roll(Wt, dj, 0), di, 1) for dj in (-1, 0, 1) for di in (-1, 0, 1))
        Hf = np.where(have, np.maximum(H, Hs / np.maximum(Ws, 1e-9)), 0.0)   # never below the real surface
    # distance from the edge of the surface (cells)
    from collections import deque
    dist = np.where(have, 1e9, 0.0); q = deque(zip(*np.nonzero(~have)))
    while q:
        j, i = q.popleft()
        for dj, di in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            jj, ii = j + dj, i + di
            if 0 <= jj < H.shape[0] and 0 <= ii < H.shape[1] and dist[jj, ii] > dist[j, i] + 1:
                dist[jj, ii] = dist[j, i] + 1; q.append((jj, ii))
    n = field(X, Z, seed, k, sweep)
    edge = np.clip(dist * STEP / 0.15, 0, 1) ** 0.5           # no snow right at the edges, rounded off
    root = np.clip((np.abs(X) - root_x) / root_fade, 0, 1)
    thr = np.quantile(n[have & (edge > 0.99)], 1 - coverage)
    F = (n - thr) * edge * root - 0.01 * (1 - edge)
    # no snow near the leading edge at all (29 Nov: it kept cutting through the curved nose): fade out over the
    # first LE_CLEAR metres back from the front-most surface in each spanwise column
    zfront = np.where(have, Z, -1e9).max(axis=0)[None, :]
    dle = zfront - Z
    F = F - 0.12 * np.clip(1 - (dle - LE_CLEAR) / 0.15, 0, 1)
    # keep off the curved-down noses (slat leading edge, edges of panels): there the surface bends faster than the grid
    # can follow and the snow cut through it in a saw-tooth (29 Nov). Slope > ~10 deg fades the snow out.
    gz, gx = np.gradient(np.where(have, Hf, np.nan), STEP)
    slope = np.nan_to_num(np.hypot(gx, gz), nan=9.0)
    F = F - 0.12 * np.clip((slope - 0.12) / 0.10, 0, 1)
    F = blur(np.where(have, F, -0.05), 1)  # soften corners (~3 cm); 6 cm was too round, none was spiky
    # never across a step (hinge lines, panel edges, root fairing): no snow where the surface jumps (29 Nov: a wall
    # of snow stood up at the wing root)
    step = slope > 0.35
    step = step | np.roll(step, 1, 0) | np.roll(step, -1, 0) | np.roll(step, 1, 1) | np.roll(step, -1, 1)
    F[step] = np.minimum(F[step], -0.02)
    F[~have] = -1
    inner = np.clip(F / 0.05, 0, 1)
    lift = base + hump * (inner * inner * (3 - 2 * inner))  # thin at the edge, rounded hump in the middle
    if lumps > 0:   # texture: soft lumps and ripples on top of the snow (29 Nov: it looked too flat), none at the rim
        bumps = (0.55 * value_noise(X, Z, 0.22, 0.16, seed + 31) + 0.30 * value_noise(X, Z, 0.10, 0.08, seed + 32)
                 + 0.15 * value_noise(X, Z, 0.05, 0.045, seed + 33)) - 0.5
        lift = lift + lumps * 2 * bumps * np.clip(inner * 1.5, 0, 1)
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
    return np.array(tris, np.float64)

def _mesh(Tm):
    V = Tm.reshape(-1, 3); key = np.round(V / 1e-4).astype(np.int64)
    uniq, inv = np.unique(key, axis=0, return_inverse=True)
    P = np.zeros((len(uniq), 3)); np.add.at(P, inv, V); P /= np.bincount(inv, minlength=len(uniq))[:, None]
    I = inv.astype(np.uint32).reshape(-1, 3)
    tri = P[I]; nf = np.cross(tri[:, 1] - tri[:, 0], tri[:, 2] - tri[:, 0])
    flip = nf[:, 1] < 0; I[flip] = I[flip][:, [0, 2, 1]]; nf[flip] = -nf[flip]   # every face up
    N = np.zeros_like(P)
    for k in range(3): np.add.at(N, I[:, k], nf)
    N /= np.linalg.norm(N, axis=1)[:, None] + 1e-12
    return P.astype(np.float32), N.astype(np.float32), I.ravel()

SNOW_COLOUR = [0.90, 0.88, 0.80, 1.0]   # warm off-white like the sim's ground snow (29 Nov)

def write_gltf(parts, outdir, name):
    """parts: triangles (N,3,3), or a list of (triangles, [r,g,b,a], roughness, material name)"""
    if isinstance(parts, np.ndarray): parts = [(parts, SNOW_COLOUR, 0.85, "WFX_Snow")]
    blob = b""; views = []; accs = []; prims = []; mats = []
    def add(data, target):
        nonlocal blob
        views.append({"buffer": 0, "byteOffset": len(blob), "byteLength": len(data), "target": target})
        blob += data + b"\0" * ((4 - len(data) % 4) % 4)
        return len(views) - 1
    nv = 0
    for part in parts:
        Tm, col, rough, mname = part[:4]; metal = part[4] if len(part) > 4 else 0.0
        if len(Tm) == 0: continue
        P, N, I = _mesh(np.asarray(Tm, np.float64))
        a0 = len(accs)
        accs += [{"bufferView": add(P.tobytes(), 34962), "componentType": 5126, "count": len(P), "type": "VEC3", "min": P.min(0).tolist(), "max": P.max(0).tolist()},
                 {"bufferView": add(N.tobytes(), 34962), "componentType": 5126, "count": len(P), "type": "VEC3"},
                 {"bufferView": add(I.tobytes(), 34963), "componentType": 5125, "count": len(I), "type": "SCALAR"}]
        mats.append({"name": mname, "doubleSided": False, "alphaMode": "BLEND" if col[3] < 0.999 else "OPAQUE",   # see-through = liquid
                     "pbrMetallicRoughness": {"baseColorFactor": list(col), "metallicFactor": metal, "roughnessFactor": rough}})
        prims.append({"attributes": {"POSITION": a0, "NORMAL": a0 + 1}, "indices": a0 + 2, "material": len(mats) - 1})
        nv += len(P)
    gltf = {"asset": {"version": "2.0", "generator": "WhiskeesFX make_snow_patches.py"},
            "scene": 0, "scenes": [{"nodes": [0]}], "nodes": [{"name": name, "mesh": 0}],
            "meshes": [{"name": name, "primitives": prims}], "materials": mats,
            "buffers": [{"byteLength": len(blob), "uri": name + ".bin"}], "bufferViews": views, "accessors": accs}
    os.makedirs(outdir, exist_ok=True)
    json.dump(gltf, open(os.path.join(outdir, name + ".gltf"), "w"), indent=1)
    open(os.path.join(outdir, name + ".bin"), "wb").write(blob)
    print(f"{name}: {nv} vertices, {sum(len(p[0]) for p in parts)} triangles, {len(mats)} materials")

def build(gl, bn, outdir, name, coverage=0.42):
    """wing snow only, in the wing's own coordinates (Attach_Wings)"""
    write_gltf(surface_patches(upper_triangles(gl, bn), coverage), outdir, name)

if __name__ == "__main__":
    build(sys.argv[1], sys.argv[1][:-5] + ".bin", sys.argv[2], sys.argv[3], float(sys.argv[4]) if len(sys.argv) > 4 else 0.42)
