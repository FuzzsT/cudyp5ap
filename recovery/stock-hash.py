#!/usr/bin/env python3
"""Read-only report for the exact vendor R21 P5 file. Modified bytes stay in RAM."""
import hashlib
import json
from pathlib import Path
import struct
import subprocess
import tempfile
import zipfile
import zlib

ZIP_SHA = '785b2d6029e386fc67c8d523edd361003199be0d4beac76bce3abee63dbd5b6e'
BIN_SHA = '4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62'
URL = 'https://www.cudy.com/cdn/shop/files/P5-R21-2.4.27-20260303-183038-sysupgrade.zip?v=8393908796286737834'

def sums(b):
    return {'size': len(b), 'sha256': hashlib.sha256(b).hexdigest(),
            'crc32': '%08X' % zlib.crc32(b)}

with tempfile.TemporaryDirectory() as d:
    p = Path(d)
    source = p/'stock.zip'
    subprocess.run(['curl','-fLsS','--retry','3','--max-time','120','-o',str(source),URL],check=True)
    assert sums(source.read_bytes())['sha256'] == ZIP_SHA
    with zipfile.ZipFile(source) as archive:
        assert archive.testzip() is None
        candidates = [m for m in archive.infolist() if m.file_size == 22807419]
        assert len(candidates)==1
        data = archive.read(candidates[0])
    original = sums(data)
    assert original['sha256']==BIN_SHA
    magic,length=struct.unpack_from('>II',data)
    assert magic==0xd00dfeed and 40<=length<=len(data)
    dtb=p/'fit.dtb'
    dtb.write_bytes(data[:length])
    def fdt(*args):
        return subprocess.check_output(['fdtget',*args],text=True,stderr=subprocess.DEVNULL).strip()
    found=[]
    def visit(path):
        for name in fdt('-l',str(dtb),path).splitlines():
            node=path.rstrip('/')+'/'+name
            if name.startswith(('hash','signature')):
                try:
                    algorithm=fdt('-t','s',str(dtb),node,'algo')
                except subprocess.CalledProcessError:
                    algorithm='unknown'
                found.append({'node':node,'algorithm':algorithm})
            visit(node)
    try:
        visit('/')
    except subprocess.CalledProcessError:
        found.append({'note':'FIT traversal incomplete; vendor trailer is not interpreted.'})
    altered=bytearray(data)
    offset=length//2
    altered[offset]^=1
    changed=sums(altered)
    assert changed['sha256']!=original['sha256']
    assert changed['crc32']!=original['crc32']
    assert bytes(altered[length:])==data[length:]
    # A fresh manifest describes the modified bytes, but cannot match the trusted original.
    manifest=json.loads(json.dumps(changed))
    assert manifest==sums(altered) and manifest['sha256']!=BIN_SHA
    report={
        'stock_original':original,
        'fit_length':length,'trailer_length':len(data)-length,
        'fit_hash_or_signature_nodes':found,
        'simulation':{'changed_offset':offset,'trailer_copied_unchanged':True,
                      'modified_local_checksums':manifest,'matches_original':False},
        'conclusion':'CRC32 and SHA-256 can be recalculated, but a new checksum or unchanged trailer cannot establish manufacturer signature authenticity. No modified firmware was exported. No physical bootloader test has been performed.'
    }
    Path('stock-check-report.json').write_text(json.dumps(report,indent=2)+'\n')
    print(json.dumps(report,indent=2))
