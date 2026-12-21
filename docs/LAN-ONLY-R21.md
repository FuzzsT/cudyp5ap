# Cudy P5 R21: instalacja LAN-only (status badań)

Stan: 21.12.2026. **Nie ma jeszcze zweryfikowanej procedury pierwszej instalacji własnego OpenWrt bez UART.** Ta notatka nie jest instrukcją flashowania.

## Dane potwierdzone z raportu właściciela

- P5 EU V1.0, fabryczny R21 2.4.27; model w logu: Qualcomm IPQ5018/AP-MP03.3/R21.
- Dwa obszary MTD o wielkości 36 MiB każdy: `rootfs` (0x007c0000–0x02bc0000) i `rootfs_1` (0x02bc0000–0x04fc0000).
- Kernel potwierdza podłączenie UBI do `rootfs` (36 MiB).
- Fabryczny obraz używany do udanego recovery ma 22 807 419 B; SHA-256 `4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62`; CRC32 `52EAB16B`. Hash identyfikuje konkretny plik, nie zastępuje podpisu producenta.
- Właściciel potwierdził przywrócenie stock przez TFTP i odmowę custom z `Invalid signature`. Zgłasza zamknięty port TCP 22.
- Raport P5 AIO zawierał literówkę w IPv4: `191.168.1.88`. Dla fabrycznego TFTP według dokumentacji Cudy adres PC ma być `192.168.1.88`. Nie oznacza to, że aktualna konfiguracja PC nadal jest błędna.

Nie publikujemy logów, danych dostępowych, adresów urządzeń, kopii NAND ani fabrycznych obrazów.

## Ścieżki instalacji

| Ścieżka | Status |
| --- | --- |
| RESET/TFTP stock | Potwierdzona przez właściciela dla oryginalnego obrazu |
| RESET/TFTP custom | Podpis odrzucony; nie używać do OpenWrt |
| Stock WWW, obraz przejściowy Cudy | Brak potwierdzonego obrazu dla P5 R21 |
| Stock SSH | Port 22 zamknięty według testu właściciela |
| Web Recovery MayorBug w RAM | Pierwsze uruchomienie wymaga konsoli U-Boot; nie spełnia LAN-only |

Zgodna wielkość partycji nie oznacza zgodnego formatu obrazu ani poprawnej autoryzacji aktualizacji. Nie zmieniaj wpisów bootloadera ani partycji dla sprawdzenia hipotezy. Nie wymuszaj flashowania na błędzie podpisu.

## Kolejny krok: rozpoznanie normalnego panelu aktualizacji

1. Na odizolowanym LAN otwórz zwykły fabryczny panel i zaloguj się samodzielnie.
2. Przejdź do ręcznej aktualizacji firmware. Nie wysyłaj niezweryfikowanego BIN; nie potwierdzaj zapisu.
3. Zapisz nazwy przycisków, informację czy istnieje osobna faza weryfikacji pliku oraz komunikaty z wcześniejszych prób. Opcjonalnie zapisz źródło strony aktualizacji (HTML/JS), bez cookies, kluczy, tokenów i identyfikatorów sesji.
4. Jeśli producent udostępni podpisany obraz przejściowy dla P5 EU 1.0 R21, sprawdź jego dokumentację i sumę kontrolną oraz potwierdź zgodność z układem dwóch slotów przed instalacją.

Wersje stock: https://www.cudy.com/pages/download-center/p5-1-0
Instrukcja fabrycznego TFTP: https://docs.cudy.com/tutorial/How_to_recover_Cudy_devices%27_firmware_via_TFTP/
Instrukcja MayorBug: https://github.com/MayorBug/ubootP5webui/blob/main/INSTALL.md
Kontakt Cudy: https://www.cudy.com/pages/contact

Następny warunek przed wydaniem flashera LAN-only: potwierdzenie dokumentowanej ścieżki instalacji dokładnie na tym sprzęcie i tym firmware. Nie dodano żadnego obrazu o rzekomo poprawionym podpisie.
