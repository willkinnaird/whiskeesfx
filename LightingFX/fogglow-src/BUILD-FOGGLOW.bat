@echo off

rem WhiskeesFX LightingFX fog glow test: build with the MSFS 2024 SDK and install into Community. Close MSFS first.

set SRC=C:\WFXBuild\fogglow

set COMM=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community

cd /d "%SRC%"

if exist "%SRC%\Packages" rmdir /s /q "%SRC%\Packages"
rem New test files can arrive as one zip: unpack it over the source, then remove it
if exist "%SRC%\fogglow-update.zip" (powershell -NoProfile -Command "Expand-Archive -Force -LiteralPath '%SRC%\fogglow-update.zip' -DestinationPath '%SRC%'" && del "%SRC%\fogglow-update.zip")
rem Tidy earlier test looks: remove look folders no longer built, and any old common\texture folders (not allowed there)
setlocal enabledelayedexpansion
set GV=%SRC%\PackageSources\SimObjects\GroundVehicles
for /d %%D in ("%GV%\WFX_FogPapi_*" "%GV%\WFX_FogEdge_*") do (
  set KEEP=0
  for %%K in (Bands BandsBright BeadsA BeadsD) do (
    if /i "%%~nxD"=="WFX_FogPapi_%%K" set KEEP=1
    if /i "%%~nxD"=="WFX_FogEdge_%%K" set KEEP=1
  )
  if "!KEEP!"=="0" (rmdir /s /q "%%D") else (
    if exist "%%D\common\texture" rmdir /s /q "%%D\common\texture"
    if exist "%%D\common\model\Glow.gltf" del /q "%%D\common\model\Glow.gltf" "%%D\common\model\Glow.bin"
  )
)
endlocal

"C:\MSFS 2024 SDK\Tools\bin\fspackagetool.exe" "%SRC%\WFXFogGlowProject.xml" -forcesteam -rebuild -nopause > "%SRC%\build-log.txt" 2>&1

if not exist "%SRC%\Packages\z-whiskeesfx-lightingfx-fogglow\layout.json" (type "%SRC%\_PackageInt\_RPTErrors.xml" & echo. & echo BUILD FAILED & pause & exit /b 1)

if exist "%COMM%\z-whiskeesfx-lightingfx-fogglow" rmdir /s /q "%COMM%\z-whiskeesfx-lightingfx-fogglow"

xcopy /e /i /q /y "%SRC%\Packages\z-whiskeesfx-lightingfx-fogglow" "%COMM%\z-whiskeesfx-lightingfx-fogglow" >nul

echo. & echo Built and installed. Now start the sim, load a flight, then run FOGGLOW-TEST.bat.

pause

