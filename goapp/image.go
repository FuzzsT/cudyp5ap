package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"strings"
)

//go:embed catalog.json
var catalogBytes []byte

const maxImage = 128 << 20
const stockSHA = "4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62"
const stockZIP = "785b2d6029e386fc67c8d523edd361003199be0d4beac76bce3abee63dbd5b6e"
const stockSize = 22807419
const ramName = "p5-ramtest-NOT-FOR-FLASH.elf"
const stockName = "recovery.bin"

type catalogEntry struct {
	Kind string
	Name string
	Size int
	SHA string
}

type imageInfo struct {
	Kind string
	Name string
	Size int
	SHA string
	CRC string
	Trusted bool
	LocalOEM bool
	Guide string
	Inspection inspection
}

type image struct {
	info imageInfo
	data []byte
}

func digest(data []byte) string { s:=sha256.Sum256(data); return hex.EncodeToString(s[:]) }

func readLimited(r io.Reader, limit int64) ([]byte,error) {
	b,e:=io.ReadAll(io.LimitReader(r,limit+1))
	if e!=nil{return nil,e}
	if int64(len(b))>limit{return nil,errors.New("Plik przekracza dozwolony rozmiar")}
	return b,nil
}

func unpackStock(b []byte) ([]byte,error) {
	if len(b)!=20266575 || digest(b)!=stockZIP {return nil,errors.New("ZIP nie odpowiada sprawdzonej wersji Cudy R21 2.4.27")}
	z,e:=zip.NewReader(bytes.NewReader(b),int64(len(b))); if e!=nil{return nil,e}
	var found *zip.File
	for _,f:=range z.File {
		if !f.FileInfo().IsDir() && f.UncompressedSize64==stockSize {
			if found!=nil{return nil,errors.New("Niejednoznaczny obraz ZIP")}; found=f
		}
	}
	if found==nil{return nil,errors.New("Brak obrazu R21 w ZIP")}
	r,e:=found.Open();if e!=nil{return nil,e};defer r.Close()
	out,e:=readLimited(r,stockSize);if e!=nil{return nil,e}
	if len(out)!=stockSize || digest(out)!=stockSHA{return nil,errors.New("Nieprawidłowy BIN R21")}
	return out,nil
}

func likelyTar(b []byte) string {
	r:=tar.NewReader(bytes.NewReader(b))
	for i:=0;i<8;i++ {
		h,e:=r.Next();if e!=nil{return ""}
		if h.Typeflag==tar.TypeReg && h.Size<=4096 && strings.HasSuffix(h.Name,"/CONTROL"){
			d,e:=readLimited(r,4096);if e==nil {
				s:=strings.TrimSpace(string(d))
				if h.Name=="sysupgrade-cudy_p5/CONTROL" && s=="BOARD=cudy_p5"{return "OpenWrt sysupgrade cudy_p5"}
				if strings.Contains(s,"cudy_p5-ubootmod"){return "OpenWrt ubootmod — inny układ NAND"}
			}
		}
	}
	return ""
}

func makeImage(b []byte, entries []catalogEntry)(*image,error) {
	if len(b)==0||len(b)>maxImage{return nil,errors.New("Pusty lub zbyt duży plik")}
	if bytes.HasPrefix(b,[]byte("PK\x03\x04")) {
		var e error;b,e=unpackStock(b);if e!=nil{return nil,e}
	}
	info:=imageInfo{Kind:"unknown",Name:"",Size:len(b),SHA:digest(b),CRC:fmt.Sprintf("%08X",crc32.ChecksumIEEE(b)),
		Guide:"Plik poza sprawdzonym katalogiem tego wydania. Nie przygotowano recovery ani TFTP.",Inspection:inspectImage(b)}
	if len(b)==stockSize && info.SHA==stockSHA {
		info.Kind="stock";info.Name=stockName;info.Trusted=true
		info.Guide="Fabryczny R21. TFTP po RESET przywraca system Cudy; nie otwiera instalacji OpenWrt. Wybierz serwer tylko przy odzyskiwaniu fabrycznym."
		return &image{info,b},nil
	}
	for _,e:=range entries{
		if e.Size!=len(b) || !strings.EqualFold(e.SHA,info.SHA){continue}
		info.Kind=e.Kind;info.Name=e.Name;info.Trusted=true
		switch e.Kind{
		case "luci":
			if e.Name!="recovery.bin" || likelyTar(b)!="OpenWrt sysupgrade cudy_p5"{return nil,errors.New("Niezgodny format sysupgrade")}
			info.Guide="OpenWrt cudy,p5, dwa sloty. W fabrycznym R21 uzyskaj najpierw Web Recovery z RAM i uruchom initramfs. Następnie test sysupgrade -T i LuCI."
		case "ram":
			if e.Name!=ramName || !bytes.HasPrefix(b,[]byte{0x7f,'E','L','F'}){return nil,errors.New("Nieprawidłowy ELF")}
			info.Guide="Web Recovery w RAM. TFTP uruchom z UART 115200 według instrukcji. ELF NIE jest obrazem do zapisu NAND."
		case "itb":
			if !bytes.HasPrefix(b,[]byte{0xd0,0x0d,0xfe,0xed}){return nil,errors.New("Nieprawidłowy FIT")}
			info.Guide="OpenWrt initramfs — Boot / Flash OpenWrt → Initramfs w Web Recovery."
		case "ubi":
			if !bytes.HasPrefix(b,[]byte("UBI#")){return nil,errors.New("Nieprawidłowy UBI")}
			info.Guide="Factory UBI dla zgodnego Web Recovery i dwóch slotów. Preferuj test initramfs, ponieważ zapis dual-slot wymaga weryfikacji sprzętowej."
		case "mbn":
			info.Guide="Kandydat bootloadera MBN. Aplikacja nie zapisuje go do NAND. Użyj RAM ELF i procedury kopii zapasowych."
		default:return nil,errors.New("Nieznany wpis katalogu")
		}
		return &image{info,b},nil
	}
	if s:=likelyTar(b);s!=""{info.Kind=s}
	if bytes.HasPrefix(b,[]byte("UBI#")){info.Kind="Nieznany UBI"}
	if bytes.HasPrefix(b,[]byte{0xd0,0x0d,0xfe,0xed}){info.Kind="Nieznany FIT / R21"}
	if bytes.HasPrefix(b,[]byte{0x7f,'E','L','F'}){info.Kind="Nieznany ELF"}
	info.LocalOEM=localOEMCandidate(info)
	if info.LocalOEM {info.Guide="Poza katalogiem SHA-256. Jeśli to dokładnie fabryczny BIN, który już działał przez RESET/TFTP na tym P5, można udostępnić go bez zmian w trybie własnego recovery Cudy. Aplikacja nie potwierdza podpisu ani kompatybilności."}
	return &image{info,b},nil
}
func entries()([]catalogEntry,error){
	var v []catalogEntry
	if err:=json.Unmarshal(catalogBytes,&v);err!=nil{return nil,err}
	for _,e:=range v{if len(e.SHA)!=64 || e.Size<1 || e.Size>maxImage || e.Name=="" || strings.ContainsAny(e.Name,"/\\\"\r\n"){return nil,errors.New("Uszkodzony katalog wydania")}}
	return v,nil
}

func tftpEligible(i *image)bool {return i!=nil&&i.info.Trusted&&((i.info.Kind=="stock"&&i.info.Name==stockName)||(i.info.Kind=="ram"&&i.info.Name==ramName))}

const maxTFTPImage = 65535*512-1
func localOEMCandidate(i imageInfo)bool {
	if i.Trusted || i.Size<512<<10 || i.Size>maxTFTPImage || i.Inspection.OpenWrtControl!="" {return false}
	switch i.Kind {
	case "unknown":
		return i.Inspection.Format=="Nieustalony"
	case "Nieznany FIT / R21":
		return i.Inspection.Format=="FDT/FIT (nagłówek)" && i.Inspection.FITSizeWithinFile
	}
	return false
}
type transferSelection struct{ Name string; Data []byte; Diagnostic bool }
func selectTransfer(i *image,mode,sha string,attested bool)(transferSelection,error){
	if mode=="diagnostic"{return transferSelection{Diagnostic:true},nil}
	if i==nil{return transferSelection{},errors.New("Najpierw wybierz plik firmware lub użyj testu nasłuchu")}
	if sha==""||sha!=i.info.SHA{return transferSelection{},errors.New("Plik zmienił się — sprawdź i wybierz go ponownie")}
	if tftpEligible(i)&&mode==i.info.Kind{return transferSelection{Name:i.info.Name,Data:i.data},nil}
	if mode=="stock-local"&&attested&&i.info.LocalOEM&&localOEMCandidate(i.info){
		return transferSelection{Name:stockName,Data:i.data},nil
	}
	return transferSelection{},errors.New("TFTP z plikiem zablokowany: wybierz zweryfikowany R21/ELF lub potwierdź własny działający fabryczny BIN. Obrazy OpenWrt sysupgrade/UBI nie są do recovery po RESET.")
}
