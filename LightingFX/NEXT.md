# LightingFX: next five (research and prep, 15 Dec 2026)

Order agreed: 1 police/emergency in road traffic, 2 airport lights, 3 wet reflections and cloud glow,
4 traffic lights, 5 countryside darkness and street-light colour.

## The key enabler: lights inside our own models (no Blender)

The SDK's Blender exporter (`Tools/Blender/addons/io_scene_gltf2_msfs_2024`) writes a scenery light as a glTF node
with the `ASOBO_street_light` extension. Fields (from `blender/msfs_lights.py`):
`color` (linear RGB), `intensity` (cd), `day_night_cycle`, `daytime_intensity`, `cone_angle` (360 = omni),
`has_symmetry`, `flash_frequency` (**per minute**), `flash_duration` (s), `flash_phase` (s), `rotation_speed` (RPM),
`rotation_phase`, `random_phase`, `flare_enabled`, `flare_only`. There is also `ASOBO_advanced_light`
(point/sphere/disk, inner/outer cone) for SimObjects.

`tools/light_models.py` writes such models directly. Built with the SDK into a model library they are our own files,
shippable like the police light bar.

Open questions to settle with the first in-sim test (`models-src`, `BUILD-MODELS.bat`):
- Does a model with lamps but no mesh show? (The SimObject helper with no mesh worked.)
- Does `random_phase` de-sync lamps inside one model? Kept off; three phase variants used instead.
- Light direction for cones < 360 (exporter rotates lights 180° about X); omni used until checked.

## 1. Police / emergency vehicles in road traffic

- Road traffic models come from the Living World config, per region, as `FreewayTraffic` lists of model GUIDs with
  weights. A package's list **replaces** the region's whole list; it is not merged (SDK docs). So ours must contain
  the default list plus our model.
- The default list is not on disk (streamed, encrypted). Get it once in Developer Mode: Tools > Virtual File System >
  Browse (or the VFS Projector), find the default Living World config `.spb`, decompile it with
  [spb2xml24](https://github.com/vectorial287/spb2xml24).
- The sim adds headlights and tail lights to every traffic car at night, so a light-only "car" (our blue bar,
  `WFX_Police_Traffic_UK`) in the list reads as a police car from the air at night. A visible body comes later
  (Blender model or a light bar on a simple car mesh).
- `tools/traffic_lwcfg.py` merges: copies every default FreewayTraffic list and adds ours at about 1 in 200.
- Risk: another add-on that also overrides FreewayTraffic (e.g. traffic model packs) conflicts: load order wins.
  The app should detect other `LivingWorld_Config` packages and warn.

## 2. Airport lights

- The complaints: sprites too big and bright, PAPI/approach either "nuclear" or too dim depending on version,
  beacons missing or dim, no intensity steps.
- How mods fix it: models with the **same GUID** as the default light models replace them everywhere
  (community airport-light and POI-light mods do exactly this). Light rows (`EdgeLights` in airport XML) place
  default light models along runway/taxi edges.
- Default airport files can be browsed and downloaded in Developer Mode's VFS (the BGL format changed in 2024, so
  third-party decompilers don't read airports; but we only need the light *model* GUIDs, which the Scenery Editor's
  model selector shows and can copy).
- Prep: `light_models.py` has ICAO-based presets (`AIRPORT_PRESETS`) and an empty `AIRPORT_GUIDS` map; fill it with
  the default GUIDs and it writes the replacements. Light-only replacements lose the fixture body (elevated edge
  lights' stalks); fine at night, visible up close by day: a simple fixture mesh later.
- PAPI is likely its own system (colour by angle), not a plain light model: investigate separately.
- Compatibility: other airport-light mods replace the same GUIDs. One wins; the app should warn.

## 3. Wet reflections and cloud glow

- 2024's wet ground is material darkening plus basic reflections, little depth, and live weather often doesn't make
  runways wet at all. Not exposed to modding.
- What we can do: VisualFX/AeroFX effects near the aircraft, e.g. vertical light streaks under bright lights on a
  wet runway (approach/edge/stop bar), driven by our own wetness value (VisualFX already tracks runway water).
  This belongs in AeroFX with the rain lighting.
- City glow on cloud bases: no sim hook found (it's the renderer). Park it.

## 4. Traffic lights

- Data: OpenStreetMap `highway=traffic_signals` nodes (plus `crossing=traffic_signals` for pedestrian crossings).
  Licence ODbL: scenery built from it is a Produced Work; show "© OpenStreetMap contributors" to users.
- Placement: **prebuilt scenery packages** (SDK on the dev PC, BGL from placement XML) per region, not SimConnect:
  SimConnect object injection is meant for tens of objects (a 2024 beta crashed at ~45-60 injected objects), a city
  has thousands of signals.
- Model: UK head with red / amber / green lamps as street lights with flash timing; GB sequence red, red+amber
  (2 s), green, amber (3 s) from TAL 1/06. 58 s cycle, three variants offset by a third of a cycle.
- `tools/osm_traffic_signals.py` turns an Overpass result (or a planet extract) into placement XML. Big areas should
  be processed once on the dev PC, not by users hitting Overpass.
- Later: heads facing the traffic (OSM direction tags / way bearing), US sequence and heads.

## 5. Countryside darkness and street-light colour

- Rural street lights are procedural from road data. DarkStreets removes them with ~320,000 exclusion polygons from
  OSM/census urban areas; in 2024 a LOD bug limits exclusions to near the aircraft (improved in SU5).
- No worldwide hook for street-light colour or density found (biome files only define ground materials).
- Recommendation: don't duplicate DarkStreets; detect it and recommend it. Revisit if the sim exposes the
  street-light system.

## Sources

- MSFS 2024 SDK docs: Living World XML properties and examples, Ground Traffic, Lights plugin, Package Tool, VFS.
- SDK files on the dev PC: Blender exporter light extensions; TrafficVehicles, AirportVehicles, DA62_Mod samples.
- devsupport.flightsimulator.com: spb2xml24 release; SimConnect injection crash report (SU3 beta).
- flightsim.to: Photometric Global Airport Lights, POI night lights fix (same-GUID replacement), MSFS DarkStreets.
- UK DfT Traffic Advisory Leaflet 1/06 (signal sequence and timings).
- OSM Foundation: licence FAQ and attribution guidelines.
