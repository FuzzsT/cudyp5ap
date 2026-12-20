# Cudy P5 AIO 1.10.0 dla Windows

Narzędzie dla Cudy P5 EU V1.0, R21. Wymaga .NET Framework 4.8. Rozpakuj całą paczkę Windows, sprawdź SHA256SUMS i uruchom **START.cmd**. Skrypt wybierze wersję x64 albo x86. Możesz również uruchomić właściwy EXE bezpośrednio. Pliki EXE są niepodpisane. [Kompilacje Windows na GitHubie](https://github.com/FuzzsT/cudyp5ap/actions/workflows/windows-aio.yml).

Jeżeli masz ZIP z kodem repozytorium, rozpakuj go do zapisywalnego folderu i otwórz **update → START.cmd**. Skrypt kompiluje program lokalnie z plików źródłowych przy użyciu kompilatora .NET Framework i uruchamia go z folderu `local`. Nie zmienia zasad PowerShell. Aplikacja nie instaluje usług i nie zapisuje ustawień routera.

## Chcę używać P5 jako AP

Jeśli działa fabryczny panel, zostaw firmware bez zmian. [Cudy w odpowiedzi dla Steve’a o P5](https://www.cudy.com/en-eu/blogs/faq/how-to-configure-cudy-wi-fi-router-as-an-access-point?page=10) opisuje ręczną konfigurację. [Menu P5](https://docs.cudy.com/user_guide/4g5g_router/p5/) może nie zawierać osobnej opcji AP.

### Asystent AP

Wybierz **AP → Asystent AP**. Przy pierwszym uruchomieniu otworzy się formularz planu. Wypełnij go, będąc jeszcze w sieci głównego routera. Jeśli masz zapisany plik .p5ap, wybierz przed uruchomieniem asystenta **Wczytaj plan AP**. Sprawdź adresy u góry okna. Aby poprawić plan lub zachować go na dysku, zamknij asystenta i skorzystaj z przycisków w zakładce AP.

1. Odłącz pozostałe sieci i podłącz komputer bezpośrednio do LAN P5. Wpisz bieżący adres panelu. Jeśli P5 ma taki sam adres jak router główny, sprawdź połączenie szczególnie uważnie.
2. Zrób kopię ustawień, skonfiguruj Wi-Fi i zapisz IP oraz maskę w panelu P5. Przyciski kopiowania umieszczają pojedynczą wartość w schowku.
3. Otwórz panel pod adresem z planu. **Sprawdź HTTP** działa bez logowania. Potwierdź model i adres w przeglądarce, także gdy używasz HTTPS. Po potwierdzeniu i przejściu dalej skróty w głównym oknie będą używać nowego IP.
4. Wyłącz DHCP na P5 i zamknij okno dodatkowego IP, jeśli było używane. Sprawdź usunięcie adresu na karcie. Zostaw włączony serwer DHCP sieci głównej.
5. Podłącz LAN do LAN i odłącz kabel od komputera. Połącz się z osobną siecią Wi-Fi P5. Potwierdź wybór sieci i kliknij **Test Wi-Fi**. Asystent przez maksymalnie 30 sekund odczytuje lokalne parametry kart co 2 sekundy. Wymaga dwóch kolejnych zgodnych odczytów tej samej karty Wi-Fi z identycznym IPv4. Ethernet sam nie potwierdzi Wi-Fi. Drugie połączenie lub nieznany serwer DHCP w planie wymaga osobnego sprawdzenia.

**Zatrzymaj test** kończy odczyty. **Wstecz** unieważnia potwierdzenie kroku. Przed ponowną zmianą ustawień odizoluj P5. Zamknięcie asystenta nie cofa ręcznych zmian w panelu. Po zakończeniu testu wybierz w głównym oknie **Zapisz raport**. Raport odróżnia Twoje potwierdzenia od danych odczytanych przez Windows. Aplikacja nie rozpoznaje nadajnika ani nazwy sieci. Sprawdź też dostęp do Internetu i panelu po restarcie P5.

### Szczegółowa instrukcja i ręczny test LAN lub Wi-Fi

1. Na komputerze podłączonym do głównego routera otwórz **Plan AP bez flashowania**. Wybierz właściwą kartę albo wpisz bramę, maskę i IP komputera. Podaj zakres DHCP z panelu głównego routera. Wpisz wolny adres dla P5 albo kliknij **Zaproponuj IP dla P5**. Propozycja omija pulę, bramę, komputer i wpisany serwer DHCP. Dla bramy 192.168.1.1, maski 255.255.255.0 i puli 192.168.1.100–200 przykładem jest 192.168.1.2, o ile wolny. Sprawdź również rezerwacje i pozostałe urządzenia statyczne. Aplikacja nie wykrywa wszystkich zajętych IP. W polu serwera DHCP sprawdź adres wykryty na głównej sieci. Brama i serwer DHCP mogą mieć różne adresy. Jeśli nie znasz serwera, zostaw to pole puste.
2. Kliknij **Zapisz plan AP** i zachowaj plik .p5ap. Zawiera tylko adresy i maskę. Przy kolejnym uruchomieniu wybierz **Wczytaj plan AP**. Przycisk **Zapisz raport** zapisuje czytelną instrukcję i wyniki testów. Odłącz P5 od innych sieci. Podłącz komputer do LAN P5 i zaloguj się pod dotychczasowym adresem (fabrycznie http://192.168.10.1/). Zachowaj lokalnie kopię konfiguracji w **Backup/Restore**. Ustaw zabezpieczenia i nazwę głównej sieci Wi-Fi. Do testu nadaj jej inną nazwę niż na głównym routerze.
3. W **Advanced Settings → Network → LAN** ustaw wybrany adres i maskę. Po zapisaniu połącz się ponownie i wybierz **Użyj nowego IP z planu**. Przycisk otwiera przeglądarkę i zmienia adres używany przez skróty w zakładce Panel. Kliknij **Sprawdź dostęp do panelu**, aby przetestować adres w polu IP. Gdy komputer nie uzyska pasującego adresu, na odizolowanym kablu ustaw mu tymczasowo inny wolny adres w tej samej podsieci.
4. W **Advanced Settings → Network → DHCP Server** wyłącz serwer na P5 i zapisz. Sprawdź, czy P5 nie rozgłasza własnej bramy IPv6 i nie prowadzi drugiego serwera DHCPv6. Zachowaj usługę DHCP głównego routera. Nie wyłączaj zapory.
5. Połącz **LAN głównego routera → LAN P5** jednym kablem. Pozostaw WAN pusty. Przywróć na komputerze poprzednie ustawienia, do testu użyj klienta z DHCP. Połącz się tylko z Wi-Fi P5. Użyj **Test AP**. Zweryfikuj dzierżawę na głównym routerze, bramę, DNS, Internet i dostęp do nowego adresu P5. Powtórz po restarcie i na obu pasmach Wi-Fi.
6. Jeśli klienci dostają złą bramę, odłącz kabel między routerami. Sprawdź DHCP, IPv6 i użyte porty. Aby wrócić, na izolowanym LAN ustaw adres komputera pasujący do nowej podsieci P5 i przywróć kopię w panelu. Dotychczasowy routing 5G i automatyczne przełączanie WAN nie zapewniają zapasowego łącza dla klientów głównego routera w tym układzie.

Wynik **ZGODNE** oznacza, że wpisy IPv4 na jednej karcie pasują do planu. **SPRAWDŹ** pojawia się m.in. dla kilku aktywnych połączeń, braku wzorca serwera DHCP, ręcznego IP lub możliwej rezerwacji poza pulą. **BŁĄD** wskazuje na konflikt, brak prawidłowego adresu albo rozbieżność z planem. Widok bez wczytanego planu pokazuje same parametry. Test nie rozpoznaje nadajnika Wi-Fi. Na czas próby użyj oddzielnego SSID P5 i odłącz pozostałe karty testowe.

Plan pozostaje lokalny. Program nie loguje się do routera ani nie zapisuje ustawień. Dodatkowe adresy i ustawienia zależą od wersji panelu. [Instrukcja LAN i DHCP](https://docs.cudy.com/user_guide/4g5g_router/advanced_settings_network/).

### Jak odzyskać dostęp po zmianie IP

**Sprawdź dostęp do panelu** wybiera kartę Ethernet lub Wi-Fi w podsieci wpisanego IPv4 i wykonuje jedno żądanie HTTP do strony głównej. Test pomija serwer proxy, nie używa danych logowania i nie podąża za przekierowaniami. Wynik potwierdza jedynie odpowiedź serwera. Dla panelu z samym HTTPS sprawdź jego adres w przeglądarce.

Jeśli komputer jest poza podsiecią nowego adresu, wczytaj właściwy plan AP i ponów test. Na czas naprawy odłącz główny router, podłącz PC bezpośrednio do LAN P5 i zapisz ustawienia karty. Wyłącznie na tym odizolowanym kablu możesz tymczasowo ustawić poprzedni adres PC i maskę z planu, o ile adres jest wolny. Zostaw puste pola bramy i DNS. Po sprawdzeniu panelu przywróć ustawienia karty przed ponownym podłączeniem sieci. Plan i test dostępu pozostawiają ustawienia karty bez zmian. Opcjonalne dodanie adresu opisano poniżej.

### Tymczasowy adres komputera po wyłączeniu DHCP

Jeżeli panel działa, pomiń tę opcję. Ta funkcja ułatwia ponowne połączenie z panelem po zmianie adresu LAN lub wyłączeniu DHCP. Nie służy do TFTP i nie ustawia trybu AP w routerze.

1. Wczytaj plan AP. Sprawdź w nim nowy adres P5, maskę oraz wcześniejszy adres komputera. Jeśli nie zgadzają się z Twoją siecią, popraw plan.
2. Odłącz P5 od głównej sieci. Podłącz komputer bezpośrednio do LAN P5 i upewnij się, że poprzedni adres PC jest wolny na tym połączeniu. Zamknij serwer Tftpd i odłącz inne interfejsy prowadzące do tej samej podsieci.
3. Kliknij **AP → Tymczasowe IP na 10 min**. Windows poprosi o potwierdzenie uprawnień administratora dla osobnego okna. Sprawdź pochodzenie aplikacji. Jej pliki EXE są niepodpisane. Anulowanie nie zmienia adresów.
4. Wybierz właściwą kartę Ethernet i kliknij **Dodaj adres na 10 minut**. Samo otwarcie okna nie dodaje adresu. Funkcja wymaga aktywnej karty bez bramy IPv4. Przy pokrywających się podsieciach lub konflikcie IP wróć do diagnostyki adresów.
5. Po komunikacie o aktywnym adresie wybierz w głównym oknie **Użyj nowego IP z planu**. Sprawdź ustawienia P5. Zakończ sesję przyciskiem **Usuń dodany adres i zakończ** przed powrotem do sieci. Sprawdź, czy dodatkowy adres zniknął. Gdy Windows zgłosi problem, odłącz kabel i sprawdź konfigurację karty przed powrotem do sieci.
6. Połącz LAN z LAN, połącz klienta z Wi-Fi P5 i użyj **Test AP**.

Osobne okno używa [Windows IP Helper](https://learn.microsoft.com/en-us/windows/win32/api/netioapi/nf-netioapi-createunicastipaddressentry). Żąda dodatkowego nietrwałego adresu IPv4 z czasem ważności 600 sekund. Nie wywołuje zmiany DNS, bramy ani ustawień usługi DHCP. Przy zamknięciu, konflikcie lub upływie czasu sprawdza tożsamość wpisu przed jego usunięciem. Jeśli adres został zmodyfikowany albo podmieniony przez inny program, okno zgłasza problem i pozostawia obcy wpis bez zmian.

## Pakiet offline do przywracania Cudy

Wyłącznie dla potwierdzonego **P5 EU V1.0 z fabrycznym bootloaderem i układem NAND**. Do użycia P5 jako AP wystarczy działający panel. Odzyskiwanie może nadpisać dane.

1. Jeszcze z dostępem do Internetu otwórz **TFTP → Stock → Pobierz pakiet offline** i wybierz krótki, zwykły katalog lokalny, np. C:\P5. Program pobierze oryginalny ZIP Cudy 2.4.27 oraz oba archiwa Tftpd 4.74 od PJO2. Pobieranie można anulować. Limit wynosi 3 minuty.
2. Poczekaj na potwierdzenie odczytu i SHA-256. W nowym katalogu **P5-Offline-…** znajdziesz **TFTP/recovery.bin**, archiwa ZIP dla Windows x64 i x86, SHA256SUMS oraz instrukcję. Zachowaj osobno aplikację AIO. Serwer nie uruchamia się przy pobieraniu.
3. Po restarcie programu wybierz **TFTP → Stock → Wczytaj pakiet offline** i wskaż **P5-Offline-…**. Suma obrazu i obu archiwów zostanie sprawdzona z wzorcami w aplikacji. Jeśli zmieniłeś pliki, wczytanie może się nie powieść. Nie umieszczaj żadnego dodatkowego pliku w podkatalogu TFTP.
4. Dalsza praca może odbywać się bez Internetu. Przejdź do punktu 3 poniżej. **Start i test Tftpd** automatycznie wybierze ZIP dla Twojego systemu. Potwierdź uruchomienie tylko na odizolowanym połączeniu. Zewnętrzny serwer pozostaje włączony po zamknięciu AIO, zamknij go samodzielnie po zakończeniu.
5. Przy obsłudze ręcznej jako **Current Directory** ustaw wyłącznie podkatalog **TFTP**. Nie udostępniaj całego pakietu.

## Przywrócenie oryginalnego firmware przez Tftpd64 Philippe’a Jounina

Recovery może nadpisać firmware i ustawienia. Wykonuj tylko w razie potrzeby, z kopią ustawień oraz pewnym zasilaniem. Przerwij, jeśli nie masz pewności co do wersji sprzętu, fabrycznego układu NAND lub bootloadera. Dla zmodyfikowanego układu nie stosuj procedury fabrycznej. Narzędzie przygotowuje plik lokalnie. Nie wysyła go ani nie wykonuje zapisu do routera.

1. Przed odłączeniem Internetu pobierz [tftpd64_portable_v4.74.zip](https://github.com/PJO2/tftpd64/releases/download/v4.74/tftpd64_portable_v4.74.zip) lub [tftpd32_portable_v4.74.zip](https://github.com/PJO2/tftpd64/releases/download/v4.74/tftpd32_portable_v4.74.zip) od Philippe’a Jounina. Zachowaj oryginalny ZIP. Potwierdź na etykiecie P5 EU V1.0. Wybierz **Stock** tylko po potwierdzeniu oryginalnego układu. Użyj **Pobierz R21 > recovery.bin** przed odłączeniem Internetu lub wybierz **ZIP lub BIN > recovery.bin** i wskaż oryginalny plik [Cudy 2.4.27 dla P5 1.0](https://www.cudy.com/en-eu/pages/download-center/p5-1-0). To jedyna wersja objęta kontrolą. Nie obniżaj wersji wbrew zaleceniom producenta.
2. Wybierz folder nadrzędny. Program porówna rozmiar i SHA-256 z zapisaną próbką. Dla ZIP sprawdzi również wewnętrzny obraz. Wyjściem jest nowy podfolder **P5-R21-TFTP-…** z jednym plikiem **recovery.bin** o długości 22 807 419 B. SHA-256 po zapisie musi wynosić `4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62`. Zgodność potwierdza identyczność bajtów. Weryfikacja podpisu pozostaje po stronie urządzenia.
3. Zapisz ustawienia sieci komputera. Połącz komputer bezpośrednio z LAN P5. [Ogólna instrukcja recovery Cudy](https://www.cudy.com/en-gb/blogs/faq/how-to-recovery-the-cudy-router-from-openwrt-firmware-to-cudy-official-firmware) podaje **192.168.1.88/24** na karcie Ethernet komputera, bez bramy i DNS. To inny adres niż adres panelu. Zweryfikuj procedurę dla swojej wersji. Nie podawaj obrazu, jeśli żądanie urządzenia jest inne.
4. Przed uruchomieniem recovery pozostaw router w normalnym trybie. Zamknij inne serwery i monitor UDP 69. Kliknij **Test sieci dla Tftpd64**. W tej samej sesji po eksporcie R21 wybierz **Start i test Tftpd**. Przy oddzielnych plikach wskaż ZIP portable. Po wczytaniu pakietu offline aplikacja sama wybiera plik. Po potwierdzeniu program sprawdzi sumę paczki, rozpakuje EXE i utworzy osobny folder P5-Jounin z profilem Tftpd32.ini, także dla x64. Nie zmienia zapisanej konfiguracji zainstalowanego serwera. Włączony jest tylko serwer TFTP IPv4 ograniczony do 192.168.1.88 i odczytu, z folderem zawierającym wyłącznie recovery.bin. Nie uruchamiaj wygenerowanego EXE osobno. Przy ponownej sesji wczytaj ponownie pakiet offline albo wygeneruj nowy folder z osobnych plików.
5. Pierwsze żądanie RRQ z **192.168.1.88 pochodzi z testu PC**. Program odczyta 22 807 419 bajtów przez lokalny serwer i porówna SHA-256. Test sprawdza katalog i zawartość, nie potwierdza łączności z routerem ani podpisu. Po błędzie przerwij i zamknij okno Tftpd. Po sukcesie sprawdź ustawienia i pozostaw serwer włączony tylko na czas odzyskiwania. AIO nie zamyka zewnętrznego Tftpd. Jeśli potrzebna jest reguła zapory, ogranicz ją do aplikacji i izolowanego interfejsu na czas operacji.
6. Jeśli chcesz tylko potwierdzić żądanie RRQ z routera, użyj monitora zamiast serwera. Samo wejście w recovery przyciskiem Reset może skasować ustawienia. Do rzeczywistego odzyskiwania za pomocą fabrycznej procedury wyłącz zasilanie P5, przytrzymaj Reset i włącz zasilanie. Zwolnij Reset po rozpoczęciu transferu lub szybkim miganiu zgodnie z instrukcją producenta. Nie odłączaj zasilania w trakcie zapisu. Poczekaj na pełny powrót urządzenia. Zamknij serwer i przywróć ustawienia komputera.
7. Jeśli pojawi się **Invalid signature**, przerwij kolejne próby. Sprawdź etykietę, wersję, RRQ, nazwę pliku i liczbę bajtów w logu. Zachowaj komunikat urządzenia wraz z kilkoma liniami przed nim dla pomocy Cudy. Nie udostępniaj haseł, IMEI, numeru seryjnego ani tokenów. TFTP może zakończyć przesyłanie, po czym router nadal może odrzucić obraz. Nie podmieniaj zawartości na OpenWrt, ITB, ELF ani UBI.

### Ręczne użycie Tftpd64

Zamiast przycisku startu możesz użyć własnej instalacji. W [Tftpd64 4.74](https://github.com/PJO2/tftpd64/releases/tag/v4.74) wybór **Server interfaces** kopiuje adres do schowka. Aby ograniczyć ruch, w **Settings → TFTP** ustaw powiązanie serwera z 192.168.1.88 i tryb tylko do odczytu. Włącz wyłącznie TFTP Server, wyłącz DHCP. W **Current Directory** wskaż dokładnie wygenerowany podfolder za pomocą **Kopiuj folder TFTP**. Nigdy nie udostępniaj całego folderu Pobrane. Zastosuj ustawienia, w razie potrzeby ponownie uruchom serwer.

## Diagnostyka odrzucenia pliku

Z zakładki **TFTP** albo **Monitor** wybierz **Analizuj log Tftpd lub UART**. Wskaż .txt albo .log w UTF-8 lub UTF-16 z BOM, do 2 MiB. Zapisz jedną próbę na plik. Analizator korzysta z angielskich komunikatów Tftpd 4.74 i typowych błędów konsoli. Podsumowanie pomija oryginalne linie. Zlicza odczyty recovery.bin, porównuje liczbę bajtów z R21 i sygnalizuje m.in. brak ACK, kłopot z plikiem lub błąd podpisu.

Zgodna liczba bajtów ani obecność innego klienta w logu nie dowodzą, że P5 przyjął obraz. Komunikat o błędzie podpisu jest powodem do wstrzymania prób nawet przy zakończonym przesyłaniu. Analizator nie identyfikuje sprzętu i nie modyfikuje pliku.

## Analiza i diagnostyka

Przeciągnięcie pliku na okno lub EXE wykonuje wyłącznie analizę. Rozpoznanie próbki OpenWrt dla układu Stock nie oznacza, że jest to firmware Cudy. Etykieta Mod odnosi się do innego układu NAND. Panel OpenWrt służy wyłącznie do działającego OpenWrt. Monitor odbiera żądania odczytu TFTP octet, nie wysyła obrazów. Raport może zawierać lokalne ścieżki i adresy IP. Przejrzyj go przed udostępnieniem.

Istniejąca funkcja testu RAM z konsolą UART jest odrębnym narzędziem eksperymentalnym. Nie obsługuje żądania recovery.bin. Nie jest potrzebna do AP ani do odtworzenia fabrycznego systemu. Testy na localhost nie potwierdzają działania na sprzęcie.

## Budowanie

W Windows x64 z .NET Framework 4.8 uruchom w PowerShell `./update/build.ps1` z katalogu głównego repozytorium. Skrypt testuje obie architektury i umieszcza pliki w `update/dist`. Test `./update/Tests-x64.exe --check-r21` tworzy tymczasowy pakiet offline z oryginalnych plików, otwiera go ponownie, uruchamia kolejno Tftpd64 i Tftpd32 na adresie 127.0.0.1, sprawdza odebrane bajty i odrzucanie zmienionych plików. Po próbie zamyka swoje procesy i usuwa dane testowe. Paczka aplikacji nie zawiera obrazów firmware ani zewnętrznych serwerów.

Testy na Windows obejmują przejście przez pięć kroków asystenta z podstawionymi danymi kart i symulację konfliktu IP, zmiany wpisu i utraty połączenia. Osobna próba w GitHub Actions dodaje i usuwa adres testowy wyłącznie na programowym interfejsie pętli zwrotnej. Nie potwierdza działania na fizycznej karcie Ethernet ani przy przełączaniu kabla z P5.


## 1.11.1 • Asystent recovery R21

**TFTP → Recovery R21 | auto IP + TFTP**. Wybierz oryginalny ZIP lub BIN, potwierdź uprawnienia Windows, odizolowany kabel i fabryczny układ. Na wybranym izolowanym Ethernet program może pozostawić wcześniejsze DHCP i bramę z P5, jeśli ich podsieć nie koliduje z recovery. Program sprawdza SHA-256, sam dodaje 192.168.1.88/24 na 10 minut lub kończy po 8 minutach sesji, odbiera jedno żądanie recovery.bin od 192.168.1.1 i wysyła oryginalne dane. Usuń inne trasy do tej podsieci. Jeśli adres jest już ustawiony, użyj wcześniejszej opcji Tftpd. Nie wyłącza zapory. Zezwól na lokalny TFTP przez zaporę tylko w izolowanej sieci. Zamknięcie kończy sesję i usuwa dodany adres. Urządzenie wykonuje właściwy zapis po akceptacji podpisu. Nie wyłączaj zasilania po zakończeniu transferu. Funkcja wymaga fizycznego testu.

**Panel → Kompilacje OpenWrt + LuCI** prowadzi do osobnego obrazu LuCI-ONLY/recovery.bin dla aktualizacji działającego OpenWrt. Nie używaj tego pliku z TFTP R21. **Kompilacje Web Recovery** prowadzi do ELF RAM oraz oddzielnego MBN kandydata.
