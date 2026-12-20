@echo off
setlocal EnableExtensions DisableDelayedExpansion
pushd "%~dp0" || exit /b 1
set "ARCH=x86"
if /I "%PROCESSOR_ARCHITECTURE%"=="AMD64" set "ARCH=x64"
if defined PROCESSOR_ARCHITEW6432 set "ARCH=x64"
set "APP=CudyP5-AIO-%ARCH%.exe"
if not exist "Sources.rsp" goto ready
set "COMPILER=%SystemRoot%\Microsoft.NET\Framework\v4.0.30319\csc.exe"
if not exist "%COMPILER%" goto failed
if not exist "local\" mkdir "local"
if not exist "local\" goto failed
set "APP=local\CudyP5-AIO-%ARCH%.exe"
echo Budowanie programu dla Windows %ARCH%...
"%COMPILER%" /nologo /codepage:65001 /optimize+ /platform:%ARCH% /target:winexe /r:System.Windows.Forms.dll /r:System.Drawing.dll /r:System.dll /r:System.Core.dll /r:System.IO.Compression.dll "/out:%APP%" @Sources.rsp
if errorlevel 1 goto failed
:ready
if not exist "%APP%" goto failed
if /I "%~1"=="--check" goto done
start "" "%CD%\%APP%"
if errorlevel 1 goto failed
:done
popd
exit /b 0
:failed
echo Nie mozna uruchomic P5 AIO. Rozpakuj caly ZIP do zapisywalnego folderu i sprawdz .NET Framework 4.8.
if /I not "%~1"=="--check" pause
popd
exit /b 1
