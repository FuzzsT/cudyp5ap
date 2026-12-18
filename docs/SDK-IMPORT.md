# Vendor SDK intake

Target: Cudy P5 EU V1.0. Obtain the matching GPL archive and stock firmware from https://www.cudy.com/en-eu/pages/download-center/p5-1-0.

1. Record original filenames, download URLs and SHA256 hashes.
2. Inspect archive contents without executing vendor scripts. Identify target, kernel, toolchain, board definitions and build instructions.
3. Confirm board ID and partition layout against the exact device revision. Preserve calibration and modem data.
4. Reproduce the vendor build before adding patches. Record missing proprietary dependencies.
5. Implement AP mode using verified board interfaces; retain management access and authentication. Disable local DHCP server and routing only in AP mode.
6. Test DHCP, IPv4/IPv6, Wi-Fi bridging, multicast, reboot persistence and rollback on dedicated hardware.
7. Publish only verified artifacts with hashes and explicit hardware compatibility.

No SDK has been inspected yet. Do not assume port names, image signing format or recovery procedure. Do not flash development artifacts.
