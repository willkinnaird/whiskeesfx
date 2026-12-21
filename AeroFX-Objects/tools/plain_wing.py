"""Wing top surfaces for the snow / frost / de-icing objects on aircraft whose models we never open (iFly 737 MAX 8,
PMDG 777, iniBuilds A350 and TriStar): built from our own drawings of the aircraft (App/tools/drawings/geom.py, from the
manufacturers' published dimensions) and placed in each aircraft's coordinates with its WhiskeesFX profile's gear
and ground positions (from the aircraft's own config files) - the same frame the effects use.

Coordinates: +x left, +y up, +z forward, metres from the aircraft's reference point.
"""
import os, sys, re
import numpy as np
HERE = os.path.dirname(os.path.abspath(__file__))
DRAW = os.path.normpath(os.path.join(HERE, '..', '..', 'App', 'tools', 'drawings'))
PROFILES = os.path.normpath(os.path.join(HERE, '..', '..', 'App', 'profiles'))
sys.path.insert(0, DRAW)
import geom
from b737_wing import S, YC, section   # A320-type section; the 737 MAX uses Boeing's own 737 sections

def poly(runs):
    pts = []
    for r in runs:
        for p in r:
            if not pts or pts[-1] != p: pts.append(p)
    return pts

def cross(pts, a, along):
    out = []
    for i in range(len(pts)):
        p, q = pts[i], pts[(i + 1) % len(pts)]
        if (p[along] - a) * (q[along] - a) <= 0 and p[along] != q[along]:
            t = (a - p[along]) / (q[along] - p[along]); out.append(p[1 - along] + t * (q[1 - along] - p[1 - along]))
    return out

def globals_of(profile):
    g = {}
    sec = None
    for line in open(os.path.join(PROFILES, profile + '.ini'), encoding='utf-8'):
        line = line.strip()
        if line.startswith('['): sec = line[1:-1]; continue
        if sec == 'globals' and '=' in line:
            k, v = line.split('=', 1)
            try: g[k.strip()] = float(v)
            except ValueError: pass
    return g

# variant -> (drawing, profile whose coordinates we use, root lateral, last lateral before the winglet / tip curl)
VARIANTS = {
    'B37M': (lambda: geom.b37m(), 'ifly-737-max8', 1.93, 16.9),
    'B777': (lambda: geom.b777('300er'), 'pmdg-777-300er', 3.15, 32.2),   # the 777F has the same wing in the same place
    'A350': (lambda: geom.a350('900'), 'inibuilds-a350-900', 3.03, 30.9),  # so has the A350-1000
    'L101': (lambda: geom.l1011(), 'inibuilds-l1011-500', 3.4, 24.6),      # clear of the belly fairing; rounded tip
}
YC_MAX = float(np.max(YC))

def frame(variant):
    mk, prof, root, tip = VARIANTS[variant]
    g = mk(); G = globals_of(prof)
    wing, front = poly(g['wing_top']), poly(g['wing_front'])
    # top of the wing seen head-on, as a straight dihedral line fitted clear of the root fairing and the tip device
    ls = np.linspace(root + 1.0, tip - 1.5, 25)
    fit = np.polyfit(ls, [max(cross(front, l, 0)) for l in ls], 1)
    def at(lat):
        xs = cross(wing, lat, 1)
        le_x, te_x = min(xs), max(xs); top = float(np.polyval(fit, lat))
        c = te_x - le_x
        return le_x, te_x, top - YC_MAX * c   # leading edge, trailing edge (drawing x), chord-line height
    to_z = lambda x: G['main_gear_z'] + g['main_x'] - x
    to_y = lambda h: G['ground_y'] + h
    return at, to_z, to_y, root, tip

def wing_triangles(variant, dx=None, ds=None):
    at, to_z, to_y, root, tip = frame(variant)
    big = variant in ('B777', 'A350', 'L101')   # 5 Dec: the widebody wings at the 737's mesh spacing are 10x as heavy
    dx = dx or (0.3 if big else 0.15); ds = ds or (0.03 if big else 0.02)
    xs = np.arange(root, tip + 1e-9, dx); ss = np.arange(0, 1 + 1e-9, ds)
    P = np.empty((len(xs), len(ss), 3))
    for i, lat in enumerate(xs):
        le_x, te_x, h0 = at(lat); c = te_x - le_x
        P[i, :, 0] = lat
        if variant == 'B37M':   # 15 Dec: Boeing's 737 sections (much more curved), from the leading-edge point
            frac = (lat - root) / (tip - root)
            top = h0 + YC_MAX * c                       # top of the wing seen head-on (the drawing)
            sec = section(frac, ss)
            P[i, :, 1] = to_y(top - c * float(np.max(section(frac, np.linspace(0, 1, 101)))) + c * sec)
        else:
            P[i, :, 1] = to_y(h0 + c * np.interp(ss, S, YC))
        P[i, :, 2] = to_z(le_x + c * ss)
    a, b, c_, d = P[:-1, :-1], P[1:, :-1], P[1:, 1:], P[:-1, 1:]
    T = np.concatenate([np.stack([a, b, c_], 2).reshape(-1, 3, 3), np.stack([a, c_, d], 2).reshape(-1, 3, 3)])
    M = T.copy(); M[:, :, 0] *= -1; M = M[:, ::-1]
    return np.concatenate([T, M])

def ranges(variant):
    """surface_patches range for make_objects: root lateral, tip lateral, z range"""
    T = wing_triangles(variant)
    z = T[:, :, 2]
    _, _, _, root, tip = frame(variant)
    return {'root_x': root, 'xr': tip + 0.1, 'zr': (float(z.min()) - 0.5, float(z.max()) + 0.5)}

if __name__ == '__main__':
    for v in VARIANTS:
        T = wing_triangles(v); r = ranges(v)
        print(v, len(T), 'triangles; x', T[:, :, 0].min().round(2), T[:, :, 0].max().round(2), 'y', T[:, :, 1].min().round(2), T[:, :, 1].max().round(2), 'z', r['zr'])
