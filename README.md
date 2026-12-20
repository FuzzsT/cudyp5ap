# Cudy P5 AP Firmware AIO

Experimental project targeting Cudy P5 EU V1.0. No hardware-validated flashable image is available yet.

## Windows AIO 1.6.1

[Download the Windows x64/x86 build](https://github.com/FuzzsT/cudyp5ap/actions/runs/50643223063/artifacts/17373002200) · [Instructions in Polish](update/README.md) · [Build and transfer tests](https://github.com/FuzzsT/cudyp5ap/actions/runs/50643223063)

If the factory panel works, start with **Plan AP bez flashowania**. It checks the address plan against the main router, subnet, PC and DHCP pool. Apply the plan in the P5 web interface and use the client diagnostic to verify the result. See the [P5-specific vendor reply](https://www.cudy.com/en-eu/blogs/faq/how-to-configure-cudy-wi-fi-router-as-an-access-point?page=10). For an expired build, open [Windows AIO](https://github.com/FuzzsT/cudyp5ap/actions/workflows/windows-aio.yml) and select a run with this version, or build locally with `update/build.ps1`.

**Stock recovery** is separate from AP configuration. The user can retrieve the pinned vendor ZIP or select a local copy. The app checks both hashes and writes a new folder containing one unmodified R21 2.4.27 `recovery.bin`. It can start a verified [Tftpd64 or Tftpd32 portable 4.74](https://github.com/PJO2/tftpd64/releases/tag/v4.74) with an IPv4 read-only profile and compare a local TFTP read with the original BIN. Close the separate server after use. This process does not turn an initramfs into factory firmware or change device signature verification.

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
