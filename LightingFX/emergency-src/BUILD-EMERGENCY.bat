@echo off
rem WhiskeesFX LightingFX emergency vehicles: build with the MSFS 2024 SDK and install into Community. Close MSFS first.
set SRC=C:\WFXBuild\emergency
set COMM=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community
cd /d "%SRC%"
if exist "%SRC%\Packages" rmdir /s /q "%SRC%\Packages"
"C:\MSFS 2024 SDK\Tools\bin\fspackagetool.exe" "%SRC%\WFXEmergencyProject.xml" -forcesteam -rebuild -nopause > "%SRC%\build-log.txt" 2>&1
if not exist "%SRC%\Packages\z-whiskeesfx-lightingfx-emergency\layout.json" (type "%SRC%\_PackageInt\_RPTErrors.xml" & echo. & echo BUILD FAILED & pause & exit /b 1)
if exist "%COMM%\z-whiskeesfx-lightingfx-emergency" rmdir /s /q "%COMM%\z-whiskeesfx-lightingfx-emergency"
xcopy /e /i /q /y "%SRC%\Packages\z-whiskeesfx-lightingfx-emergency" "%COMM%\z-whiskeesfx-lightingfx-emergency" >nul
echo. & echo Built and installed. Fly low over a motorway or city at night and look for blue lights.
pause
