"""PMDG 737-800 wing top surface for the snow / frost / de-icing objects, built by us (the PMDG model is encrypted and
never used): the planform comes from the positions checked in the sim with the app's test dots (4 Dec 2026), the
section shape from a typical airliner wing's top surface.

Coordinates are the aircraft's (the same as the effects): +x left, +y up, +z forward, metres from the reference point.
"""
import numpy as np

# Leading edge, from the 'Leading edge inner/outer' dots. The app draws those dots 0.5 m below the stored wing vapour
# offsets (offset_adjust), and they were placed on the real leading edge, so the edge is the stored value - 0.5 m.
LE_IN = (2.0, 0.396 - 0.5, 1.471)
LE_OUT = (17.2, 1.619 - 0.5, -6.814)
# Trailing edge (clean wing): straight across inboard to the planform kink, then swept out to the tip.
# Kink and tip from the flap 5 dot (10.45, -6.4: flaps just out, so the clean edge ~0.15 m ahead) and the winglet
# root dot (17.2, 1.3, -8.3: where the winglet meets the wing at its trailing edge).
TE_KINK_X = 6.3
TE = [(1.9, -4.9), (TE_KINK_X, -4.9), (17.2, -8.3)]
ROOT_X, TIP_X = 1.9, 17.2   # fuselage side .. winglet root

# Top surface above the chord line's front point, as a fraction of chord, against the fraction of chord back from the
# leading edge (0 .. 1). Median of an airliner wing's measured top surface between 3 and 14 m out.
S = np.linspace(0, 1, 21)
YC = np.array([0.000, 0.021, 0.030, 0.035, 0.038, 0.039, 0.040, 0.040, 0.039, 0.037, 0.035, 0.032, 0.029, 0.025,
               0.020, 0.015, 0.011, 0.005, -0.002, -0.010, -0.020])
THICK = 1.0   # scale on YC (thicker or flatter section), tuned in the sim if needed

# 15 Dec: the 737's wing is far more curved than the A320's (snow sank into it even raised 10 cm). Use Boeing's own 737
# sections instead (UIUC airfoil database: b737a root, b737b and b737c midspan, b737d outboard - upper surfaces), as
# height above the leading-edge point, blended along the span.
_B737 = {
    'a': [(0, .0177), (.0023, .0309), (.005, .0372), (.0076, .0415), (.0143, .0499), (.0249, .0582), (.0495, .073), (.074, .0814),
          (.099, .0866), (.153, .0907), (.1961, .0905), (.2504, .0887), (.3094, .0858), (.352, .0833), (.3919, .0804), (.4477, .0756),
          (.5034, .0696), (.5593, .0626), (.5965, .0575), (.6488, .0498), (.8351, .0224), (.9109, .0132), (1, .0003)],
    'b': [(0, .0088), (.0026, .0198), (.0047, .0236), (.0075, .0275), (.0129, .0332), (.0229, .0408), (.053, .0552), (.0736, .0613),
          (.0996, .0666), (.1513, .0728), (.208, .0756), (.25, .0761), (.2972, .0756), (.3602, .0734), (.4075, .0705), (.4547, .0667),
          (.5101, .0614), (.5525, .0567), (.6001, .0512), (.7003, .0388), (.8266, .0233), (.9021, .0142), (1, .0004)],
    'c': [(0, 0), (.0019, .0057), (.006, .0105), (.0078, .012), (.0129, .0157), (.0237, .0218), (.0505, .0324), (.0794, .0402),
          (.0975, .0441), (.1511, .0524), (.2036, .0576), (.25, .0606), (.2964, .0623), (.3468, .0629), (.399, .0625), (.4447, .0608),
          (.4904, .0597), (.5486, .0529), (.6091, .047), (.6571, .0422), (.8741, .0183), (.947, .0076), (1, .0005)],
    'd': [(0, 0), (.0025, .007), (.005, .01), (.0075, .0123), (.0125, .016), (.025, .0232), (.05, .0335), (.075, .041), (.1, .0468),
          (.15, .0549), (.2, .0606), (.25, .0643), (.3, .0662), (.35, .0678), (.4, .0678), (.45, .0668), (.5, .0646), (.55, .0611),
          (.6, .0563), (.7, .0437), (.8, .0291), (.9, .0145), (1, .0008)],
}
def _sec(k):
    p = np.array(_B737[k]); return np.interp(S_FINE, p[:, 0], p[:, 1] - p[0, 1])   # height above the LE point
S_FINE = np.linspace(0, 1, 101)
# where along the span (fraction root -> tip) each section sits: root, the trailing-edge kink, mid outer wing, tip
B737_SECTIONS = [(0.0, _sec('a')), (0.29, _sec('b')), (0.63, _sec('c')), (1.0, _sec('d'))]

def section(frac, s):
    """height above the leading edge (fraction of chord) of a 737 section frac of the way root -> tip, s back from the LE"""
    fr = [f for f, _ in B737_SECTIONS]; frac = float(np.clip(frac, 0, 1))
    i = max(0, min(len(fr) - 2, int(np.searchsorted(fr, frac, side='right')) - 1))
    t = (frac - fr[i]) / (fr[i + 1] - fr[i])
    prof = B737_SECTIONS[i][1] * (1 - t) + B737_SECTIONS[i + 1][1] * t
    return np.interp(s, S_FINE, prof)


def le(x):
    t = (x - LE_IN[0]) / (LE_OUT[0] - LE_IN[0])
    return LE_IN[1] + (LE_OUT[1] - LE_IN[1]) * t, LE_IN[2] + (LE_OUT[2] - LE_IN[2]) * t


def te_z(x):
    xs, zs = zip(*TE)
    return np.interp(x, xs, zs)


def top(x, s):
    """(y, z) of the top surface at span x, s of the way back from the leading edge"""
    yl, zl = le(x)
    c = zl - te_z(x)
    frac = (x - ROOT_X) / (TIP_X - ROOT_X)
    return yl + c * THICK * section(frac, s), zl - c * s


def wing_triangles(dx=0.1, ds=0.02):
    """upper-surface triangles (N,3,3) of both wings"""
    xs = np.arange(ROOT_X, TIP_X + 1e-9, dx)
    ss = np.arange(0, 1 + 1e-9, ds)
    P = np.empty((len(xs), len(ss), 3))
    for i, x in enumerate(xs):
        y, z = top(x, ss)
        P[i, :, 0], P[i, :, 1], P[i, :, 2] = x, y, z
    a, b, c, d = P[:-1, :-1], P[1:, :-1], P[1:, 1:], P[:-1, 1:]
    T = np.concatenate([np.stack([a, b, c], 2).reshape(-1, 3, 3), np.stack([a, c, d], 2).reshape(-1, 3, 3)])
    M = T.copy(); M[:, :, 0] *= -1; M = M[:, ::-1]   # the other wing (mirror, keep the faces pointing up)
    return np.concatenate([T, M])
