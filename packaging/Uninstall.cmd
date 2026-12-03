@echo off
setlocal
set "FOLIO_DEST=%LOCALAPPDATA%\Programs\Folio Markdown"
cd /d "%TEMP%"
choice /C YN /M "Remove Folio from this PC? Your Markdown files and settings will stay unchanged."
if errorlevel 2 exit /b 0
powershell.exe -NoLogo -NoProfile -Command "$p=[Environment]::GetFolderPath('Programs'); foreach($n in 'Folio.lnk','Uninstall Folio.lnk'){Remove-Item (Join-Path $p $n) -ErrorAction SilentlyContinue}; Remove-Item 'HKCU:\Software\Classes\Applications\Folio.exe' -Recurse -Force -ErrorAction SilentlyContinue"
if exist "%FOLIO_DEST%\Folio.exe" del /q "%FOLIO_DEST%\Folio.exe"
if exist "%FOLIO_DEST%\Folio.exe" (
 echo Close Folio and try again.
 pause
 exit /b 1
)
echo Folio removed.
rem Leave only the uninstaller if it is currently running; it can be deleted manually.
if /I not "%~dp0"=="%FOLIO_DEST%\" (
 if exist "%FOLIO_DEST%\Uninstall.cmd" del /q "%FOLIO_DEST%\Uninstall.cmd"
 rd "%FOLIO_DEST%" 2>nul
)
pause
