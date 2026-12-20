Cudy P5 AIO Go 2.0 RC1.2
======================
Eksperymentalne obrazy dla P5 EU V1.0, 256 MiB RAM, 128 MiB NAND, dwa sloty po 36 MiB.
Kompilacje i testy na runnerach CI, brak potwierdzenia na Twoim fizycznym P5.
Nie wymuszaj flashowania na błędzie podpisu lub zgodności. Nie zapisuj MBN bez
sprawdzonej procedury i pełnej kopii NAND. Zmiana systemu może usunąć ustawienia.

Windows: rozpakuj całą paczkę. Wejdź w Windows i uruchom START.cmd.
Jeśli automatyczne dodanie IP wymaga administratora, zamknij aplikację i użyj
START-ADMIN.cmd. Panel działa tylko przez localhost, nie przesyła plików do chmury.
Możesz przeciągnąć plik na EXE lub wybrać go w przeglądarce lokalnej.
Zapis przygotowanego pliku następuje przez pobranie z lokalnego panelu.
W trybie TFTP wybierz właściwą kartę Ethernet; odłącz P5 od głównej sieci.
Nie uruchamiaj jednocześnie Tftpd64/32 lub innego serwera UDP 69.
Zapora może wymagać zezwolenia aplikacji na lokalny TFTP; nie wyłączaj całej zapory.
Dodany adres ma ważność 10 min, program usuwa tylko własny wpis na zakończenie
sesji (8 min). Istniejącego IP 192.168.1.88/24 nie usuwa. Przy awaryjnym zamknięciu
sprawdź konfigurację karty przed ponownym podłączeniem sieci.

Fabryczny Cudy R21 zgłasza Invalid signature dla custom sysupgrade.
Plik recovery.bin utworzony z oryginalnego R21 2.4.27 działa tylko jako
przywrócenie stock, jeśli urządzenie zaakceptuje oryginalny podpis. Program sprawdza
oryginalny SHA-256 ZIP i BIN. Nie wytwarza podpisu producenta. Nie używaj ścieżki
R21, aby zainstalować custom firmware.

Własny sprawdzony fabryczny BIN i uruchamianie TFTP
-------------------------------------------------
Wybierz fabryczny plik BIN, który już wcześniej skutecznie przywrócił system
na TYM P5 przez RESET/TFTP. Jeśli suma nie występuje w katalogu, pojawi się
opcja Własny sprawdzony obraz Cudy. Potwierdź dokładnie ten plik, wybierz Ethernet,
potwierdź izolowane połączenie i kliknij Start TFTP własny BIN.
Nie ma konwersji ani zmian nagłówka: TFTP udostępnia oryginalne bajty pod nazwą
recovery.bin. Lokalna deklaracja nie oznacza weryfikacji podpisu i nie dodaje
pliku do zaufanego katalogu. Nie wybieraj OpenWrt, ELF, UBI, kopii NAND ani MBN
jako własnego fabrycznego recovery. Rozpoznane niezgodne formaty są odrzucane.
Inne ZIP rozpakuj samodzielnie przed wyborem właściwego fabrycznego BIN.
Jeśli przycisk jest szary, przy nim widoczna będzie konkretna przyczyna.
Test UDP 69 (bez pliku) wymaga tylko karty i izolowanego kabla. Nasłuchuje RRQ,
pokazuje źródło i nazwę, ale NIE wysyła firmware. Zatrzymaj test, zanim rozpoczniesz
właściwą sesję. Jeśli aplikacja nie może otworzyć portu, zamknij inne serwery TFTP.
Nie wyłączaj całej zapory Windows; zezwól tylko tej aplikacji na lokalny ruch.
Na wybranym izolowanym LAN dopuszczalne są istniejące adresy z 192.168.1.0/24
inne niż adres routera; konkurencyjna podsieć na innych kartach nadal jest blokowana.

Porównanie działającego recovery z OpenWrt (bez flashowania)
---------------------------------------------------------
W głównym polu wybierz działający recovery.bin, a w sekcji Porównaj z drugim
obrazem wybierz np. OpenWrt sysupgrade.bin. Program porówna rozmiar, SHA-256,
CRC32, rozpoznane nagłówki, pierwszą różnicę oraz wspólny początek i koniec.
Eksportuj raport JSON i udostępnij go tylko osobie, która prowadzi diagnostykę.
Raport nie zawiera surowych bajtów, kopii NAND, ścieżek lokalnych ani logów.
Porównanie nigdy nie zapisuje obrazu, nie zmienia pliku TFTP i nie potwierdza
podpisu producenta. Nieznany obraz pozostaje domyślnie zablokowany; wyjątek wymaga deklaracji działającego fabrycznego BIN.
Jeśli główny obraz jest identyczny z przypiętym R21 2.4.27, program go rozpozna.

Ścieżka do custom firmware z R21
--------------------------------
1. Podłącz UART 115200 oraz Ethernet LAN. Wybierz zweryfikowany plik
   Web-Recovery/.../p5-ramtest-NOT-FOR-FLASH.elf w Go i uruchom TFTP RAM.
2. Przerwij autoboot na UART. Wykonaj polecenia z panelu aplikacji według
   upstream https://github.com/MayorBug/ubootP5webui/blob/f9eb1c0627936c8cf33da6e466560b80da407636/INSTALL.md
   (tftpboot do RAM i crc32). Sprawdź dokładnie sumę oraz liczbę bajtów.
3. Uruchom ELF z RAM przez bootelf -s; nie zapisuj ELF do NAND. Otwórz Web Recovery
   http://192.168.1.1/ na izolowanym LAN. Zapisz poza urządzeniem kopie NAND,
   OOB i osobne partycje. Nie zmieniaj układu na pełny NAND.
4. W Web Recovery wybierz Boot / Flash OpenWrt -> Initramfs, wgraj ITB z Firmware/RAM-ONLY.
   Poczekaj na uruchomienie OpenWrt z RAM. Potwierdź cudy,p5, qualcommax/ipq50xx
   i układ dwóch slotów. Firmware/p5-check.sh oraz INSTRUKCJA-PL.txt służą do
   weryfikacji przed aktualizacją. sysupgrade -T musi zaakceptować obraz.
5. Użyj System -> Backup / Flash Firmware z Firmware/LuCI-ONLY/recovery.bin
   lub oryginalnej nazwy sysupgrade. To ten sam obraz. Nie podawaj go TFTP.
   Przy pierwszej instalacji nie zachowuj konfiguracji z obcej dystrybucji.
   Zachowaj działający UART i zasilanie do końca.
   Factory UBI w Firmware/WEB-RECOVERY-ONLY jest oddzielną ścieżką wyłącznie
   dla zgodnego Web Recovery. Test zapisu dual-slot na fizycznym urządzeniu
   pozostaje wymagany; preferuj initramfs i sysupgrade.

AP
--
Użyj planu AP w aplikacji: główny router, maska, pula DHCP, wolny adres
zarządzania P5. Skonfiguruj LAN br-lan, połącz SSID z LAN, po potwierdzeniu
dostępu wyłącz DHCPv4/v6, RA i NDP w P5. LAN głównego routera -> LAN P5.
W OpenWrt można skorzystać z opcjonalnego skryptu AP/p5-ap-stage: --preview
lub --stage (tylko na standardowym cudy,p5 z br-lan); zmiany są jedynie
przygotowane do przejrzenia w LuCI. Zastosuj Save & Apply z rollback.
Nie wymuszaj zmiany bootloadera ani konfiguracji radio EU.

Pliki OEM Cudy i kopie z Twojego routera nie są publikowane w wydaniu.
Każdy obraz w katalogu programu jest przypisany do sprawdzonej sumy SHA-256.
SHA-256 i CRC32 służą do integralności danych, a nie do podpisu producenta.
ACK TFTP potwierdza odebranie bloków, nie potwierdza flashowania.
