# P5 R21 only. No router operations. Produces a separate stock TFTP directory.
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression.FileSystem
$dir = Join-Path $PSScriptRoot 'Stock-R21'
if (Test-Path -LiteralPath $dir) { throw 'Stock-R21 exists. Use a new directory.' }
$zip = [IO.Path]::GetTempFileName()
$tmp = Join-Path $PSScriptRoot ([guid]::NewGuid().ToString())
try {
    Invoke-WebRequest -UseBasicParsing -Uri 'https://www.cudy.com/cdn/shop/files/P5-R21-2.4.27-20260303-183038-sysupgrade.zip?v=8393908796286737834' -OutFile $zip -TimeoutSec 120
    if ((Get-Item $zip).Length -ne 20266575 -or (Get-FileHash $zip).Hash -ne '785b2d6029e386fc67c8d523edd361003199be0d4beac76bce3abee63dbd5b6e') { throw 'ZIP mismatch' }
    $archive = [IO.Compression.ZipFile]::OpenRead($zip)
    try {
        $items = @($archive.Entries | Where-Object { $_.Length -eq 22807419 -and $_.Name })
        if ($items.Count -ne 1) { throw 'Unexpected ZIP contents' }
        [IO.Compression.ZipFileExtensions]::ExtractToFile($items[0],$tmp)
    } finally { $archive.Dispose() }
    if ((Get-FileHash $tmp).Hash -ne '4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62') { throw 'BIN mismatch' }
    New-Item -ItemType Directory -Path $dir -ErrorAction Stop | Out-Null
    [IO.File]::Move($tmp,(Join-Path $dir 'recovery.bin'))
    Write-Host "Verified Cudy P5 R21 2.4.27 in $dir. OEM recovery only."
} finally {
    Remove-Item -LiteralPath $zip,$tmp -Force -ErrorAction SilentlyContinue
}
