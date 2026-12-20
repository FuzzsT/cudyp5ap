$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$csc = Join-Path $env:WINDIR 'Microsoft.NET\Framework\v4.0.30319\csc.exe'
if (!(Test-Path $csc)) { throw 'Install .NET Framework 4.8 build tools' }
New-Item -ItemType Directory -Force -Path dist | Out-Null
$sources = Get-Content -LiteralPath 'Sources.rsp'
foreach ($arch in 'x64','x86') {
    $flags = @('/nologo','/optimize+',"/platform:$arch",'/r:System.Windows.Forms.dll','/r:System.Drawing.dll','/r:System.dll','/r:System.Core.dll','/r:System.IO.Compression.dll','/codepage:65001')
    & $csc @flags /target:exe /main:Tests "/out:Tests-$arch.exe" @sources Tests.cs
    if ($LASTEXITCODE) { throw "Test compile failed $arch" }
    & ".\Tests-$arch.exe"
    if ($LASTEXITCODE) { throw "Tests failed $arch" }
    & $csc @flags /target:winexe "/out:dist\CudyP5-AIO-$arch.exe" @sources
    if ($LASTEXITCODE) { throw "Build failed $arch" }
}
Copy-Item -LiteralPath README.md,START.cmd -Destination dist\
& .\START.cmd --check
if ($LASTEXITCODE) { throw 'Source launcher failed' }
& .\dist\START.cmd --check
if ($LASTEXITCODE) { throw 'Portable launcher failed' }
Get-FileHash -Path dist\*.exe,dist\START.cmd,dist\README.md -Algorithm SHA256 | ForEach-Object {
    "$($_.Hash)  $(Split-Path $_.Path -Leaf)"
} | Set-Content dist\SHA256SUMS -Encoding ascii
