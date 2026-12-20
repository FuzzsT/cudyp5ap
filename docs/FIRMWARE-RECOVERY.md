# P5 AIO Firmware & Recovery

## Factory Cudy P5 EU V1.0

For a working P5, use the [wired access point guide](../update/README.md) first. Recovery may erase settings and does not add an AP mode selector. The Windows utility prepares only an exact copy of the documented [Cudy R21 2.4.27 image](STOCK-FIRMWARE.md) for a stock device. It keeps TFTP files separate from the server and checksums the output. Verify the hardware version, bootloader, requested name and destination before offering a file. Generic [Cudy recovery guidance](https://www.cudy.com/en-gb/blogs/faq/how-to-recovery-the-cudy-router-from-openwrt-firmware-to-cudy-official-firmware) is not hardware validation of this unit.

A completed file transfer does not prove that the router accepted the signature or booted. Stop on a signature error. Record the firmware version, request, byte count and exact device message. Never substitute an ELF, ITB, UBI or third-party sysupgrade for the vendor recovery file.

## Already running OpenWrt

Use authenticated LuCI System > Backup / Flash Firmware for normal OpenWrt sysupgrade. Keep native image compatibility checks enabled; never force an incompatible image. Back up configuration first. Standard builds target cudy_p5, not cudy_p5-ubootmod. No automatic bootloader writes or partition conversion.

External recovery: https://github.com/MayorBug/ubootP5webui/releases

MayorBug documents factory UBI uploads matching the current layout, limited to 32 MiB in recovery, and initramfs RAM boot. The RAM-test ELF is not a flash image. Stock dual-slot and full NAND layouts are not interchangeable. Stock-slot factory writes and conversion back to stock are reported as simulated only. Recovery requires separate validation on the actual device. Do not expose recovery to WAN.

CI requires luci and luci-mod-system. This is native LuCI integration, not a new custom flashing backend. Hardware and browser acceptance tests remain pending.

## Hash and transfer checks

CRC32 checks a transfer for accidental corruption. SHA-256 compares the complete image with a trusted reference digest. Neither provides the manufacturer private signing key. Editing an image and updating its CRC or hash produces new local checksums, but does not restore a valid manufacturer signature. The CI mutation test flips a byte and rejects the changed R21 even when local checksum information is regenerated. No physical router signature validation has been run.

The Web Recovery workflow builds both upstream images with pinned source and toolchain and executes the upstream backend and browser tests. The ELF is RAM-only, starts via the documented UART/bootelf route, and must not be renamed to recovery.bin. The MBN remains a separate bootloader candidate. Direct factory UBI flashing on the original dual layout is only simulated upstream. Use the RAM boot and matching LuCI sysupgrade route for the original layout.

The source build sets cudy_p5 only and includes P5 LuCI Recovery, authenticated standard LuCI flash route, Polish language, NSS and modem packages. Always check that sysupgrade -T accepts the image on the actual device. Do not force flash. The upstream OpenWrt upgrade routine may update the redundant bootconfig records. Firmware upgrades require current backups and working recovery.
