package main

import(
 "encoding/binary"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestInspectImageDigest(t *testing.T){
 p:=filepath.Join(t.TempDir(),"example.bin")
 if e:=os.WriteFile(p,[]byte("abc"),0600);e!=nil{t.Fatal(e)}
 r,e:=inspectImage(p)
 if e!=nil||r.Size!=3||r.SHA256!="ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"||r.CRC32!="352441c2"||!strings.Contains(r.Known,"Nieznany"){t.Fatal(r,e)}
 b,e:=os.ReadFile(p);if e!=nil||string(b)!="abc"{t.Fatal("file changed",e)}
}
func TestInspectImageHeader(t *testing.T){
 b:=make([]byte,40);binary.BigEndian.PutUint32(b,0xd00dfeed);binary.BigEndian.PutUint32(b[4:],40)
 s,n:=identifyImageHeader(b,40);if n!=40||!strings.Contains(s,"FDT/FIT"){t.Fatal(s,n)}
 binary.BigEndian.PutUint32(b[4:],100)
 s,n=identifyImageHeader(b,40);if n!=0||!strings.Contains(s,"niezgodny"){t.Fatal(s,n)}
 if s,_=identifyImageHeader([]byte{0x7f,0x45,0x4c,0x46},4);s!="ELF"{t.Fatal(s)}
 if s,_=identifyImageHeader([]byte("UBI#"),4);s!="UBI"{t.Fatal(s)}
}
func TestInspectKnownImages(t *testing.T){
 if !strings.Contains(knownImage(stockSHA,stockSize),"Oryginalny")||!strings.Contains(knownImage(ramSHA,ramSize),"RAM-only"){t.Fatal("missing known file")}
 if !strings.Contains(knownImage(ramSHA,ramSize+1),"Nieznany"){t.Fatal("size mismatch accepted")}
}
