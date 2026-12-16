@echo off
rem Installs the prebuilt LightingFX Fenix light package into the Community folder.
rem It replaces only WhiskeesFX's own z-/aaa-whiskeesfx-lightingfx-fenix folders. Restart the sim afterwards.
setlocal
set COMM=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community
if not exist "%COMM%" ( echo Community folder not found: %COMM% & pause & exit /b 1 )
if exist "%COMM%\z-whiskeesfx-lightingfx-fenix" rmdir /s /q "%COMM%\z-whiskeesfx-lightingfx-fenix"
if exist "%COMM%\aaa-whiskeesfx-lightingfx-fenix" rmdir /s /q "%COMM%\aaa-whiskeesfx-lightingfx-fenix"
robocopy "%~dp0z-whiskeesfx-lightingfx-fenix" "%COMM%\z-whiskeesfx-lightingfx-fenix" /E /NFL /NDL /NJH /NJS
echo.
echo Installed to %COMM%\z-whiskeesfx-lightingfx-fenix
echo Restart MSFS 2024 completely to see the change.
echo If nothing changes, rename that folder to aaa-whiskeesfx-lightingfx-fenix and restart again.
pause
