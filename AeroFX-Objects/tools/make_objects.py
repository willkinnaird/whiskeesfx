"""SDK project 'whiskeesfx-aerofx-objects': snow lying on the Fenix A32x wings as our OWN static objects.

The VisualFX module spawns them through SimConnect and moves them onto the aircraft every frame, so nothing is added to
or copied from the aircraft. The sheet is our own mesh (make_snow.py samples only the height of the wing's top surface),
placed in the aircraft's coordinates: the Fenix wings hang off 'Attach_Wings', 0.625 m up and 3.903 m back.
usage: make_objects.py <fenix A319 wing LOD02 gltf> <fenix A321 wing LOD02 gltf> <out project dir>
"""
import json, os, shutil, sys, uuid
import numpy as np
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "..", "AeroFX-Fenix", "tools"))
from make_snow_patches import build   # smooth streaky patches (29 Nov), was make_snow.build (one sheet)

ATTACH_WINGS = (0.0, 0.625, -3.903)

def obj(src, out, t):
    name = f"WFX_Snow_Wings_{t}"
    d = os.path.join(out, "PackageSources", "SimObjects", "Misc", name)
    m = os.path.join(d, "model"); os.makedirs(m, exist_ok=True)
    build(src, src[:-5] + ".bin", m, name)
    gp = os.path.join(m, name + ".gltf"); g = json.load(open(gp)); b = bytearray(open(os.path.join(m, name + ".bin"), "rb").read())
    n = g["accessors"][0]["count"]
    P = np.frombuffer(bytes(b[:n*12]), np.float32).reshape(-1, 3) + np.array(ATTACH_WINGS, np.float32)
    b[:n*12] = P.astype(np.float32).tobytes()
    open(os.path.join(m, name + ".bin"), "wb").write(bytes(b))
    g["accessors"][0]["min"] = P.min(0).tolist(); g["accessors"][0]["max"] = P.max(0).tolist()
    g["materials"][0].update({"alphaMode": "OPAQUE", "doubleSided": False})   # a solid covering
    g["meshes"][0]["primitives"][0]["attributes"].pop("COLOR_0", None)
    json.dump(g, open(gp, "w"), indent=1)
    w = lambda p, txt: open(p, "w", newline="\r\n").write(txt)
    w(os.path.join(m, "model.cfg"), "[models]\nnormal=Snow.xml\n")
    w(os.path.join(m, "Snow.xml"), f'<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo version="1.1" guid="{{{str(uuid.uuid5(uuid.NAMESPACE_URL, "whiskeesfx/"+name)).upper()}}}">\n\t<LODS>\n\t\t<LOD minSize="0" ModelFile="{name}.gltf"/>\n\t</LODS>\n</ModelInfo>\n')
    w(os.path.join(d, "sim.cfg"), f'''[Version]
major=1
minor=0

[General]
category="StaticObject"
object_class="Misc"
DistanceToNotAnimate=1000

[Surface]
; never collides with anything - it sits on the user's own wing
IgnoreObjectsCollision=1

[fltsim.0]
title=WhiskeesFX Snow Wings {t}
model=""
texture=""
''')
    return name

def main(a319, a321, out):
    shutil.rmtree(os.path.join(out, "PackageSources"), ignore_errors=True)
    names = [obj(a319, out, "A319"), obj(a321, out, "A321")]
    groups = "".join(f'''		<AssetGroup Name="{n}">
			<Type Version="1">SimObject</Type>
			<Flags>
				<FSXCompatibility>false</FSXCompatibility>
			</Flags>
			<AssetDir>PackageSources\\SimObjects\\Misc\\{n}\\</AssetDir>
			<OutputDir>SimObjects\\Misc\\{n}\\</OutputDir>
		</AssetGroup>
''' for n in names)
    os.makedirs(os.path.join(out, "PackageDefinitions"), exist_ok=True)
    open(os.path.join(out, "PackageDefinitions", "whiskeesfx-aerofx-objects.xml"), "w", newline="\r\n").write(f'''<?xml version="1.0" encoding="utf-8"?>
<AssetPackage Version="0.1.0">
	<ItemSettings>
		<ContentType>SCENERY</ContentType>
		<Title>WhiskeesFX AeroFX objects</Title>
		<Manufacturer/>
		<Creator>WhiskeesFX</Creator>
	</ItemSettings>
	<Flags>
		<VisibleInStore>false</VisibleInStore>
		<CanBeReferenced>true</CanBeReferenced>
	</Flags>
	<PackageOrderHint>CUSTOM_SIMOBJECTS</PackageOrderHint>
	<AssetGroups>
{groups}	</AssetGroups>
</AssetPackage>
''')
    open(os.path.join(out, "WhiskeesFX_AeroFX_Objects.xml"), "w", newline="\r\n").write('''<Project Version="2" Name="WhiskeesFX_AeroFX_Objects" FolderName="Packages">
	<OutputDirectory>.</OutputDirectory>
	<TemporaryOutputDirectory>_PackageInt</TemporaryOutputDirectory>
	<Packages>
		<Package>PackageDefinitions\\whiskeesfx-aerofx-objects.xml</Package>
	</Packages>
</Project>
''')
    open(os.path.join(out, "INSTALL-AEROFX-OBJECTS.bat"), "w", newline="\r\n").write(r'''@echo off
title WhiskeesFX AeroFX objects installer
rem Copies the built objects package (Dev Mode "Build All" output) into Community.
set "SRC=%~dp0Packages\whiskeesfx-aerofx-objects"
set "DST=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community\whiskeesfx-aerofx-objects"
if not exist "%SRC%\layout.json" (
  echo Built package not found: %SRC%
  echo Open WhiskeesFX_AeroFX_Objects.xml in Dev Mode and click Build All first.
  pause & exit /b 1
)
robocopy "%SRC%" "%DST%" /MIR /COPY:DAT /DCOPY:T /NFL /NDL /NJH /NJS /NP
if errorlevel 8 ( echo Copy failed. & pause & exit /b 1 )
echo Done: %DST%
echo Restart the sim (new Community packages only load at start-up).
pause
''')

if __name__ == "__main__":
    main(*sys.argv[1:])
