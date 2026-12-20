#!/usr/bin/env python3
"""Gate the two standard-layout artifacts. Never write to a device."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile
import struct
import zlib

PREFIX = 'openwrt-qualcommax-ipq50xx'
PROFILE = PREFIX + '-cudy_p5-'
SLOT = 36 * 1024 * 1024
BASE = Path(__file__).resolve().parent


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def command(*args):
    return subprocess.check_output(args, text=True).strip()


def check_metadata(meta):
    require(meta['supported_devices'] == ['cudy,p5'], 'Wrong supported_devices')
    require(meta.get('compat_version', '1.0') == '1.0', 'Unexpected compatibility version')
    require(meta['version']['board'] == 'cudy_p5', 'Unexpected board')
    require(meta['version']['target'] == 'qualcommax/ipq50xx', 'Unexpected target')


def inspect_fit(path, tmp):
    def prop(node, key, kind='s'):
        return command('fdtget', '-t', kind, path, node, key)
    config = prop('/configurations', 'default')
    require(config == 'config@mp03.3', 'Unexpected FIT configuration')
    node = '/configurations/' + config
    kernel = '/images/' + prop(node, 'kernel')
    tree = '/images/' + prop(node, 'fdt')
    require(prop(kernel, 'type') == 'kernel', 'Missing kernel')
    require(prop(kernel, 'arch') == 'arm64', 'Unexpected architecture')
    require(prop(kernel, 'compression') == 'lzma', 'Unexpected kernel compression')
    require(prop(tree, 'type') == 'flat_dt', 'Missing device tree')
    dtb = tmp / 'p5.dtb'
    dtb.write_bytes(bytes(int(b, 16) for b in prop(tree, 'data', 'bx').split()))
    compatible = command('fdtget', '-t', 's', dtb, '/', 'compatible').split()
    require(compatible == ['cudy,p5', 'qcom,ipq5018'], 'Wrong device tree')
    print(path.name, config, compatible, path.stat().st_size)


def check_squashfs(root):
    def read(name):
        return command('unsquashfs', '-cat', root, name)
    menu = json.loads(read('usr/share/luci/menu.d/luci-mod-system.json'))
    entry = menu['admin/system/flash']
    require(entry['action']['path'] == 'system/flash', 'Missing LuCI flash route')
    require('luci-mod-system-flash' in entry['depends']['acl'], 'Missing protection')
    acl = json.loads(read('usr/share/rpcd/acl.d/luci-mod-system.json'))
    require('write' in acl['luci-mod-system-flash'], 'Missing flash rights')
    views = 'www/luci-static/resources/view/system/'
    page = read(views + 'flash.js')
    for s in ('validate_firmware_image', '/sbin/sysupgrade', '--test'):
        require(s in page, 'Missing firmware check ' + s)
    require('admin/system/flash' in read(views + 'p5-aio.js'), 'Missing dashboard')
    require('admin/system/p5-aio-update' in json.loads(read('usr/share/luci/menu.d/p5-aio.json')), 'Missing AIO menu')
    acl_extra = json.loads(read('usr/share/rpcd/acl.d/p5-aio.json'))
    require('p5-aio-board' in acl_extra and 'p5-ap-config' in acl_extra, 'Missing AIO/AP ACL')
    require('admin/network/p5-ap' in json.loads(read('usr/share/luci/menu.d/p5-aio.json')), 'Missing AP menu')
    require('uci.save()' in read('www/luci-static/resources/view/network/p5-ap.js'), 'Missing AP stage UI')
    require('--stage' in read('usr/sbin/p5-ap-stage'), 'Missing AP stage script')
    require('cudy_p5_do_upgrade' in read('lib/upgrade/platform.sh'), 'Missing platform upgrade handler')
    require('--test' in read('sbin/sysupgrade'), 'Missing test mode')
    print('SquashFS OK | LuCI views, menu, permissions and native upgrade checks')


def inspect_tar(image, tmp):
    prefix = 'sysupgrade-cudy_p5/'
    with tarfile.open(image, mode='r:') as archive:
        files = [m for m in archive if not m.isdir()]
        require(len(files) == 3 and all(m.isfile() and 0 < m.size <= SLOT for m in files),
                'Unexpected sysupgrade file type or length')
        require({m.name for m in files} == {prefix + k for k in ('CONTROL', 'kernel', 'root')},
                'Wrong archive structure')
        require(archive.extractfile(prefix + 'CONTROL').read().strip() == b'BOARD=cudy_p5', 'CONTROL mismatch')
        for part in ('root', 'kernel'):
            (tmp / part).write_bytes(archive.extractfile(prefix + part).read())
    inspect_fit(tmp / 'kernel', tmp)
    check_squashfs(tmp / 'root')


def inspect_factory(path):
    data = path.read_bytes()
    peb = 128 * 1024
    require(4 * peb <= len(data) <= 32 * 1024**2 and len(data) % peb == 0,
            'Invalid factory UBI size or alignment')
    sequence = set()
    for offset in range(0, len(data), peb):
        block = data[offset:offset+peb]
        ec = block[:64]
        require(ec[:4] == b'UBI#' and ec[4] == 1, 'Invalid UBI EC magic/version')
        vid_offset, data_offset, image_seq = struct.unpack_from('>III', ec, 16)
        require((vid_offset, data_offset) == (2048, 4096), 'Wrong UBI page layout')
        sequence.add(image_seq)
        require((zlib.crc32(ec[:60]) ^ 0xffffffff) == struct.unpack_from('>I', ec, 60)[0], 'UBI EC CRC')
        vid = block[vid_offset:vid_offset+64]
        if vid == b'\xff' * 64:
            continue
        require(vid[:4] == b'UBI!' and vid[4] == 1, 'Invalid UBI VID header')
        require((zlib.crc32(vid[:60]) ^ 0xffffffff) == struct.unpack_from('>I', vid, 60)[0], 'UBI VID CRC')
    require(len(sequence)==1, 'UBI image sequence mismatch')
    print('Factory UBI headers, CRCs and geometry OK', path.name)


def main(src, out):
    image = src / (PROFILE + 'squashfs-sysupgrade.bin')
    ram = src / (PROFILE + 'initramfs-uImage.itb')
    factory = src / (PROFILE + 'squashfs-factory.ubi')
    require(0 < image.stat().st_size < SLOT and 0 < ram.stat().st_size <= 32 * 1024**2, 'Size limit')
    manifest = src / (PREFIX + '.manifest')
    names = {line.split()[0] for line in manifest.read_text().splitlines() if line.strip()}
    for package in ('luci-base', 'luci-mod-system', 'luci-i18n-base-pl', 'uhttpd',
                    'rpcd', 'cgi-io', 'luci-app-sqm', 'wwand', 'luci-app-nss'):
        require(package in names, 'Missing package ' + package)
    meta = json.loads(command(src / 'fwtool', '-i', '-', image))
    check_metadata(meta)
    print(json.dumps(meta, indent=2))
    with tempfile.TemporaryDirectory() as scratch:
        tmp = Path(scratch)
        inspect_tar(image, tmp)
        inspect_fit(ram, tmp)
        inspect_factory(factory)
    dest = out / 'LuCI-ONLY' / 'recovery.bin'
    dest.parent.mkdir(parents=True)
    (out / 'RAM-ONLY').mkdir()
    (out / 'WEB-RECOVERY-ONLY').mkdir()
    shutil.copyfile(image, dest)
    shutil.copyfile(image, dest.parent / image.name)
    shutil.copyfile(factory, out / 'WEB-RECOVERY-ONLY' / factory.name)
    shutil.copyfile(ram, out / 'RAM-ONLY' / ram.name)
    digest = hashlib.sha256(image.read_bytes()).hexdigest()
    require(digest == hashlib.sha256(dest.read_bytes()).hexdigest(), 'Copy mismatch')
    script = (BASE / 'p5-check.sh').read_text()
    require(script.count('@P5_IMAGE_SHA256@') == 1, 'Bad SHA placeholder')
    (out / 'p5-check.sh').write_text(script.replace('@P5_IMAGE_SHA256@', digest))
    (out / 'metadata.json').write_text(json.dumps(meta, indent=2) + '\n')
    for f in [manifest, src / 'revisions.txt', *src.glob('*.buildinfo')]:
        shutil.copyfile(f, out / f.name)
    print('LuCI-ONLY/recovery.bin', dest.stat().st_size, digest)


if __name__ == '__main__':
    main(Path(sys.argv[1]), Path(sys.argv[2]))
