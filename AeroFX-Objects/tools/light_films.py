"""24 Dec (frame rate): light versions of the frost haze and the de-icing fluid film.

They were cut from a 3 cm grid, about 200,000 triangles of near-flat film per aircraft, plus 100,000-200,000 glitter
flecks on the frost. This rebuilds each film from a coarse grid (cells 50 cm along the span by 12.5 cm along the chord, half that for the
narrow fluid runs),
a few thousand triangles per aircraft:
  - the coarse surface follows the fine film's height and is raised wherever it would dip below it (never sinks into
    the wing), so it hugs the wing as before
  - the outline is the fine film's outline, cut smoothly through the cells (no staircase)
  - each film is rebuilt once for the whole aircraft and then cut into the bands (0, 5, 8.5, 12 m), which fall on
    grid lines, so neighbouring bands meet without gaps or steps
Glitter: a few thousand flecks per aircraft (was 1,300 a square metre), each a little bigger so they still catch the
light, scattered over the coarse haze.

Works on our own finished objects (the PackageSources models or the built package), so the Fenix-measured A319/A321
films can be rebuilt without the Fenix files.
usage: light_films.py <folder with WFX_* object folders (SimObjects/Misc)> <out project dir>
"""
import json, os, sys
import numpy as np
import cv2
from scipy import ndimage

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "..", "AeroFX-Fenix", "tools"))
from make_snow_patches import clip_tri

# cells long along the span (the wing is nearly straight that way) and short along the chord (where it curves), so the
# flat cells bridge less of the curve; the spanwise size divides the band edges (5, 8.5, 12 m)
CELL = (0.5, 0.125)        # m (span, chord), haze and film
CELL_RUNS = (0.25, 0.0625) # m, the narrow green runs
PIX = 0.03125              # m, raster pixel (the fine films were cut from a 3 cm grid)
REF_AREA = 85.0            # m2: about an A321's frost haze, both wings and the tailplane. Bigger wings (longer chords,
                           # gentler curves) get chordwise cells up to twice as long, so each aircraft stays at a few
                           # thousand triangles

def scaled(cell, film_area):
    s = float(np.clip(film_area / REF_AREA, 1.0, 2.0))
    return (cell[0], cell[1] * s)
FLECKS_PER_AIRCRAFT = 4000
FLECK_SIZE = (0.0016, 0.0036)   # m (was 0.8-1.8 mm at 30x the count)
BAND_EDGES = [0.0, 5.0, 8.5, 12.0, 99.0]


def read_gltf(path):
    """{material name: triangles (N,3,3)} from our glTF, or from the sim's built (ASOBO_asset_optimized) copy"""
    g = json.load(open(path))
    blob = open(os.path.join(os.path.dirname(path), g["buffers"][0]["uri"]), "rb").read()

    def acc(i):
        a = g["accessors"][i]; v = g["bufferViews"][a["bufferView"]]
        dt = {5126: np.float32, 5125: np.uint32, 5123: np.uint16}[a["componentType"]]
        ncomp = {"SCALAR": 1, "VEC2": 2, "VEC3": 3, "VEC4": 4}[a["type"]]
        off = v.get("byteOffset", 0) + a.get("byteOffset", 0)
        stride = v.get("byteStride", 0) or ncomp * np.dtype(dt).itemsize
        if stride == ncomp * np.dtype(dt).itemsize:
            return np.frombuffer(blob, dt, a["count"] * ncomp, off).reshape(a["count"], ncomp)
        raw = np.frombuffer(blob, np.uint8, stride * (a["count"] - 1) + ncomp * np.dtype(dt).itemsize, off)
        rows = np.lib.stride_tricks.as_strided(raw, (a["count"], ncomp * np.dtype(dt).itemsize), (stride, 1))
        return np.ascontiguousarray(rows).view(dt).reshape(a["count"], ncomp)

    out = {}
    for m in g["meshes"]:
        for p in m["primitives"]:
            P = acc(p["attributes"]["POSITION"]).astype(np.float64)
            I = acc(p["indices"]).ravel().astype(np.int64)
            ap = (p.get("extras") or {}).get("ASOBO_primitive")
            if ap:
                s = ap.get("StartIndex", 0); I = I[s:s + 3 * ap["PrimitiveCount"]] + ap.get("BaseVertexIndex", 0)
            mat = g["materials"][p["material"]]
            pbr = mat.get("pbrMetallicRoughness", {})
            out[mat["name"]] = (P[I.reshape(-1, 3)], pbr.get("baseColorFactor", [1, 1, 1, 1]),
                                pbr.get("roughnessFactor", 1.0), pbr.get("metallicFactor", 0.0))
    return out


def coarse(T, cell=CELL, tol=0.002):
    """the film T (N,3,3) rebuilt on a grid of `cell` metres: same outline and height, a few thousand triangles"""
    if len(T) == 0: return T
    SX, SZ = np.maximum(np.round(np.asarray(cell, float) / PIX).astype(int), 1)
    cell = np.array([SX, SZ], float) * PIX   # whole raster pixels, so the grid and the raster stay in step
    xz = T[:, :, [0, 2]]
    lo = np.floor(xz.reshape(-1, 2).min(0) / cell) * cell - cell
    hi = np.ceil(xz.reshape(-1, 2).max(0) / cell) * cell + cell
    nx, nz = (np.round((hi - lo) / cell).astype(int))
    W, H = nx * SX, nz * SZ
    # rasterise: covered pixels, and the film's height (each 3 cm triangle at its mean height)
    px = ((xz - lo) / PIX * 16).astype(np.int32)   # 4 bits of sub-pixel accuracy
    mask = np.zeros((H, W), np.uint8)
    cv2.fillPoly(mask, list(px), 255, lineType=cv2.LINE_8, shift=4)
    hgt = np.full((H, W), -1e9, np.float32)
    ym = T[:, :, 1].mean(1).astype(np.float32)
    order = np.argsort(ym)   # draw low to high: overlapping triangles keep the higher one
    for k in order:
        cv2.fillPoly(hgt, [px[k]], float(ym[k]), lineType=cv2.LINE_8, shift=4)
    cov = mask > 0
    have = hgt > -1e8
    # fill the height outside the film from its nearest covered pixel (the clipped edges need a height there)
    _, (iy, ix) = ndimage.distance_transform_edt(~have, return_indices=True)
    hgt = hgt[iy, ix]
    # node values: coverage over each node's own cell (+-cell/2), height at the node
    covf = cov.astype(np.float32)
    pz, pxx = SZ // 2, SX // 2
    cp = np.pad(covf, ((pz, pz), (pxx, pxx))); hp = np.pad(hgt, ((pz, pz), (pxx, pxx)), mode="edge")
    C = cv2.resize(cp[:(nz + 1) * SZ, :(nx + 1) * SX], (nx + 1, nz + 1), interpolation=cv2.INTER_AREA)
    Y = hp[pz::SZ, pxx::SX][:nz + 1, :nx + 1].astype(np.float64)
    # never below the fine film: raise nodes until the bilinear surface clears every covered pixel (to `tol`)
    fy = (np.arange(H) + 0.5) / SZ; fx = (np.arange(W) + 0.5) / SX
    j0 = np.minimum(fy.astype(int), nz - 1); i0 = np.minimum(fx.astype(int), nx - 1)
    ty = (fy - j0)[:, None]; tx = (fx - i0)[None, :]
    # start from the best fit to the film (least squares over the covered pixels, gently smoothed), then only lift
    from scipy.sparse import coo_matrix, vstack, identity
    from scipy.sparse.linalg import lsqr
    jj, ii = np.nonzero(cov)
    if len(jj):
        a, b = ty[jj, 0], tx[0, ii]; J, I = j0[jj], i0[ii]; nn = (nz + 1) * (nx + 1)
        rows = np.repeat(np.arange(len(jj)), 4)
        cols = np.stack([J * (nx + 1) + I, J * (nx + 1) + I + 1, (J + 1) * (nx + 1) + I, (J + 1) * (nx + 1) + I + 1], 1).ravel()
        vals = np.stack([(1 - a) * (1 - b), (1 - a) * b, a * (1 - b), a * b], 1).ravel()
        M = coo_matrix((vals, (rows, cols)), shape=(len(jj), nn))
        lam = 0.05   # keeps nodes with little film under them near their sampled height
        A = vstack([M, lam * identity(nn)]); rhs = np.concatenate([hgt[jj, ii], lam * Y.ravel()])
        Y = lsqr(A, rhs, x0=Y.ravel(), atol=1e-9, btol=1e-9, iter_lim=400)[0].reshape(Y.shape)
    for _ in range(14):
        S = ((1 - ty) * (1 - tx) * Y[j0][:, i0] + (1 - ty) * tx * Y[j0][:, i0 + 1]
             + ty * (1 - tx) * Y[j0 + 1][:, i0] + ty * tx * Y[j0 + 1][:, i0 + 1])
        d = np.where(cov, hgt - S - tol, -1)
        if d.max() <= 0: break
        dc = np.maximum(d, 0).reshape(nz, SZ, nx, SX).max(axis=(1, 3))   # worst dip in each cell
        up = np.zeros_like(Y)
        for dj in (0, 1):
            for di in (0, 1):
                up[dj:dj + nz, di:di + nx] = np.maximum(up[dj:dj + nz, di:di + nx], dc)
        Y += up * 0.5 + 1e-4 * (up > 0)
    F = C - 0.5
    X = lo[0] + np.arange(nx + 1) * cell[0]; Z = lo[1] + np.arange(nz + 1) * cell[1]
    tris = []
    for j in range(nz):
        for i in range(nx):
            f4 = F[j:j + 2, i:i + 2]
            if (f4 < 0).all(): continue
            P = np.array([[X[i], Y[j, i], Z[j]], [X[i + 1], Y[j, i + 1], Z[j]],
                          [X[i], Y[j + 1, i], Z[j + 1]], [X[i + 1], Y[j + 1, i + 1], Z[j + 1]]])
            fv = np.array([F[j, i], F[j, i + 1], F[j + 1, i], F[j + 1, i + 1]])
            for t in ((0, 2, 1), (1, 2, 3)):
                tris += clip_tri(P[list(t)], fv[list(t)])
    return np.array(tris, np.float64).reshape(-1, 3, 3)


def area(T):
    return 0.5 * np.linalg.norm(np.cross(T[:, 1] - T[:, 0], T[:, 2] - T[:, 0]), axis=1).sum() if len(T) else 0.0


def split_bands(T):
    """the whole aircraft's film cut into the spanwise bands (cells never straddle a band edge: edges are grid lines)"""
    x = np.abs(T[:, :, 0].mean(axis=1)) if len(T) else np.zeros(0)
    return [T[(x >= BAND_EDGES[b]) & (x < BAND_EDGES[b + 1])] for b in range(len(BAND_EDGES) - 1)]


def lighten(misc, out, write_object, glitter):
    """rebuild every Frost and Deiced object found in `misc`; returns {name: (old, new) triangle counts}"""
    names = sorted(d for d in os.listdir(misc) if d.startswith(("WFX_Frost_Wings_", "WFX_Deiced_Wings_")))
    by_ac = {}
    for d in names:
        kind, ac, band = d.split("_")[1], d.split("_")[3], int(d.split("_")[4])
        by_ac.setdefault((kind, ac), []).append((band, d))
    report = {}
    for (kind, ac), items in sorted(by_ac.items()):
        items = sorted(items)
        parts = {d: read_gltf(os.path.join(misc, d, "model", d + ".gltf")) for _, d in items}
        whole = lambda m: np.concatenate([p[m][0] for p in parts.values() if m in p and len(p[m][0])] or [np.zeros((0, 3, 3))])
        first = lambda m: next(p[m] for p in parts.values() if m in p)
        # each film rebuilt once for the whole aircraft (bands meet without gaps or steps), then cut into the bands
        main = "WFX_FrostHaze" if kind == "Frost" else "WFX_FluidFilm"
        fa = area(whole(main))
        cell, cell_runs = scaled(CELL, fa), scaled(CELL_RUNS, fa)
        print(f"{kind} {ac}: film {fa:.0f} m2, cells {cell[0]:.3f} x {cell[1]:.3f} m")
        film_b = split_bands(coarse(whole(main), cell))
        if kind == "Frost":
            total = sum(area(h) for h in film_b)
            fl_b = split_bands(glitter(np.concatenate(film_b), per_m2=FLECKS_PER_AIRCRAFT / max(total, 1e-9),
                                       seed=7 + len(ac), size=FLECK_SIZE))
        else:
            has_runs = any("WFX_FluidRuns" in p for p in parts.values())
            runs_b = split_bands(coarse(whole("WFX_FluidRuns"), cell_runs)) if has_runs else None
        for band, d in items:
            p = parts[d]; b = band - 1; old = sum(len(v[0]) for v in p.values())
            title = f"WhiskeesFX {kind} Wings {ac} {band}"
            mf = first(main)
            near = [(film_b[b], mf[1], mf[2], main)]
            far = [(film_b[b], mf[1], mf[2], main)]
            if kind == "Frost":
                if "WFX_FrostGlitter" in p:
                    gl = p["WFX_FrostGlitter"]; near.append((fl_b[b], gl[1], gl[2], "WFX_FrostGlitter", gl[3]))
            else:
                if runs_b is not None:
                    ru = first("WFX_FluidRuns"); near.append((runs_b[b], ru[1], ru[2], "WFX_FluidRuns"))
                if "WFX_SlushSnow" in p:   # a few lumps, kept as they are
                    wh = p["WFX_SlushSnow"]; near.append((wh[0], wh[1], wh[2], "WFX_SlushSnow")); far.append(near[-1])
            write_object(out, d, title, near, far=far)
            report[d] = (old, sum(len(x[0]) for x in near))
    return report


if __name__ == "__main__":
    import make_objects
    misc, out = sys.argv[1], sys.argv[2]
    rep = lighten(misc, out, make_objects.write_object, make_objects.glitter)
    tot = {}
    for d, (a, b) in rep.items():
        k = "_".join(d.split("_")[1:4]); o, n = tot.get(k, (0, 0)); tot[k] = (o + a, n + b)
    for k, (a, b) in sorted(tot.items()): print(f"{k:24s} {a:8d} -> {b:6d} triangles (near model, all 4 bands)")
