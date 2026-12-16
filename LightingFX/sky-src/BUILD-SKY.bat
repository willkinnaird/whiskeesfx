@echo off
rem WhiskeesFX LightingFX sky traffic: build with the MSFS 2024 SDK and install into Community. Close MSFS first.
set SRC=C:\WFXBuild\sky
set COMM=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community
cd /d "%SRC%"
if exist "%SRC%\Packages" rmdir /s /q "%SRC%\Packages"
"C:\MSFS 2024 SDK\Tools\bin\fspackagetool.exe" "%SRC%\WFXSkyProject.xml" -forcesteam -rebuild -nopause > "%SRC%\build-log.txt" 2>&1
if not exist "%SRC%\Packages\z-whiskeesfx-lightingfx-sky\layout.json" (type "%SRC%\_PackageInt\_RPTErrors.xml" & echo. & echo BUILD FAILED & pause & exit /b 1)
if exist "%COMM%\z-whiskeesfx-lightingfx-sky" rmdir /s /q "%COMM%\z-whiskeesfx-lightingfx-sky"
xcopy /e /i /q /y "%SRC%\Packages\z-whiskeesfx-lightingfx-sky" "%COMM%\z-whiskeesfx-lightingfx-sky" >nul
echo. & echo Built and installed. Start anywhere in the UK at night and look around the sky.
pause
