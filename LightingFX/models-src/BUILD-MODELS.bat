@echo off
rem WhiskeesFX LightingFX traffic lights: build with the MSFS 2024 SDK. Close MSFS first.
rem Builds into C:\WFXBuild\models\Packages. The WhiskeesFX app carries the result and installs it (LightingFX >
rem Roads and airports > Traffic lights), so this no longer copies anything into Community.
set SRC=C:\WFXBuild\models
cd /d "%SRC%"
if exist "%SRC%\Packages" rmdir /s /q "%SRC%\Packages"
"C:\MSFS 2024 SDK\Tools\bin\fspackagetool.exe" "%SRC%\WFXModelsProject.xml" -forcesteam -rebuild -nopause > "%SRC%\build-log.txt" 2>&1
if not exist "%SRC%\Packages\z-whiskeesfx-lightingfx-models\layout.json" (type "%SRC%\_PackageInt\_RPTErrors.xml" & echo. & echo BUILD FAILED - details in %APPDATA%\Microsoft Flight Simulator 2024\BuilderLogError.txt & pause & exit /b 1)
dir /b "%SRC%\Packages\z-whiskeesfx-lightingfx-models\scenery\whiskeesfx"
echo. & echo Built. Tell Claude it's done.
pause
