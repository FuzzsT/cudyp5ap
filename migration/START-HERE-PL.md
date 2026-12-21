# Cudy P5 EU V1.0 – AP Edition / migracja R21
**EKSPERYMENTALNE – niezweryfikowane na Twoim urządzeniu.** Paczka przygotowana z przypiętych, przetestowanych w CI artefaktów; nie jest fabrycznym obrazem przejściowym Cudy i nie usuwa podpisu OEM.

## 0. Najpierw ustal stan routera
- Odłącz P5 od głównej sieci i użyj bezpośredniego kabla LAN. Nie resetuj ponownie, jeśli działa panel.
- Uruchom jako administrator `01-DIAGNOSTYKA/P5-Admin-Diagnostic.exe`, tryb 1 (monitoring bez wysyłania firmware). Gdy używasz własnego Tftpd, uruchom go oddzielnie i nie uruchamiaj dwóch serwerów UDP 69.
- Panel 192.168.10.1 wskazuje możliwy stock; zaloguj się i sprawdź wersję R21 oraz model. Sam HTTP nie dowodzi wersji.
- Powtarzające się RRQ `recovery.bin` z 192.168.1.119 oznaczają oczekiwanie recovery, nie zgodę na OpenWrt. Końcowy ACK nie dowodzi zapisu NAND.
- Jeżeli przywrócenie stock jest konieczne: użyj wyłącznie oryginalnego, działającego na tej rewizji pliku producenta. Dla przypiętego R21 2.4.27: 22 807 419 bajtów, SHA-256 `4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62`. Plik nie jest dołączony. [Cudy P5 1.0](https://www.cudy.com/pl-pl/pages/download-center/p5-1-0).
- Nie wyłączaj całej zapory. Ustaw dedykowaną regułę aplikacji dla izolowanego interfejsu.

## 1. Jeśli masz tylko LAN – AP na stock bez flashowania
Cudy opisuje tę możliwość dla P5: [instrukcja producenta, odpowiedź dotycząca P5](https://www.cudy.com/en-eu/blogs/faq/how-to-configure-cudy-wi-fi-router-as-an-access-point?page=10).
1. W głównym routerze ustal adres, maskę, pulę DHCP i wolny adres zarządzania (np. 192.168.1.2, wyłącznie jeśli sieć to 192.168.1.0/24 i adres jest wolny).
2. Na odizolowanym P5 ustaw LAN w tej samej podsieci i na wolnym adresie. Zapisz ustawienia, potwierdź dostęp pod nowym adresem. W razie potrzeby ustaw tymczasowy adres PC.
3. Ustaw własny SSID i silne hasło WPA2/WPA3, kraj PL. Nie otwieraj Wi-Fi.
4. Wyłącz DHCP na P5 dopiero po potwierdzeniu dostępu. Sprawdź również, czy P5 nie rozsyła konkurencyjnych router advertisements/DHCPv6.
5. Przywróć automatyczny adres PC, podłącz LAN głównego routera do LAN P5; sprawdź DHCP, bramę, panel P5 i Internet na kliencie Wi-Fi.
6. Stock AP nie gwarantuje VLAN, pełnej konfiguracji modemu, NSS lub zaawansowanej diagnostyki.

Bez UART i bez autoryzowanego, podpisanego obrazu przejściowego dla P5 nie ma potwierdzonej ścieżki instalacji custom przez RESET/TFTP. Nie zamieniaj nazw plików ELF/ITB/UBI/sysupgrade na recovery.bin.

## 2. Jeśli masz UART – warunkowa ścieżka RAM
Warunki: dokładna rewizja EU V1.0, 256 MiB RAM / 128 MiB NAND, adapter USB–TTL 3.3V, potwierdzone piny, stabilne zasilanie, działający prompt stock U-Boot. Nie podłączaj VCC z adaptera. Prędkość 115200 8N1.
- Przed użyciem sprawdź SHA-256 paczki oraz `02-UART-RAM-ONLY/RAM-check.txt`.
- Postępuj według [instrukcji autora](https://github.com/MayorBug/ubootP5webui/blob/f9eb1c0627936c8cf33da6e466560b80da407636/INSTALL.md), sekcja 2. PC 192.168.1.88/24, kontrolowany transfer pliku ELF po TFTP na wyraźne polecenie z UART, kontrola liczby bajtów i CRC32; rozruch ELF z RAM. Bez zapisu NAND, bez saveenv.
- Nie wykonuj instalacji MBN ani konwersji NAND; wybór oryginalnego układu dual-slot. Nie używaj ELF jako recovery.bin.
- W Web Recovery na 192.168.1.1 pobierz całą kopię NAND bez OOB i z OOB, kopie nazwanych partycji i manifesty, zwłaszcza metadane rozruchu oraz dane kalibracji. Trzymaj dwie kopie poza P5. Jeżeli backup nie powiedzie się – STOP.

## 3. Test OpenWrt bez instalacji
- W Web Recovery wybierz Boot/Flash OpenWrt > Initramfs. Użyj wyłącznie pliku ITB z `03-OPENWRT-RAM-ONLY`. Nie resetuj w trakcie.
- Po rozruchu RAM sprawdź dostęp LAN i UART. Odczytaj `ubus call system board`, `cat /proc/mtd`, `free -m`, `ip link`. Oczekuj `cudy,p5`, `qualcommax/ipq50xx`, dwóch rootfs po 36 MiB oraz obu BOOTCONFIG. Nie używaj profilu ubootmod.
- Sprawdź Wi-Fi, adresy MAC, modem i możliwość uruchomienia ponownego recovery. Ustaw hasło, jeżeli uruchomiłeś testową sesję OpenWrt z dostępem do sieci.
- Do pierwszej instalacji nie przechodź, jeżeli RAM boot lub backup jest niepoprawny. Zapis nie jest automatyzowany.

## 4. Kandydat AP Edition – tylko po działającym OpenWrt/RAM
Plik w `04-OPENWRT-SYSUPGRADE-EXPERIMENTAL` jest z tej samej kompilacji co ITB. Wymaga działającego OpenWrt z zgodnym mechanizmem sysupgrade – nie fabrycznego panelu Cudy.
Przed decyzją o instalacji: odczytaj metadata.json, sprawdź sumę SHA-256, wolne miejsce w /tmp i zweryfikuj klucz SSH hosta. Prześlij obraz do /tmp/p5-luci-sysupgrade.bin i dołączony p5-check.sh osobno do /tmp/p5-check.sh (SCP), następnie uruchom `sh /tmp/p5-check.sh`. PASS obejmuje tożsamość płyty, geometrię NAND, hash i sysupgrade -T; nie stanowi gwarancji fizycznego rozruchu. Jeśli test nie przejdzie – STOP, nigdy Force.
Po pełnych testach i świadomej decyzji użyj standardowego System > Backup / Flash Firmware w LuCI. Nie zachowuj konfiguracji z obcej dystrybucji. Zachowaj UART i zasilanie. Nie zapisuj MTD ręcznie. Przy nietypowym wyniku zachowaj log, nie powtarzaj zapisu automatycznie.

## 5. AP po uruchomieniu
W LuCI, Network > P5 Access Point, ustaw statyczny adres zarządzania poza pulą DHCP głównego routera i sprawdź dostęp. Przypisz SSID do LAN/br-lan. Skrypt p5-ap-stage przygotowuje wyłączenie DHCPv4/v6, RA i NDP; nie konfiguruje sam portów ani radia. Zatwierdź standardowym Save & Apply z rollback. Po LAN-LAN zweryfikuj DHCP, DNS, IPv4/IPv6, Internet, multicast i broadcast (Art-Net/sACN, gdy potrzebne). VLAN, NSS, SQM, 5G i wydajność wymagają osobnych testów; SQM dotyczy routingu, a nie zwykłego bridge.

## 6. Kontrola integralności w Windows
Uruchom PowerShell w katalogu paczki. `SHA256SUMS` obejmuje wszystkie pliki. Przykład kontroli całości:
```powershell
$bad = 0
Get-Content .\SHA256SUMS | ForEach-Object {
  if ($_ -notmatch '^([0-9a-f]{64})  (.+)$') { throw 'Nieprawidlowy manifest' }
  $expected = $Matches[1]; $file = $Matches[2]
  if (-not (Test-Path -LiteralPath $file -PathType Leaf)) { $bad++; Write-Host "BRAK $file"; return }
  if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $expected) { $bad++; Write-Host "BLAD $file" }
  else { Write-Host "OK $file" }
}
if ($bad) { throw 'STOP: uszkodzona paczka' }
```

Nie ma w paczce OEM firmware, MBN, factory UBI ani pliku o nazwie recovery.bin. Pakiet nie zawiera automatycznego flashera. Diagnostyka, ELF i firmware mają odrębne przeznaczenie.
Zachowaj oryginalny plik i kopie urządzenia lokalnie. Układ dual-slot nie gwarantuje łatwego powrotu do stock; potrzebny jest działający mechanizm recovery.
