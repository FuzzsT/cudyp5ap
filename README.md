# Cudy P5 AP Firmware AIO

Experimental project targeting Cudy P5 EU V1.0. No hardware-validated flashable image is available yet.

## Goals
- Native access point mode with Ethernet/Wi-Fi bridge and DHCP client management.
- Preserve router mode, authentication, factory calibration and EU radio limits.
- VLAN, multicast/IGMP and diagnostics where supported by vendor drivers.
- Reproducible builds, SHA256 manifests and recovery documentation.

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
