# Vendor SDK intake

Target: Cudy P5 EU V1.0. Obtain the matching GPL archive and stock firmware from https://www.cudy.com/en-eu/pages/download-center/p5-1-0.

1. Record original filenames, download URLs and SHA256 hashes.
2. Inspect archive contents without executing vendor scripts. Identify target, kernel, toolchain, board definitions and build instructions.
3. Confirm board ID and partition layout against the exact device revision. Preserve calibration and modem data.
4. Reproduce the vendor build before adding patches. Record missing proprietary dependencies.
5. Implement AP mode using verified board interfaces; retain management access and authentication. Disable local DHCP server and routing only in AP mode.
6. Test DHCP, IPv4/IPv6, Wi-Fi bridging, multicast, reboot persistence and rollback on dedicated hardware.
7. Publish only verified artifacts with hashes and explicit hardware compatibility.

[SDK inventory run 50642120378](https://github.com/FuzzsT/cudyp5ap/actions/runs/50642120378) verified the pinned archive, extracted the P5/P4 guide and the R21 LuCI makefile, and indexed candidate build inputs. The guide identifies the 18.06 tree and the .config_P5 preset. No vendor build scripts were executed during intake. The inventory establishes neither reproducibility nor authorization for an image to boot. Do not flash development artifacts.
