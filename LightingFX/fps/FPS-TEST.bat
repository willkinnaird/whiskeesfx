@echo off
rem WhiskeesFX frame-rate check: the sim's average frame rate over 60 s at one spot, nothing placed. Run with the sim
rem running and a flight loaded; leave the camera still. Results are kept in C:\WFXBuild\fps-results.txt.
cd /d C:\WFXBuild\fogglow
set /p ICAO=Airport ICAO (e.g. EGLL): 
set /p WFX_LABEL=What's installed, in a few words (e.g. airport old, streets on): 
echo.
echo Measuring for about a minute: don't touch the sim...
FogGlow11.exe %ICAO% -fps
echo.
echo All results so far:
type C:\WFXBuild\fps-results.txt
