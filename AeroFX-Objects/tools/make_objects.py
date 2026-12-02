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
TIP_LIFT = 0.18   # the outer wing sits higher in the sim than its rest pose (flex); grows with span^2 (29 Nov)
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

# GSX de-icing (29 Nov): Type IV fluid left on the wing - a see-through bright green liquid film over most of the top
# surface, thicker green runs streaking along the span, and just a few lumps of snow left (cf. E175 taking off)
FILM = [0.48, 0.86, 0.38, 0.30]   # 29 Nov: subtler (was [0.30, 1.00, 0.20, 0.42])
RUNS = [0.32, 0.74, 0.26, 0.42]   # (was [0.15, 0.85, 0.10, 0.55])
SLUSH_WHITE = [0.88, 0.92, 0.80, 1.0]
FROST_HAZE = [0.86, 0.89, 0.94, 0.45]       # thin, slightly cool white, see-through
FROST_CRYSTALS = [0.95, 0.97, 1.00, 0.75]   # brighter crystals, a little glossy so they catch the light

# 29 Nov: each covering is split into spanwise bands (separate objects) so the module can change it band by band - the
# de-icing fluid spreads from the wing root out to the tip. Band 1 also carries the tailplane.
BAND_EDGES = [0.0, 5.0, 8.5, 12.0, 99.0]
NBANDS = len(BAND_EDGES) - 1

def band(T, b):
    x = np.abs(T[:, :, 0].mean(axis=1))
    return T[(x >= BAND_EDGES[b]) & (x < BAND_EDGES[b + 1])]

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
    snow = surfaces(src, stab, t, w_coverage=0.52, t_coverage=0.48, t_seed=21, w_lumps=0.008, t_lumps=0.006,
                    w_hump=0.070, t_hump=0.050)   # 29 Nov: 5 cm taller (and sunk 2 cm with snow_object_dy)
    print(f"{t}: snow {len(snow)} triangles")
    names = []
    for b in range(NBANDS):
        names.append(write_object(out, f"WFX_Snow_Wings_{t}_{b+1}", f"WhiskeesFX Snow Wings {t} {b+1}", band(snow, b)))
    # de-iced: green liquid (see-through film + runs) with a few lumps of snow
    film = surfaces(src, stab, t, w_coverage=0.90, t_coverage=0.88, w_k=1.6, t_k=1.0, t_seed=21,
                    w_base=0.042, w_hump=0.003, t_base=0.042, t_hump=0.003)   # +4 cm: stays where it was as dy went 0.02 -> -0.02
    runs = surfaces(src, stab, t, w_coverage=0.40, t_coverage=0.35, w_seed=57, t_seed=59, w_k=0.6, t_k=0.4,
                    w_base=0.044, w_hump=0.004, t_base=0.044, t_hump=0.003)
    white = surfaces(src, stab, t, w_coverage=0.05, t_coverage=0.04, w_seed=91, t_seed=93, w_k=0.4, t_k=0.3,
                     w_base=0.046, w_hump=0.010, t_base=0.046, t_hump=0.008, w_lumps=0.005, t_lumps=0.004)
    for b in range(NBANDS):
        names.append(write_object(out, f"WFX_Deiced_Wings_{t}_{b+1}", f"WhiskeesFX Deiced Wings {t} {b+1}",
                                  [(band(film, b), FILM, 0.08, "WFX_FluidFilm"), (band(runs, b), RUNS, 0.05, "WFX_FluidRuns"),
                                   (band(white, b), SLUSH_WHITE, 0.8, "WFX_SlushSnow")]))
    # frost (2 Dec): parked below freezing with no snow falling - a thin see-through white haze over nearly the whole
    # top surface, with brighter, slightly raised crystal patches in it. Same height as the de-icing film.
    haze = surfaces(src, stab, t, w_coverage=0.94, t_coverage=0.92, w_k=2.0, t_k=1.4, w_seed=111, t_seed=113,
                    w_base=0.040, w_hump=0.002, t_base=0.040, t_hump=0.002)
    crystals = surfaces(src, stab, t, w_coverage=0.50, t_coverage=0.45, w_k=0.10, t_k=0.10, w_seed=131, t_seed=133,
                        w_base=0.041, w_hump=0.002, t_base=0.041, t_hump=0.002, w_lumps=0.002, t_lumps=0.002)
    for b in range(NBANDS):
        names.append(write_object(out, f"WFX_Frost_Wings_{t}_{b+1}", f"WhiskeesFX Frost Wings {t} {b+1}",
                                  [(band(haze, b), FROST_HAZE, 0.6, "WFX_FrostHaze"),
                                   (band(crystals, b), FROST_CRYSTALS, 0.3, "WFX_FrostCrystals")]))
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
