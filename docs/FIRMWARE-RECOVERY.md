# P5 AIO Firmware & Recovery

## Factory Cudy P5 EU V1.0

For a working P5, use the [wired access point guide](../update/README.md) first. Recovery may erase settings and does not add an AP mode selector. The Windows utility prepares only an exact copy of the documented [Cudy R21 2.4.27 image](STOCK-FIRMWARE.md) for a stock device. It keeps TFTP files separate from the server and checksums the output. Verify the hardware version, bootloader, requested name and destination before offering a file. Generic [Cudy recovery guidance](https://www.cudy.com/en-gb/blogs/faq/how-to-recovery-the-cudy-router-from-openwrt-firmware-to-cudy-official-firmware) is not hardware validation of this unit.

A completed file transfer does not prove that the router accepted the signature or booted. Stop on a signature error. Record the firmware version, request, byte count and exact device message. Never substitute an ELF, ITB, UBI or third-party sysupgrade for the vendor recovery file.

## Already running OpenWrt

Use authenticated LuCI System > Backup / Flash Firmware for normal OpenWrt sysupgrade. Keep native image compatibility checks enabled; never force an incompatible image. Back up configuration first. Standard builds target cudy_p5, not cudy_p5-ubootmod. No automatic bootloader writes or partition conversion.

External recovery: https://github.com/MayorBug/ubootP5webui/releases

MayorBug documents factory UBI uploads matching the current layout, limited to 32 MiB in recovery, and initramfs RAM boot. The RAM-test ELF is not a flash image. Stock dual-slot and full NAND layouts are not interchangeable. Stock-slot factory writes and conversion back to stock are reported as simulated only. Recovery requires separate validation on the actual device. Do not expose recovery to WAN.

CI requires luci and luci-mod-system. This is native LuCI integration, not a new custom flashing backend. Hardware and browser acceptance tests remain pending.
