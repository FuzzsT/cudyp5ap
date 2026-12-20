#!/usr/bin/env python3
"""Package pinned upstream sources while a full project build is running."""
from pathlib import Path
import hashlib, shutil, subprocess, sys
import verify

files = [["config.buildinfo","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/config.buildinfo","56c8d7b89c3e1a38ee822633faac3a1318ce09066107dec6e910da729d94c2ae"],["feeds.buildinfo","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/feeds.buildinfo","f729e8d19e3d2b7cff4ee51631265f64bfde2c31646d5381b0856d3316baad82"],["openwrt-qualcommax-ipq50xx-cudy_p5-initramfs-uImage.itb","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-initramfs-uImage.itb","7728ce76f15d60d2122008429fa442718538a3e28ac5665a73675d5dad882318"],["openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-factory.ubi","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-factory.ubi","e6dedabfaf1b664c804b62c039c7bf22d7b8fee78c02951c2286e3270785d41a"],["openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-sysupgrade.bin","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-sysupgrade.bin","8f1d9861ff93befe9c33d90d02af3abcdceef06478f173df519aad223d50c022"],["openwrt-qualcommax-ipq50xx.manifest","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx.manifest","074e36ba9e92c314b01ac44650024fb321dd1060773c06b24dcd1bc60a56c0f6"],["source.buildinfo","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/source.buildinfo","2e1e771a67ac8c95441c2273479ce28f2772684f1c8636d507a112c4f87be707"]]
out=Path('reference')
out.mkdir()
ram=out/'RAM-ONLY'
ram.mkdir()
luci=out/'LuCI-ONLY'
luci.mkdir()
factory=out/'WEB-RECOVERY-ONLY'
factory.mkdir()
for name,url,digest in files:
    d = ram if name.endswith('.itb') else factory if name.endswith('.ubi') else luci if name.endswith('sysupgrade.bin') else out
    target=d/name
    subprocess.run(['curl','-fLsS','--retry','3','--max-time','120','-o',str(target),url],check=True)
    assert hashlib.sha256(target.read_bytes()).hexdigest()==digest, name
    if name.endswith('sysupgrade.bin'):
        shutil.copyfile(target,luci/'recovery.bin')
        preflight=Path('recovery/p5-check.sh').read_text().replace('@P5_IMAGE_SHA256@',digest)
        (out/'p5-check.sh').write_text(preflight)
    if name.endswith('.ubi'):
        data=target.read_bytes()
        assert 4*128*1024 <= len(data) <= 32*1024**2 and len(data)%(128*1024)==0 and data[:4]==b'UBI#'
    print('PASS upstream pinned hash',name,digest)
(out/'README.txt').write_text('MayorBug upstream reference build p5-46165681280-1. These are byte-for-byte reference files, not a new FuzzsT compilation. LuCI-ONLY is for an existing compatible OpenWrt. WEB-RECOVERY-ONLY is for the matching layout of MayorBug Web Recovery. RAM-ONLY is for supported RAM boot. Never offer these artifacts to stock Cudy reset-button TFTP. Hardware validation remains necessary. The separate R21 recovery is downloaded locally by Windows AIO.\n')
notes=Path('recovery/INSTRUKCJA-PL.txt').read_text().replace('System >\n   P5 LuCI Recovery prowadzi do standardowej aktualizacji kolejnych zgodnych\n   obrazów sysupgrade.','System > Backup / Flash Firmware prowadzi do kolejnych zgodnych\n   aktualizacji sysupgrade. Ta referencyjna paczka nie ma dodatkowego menu AIO.')
(out/'INSTRUKCJA-PL.txt').write_text(notes)
rows=[]
for file in sorted(out.rglob('*')):
    if file.is_file():
        rows.append(hashlib.sha256(file.read_bytes()).hexdigest()+'  '+file.relative_to(out).as_posix())
(out/'SHA256SUMS').write_text('\n'.join(rows)+'\n')
