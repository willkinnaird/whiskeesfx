@echo off
rem WhiskeesFX LightingFX airport lights: build with the MSFS 2024 SDK and install into Community. Close MSFS first.
set SRC=C:\WFXBuild\airport
set COMM=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community
cd /d "%SRC%"
if exist "%SRC%\Packages" rmdir /s /q "%SRC%\Packages"
"C:\MSFS 2024 SDK\Tools\bin\fspackagetool.exe" "%SRC%\WFXAirportProject.xml" -forcesteam -rebuild -nopause > "%SRC%\build-log.txt" 2>&1
if not exist "%SRC%\Packages\z-whiskeesfx-lightingfx-airport\layout.json" (type "%SRC%\_PackageInt\_RPTErrors.xml" & echo. & echo BUILD FAILED & pause & exit /b 1)
if exist "%COMM%\z-whiskeesfx-lightingfx-airport" rmdir /s /q "%COMM%\z-whiskeesfx-lightingfx-airport"
xcopy /e /i /q /y "%SRC%\Packages\z-whiskeesfx-lightingfx-airport" "%COMM%\z-whiskeesfx-lightingfx-airport" >nul
echo. & echo Built and installed. Start at any airport at night and look at the runway and taxiway lights.
pause
