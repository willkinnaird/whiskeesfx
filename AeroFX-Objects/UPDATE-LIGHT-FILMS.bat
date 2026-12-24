@echo off
title WhiskeesFX - lighter frost and de-icing objects
rem 24 Dec (frame rate): the frost haze and de-icing fluid film rebuilt from a coarse grid (a few thousand triangles
rem per aircraft instead of ~200,000), far fewer glitter flecks, and the detailed model only up close (LOD 50, was 25).
rem Replaces the WFX_Frost_* and WFX_Deiced_* objects in PackageSources. Snow objects and the package list are untouched.
cd /d "%~dp0"
if not exist "light-films.zip" ( echo light-films.zip is missing - put it next to this file. & pause & exit /b 1 )
tar -xf "light-films.zip" -C .
if errorlevel 1 ( echo Unpacking failed. & pause & exit /b 1 )
echo Done. Now: open WhiskeesFX_AeroFX_Objects.xml in Dev Mode, Build All, then run INSTALL-AEROFX-OBJECTS.bat.
pause
