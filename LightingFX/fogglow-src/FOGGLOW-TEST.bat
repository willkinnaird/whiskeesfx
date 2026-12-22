@echo off
rem WhiskeesFX fog glow test v11. Needs: the fog glow package built (BUILD-FOGGLOW.bat, sim closed), then the sim
rem running with a flight loaded at the airport. Log: C:\WFXBuild\fogglow\fogglow-log.txt
cd /d "%~dp0"
set /p ICAO=Airport ICAO (e.g. EGHQ): 
echo.
echo Which look? (edge lights are the soft round Ghost glow from last time in all of them)
echo   1 = Bands        last time's look 4 soft rays, now pointing down the approach
echo   2 = BandsBright  the same, twice as strong and wider
echo   3 = BeadsA       beams made of a row of soft round glows, fading out
echo   4 = BeadsD       the same, fading by getting darker instead
set /p LOOK=Choose 1-4: 
set L=bands
if "%LOOK%"=="2" set L=bandsbright
if "%LOOK%"=="3" set L=beadsa
if "%LOOK%"=="4" set L=beadsd
echo.
echo When?
echo   1 = only in fog or cloud (normal)
echo   2 = always on (to look at them in any weather)
set /p MODE=Choose 1 or 2: 
set FLAG=
if "%MODE%"=="2" set FLAG=-always
FogGlow11.exe %ICAO% %L% %FLAG%
