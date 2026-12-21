# Cudy P5 EU V1.0 — field report

User-provided RC3 log, 2026-12-21 (local time). Adapter and router MAC addresses omitted.

- Stock R21 2.4.27, 22,807,419 bytes, SHA-256 `4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62`.
- PC automatically prepared 192.168.1.88/24 and 192.168.10.88/24.
- 18:55:29: RRQ by the bootloader (192.168.1.119).
- 18:55:33: final ACK, total 4.094 s.
- 18:56:56: repeated HTTP 200 on 192.168.10.1; TCP 443 reachable.
- 18:59:13: user intentionally restarted with power + RESET. Bootloader requested recovery.bin again. RC3 did not retransmit.
- No UART used. This confirms stock recovery and web connectivity in the reported session. It does not confirm NAND readback, SSH credentials, OpenWrt installation or custom U-Boot.

RC4 detects the title of the HTTP root document and the unauthenticated SSH greeting if present. HTTPS probing performs only a diagnostic TLS handshake and reports the certificate fingerprint without claiming trusted identity. It makes no authenticated requests and changes no router settings in monitor mode.
