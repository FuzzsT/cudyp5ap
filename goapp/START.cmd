@echo off
setlocal
set "ARCH=x86"
if /I "%PROCESSOR_ARCHITECTURE%"=="AMD64" set "ARCH=x64"
if defined PROCESSOR_ARCHITEW6432 set "ARCH=x64"
start "" "%~dp0P5-Go-%ARCH%.exe" %*
