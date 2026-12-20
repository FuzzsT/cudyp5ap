#!/usr/bin/env python3
"""Run the exact BusyBox shell preflight against synthetic device data."""
import hashlib
from pathlib import Path
import subprocess
import tempfile
import os

source = Path('recovery/p5-check.sh').read_text()
good = '''dev: size erasesize name
mtd2: 00040000 00020000 "0:bootconfig"
mtd3: 00040000 00020000 "0:bootconfig1"
mtd14: 02400000 00020000 "rootfs"
mtd15: 02400000 00020000 "rootfs_1"
'''
with tempfile.TemporaryDirectory() as td:
    root = Path(td)
    bin = root / 'bin'
    bin.mkdir()
    def mock(name, text):
        p = bin / name
        p.write_text('#!/bin/sh\n' + text + '\n')
        p.chmod(0o755)
    mock('ubus', 'printf "%s" mock')
    mock('jsonfilter', 'case "$*" in *board_name*) echo "$BOARD";; *release.target*) echo "$TARGET";; *) exit 1;; esac')
    mock('sysupgrade', 'test "$1" = -T || exit 99; echo tested > "$MARKER"; exit "$RESULT"')
    (root/'platform.sh').touch()
    (bin/'validate_firmware_image').touch()
    (bin/'validate_firmware_image').chmod(0o755)
    image = root/'image.bin'
    image.write_bytes(b'fixture')
    digest = hashlib.sha256(image.read_bytes()).hexdigest()
    replacements = {'/tmp/p5-luci-sysupgrade.bin': str(image),
                    '/tmp/sysinfo/board_name': str(root/'board'),
                    '/proc/mtd': str(root/'mtd'),
                    '/lib/upgrade/platform.sh': str(root/'platform.sh'),
                    '/usr/libexec/validate_firmware_image': str(bin/'validate_firmware_image'),
                    '/sbin/sysupgrade': str(bin/'sysupgrade'),
                    '@P5_IMAGE_SHA256@': digest}
    for old,new in replacements.items():
        source = source.replace(old,new)
    check = root/'check.sh'
    check.write_text(source)
    marker = root/'test-called'
    def run(label, expected, called, mtd=good, board='cudy,p5', target='qualcommax/ipq50xx', result=0, payload=b'fixture'):
        marker.unlink(missing_ok=True)
        (root/'mtd').write_text(mtd)
        (root/'board').write_text(board+'\n')
        image.write_bytes(payload)
        env = dict(os.environ, PATH=str(bin)+':'+os.environ['PATH'], BOARD=board, TARGET=target,
                   RESULT=str(result), MARKER=str(marker))
        proc = subprocess.run(['busybox','sh',str(check)], env=env, text=True, capture_output=True)
        assert (proc.returncode == 0) == expected, (label, proc.stdout, proc.stderr)
        assert marker.exists() == called, (label, proc.stdout, proc.stderr)
        print('PASS preflight', label)
    run('dual slot and correct checksum',True,True)
    run('ubootmod',False,False,board='cudy,p5-ubootmod')
    run('vendor R21',False,False,target='ipq')
    run('wrong rootfs size',False,False,mtd=good.replace('02400000','07840000'))
    run('duplicate index',False,False,mtd=good.replace('mtd14:', 'mtd15:'))
    run('missing bootconfig',False,False,mtd=good.replace('0:bootconfig1','other'))
    run('tampered payload',False,False,payload=b'fixturf')
    run('native upgrade rejects image',False,True,result=1)
