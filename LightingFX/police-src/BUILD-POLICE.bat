@echo off
rem WhiskeesFX police light bar: build with the MSFS 2024 SDK and install into Community.
rem Close MSFS first (the Steam build tool starts its own copy of the sim to compile).
set SRC=C:\WFXBuild\police
set COMM=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community
cd /d "%SRC%"
if exist "%SRC%\Packages" rmdir /s /q "%SRC%\Packages"
set OLDP=%SRC%\PackageSources\SimObjects\GroundVehicles\WFX_Police_Lightbar\presets\whiskeesfx\Lightbar_Blue
if exist "%OLDP%" rmdir /s /q "%OLDP%"
"C:\MSFS 2024 SDK\Tools\bin\fspackagetool.exe" "%SRC%\WFXPoliceProject.xml" -forcesteam -rebuild -nopause > "%SRC%\build-log.txt" 2>&1
type "%SRC%\build-log.txt"
if not exist "%SRC%\Packages\z-whiskeesfx-police-test\layout.json" (
  echo.
  echo BUILD FAILED - see C:\WFXBuild\police\build-log.txt
  pause
  exit /b 1
)
if exist "%COMM%\z-whiskeesfx-police-test" rmdir /s /q "%COMM%\z-whiskeesfx-police-test"
xcopy /e /i /y "%SRC%\Packages\z-whiskeesfx-police-test" "%COMM%\z-whiskeesfx-police-test" >nul
echo.
echo Built and installed. Start the sim and run PoliceCarTest.bat.
pause
