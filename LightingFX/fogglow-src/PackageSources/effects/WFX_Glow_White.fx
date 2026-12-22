// WhiskeesFX fog glow (WFX_Glow_White): a steady light that lights the fog/mist/rain around a real airport light.
// Placed by the FogGlow tool only near the aircraft and only in fog or cloud.
// v2: the volumetric light doesn't show in the sim's fog (it's cloud), so two soft glow sprites do the visible
// part, made like the sim's own nav light halo (fx_navred: fx_0.png top-left quarter, additive, colour = brightness):
// 7 m faint and 2.5 m brighter. Volumetric=1 (0 or 1 only).
[Library Effect]
Lifetime=5
Version=2.0
Radius=-1
Priority=0

[Properties]

[Emitter.0]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
Light=1
No Interpolate=1
Rate=20.0, 20.0
X Emitter Velocity=0.0, 0.0
Y Emitter Velocity=0.0, 0.0
Z Emitter Velocity=0.0, 0.0
Drag=0.0, 0.0
X Particle Velocity=0.0, 0.0
Y Particle Velocity=0.0, 0.0
Z Particle Velocity=0.0, 0.0
X Rotation=0.0, 0.0
Y Rotation=0.0, 0.0
Z Rotation=0.0, 0.0
X Offset=0.0, 0.0
Y Offset=0.0, 0.0
Z Offset=0.0, 0.0

[Particle.0]
Lifetime=0.1, 0.1
Type=19
X Scale=0.05, 0.05
Y Scale=0.05, 0.05
Z Scale=0.0, 0.0
X Scale Rate=0.0, 0.0
Y Scale Rate=0.0, 0.0
Z Scale Rate=0.0, 0.0
Drag=0.0, 0.0
Color Rate=0.0, 0.0
X Offset=0.0, 0.0
Y Offset=0.0, 0.0
Z Offset=0.0, 0.0
Fade In=0.0, 0.0
Fade Out=0.0, 0.0
Rotation=0.0, 0.0
Static=1
Face=1, 1, 1

[ParticleAttributes.0]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=255, 230, 200, 0
Color End=255, 230, 200, 0
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=1.0, 1.0
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.1]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=20.0, 20.0
X Emitter Velocity=0.0, 0.0
Y Emitter Velocity=0.0, 0.0
Z Emitter Velocity=0.0, 0.0
Drag=0.0, 0.0
X Particle Velocity=0.0, 0.0
Y Particle Velocity=0.0, 0.0
Z Particle Velocity=0.0, 0.0
X Rotation=0.0, 0.0
Y Rotation=0.0, 0.0
Z Rotation=0.0, 0.0
X Offset=0.0, 0.0
Y Offset=0.0, 0.0
Z Offset=0.0, 0.0

[Particle.1]
Lifetime=0.1, 0.1
Type=19
X Scale=7.0, 7.0
Y Scale=7.0, 7.0
Z Scale=0.0, 0.0
X Scale Rate=0.0, 0.0
Y Scale Rate=0.0, 0.0
Z Scale Rate=0.0, 0.0
Drag=0.0, 0.0
Color Rate=0.0, 0.0
X Offset=0.0, 0.0
Y Offset=0.0, 0.0
Z Offset=0.0, 0.0
Fade In=0.0, 0.0
Fade Out=0.0, 0.0
Rotation=0.0, 0.0
Static=1
Face=1, 1, 1

[ParticleAttributes.1]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=90, 80, 65, 255
Color End=90, 80, 65, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.2]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=20.0, 20.0
X Emitter Velocity=0.0, 0.0
Y Emitter Velocity=0.0, 0.0
Z Emitter Velocity=0.0, 0.0
Drag=0.0, 0.0
X Particle Velocity=0.0, 0.0
Y Particle Velocity=0.0, 0.0
Z Particle Velocity=0.0, 0.0
X Rotation=0.0, 0.0
Y Rotation=0.0, 0.0
Z Rotation=0.0, 0.0
X Offset=0.0, 0.0
Y Offset=0.0, 0.0
Z Offset=0.0, 0.0

[Particle.2]
Lifetime=0.1, 0.1
Type=19
X Scale=2.5, 2.5
Y Scale=2.5, 2.5
Z Scale=0.0, 0.0
X Scale Rate=0.0, 0.0
Y Scale Rate=0.0, 0.0
Z Scale Rate=0.0, 0.0
Drag=0.0, 0.0
Color Rate=0.0, 0.0
X Offset=0.0, 0.0
Y Offset=0.0, 0.0
Z Offset=0.0, 0.0
Fade In=0.0, 0.0
Fade Out=0.0, 0.0
Rotation=0.0, 0.0
Static=1
Face=1, 1, 1

[ParticleAttributes.2]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=180, 160, 130, 255
Color End=180, 160, 130, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[LightAttributes.0]
Type=spot
Size=0.3
Range=60.0
Intensity=8000
Softness=0.0
SpotInner=150.0
SpotOuter=180.0
Volumetric=1
ScatDir=0.0
