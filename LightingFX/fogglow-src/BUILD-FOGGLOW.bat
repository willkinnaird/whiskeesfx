@echo off
rem WhiskeesFX LightingFX fog glow test: build with the MSFS 2024 SDK and install into Community. Close MSFS first.
set SRC=C:\WFXBuild\fogglow
set COMM=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community
cd /d "%SRC%"
if exist "%SRC%\Packages" rmdir /s /q "%SRC%\Packages"
"C:\MSFS 2024 SDK\Tools\bin\fspackagetool.exe" "%SRC%\WFXFogGlowProject.xml" -forcesteam -rebuild -nopause > "%SRC%\build-log.txt" 2>&1
if not exist "%SRC%\Packages\z-whiskeesfx-lightingfx-fogglow\layout.json" (type "%SRC%\_PackageInt\_RPTErrors.xml" & echo. & echo BUILD FAILED & pause & exit /b 1)
if exist "%COMM%\z-whiskeesfx-lightingfx-fogglow" rmdir /s /q "%COMM%\z-whiskeesfx-lightingfx-fogglow"
xcopy /e /i /q /y "%SRC%\Packages\z-whiskeesfx-lightingfx-fogglow" "%COMM%\z-whiskeesfx-lightingfx-fogglow" >nul
echo. & echo Built and installed. Now start the sim, load a flight, then run FOGGLOW-TEST.bat.
pause
