"""Starting profiles for aircraft we have drawings for but haven't flown yet.

Every effect position is carried over from an aircraft whose positions were checked in the sim (the master file's
Fenix A320 positions, or the PMDG 737-800's own), by mapping it onto the new aircraft's drawing:
  - on the wing: same fraction of the span and of the local chord, same height above the wing
  - on the fuselage: same fraction of the length, same place on the cross-section
  - on the engine: same place relative to the nacelle (intake lip to nozzle, and its radius)
Then the points the editor knows (wingtip, flaps, leading edge, APU, pylon, engine) are put exactly where the drawing
says they belong. Gear and ground come from the aircraft's own flight model / GSX config files.
These are starting points to check with the test dots, not checked positions."""
import os, re, sys, math
HERE = os.path.dirname(os.path.abspath(__file__)); sys.path.insert(0, HERE)
from geom import airbus, b738, b37m, b777, a350, l1011, ideal_airbus, ideal_b738, ideal_b37m, ideal_b777, ideal_a350, ideal_l1011, mirror
APP = os.path.normpath(os.path.join(HERE, '..', '..'))
MASTER = os.path.normpath(os.path.join(APP, '..', 'VisualFX', 'visualfx.ini'))

# ---------------- ini ----------------
def parse(path):
    secs, order, cur = {}, [], None
    for raw in open(path, encoding='utf-8', newline='').read().split('\n'):
        line = raw.rstrip('\r').strip()
        if line.startswith('[') and line.endswith(']'):
            cur = line[1:-1]; secs.setdefault(cur, []); order.append(cur); continue
        if cur is None or not line or line.startswith('#') or line.startswith(';') or '=' not in line: continue
        k, v = line.split('=', 1); secs[cur].append((k.strip(), v.strip()))
    return secs, order
def get(secs, sec, key):
    for k, v in secs.get(sec, []):
        if k == key: return v
    return None
def eff(master, prof, sec, key):
    v = get(prof, sec, key) if prof else None
    if v is not None: return v
    s = sec
    for _ in range(8):
        v = get(master, s, key)
        if v is not None: return v
        p = get(master, s, 'preset')
        if not p: return None
        s = 'preset.' + p
    return None
vec = lambda s: [float(t) for t in s.split()]
fmt = lambda v: ' '.join(('%g' % round(x, 3)) for x in v)

# ---------------- geometry helpers (drawing frame: x aft of nose, h above ground, lat) ----------------
def poly(runs):
    pts = []
    for r in runs:
        for p in r:
            if not pts or pts[-1] != p: pts.append(p)
    return pts
def cross(pts, a, along):   # intersections of a closed polygon with line coord[along]==a; returns the other coords
    out = []; n = len(pts)
    for i in range(n):
        p, q = pts[i], pts[(i + 1) % n]
        if (p[along] - a) * (q[along] - a) <= 0 and p[along] != q[along]:
            t = (a - p[along]) / (q[along] - p[along]); out.append(p[1 - along] + t * (q[1 - along] - p[1 - along]))
    return out
class Frame:
    """an aircraft in the sim: its drawing plus where the model puts the gear and the ground"""
    def __init__(s, g, ideal, main_z, ground_y, eng=None):
        s.g, s.I, s.mz, s.gy = g, ideal, main_z, ground_y
        s.wing = poly(g['wing_top']); s.wf = poly(g['wing_front'])
        s.fx, s.fy, s.frx, s.fry = g['fus_front']
        s.span = g['span']; s.L = g['L']
        s.eng = eng or {'centre': ideal['engine_centre'], 'lip': ideal['intake_lip'][0], 'noz': ideal['nozzle'][0],
                        'top': ideal['engine_top'][1], 'bot': ideal['engine_bottom'][1]}
    def to_draw(s, w):   # world (lat left +, y up, z fwd) -> drawing
        return (s.g['main_x'] + (s.mz - w[2]), w[1] - s.gy, abs(w[0]))
    def to_world(s, d, sign=1):
        return [sign * d[2], s.gy + d[1], s.mz + s.g['main_x'] - d[0]]
    def le_te(s, lat):
        lat = min(max(lat, s.frx + 0.05), s.span * 0.985)
        xs = cross(s.wing, lat, 1)
        return min(xs), max(xs)
    def wing_h(s, lat):
        lat = min(max(lat, s.frx + 0.05), s.span * 0.93)
        hs = cross(s.wf, lat, 0)
        return (min(hs) + max(hs)) / 2
    def fus_h(s, x):   # crown and keel heights of the side outline at x
        hs = cross(poly(s.g['fus_side']), min(max(x, 0.05), s.L - 0.05), 0)
        return min(hs), max(hs)

def map_point(a, b, d):
    """drawing point d on aircraft a -> the same place on aircraft b"""
    x, h, lat = d
    if lat > a.frx + 0.3:   # on the wing
        la, ta = a.le_te(lat)
        sp = (lat - a.frx) / (a.span - a.frx); lat2 = b.frx + sp * (b.span - b.frx)
        lb, tb = b.le_te(lat2)
        c = (x - la) / max(ta - la, 0.3); k = min(max((tb - lb) / max(ta - la, 0.3), 0.8), 2.2)
        return (lb + c * (tb - lb), b.wing_h(lat2) + (h - a.wing_h(lat)) * k, lat2)
    # on the fuselage
    fx = x / a.L; x2 = fx * b.L
    ka, ca = a.fus_h(x); kb, cb = b.fus_h(x2)
    v = (h - ka) / max(ca - ka, 0.3)
    return (x2, kb + v * (cb - kb), lat / a.frx * b.frx)

def map_engine(a, b, o):
    """an engines-anchored offset on aircraft a (relative to its engine centre global) -> the same on b"""
    def nac(fr):
        e = fr.eng; return e['lip'], e['noz'], e['centre'][1], (e['top'] - e['bot']) / 2, e['centre'][2]
    la, na, ha, ra, lta = nac(a); lb, nb, hb, rb, ltb = nac(b)
    ca = a.to_draw(a.engine_world)   # the engine centre global as a drawing point
    p = (ca[0] - o[2], ca[1] + o[1], ca[2] - o[0])   # left engine: offset x points inboard (OutSign -1)
    u = (p[0] - la) / (na - la); v = (p[1] - ha) / ra; w = (p[2] - lta) / ra
    q = (lb + u * (nb - lb), hb + v * rb, ltb + w * rb)
    cb = b.to_draw(b.engine_world)
    return [cb[2] - q[2], q[1] - cb[1], cb[0] - q[0]]

# ---------------- the aircraft we copy from ----------------
master, _ = parse(MASTER)
def prof(name): return parse(os.path.join(APP, 'profiles', name + '.ini'))[0]
def gl(p, k): return float(get(p, 'globals', k))
def frame_from_profile(p, g, ideal):
    fr = Frame(g, ideal, gl(p, 'main_gear_z'), gl(p, 'ground_y'))
    fr.engine_world = [-gl(p, 'engine_x'), gl(p, 'engine_y'), gl(p, 'engine_z')]
    return fr
FNX = prof('fenix-a320-cfm-sharklets'); PMDG = prof('pmdg-737-800-ssw')
F_fnx = frame_from_profile(FNX, airbus('A320', 'sharklet', 'cfm'), ideal_airbus('A320', 'sharklet', 'cfm'))
F_pmdg = frame_from_profile(PMDG, b738('ssw'), ideal_b738('ssw'))

# ---------------- the new aircraft ----------------
FT = 0.3048
NEW = [
  dict(id='ifly-737-max8', name='iFly 737 MAX 8', type='iFly 737 MAX 8', g=b37m(), I=ideal_b37m(), drawing='b737-8', base=F_pmdg, base_prof=PMDG,
       match=['737-MAX8', 'iFly & MAX8', 'iFly & 737 MAX'], mz=-8.25 * FT, nose_z=43.60 * FT, gy=-11.7 * FT, mx=-9.35 * FT,
       flaps='5,10,15,30,40', flap_when=['v3>2.5 v3<3.5', 'v3>3.5 v3<4.5', 'v3>4.5 v3<5.5', 'v3>6.5 v3<7.5', 'v3>7.5'],
       src="iFly's flight_model.cfg (gear contact points, static height) and engines.cfg",
       notes=['Strakes: The LEAP-1B has none we draw, so the strake vortices are off.']),
  dict(id='pmdg-777-300er', name='PMDG 777-300ER', type='PMDG 777-300ER', g=b777('300er'), I=ideal_b777('300er'), drawing='b777-300er', base=F_pmdg, base_prof=PMDG,
       match=['777-300ER'], mz=-14.7 * FT, nose_z=87.7 * FT, gy=-4.45, mx=-5.49,
       flaps='5,15,20,25,30', flap_when=['v3>1.5 v3<2.5', 'v3>2.5 v3<3.5', 'v3>3.5 v3<4.5', 'v3>4.5 v3<5.5', 'v3>5.5'],
       src="PMDG's flight_model.cfg (gear) and gsx.cfg (engine and wingtip heights)",
       notes=['Strakes: The GE90 has none, so the strake vortices are off.', 'Flaps: Flap 1 has no vortex of its own (the editor has five flap slots).']),
  dict(id='pmdg-777f', name='PMDG 777F', type='PMDG 777F', g=b777('f'), I=ideal_b777('f'), drawing='b777-f', base=F_pmdg, base_prof=PMDG,
       match=['777F'], mz=-14.7 * FT, nose_z=70.3 * FT, gy=-4.45, mx=-5.49,
       flaps='5,15,20,25,30', flap_when=['v3>1.5 v3<2.5', 'v3>2.5 v3<3.5', 'v3>3.5 v3<4.5', 'v3>4.5 v3<5.5', 'v3>5.5'],
       src="PMDG's flight_model.cfg (gear) and gsx.cfg (engine and wingtip heights)",
       notes=['Strakes: The GE90 has none, so the strake vortices are off.', 'Flaps: Flap 1 has no vortex of its own (the editor has five flap slots).']),
  dict(id='inibuilds-a350-900', name='iniBuilds A350-900', type='iniBuilds A350-900', g=a350('900'), I=ideal_a350('900'), drawing='a350-900', base=F_fnx, base_prof=FNX,
       match=['A350-900', 'A359'], mz=79.46 * FT - 28.66, nose_z=79.46 * FT, gy=-4.85, mx=-5.0,
       flaps='1,2,3,FULL', flap_when=None,
       src="iniBuilds' flight_model.cfg (nose gear) and gsx.cfg (engine height); main gear from Airbus's published wheelbase",
       notes=['Strakes: Off until checked on the Trent XWB.', "Flaps: The Fenix lever positions (1, 2, 3, FULL); check that the A350's lever reads the same."]),
  dict(id='inibuilds-a350-1000', name='iniBuilds A350-1000', type='iniBuilds A350-1000', g=a350('1000'), I=ideal_a350('1000'), drawing='a350-1000', base=F_fnx, base_prof=FNX,
       match=['A350-1000', 'A35K'], mz=92.045 * FT - 32.48, nose_z=92.045 * FT, gy=-4.85, mx=-5.37,
       flaps='1,2,3,FULL', flap_when=None,
       src="iniBuilds' flight_model.cfg (nose gear) and gsx.cfg (engine height); main gear from Airbus's published wheelbase",
       notes=['Strakes: Off until checked on the Trent XWB.', "Flaps: The Fenix lever positions (1, 2, 3, FULL); check that the A350's lever reads the same."]),
  dict(id='inibuilds-l1011-500', name='iniBuilds L-1011-500 TriStar', type='iniBuilds L-1011-500 TriStar', g=l1011(), I=ideal_l1011(), drawing='l1011-500', base=F_fnx, base_prof=FNX,
       match=['L1011', 'L-1011', 'TriStar'], tip_ribs=True, mz=-2.81, nose_z=15.93, gy=-4.42, mx=-5.49, date='21 Dec 2026',
       flaps='10,14,18,22,33', flap_when=['v3>1.5 v3<2.5', 'v3>2.5 v3<3.5', 'v3>3.5 v3<4.5', 'v3>4.5 v3<5.5', 'v3>5.5'],
       src="iniBuilds' flight_model.cfg (ground, flap detents) and the gear and engine positions in their model",
       notes=['Centre engine: The tail engine (number 2) gets no engine effects yet - the effects cover the two wing engines.',
              'APU: Placed on the tail cone under the centre engine until checked in the sim.',
              'Strakes: The RB211 nacelle has none we draw, so the strake vortices are off.',
              'Flaps: Flap 4 has no vortex of its own (the editor has five flap slots: 10, 14, 18, 22, 33).']),
]

WING_LINE = ['wing_vapour_%d' % i for i in range(1, 13)]
FLAPS = ['flap_vortex', 'flap_vortex_2', 'flap_vortex_3', 'flap_vortex_4', 'flap_vortex_5']
FLAP_PTS = ['flap_end', 'flap_2', 'flap_3', 'flap_4', 'flap_5']

def build(n):
    g, I = n['g'], n['I']
    T = Frame(g, I, n['mz'], n['gy'])
    ec = I['engine_centre']
    T.engine_world = T.to_world(ec)
    ex, ey, ez = -T.engine_world[0], T.engine_world[1], T.engine_world[2]
    out = []
    W = out.append
    W('# %s: a starting profile, not yet checked in the sim.' % n['name'])
    W('# Gear and ground from %s; everything else carried over from' % n['src'])
    W('# %s and placed on our own drawing of the aircraft. Check it with the test dots, then save a corrected copy.' %
      ('the PMDG 737-800 (checked in the sim)' if n['base'] is F_pmdg else 'the Fenix A320 (checked in the sim)'))
    W('[profile]'); W('name=' + n['name']); W('type=' + n['type']); W('official=1'); W('version=0.1')
    W('note=Positions: A starting point from the drawing and the aircraft\'s own config files - not yet checked in the sim.')
    W('note=Engines: Read from the sim\'s own N1 (the Fenix-only value is swapped out).')
    for t in n['notes']:
        W('note=' + t)
    W('note=Wing snow and frost: Our own wing surface from the drawing (no tailplane yet) - check that it sits on the wing.')
    for m in n['match']: W('match=' + m)
    W('changes=v0.1: First version, from the drawing and the aircraft\'s config files (%s)' % n.get('date', '5 Dec 2026'))
    W('drawing=' + n['drawing']); W('')
    W('[globals]')
    for k, v in (('engine_x', ex), ('engine_y', ey), ('engine_z', ez), ('main_gear_x', n['mx']), ('main_gear_z', n['mz']),
                 ('nose_gear_z', n['nose_z']), ('ground_y', n['gy'])):
        W('%s=%g' % (k, round(v, 3)))
    W('var6=TURB ENG N1:1, Percent'); W('')
    W('[replace]')
    W('(L:A320_Sound:ENG_{e}_N1, Number) => (A:TURB ENG N1:{e}, Percent)')
    W('(L:A320_Sound:ENG_1_N1, Number) => (A:TURB ENG N1:1, Percent)'); W('')
    # stored points: engine shape, winglet
    top = I['engine_top'][1] - ec[1]; rad = ec[1] - I['engine_bottom'][1]
    tip = I['wingtip_top']; bot = I['wingtip_bottom']
    W('[points]'); W('flap_labels=' + n['flaps'])
    W('engine_radius=%g' % round(rad, 2)); W('engine_top_h=%g' % round(top, 2))
    W('intake_z=%g' % round(ec[0] - I['intake_lip'][0], 2)); W('nozzle_z=%g' % round(ec[0] - I['nozzle'][0], 2))
    W('winglet_h=%g' % round(tip[1] - bot[1], 2)); W('winglet_dx=%g' % round(bot[2] - tip[2], 2)); W('winglet_dz=%g' % round(tip[0] - bot[0], 2))
    W('')
    # every positioned effect: from the profile we copy (if it set it) or the master file (Fenix positions)
    done = {}
    for sec in [s for s in master if s.startswith('effect.') and get(master, s, 'offset') is not None or (s.startswith('effect.') and eff(master, None, s, 'offset'))]:
        name = sec[7:]
        if name.startswith('mark_'): continue
        at = (eff(master, n['base_prof'], sec, 'at') or 'ref').strip()
        own = get(n['base_prof'], sec, 'offset')
        src = n['base'] if own is not None else F_fnx
        srcp = n['base_prof'] if own is not None else FNX
        off = own if own is not None else (get(FNX, sec, 'offset') or eff(master, None, sec, 'offset'))
        if off is None: continue
        o = vec(off)
        if at == 'sides' or at == 'ref':
            d = src.to_draw(o)
            if name in WING_LINE: d = (d[0], d[1] - 0.5, d[2])          # the app lifts wing vapour 0.5 m; map what you see
            q = map_point(src, T, d)
            if name in WING_LINE: q = (q[0], q[1] + 0.5, q[2])
            w = T.to_world(q, -1 if o[0] < 0 else 1)
            if at == 'ref' and abs(o[0]) < 1e-6: w[0] = 0
            done[name] = w
        elif at == 'engines':
            if own is None and get(FNX, sec, 'offset') is None: continue   # master's own engine offsets: keep (relative)
            done[name] = map_engine(src, T, o)
        # mains / nose: relative to the gear, keep the master's
    # the points the editor knows go exactly where the drawing says
    side = lambda p: T.to_world(p)
    done['wingtip_vortex'] = done['wingtip_vortex_near'] = side(I['wingtip_top'])
    if n.get('tip_ribs'):   # no winglet: the ribs ride with the tip vortex
        done['wingtip_vortex_ribs'] = side(I['wingtip_top'])
    for e, pid in zip(FLAPS, FLAP_PTS):
        if pid in I: done[e] = side(I[pid])
    done['flap_vortex_near'] = side(I['flap_end'])
    for e in FLAPS:   # the ribs ride with their vortex
        if e in done and e + '_ribs' in done: done[e + '_ribs'] = list(done[e])
    a0 = side(I['le_inner']); a1 = side(I['le_outer'])
    for i, e in enumerate(WING_LINE):
        t = i / (len(WING_LINE) - 1); done[e] = [a0[k] + (a1[k] - a0[k]) * t for k in range(3)]; done[e][1] += 0.5
    done['apu_steam'] = side(I['apu'])
    pw = side(I['pylon_top']); done['pylon_vapour'] = [(-ex) - pw[0], pw[1] - ey, pw[2] - ez]
    for name in sorted(done):
        W('[effect.%s]' % name); W('offset=' + fmt(done[name]))
        if name in ('strake_vortex', 'strake_vortex_out'): W('on=0')
        W('')
    for e in ('strake_vortex', 'strake_vortex_out'):
        if e not in done: W('[effect.%s]' % e); W('on=0'); W('')
    if n['flap_when']:
        # flap conditions (lever positions) for this aircraft
        for e, cond in zip(FLAPS, n['flap_when']):
            for s in (e, e + '_ribs'):
                W('[effect.%s]' % s); W('when=air humid %s agl<2500 ias>85' % cond); W('')
    return '\n'.join(out).rstrip() + '\n'

if __name__ == '__main__':
    outdir = sys.argv[1] if len(sys.argv) > 1 else os.path.join(APP, 'profiles')
    only = sys.argv[2:]
    for n in NEW:
        if only and n['id'] not in only: continue
        open(os.path.join(outdir, n['id'] + '.ini'), 'w', newline='').write(build(n))
        print('wrote', n['id'])
