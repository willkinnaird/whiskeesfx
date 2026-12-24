"""SDK project 'whiskeesfx-aerofx-objects': snow lying on the Fenix A32x wings as our OWN static objects.

The VisualFX module spawns them through SimConnect and moves them onto the aircraft every frame, so nothing is added to
or copied from the aircraft. The sheet is our own mesh (make_snow.py samples only the height of the wing's top surface),
placed in the aircraft's coordinates: the Fenix wings hang off 'Attach_Wings', 0.625 m up and 3.903 m back.
usage: make_objects.py <fenix A319 wing LOD02 gltf> <fenix A321 wing LOD02 gltf> <fenix stabilizers LOD02 gltf> <out project dir>
"""
import json, os, shutil, sys, uuid
import numpy as np
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "..", "AeroFX-Fenix", "tools"))
from make_snow import upper_triangles, WING_KEYS, WING_SKIP
from wingpose import posed_triangles   # 3 Dec: full-detail wing posed with its flex bones, as the sim shows it
from make_snow_patches import surface_patches, write_gltf   # smooth streaky patches (29 Nov)
from light_films import coarse, area, scaled, CELL, CELL_RUNS, FLECKS_PER_AIRCRAFT, FLECK_SIZE   # 24 Dec

ATTACH_WINGS = (0.0, 0.625, -3.903)
# 3 Dec: the sim bends the Fenix wing with its flex bones (L:A320_Wing_Flex_L/R, default 25 % of the animation); the
# surface is measured from the full-detail (LOD00) model posed at this flex. Replaces the old +18 cm tip-lift guess.
WING_FLEX = float(os.environ.get("WFX_WING_FLEX", "0.20"))   # 3 Dec: the sim shows 20 (status: wing flex L 20 R 20)
# the Fenix tailplane (one part for every variant) hangs off 'Attach_Stabilizers' on each fuselage
ATTACH_STABS = {"A319": (0.0, 1.846, -18.008), "A321": (0.0, 1.846, -22.815)}
STAB_KEYS = ("Stabilizer_L", "Stabilizer_R", "Stabilizer_Elevator")
STAB_SKIP = ("Glass", "Light", "Vertical", "Rudder")

def surfaces(src, stab, t, **kw):
    """snow-type patches on the wings + tailplane in the aircraft's coordinates"""
    wkw = {k[2:]: v for k, v in kw.items() if k.startswith("w_")}; tkw = {k[2:]: v for k, v in kw.items() if k.startswith("t_")}
    if t in PLAIN_WINGS:   # our own wing surface, already in the aircraft's coordinates; no tailplane (not measured)
        return surface_patches(WING_T[src], **{**PLAIN_WINGS[t], **wkw})
    wing = surface_patches(WING_T[src], **wkw) + np.array(ATTACH_WINGS)
    tkw = {"root_x": 0.25, "xr": 7.0, "zr": (-4.0, 4.0), "sweep": np.radians(32), "k": 0.6, "root_fade": 0.4, **tkw}
    tail = surface_patches(STAB_T[stab], **tkw) + np.array(ATTACH_STABS[t])
    return np.concatenate([wing, tail])

WING_T, STAB_T = {}, {}
# aircraft whose wing surface we build ourselves (no source model): surface_patches range for each
PLAIN_WINGS = {"B738": {"root_x": 1.95, "xr": 17.3, "zr": (-9.0, 2.5)}}
# 5 Dec: iFly 737 MAX 8, PMDG 777 (300ER and F share the wing), iniBuilds A350 (-900 and -1000): surfaces from our own
# drawings (plain_wing.py), ranges filled in by main_plain()

# GSX de-icing (29 Nov): Type IV fluid left on the wing - a see-through bright green liquid film over most of the top
# surface, thicker green runs streaking along the span, and just a few lumps of snow left (cf. E175 taking off)
FILM = [0.48, 0.86, 0.38, 0.30]   # 29 Nov: subtler (was [0.30, 1.00, 0.20, 0.42])
RUNS = [0.32, 0.74, 0.26, 0.42]   # (was [0.15, 0.85, 0.10, 0.55])
SLUSH_WHITE = [0.88, 0.92, 0.80, 1.0]
FROST_HAZE = [0.86, 0.89, 0.94, 0.42]       # thin, slightly cool white, see-through
FROST_GLITTER = [0.97, 0.98, 1.00, 0.5]     # mirror-like ice crystals: low roughness, part metallic -> bright glints
FROST_H = 0.024          # haze height above the wing skin before the module's -2 cm (snow_object_dy): ~4 mm up
GLITTER_PER_M2 = 1300    # flecks per square metre (3 Dec: 5x more, 10x smaller)

def glitter(T, per_m2, seed, size=(0.0008, 0.0018), tilt_deg=35, lift=0.0015):
    """tiny flat triangles scattered over surface T, each tilted randomly up to tilt_deg off the surface normal"""
    rng = np.random.default_rng(seed)
    e1, e2 = T[:, 1] - T[:, 0], T[:, 2] - T[:, 0]
    nrm = np.cross(e1, e2); area = 0.5 * np.linalg.norm(nrm, axis=1); nrm /= (2 * area[:, None] + 1e-12)
    nrm[nrm[:, 1] < 0] *= -1
    n = int(area.sum() * per_m2)
    if n == 0: return np.zeros((0, 3, 3))
    i = rng.choice(len(T), n, p=area / area.sum())
    u, v = rng.random(n), rng.random(n); f = u + v > 1; u[f], v[f] = 1 - u[f], 1 - v[f]
    c = T[i, 0] + e1[i] * u[:, None] + e2[i] * v[:, None] + nrm[i] * lift
    # tilt the normal: random direction, random angle up to tilt_deg
    a = np.radians(tilt_deg) * np.sqrt(rng.random(n)); ph = rng.random(n) * 2 * np.pi
    t1 = np.cross(nrm[i], [0, 0, 1]); t1 /= np.linalg.norm(t1, axis=1)[:, None] + 1e-12; t2 = np.cross(nrm[i], t1)
    nn = nrm[i] * np.cos(a)[:, None] + (t1 * np.cos(ph)[:, None] + t2 * np.sin(ph)[:, None]) * np.sin(a)[:, None]
    b1 = np.cross(nn, [0.3, 0.1, 0.95]); b1 /= np.linalg.norm(b1, axis=1)[:, None] + 1e-12; b2 = np.cross(nn, b1)
    r = rng.uniform(*size, n)[:, None]; rot = rng.random(n) * 2 * np.pi
    out = np.empty((n, 3, 3))
    for k in range(3):
        ang = rot + k * 2 * np.pi / 3
        out[:, k] = c + r * (b1 * np.cos(ang)[:, None] + b2 * np.sin(ang)[:, None])
    # wind each fleck so its face points along nn
    fl = np.einsum("ij,ij->i", np.cross(out[:, 1] - out[:, 0], out[:, 2] - out[:, 0]), nn) < 0
    out[fl] = out[fl][:, ::-1]
    return out

# 29 Nov: each covering is split into spanwise bands (separate objects) so the module can change it band by band - the
# de-icing fluid spreads from the wing root out to the tip. Band 1 also carries the tailplane.
BAND_EDGES = [0.0, 5.0, 8.5, 12.0, 99.0]
NBANDS = len(BAND_EDGES) - 1

def band(T, b):
    x = np.abs(T[:, :, 0].mean(axis=1))
    return T[(x >= BAND_EDGES[b]) & (x < BAND_EDGES[b + 1])]

# 3 Dec (performance): objects with fine detail get a second, far-view model. The sim draws the full one only while the
# band fills more than LOD_MIN_SIZE % of the screen; further away the details (frost glitter flecks, fluid runs) are
# far too small to see anyway, so dropping them changes nothing you can see and saves most of the triangles.
LOD_MIN_SIZE = 50   # 24 Dec: was 25 - the near model only when the band is big on screen

def write_object(out, name, title, parts, far=None):
    d = os.path.join(out, "PackageSources", "SimObjects", "Misc", name)
    m = os.path.join(d, "model"); os.makedirs(m, exist_ok=True)
    write_gltf(parts, m, name)
    lods = f'\t\t<LOD minSize="0" ModelFile="{name}.gltf"/>\n'
    if far is not None:
        write_gltf(far, m, name + "_far")
        lods = f'\t\t<LOD minSize="{LOD_MIN_SIZE}" ModelFile="{name}.gltf"/>\n\t\t<LOD minSize="0" ModelFile="{name}_far.gltf"/>\n'
    w = lambda p, txt: open(p, "w", newline="\r\n").write(txt)
    w(os.path.join(m, "model.cfg"), "[models]\nnormal=Snow.xml\n")
    w(os.path.join(m, "Snow.xml"), f'<?xml version="1.0" encoding="utf-8"?>\n<ModelInfo version="1.1" guid="{{{str(uuid.uuid5(uuid.NAMESPACE_URL, "whiskeesfx/"+name)).upper()}}}">\n\t<LODS>\n{lods}\t</LODS>\n</ModelInfo>\n')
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
    if t in PLAIN_WINGS: pass
    elif src not in WING_T: WING_T[src] = posed_triangles(src, src[:-5] + ".bin", WING_KEYS, WING_SKIP, {"Wing_Flex": WING_FLEX})
    if t not in PLAIN_WINGS and stab not in STAB_T: STAB_T[stab] = posed_triangles(stab, stab[:-5] + ".bin", STAB_KEYS, STAB_SKIP)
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
    # 24 Dec (frame rate): the films on a coarse grid, a few thousand triangles instead of ~200,000 (light_films.py)
    fa = area(film); film, runs = coarse(film, scaled(CELL, fa)), coarse(runs, scaled(CELL_RUNS, fa))
    for b in range(NBANDS):
        names.append(write_object(out, f"WFX_Deiced_Wings_{t}_{b+1}", f"WhiskeesFX Deiced Wings {t} {b+1}",
                                  [(band(film, b), FILM, 0.08, "WFX_FluidFilm"), (band(runs, b), RUNS, 0.05, "WFX_FluidRuns"),
                                   (band(white, b), SLUSH_WHITE, 0.8, "WFX_SlushSnow")],
                                  far=[(band(film, b), FILM, 0.08, "WFX_FluidFilm"), (band(white, b), SLUSH_WHITE, 0.8, "WFX_SlushSnow")]))
    # frost (2 Dec): parked below freezing with no snow falling - a thin see-through white haze over nearly the whole
    # top surface, with brighter, slightly raised crystal patches in it. Same height as the de-icing film.
    # 3 Dec: flat - a perfectly even film hugging the surface (no hump, no lumps) - and glittery: thousands of tiny
    # mirror-like flecks just above it, each tilted a little differently so they flash as the light or view changes.
    haze = surfaces(src, stab, t, w_coverage=0.96, t_coverage=0.94, w_k=2.5, t_k=1.6, w_seed=111, t_seed=113,
                    w_base=FROST_H, w_hump=0.0, t_base=FROST_H, t_hump=0.0)
    # 5 Dec: the widebody wings have 3-4x the area; half the fleck density keeps them about as heavy as the A321's
    # 24 Dec (frame rate): coarse haze, and a few thousand bigger flecks per aircraft (was 1,300 a square metre)
    haze = coarse(haze, scaled(CELL, area(haze)))
    flecks = glitter(haze, per_m2=FLECKS_PER_AIRCRAFT / max(area(haze), 1e-9), seed=7 + len(t), size=FLECK_SIZE)
    for b in range(NBANDS):
        names.append(write_object(out, f"WFX_Frost_Wings_{t}_{b+1}", f"WhiskeesFX Frost Wings {t} {b+1}",
                                  [(band(haze, b), FROST_HAZE, 0.55, "WFX_FrostHaze"),
                                   (band(flecks, b), FROST_GLITTER, 0.04, "WFX_FrostGlitter", 0.6)],
                                  far=[(band(haze, b), FROST_HAZE, 0.55, "WFX_FrostHaze")]))
    return names

def main(a319, a321, stab, out):
    shutil.rmtree(os.path.join(out, "PackageSources"), ignore_errors=True)
    names = obj(a319, stab, out, "A319") + obj(a321, stab, out, "A321")
    write_package(out)

def main_b738(out):
    """4 Dec: add the PMDG 737-800 objects to an existing project, leaving the Fenix ones exactly as they are"""
    from b737_wing import wing_triangles
    WING_T["b738"] = wing_triangles()
    obj("b738", None, out, "B738")
    write_package(out)

def main_plain(out, variants=("B37M", "B777", "A350")):
    """5 Dec: add the drawing-built wings to an existing project, leaving every other object exactly as it is"""
    import plain_wing, make_snow_patches
    step = make_snow_patches.STEP
    for v in variants:
        WING_T[v.lower()] = plain_wing.wing_triangles(v)
        PLAIN_WINGS[v] = plain_wing.ranges(v)
        # the widebody wings have 3-4x the area: a coarser grid (still finer than you can see on wings that size)
        make_snow_patches.STEP = step * (1.8 if v in ("B777", "A350", "L101") else 1.0)
        obj(v.lower(), None, out, v)
    make_snow_patches.STEP = step
    write_package(out)

def write_package(out):
    misc = os.path.join(out, "PackageSources", "SimObjects", "Misc")
    names = sorted(d for d in os.listdir(misc) if os.path.isdir(os.path.join(misc, d)))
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
<AssetPackage Version="0.4.0">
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
    if sys.argv[1] == "--b738":
        main_b738(sys.argv[2])
    elif sys.argv[1] == "--plain":
        main_plain(sys.argv[2], tuple(sys.argv[3:]) or ("B37M", "B777", "A350"))
    else:
        main(*sys.argv[1:])
