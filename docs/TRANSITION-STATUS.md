# R21 transition image research

Comparison run: https://github.com/FuzzsT/cudyp5ap/actions/runs/50732923465

The three official R21 firmware versions 2.4.27, 2.4.25 and 2.4.23 contain the same-length FIT, U-Boot and UBI components, but their component hashes differ. Each has 272 unclassified bytes between FIT and the recognized fwtool metadata record. Across the three tails, 16 byte positions match and the tails have different SHA-256 digests. The bundled bootloader binary includes RSA, SHA256, signature and CRC32 literals. The exact phrase "Invalid signature" was not found there.

This supports a hypothesis of an authenticated vendor-specific trailer. It does not identify a confirmed signature scheme, prove recovery verification semantics, or provide a way to authorize a new image. A Cudy-supported signed transition image or documented installation route is still required. Do not copy a vendor trailer to an altered firmware or treat a recomputed CRC as authorization.

No firmware was created or flash-tested by these workflows. The analysis is read-only and the artifacts are JSON reports, not recovery images. No changes were made to main or the existing release.
