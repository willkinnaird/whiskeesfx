"""Builds the Community package 'z-whiskeesfx-aerofx-fenix': snow lying on the Fenix wings.

Adds our part 'Part_Snow_Wings_A3xx' to each Fenix exterior (Function_Exterior_*/config/attached_objects.cfg is
copied from Fenix with one [sim_attachment.N] added - our package loads after Fenix's, so its copy is the one used).
usage: make_package.py <fenix 319-321 attachments dir with the 8 original attached_objects.cfg> <snow gltf dir> <out>
"""
import json, os, re, shutil, sys, time

PKG = "z-whiskeesfx-aerofx-fenix"
# shown when it's snowing (precip state bit 8) below +1 C, on the ground, below 90 kt; L:WFX_SNOW_FORCE = 1 shows it any time (testing)
CODE = ("(A:AMBIENT TEMPERATURE, Celsius) 1 &lt; (A:AMBIENT PRECIP STATE, Number) 8 &amp; 0 &gt; and "
        "(A:SIM ON GROUND, Bool) and (A:GROUND VELOCITY, Knots) 90 &lt; and (L:WFX_SNOW_FORCE, Number) 0 &gt; or")

def snow_xml(t):
    return f'''<?xml version="1.0" encoding="utf-8"?>
<ModelInfo>
	<LODS>
		<LOD minSize="0" ModelFile="WFX_Snow_Wings_{t}.gltf"/>
	</LODS>
	<Behaviors Version="2" Revision="0">
		<Component ID="WFX_Snow_Wings" Node="WFX_Snow_Wings">
			<Visibility>
				<Parameter>
					<Code>{CODE}</Code>
				</Parameter>
			</Visibility>
		</Component>
	</Behaviors>
</ModelInfo>
'''

def main(src, snowdir, out):
    root = os.path.join(out, PKG)
    shutil.rmtree(root, ignore_errors=True)
    base = os.path.join(root, "SimObjects", "Airplanes", "FNX_32X", "attachments")
    for t in ("A319", "A321"):
        d = os.path.join(base, "whiskeesfx", f"Part_Snow_Wings_{t}")
        os.makedirs(os.path.join(d, "model"))
        open(os.path.join(d, "attachment.cfg"), "w", newline="\r\n").write("[VERSION]\nmajor = 1\nminor = 0\n")
        open(os.path.join(d, "model", "Snow.xml"), "w", newline="\r\n").write(snow_xml(t))
        for ext in ("gltf", "bin"):
            shutil.copy(os.path.join(snowdir, f"WFX_Snow_Wings_{t}.{ext}"), os.path.join(d, "model"))
    for fn in sorted(os.listdir(src)):
        if not fn.startswith("Function_Exterior_A3"): continue
        t = fn.split("_")[2]                       # A319 / A321
        cfg = open(os.path.join(src, fn, "config", "attached_objects.cfg"), encoding="utf-8-sig").read().replace("\r\n", "\n")
        nxt = max(int(n) for n in re.findall(r"\[sim_attachment\.(\d+)\]", cfg)) + 1
        cfg = cfg.rstrip("\n") + f'''

; WhiskeesFX AeroFX: snow lying on the wings (z-whiskeesfx-aerofx-fenix)
[sim_attachment.{nxt}]
attachment_root = "SimObjects/Airplanes/FNX_32X/attachments/whiskeesfx/Part_Snow_Wings_{t}"
attachment_file = "model/Snow.xml"
attach_to_model = "exterior"
attach_to_model_minsize = 0
attach_to_node = "Attach_Wings"
alias = "WFX_Snow_Wings"
'''
        d = os.path.join(base, "fnx", fn, "config"); os.makedirs(d)
        open(os.path.join(d, "attached_objects.cfg"), "w", newline="\r\n").write(cfg)
    # layout.json + manifest.json
    files = []
    ft = int((time.time() + 11644473600) * 1e7)
    for dp, _, fs in os.walk(root):
        for f in fs:
            p = os.path.join(dp, f); rel = os.path.relpath(p, root).replace(os.sep, "/")
            files.append({"path": rel, "size": os.path.getsize(p), "date": ft})
    files.sort(key=lambda e: e["path"])
    json.dump({"content": files}, open(os.path.join(root, "layout.json"), "w"), indent=2)
    total = sum(e["size"] for e in files)
    json.dump({"dependencies": [], "content_type": "MISC", "title": "WhiskeesFX AeroFX - Fenix snow on the wings",
               "manufacturer": "", "creator": "WhiskeesFX", "package_version": "0.1.0", "minimum_game_version": "1.9.24",
               "minimum_compatibility_version": "9.21.0.251", "export_type": "Community", "builder": "Microsoft Flight Simulator 2024",
               "package_order_hint": "CUSTOM_SIMOBJECTS", "release_notes": {"neutral": {"LastUpdate": "", "OlderHistory": ""}},
               "total_package_size": f"{total:020d}"}, open(os.path.join(root, "manifest.json"), "w"), indent=2)
    print(root, len(files), "files")

if __name__ == "__main__":
    main(*sys.argv[1:])
