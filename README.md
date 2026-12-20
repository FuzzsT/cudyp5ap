# Cudy P5 AP Firmware AIO

Experimental project targeting Cudy P5 EU V1.0. No hardware-validated flashable image is available yet.

## Windows AIO 1.9.0

[Download the Windows x64/x86 build](https://github.com/FuzzsT/cudyp5ap/actions/runs/50645602431/artifacts/17373757505) · [Instructions in Polish](update/README.md) · [Build and transfer tests](https://github.com/FuzzsT/cudyp5ap/actions/runs/50645602431)

Windows ZIP SHA-256 `ed9be5110b7257946c006e9ba252ab3357ff7e25615a3a1799910c58441efe8e`.

Extract the Windows bundle and run **START.cmd**. For a build from source, extract the [source ZIP](https://github.com/FuzzsT/cudyp5ap/archive/fe6ee40d12fb405a57c44cedef8a6bc2b8047047.zip) and run **update/START.cmd** with .NET Framework 4.8 installed. No PowerShell changes are needed.

If the factory panel works, start with **Plan AP bez flashowania**. **Zaproponuj IP dla P5** proposes a management IP outside the DHCP pool and skips the known router, server and computer addresses. Check other static devices and reservations before applying it. Save the plan as a local .p5ap file, apply it using the P5 web interface and reconnect to the P5. **Test AP** checks the IPv4 lease, gateway, DHCP server and mask against that plan. It reports ambiguous connections and missing leases. **Sprawdź dostęp do panelu** sends one HTTP request to the selected local IPv4 address without following redirects or using login credentials. Confirm the SSID, identity of the router, client list and Internet access separately. See the [P5-specific vendor reply](https://www.cudy.com/en-eu/blogs/faq/how-to-configure-cudy-wi-fi-router-as-an-access-point?page=10). For an expired build, open [Windows AIO](https://github.com/FuzzsT/cudyp5ap/actions/workflows/windows-aio.yml) and select a run with this version, or build locally with `update/build.ps1`.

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
