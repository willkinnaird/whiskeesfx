@echo off
rem WhiskeesFX LightingFX UK street lights: download the map data, write the scenery, build it with the MSFS 2024 SDK
rem and install it into Community. Close MSFS first. The first full run downloads for a while (about 130 squares of
rem map); the data is kept in osm\ so later runs are quick. Map data (c) OpenStreetMap contributors, ODbL 1.0.
set SRC=C:\WFXBuild\streets
set PKG=z-whiskeesfx-lightingfx-streetlights
set COMM=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community
cd /d "%SRC%"
echo 1 = darker countryside only (the sim's street lights taken out outside towns and villages)
echo 2 = darker countryside and our own lamps where the map knows of real ones
echo 3 = try 2 on one square first: London Gatwick and the Surrey/Sussex countryside (51N to 52N, 1W to 0)
set /p MODE=Choose 1, 2 or 3: 
set ARGS=-mode full
if "%MODE%"=="1" set ARGS=-mode dark
if "%MODE%"=="3" set ARGS=-mode full -only 51,-1
set /p SOD=Share of old orange sodium lamps where the map doesn't say, in percent (Enter = 25): 
if "%SOD%"=="" set SOD=25
StreetLights.exe -out PackageSources\scenery -cache osm %ARGS% -sodium %SOD%
if errorlevel 1 (echo. & echo MAP STEP FAILED & pause & exit /b 1)
if exist "%SRC%\Packages" rmdir /s /q "%SRC%\Packages"
echo. & echo Building with the SDK (a big area can take a while)...
"C:\MSFS 2024 SDK\Tools\bin\fspackagetool.exe" "%SRC%\WFXStreetsProject.xml" -forcesteam -rebuild -nopause > "%SRC%\build-log.txt" 2>&1
if not exist "%SRC%\Packages\%PKG%\layout.json" (type "%SRC%\_PackageInt\_RPTErrors.xml" & echo. & echo BUILD FAILED & pause & exit /b 1)
if exist "%COMM%\%PKG%" rmdir /s /q "%COMM%\%PKG%"
xcopy /e /i /q /y "%SRC%\Packages\%PKG%" "%COMM%\%PKG%" >nul
echo. & type streetlights-summary.txt
echo Built and installed. Fly at night over the countryside: roads between towns should now be dark.
pause
