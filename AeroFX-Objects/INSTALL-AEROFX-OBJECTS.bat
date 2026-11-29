@echo off
title WhiskeesFX AeroFX objects installer
rem Copies the built objects package (Dev Mode "Build All" output) into Community.
set "SRC=%~dp0Packages\whiskeesfx-aerofx-objects"
set "DST=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community\whiskeesfx-aerofx-objects"
if not exist "%SRC%\layout.json" (
  echo Built package not found: %SRC%
  echo Open WhiskeesFX_AeroFX_Objects.xml in Dev Mode and click Build All first.
  pause & exit /b 1
)
robocopy "%SRC%" "%DST%" /MIR /COPY:DAT /DCOPY:T /NFL /NDL /NJH /NJS /NP
if errorlevel 8 ( echo Copy failed. & pause & exit /b 1 )
echo Done: %DST%
echo Restart the sim (new Community packages only load at start-up).
pause
