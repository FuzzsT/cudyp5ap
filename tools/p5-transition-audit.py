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
    board_recipes=[]
    upgrade_check_locations=[]
    config_packages=[]
    public_boot_sources=[]
    autoboot_evidence=[]
    packaging_macros=[]
    terms=["mkimage","mkits","fwtool","append-metadata","fit","signature","sign-image","sysupgrade"]
    with tarfile.open(path,"r|gz") as archive:
        for i in archive:
            if not i.isfile() or not (0<i.size<=512*1024): continue
            n=i.name.lstrip("./")
            config=n.endswith("/18.06/.config_P5")
            image_recipe=("/18.06/target/linux/" in n and "/image/" in n and re.search(r"ipq|qca|qualcomm",n,re.I) and n.endswith((".mk","Makefile",".sh")))
            general_recipe=re.search(r"/(?:include/image[^/]*\.mk|scripts/(?:mkits[^/]*|[^/]*fwtool[^/]*))$",n)
            upgrade_source=("/18.06/" in n and n.endswith((".sh",".lua",".c",".h","Makefile",".mk")) and ("/lib/upgrade/" in n or "/luci-gui-R21/" in n or "/target/linux/ipq/" in n and "/base-files/" in n or re.search(r"/(?:package/boot/uboot-ipq[^/]*|qca/src/u-boot[^/]*)/",n)))
            relevant=image_recipe or general_recipe or upgrade_source
            if not (config or relevant): continue
            # Only public build definitions or source. No private-key or certificate files.
            obj=archive.extractfile(i)
            if obj is None: continue
            contents=obj.read().decode("utf-8","replace")
            if config:
                target.extend(x for x in contents.splitlines() if re.fullmatch(r"CONFIG_TARGET[A-Za-z0-9_]+=y",x))
                config_packages.extend(x for x in contents.splitlines() if re.fullmatch(r"CONFIG_PACKAGE_[A-Za-z0-9_.+-]+[=]y",x) and re.search(r"cudy|r21|fwtool|firmware|upgrade|uboot|signature",x,re.I))
            if (image_recipe or general_recipe) and len(selected)<200:
                counts={t:len(re.findall(re.escape(t),contents,re.I)) for t in terms}
                counts={k:v for k,v in counts.items() if v}
                if counts: selected.append({"path":n,"build_term_counts":counts})
            if image_recipe or general_recipe:
                # Locate the public Make definition used by R21. Summarize the
                # packaging steps without extracting private material or image bytes.
                for match in re.finditer(r"(?m)^\s*define\s+([^\n]+)\n([\s\S]*?)^\s*endef\b",contents):
                    name=match.group(1).strip()
                    if not re.search(r"Image/Sysupgrade/ubifs|Build/.+(?:fit|metadata|sysupgrade)",name,re.I): continue
                    body=match.group(2)
                    tags=sorted(set(t.lower() for t in re.findall(r"(?i)\b(?:mkimage|mkits(?:\.sh)?|mksquashfs|ubinize|mkfs\.ubifs|fwtool|sha256sum|openssl|usign|sign-image|signature|append-metadata|crc32|fit|sysupgrade|cat|dd)\b",body)))
                    packaging_macros.append({"path":n,"macro":name,"line":contents.count("\n",0,match.start())+1,"public_tool_or_format_terms":tags,
                        "mentions_signing":bool(re.search(r"\b(?:openssl|usign|sign-image|signature|sign_firmware)\b",body,re.I))})
            if image_recipe and re.search(r"\bR21\b",contents,re.I):
                # Record public recipe directives, not any binary, key or signature value.
                directives=[]
                lines=contents.splitlines()
                for k,line in enumerate(lines):
                    if re.search(r"\bR21\b",line,re.I):
                        directives.append({"line":k+1,"text":line.strip()[:240]})
                board_recipes.append({"path":n,"board_reference_lines":directives[:30],
                    "has_mkimage":bool(re.search("mkimage",contents,re.I)),
                    "has_signing_term":bool(re.search(r"\bsignature\b|\bsign-image\b|\bsign_firmware\b",contents,re.I))})
            if n.endswith("/qca/src/u-boot-2016/common/autoboot.c"):
                # Identify public call sites and recovery-related literals, not key material or firmware bytes.
                for k,line in enumerate(contents.splitlines()):
                    if re.search(r"rsa_verify\s*\(|recovery\.bin|sha256[_a-zA-Z0-9]*\s*\(|firmware_signature|verify_signature|verify_firmware",line,re.I):
                        if len(line)<=250 and not re.search(r"PRIVATE KEY|0x[0-9a-f]{24,}",line,re.I):
                            autoboot_evidence.append({"line":k+1,"text":line.strip()})
            if upgrade_source:
                found=[term for term in ["Invalid signature","fwtool_check_signature","verify_signature","firmware_signature","verify_firmware","check_firmware","rsa_verify"] if term.lower() in contents.lower()]
                if found and len(upgrade_check_locations)<100:
                    upgrade_check_locations.append({"path":n,"public_symbol_or_literal":found})
                if re.search(r"/(?:package/boot/uboot-ipq[^/]*|qca/src/u-boot[^/]*)/",n) and len(public_boot_sources)<100:
                    public_boot_sources.append(n)
    return {"P5_target_config":target,"public_build_recipe_candidates":selected,"R21_recipe_references":board_recipes,
        "P5_firmware_related_packages":config_packages[:100],"public_upgrade_check_locations":upgrade_check_locations,
        "public_bootloader_source_paths_sample":public_boot_sources,
        "autoboot_public_call_sites":autoboot_evidence[:50],
        "public_packaging_macros":packaging_macros[:100],
        "note":"Keyword and public source references establish only what is present in the scanned GPL distribution, not availability of an authorized signature or acceptance by stock recovery."}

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
    print("R21 public recipes:",json.dumps(report["sdk"]["R21_recipe_references"]))
    print("Firmware related packages:",json.dumps(report["sdk"]["P5_firmware_related_packages"]))
    print("Public verification references:",json.dumps(report["sdk"]["public_upgrade_check_locations"]))
    print("Public bootloader source candidate count:",len(report["sdk"]["public_bootloader_source_paths_sample"]))
    print("Public autoboot call sites:",json.dumps(report["sdk"]["autoboot_public_call_sites"]))
    print("Public packaging macros:",json.dumps(report["sdk"]["public_packaging_macros"]))

if __name__=="__main__":
    main()
