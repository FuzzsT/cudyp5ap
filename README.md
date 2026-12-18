# Cudy P5 AP Firmware AIO

Experimental project targeting Cudy P5 EU V1.0. No flashable image is available yet.

## Goals
- Native access point mode with Ethernet/Wi-Fi bridge and DHCP client management.
- Preserve router mode, authentication, factory calibration and EU radio limits.
- VLAN, multicast/IGMP and diagnostics where supported by vendor drivers.
- Reproducible vendor SDK build, SHA256 manifests and recovery documentation.

## Build gate
Obtain the original vendor GPL SDK and matching firmware from https://www.cudy.com/en-eu/pages/download-center/p5-1-0 . Verify hardware revision, image format, partition layout and source compatibility before implementing or building an image. Do not flash unverified images. Do not publish proprietary components without permission.

## Status
Repository initialization only. SDK unavailable; no implementation, compilation or hardware validation has occurred.
