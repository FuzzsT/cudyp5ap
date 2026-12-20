# Cudy P5 AIO 1.6.0 dla Windows

Narzędzie dla Cudy P5 EU V1.0, R21. Wymaga .NET Framework 4.8. Rozpakuj ZIP, sprawdź SHA256SUMS i uruchom CudyP5-AIO-x64.exe na Windows 64-bit lub CudyP5-AIO-x86.exe na 32-bit. Pliki EXE są niepodpisane. [Kompilacje Windows na GitHubie](https://github.com/FuzzsT/cudyp5ap/actions/workflows/windows-aio.yml).

## Chcę używać P5 jako AP

Jeśli działa fabryczny panel, zostaw firmware bez zmian. [Cudy w odpowiedzi dla Steve’a o P5](https://www.cudy.com/en-eu/blogs/faq/how-to-configure-cudy-wi-fi-router-as-an-access-point?page=10) opisuje ręczną konfigurację. [Menu P5](https://docs.cudy.com/user_guide/4g5g_router/p5/) może nie zawierać osobnej opcji AP.

1. Na komputerze podłączonym do głównego routera otwórz **Plan AP bez flashowania**. Wybierz właściwą kartę albo wpisz bramę, maskę i IP komputera. Podaj zakres DHCP z panelu głównego routera i wolny adres dla P5. Dla bramy 192.168.1.1, maski 255.255.255.0 i puli 192.168.1.100–200 przykładem jest 192.168.1.2, o ile wolny. Sprawdź również rezerwacje i pozostałe urządzenia statyczne. Aplikacja nie wykrywa wszystkich zajętych IP.
2. Zapisz plan przyciskiem **Zapisz raport**. Odłącz P5 od innych sieci. Podłącz komputer do LAN P5 i zaloguj się pod dotychczasowym adresem (fabrycznie http://192.168.10.1/). Zachowaj lokalnie kopię konfiguracji w **Backup/Restore**. Ustaw zabezpieczenia i nazwę głównej sieci Wi-Fi. Do testu nadaj jej inną nazwę niż na głównym routerze.
3. W **Advanced Settings → Network → LAN** ustaw wybrany adres i maskę. Po zapisaniu połącz się ponownie i otwórz nowy adres P5. Gdy komputer nie uzyska pasującego adresu, na odizolowanym kablu ustaw mu tymczasowo inny wolny adres w tej samej podsieci.
4. W **Advanced Settings → Network → DHCP Server** wyłącz serwer na P5 i zapisz. Sprawdź, czy P5 nie rozgłasza własnej bramy IPv6 i nie prowadzi drugiego serwera DHCPv6. Zachowaj usługę DHCP głównego routera. Nie wyłączaj zapory.
5. Połącz **LAN głównego routera → LAN P5** jednym kablem. Pozostaw WAN pusty. Przywróć na komputerze poprzednie ustawienia, do testu użyj klienta z DHCP. Połącz się tylko z Wi-Fi P5. Użyj **Sprawdz IP, DHCP i brame**. Zweryfikuj dzierżawę na głównym routerze, bramę, DNS, Internet i dostęp do nowego adresu P5. Powtórz po restarcie i na obu pasmach Wi-Fi.
6. Jeśli klienci dostają złą bramę, odłącz kabel między routerami. Sprawdź DHCP, IPv6 i użyte porty. Aby wrócić, na izolowanym LAN ustaw adres komputera pasujący do nowej podsieci P5 i przywróć kopię w panelu. Dotychczasowy routing 5G i automatyczne przełączanie WAN nie zapewniają zapasowego łącza dla klientów głównego routera w tym układzie.

Plan pozostaje lokalny. Program nie loguje się do routera ani nie zapisuje ustawień. Dodatkowe adresy i ustawienia zależą od wersji panelu. [Instrukcja LAN i DHCP](https://docs.cudy.com/user_guide/4g5g_router/advanced_settings_network/).

## Przywrócenie oryginalnego firmware przez Tftpd64 Philippe’a Jounina

Recovery może nadpisać firmware i ustawienia. Wykonuj tylko w razie potrzeby, z kopią ustawień oraz pewnym zasilaniem. Przerwij, jeśli nie masz pewności co do wersji sprzętu, fabrycznego układu NAND lub bootloadera. Dla zmodyfikowanego układu nie stosuj procedury fabrycznej. Narzędzie przygotowuje plik lokalnie. Nie wysyła go ani nie wykonuje zapisu do routera.

1. Potwierdź na etykiecie P5 EU V1.0. Wybierz **Stock** tylko po potwierdzeniu oryginalnego układu. Użyj **Pobierz R21 > recovery.bin** przed odłączeniem Internetu lub wybierz **ZIP lub BIN > recovery.bin** i wskaż oryginalny plik [Cudy 2.4.27 dla P5 1.0](https://www.cudy.com/en-eu/pages/download-center/p5-1-0). To jedyna wersja objęta kontrolą. Nie obniżaj wersji wbrew zaleceniom producenta.
2. Wybierz folder nadrzędny. Program porówna rozmiar i SHA-256 z zapisaną próbką. Dla ZIP sprawdzi również wewnętrzny obraz. Wyjściem jest nowy podfolder **P5-R21-TFTP-…** z jednym plikiem **recovery.bin** o długości 22 807 419 B. SHA-256 po zapisie musi wynosić `4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62`. Zgodność potwierdza identyczność bajtów. Weryfikacja podpisu pozostaje po stronie urządzenia.
3. Zapisz ustawienia sieci komputera. Połącz komputer bezpośrednio z LAN P5. [Ogólna instrukcja recovery Cudy](https://www.cudy.com/en-gb/blogs/faq/how-to-recovery-the-cudy-router-from-openwrt-firmware-to-cudy-official-firmware) podaje **192.168.1.88/24** na karcie Ethernet komputera, bez bramy i DNS. To inny adres niż adres panelu. Zweryfikuj procedurę dla swojej wersji. Nie podawaj obrazu, jeśli żądanie urządzenia jest inne.
4. Zatrzymaj inne serwery i monitor UDP 69. Użyj **Test sieci dla Tftpd64** przed uruchomieniem serwera. W [Tftpd64](https://pjo2.github.io/tftpd64/) włącz tylko **TFTP Server**, bez DHCP. **Server interfaces** ustaw na Ethernet 192.168.1.88. **Current Directory** ustaw na nowy podfolder przez **Kopiuj folder TFTP**. Nie udostępniaj całego folderu Pobrane. Dopuść w zaporze tylko aplikację na izolowanym interfejsie na czas testu.
5. Jeśli chcesz tylko potwierdzić żądanie RRQ, użyj monitora zamiast serwera. Samo wejście w recovery przyciskiem Reset może skasować ustawienia. Do rzeczywistego odzyskiwania za pomocą fabrycznej procedury wyłącz zasilanie P5, przytrzymaj Reset i włącz zasilanie. Zwolnij Reset po rozpoczęciu transferu lub szybkim miganiu zgodnie z instrukcją producenta. Nie odłączaj zasilania w trakcie zapisu. Poczekaj na pełny powrót urządzenia. Zamknij serwer i przywróć ustawienia komputera.
6. Jeśli pojawi się **Invalid signature**, przerwij kolejne próby. Sprawdź etykietę, wersję, RRQ, nazwę pliku i liczbę bajtów w logu. Zachowaj komunikat urządzenia wraz z kilkoma liniami przed nim dla pomocy Cudy. Nie udostępniaj haseł, IMEI, numeru seryjnego ani tokenów. TFTP może zakończyć przesyłanie, po czym router nadal może odrzucić obraz. Nie podmieniaj zawartości na OpenWrt, ITB, ELF ani UBI.

## Analiza i diagnostyka

Przeciągnięcie pliku na okno lub EXE wykonuje wyłącznie analizę. Rozpoznanie próbki OpenWrt dla układu Stock nie oznacza, że jest to firmware Cudy. Etykieta Mod odnosi się do innego układu NAND. Panel OpenWrt służy wyłącznie do działającego OpenWrt. Monitor odbiera żądania odczytu TFTP octet, nie wysyła obrazów. Raport może zawierać lokalne ścieżki i adresy IP. Przejrzyj go przed udostępnieniem.

Istniejąca funkcja testu RAM z konsolą UART jest odrębnym narzędziem eksperymentalnym. Nie obsługuje żądania recovery.bin. Nie jest potrzebna do AP ani do odtworzenia fabrycznego systemu. Testy na localhost nie potwierdzają działania na sprzęcie.

## Budowanie

W Windows x64 z .NET Framework 4.8 uruchom w PowerShell `./update/build.ps1` z katalogu głównego repozytorium. Skrypt testuje obie architektury i umieszcza pliki w `update/dist`. Dodatkowy test `./update/Tests-x64.exe --check-r21` pobiera publiczny ZIP ze strony producenta, sprawdza jego sumy, tworzy tymczasowe kopie lokalne i usuwa je. Paczka aplikacji nie zawiera obrazów firmware.
