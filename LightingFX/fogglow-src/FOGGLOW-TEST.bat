@echo off
rem WhiskeesFX fog glow test v8. Needs: the fog glow package built (BUILD-FOGGLOW.bat, sim closed), then the sim
rem running with a flight loaded at the airport. Log: C:\WFXBuild\fogglow\fogglow-log.txt
cd /d "%~dp0"
set /p ICAO=Airport ICAO (e.g. EGHQ): 
echo.
echo Which look?
echo   1 = Fan        see-through glowing beams and glow balls, soft
echo   2 = FanBright  the same, stronger and shorter
echo   3 = Lamp       real lamps only: white beam up, red beam low and onto the ground
echo   4 = FanLamp    1 and 3 together
set /p LOOK=Choose 1-4: 
set L=fan
if "%LOOK%"=="2" set L=fanbright
if "%LOOK%"=="3" set L=lamp
if "%LOOK%"=="4" set L=fanlamp
echo.
echo When?
echo   1 = only in fog or cloud (normal)
echo   2 = always on (to look at them in any weather)
set /p MODE=Choose 1 or 2: 
set FLAG=
if "%MODE%"=="2" set FLAG=-always
FogGlow8.exe %ICAO% %L% %FLAG%
