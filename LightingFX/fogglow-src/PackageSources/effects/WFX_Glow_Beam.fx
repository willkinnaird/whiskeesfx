// WhiskeesFX fog glow (WFX_Glow_Beam): a steady light that lights the fog/mist/rain around a real airport light.
// Placed by the FogGlow tool only near the aircraft and only in fog or cloud.
// v3, the PAPI in fog (from photos of real ones): each box throws two flat fans back towards the approach, white
// on top rising like a searchlight, red underneath along the ground. Made of soft glow sprites (fx_0, like the sim's
// own nav light halo) in a line behind the box (-Z, the box faces the landing direction), growing and fading with
// distance; a red light colours the ground around it (the light takes the colour of emitter 0's sprite). Every box shows both colours, as a real one does from the side.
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
X Offset=0.00, 0.00
Y Offset=0.00, 0.00
Z Offset=0.00, 0.00

[Particle.0]
Lifetime=0.1, 0.1
Type=19
X Scale=1.20, 1.20
Y Scale=1.20, 1.20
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
Color Start=200, 40, 30, 255
Color End=200, 40, 30, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.1]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.41, 0.41
Z Offset=-3.00, -3.00

[Particle.1]
Lifetime=0.1, 0.1
Type=19
X Scale=1.50, 1.50
Y Scale=1.50, 1.50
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
Color Start=70, 64, 56, 255
Color End=70, 64, 56, 255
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
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.67, 0.67
Z Offset=-6.00, -6.00

[Particle.2]
Lifetime=0.1, 0.1
Type=19
X Scale=1.80, 1.80
Y Scale=1.80, 1.80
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
Color Start=65, 60, 52, 255
Color End=65, 60, 52, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.3]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.94, 0.94
Z Offset=-9.00, -9.00

[Particle.3]
Lifetime=0.1, 0.1
Type=19
X Scale=2.10, 2.10
Y Scale=2.10, 2.10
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

[ParticleAttributes.3]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=61, 56, 49, 255
Color End=61, 56, 49, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.4]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=1.20, 1.20
Z Offset=-12.00, -12.00

[Particle.4]
Lifetime=0.1, 0.1
Type=19
X Scale=2.40, 2.40
Y Scale=2.40, 2.40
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

[ParticleAttributes.4]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=56, 52, 45, 255
Color End=56, 52, 45, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.5]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=1.46, 1.46
Z Offset=-15.00, -15.00

[Particle.5]
Lifetime=0.1, 0.1
Type=19
X Scale=2.70, 2.70
Y Scale=2.70, 2.70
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

[ParticleAttributes.5]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=52, 48, 42, 255
Color End=52, 48, 42, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.6]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=1.72, 1.72
Z Offset=-18.00, -18.00

[Particle.6]
Lifetime=0.1, 0.1
Type=19
X Scale=3.00, 3.00
Y Scale=3.00, 3.00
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

[ParticleAttributes.6]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=48, 44, 38, 255
Color End=48, 44, 38, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.7]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=1.99, 1.99
Z Offset=-21.00, -21.00

[Particle.7]
Lifetime=0.1, 0.1
Type=19
X Scale=3.30, 3.30
Y Scale=3.30, 3.30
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

[ParticleAttributes.7]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=43, 40, 35, 255
Color End=43, 40, 35, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.8]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=2.25, 2.25
Z Offset=-24.00, -24.00

[Particle.8]
Lifetime=0.1, 0.1
Type=19
X Scale=3.60, 3.60
Y Scale=3.60, 3.60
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

[ParticleAttributes.8]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=39, 36, 31, 255
Color End=39, 36, 31, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.9]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=2.51, 2.51
Z Offset=-27.00, -27.00

[Particle.9]
Lifetime=0.1, 0.1
Type=19
X Scale=3.90, 3.90
Y Scale=3.90, 3.90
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

[ParticleAttributes.9]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=35, 32, 28, 255
Color End=35, 32, 28, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.10]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=2.77, 2.77
Z Offset=-30.00, -30.00

[Particle.10]
Lifetime=0.1, 0.1
Type=19
X Scale=4.20, 4.20
Y Scale=4.20, 4.20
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

[ParticleAttributes.10]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=30, 28, 24, 255
Color End=30, 28, 24, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.11]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=3.04, 3.04
Z Offset=-33.00, -33.00

[Particle.11]
Lifetime=0.1, 0.1
Type=19
X Scale=4.50, 4.50
Y Scale=4.50, 4.50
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

[ParticleAttributes.11]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=26, 24, 21, 255
Color End=26, 24, 21, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.12]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=3.30, 3.30
Z Offset=-36.00, -36.00

[Particle.12]
Lifetime=0.1, 0.1
Type=19
X Scale=4.80, 4.80
Y Scale=4.80, 4.80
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

[ParticleAttributes.12]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=21, 20, 17, 255
Color End=21, 20, 17, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.13]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=3.56, 3.56
Z Offset=-39.00, -39.00

[Particle.13]
Lifetime=0.1, 0.1
Type=19
X Scale=5.10, 5.10
Y Scale=5.10, 5.10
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

[ParticleAttributes.13]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=17, 16, 14, 255
Color End=17, 16, 14, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.14]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=3.82, 3.82
Z Offset=-42.00, -42.00

[Particle.14]
Lifetime=0.1, 0.1
Type=19
X Scale=5.40, 5.40
Y Scale=5.40, 5.40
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

[ParticleAttributes.14]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=13, 12, 10, 255
Color End=13, 12, 10, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.15]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=4.09, 4.09
Z Offset=-45.00, -45.00

[Particle.15]
Lifetime=0.1, 0.1
Type=19
X Scale=5.70, 5.70
Y Scale=5.70, 5.70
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

[ParticleAttributes.15]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=8, 8, 7, 255
Color End=8, 8, 7, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.16]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=4.35, 4.35
Z Offset=-48.00, -48.00

[Particle.16]
Lifetime=0.1, 0.1
Type=19
X Scale=6.00, 6.00
Y Scale=6.00, 6.00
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

[ParticleAttributes.16]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=4, 4, 3, 255
Color End=4, 4, 3, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.17]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.00, 0.00
Z Offset=-3.00, -3.00

[Particle.17]
Lifetime=0.1, 0.1
Type=19
X Scale=1.50, 1.50
Y Scale=1.50, 1.50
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

[ParticleAttributes.17]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=80, 8, 5, 255
Color End=80, 8, 5, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.18]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.05, 0.05
Z Offset=-6.00, -6.00

[Particle.18]
Lifetime=0.1, 0.1
Type=19
X Scale=1.80, 1.80
Y Scale=1.80, 1.80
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

[ParticleAttributes.18]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=75, 7, 4, 255
Color End=75, 7, 4, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.19]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.11, 0.11
Z Offset=-9.00, -9.00

[Particle.19]
Lifetime=0.1, 0.1
Type=19
X Scale=2.10, 2.10
Y Scale=2.10, 2.10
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

[ParticleAttributes.19]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=70, 7, 4, 255
Color End=70, 7, 4, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.20]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.16, 0.16
Z Offset=-12.00, -12.00

[Particle.20]
Lifetime=0.1, 0.1
Type=19
X Scale=2.40, 2.40
Y Scale=2.40, 2.40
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

[ParticleAttributes.20]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=65, 6, 4, 255
Color End=65, 6, 4, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.21]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.21, 0.21
Z Offset=-15.00, -15.00

[Particle.21]
Lifetime=0.1, 0.1
Type=19
X Scale=2.70, 2.70
Y Scale=2.70, 2.70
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

[ParticleAttributes.21]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=60, 6, 3, 255
Color End=60, 6, 3, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.22]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.26, 0.26
Z Offset=-18.00, -18.00

[Particle.22]
Lifetime=0.1, 0.1
Type=19
X Scale=3.00, 3.00
Y Scale=3.00, 3.00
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

[ParticleAttributes.22]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=55, 5, 3, 255
Color End=55, 5, 3, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.23]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.32, 0.32
Z Offset=-21.00, -21.00

[Particle.23]
Lifetime=0.1, 0.1
Type=19
X Scale=3.30, 3.30
Y Scale=3.30, 3.30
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

[ParticleAttributes.23]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=50, 5, 3, 255
Color End=50, 5, 3, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.24]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.37, 0.37
Z Offset=-24.00, -24.00

[Particle.24]
Lifetime=0.1, 0.1
Type=19
X Scale=3.60, 3.60
Y Scale=3.60, 3.60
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

[ParticleAttributes.24]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=45, 4, 2, 255
Color End=45, 4, 2, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.25]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.42, 0.42
Z Offset=-27.00, -27.00

[Particle.25]
Lifetime=0.1, 0.1
Type=19
X Scale=3.90, 3.90
Y Scale=3.90, 3.90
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

[ParticleAttributes.25]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=40, 4, 2, 255
Color End=40, 4, 2, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.26]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.47, 0.47
Z Offset=-30.00, -30.00

[Particle.26]
Lifetime=0.1, 0.1
Type=19
X Scale=4.20, 4.20
Y Scale=4.20, 4.20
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

[ParticleAttributes.26]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=35, 3, 2, 255
Color End=35, 3, 2, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.27]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.53, 0.53
Z Offset=-33.00, -33.00

[Particle.27]
Lifetime=0.1, 0.1
Type=19
X Scale=4.50, 4.50
Y Scale=4.50, 4.50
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

[ParticleAttributes.27]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=30, 3, 1, 255
Color End=30, 3, 1, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.28]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.58, 0.58
Z Offset=-36.00, -36.00

[Particle.28]
Lifetime=0.1, 0.1
Type=19
X Scale=4.80, 4.80
Y Scale=4.80, 4.80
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

[ParticleAttributes.28]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=25, 2, 1, 255
Color End=25, 2, 1, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.29]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.63, 0.63
Z Offset=-39.00, -39.00

[Particle.29]
Lifetime=0.1, 0.1
Type=19
X Scale=5.10, 5.10
Y Scale=5.10, 5.10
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

[ParticleAttributes.29]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=20, 2, 1, 255
Color End=20, 2, 1, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.30]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.68, 0.68
Z Offset=-42.00, -42.00

[Particle.30]
Lifetime=0.1, 0.1
Type=19
X Scale=5.40, 5.40
Y Scale=5.40, 5.40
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

[ParticleAttributes.30]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=15, 1, 1, 255
Color End=15, 1, 1, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.31]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.74, 0.74
Z Offset=-45.00, -45.00

[Particle.31]
Lifetime=0.1, 0.1
Type=19
X Scale=5.70, 5.70
Y Scale=5.70, 5.70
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

[ParticleAttributes.31]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=10, 1, 1, 255
Color End=10, 1, 1, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[Emitter.32]
Lifetime=0.0, 0.0
Delay=0.00, 0.00
Bounce=0.0
No Interpolate=1
Rate=10.0, 10.0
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
X Offset=0.00, 0.00
Y Offset=0.79, 0.79
Z Offset=-48.00, -48.00

[Particle.32]
Lifetime=0.1, 0.1
Type=19
X Scale=6.00, 6.00
Y Scale=6.00, 6.00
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

[ParticleAttributes.32]
Blend Mode=2
Texture=fx_0.png
Bounce=0.0
Color Start=5, 1, 1, 255
Color End=5, 1, 1, 255
Jitter Distance=0.0
Jitter Time=0.0
uv1=0.0, 0.0
uv2=0.5, 0.5
NearEndFade= 1.0
NearFade= 4.0
MinProjSize= 0.0

[LightAttributes.0]
Type=omni
Size=0.3
Range=25.0
Intensity=1200
Softness=0.0
SpotInner=30.0
SpotOuter=60.0
Volumetric=0
ScatDir=0.0
