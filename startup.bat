@echo off
set "target=%appdata%\bellringer\run.cmd"
set "workdir=%appdata%\bellringer"
set "shortcut=%appdata%\Microsoft\Windows\Start Menu\Programs\Startup\bellringer.lnk"
set "vbs=%temp%\MakeShortcut.vbs"

echo Set WshShell = WScript.CreateObject("WScript.Shell") > "%vbs%"
echo Set Shortcut = WshShell.CreateShortcut("%shortcut%") >> "%vbs%"
echo Shortcut.TargetPath = "%target%" >> "%vbs%"
echo Shortcut.WorkingDirectory = "%workdir%" >> "%vbs%"
echo Shortcut.Save >> "%vbs%"

cscript //nologo "%vbs%"
del "%vbs%"
