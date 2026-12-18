# Cudy P5 AIO 1.5.0 dla Windows

[Pobierz artefakt z udanego przebiegu Windows AIO](https://github.com/FuzzsT/cudyp5ap/actions/workflows/windows-aio.yml). Po zalogowaniu otwórz zielony przebieg i wybierz **Artifacts → Cudy-P5-AIO-v1.5.0-Windows**. Rozpakuj ZIP, sprawdź SHA256SUMS i uruchom EXE zgodny z architekturą Windows. Wymagany .NET Framework 4.8. Pliki EXE są niepodpisane.

## Obsługa

1. Wybierz profil NAND. Pozostaw ? przy braku potwierdzenia. Przeciągnij BIN, ITB lub UBI na okno albo na EXE. Po zmianie profilu ponów analizę.
2. Pięć skrótów pochodzi z podanej listy wydania MayorBug p5-46165681280-1. Mod Sysupgrade pochodzi z lokalnej próbki. Zgodność potwierdza identyczność z próbką. Nie dowodzi autentyczności producenta ani zgodności sprzętowej. MD5 i CRC32 dotyczą całego pliku.
3. Domyślny adres panelu Cudy to 192.168.10.1. Przyciski otwierają przeglądarkę. Sprawdź adres i tożsamość routera przed logowaniem. Skrót OpenWrt służy wyłącznie do działającego OpenWrt. [Zasady aktualizacji i recovery](https://github.com/FuzzsT/cudyp5ap/blob/main/docs/FIRMWARE-RECOVERY.md).
4. Na odizolowanym kablu wybierz lokalny adres Ethernet i uruchom monitor. Program wypisuje żądania odczytu TFTP octet docierające na UDP 69 pod wskazanym adresem. Adres klienta nie identyfikuje modelu. Zatrzymaj inny serwer TFTP na tym porcie. Brak wpisów może oznaczać inny adres docelowy lub filtrowanie przez zaporę.
5. Przycisk Aktualizacje i parametr /update otwierają stronę kompilacji GitHub. Nie pobierają ani nie uruchamiają kodu automatycznie.

## TFTP RAM | Start

Osobny, jednorazowy serwer dla [procedury MayorBug](https://github.com/MayorBug/ubootP5webui/blob/main/INSTALL.md). Wymaga P5 z 256 MiB RAM i 128 MiB NAND, działającej konsoli UART 115200 oraz izolowanego połączenia LAN. Zapisz ustawienia IPv4, odłącz Wi-Fi w tej samej podsieci, ustaw Ethernet 192.168.1.88/24 i odśwież interfejsy. Zatrzymaj monitor i inne serwery UDP 69. Pobierz [ELF z wydania p5-47195808246-1](https://github.com/MayorBug/ubootP5webui/releases/tag/p5-47195808246-1). Wybierz TFTP RAM | Start i wskaż ELF. Program sprawdza jego SHA256 oraz rozmiar i czeka do 5 minut na żądanie z 192.168.1.1 o dokładną nazwę p5-ramtest-NOT-FOR-FLASH.elf. Wykonaj krok 2 instrukcji autora w konsoli UART. Transfer używa bloków 512 B bez negocjacji opcji. Przed bootelf porównaj CRC32 i rozmiar z raportem. Przerwij przy rozbieżności. Nie zapisuj ELF do NAND. Po sesji przywróć ustawienia sieci. Testy UDP na localhost nie zastępują próby sprzętowej.

Przycisk Cudy | Firmware otwiera autoupgrade. Używaj tam wyłącznie zgodnych obrazów producenta. Aplikacja nie zapisuje NAND i nie zmienia ustawień sieci. Raport zawiera lokalne ścieżki i adresy IP. Sprawdź go przed udostępnieniem.

## Budowanie

W Windows x64 z .NET Framework 4.8 uruchom w PowerShell `./update/build.ps1` z katalogu głównego repozytorium. Skrypt testuje obie architektury i umieszcza pliki w `update/dist`. Testy obejmują sumy, zgodność profili, adresy LAN i parser TFTP. Testy GUI i fizycznego P5 pozostają ręczne.
