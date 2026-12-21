package main

import(
 "bufio"
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)
const model="Cudy P5 EU V1.0 / R21"
const maxImage=64*1024*1024
const maxTFTP=65535*512-1
var knownNotTransition=map[string]string{
 "4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62":"fabryczny R21 2.4.27",
 "dbea7cb82f3b0d5b46d2997f276530348ed06ff60f2306ceed4ef74e6dd5a53a":"fabryczny R21 2.4.25",
 "eba6d255715b276f41cf17e9b3f893f0e254b843f6b320340b5cd1a1805038dd":"fabryczny R21 2.4.23",
 "33ae4462747372d752131160b55a9c4ef18b713baf8ee2b2eb146ed737c9d480":"ELF RAM-only",
 "56ff7582a0c47807115b62d92aa84dcd170c19b470b1e93d2fbadd09e7e00523":"ELF RAM-only upstream",
 "1e61fc9ff0946c4fb7028d233b866604ecd2693ede47bd18a6233ea2b6e0d313":"OpenWrt RC3 initramfs",
 "ff732b349e52b16a5fa62a0b0424895b6799a659965a33d8f5bd6f615724091d":"OpenWrt RC3 factory UBI",
 "83066ddbb380c06ae47eae5a5f2fe31c3660ca431e9247ee1f02a10cc8228aa9":"OpenWrt RC3 sysupgrade / LuCI-only",
 "7728ce76f15d60d2122008429fa442718538a3e28ac5665a73675d5dad882318":"OpenWrt NSS initramfs",
 "e6dedabfaf1b664c804b62c039c7bf22d7b8fee78c02951c2286e3270785d41a":"OpenWrt NSS factory UBI",
 "8f1d9861ff93befe9c33d90d02af3abcdceef06478f173df519aad223d50c022":"OpenWrt NSS sysupgrade",
 "84a5f174c45b1b000a0eff05f1e70a55fac6da69951362a13773a433d46e7c92":"OpenWrt ubootmod initramfs",
 "d32546b07c8576b1c48c14b217ee25a81938f9a7ebcc13b7b8fd894031fef338":"OpenWrt ubootmod UBI",
 "70a5f2fcefff009533c4cbd0d64f54bb9e39158376aaaa8a9cf95bcc50684a9b":"OpenWrt ubootmod sysupgrade",
 "7825074ee9bba6c6611b68fb84e31cf2626c8d994b203eb206c360ec2010d799":"custom U-Boot MBN",
}
type manifest struct{
 Model string `json:"model"`
 Transport string `json:"transport_reported_by_user"`
 ManufacturerReference string `json:"manufacturer_reference_reported_by_user"`
 File string `json:"filename"`
 Size int `json:"size_bytes"`
 SHA256 string `json:"sha256"`
 SignatureVerification string `json:"signature_verification"`
 HardwareTest string `json:"hardware_test"`
 Status string `json:"status"`
}
func sum(b []byte)string{s:=sha256.Sum256(b);return hex.EncodeToString(s[:])}
func checkCandidate(data []byte,expected,transport,reference string,confirmed bool)(manifest,error){
 var m manifest
 expected=strings.ToLower(strings.TrimSpace(expected))
 if _,e:=hex.DecodeString(expected);e!=nil||len(expected)!=64{return m,fmt.Errorf("Wymagana dokładna SHA-256 od producenta (64 znaki hex)")}
 if !confirmed||strings.TrimSpace(reference)==""{return m,fmt.Errorf("Wymagane potwierdzenie dokumentacji Cudy dla %s i metody instalacji",model)}
 if transport!="web"&&transport!="tftp"{return m,fmt.Errorf("Wybierz udokumentowany transport: web lub tftp")}
 if len(data)<4096||len(data)>maxImage||(transport=="tftp"&&len(data)>maxTFTP){return m,fmt.Errorf("Nieprawidłowy rozmiar obrazu dla wybranego transportu")}
 if sum(data)!=expected{return m,fmt.Errorf("Niezgodna SHA-256; nie utworzono obrazu")}
 if why,ok:=knownNotTransition[expected];ok{return m,fmt.Errorf("To znany plik: %s. Nie jest potwierdzonym obrazem przejściowym",why)}
 for _,prefix:=range [][]byte{{0x7f,'E','L','F'},{'U','B','I','#'},{'P','K',3,4},{0x1f,0x8b}}{if bytes.HasPrefix(data,prefix){return m,fmt.Errorf("Plik ELF/UBI/ZIP/gzip nie jest prawidłowym wejściem BIN")}}
 if bytes.Equal(data[257:262],[]byte("ustar")){return m,fmt.Errorf("Wykryto archiwum tar, nie zaakceptowano jako obraz przejściowy")}
 same:=true;for _,b:=range data[1:]{if b!=data[0]{same=false;break}}
 if same{return m,fmt.Errorf("Jednorodny obraz lub pusty zrzut")}
 name:="vendor-intermediate.bin";if transport=="tftp"{name="recovery.bin"}
 m=manifest{model,transport,reference,name,len(data),expected,"NIE WERYFIKOWANO podpisu kryptograficznego; zgodność SHA-256 nie dowodzi autoryzacji","NIE TESTOWANO na P5","KANDYDAT — wymaga potwierdzenia pochodzenia i instrukcji producenta"}
 return m,nil
}
func prepare(input,expected,transport,reference,out string,confirmed bool)(string,error){
 input=strings.Trim(strings.TrimSpace(input),"\"")
 if !strings.EqualFold(filepath.Ext(input),".bin"){return "",fmt.Errorf("Wybierz rozpakowany BIN producenta")}
 f,e:=os.Open(input);if e!=nil{return "",e};defer f.Close()
 st,e:=f.Stat();if e!=nil{return "",e}
 if !st.Mode().IsRegular()||st.Size()<4096||st.Size()>maxImage{return "",fmt.Errorf("Nieprawidłowy plik")}
 data,e:=io.ReadAll(io.LimitReader(f,maxImage+1));if e!=nil{return "",e}
 if int64(len(data))!=st.Size(){return "",fmt.Errorf("Plik zmienił się podczas odczytu")}
 m,e:=checkCandidate(data,expected,transport,reference,confirmed);if e!=nil{return "",e}
 dir,e:=os.MkdirTemp(out,"P5-TRANSITION-CANDIDATE-");if e!=nil{return "",e}
 ok:=false;defer func(){if !ok{_ = os.RemoveAll(dir)}}()
 path:=filepath.Join(dir,m.File)
 if e=os.WriteFile(path,data,0600);e!=nil{return "",e}
 readback,e:=os.ReadFile(path);if e!=nil||!bytes.Equal(readback,data){return "",fmt.Errorf("Błąd weryfikacji kopii")}
 j,e:=json.MarshalIndent(m,"","  ");if e!=nil{return "",e}
 if e=os.WriteFile(filepath.Join(dir,"manifest.json"),append(j,'\n'),0600);e!=nil{return "",e}
 if e=os.WriteFile(filepath.Join(dir,"SHA256SUMS"),[]byte(m.SHA256+"  "+m.File+"\n"),0600);e!=nil{return "",e}
 ok=true
 return dir,nil
}
func ask(r *bufio.Reader,p string)string{fmt.Print(p);s,_:=r.ReadString('\n');return strings.TrimSpace(s)}
func run()error{
 fmt.Println("CUDY P5 TRANSITION PREPARER 1.0 — tylko kopia obrazu producenta")
 fmt.Println("Nie tworzy podpisu, nie modyfikuje firmware, nie uruchamia TFTP.")
 fmt.Println("Bez potwierdzonego obrazu przejściowego Cudy nie ma co przygotować.")
 r:=bufio.NewReader(os.Stdin)
 p:=ask(r,"Sciezka do BIN od Cudy: ");if p==""{return nil}
 hash:=ask(r,"SHA-256 podana przez producenta: ")
 mode:=ask(r,"Metoda okreslona przez producenta (web/tftp): ")
 ref:=ask(r,"Numer zgloszenia lub adres instrukcji producenta (bez danych dostepowych): ")
 yes:=ask(r,"Czy Cudy potwierdzilo ten obraz, P5 EU V1.0/R21, uklad NAND i metode? Wpisz TAK: ")=="TAK"
 dir,e:=prepare(p,hash,mode,ref,".",yes);if e!=nil{return e}
 fmt.Println("Zapisano niezmodyfikowany kandydat:",dir)
 fmt.Println("Sprawdz manifest i instrukcje Cudy. Podpis i instalacja pozostaja niepotwierdzone.")
 return nil
}
func main(){if e:=run();e!=nil{fmt.Println("STOP:",e);os.Exit(1)}}
