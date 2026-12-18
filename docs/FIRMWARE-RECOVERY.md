# P5 AIO Firmware & Recovery

Use authenticated LuCI System > Backup / Flash Firmware for normal OpenWrt sysupgrade. Keep native image compatibility checks enabled; never force an incompatible image. Back up configuration first. Standard builds target cudy_p5, not cudy_p5-ubootmod. No automatic bootloader writes or partition conversion.

External recovery: https://github.com/MayorBug/ubootP5webui/releases

MayorBug documents factory UBI uploads matching the current layout, limited to 32 MiB in recovery, and initramfs RAM boot. The RAM-test ELF is not a flash image. Stock dual-slot and full NAND layouts are not interchangeable. Stock-slot factory writes and conversion back to stock are reported as simulated only. Recovery requires separate validation on the actual device. Do not expose recovery to WAN.

CI requires luci and luci-mod-system. This is native LuCI integration, not a new custom flashing backend. Hardware and browser acceptance tests remain pending.
