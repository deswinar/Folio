@echo off
setlocal
set "FOLIO_SOURCE=%~dp0"
set "FOLIO_DEST=%LOCALAPPDATA%\Programs\Folio Markdown"
if not exist "%FOLIO_SOURCE%Folio.exe" (
  echo Folio.exe is missing. Extract the entire ZIP first.
  pause
  exit /b 1
)
if not exist "%FOLIO_DEST%" mkdir "%FOLIO_DEST%"
copy /Y "%FOLIO_SOURCE%Folio.exe" "%FOLIO_DEST%\Folio.exe" >nul || goto error
copy /Y "%FOLIO_SOURCE%Uninstall.cmd" "%FOLIO_DEST%\Uninstall.cmd" >nul || goto error
powershell.exe -NoLogo -NoProfile -Command "$ErrorActionPreference='Stop'; $dir=$env:FOLIO_DEST; $exe=Join-Path $dir 'Folio.exe'; $w=New-Object -ComObject WScript.Shell; $s=$w.CreateShortcut((Join-Path ([Environment]::GetFolderPath('Programs')) 'Folio.lnk')); $s.TargetPath=$exe; $s.WorkingDirectory=$dir; $s.IconLocation=$exe+',0'; $s.Description='Folio Markdown Viewer'; $s.Save(); $u=$w.CreateShortcut((Join-Path ([Environment]::GetFolderPath('Programs')) 'Uninstall Folio.lnk')); $u.TargetPath=Join-Path $dir 'Uninstall.cmd'; $u.WorkingDirectory=$dir; $u.Save(); $key='HKCU:\Software\Classes\Applications\Folio.exe'; New-Item ($key+'\shell\open\command') -Force | Out-Null; Set-Item ($key+'\shell\open\command') -Value ('{0}{1}{0} {0}%%1{0}' -f [char]34,$exe); New-Item ($key+'\SupportedTypes') -Force | Out-Null; foreach($ext in '.md','.markdown','.mdown','.mkd','.mdx'){New-ItemProperty ($key+'\SupportedTypes') -Name $ext -Value '' -PropertyType String -Force | Out-Null}; New-ItemProperty $key -Name FriendlyAppName -Value 'Folio Markdown' -Force | Out-Null" || goto error
echo.
echo Folio installed. You can find it in the Start menu.
start "" "%FOLIO_DEST%\Folio.exe"
pause
exit /b 0
:error
echo Installation could not finish. Close Folio and try again, or run Folio.exe directly.
pause
exit /b 1
