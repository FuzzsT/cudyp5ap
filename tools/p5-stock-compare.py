#!/usr/bin/env python3
"""Compare public vendor images read-only; do not generate or modify firmware."""
import hashlib
import importlib.util
import json
import math
import re
import struct
import sys
import zipfile
from collections import Counter
from pathlib import Path

p = Path(__file__).with_name("p5-transition-audit.py")
spec = importlib.util.spec_from_file_location("p5_audit", p)
audit = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audit)

def read_image(path, expected):
    with zipfile.ZipFile(path) as z:
        matches = [i for i in z.infolist() if not i.is_dir() and Path(i.filename).name == expected]
        if len(matches) != 1 or not 1 <= matches[0].file_size <= 36*1024*1024:
            raise ValueError(f"Unexpected image in {path}")
        return z.read(matches[0])

def digest(b):
    return hashlib.sha256(b).hexdigest()

def extract_components(data):
    # Header and full structure are independently bounds-checked by fdt_report.
    validated = audit.fdt_report(data)
    if validated is None:
        raise ValueError("Expected FIT")
    _, total, pos, str_off, _, _, _, _, str_len, struct_len = struct.unpack_from(">10I", data)
    end = pos+struct_len
    strings = data[str_off:str_off+str_len]
    stack = []
    items = {}
    while pos+4 <= end:
        t = struct.unpack_from(">I",data,pos)[0]; pos+=4
        if t==1:
            stop=data.index(b"\x00",pos,end)
            stack.append(data[pos:stop].decode("ascii","replace"));pos=(stop+4)&~3
        elif t==2:
            stack.pop()
        elif t==3:
            size, off = struct.unpack_from(">II",data,pos);pos+=8
            stop=strings.index(b"\x00",off)
            name=strings[off:stop].decode("ascii","replace")
            if len(stack)==3 and stack[1]=="images" and name=="data":
                items[stack[2]]=data[pos:pos+size]
            pos=(pos+size+3)&~3
        elif t==4:
            continue
        elif t==9:
            break
        else:
            raise ValueError("Unexpected token")
    return items

def entropy(b):
    if not b: return 0
    return round(-sum((n/len(b))*math.log2(n/len(b)) for n in Counter(b).values()),3)

def inspect(data):
    info=audit.image_report(data)
    fdt=info["format_fdt"]
    if fdt is None:
        raise ValueError("Stock does not start with expected FIT")
    recognized_end=info["fwtool_trailer"]["remaining_payload_bytes"]
    begin=fdt["declared_bytes"]
    if recognized_end<begin: raise ValueError("Metadata overlaps FIT")
    tail=data[begin:recognized_end]
    components=extract_components(data)
    info["unclassified_tail"]={"bytes":len(tail),"sha256":digest(tail),"entropy_bits_per_byte":entropy(tail)}
    info["components"]={name:{"size_bytes":len(b),"sha256":digest(b)} for name,b in components.items()}
    boot=components.get("u-boot",b"").lower()
    info["bootloader_literal_presence"]={term:term.encode() in boot for term in [
        "invalid signature","rsa","sha256","signature","crc32",
        "bootelf","tftpboot","recovery.bin","autostart","netconsole","ncip","ncinport","ncoutport",
        "stdin=nc","stdout=nc","stdin=serial","stdout=serial"]}
    return info,tail

def main():
    if len(sys.argv)!=5: raise SystemExit("usage: p5-stock-compare.py 2.4.27.zip 2.4.25.zip 2.4.23.zip report.json")
    versions=[("2.4.27","P5-R21-2.4.27-20260303-183038-sysupgrade.bin"),
              ("2.4.25","P5-R21-2.4.25-20260112-095317-sysupgrade.bin"),
              ("2.4.23","P5-R21-2.4.23-20251205-184137-sysupgrade.bin")]
    result={"images":{},"checks":[]}
    tails=[]
    for (version,name),path in zip(versions,map(Path,sys.argv[1:4])):
        b=read_image(path,name)
        if version=="2.4.27" and digest(b)!=audit.STOCK_SHA: raise ValueError("Pinned stock image mismatch")
        info,tail=inspect(b);info["archive_sha256"]=digest(path.read_bytes())
        result["images"][version]=info;tails.append(tail)
    if len(set(map(len,tails)))==1:
        result["checks"].append({"equal_tail_length":len(tails[0]),
          "identical_byte_positions_across_all_three":sum(a==b==c for a,b,c in zip(*tails)),
          "all_tails_distinct":len(set(tails))==3})
    result["limitations"]="The content is compared without extracting private keys, exporting raw firmware or altering images. A string match is not proof of which algorithm enforces recovery. Only 2.4.27 is independently pinned; other ZIPs are directly sourced from vendor HTTPS and hashed for provenance."
    Path(sys.argv[4]).write_text(json.dumps(result,indent=2)+"\n",encoding="utf-8")
    print(json.dumps(result,indent=2))
if __name__=="__main__":
    main()
