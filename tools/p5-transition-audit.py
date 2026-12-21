#!/usr/bin/env python3
"""Read-only format comparison. It never writes a firmware image or signs one."""
import hashlib
import json
import re
import struct
import sys
import tarfile
import zipfile
import zlib
from pathlib import Path

STOCK_SHA = "4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62"
STOCK_SIZE = 22807419
STOCK_NAME = "P5-R21-2.4.27-20260303-183038-sysupgrade.bin"

def digest(data):
    return hashlib.sha256(data).hexdigest()

def fdt_report(data):
    if len(data) < 40 or data[:4] != bytes.fromhex("d00dfeed"):
        return None
    magic, total, off_struct, off_strings, off_reserve, version, last, cpu, len_strings, len_struct = struct.unpack_from(">10I", data)
    if not (40 <= total <= len(data) and 40 <= off_struct <= total and 40 <= off_strings <= total and off_struct + len_struct <= total and off_strings + len_strings <= total):
        raise ValueError("Invalid FDT header bounds")
    strings = data[off_strings:off_strings+len_strings]
    p, end, stack = off_struct, off_struct + len_struct, []
    result = {"declared_bytes": total, "bytes_after_fdt": len(data)-total, "version": version, "image_nodes": [], "configuration_nodes": [], "hash_or_signature_nodes": [], "algorithms": []}
    finished = False
    def cstring(buf, start, limit):
        e = buf.find(b"\0", start, limit)
        if e < 0:
            raise ValueError("Unterminated FDT string")
        return buf[start:e].decode("ascii", "replace"), e+1
    while p+4 <= end:
        token = struct.unpack_from(">I",data,p)[0]
        p += 4
        if token == 1:
            name, p = cstring(data,p,end)
            p=(p+3)&~3
            if len(stack)>64 or len(name)>200: raise ValueError("FDT node bounds")
            stack.append(name)
            path="/".join(stack)
            if len(stack)==3 and stack[1]=="images": result["image_nodes"].append(name)
            if len(stack)==3 and stack[1]=="configurations": result["configuration_nodes"].append(name)
            if re.match(r"^(hash|signature)([-@]|$)",name): result["hash_or_signature_nodes"].append(path)
        elif token==2:
            if not stack: raise ValueError("FDT stack underflow")
            stack.pop()
        elif token==3:
            if p+8>end: raise ValueError("FDT truncated property")
            length, nameoff=struct.unpack_from(">II",data,p)
            p+=8
            if nameoff>=len(strings) or p+length>end: raise ValueError("FDT property bounds")
            name,_=cstring(strings,nameoff,len(strings))
            val=data[p:p+length]
            if name=="algo" and length<=128:
                result["algorithms"].append({"node":"/".join(stack),"algorithm":val.rstrip(b"\0").decode("ascii","replace")})
            p=(p+length+3)&~3
        elif token==4: continue
        elif token==9:
            if stack: raise ValueError("FDT unbalanced nodes")
            finished=True
            break
        else: raise ValueError("Unknown FDT token")
    if not finished: raise ValueError("Missing FDT END")
    return result

def fwtool_trailer(data):
    # OpenWrt fwimage.h: 16-byte network-order trailer with magic, CRC, type and length.
    # This is structural recognition only; it does not establish a trusted signature.
    end=len(data)
    blocks=[]
    while end>=16 and len(blocks)<16:
        magic, crc, kind, size=struct.unpack_from(">IIB3xI",data,end-16)
        if magic!=0x46577830 or not (16<=size<=end) or kind not in (0,1):
            break
        blocks.append({"type":"signature" if kind==0 else "metadata","record_bytes":size})
        end-=size
    return {"recognized_records_from_end":blocks,"remaining_payload_bytes":end,"note":"No signature contents or secrets exported; does not validate trust."}

def image_report(data):
    return {"size_bytes":len(data),"sha256":digest(data),"crc32":"%08X"%(zlib.crc32(data)&0xffffffff),"first_magic":data[:4].hex(),"format_fdt":fdt_report(data),"fwtool_trailer":fwtool_trailer(data)}

def read_stock(p):
    with zipfile.ZipFile(p) as z:
        matches=[i for i in z.infolist() if Path(i.filename).name==STOCK_NAME and not i.is_dir()]
        if len(matches)!=1 or matches[0].file_size!=STOCK_SIZE: raise ValueError("Unexpected stock archive contents")
        stock=z.read(matches[0])
    if len(stock)!=STOCK_SIZE or digest(stock)!=STOCK_SHA: raise ValueError("Stock SHA mismatch")
    return stock

def sdk_report(path):
    selected=[]
    target=[]
    terms=["mkimage","mkits","fwtool","append-metadata","fit","signature","sign-image","sysupgrade"]
    with tarfile.open(path,"r|gz") as archive:
        for i in archive:
            if not i.isfile() or not (0<i.size<=512*1024): continue
            n=i.name.lstrip("./")
            config=n.endswith("/18.06/.config_P5")
            relevant=("/18.06/" in n and (("/target/linux/" in n and "/image/" in n and re.search(r"ipq|qca|qualcomm",n,re.I) and n.endswith((".mk","Makefile",".sh"))) or re.search(r"/(?:include/image[^/]*\.mk|scripts/(?:mkits[^/]*|[^/]*fwtool[^/]*))$",n)))
            if not (config or relevant): continue
            obj=archive.extractfile(i)
            if obj is None: continue
            contents=obj.read().decode("utf-8","replace")
            if config:
                target.extend(x for x in contents.splitlines() if re.fullmatch(r"CONFIG_TARGET[A-Za-z0-9_]+=y",x))
            if relevant and len(selected)<200:
                counts={t:len(re.findall(re.escape(t),contents,re.I)) for t in terms}
                counts={k:v for k,v in counts.items() if v}
                if counts: selected.append({"path":n,"build_term_counts":counts})
    return {"P5_target_config":target,"public_build_recipe_candidates":selected,"note":"Keyword counts identify packaging references, not usable signing credentials or proof of acceptance."}

def selftest():
    pack = lambda n: struct.pack(">I",n)
    structure = pack(1)+b"\x00\x00\x00\x00"+pack(2)+pack(9)
    total = 56+len(structure)
    hdr = struct.pack(">10I",0xd00dfeed,total,56,total,40,17,16,0,0,len(structure))
    fixture = hdr+b"\x00"*16+structure
    assert fdt_report(fixture)["declared_bytes"] == total
    assert fdt_report(fixture+b"trailer")["bytes_after_fdt"] == 7
    assert fdt_report(b"plain tar") is None
    try:
        fdt_report(fixture[:-1])
    except ValueError:
        pass
    else:
        raise AssertionError("Truncated FDT accepted")
    print("FDT self-test: PASS")

def main():
    selftest()
    if len(sys.argv)!=5: raise SystemExit("usage: p5-transition-audit.py SDK.tar.gz stock.zip custom.bin report.json")
    sdk, stock_zip, custom, out=map(Path,sys.argv[1:])
    if custom.stat().st_size>64*1024*1024: raise ValueError("Custom image too large for audit")
    report={"stock":image_report(read_stock(stock_zip)), "custom":image_report(custom.read_bytes()),"sdk":sdk_report(sdk),"stock_accepted_by_router":"reported by owner","custom_accepted_by_router":"not verified; owner reported Invalid signature","conclusion":"Structure comparison is not signature verification. No transition or recovery.bin generated."}
    out.write_text(json.dumps(report,indent=2)+"\n",encoding="utf-8")
    print(json.dumps({k:v for k,v in report.items() if k!="sdk"},indent=2))
    print("P5 target:",report["sdk"]["P5_target_config"])
    print("Recipe candidates:",len(report["sdk"]["public_build_recipe_candidates"]))

if __name__=="__main__":
    main()
