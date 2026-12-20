@echo off
setlocal
set "ARCH=x86"
if /I "%PROCESSOR_ARCHITECTURE%"=="AMD64" set "ARCH=x64"
if defined PROCESSOR_ARCHITEW6432 set "ARCH=x64"
set "P5EXE=%~dp0P5-Go-%ARCH%.exe"
powershell.exe -NoProfile -Command "Start-Process -Verb RunAs -FilePath $env:P5EXE"
