@echo off
setlocal
cd /d "%~dp0"
chcp 65001 >nul
set "ARCH=x86"
if /I "%PROCESSOR_ARCHITECTURE%"=="AMD64" set "ARCH=x64"
if defined PROCESSOR_ARCHITEW6432 set "ARCH=x64"
P5-LAN-LOADER-%ARCH%.exe --gui
pause
