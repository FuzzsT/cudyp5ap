$ErrorActionPreference = 'Stop'
try {
  $scp = Get-Command scp.exe -ErrorAction Stop
  $ssh = Get-Command ssh.exe -ErrorAction Stop
  Add-Type -AssemblyName System.Windows.Forms
  $dialog = New-Object System.Windows.Forms.OpenFileDialog
  $dialog.Title = 'Wybierz obraz do wysłania do działającego OpenWrt'
  $dialog.Filter = 'Firmware (*.bin;*.itb;*.ubi)|*.bin;*.itb;*.ubi|Wszystkie pliki (*.*)|*.*'
  if ($dialog.ShowDialog() -ne [System.Windows.Forms.DialogResult]::OK) { return }
  $file = Get-Item -LiteralPath $dialog.FileName
  if ($file.Length -le 0 -or $file.Length -gt 32MB) { throw 'Plik musi mieć 1 B–32 MiB (ograniczenie pamięci RAM P5).' }
  $address = (Read-Host 'Prywatny IPv4 działającego OpenWrt (np. 192.168.1.1)').Trim()
  $ip = $null
  if (-not [System.Net.IPAddress]::TryParse($address,[ref]$ip) -or $ip.AddressFamily -ne [System.Net.Sockets.AddressFamily]::InterNetwork -or $ip.ToString() -ne $address) { throw 'Nieprawidłowy IPv4.' }
  $b = $ip.GetAddressBytes()
  if (-not ($b[0] -eq 10 -or ($b[0] -eq 172 -and $b[1] -ge 16 -and $b[1] -le 31) -or ($b[0] -eq 192 -and $b[1] -eq 168))) { throw 'Wymagany prywatny adres LAN.' }
  $target = "root@$address"
  $remote = '/tmp/p5-upload-' + [Guid]::NewGuid().ToString('N').Substring(0,12) + '.bin'
  $sha = (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
  Write-Host "Plik: $($file.Name)  $($file.Length) B"
  Write-Host "SHA256: $sha"
  Write-Host 'Sprawdź odcisk klucza hosta SSH i potwierdź tożsamość P5. Nie omijaj weryfikacji.'
  & $ssh.Source '-o' 'ConnectTimeout=8' $target 'df -k /tmp'
  if ($LASTEXITCODE -ne 0) { throw 'Nie udało się połączyć z OpenWrt przez SSH.' }
  if ((Read-Host 'Czy /tmp ma wystarczająco dużo miejsca i to właściwy P5? Wpisz TAK') -cne 'TAK') { return }
  & $scp.Source '-O' '-o' 'ConnectTimeout=8' $file.FullName "$($target):$remote"
  if ($LASTEXITCODE -ne 0) { throw 'SCP nie zakończył transferu. Sprawdź OpenSSH i dostęp do routera.' }
  Write-Host "Wysłano do $remote; odczytuję SHA256 po stronie routera..."
  $remoteHash = & $ssh.Source '-o' 'ConnectTimeout=8' $target "sha256sum $remote"
  if ($LASTEXITCODE -ne 0 -or (($remoteHash -join ' ').Trim().Split(' ')[0]).ToLowerInvariant() -ne $sha) { throw 'Nie potwierdzono sumy pliku na routerze. Nie instaluj.' }
  Write-Host 'SHA256 na P5: OK. Plik pozostaje w /tmp.' -ForegroundColor Green
  if ((Read-Host 'Czy wykonać WYŁĄCZNIE test sysupgrade -T (dla sysupgrade BIN)? Wpisz TAK') -ceq 'TAK') {
    & $ssh.Source '-o' 'ConnectTimeout=8' $target "sysupgrade -T $remote"
    if ($LASTEXITCODE -ne 0) { throw 'OpenWrt odrzuciło obraz. Nie wymuszaj instalacji.' }
    Write-Host 'Test sysupgrade -T zakończony powodzeniem; nie flashowano.' -ForegroundColor Green
  }
  Write-Host "Plik tymczasowy: $remote"
  Write-Host 'Instalację wykonuj oddzielnie w LuCI po teście zgodności i wykonaniu kopii. Plik znika po restarcie.'
} catch {
  Write-Host $_.Exception.Message -ForegroundColor Red
  exit 1
}
