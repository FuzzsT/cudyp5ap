$ErrorActionPreference = 'Stop'
try {
  $ssh = Get-Command ssh.exe -ErrorAction Stop
  $scp = Get-Command scp.exe -ErrorAction Stop
  Add-Type -AssemblyName System.Windows.Forms
  $dialog = New-Object System.Windows.Forms.OpenFileDialog
  $dialog.Title = 'Wybierz P5 RC3 sysupgrade (tylko dzialajacy OpenWrt)'
  $dialog.Filter = 'Firmware (*.bin)|*.bin'
  if ($dialog.ShowDialog() -ne [System.Windows.Forms.DialogResult]::OK) { return }
  $file = Get-Item -LiteralPath $dialog.FileName
  $expected = '83066ddbb380c06ae47eae5a5f2fe31c3660ca431e9247ee1f02a10cc8228aa9'
  $sha = (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
  Write-Host "SHA-256: $sha"
  if ($file.Length -ne 16466179 -or $sha -ne $expected) { throw 'Nie jest to przypiety P5 RC3 dual-slot sysupgrade. Nie wysylam.' }
  $address = (Read-Host 'IPv4 dzialajacego OpenWrt P5 (192.168.1.x)').Trim()
  $ip = $null
  if (-not [System.Net.IPAddress]::TryParse($address,[ref]$ip) -or $ip.AddressFamily -ne [System.Net.Sockets.AddressFamily]::InterNetwork -or $ip.ToString() -ne $address) { throw 'Nieprawidlowy IPv4.' }
  $b = $ip.GetAddressBytes()
  if ($b[0] -ne 192 -or $b[1] -ne 168 -or $b[2] -ne 1 -or $b[3] -in @(0,88,255)) { throw 'Wymagany adres P5 w izolowanej sieci 192.168.1.0/24.' }
  if ((Read-Host 'Czy to Twoj P5 z uruchomionym OpenWrt, na izolowanym LAN? Wpisz TAK') -cne 'TAK') { return }
  $target = "root@$address"
  Write-Host 'Sprawdz odcisk klucza hosta SSH i potwierdz tozsamosc P5. Nie omijaj weryfikacji.'
  $probe = & $ssh.Source '-o' 'ConnectTimeout=8' $target 'cat /tmp/sysinfo/board_name; cat /proc/mtd; df -k /tmp'
  if ($LASTEXITCODE -ne 0) { throw 'Brak dostepu SSH do dzialajacego OpenWrt.' }
  $lines = @($probe)
  $report = $lines -join "`n"
  Write-Host $report
  # The exact P5 name and the dual stock 36 MiB raw MTD partitions must agree.
  if (-not ($lines | Where-Object { $_.Trim() -ceq 'cudy,p5' })) { throw 'Brak potwierdzenia board_name cudy,p5.' }
  if ($report -notmatch '(?im)^mtd\d+:\s+02400000\s+[0-9a-f]{8}\s+"rootfs"\s*$' -or $report -notmatch '(?im)^mtd\d+:\s+02400000\s+[0-9a-f]{8}\s+"rootfs_1"\s*$') { throw 'Nie potwierdzono stock dual-slot 36 MiB; nie wysylam.' }
  $freeLine = $lines | Where-Object { $_ -match '^\S+\s+\d+\s+\d+\s+\d+\s+\d+%\s+/tmp\s*$' } | Select-Object -Last 1
  if (-not $freeLine) { throw 'Nie odczytano wolnego miejsca /tmp.' }
  $availableKB = [long](($freeLine.Trim() -split '\s+')[3])
  if ($availableKB -lt [Math]::Ceiling($file.Length/1024) + 4096) { throw 'Za malo miejsca w /tmp.' }
  if ((Read-Host 'P5 i layout rozpoznane. Przeslac plik do /tmp i wykonac tylko sysupgrade -T? Wpisz TAK') -cne 'TAK') { return }
  $remote = '/tmp/p5-upload-' + [Guid]::NewGuid().ToString('N').Substring(0,12) + '.bin'
  & $scp.Source '-O' '-o' 'ConnectTimeout=8' $file.FullName "$($target):$remote"
  if ($LASTEXITCODE -ne 0) { throw 'SCP nie zakonczyl transferu.' }
  $remoteHash = & $ssh.Source '-o' 'ConnectTimeout=8' $target "sha256sum $remote"
  if ($LASTEXITCODE -ne 0 -or (($remoteHash -join ' ').Trim().Split(' ')[0]).ToLowerInvariant() -ne $sha) { throw 'SHA-256 po stronie P5 niezgodny. Nie instaluj.' }
  & $ssh.Source '-o' 'ConnectTimeout=8' $target "sysupgrade -T $remote"
  if ($LASTEXITCODE -ne 0) { throw 'OpenWrt odrzucilo obraz. Nie wymuszaj instalacji.' }
  Write-Host "PASS: SHA-256 i sysupgrade -T. Plik: $remote. NIE FLASHOWANO." -ForegroundColor Green
  Write-Host 'Instalacja to osobna decyzja po kopii zapasowej. Plik w /tmp znika po restarcie.'
} catch {
  Write-Host $_.Exception.Message -ForegroundColor Red
  exit 1
}
