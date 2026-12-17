"""WhiskeesFX LightingFX sky traffic: where the far-off aircraft fly over the UK.

- Cruise (High_1 / High_2): a 30 km grid over the UK (land found from the traffic-signal data: a cell is used if
  any signal is within 30 km), 28,000-40,000 ft, random heading.
- Arrivals and departures (Mid): 3 per big airport, 25-45 km out, 10,000-20,000 ft.
- Heathrow's holding stacks (Stack): 2 levels each at Bovingdon, Lambourne, Biggin and Ockham, 7,000-15,000 ft.

Every copy also starts its loop at a random point (AutoPlay,Random in the model), so none move in step.

    python sky_places.py --signals ../data/wfx_uk_traffic_signals.csv --out <file.xml>
"""
import argparse, csv, math, random

GUID = {"High_1": "{5b0e7f3a-2c41-4d6e-8a90-3f7b1c2d4e02}", "High_2": "{5b0e7f3a-2c41-4d6e-8a90-3f7b1c2d4e03}",
        "Mid": "{5b0e7f3a-2c41-4d6e-8a90-3f7b1c2d4e04}", "Stack": "{5b0e7f3a-2c41-4d6e-8a90-3f7b1c2d4e05}"}
FT = 0.3048

AIRPORTS = {  # approximate reference points
    "EGLL": (51.4700, -0.4543), "EGKK": (51.1481, -0.1903), "EGSS": (51.8850, 0.2350), "EGGW": (51.8747, -0.3683),
    "EGLC": (51.5053, 0.0553), "EGCC": (53.3537, -2.2750), "EGBB": (52.4539, -1.7480), "EGPH": (55.9500, -3.3725),
    "EGPF": (55.8719, -4.4331), "EGNX": (52.8311, -1.3281), "EGGD": (51.3827, -2.7191), "EGNT": (55.0375, -1.6917),
    "EGGP": (53.3336, -2.8497), "EGAA": (54.6575, -6.2158), "EGPD": (57.2019, -2.1978), "EGNM": (53.8659, -1.6606),
    "EGFF": (51.3967, -3.3433), "EGHI": (50.9503, -1.3568), "EGMC": (51.5714, 0.6956), "EGPK": (55.5094, -4.5867),
}
STACKS = {"BNN": (51.726, -0.550), "LAM": (51.646, 0.152), "BIG": (51.331, 0.035), "OCK": (51.305, -0.447)}


def km(a, b):
    dy = (a[0] - b[0]) * 111.2
    dx = (a[1] - b[1]) * 111.2 * math.cos(math.radians((a[0] + b[0]) / 2))
    return math.hypot(dx, dy)


def move(lat, lon, brg, d_m):
    r = 6371000.0
    return (lat + math.degrees(d_m * math.cos(math.radians(brg)) / r),
            lon + math.degrees(d_m * math.sin(math.radians(brg)) / (r * math.cos(math.radians(lat)))))


def land_cells(signals_csv, step_km=30.0, reach_km=30.0):
    pts = [(float(r["lat"]), float(r["lon"])) for r in csv.DictReader(open(signals_csv, newline=""))]
    coarse = {}
    for la, lo in pts:  # bucket signals by 0.25 deg to make the reach test quick
        coarse.setdefault((round(la * 4), round(lo * 4)), (la, lo))
    reps = list(coarse.values())
    cells = []
    la = 49.9
    while la < 61.0:
        dlon = step_km / (111.2 * math.cos(math.radians(la)))
        lo = -8.3
        while lo < 2.0:
            if any(abs(p[0] - la) < 0.4 and km(p, (la, lo)) < reach_km for p in reps):
                cells.append((la, lo))
            lo += dlon
        la += step_km / 111.2
    return cells


def places(signals_csv, seed=2026):
    rnd = random.Random(seed)
    out = []
    for la, lo in land_cells(signals_csv):
        la += rnd.uniform(-0.1, 0.1); lo += rnd.uniform(-0.15, 0.15)
        out.append(("High_1" if rnd.random() < 0.5 else "High_2", la, lo, rnd.uniform(28000, 40000) * FT, rnd.uniform(0, 360)))
    for code, (la, lo) in AIRPORTS.items():
        for _ in range(3):
            p = move(la, lo, rnd.uniform(0, 360), rnd.uniform(25000, 45000))
            out.append(("Mid", p[0], p[1], rnd.uniform(10000, 20000) * FT, rnd.uniform(0, 360)))
    for code, (la, lo) in STACKS.items():
        hdg = rnd.uniform(0, 360)
        for ft in (rnd.uniform(7000, 10000), rnd.uniform(11000, 15000)):
            out.append(("Stack", la, lo, ft * FT, hdg))
    return out


def scenery_xml(pl):
    lines = ['<?xml version="1.0" encoding="utf-8"?>',
             '<!-- WhiskeesFX LightingFX sky traffic: far-off aircraft lights over the UK (made by tools/sky_places.py). -->',
             '<FSData version="9.0">']
    for kind, la, lo, alt, hdg in pl:
        lines.append(f'\t<SceneryObject lat="{la:.6f}" lon="{lo:.6f}" alt="{alt:.0f}" pitch="0" bank="0" heading="{hdg:.1f}" '
                     'altitudeIsAgl="FALSE" imageComplexity="SPARSE" snapToGround="FALSE" snapToNormal="FALSE">')
        lines.append(f'\t\t<LibraryObject name="{GUID[kind]}" scale="1.0"/>')
        lines.append('\t</SceneryObject>')
    lines.append('</FSData>')
    return "\n".join(lines) + "\n"


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--signals", required=True)
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    pl = places(a.signals)
    open(a.out, "w", newline="\r\n").write(scenery_xml(pl))
    from collections import Counter
    print(len(pl), dict(Counter(p[0] for p in pl)))
