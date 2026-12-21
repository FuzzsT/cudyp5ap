#!/usr/bin/env python3
"""Package only the ordinary P5 sysupgrade for an already compatible OpenWrt."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

import verify

AP_FILES = (
    'www/luci-static/resources/view/network/p5-ap.js',
    'usr/share/rpcd/acl.d/p5-aio.json',
)
REQUIRED_PACKAGES = (
    'luci-base', 'luci-mod-system', 'luci-i18n-base-pl', 'uhttpd',
    'rpcd', 'cgi-io', 'luci-app-sqm', 'wwand', 'luci-app-nss',
)


def check_ap_acl(data):
    acl = json.loads(data)['p5-ap-config']
    verify.require(acl['read']['ubus'] == {'network.interface.lan': ['status']},
                   'Unexpected AP runtime RPC rights')
    verify.require(acl['write'] == {'uci': ['dhcp']}, 'Unexpected AP write rights')


def check_ap_files(root, overlay):
    for rel in AP_FILES:
        data = subprocess.check_output(['unsquashfs', '-cat', str(root), rel])
        verify.require(data == (overlay / rel).read_bytes(), 'Built overlay mismatch: ' + rel)
        if rel.endswith('.json'):
            check_ap_acl(data)
    print('AP runtime view and narrowly scoped ACL: exact source content verified')


def package(src, out, overlay):
    image = src / (verify.PROFILE + 'squashfs-sysupgrade.bin')
    verify.require(0 < image.stat().st_size < verify.SLOT, 'Sysupgrade size limit')
    manifest = src / (verify.PREFIX + '.manifest')
    names = {line.split()[0] for line in manifest.read_text().splitlines() if line.strip()}
    for name in REQUIRED_PACKAGES:
        verify.require(name in names, 'Missing package ' + name)
    metadata = json.loads(verify.command(src / 'fwtool', '-i', '-', image))
    verify.check_metadata(metadata)
    with tempfile.TemporaryDirectory() as scratch:
        tmp = Path(scratch)
        verify.inspect_tar(image, tmp)
        check_ap_files(tmp / 'root', overlay)
    out.mkdir(parents=True, exist_ok=False)
    shutil.copyfile(image, out / image.name)
    shutil.copyfile(manifest, out / manifest.name)
    shutil.copyfile(src / 'revisions.txt', out / 'revisions.txt')
    (out / 'metadata.json').write_text(json.dumps(metadata, indent=2) + '\n')
    (out / 'README.txt').write_text(
        'Cudy P5 AP Diagnostics - EXPERIMENTAL SYSUPGRADE ONLY\n'
        'For a matching, already running OpenWrt cudy,p5, stock dual-slot layout only.\n'
        'Not a first-install image, stock Cudy update, recovery.bin, or bootloader.\n'
        'No physical device test. Verify backup, exact hardware/layout, and SHA-256.\n'
        'Use native LuCI or sysupgrade validation; stop on any rejection; never force.\n'
    )
    digest = hashlib.sha256(image.read_bytes()).hexdigest()
    verify.require(hashlib.sha256((out / image.name).read_bytes()).hexdigest() == digest, 'Copy mismatch')
    print(image.name, image.stat().st_size, digest)


if __name__ == '__main__':
    if len(sys.argv) != 4:
        raise SystemExit('usage: verify_ap_sysupgrade.py COMPILED OUTPUT OVERLAY')
    package(*map(Path, sys.argv[1:]))
