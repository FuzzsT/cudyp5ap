# R21 image layout

Verified against supplied stock 2.4.27 ZIP (ZIP CRC passed).

- Image length: 22807419 bytes.
- FDT total size: 22806996 bytes.
- Trailer length: 423 bytes.
- UBI candidate magic offset: 523608.
- SquashFS candidate magic offset: 4590936.
- Trailer contains OpenWrt metadata for R21 and FWx0 marker, plus unidentified binary data.
- SHA256: 4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62.

Do not treat candidate magic offsets as validated partition boundaries. Preserve vendor update authentication. Rebuilding requires the matching SDK, UBI/SquashFS tooling and verified image generation procedure. No modified image has been produced.
