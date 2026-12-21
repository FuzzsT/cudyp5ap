#!/usr/bin/env python3
"""Assemble read-only engineering inputs; never communicate with a router."""
from pathlib import Path
import hashlib
import json
import re
import shutil
import zlib

root = Path("intake")
out = Path("output")
profile = "openwrt-qualcommax-ipq50xx-cudy_p5-"
def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()
def require(ok, message):
    if not ok:
        raise ValueError(message)
def copy(src, dest):
    require(src.is_file() and not src.is_symlink(), f"Missing or unsafe: {src}")
    dest.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(src, dest)

diag = root / "diagnostic"
ram = root / "ram"
fw = root / "openwrt"
exe = diag / "P5-Admin-Diagnostic.exe"
require(exe.read_bytes()[:2] == b"MZ", "Unexpected diagnostic format")
hashes = re.findall(r"(?i)\b[0-9a-f]{64}\b", (diag / "SHA256SUMS.txt").read_text(encoding="utf-8-sig"))
require(len(hashes) == 1 and hashes[0].lower() == sha(exe), "Diagnostic checksum mismatch")
elf = ram / "p5-ramtest-NOT-FOR-FLASH.elf"
data = elf.read_bytes()
require(data[:5] == b"\x7fELF\x01", "Unexpected RAM ELF")
crc = f"{zlib.crc32(data):08x}"
report = (ram / "RAM-check.txt").read_text()
require(f"bytes={len(data)} CRC32={crc}" in report, "RAM CRC/size mismatch")
meta = json.loads((fw / "metadata.json").read_text())
require(meta["supported_devices"] == ["cudy,p5"], "Wrong device")
require(meta["version"]["board"] == "cudy_p5" and meta["version"]["target"] == "qualcommax/ipq50xx", "Wrong target")
itb = fw / "RAM-ONLY" / (profile + "initramfs-uImage.itb")
image = fw / "LuCI-ONLY" / (profile + "squashfs-sysupgrade.bin")
require(itb.read_bytes()[:4] == b"\xd0\x0d\xfe\xed" and 0 < itb.stat().st_size <= 32*1024**2, "Bad FIT")
require(0 < image.stat().st_size < 36*1024**2, "Wrong sysupgrade size")
require(sha(image) == sha(fw / "LuCI-ONLY/recovery.bin"), "Image aliases differ")
require(f"expected='{sha(image)}'" in (fw / "p5-check.sh").read_text(), "Test script not matched to image")

copy(Path("migration/START-HERE-PL.md"), out / "START-HERE-PL.md")
for name in ("P5-Admin-Diagnostic.exe", "README.txt", "SHA256SUMS.txt"):
    copy(diag / name, out / "01-DIAGNOSTYKA" / name)
for name in ("p5-ramtest-NOT-FOR-FLASH.elf", "RAM-check.txt", "memory-report.txt", "CZYTAJ.txt", "ubootP5webui-source.tar.gz"):
    copy(ram / name, out / "02-UART-RAM-ONLY" / name)
copy(itb, out / "03-OPENWRT-RAM-ONLY" / itb.name)
copy(image, out / "04-OPENWRT-SYSUPGRADE-EXPERIMENTAL" / image.name)
for name in ("p5-check.sh", "metadata.json"):
    copy(fw / name, out / "04-OPENWRT-SYSUPGRADE-EXPERIMENTAL" / name)
for name in ("revisions.txt",):
    copy(fw / name, out / "05-BUILD-EVIDENCE" / name)
for f in list(fw.glob("*.manifest")) + list(fw.glob("*.buildinfo")):
    copy(f, out / "05-BUILD-EVIDENCE" / f.name)
for original, label in ((ram, "ram"), (fw, "openwrt")):
    copy(original / "SHA256SUMS", out / "05-BUILD-EVIDENCE" / (label + "-original-SHA256SUMS.txt"))
(out / "SOURCE-ARTIFACTS.txt").write_text(
    "P5 AP Edition migration kit - experimental, CI packaging only\n"
    "Diagnostic: https://github.com/FuzzsT/cudyp5ap/actions/runs/50865062426/artifacts/17465817226\n"
    "RAM ELF: https://github.com/FuzzsT/cudyp5ap/actions/runs/50859741552/artifacts/17463338293\n"
    "Matching OpenWrt ITB and sysupgrade: https://github.com/FuzzsT/cudyp5ap/actions/runs/50680672387/artifacts/17390228516\n"
    f"ELF bytes={len(data)} CRC32={crc}\n"
    f"ITB SHA256={sha(itb)}\n"
    f"SYSUPGRADE SHA256={sha(image)}\n"
    "No stock firmware, flashable U-Boot, factory UBI or recovery.bin in this package.\n"
    "Source archive manifests describe original source artifacts, including files intentionally excluded here.\n",
    encoding="utf-8")
files = sorted(p for p in out.rglob("*") if p.is_file())
(out / "SHA256SUMS").write_text("".join(f"{sha(p)}  {p.relative_to(out).as_posix()}\n" for p in files), encoding="utf-8")
print("Packaged and checksummed", len(files), "files")
