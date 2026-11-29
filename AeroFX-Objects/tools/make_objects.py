"""SDK project 'whiskeesfx-aerofx-objects': snow lying on the Fenix A32x wings as our OWN static objects.

The VisualFX module spawns them through SimConnect and moves them onto the aircraft every frame, so nothing is added to
or copied from the aircraft. The sheet is our own mesh (make_snow.py samples only the height of the wing's top surface),
placed in the aircraft's coordinates: the Fenix wings hang off 'Attach_Wings', 0.625 m up and 3.903 m back.
usage: make_objects.py <fenix A319 wing LOD02 gltf> <fenix A321 wing LOD02 gltf> <fenix stabilizers LOD02 gltf> <out project dir>
"""
import json, os, shutil, sys, uuid
import numpy as np
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "..", "AeroFX-Fenix", "tools"))
from make_snow import upper_triangles
from make_snow_patches import surface_patches, write_gltf   # smooth streaky patches (29 Nov)

ATTACH_WINGS = (0.0, 0.625, -3.903)
TIP_LIFT = 0.08   # the outer wing sits higher in the sim than its rest pose (flex); grows with span^2 (29 Nov)
# the Fenix tailplane (one part for every variant) hangs off 'Attach_Stabilizers' on each fuselage
ATTACH_STABS = {"A319": (0.0, 1.846, -18.008), "A321": (0.0, 1.846, -22.815)}
STAB_KEYS = ("Stabilizer_L", "Stabilizer_R", "Stabilizer_Elevator")
STAB_SKIP = ("Glass", "Light", "Vertical", "Rudder")

def surfaces(src, stab, t, **kw):
    """snow-type patches on the wings + tailplane in the aircraft's coordinates"""
    wkw = {k[2:]: v for k, v in kw.items() if k.startswith("w_")}; tkw = {k[2:]: v for k, v in kw.items() if k.startswith("t_")}
    wing = surface_patches(WING_T[src], **wkw)
    # the outer wing sits higher in the sim than its rest pose (flex)
    wing[:, :, 1] += TIP_LIFT * np.clip((np.abs(wing[:, :, 0]) - 2.0) / 14.0, 0, 1) ** 2
    wing = wing + np.array(ATTACH_WINGS)
    tkw = {"root_x": 0.25, "xr": 7.0, "zr": (-4.0, 4.0), "sweep": np.radians(32), "k": 0.6, "root_fade": 0.4, **tkw}
    tail = surface_patches(STAB_T[stab], **tkw) + np.array(ATTACH_STABS[t])
    return np.concatenate([wing, tail])

WING_T, STAB_T = {}, {}

# GSX de-icing (29 Nov): Type I fluid soaks the snow into orange-brown slush, with only a little white left on top
SLUSH = [0.20, 0.95, 0.10, 1.0]   # 29 Nov: super bright green (Type IV look), was orange-brown [0.62, 0.40, 0.16]
SLUSH_WHITE = [0.88, 0.85, 0.76, 1.0]

def write_object(out, name, title, parts):
    d = os.path.join(out, "PackageSources", "SimObjects", "Misc", name)
    m = os.path.join(d, "model"); os.makedirs(m, exist_ok=True)
    write_gltf(parts, m, name)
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
title={title}
model=""
texture=""
''')
    return name

def obj(src, stab, out, t):
    if src not in WING_T: WING_T[src] = upper_triangles(src, src[:-5] + ".bin")
    if stab not in STAB_T: STAB_T[stab] = upper_triangles(stab, stab[:-5] + ".bin", STAB_KEYS, STAB_SKIP)
    snow = surfaces(src, stab, t, w_coverage=0.52, t_coverage=0.48, t_seed=21)
    print(f"{t}: snow {len(snow)} triangles")
    names = [write_object(out, f"WFX_Snow_Wings_{t}", f"WhiskeesFX Snow Wings {t}", snow)]
    # de-iced: the same patches (so they cross-fade in place) plus a wider, thin wash of fluid, and a little white
    slush = surfaces(src, stab, t, w_coverage=0.62, t_coverage=0.58, t_seed=21, w_base=0.002, w_hump=0.012, t_base=0.002, t_hump=0.012)
    white = surfaces(src, stab, t, w_coverage=0.10, t_coverage=0.08, w_seed=91, t_seed=93, w_k=0.5, t_k=0.4,
                     w_base=0.006, w_hump=0.012, t_base=0.006, t_hump=0.010)
    names.append(write_object(out, f"WFX_Deiced_Wings_{t}", f"WhiskeesFX Deiced Wings {t}",
                              [(slush, SLUSH, 0.35, "WFX_Slush"), (white, SLUSH_WHITE, 0.8, "WFX_SlushSnow")]))
    return names

def main(a319, a321, stab, out):
    shutil.rmtree(os.path.join(out, "PackageSources"), ignore_errors=True)
    names = obj(a319, stab, out, "A319") + obj(a321, stab, out, "A321")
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
