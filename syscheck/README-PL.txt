P5Check 1.0 RC4 | Windows x64 | .NET Framework 4.8 | OpenSSH Client do testu
Przeciagnij plik TXT lub LOG (do 2 MiB, UTF-8 lub UTF-16 z BOM) na P5Check.exe.
W tym trybie program tylko czyta lokalny log. Nie wysyla go, nie laczy sie z SSH,
nie pobiera BIN i nie przepisuje pliku. Wynik zawiera kody i numery wierszy.
UNKNOWN oznacza brak dopasowania. IMAGE nie rozstrzyga przyczyny odrzucenia.
W zwyklym trybie SSH numery w podpowiedzi dotycza biezacego wyniku polecenia.
Rozpakuj ZIP do nowego folderu z prawem zapisu i uruchom P5Check.exe.
Podaj adres IP lub IP:port, aby wykonac diagnostyke SSH bez pobierania BIN.
Po sprawdzeniu routera ENTER konczy diagnostyke. TEST uruchamia kontrole obrazu.
ENTER zamiast adresu przygotowuje tylko BIN. Lokalny plik jest czytany bez kopiowania.
Program pobiera jeden oryginalny plik z projektu spolecznosciowego MayorBug:
https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-sysupgrade.bin
SHA256 8f1d9861ff93befe9c33d90d02af3abcdceef06478f173df519aad223d50c022
Mozesz przeciagnac BIN z tego wydania na EXE. Inne wersje sa odrzucane.
Uszkodzony plik w folderze nie jest nadpisywany. Uzyj nowego folderu.

Tylko dzialajacy OpenWrt, cudy,p5, 2 x 36 MiB. Nie dla Cudy R21 ani pojedynczego UBI.
Sam komunikat SHA256 OK potwierdza wylacznie zgodnosc pobranego pliku.
Podaj adres LAN routera. Sprawdz odcisk klucza SSH ze znanego zrodla.
Po sprawdzeniu modelu i /proc/mtd wpisz TEST. Program wysyla plik do /tmp,
sprawdza SHA256 i wykonuje sysupgrade -T. Nie uruchamia instalacji.
Wymagany dostep root SSH domyslnie na porcie 22. Mozliwe dwa pytania o haslo.
Przy STOP, invalid, niezgodnym ukladzie lub ostrzezeniu LuCI przerwij.
Nie wymuszaj aktualizacji. Nie uzywaj pliku jako recovery.bin.
Jesli test przejdzie, zachowaj kopie konfiguracji i partycji poza routerem.
W LuCI wybierz System > Backup / Flash Firmware i wskaz BIN, nie ZIP.
Ponownie sprawdz model i wynik walidacji. Przy zmianie dystrybucji nie przenos ustawien.
Test nie gwarantuje startu. Nie ma gwarancji odzyskania bez UART.
To gotowy build NSS bez przygotowanej konfiguracji AP; skonfiguruj AP w LuCI.

RC4 zapisuje P5-report-*.txt obok EXE po podaniu adresu LAN.
Raport zawiera wynik polecen z routera i kod SSH. Sprawdz tresc przed wyslaniem.
Haslo wpisuj tylko w komunikacie klienta SSH. Limit polaczenia i przesylania 150 sekund na etap.
