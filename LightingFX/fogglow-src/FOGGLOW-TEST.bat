@echo off
rem WhiskeesFX fog glow test v9. Needs: the fog glow package built (BUILD-FOGGLOW.bat, sim closed), then the sim
rem running with a flight loaded at the airport. Log: C:\WFXBuild\fogglow\fogglow-log.txt
cd /d "%~dp0"
set /p ICAO=Airport ICAO (e.g. EGHQ): 
echo.
echo Which look?
echo   1 = Soft        soft beams, white up and red low, plus light on the ground
echo   2 = SoftBright  the same, brighter
echo   3 = SoftWide    longer, wider beams (90 m)
echo   4 = Bands       no texture (if 1-3 show nothing): faint bright bands
set /p LOOK=Choose 1-4: 
set L=soft
if "%LOOK%"=="2" set L=softbright
if "%LOOK%"=="3" set L=softwide
if "%LOOK%"=="4" set L=bands
echo.
echo When?
echo   1 = only in fog or cloud (normal)
echo   2 = always on (to look at them in any weather)
set /p MODE=Choose 1 or 2: 
set FLAG=
if "%MODE%"=="2" set FLAG=-always
FogGlow9.exe %ICAO% %L% %FLAG%
