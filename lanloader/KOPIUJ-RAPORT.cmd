@echo off
setlocal
cd /d "%~dp0"
set "ARCH=x86"
if /i "%PROCESSOR_ARCHITECTURE%"=="AMD64" set "ARCH=x64"
if defined PROCESSOR_ARCHITEW6432 set "ARCH=x64"
P5-LAN-LOADER-%ARCH%.exe --logs --copy %*
pause
