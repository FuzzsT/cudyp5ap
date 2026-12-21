package main

import (
 "bufio"
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "hash/crc32"
 "io"
 "os"
 "path/filepath"
 "strings"
)

const maxInspectSize int64 = 128*1024*1024

type imageInfo struct {
 Size int64
 SHA256,CRC32,Format,Known string
 FDTBytes int64
}

func identifyImageHeader(b []byte,size int64)(string,int64){
 if bytes.HasPrefix(b,[]byte("SPINAND!")){return "MediaTek SPI-NAND preloader (nie P5)",0}
 if len(b)>=4{
  switch binary.BigEndian.Uint32(b[:4]){
  case 0x010064aa:return "ARM Trusted Firmware FIP (bootloader, nie recovery)",0
  case 0xd00dfeed:
   if len(b)<40{return "FDT/FIT magic, niepelny naglowek",0}
   length:=int64(binary.BigEndian.Uint32(b[4:8]))
   if length<40||length>size{return "FDT/FIT magic, niezgodny deklarowany rozmiar",0}
   return "FDT/FIT (naglowek, nie weryfikacja podpisu)",length
  case 0x7f454c46:return "ELF",0
  case 0x55424923:return "UBI",0
  case 0x27051956:return "U-Boot legacy uImage",0
  case 0x504b0304:return "ZIP",0
  }
 }
 if len(b)>=2&&b[0]==0x1f&&b[1]==0x8b{return "gzip",0}
 if len(b)>=262&&bytes.Equal(b[257:262],[]byte("ustar")){return "tar",0}
 return "nierozpoznany naglowek lub surowy kontener",0
}

func knownImage(sum string,size int64)string{
 switch{
 case foreignM3000(sum):return "BLOKADA: Cudy M3000 MediaTek/filogic — niezgodny z Qualcomm P5 R21"
 case sum==stockSHA&&size==stockSize:return "Oryginalny Cudy P5 R21 2.4.27; nie jest obrazem przejsciowym OpenWrt"
 case sum=="dbea7cb82f3b0d5b46d2997f276530348ed06ff60f2306ceed4ef74e6dd5a53a":return "Oryginalny Cudy P5 R21 2.4.25; nie obraz przejsciowy OpenWrt, tryb automatyczny tylko 2.4.27; inne wersje recznie"
 case sum=="eba6d255715b276f41cf17e9b3f893f0e254b843f6b320340b5cd1a1805038dd":return "Oryginalny Cudy P5 R21 2.4.23; nie obraz przejsciowy OpenWrt, tryb automatyczny tylko 2.4.27; inne wersje recznie"
 case sum==ramSHA&&size==ramSize:return "Znany ELF Web Recovery RC3; RAM-only, nie flashowac"
 case sum=="1e61fc9ff0946c4fb7028d233b866604ecd2693ede47bd18a6233ea2b6e0d313"&&size==16269056:return "OpenWrt P5 RC3 initramfs ITB; nie jest fabrycznym recovery.bin"
 case sum=="ff732b349e52b16a5fa62a0b0424895b6799a659965a33d8f5bd6f615724091d"&&size==17301504:return "OpenWrt P5 RC3 factory UBI (stock dual-slot layout); nie stock recovery.bin"
 case sum=="83066ddbb380c06ae47eae5a5f2fe31c3660ca431e9247ee1f02a10cc8228aa9"&&size==16466179:return "OpenWrt P5 RC3 sysupgrade (stock dual-slot layout); tylko zgodny OpenWrt"
 case sum=="785b2d6029e386fc67c8d523edd361003199be0d4beac76bce3abee63dbd5b6e":return "Znany oryginalny ZIP Cudy P5 R21 2.4.27; nie obraz przejsciowy OpenWrt"
 default:return "Nieznany plik: brak potwierdzenia akceptacji przez stock R21"
 }
}

func inspectImage(path string)(imageInfo,error){
 var result imageInfo
 f,e:=os.Open(path);if e!=nil{return result,e};defer f.Close()
 info,e:=f.Stat();if e!=nil{return result,e}
 if !info.Mode().IsRegular()||info.Size()<=0||info.Size()>maxInspectSize{return result,fmt.Errorf("Wymagany regularny plik 1 B–128 MiB")}
 result.Size=info.Size()
 prefix:=make([]byte,512)
 n,e:=io.ReadFull(f,prefix)
 if e!=nil&&e!=io.EOF&&e!=io.ErrUnexpectedEOF{return result,e}
 result.Format,result.FDTBytes=identifyImageHeader(prefix[:n],result.Size)
 if _,e=f.Seek(0,io.SeekStart);e!=nil{return result,e}
 h:=sha256.New();c:=crc32.NewIEEE()
 n64,e:=io.Copy(io.MultiWriter(h,c),io.LimitReader(f,maxInspectSize+1));if e!=nil{return result,e}
 after,e:=f.Stat();if e!=nil{return result,e}
 if n64!=result.Size||after.Size()!=result.Size||!after.ModTime().Equal(info.ModTime()){return result,fmt.Errorf("Plik zmienil sie podczas odczytu")}
 result.SHA256=hex.EncodeToString(h.Sum(nil))
 result.CRC32=fmt.Sprintf("%08x",c.Sum32())
 result.Known=knownImage(result.SHA256,result.Size)
 return result,nil
}

func runInspectImage(args []string)error{
 if len(args)==0{args=[]string{ask(bufio.NewReader(os.Stdin),"Sciezka do obrazu (mozna przeciagnac tutaj): ")}}
 if len(args)!=1{return fmt.Errorf("Podaj jeden plik")}
 path:=strings.Trim(strings.TrimSpace(args[0]),"\"")
 if path==""{return fmt.Errorf("Nie wybrano pliku")}
 result,e:=inspectImage(path);if e!=nil{return e}
 fmt.Println("CUDY P5 IMAGE INSPECT — tylko odczyt, bez sieci")
 fmt.Printf("Plik: %s\nRozmiar: %d B\nSHA-256: %s\nCRC32 calosci: %s\nFormat: %s\n",filepath.Base(path),result.Size,result.SHA256,result.CRC32,result.Format)
 if result.FDTBytes!=0{fmt.Printf("Deklarowany rozmiar FDT: %d B; pozostale bajty: %d B\n",result.FDTBytes,result.Size-result.FDTBytes)}
 fmt.Println("Rozpoznanie:",result.Known)
 fmt.Println("Nie zweryfikowano podpisu producenta; nie wykonano flashowania.")
 return nil
}

