# Cudy P5 EU V1.0 R21 — porównanie paczek przejściowych

Badanie offline 21.12.2026. Hashy użyto do identyfikacji, nie do potwierdzenia podpisu producenta. Nie publikujemy binariów producenta.

| Model | Metadane urządzenia | Target / board | Rozmiar BIN | SHA-256 |
| --- | --- | --- | ---: | --- |
| AP3000 Wall 1.0 | cudy,ap3000wall-v1; R68 | mediatek/filogic | 14945878 | 912f3482cb13aa1392dd29cdfefb15d4d2869241a5c0f29487a216be0ab8c44b |
| LT300 v3 | R100 | ramips/mt76x8 | 6161174 | 5e15f155c57513ebe80e6d64ded2fd70604a969d91292ddd0a35aa805fa0261a |
| M3000 1.0/2.0 | cudy,m3000-v1; R37 | mediatek/filogic | 14945868 | 0b7f42f918fea7cc6a370695b76115b692bd0d38fc6778b9fc493e8b4d32a9b5 |
| TR3000 256 MB flash V1 | cudy,tr3000-256mb-v1; R103 | mediatek/filogic | 13241946 | 702d8a0019f50d81565bf2b7d0eecd1ca4e1720937b1f8340bd4be77c79a2552 |
| WR1300 V2/V3 | cudy,wr1300 | ramips/mt7621 | 10552370 | 08e887e5efbc782f95e55814dcf1d2e94d167795f683ab93caff12f88c984a8a |
| P5 stock R21 2.4.27 | R21 | ipq (Qualcomm IPQ5018 z logów) | 22807419 | 4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62 |

Dwa archiwa M3000 zawierają identyczny BIN. M3000/AP3000 Wall/TR3000 zawierają elementy dla platformy MediaTek. LT300/WR1300 należą do platform ramips. Oryginalny P5 zawiera kontener FDT/FIT oraz metadane R21, inny układ obrazu. Zgodność lub podobieństwo nagłówka nie jest dowodem możliwości instalacji. Nie kopiować nagłówków, bootloaderów ani podpisów między modelami.

Cudy na [stronie OpenWrt](https://www.cudy.com/en-us/blogs/faq/openwrt-software-download) opisuje osobne firmware przejściowe. [Odpowiedź wsparcia z 9.09.2026](https://www.cudy.com/en-kz/blogs/faq/openwrt-software-download?page=36) informowała o braku OpenWrt dla P5 i warunku oficjalnego wsparcia przed wydaniem obrazu pośredniego. W dostępnych pakietach brak P5 middle firmware. Wymagany jest odpowiedni obraz wydany dla P5 EU V1.0 R21, a nie przerobiony obraz innego urządzenia.

Jeżeli producent udostępni taki obraz, poproś o zgodność z HW P5 EU V1.0, układem dwóch slotów R21, informację czy instalacja odbywa się w stock WWW czy TFTP, SHA-256 i instrukcję producenta. Loader potrafi analizować BIN/ZIP i przygotować ręczny transfer zgodnego kontenera R21, ale sam nie potwierdza podpisu ani instalacji. Jeżeli nie ma obrazu producenta, [udokumentowana ścieżka Web Recovery](https://github.com/MayorBug/ubootP5webui/blob/main/INSTALL.md) wymaga pierwszego uruchomienia RAM przez konsolę U-Boot/UART.

Dla znanego sysupgrade RC3 SHA-256 83066ddbb380c06ae47eae5a5f2fe31c3660ca431e9247ee1f02a10cc8228aa9 przeznaczenie to zgodny OpenWrt, nie fabryczne RESET/TFTP.
