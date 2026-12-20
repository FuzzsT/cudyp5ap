#!/usr/bin/env python3
"""Check format against pinned upstream binaries; no device operations."""
import verify
import json
import hashlib
from pathlib import Path
import tempfile
import subprocess
import sys
import tarfile
import zlib

files = [["openwrt-qualcommax-ipq50xx-cudy_p5-initramfs-uImage.itb","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-initramfs-uImage.itb","7728ce76f15d60d2122008429fa442718538a3e28ac5665a73675d5dad882318"],["openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-sysupgrade.bin","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-sysupgrade.bin","8f1d9861ff93befe9c33d90d02af3abcdceef06478f173df519aad223d50c022"],["openwrt-qualcommax-ipq50xx-cudy_p5-ubootmod-initramfs-uImage.itb","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-ubootmod-initramfs-uImage.itb","84a5f174c45b1b000a0eff05f1e70a55fac6da69951362a13773a433d46e7c92"],["openwrt-qualcommax-ipq50xx-cudy_p5-ubootmod-squashfs-sysupgrade.bin","https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-ubootmod-squashfs-sysupgrade.bin","70a5f2fcefff009533c4cbd0d64f54bb9e39158376aaaa8a9cf95bcc50684a9b"]]
def fetch(url, digest, path):
    subprocess.run(['curl','--fail','--location','--silent','--show-error','--retry','3','--max-time','120','-o',str(path),url], check=True)
    data = path.read_bytes()
    assert hashlib.sha256(data).hexdigest() == digest
    return data

with tempfile.TemporaryDirectory() as td:
    tmp = Path(td)
    images = []
    for name,url,digest in files:
        p = tmp/name
        data = fetch(url,digest,p)
        changed = bytearray(data)
        changed[len(changed)//2] ^= 1
        assert hashlib.sha256(changed).hexdigest() != digest
        assert zlib.crc32(changed) != zlib.crc32(data)
        print('PASS CRC32 and SHA-256 detect modified file',name)
        images.append(p)
    sysupgrade = next(p for p in images if p.name.endswith('sysupgrade.bin'))
    ram = next(p for p in images if p.name.endswith('.itb'))
    meta = json.loads(verify.command(sys.argv[1],'-i','-',sysupgrade))
    verify.check_metadata(meta)
    print('PASS reference metadata', meta)
    invalid = json.loads(json.dumps(meta))
    invalid['supported_devices'] = ['cudy,p5-ubootmod']
    try:
        verify.check_metadata(invalid)
    except ValueError:
        print('PASS reject mod metadata')
    else:
        raise AssertionError('Accepted mod metadata')
    with tarfile.open(sysupgrade, 'r:') as tar:
        prefix = 'sysupgrade-cudy_p5/'
        assert tar.extractfile(prefix+'CONTROL').read().strip() == b'BOARD=cudy_p5'
        kernel = tmp/'kernel'
        kernel.write_bytes(tar.extractfile(prefix+'kernel').read())
        root = tmp/'root'
        root.write_bytes(tar.extractfile(prefix+'root').read())
        assert verify.command('unsquashfs','-cat',root,'www/luci-static/resources/view/system/flash.js').find('validate_firmware_image') >= 0
    verify.inspect_fit(kernel,tmp)
    verify.inspect_fit(ram,tmp)
    factory = tmp/'factory.ubi'
    data = fetch('https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-factory.ubi','e6dedabfaf1b664c804b62c039c7bf22d7b8fee78c02951c2286e3270785d41a',factory)
    verify.inspect_factory(factory)
    corrupt = bytearray(data)
    corrupt[60] ^= 1
    factory.write_bytes(corrupt)
    try:
        verify.inspect_factory(factory)
    except ValueError:
        print('PASS corrupt UBI CRC rejected')
    else:
        raise AssertionError('Accepted malformed factory UBI')
    print('PASS reference FIT and stock-layout LuCI contents')
