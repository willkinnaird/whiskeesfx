#!/usr/bin/env python3
"""LightingFX: add police cars to MSFS 2024 road traffic without losing the default cars.

A Living World config replaces a region's whole FreewayTraffic list (it is not merged), so ours must contain the
default list too. Get the default list once, in Developer Mode:

  1. Tools > Virtual File System > Browse, filter "LivingWorld" (or "lwcfg"), export the default *.spb.
  2. Decompile it: spb2xml24 (github.com/vectorial287/spb2xml24) -> default_lwcfg.xml
  3. traffic_lwcfg.py --default default_lwcfg.xml --out <project>/PackageSources/LivingWorld_Config/WFX_LWcfg.xml

Every FreewayTraffic list is copied as it is, plus one entry for our police model weighted at --share of the
region's total (default 0.5 %: roughly one car in 200).
"""
import argparse, math, re, sys
import xml.etree.ElementTree as ET

POLICE = {"UK": "{3d9b0f6e-8a24-4c7d-b513-6e0a2f9c4b11}"}  # WFX_Police_Traffic_UK (light_models.py)


def merge(default_xml, model_guid, share=0.005, regions=None):
    root = ET.fromstring(default_xml)
    out = ET.Element("SimBase.Document")
    lw = ET.SubElement(out, "LivingWorld.LivingWorldSettings")
    n = 0
    for reg in root.iter("LivingWorldRegion"):
        rid = reg.get("RegionID")
        if regions and rid not in regions:
            continue
        fw = reg.find("FreewayTraffic")
        if fw is None or not fw.findall("ModelEntry"):
            continue
        entries = fw.findall("ModelEntry")
        if any((e.get("ModelID") or "").lower() == model_guid.lower() for e in entries):
            continue
        total = sum(max(0, int(e.get("EntryWeight", "1"))) for e in entries)
        w = max(1, int(round(total * share / (1 - share))))
        r = ET.SubElement(lw, "LivingWorldRegion", {k: v for k, v in reg.attrib.items()})
        f = ET.SubElement(r, "FreewayTraffic")
        for e in entries:
            ET.SubElement(f, "ModelEntry", {"ModelID": e.get("ModelID"), "EntryWeight": e.get("EntryWeight", "1")})
        ET.SubElement(f, "ModelEntry", {"ModelID": model_guid, "EntryWeight": str(w)})
        n += 1
    ET.indent(out, "\t")
    return '<?xml version="1.0" encoding="UTF-8"?>\n' + ET.tostring(out, encoding="unicode") + "\n", n


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--default", required=True, help="decompiled default Living World config (xml)")
    ap.add_argument("--out", required=True)
    ap.add_argument("--share", type=float, default=0.005)
    ap.add_argument("--regions", default="", help="e.g. A,B (blank = all)")
    ap.add_argument("--model", default=POLICE["UK"])
    a = ap.parse_args()
    xml, n = merge(open(a.default, encoding="utf-8-sig").read(), a.model, a.share,
                   set(filter(None, a.regions.split(","))) or None)
    if n == 0:
        sys.exit("No FreewayTraffic lists found in " + a.default)
    open(a.out, "w", encoding="utf-8", newline="\r\n").write(xml)
    print(f"{n} regions written to {a.out}")
