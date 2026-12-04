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
    return yl + c * THICK * np.interp(s, S, YC), zl - c * s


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
