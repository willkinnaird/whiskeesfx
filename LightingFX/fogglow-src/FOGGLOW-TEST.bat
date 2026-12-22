@echo off
rem WhiskeesFX fog glow test. Needs: the fog glow package built (BUILD-FOGGLOW.bat), the sim running with a flight loaded.
rem Log: C:\WFXBuild\fogglow\fogglow-log.txt
cd /d "%~dp0"
set /p ICAO=Airport ICAO (e.g. EGKK): 
echo.
echo 1 = only in fog (visibility under 1 km) or cloud (normal)
echo 2 = always on (to look at them)
echo 3 = frame rate test (2 minutes: 30 s off, 30 s on, twice)
set /p MODE=Choose 1, 2 or 3: 
set FLAG=
if "%MODE%"=="2" set FLAG=-always
if "%MODE%"=="3" set FLAG=-bench
FogGlow7.exe %ICAO% %FLAG%
