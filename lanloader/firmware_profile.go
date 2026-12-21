package main

import (
 "archive/zip"
 "bytes"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "hash/crc32"
 "io"
 "path/filepath"
 "strings"
)

type firmwareMetadata struct{
 Devices []string `json:"supported_devices"`
 NewDevices []string `json:"new_supported_devices"`
 Version struct{
  Dist,Version,Target,Board string
 } `json:"version"`
}

// Read only JSON metadata near the end. This is classification, not a
// cryptographic signature check or proof of the physical flash layout.
func extractMetadata(b []byte) firmwareMetadata{
 if len(b)>64*1024{b=b[len(b)-64*1024:]}
 for i:=len(b)-1;i>=0;i--{
  if b[i]!='{'{continue}
  // Do not decode random binary data: require the known metadata key nearby.
  limit:=i+512;if limit>len(b){limit=len(b)}
  if !bytes.Contains(b[i:limit],[]byte(`"supported_devices"`)){continue}
  var m firmwareMetadata
  if e:=json.NewDecoder(bytes.NewReader(b[i:])).Decode(&m);e==nil&&len(m.Devices)>0&&m.Version.Board!=""{return m}
 }
 return firmwareMetadata{}
}
func hasDevice(m firmwareMetadata,n string)bool{
 for _,v:=range append(append([]string(nil),m.Devices...),m.NewDevices...){if strings.EqualFold(v,n){return true}}
 return false
}
func r21Metadata(m firmwareMetadata)bool{
 return hasDevice(m,"R21")&&strings.EqualFold(m.Version.Board,"ipq")&&(m.Version.Target==""||m.Version.Target=="qualcommax/ipq50xx")
}
func p5OpenWrtMetadata(m firmwareMetadata)bool{
 return (hasDevice(m,"cudy,p5")||hasDevice(m,"cudy_p5"))&&m.Version.Target=="qualcommax/ipq50xx"&&!strings.Contains(strings.ToLower(m.Version.Board),"ubootmod")
}

// Validate only the root FIT description using bounds-checked FDT fields.
// No image/signature modification is performed.
func r21FIT(b []byte)bool{
 if len(b)<40||binary.BigEndian.Uint32(b[:4])!=0xd00dfeed{return false}
 u:=func(i int)uint64{return uint64(binary.BigEndian.Uint32(b[i:i+4]))}
 total,st,ss,sz,stsz:=u(4),u(8),u(12),u(32),u(36)
 if total<40||total>uint64(len(b))||st<40||ss<40||st+stsz>total||ss+sz>total||stsz<8{return false}
 structure:=b[st:st+stsz];stringsBlock:=b[ss:ss+sz]
 if binary.BigEndian.Uint32(structure[:4])!=1||structure[4]!=0{return false}
 for pos:=8;pos+4<=len(structure);{
  token:=binary.BigEndian.Uint32(structure[pos:pos+4]);pos+=4
  if token==4{continue};if token!=3||pos+8>len(structure){return false}
  n:=uint64(binary.BigEndian.Uint32(structure[pos:pos+4]));off:=uint64(binary.BigEndian.Uint32(structure[pos+4:pos+8]));pos+=8
  if off>=uint64(len(stringsBlock))||n>uint64(len(structure)-pos){return false}
  end:=bytes.IndexByte(stringsBlock[off:],0);if end<0{return false}
  if string(stringsBlock[off:off+uint64(end)])=="description"{return bytes.Equal(structure[pos:pos+int(n)],[]byte("R21\x00"))}
  pos+=(int(n)+3)&^3
 }
 return false
}

func foreignTransition(sum string)bool{
 switch sum{
 case "912f3482cb13aa1392dd29cdfefb15d4d2869241a5c0f29487a216be0ab8c44b", // AP3000 Wall R68
 "5e15f155c57513ebe80e6d64ded2fd70604a969d91292ddd0a35aa805fa0261a", // LT300 v3 R100
 "0b7f42f918fea7cc6a370695b76115b692bd0d38fc6778b9fc493e8b4d32a9b5", // M3000 R37
 "702d8a0019f50d81565bf2b7d0eecd1ca4e1720937b1f8340bd4be77c79a2552", // TR3000 256 MB R103
 "08e887e5efbc782f95e55814dcf1d2e94d167795f683ab93caff12f88c984a8a": // WR1300
 return true
 }
 return foreignM3000(sum)
}

func payloadInfo(b []byte)imageInfo{
 n:=len(b);prefix:=b;if n>512{prefix=b[:512]}
 info:=imageInfo{Size:int64(n),SHA256:digest(b),CRC32:fmt.Sprintf("%08x",crc32.ChecksumIEEE(b))}
 info.Format,info.FDTBytes=identifyImageHeader(prefix,int64(n))
 info.Known=knownImage(info.SHA256,int64(n))
 m:=extractMetadata(b)
 info.Board=m.Version.Board;info.Target=m.Version.Target;info.Version=m.Version.Version;info.Devices=m.Devices
 if foreignTransition(info.SHA256)||(len(m.Devices)>0&&!r21Metadata(m)&&!p5OpenWrtMetadata(m)){
  info.Route="foreign";info.Known="Niezgodny model/platforma lub layout — nie P5 R21 stock dual-slot";return info
 }
 if strings.HasPrefix(info.Known,"Oryginalny Cudy P5 R21 "){info.Route="stock";return info}
 if info.SHA256==ramSHA&&n==ramSize{info.Route="elf";return info}
 if strings.HasPrefix(info.Known,"OpenWrt P5 RC3")||p5OpenWrtMetadata(m){info.Route="openwrt";return info}
 if r21Metadata(m)&&r21FIT(b){info.Route="r21-candidate";return info}
 if info.Format=="nierozpoznany naglowek lub surowy kontener"&&n>=4096{info.Route="opaque"}else{info.Route="blocked"}
 return info
}

// Accept exactly one firmware payload in a ZIP. No filesystem extraction.
func singleZipPayload(b []byte)([]byte,string,error){
 z,e:=zip.NewReader(bytes.NewReader(b),int64(len(b)));if e!=nil{return nil,"",e}
 var selected *zip.File
 for _,f:=range z.File{
  if f.FileInfo().IsDir(){continue}
  ext:=strings.ToLower(filepath.Ext(f.Name))
  switch ext{case ".bin",".itb",".ubi",".elf",".fip",".mbn":default:continue}
  if selected!=nil{return nil,"",fmt.Errorf("ZIP zawiera więcej niż jeden obraz; rozpakuj właściwy plik")}
  selected=f
 }
 if selected==nil||selected.UncompressedSize64==0||selected.UncompressedSize64>uint64(maxInspectSize){return nil,"",fmt.Errorf("ZIP bez jednego poprawnego obrazu do 128 MiB")}
 f,e:=selected.Open();if e!=nil{return nil,"",e};defer f.Close()
 data,e:=io.ReadAll(io.LimitReader(f,maxInspectSize+1));if e!=nil{return nil,"",e}
 if len(data)==0||int64(len(data))>maxInspectSize||uint64(len(data))!=selected.UncompressedSize64{return nil,"",fmt.Errorf("Niezgodny rozmiar obrazu ZIP")}
 return data,filepath.Base(strings.ReplaceAll(selected.Name,"\\","/")),nil
}
func inspectBytes(b []byte)imageInfo{
 info:=payloadInfo(b)
 if info.Format=="ZIP"{
  data,name,e:=singleZipPayload(b)
  if e!=nil{info.ArchiveNote=e.Error();return info}
  payload:=payloadInfo(data);info.Payload=&payload;info.InnerName=name;info.Route=payload.Route
 }
 return info
}
func effectiveInfo(i imageInfo)imageInfo{if i.Payload!=nil{return *i.Payload};return i}

// Accept a published SHA-256 or the first column of a SHA256SUMS line.
// Hash matching proves byte identity, never vendor signature or hardware fit.
func checkExpectedSHA(expected,actual string)error{
 fields:=strings.Fields(expected);if len(fields)==0{return nil}
 sum:=strings.ToLower(fields[0]);decoded,e:=hex.DecodeString(sum)
 if e!=nil||len(decoded)!=32{return fmt.Errorf("Oczekiwany SHA-256 musi mieć 64 cyfry HEX (można wkleić linię SHA256SUMS)")}
 if sum!=strings.ToLower(actual){return fmt.Errorf("SHA-256 NIEZGODNY — operacja zablokowana")}
 return nil
}
