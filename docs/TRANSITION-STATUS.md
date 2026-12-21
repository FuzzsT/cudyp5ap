# R21 transition image research

Comparison run: https://github.com/FuzzsT/cudyp5ap/actions/runs/50732923465

The three official R21 firmware versions 2.4.27, 2.4.25 and 2.4.23 contain the same-length FIT, U-Boot and UBI components, but their component hashes differ. Each has 272 unclassified bytes between FIT and the recognized fwtool metadata record. Across the three tails, 16 byte positions match and the tails have different SHA-256 digests. The bundled bootloader binary includes RSA, SHA256, signature and CRC32 literals. The exact phrase "Invalid signature" was not found there.

This supports a hypothesis of an authenticated vendor-specific trailer. It does not identify a confirmed signature scheme, prove recovery verification semantics, or provide a way to authorize a new image. A Cudy-supported signed transition image or documented installation route is still required. Do not copy a vendor trailer to an altered firmware or treat a recomputed CRC as authorization.

No firmware was created or flash-tested by these workflows. The analysis is read-only and the artifacts are JSON reports, not recovery images. No changes were made to main or the existing release.

## First install without UART — status as of 2026-12-21

- Device reported by owner: Cudy P5 EU V1.0, R21 stock 2.4.27, 256 MiB RAM / 128 MiB NAND, two stock 36 MiB firmware slots.
- Physical TFTP test: device 192.168.1.119 sends RRQ for recovery.bin to the PC at 192.168.1.88. The owner reports stock recovery works and custom firmware is rejected with Invalid signature. TCP/22 was reported closed. The LAN loader receives the request successfully; it cannot instruct the bootloader to execute the ELF.
- Public GPL SDK audit: https://github.com/FuzzsT/cudyp5ap/actions/runs/50735804566 — the public U-Boot autoboot source includes both RSA verification and the recovery.bin TFTP request. This is source evidence, not proof of the complete behavior of the installed binary.
- Packaging audit: https://github.com/FuzzsT/cudyp5ap/actions/runs/50736128215 — the public R21 sysupgrade recipe and fwtool metadata definition were found. No signing tool reference was found in the sampled packaging macros. This does not establish that the vendor never possessed other signing infrastructure.
- Current custom Web recovery instructions: https://github.com/MayorBug/ubootP5webui/blob/main/INSTALL.md — first launch from stock bootloader requires a working UART console. Do not serve the RAM-only ELF as recovery.bin.
- NSS images: https://github.com/kuncy7/openwrt-nss-edma/releases — stock layout and ubootmod layout are separate. A factory UBI is not an authenticated Cudy stock recovery image.
- Cudy official FAQ: https://www.cudy.com/en-us/blogs/faq/openwrt-software-download — the manufacturer provides model-specific intermediate releases for supported models. P5 support reply dated 9 September 2026 described its intermediate firmware as unavailable at that time: https://www.cudy.com/en-kz/blogs/faq/openwrt-software-download?page=36 . No current P5 signed transition was verified.

## Developer support request (draft; not sent)

To: support@cudy.com (https://www.cudy.com/pages/contact)

Subject: Cudy P5 EU V1.0 R21 — request for authorized OpenWrt development installation image

Hello Cudy Support,

I own a Cudy P5 EU V1.0 running the original R21 2.4.27 firmware. It has 256 MiB RAM and 128 MiB NAND. I am developing an OpenWrt-based firmware and an access-point mode for this device. The stock TFTP recovery is working, but it rejects custom images with Invalid signature. UART access is not available in my current installation.

A community OpenWrt NSS build exists for the device (stock dual-rootfs and separate U-Boot-mod layouts), and a public Web recovery project is documented here:
https://github.com/kuncy7/openwrt-nss-edma/releases
https://github.com/MayorBug/ubootP5webui/blob/main/INSTALL.md

Could your engineering team please provide a Cudy-authorized, hardware-compatible intermediate image for P5 EU V1.0/R21, or a documented developer installation procedure over Ethernet that does not require opening the device? Please specify the supported firmware versions, NAND layout, verification procedure, whether installation is through the stock web interface or TFTP, and a supported rollback procedure. If an intermediate image is unavailable, could you advise whether an engineering/development firmware is available to device owners?

I do not need your private signing key. An official signed development image or supported installation procedure would be sufficient.

Thank you.

## Acceptance criteria before attempting first installation

1. Vendor confirms exact model, board revision, stock NAND layout, supported firmware version, and install transport. Do not use files intended for another Cudy model or hardware revision.
2. Obtain image through a verified manufacturer channel and verify the checksum it supplies. A checksum alone does not establish vendor authorization.
3. Keep the known-good stock recovery separately, back up configuration, and use direct isolated Ethernet and stable power. Preserve the vendor's instructions.
4. Install only using the confirmed method. Verify first boot and recovery on the actual device; do not infer success from TFTP completion or a green CI job.
5. Choose the matching OpenWrt stock-layout image only once the installation path is confirmed. Do not repartition without the documented custom-bootloader route and verified backups.

Until these conditions are met, no LAN-only transition recovery.bin is marked flashable.


## Transition Preparation Kit

The new workflow `.github/workflows/p5-transition-kit.yml` assembles an explicitly incomplete first-install kit. It includes a local Windows byte-for-byte staging tool for a manufacturer-supplied image with independently supplied SHA-256 and documented transport, previously compiled RC3 stock-layout OpenWrt stage-2 images, and LAN Loader 2.0. No recovery.bin is created by CI. The tool does not verify the manufacturer signature, sign, alter, or transmit the image. No new first-install route was discovered. The original source forum thread could not be retrieved in the web research; the public MayorBug installation guide still states that a working UART is required for the initial launch. The support request remains a draft, not sent.
