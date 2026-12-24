@echo off
rem WhiskeesFX frame-rate check: swap our packages in and out of Community, so the same spot can be measured with
rem and without them (then FPS-TEST.bat). Close MSFS and the WhiskeesFX app first: the app puts its own packages back.
set COMM=%APPDATA%\Microsoft Flight Simulator 2024\Packages\Community
set PARK=C:\WFXBuild\fps-parked
if not exist "%PARK%" mkdir "%PARK%"
tasklist /fi "imagename eq FlightSimulator2024.exe" | find /i "FlightSimulator2024.exe" >nul && (echo Close the sim first. & pause & exit /b 1)
echo Airport lights?
echo   1 = as now, from the app (with the Up light)
echo   2 = new build without the Up light (run C:\WFXBuild\airport\BUILD-AIRPORT.bat first)
echo   3 = none: the sim's own
set /p A=Choose 1-3: 
echo.
echo Street lights (UK)?  1 = on   2 = off
set /p S=Choose 1 or 2: 
set "AOLD=0" & set "ANEW=0" & set "ST=1"
if "%A%"=="1" set "AOLD=1"
if "%A%"=="2" set "ANEW=1"
if "%S%"=="2" set "ST=0"
call :put z-whiskeesfx-lightingfx-airportlights %AOLD%
call :put z-whiskeesfx-lightingfx-airport %ANEW%
call :put z-whiskeesfx-lightingfx-streetlights %ST%
echo.
echo Now in Community:
dir /b "%COMM%" | find /i "lightingfx"
echo.
echo Start the sim at night, park at the same spot each time, then run FPS-TEST.bat.
echo When you're done, choose 1 and 1 to put things back as they were.
pause
exit /b

:put
if "%2"=="1" (
  if exist "%PARK%\%1" if not exist "%COMM%\%1" move "%PARK%\%1" "%COMM%\" >nul
) else (
  if exist "%COMM%\%1" (if exist "%PARK%\%1" rmdir /s /q "%PARK%\%1") & move "%COMM%\%1" "%PARK%\" >nul
)
exit /b
