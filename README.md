# Cudy P5 AP Firmware AIO

Experimental project targeting Cudy P5 EU V1.0. No hardware-validated flashable image is available yet.

## P5 Recovery / OpenWrt AIO 1.11.1 — 20 Dec 2026

[Download combined Windows + new Web Recovery + verified upstream OpenWrt reference kit](https://github.com/FuzzsT/cudyp5ap/actions/runs/50648383089/artifacts/17375146940) (GitHub Actions ZIP, 65.8 MB). Includes transport CRC32 and SHA-256 manifest. The custom overlay source build has its own workflow below.

- [Windows AIO 1.11.1 x64/x86](https://github.com/FuzzsT/cudyp5ap/actions/runs/50648255864/artifacts/17375266697) – new stock recovery assistant with temporary LAN IP and full built-in TFTP loopback test. PJO2 Tftpd64/32 remain available.
- [Fresh Web Recovery build](https://github.com/FuzzsT/cudyp5ap/actions/runs/50647233149/artifacts/17374676865) – upstream commit `f9eb1c0627936c8cf33da6e466560b80da407636`, RAM ELF and separate bootloader candidate, backend and browser tests.
- [Pinned upstream OpenWrt reference kit](https://github.com/FuzzsT/cudyp5ap/actions/runs/50647838425/artifacts/17375495570) – dual-slot LuCI sysupgrade, initramfs and factory UBI. It does not contain our new LuCI overlay.
- [Source compilation including custom LuCI overlay](https://github.com/FuzzsT/cudyp5ap/actions/runs/50646772797) and [next build with all three formats](https://github.com/FuzzsT/cudyp5ap/actions/runs/50648001684).
- [Original R21 CRC32/SHA-256 and unchanged trailer experiment](https://github.com/FuzzsT/cudyp5ap/actions/runs/50648628992/artifacts/17374804197) – report only, CRC32 `52EAB16B` before mutation and `B0C26764` after mutation; the Cudy signature was not established.
- [No-write preflight and image tests](https://github.com/FuzzsT/cudyp5ap/actions/runs/50648001655).
- [Release workflow](.github/workflows/p5-release.yml) builds all three components from source when a `p5-v*` tag is pushed. Artifacts are experimental. Public prerelease publication occurs only for a version tag or explicit publish input.

For an existing, compatible OpenWrt installation, use `LuCI-ONLY/recovery.bin` with the native System > Backup / Flash Firmware path after the bundled `p5-check.sh` succeeds. See [Polish instructions](recovery/INSTRUKCJA-PL.txt). For a stock bootloader use Windows AIO to prepare the original R21 recovery file. The same file name denotes two different formats in their respective folders. Do not mix them.

## Windows AIO 1.10.0 (previous version)

[Download the Windows x64/x86 build](https://github.com/FuzzsT/cudyp5ap/actions/runs/50646449804/artifacts/17374262955) · [Instructions in Polish](update/README.md) · [Build and transfer tests](https://github.com/FuzzsT/cudyp5ap/actions/runs/50646449804)

Windows ZIP SHA-256 `d5cedc2a890b7291a361434b01394e6ecdc3e41eed3ac910430fbb58d7f3be3d`.

Extract the Windows bundle and run **START.cmd**. For a build from source, extract the [source ZIP](https://github.com/FuzzsT/cudyp5ap/archive/b58cd9f23e6c8ecb6de983c905b8f64a04cf5618.zip) and run **update/START.cmd** with .NET Framework 4.8 installed. No PowerShell changes are needed.

If the factory panel works, start with **AP → Asystent AP** while connected to your main router. The five-step guide takes you from the network plan to testing the P5 over Wi-Fi. You make each change in the P5 web interface. Confirm that you can reach the correct P5 at its new address before disabling DHCP on the P5. Close the temporary IP helper before joining the networks. Connect LAN to LAN, unplug the computer's Ethernet cable, select the P5 Wi-Fi network and click **Test Wi-Fi**. The guide checks local adapters for up to 30 seconds. Two consecutive matching IPv4 readings on a single Wi-Fi connection are required. The report separates user confirmations from measured values. It cannot verify the SSID or Internet access.

To prepare a plan separately, choose **Plan AP bez flashowania**. **Zaproponuj IP dla P5** proposes a management IP outside the DHCP pool and skips the known router, server and computer addresses. Check other static devices and reservations before applying it. Save the plan as a local .p5ap file, apply it using the P5 web interface and reconnect to the P5. **Test AP** checks the IPv4 lease, gateway, DHCP server and mask against that plan. It reports ambiguous connections and missing leases. **Sprawdź dostęp do panelu** sends one HTTP request to the selected local IPv4 address without following redirects or using login credentials. Confirm the SSID, identity of the router, client list and Internet access separately. See the [P5-specific vendor reply](https://www.cudy.com/en-eu/blogs/faq/how-to-configure-cudy-wi-fi-router-as-an-access-point?page=10). For an expired build, open [Windows AIO](https://github.com/FuzzsT/cudyp5ap/actions/workflows/windows-aio.yml) and select a run with this version, or build locally with `update/build.ps1`.

**Tymczasowe IP na 10 min** can restore access to the P5 web interface when the PC loses its address after disabling DHCP. Use this only on a direct, isolated LAN cable. After Windows elevation, select an Ethernet adapter and explicitly add the PC address from the plan. The helper requests a ten-minute lifetime and checks the address identity before cleanup. Close the helper and verify removal before reconnecting to the main network. This feature is independent of firmware recovery. Windows tests cover the software loopback interface and simulated conflicts. Physical adapters and P5 hardware remain untested.

**Stock recovery** is separate from AP configuration. The user can retrieve the pinned vendor ZIP or select a local copy. The app checks both hashes and writes a new folder containing one unmodified R21 2.4.27 `recovery.bin`. It can start a verified [Tftpd64 or Tftpd32 portable 4.74](https://github.com/PJO2/tftpd64/releases/tag/v4.74) with an IPv4 read-only profile and compare a local TFTP read with the original BIN. Close the separate server after use. This process does not turn an initramfs into factory firmware or change device signature verification.

**TFTP → Stock → Pobierz pakiet offline** prepares an offline folder on the user's PC. It contains a single vendor recovery file under TFTP, the two portable Tftpd archives outside TFTP, a checksum list and Polish instructions. **Wczytaj pakiet offline** revalidates the files against built-in reference values even after restarting the application. Neither action starts the server. Use the separate **Start i test Tftpd** button on an isolated LAN only when recovery is needed.

**Analizuj log Tftpd lub UART** reads up to 2 MiB of text locally. It summarizes file requests, transfer sizes, missing acknowledgments and reported image rejection. An entry from the PC's own TFTP test is not evidence that the P5 started recovery.

Windows CI tested both applications over loopback and compared all 22,807,419 bytes by SHA-256. No firmware or TFTP server binaries are distributed in the Windows artifact. Device acceptance, AP traffic, recovery and radio performance still require physical tests.

## Goals
- Native access point mode with Ethernet/Wi-Fi bridge and DHCP client management.
- Preserve router mode, authentication, factory calibration and EU radio limits.
- VLAN, multicast/IGMP and diagnostics where supported by vendor drivers.
- Reproducible builds, SHA256 manifests and recovery documentation.

## Build checks

- [SDK intake](https://github.com/FuzzsT/cudyp5ap/actions/runs/50642120378) checks the GPL archive and indexes R21 build inputs.
- [NSS configuration](https://github.com/FuzzsT/cudyp5ap/actions/runs/50642120434) verifies the standard P5 target, LuCI, SQM, QMI, MBIM and compiler cache. Full experimental compilation remains a manual workflow.

## Experimental NSS build
[CI run 50248051278](https://github.com/FuzzsT/cudyp5ap/actions/runs/50248051278) completed successfully. Its [experimental images](https://github.com/FuzzsT/cudyp5ap/actions/runs/50248051278/artifacts/17209109388) are explicitly UNVALIDATED-DO-NOT-FLASH. [Build diagnostics](https://github.com/FuzzsT/cudyp5ap/actions/runs/50248051278/artifacts/17209546567) are available.

## Release gate
- Verify exact hardware revision, image format, partition layout and bootloader compatibility.
- Verify image metadata, checksums and size limits.
- Confirm RAM boot, Ethernet, Wi-Fi, AP bridging, management access and recovery on matching hardware.
- Preserve factory calibration and bootloader.
- Do not publish proprietary components without permission.

Vendor firmware and SDK reference: https://www.cudy.com/en-eu/pages/download-center/p5-1-0

A successful compilation alone is not proof of flashability. Stable release remains blocked pending hardware validation.
