CUDY P5 EU V1.0 / R21 — PRZYGOTOWANIE OBRAZU PRZEJSCIOWEGO
========================================================
ETAP 1: BRAK POTWIERDZONEGO OBRAZU PRZEJSCIOWEGO STOCK -> OPENWRT (bez UART).
Nie ma recovery.bin w tej paczce. Nie jest to paczka gotowa do pierwszego flashowania.
Nie uznawaj CRC, SHA-256 ani zmiany rozszerzenia za podpis producenta.

01-Stage1-Preparation:
   PREPARE-TRANSITION.cmd uruchamia lokalny program Go x64/x86.
   Gdy Cudy dostarczy oficjalny, zgodny obraz przejsciowy, wybierz rozpakowany BIN,
   podaj SHA-256 dostarczona przez producenta i metode instalacji (web albo tftp).
   Program skopiuje plik bajt w bajt do osobnego folderu kandydata i zapisze manifest.
   Nazwa recovery.bin powstanie tylko po wybraniu metody tftp zgodnej z instrukcja Cudy.
   Znane stock i obrazy OpenWrt, ELF, UBI i archiwa sa odrzucane.
   Program nie sprawdza kryptograficznie podpisu, nie podpisuje i niczego nie flashuje.
   Potwierdzenie pochodzenia i metody przez uzytkownika NIE jest dowodem autoryzacji.

02-Stage2-OpenWrt:
   Skompilowane wczesniej obrazy RC3 cudy_p5 (stock dual-slot, nie ubootmod).
   initramfs-uImage.itb: RAM, wymaga bootloadera z udokumentowana sciezka uruchomienia.
   squashfs-factory.ubi: istniejace kompatybilne custom web recovery.
   squashfs-sysupgrade.bin: dzialajace, zgodne OpenWrt (sysupgrade -T, kopia, bez wymuszania).
   Nie podawaj ich jako stock recovery.bin. Nie sa etapem 1.

03-LAN-Loader:
   Wersja 2.0, diagnostyka panelu i TFTP. Program nie moze nakazac fabrycznemu
   bootloaderowi uruchomienia ELF. Transfer i ACK nie dowodza poprawnego podpisu.

Stan: producent informowal o braku OpenWrt dla P5 (odpowiedz z 9.09.2026):
https://www.cudy.com/en-kz/blogs/faq/openwrt-software-download?page=36
Instalacja custom U-Boot wymaga poczatkowo UART wedlug:
https://github.com/MayorBug/ubootP5webui/blob/main/INSTALL.md
Kontakt: https://www.cudy.com/pages/contact
Prosba o autoryzowany obraz P5 EU 1.0 / R21 i dokumentacje instalacji bez UART.
Nie zmieniaj danych podpisu ani partycji. Nie uzywaj obrazu z innego modelu.
Nie przeprowadzono fizycznego testu tego P5.
