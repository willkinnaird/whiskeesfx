#!/usr/bin/env python3
"""LightingFX: OpenStreetMap traffic signals -> MSFS 2024 scenery placement XML (built to BGL by the SDK).

  osm_traffic_signals.py --bbox 51.28,-0.51,51.69,0.33 --out <project>/PackageSources/scenery/WFX_Signals_London.xml
  osm_traffic_signals.py --osm-json saved_overpass.json --out ...

Data: nodes tagged highway=traffic_signals (vehicle signals; pedestrian-only crossings are skipped unless
--crossings). Each signal gets one of the three UK traffic-light variants (light_models.py), picked from the node id so
neighbours don't change together. Each pole faces along its road (bearing from the road's neighbouring nodes) and
stands at the kerb, SIDE_M to the left of the road centre (UK drives on the left).

Licence: OSM data is ODbL. A scenery package built from it is a Produced Work: ship it with the notice
"Traffic signal positions © OpenStreetMap contributors (ODbL)" where users see it (package description, app page).
Overpass is for light use: big areas should come from a planet/Geofabrik extract run once on the dev PC, not from users.
"""
import argparse, json, math, sys, urllib.parse, urllib.request
from xml.sax.saxutils import quoteattr

VARIANTS = ["{7c1e3a52-5d0b-4f8e-9a61-1f2b7e4c9d01}", "{7c1e3a52-5d0b-4f8e-9a61-1f2b7e4c9d02}",
            "{7c1e3a52-5d0b-4f8e-9a61-1f2b7e4c9d03}"]
OVERPASS = "https://overpass-api.de/api/interpreter"


def query(bbox, crossings):
    s, w, n, e = bbox
    sel = f'node["highway"="traffic_signals"]({s},{w},{n},{e});'
    if crossings:
        sel += f'node["crossing"="traffic_signals"]({s},{w},{n},{e});'
    return f"[out:json][timeout:600];({sel})->.s;.s out body;way(bn.s)[highway];out skel geom;"


UK_QUERY = ('[out:json][timeout:900];area["ISO3166-1"="GB"][admin_level=2]->.uk;'
            'node["highway"="traffic_signals"](area.uk)->.s;.s out body;way(bn.s)[highway];out skel geom;')
SIDE_M = 4.5


def fetch(bbox, crossings):
    data = urllib.parse.urlencode({"data": query(bbox, crossings)}).encode()
    req = urllib.request.Request(OVERPASS, data=data, headers={"User-Agent": "WhiskeesFX-LightingFX/0.1"})
    with urllib.request.urlopen(req, timeout=180) as r:
        return json.load(r)


def bearing(a, b):
    (la1, lo1), (la2, lo2) = a, b
    y = math.sin(math.radians(lo2 - lo1)) * math.cos(math.radians(la2))
    x = math.cos(math.radians(la1)) * math.sin(math.radians(la2)) - math.sin(math.radians(la1)) * math.cos(math.radians(la2)) * math.cos(math.radians(lo2 - lo1))
    return math.degrees(math.atan2(y, x)) % 360


def offset(lat, lon, brg, d):
    r = 6371000.0
    return (lat + math.degrees(d * math.cos(math.radians(brg)) / r),
            lon + math.degrees(d * math.sin(math.radians(brg)) / (r * math.cos(math.radians(lat)))))


def road_headings(osm):
    """node id -> bearing of the road through it, from the first highway way that contains it."""
    h = {}
    for el in osm.get("elements", []):
        if el.get("type") != "way" or "geometry" not in el:
            continue
        ids, g = el["nodes"], [(p["lat"], p["lon"]) for p in el["geometry"] if p]
        if len(ids) != len(g) or len(g) < 2:
            continue
        for i, nid in enumerate(ids):
            if nid in h:
                continue
            a, b = g[max(i - 1, 0)], g[min(i + 1, len(g) - 1)]
            if a != b:
                h[nid] = bearing(a, b)
    return h


def signals(osm, crossings=False):
    heads = road_headings(osm)
    out = []
    for el in osm.get("elements", []):
        if el.get("type") != "node":
            continue
        t = el.get("tags", {})
        if t.get("highway") != "traffic_signals" and not (crossings and t.get("crossing") == "traffic_signals"):
            continue
        if t.get("traffic_signals") in ("blinker", "emergency", "ramp_meter", "level_crossing"):
            continue  # not a red/amber/green junction head
        hdg = heads.get(el["id"])
        if hdg is None:
            out.append((el["id"], el["lat"], el["lon"], 0.0))
        else:
            lat, lon = offset(el["lat"], el["lon"], hdg - 90, SIDE_M)   # kerb on the left of the way's direction
            out.append((el["id"], lat, lon, hdg))
    return out


def scenery_xml(sigs):
    lines = ['<?xml version="1.0" encoding="utf-8"?>',
             '<!-- WhiskeesFX LightingFX traffic lights. Positions (c) OpenStreetMap contributors, ODbL. -->',
             '<FSData version="9.0">']
    for nid, lat, lon, hdg in sigs:
        guid = VARIANTS[nid % len(VARIANTS)]
        lines.append(f'\t<SceneryObject displayName={quoteattr("signal " + str(nid))} lat="{lat:.7f}" lon="{lon:.7f}" '
                     f'alt="0.0" pitch="0" bank="0" heading="{hdg:.1f}" altitudeIsAgl="TRUE" imageComplexity="SPARSE" snapToGround="TRUE" snapToNormal="FALSE">')
        lines.append(f'\t\t<LibraryObject name="{guid}" scale="1.0"/>')
        lines.append('\t</SceneryObject>')
    lines.append('</FSData>')
    return "\r\n".join(lines) + "\r\n"


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--bbox", help="south,west,north,east")
    ap.add_argument("--osm-json", help="saved Overpass JSON instead of downloading")
    ap.add_argument("--crossings", action="store_true", help="include signal-controlled pedestrian crossings")
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    if a.osm_json:
        osm = json.load(open(a.osm_json, encoding="utf-8"))
    elif a.bbox:
        osm = fetch([float(v) for v in a.bbox.split(",")], a.crossings)
    else:
        sys.exit("give --bbox or --osm-json")
    sigs = signals(osm, a.crossings)
    open(a.out, "w", encoding="utf-8", newline="").write(scenery_xml(sigs))
    print(f"{len(sigs)} traffic signals -> {a.out}")


def signals_from_csv(path):
    """The compact CSV made in the browser from UK_QUERY (id,lat,lon,hdg,crossing): same output as signals()."""
    import csv
    out = []
    with open(path, newline="") as f:
        for r in csv.DictReader(f):
            lat, lon = float(r["lat"]), float(r["lon"])
            if r["hdg"]:
                hdg = float(r["hdg"])
                lat, lon = offset(lat, lon, hdg - 90, SIDE_M)
            else:
                hdg = 0.0
            out.append((int(r["id"]), lat, lon, hdg))
    return out
