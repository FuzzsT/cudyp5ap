#!/usr/bin/env python3
"""Verify exactly the selected CI artifacts and compile their digest catalog."""
from pathlib import Path
import hashlib, json, shutil, sys, zlib

def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

def verify(root):
    root=root.resolve()
    lists=sorted(root.rglob('SHA256SUMS'))
    if not lists:
        raise ValueError(f'No SHA256SUMS in {root}')
    checked=set()
    for sums in lists:
        for line in sums.read_text(encoding='ascii').splitlines():
            if not line.strip(): continue
            expected, name=line.split(maxsplit=1)
            path=(sums.parent/name.strip().lstrip('*')).resolve()
            if not path.is_relative_to(root) or not path.is_file() or sha(path).lower()!=expected.lower():
                raise ValueError(f'Hash or path mismatch: {path}')
            checked.add(path)
    return checked

fw=Path(sys.argv[1])
web=Path(sys.argv[2])
fw_checked=verify(fw)
web_checked=verify(web)
dest=Path('dist')
dest.mkdir()
shutil.copytree(fw,dest/'Firmware')
shutil.copytree(web,dest/'Web-Recovery')
(dest/'Windows').mkdir()
(dest/'AP').mkdir()
shutil.copyfile('overlay/usr/sbin/p5-ap-stage',dest/'AP/p5-ap-stage')
shutil.copyfile('goapp/README-PL.txt',dest/'README-PL.txt')
shutil.copyfile('goapp/START.cmd',dest/'Windows/START.cmd')
shutil.copyfile('goapp/START-ADMIN.cmd',dest/'Windows/START-ADMIN.cmd')
for name in ['SEND-OPENWRT.cmd','SEND-OPENWRT.ps1']:
    shutil.copyfile('goapp/'+name,dest/'Windows'/name)
profile='openwrt-qualcommax-ipq50xx-cudy_p5-'
def one(root,name):
    matches=list(root.rglob(name))
    if len(matches)!=1: raise ValueError(f'Expected exactly one {name}: {matches}')
    return matches[0]
rows=[]
def entry(kind,path,name,checked):
    if path.resolve() not in checked: raise ValueError(f'No verified digest for {path}')
    data=path.read_bytes()
    if not data or len(data)>128*1024**2: raise ValueError('size')
    rows.append(dict(Kind=kind,Name=name,Size=len(data),SHA=sha(path)))
    print(kind,name,len(data),sha(path),'CRC32 %08X'%zlib.crc32(data))
original=one(fw,profile+'squashfs-sysupgrade.bin')
alias=fw/'LuCI-ONLY'/'recovery.bin'
if sha(original)!=sha(alias) or alias.resolve() not in fw_checked: raise ValueError('Alias mismatch')
metadata=json.loads((fw/'metadata.json').read_text())
if metadata['supported_devices']!=['cudy,p5'] or metadata['version']['target']!='qualcommax/ipq50xx':
    raise ValueError('Wrong OpenWrt profile')
entry('luci',original,'recovery.bin',fw_checked)
for kind,suffix in [('itb','initramfs-uImage.itb'),('ubi','squashfs-factory.ubi')]:
    p=one(fw,profile+suffix)
    entry(kind,p,p.name,fw_checked)
elf=one(web,'p5-ramtest-NOT-FOR-FLASH.elf')
mbn=one(web,'p5-uboot.mbn')
entry('ram',elf,elf.name,web_checked)
entry('mbn',mbn,mbn.name,web_checked)
Path('goapp/catalog.json').write_text(json.dumps(rows,indent=2)+'\n')
(dest/'catalog.json').write_text(json.dumps(rows,indent=2)+'\n')
