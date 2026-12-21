CUDY P5 LAN LOADER 2.1 - Windows portable x64/x86
================================================
Wybor P5 wedlug rzeczywistego RRQ: domyslnie 192.168.1.119 (log wlasciciela).
Komputer: tymczasowy adres 192.168.1.88/24. Jesli juz ustawiony, nie zmienia go.
Jesli brak uprawnien do dodania adresu, uruchom START.cmd jako administrator.

1. Rozpakuj paczke; odlacz P5 od innych sieci, polacz PC z LAN routera.
2. Zamknij Tftpd32/64 i inne serwery UDP 69.
3. Uruchom START.cmd (lokalny panel WWW) lub START-CLI.cmd (menu tekstowe). Opcja 1 sprawdza RRQ wybranego P5 i pasywnie nasluchuje UDP 6666.
   Konczy test po pierwszym poprawnym RRQ (PASS) albo po 90 s bez RRQ.
   Nie wysyla zadnych danych ani polecen. PASS potwierdza lacznosc, nie podpis.
   Nie wysyla zadnych obrazow ani polecen. Pakiet UDP 6666 nie jest dowodem
   dostepnej konsoli; w fabrycznym U-Boot nie znaleziono Netconsole.
4. Opcja 2 udostepnia sprawdzony oryginalny Cudy R21 2.4.27.
   Wskaz ZIP lub BIN od producenta; program zweryfikuje SHA-256 i zachowa
   identyczne bajty, udostepniajac plik pod nazwa recovery.bin. Nie jest OpenWrt.
5. Opcja 3 udostepnia przypiety do RC3 plik RAM-ONLY ELF pod jego
   ORYGINALNA NAZWA. Zrodlem musi byc bootloader proszacy o ten plik.
   Fabryczne RESET/TFTP prosi o recovery.bin; program nie wysle ELF i bedzie dalej czekal na jego oryginalna nazwe.
   Takie zachowanie potwierdzil fizyczny P5 wlasciciela w logu 21.12.2026.
   Nie probuj flashowac ELF. Sam transfer NIE uruchamia ELF ani OpenWrt.
6. Wybierz numer fizycznej karty Ethernet. Wlacz odpowiedni tryb P5.
7. Program loguje RRQ, postep, ACK koncowy, ewentualne odrzucenia. Log P5-LAN-*.log
   pozostaje przy aplikacji. Gdy widzisz ACK, poczekaj na wynik routera;
   nie odlaczaj zasilania. Tryby transferu nasluchuja UDP 69 do 8 minut lub konca transferu.
W przypadku problemu z zapora zezwol tylko aplikacji na lokalny ruch; nie wylaczaj calosci zapory.
Fabryczny BIN pobierz z https://www.cudy.com/pages/download-center/p5-1-0
NIE MA potwierdzonej instalacji custom firmware przez fabryczne RESET/TFTP bez UART.
Program nie tworzy podpisu, nie zapisuje samodzielnie NAND, nie uruchamia bootelf,
nie omija podpisu i nie oznacza ACK jako udanej instalacji.

ANALIZA LOGOW OFFLINE
Uruchom ANALIZUJ-LOGI.cmd w folderze programu. Mozesz przeciagnac folder ze starszymi logami na ten plik CMD lub skopiowac pliki P5-LAN*.log do folderu programu.
Raport P5-LAN-ANALIZA-*.txt zostanie zapisany lokalnie. Analizator nie uruchamia serwera, nie zmienia ustawien karty i nie wysyla logow. Koncowy ACK nie potwierdza podpisu ani instalacji.

SPRAWDZANIE OBRAZU OFFLINE
Przeciagnij plik BIN, ELF, ITB lub UBI na SPRAWDZ-BIN.cmd albo uruchom go i podaj sciezke. Wynik zawiera rozmiar, SHA-256, CRC32 i rozpoznanie naglowka. Znane sumy identyfikuja konkretne pliki, nie dowodza autoryzacji innego obrazu. Program nie modyfikuje pliku i nie wysyla danych.
Panel fabryczny Cudy w normalnym trybie: 192.168.10.1. TFTP recovery: komputer 192.168.1.88, P5 192.168.1.119 (wedlug logu wlasciciela).

NOWE GUI: WYBOR PLIKU I AUTO ROZPOZNANIE
Wybierz BIN, ZIP, ELF, ITB lub UBI i kliknij Rozpoznaj i dobierz tryb. Analiza odbywa sie w lokalnym procesie, nie uruchamia serwera TFTP.
Dokladnie rozpoznany oryginalny R21 2.4.27: tryb 2, automatyczna nazwa TFTP recovery.bin. Wybrany zweryfikowany ELF RC3: tryb 3, wylacznie jego oryginalna nazwa TFTP (lub ELF dolaczony do paczki, gdy nie wybrano pliku). Inne obrazy nie sa automatycznie wysylane; wlasny BIN wymaga recznego wyboru trybu 6.
Plik recovery-LuCI-ONLY.bin i zgodny sysupgrade sluza do dzialajacego OpenWrt, nie fabrycznego panelu 192.168.10.1 i nie pierwszej instalacji RESET/TFTP. AUTO nie zastapi autoryzacji obrazu ani polecenia bootelf.

UZBROJ TFTP I CZEKAJ NA RESET (v1.6)
1. Polacz P5 i PC izolowanym LAN. Wybierz poprawny obraz i tryb; zamknij pozostale serwery TFTP.
2. Kliknij Uzbroj. Dopiero gdy GUI pokazuje GOTOWE / CZEKA NA RRQ, wylacz zasilanie, wcisnij RESET i wlacz zasilanie, trzymajac RESET.
3. Opcjonalny licznik 10 s uruchom recznie po wlaczeniu zasilania. To wskazowka, nie warunek urzadzenia. Nie zwalniaj tylko dlatego, ze uplynelo 10 s. Obserwuj RRQ, transfer i kontrolki.
   Tryb testowy nic nie wysyla; konczy po prawidlowym RRQ. Tryb stock odsyla tylko zweryfikowany oryginalny obraz po zgodnym RRQ. Tryb ELF wymaga bootloadera proszacego o oryginalna nazwe ELF, nie fabrycznego RESET.
4. Gdy zacznie sie transfer stock, zwolnij RESET; nie odlaczaj zasilania do zakonczenia procesu w routerze. Koncowy ACK nie potwierdza instalacji ani podpisu.

WAŻNE v1.7: brak automatycznego przełączania na Test LAN. Wybór pliku automatycznie uruchamia lokalną analizę. Rozpoznany stock wybiera transfer recovery.bin, rozpoznany ELF wybiera transfer ELF. Nieznany plik pozostawia brak trybu. Test LAN wybierz tylko ręcznie. Przed kliknięciem TRANSFER potwierdź tryb i kartę; w dzienniku szukaj WYBRANO TRANSFER oraz liczby bajtów. W trybie testu zawsze WYBRANO TEST LAN — 0 B.


v1.8: RAM-only ma wyraźny przycisk UZBRÓJ / CZEKAJ NA ELF. RRQ recovery.bin nie przerywa już nasłuchu; program ignoruje to żądanie i nadal czeka na oryginalną nazwę ELF. Po upływie 8 minut lub kliknięciu Zatrzymaj sesja kończy się. Nie uruchamia ELF automatycznie.
Własny recovery.bin (GUI / CLI 6): wyłącznie lokalny BIN przeznaczony do recovery tego konkretnego P5. Wskaż plik, zweryfikuj wynik analizy, wybierz ręcznie tryb i potwierdź zgodność oraz ryzyko. Domyślny peer 192.168.1.119. Program udostępnia niezmienione bajty pod nazwą recovery.bin, wyłącznie na zgodne RRQ. Blokuje rozpoznane ELF, FIT/ITB, UBI, tar/gzip, ZIP i znane obrazy OpenWrt nieprzeznaczone do fabrycznego recovery. Nierozpoznany kontener NIE jest dowodem poprawności ani podpisu. Nie używaj recovery-LuCI-ONLY.bin ani sysupgrade; nie ma potwierdzonej ścieżki pierwszej instalacji OpenWrt bez UART. Nie wysyłaj plików o nieznanym przeznaczeniu. Po końcowym ACK GUI pokazuje osobny status 100% transferu oraz orientacyjne 120 s oczekiwania dla BIN, nie potwierdzenie flashowania. Sprawdź kontrolki i nie przerywaj zasilania w trakcie zapisu.


v1.9: po końcowym ACK program zachowuje na 120 s lokalny adres i nasłuch UDP 69, wyłącznie pasywny dla IP klienta, który zakończył transfer. Nie udostępnia ponownie danych. Pierwsze 2 s mogą zawierać zaległe RRQ; późniejsze powtórki są liczone osobno. Po obserwacji (lub Zakończ obserwację) program usuwa tylko własny tymczasowy adres. Ponowne żądanie recovery.bin nie jest samo w sobie dowodem błędu podpisu; brak RRQ też nie potwierdza bootowania. Raport odróżnia nazwę zażądaną od oczekiwanej i kontynuowane czekanie ELF od starego zablokowanego trybu. KOPIUJ-RAPORT.cmd tworzy lokalny raport i kopiuje go do schowka, aby wkleić go do rozmowy przez Ctrl+V. Można przeciągnąć folder logów na ten plik CMD.


v2.0: SPRAWDŹ PANEL WWW (tryb 7) działa bez pliku i TFTP, wyłącznie na odizolowanej karcie Ethernet. Sprawdza HTTP (GET /, bez logowania, proxy i przekierowań) i dostępność TCP 443 na 192.168.10.1, 192.168.1.1 oraz 192.168.1.119. W razie potrzeby dodaje 192.168.10.88/24 lub 192.168.1.88/24 na wybranym LAN, bez zmiany bramy/DNS, usuwa tylko własny wpis; konflikt podsieci powoduje pominięcie testu. W GUI domyślnie zaznaczony jest odczytowy test po 120 s monitorowania ACK; można odznaczyć. Próba nie następuje w przypadku anulowania monitora. Odpowiedź HTTP i wzmianki Cudy/LuCI/recovery nie potwierdzają wersji firmware, instalacji, ani podpisu. TCP 443 oznacza tylko otwarty port; nie omijamy TLS. Panel nie jest automatycznie otwierany, żaden obraz nie jest ponownie wysyłany. W razie braku odpowiedzi możesz wybrać tryb 7 ponownie po restarcie i sprawdzić kontrolki urządzenia.

v2.1: Monitor integralności TFTP. Tryb 2 (oryginalny R21) uruchamia audyt automatycznie.
Dziennik pokazuje wejściowy SHA256/CRC32, liczbę potwierdzonych bajtów i bloków,
liczbę wysłanych datagramów, ponowienia i czas. Końcowy SHA256/CRC32 jest liczony
z lokalnych payloadów, które otrzymały odpowiadający ACK, bez podwójnego liczenia
retransmisji. Stan ZGODNY potwierdza zgodność lokalnego strumienia z plikiem,
nie odczyt NAND, nie podpis i nie wynik instalacji. NIEPELNY oznacza przerwanie.
KOPIUJ-RAPORT.cmd uwzględnia podsumowanie audytu. Stock R21 2.4.27: CRC32 52eab16b;
SHA256 4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62.
Audyt nie zmienia firmware i nie odtwarza podpisu producenta.


v2.2 — AUTO RRQ (GUI, tryb 8) i eksport stock recovery.bin:
1. Wskaż oryginalny P5-R21-2.4.27 ZIP/BIN, następnie wybierz AUTO RRQ.
2. Opcjonalnie wybierz osobno ELF RC3; bez wyboru użyty jest RAM-ONLY/p5-ramtest-NOT-FOR-FLASH.elf z paczki. Oba obrazy są weryfikowane SHA-256 przed uzbrojeniem.
3. Potwierdź izolowane połączenie oraz to, że żądanie recovery.bin przywróci stock (możliwa utrata ustawień). Kliknij UZBRÓJ AUTO. Poczekaj na GOTOWE.
4. Odłącz zasilanie P5, przytrzymaj RESET i włącz zasilanie. Licznik 10 s jest pomocniczy; zwolnij RESET, gdy zacznie się transfer stock. Program czeka do 8 minut.
5. Dokładne RRQ recovery.bin wybiera wyłącznie fabryczny R21; dokładne RRQ nazwy ELF wybiera wyłącznie ELF. Inne nazwy nic nie dostają. Po pierwszym transferze pozostaje pasywny monitor, bez automatycznego drugiego transferu. Fabryczny RESET nie uruchamia ELF ani OpenWrt.
6. Eksportuj stock recovery.bin w GUI: wybierz zweryfikowany ZIP/BIN, kliknij Eksportuj. Plik identyczny bajtowo z oryginalnym BIN, tylko nazwa TFTP. Do Tftpd64/32 (zamknij wbudowany serwer przed uruchomieniem zewnętrznego). Możesz również użyć CLI: P5-LAN-LOADER-x64.exe --prepare-stock "R21.zip" "recovery.bin". Nie nadpisuje istniejącego pliku.
7. Cztery obrazy Cudy M3000 25.12.7 (MT7981/filogic, layout ubootmod) są blokowane na podstawie SHA-256; rozpoznawane są także nagłówki SPI-NAND preloader i FIP. Nie zamieniaj ich nazw na recovery.bin. P5 R21 to Qualcomm IPQ5018.
8. Nie dostarczamy przejściowego obrazu podpisanego dla P5 ani nie twierdzimy, że nastąpił boot. Własny sysupgrade/P5 RC3 jest przewidziany dla właściwego działającego środowiska OpenWrt, a ELF wymaga potwierdzonego sposobu uruchomienia RAM (np. U-Boot/UART).

v2.3 — profile firmware, AUTO SHA i właściwa ścieżka instalacji:
- Wybierz BIN lub ZIP. Program analizuje pojedynczy obraz wewnątrz ZIP bez wypakowywania plików na dysk; SHA-256/CRC32 oblicza osobno dla archiwum i payloadu. Wklej niezależny SHA-256 lub wiersz SHA256SUMS, aby porównać. Niezgodność blokuje transfer.
- Własne recovery (tryb 6) obsługuje BIN lub ZIP z jednym BIN. Znany stock i nieprzypięty FIT R21 z metadanymi R21/ipq mogą być wybrane w tym trybie. Dla nieprzypiętego FIT R21 wymagany jest SHA-256 otrzymany niezależnie od dostawcy. Nie jest to weryfikacja podpisu Cudy; wciąż potwierdź zgodność przed rozpoczęciem.
- Właściwy P5 sysupgrade RC3, ITB lub UBI automatycznie wybiera tryb 9. Przycisk START sprawdza panel bez TFTP. Do przesłania przypiętego sysupgrade RC3 użyj SEND-OPENWRT.cmd: sprawdza SHA-256, SSH board_name cudy,p5, oba MTD rootfs/rootfs_1 po 36 MiB oraz wolne /tmp. Po potwierdzeniu kopiuje do /tmp, porównuje SHA-256 na routerze i wykonuje sysupgrade -T. Nie flashuje i nie używa wymuszenia. Wymaga działającego OpenWrt/SSH; nie działa na zamkniętym stock P5.
- Nie wysyłaj sysupgrade RC3 pod nazwą recovery.bin do fabrycznego RESET. To nie jest przejściowy podpisany obraz. Pliki dla innych modeli rozpoznawane z metadanych i znanych SHA są blokowane nawet po zmianie nazwy.
- Porównanie pakietów przejściowych: patrz docs/P5-TRANSITION-EVIDENCE.md na gałęzi p5-lan-loader. Oficjalna strona Cudy https://www.cudy.com/en-us/blogs/faq/openwrt-software-download opisuje urządzenia ze wsparciem OpenWrt. Nie uzyskano podpisanego obrazu przejściowego P5 R21.
