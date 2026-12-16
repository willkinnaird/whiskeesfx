# WhiskeesFX Night (ReShade preset) - starting point, untested

Aim: pull MSFS 2024's lifted, brown-grey night ground (the "sepia mask") back towards black, the way real
unlit land looks at night, without touching the lights themselves.

- **Levels, BlackPoint 10**: anything darker than 10/255 goes to black. In Will's 25 Nov screenshots only
  0.2-3.7% of pixels were below 20, so the whole ground sits just above black; this crushes it down.
  WhitePoint stays 255 so lights aren't clipped.
- **LiftGammaGain, lift 0.96 / 0.97 / 1.00**: lowers the shadows, a little more in red and green, which takes
  the brown cast out of the dark ground. Gamma and gain stay neutral.

Both shaders come with ReShade's standard shader set. Install ReShade for MSFS 2024 (DirectX 12), tick the
standard effects, copy this .ini next to `FlightSimulator2024.exe`, and pick it in the ReShade overlay (Home key).

**Night only.** In daylight it darkens shadows too much. Use ReShade's preset switch or effect toggle key when the
sun goes down. (A later WhiskeesFX version could switch it by sim time.)

Tune in the sim: if the cockpit gets too dark, lower BlackPoint to 6; if the ground is still brown, lower the
lift's red value to 0.94.
