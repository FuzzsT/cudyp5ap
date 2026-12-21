package main

import (
 "archive/zip"
 "bufio"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "log"
 "net"
 "net/netip"
 "os"
 "os/signal"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "time"
)

const stockName="recovery.bin"
const stockVendorName="P5-R21-2.4.27-20260303-183038-sysupgrade.bin"
const stockSHA="4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62"
const stockSize=22807419
const ramName="p5-ramtest-NOT-FOR-FLASH.elf"
const ramSHA="33ae4462747372d752131160b55a9c4ef18b713baf8ee2b2eb146ed737c9d480"
const ramSize=428652
const maxTFTPImage=65535*512-1
const addrPC="192.168.1.88"

func sessionDuration(mode string) time.Duration {
 if mode=="1"{return 90*time.Second}
 return 8*time.Minute
}

func digest(b []byte) string { s:=sha256.Sum256(b);return hex.EncodeToString(s[:]) }

func peerAddress(s string)(net.IP,error){
 ip,e:=netip.ParseAddr(strings.TrimSpace(s))
 if e!=nil||!ip.Is4(){return nil,errors.New("Wymagany adres IPv4 P5")}
 b:=ip.As4()
 if b[0]!=192||b[1]!=168||b[2]!=1||b[3]==0||b[3]==255||b[3]==88 {
  return nil,errors.New("P5 musi miec adres w 192.168.1.0/24 inny niz komputer .88")
 }
 return net.IPv4(b[0],b[1],b[2],b[3]),nil
}

func readPayload(path,mode string)([]byte,string,error){
 path=strings.Trim(strings.TrimSpace(path),"\"")
 if path==""{return nil,"",errors.New("Nie wybrano pliku")}
 if mode!="2"&&mode!="3"{return nil,"",errors.New("Nieprawidlowy tryb")}
 var data []byte
 var e error
 if strings.EqualFold(filepath.Ext(path),".zip"){
  if mode!="2"{return nil,"",errors.New("Wybierz rozpakowany ELF")}
  z,err:=zip.OpenReader(path);if err!=nil{return nil,"",err};defer z.Close()
  var candidate *zip.File
  for _,f:=range z.File {
   if filepath.Base(strings.ReplaceAll(f.Name,"\\","/"))==stockVendorName&&!f.FileInfo().IsDir(){
    if candidate!=nil{return nil,"",errors.New("Powielony BIN w ZIP")};candidate=f
   }
  }
  if candidate==nil||candidate.UncompressedSize64!=stockSize{return nil,"",errors.New("ZIP nie zawiera oczekiwanego fabrycznego R21")}
  rc,err:=candidate.Open();if err!=nil{return nil,"",err}
  data,e=io.ReadAll(io.LimitReader(rc,stockSize+1));rc.Close()
 } else {
  f,err:=os.Open(path);if err!=nil{return nil,"",err};defer f.Close()
  size:=int64(stockSize);if mode=="3"{size=ramSize}
  info,err:=f.Stat();if err!=nil{return nil,"",err};if !info.Mode().IsRegular()||info.Size()!=size{return nil,"",errors.New("Rozmiar lub typ wybranego pliku niezgodny")}
  data,e=io.ReadAll(io.LimitReader(f,size+1))
 }
 if e!=nil{return nil,"",e}
 return validatePayload(data,mode)
}
func validatePayload(data []byte,mode string)([]byte,string,error){
 switch mode {
 case "2":
  if len(data)!=stockSize||digest(data)!=stockSHA{return nil,"",errors.New("Niezgodny SHA-256 fabrycznego R21 2.4.27; nie wysylam")}
  return data,stockName,nil
 case "3":
  if len(data)!=ramSize||digest(data)!=ramSHA{return nil,"",errors.New("Niezgodny SHA-256 RAM-only ELF z RC3; nie wysylam")}
  return data,ramName,nil
 }
 return nil,"",errors.New("Nieprawidlowy tryb")
}
func ask(r *bufio.Reader,prompt string)string{
 fmt.Print(prompt)
 s,_:=r.ReadString('\n')
 return strings.TrimSpace(s)
}
func observeNetconsole(ctx context.Context,peer net.IP,l *log.Logger){
 c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.IPv4zero,Port:6666})
 if e!=nil{l.Printf("Monitor UDP 6666 niedostepny: %v",e);return}
 defer c.Close()
 l.Printf("Nasluch pasywny UDP 6666 dla %s (nie wysyla polecen)",peer)
 b:=make([]byte,2048)
 for ctx.Err()==nil{
  _=c.SetReadDeadline(time.Now().Add(400*time.Millisecond))
  n,from,e:=c.ReadFromUDP(b)
  if e!=nil{
   if ne,ok:=e.(net.Error);ok&&ne.Timeout(){continue}
   return
  }
  if !peerAllowed(peer,from.IP)||n==0{continue}
  // Deliberately do not send a reply or execute console commands.
  l.Printf("UDP 6666 od %s: %d B. Sama obecnosc pakietu nie potwierdza aktywnej konsoli.",from.IP,n)
 }
}
func run()error {
 fmt.Println("CUDY P5 LAN LOADER 2.3 | Windows | bez UART")
 fmt.Println("Panel Cudy w normalnym trybie: 192.168.10.1; TFTP: PC 192.168.1.88, P5 192.168.1.119")
 fmt.Println("1. Test LAN (1 poprawne RRQ, do 90 s, bez wysylania)")
 fmt.Println("2. TFTP recovery.bin - wybrany oryginalny R21 2.4.27")
 fmt.Println("3. TFTP wybranego RAM-only ELF (TYLKO gdy bootloader sam prosi o oryginalna nazwe ELF)")
 fmt.Println("4. Analiza lokalnych logow (bez sieci)")
 fmt.Println("5. Sprawdz obraz BIN/ELF/UBI/ITB (tylko odczyt)")
 fmt.Println("6. TFTP wlasnego recovery BIN — tylko obraz przeznaczony dla P5; bez zmiany bajtow")
 fmt.Println("7. Sprawdz panel WWW (bez TFTP i flashowania)")
 fmt.Println("0. Wyjscie")
 r:=bufio.NewReader(os.Stdin)
 mode:=ask(r,"Wybierz: ")
 if mode=="0"||mode==""{return nil}
 if mode=="4"{return runLogReport(nil)}
 if mode=="5"{return runInspectImage([]string{ask(r,"Sciezka do obrazu: ")})}
 if mode!="1"&&mode!="2"&&mode!="3"&&mode!="6"&&mode!="7"{return errors.New("Nieznany tryb")}
 fmt.Println("Odlacz P5 od innych sieci, polacz PC z LAN, zamknij Tftpd32/64.")
 if ask(r,"Czy to Twoj P5 i izolowany kabel LAN? Wpisz TAK: ")!="TAK"{return nil}
 if mode=="7"{return runPanelCLI(r)}
 target:=ask(r,"Adres P5 z logu TFTP (Enter = 192.168.1.119): ")
 if target==""{target="192.168.1.119"}
 peer,e:=peerAddress(target);if e!=nil{return e}
 var data []byte
 var name string
 if mode=="3"{
  fmt.Println("Fabryczne RESET/TFTP prosi o recovery.bin. Ten tryb NIE wysle pod ta nazwa ELF.")
  fmt.Println("ELF jest RAM-only; odebranie pliku nie uruchamia automatycznie bootelf.")
  if ask(r,"Czy masz bootloader skonfigurowany do zadania dokladnej nazwy ELF? Wpisz TAK: ")!="TAK"{return nil}
 }
 if mode!="1"{
  path:=""
  if len(os.Args)>1{path=os.Args[1];fmt.Println("Wybrano:",path)}else{
   if mode=="2"{path=ask(r,"Sciezka do oryginalnego BIN lub ZIP R21 (mozna przeciagnac na konsole): ")}else if mode=="6"{path=ask(r,"Sciezka do wlasnego recovery BIN: ")}else{
    path=ask(r,"Sciezka do ELF (Enter = RAM-ONLY/p5-ramtest-NOT-FOR-FLASH.elf): ")
    if path==""{path=filepath.Join("RAM-ONLY",ramName)}
   }
  }
  if mode=="6"{data,name,e=readManualRecovery(path)}else{data,name,e=readPayload(path,mode)};if e!=nil{return e}
  fmt.Printf("SHA-256 pliku: %s\nNazwa TFTP: %s | %d B\n",digest(data),name,len(data))
  if mode=="6"&&payloadInfo(data).Route=="r21-candidate"{
   expected:=ask(r,"SHA-256 nowego obrazu R21 z niezależnego źródła dostawcy: ")
   if expected==""{return errors.New("Brak niezależnego SHA-256")}
   if e=checkExpectedSHA(expected,digest(data));e!=nil{return e}
  }
  if mode=="6"&&ask(r,"Nie zweryfikowano podpisu ani zgodnosci z NAND. Tylko jesli masz obraz recovery przeznaczony dla tego P5; ryzyko uszkodzenia. Wpisz TAK: ")!="TAK"{return nil}
  if mode=="2"&&ask(r,"Stock recovery moze zresetowac ustawienia P5. Wpisz TAK, aby udostepnic oryginalny obraz: ")!="TAK"{return nil}
 }
 autoPanel:=false
 if mode!="1"{autoPanel=ask(r,"Po monitorowaniu sprawdzic panel WWW? [TAK/NIE]: ")=="TAK"}
 nics,e:=interfaces();if e!=nil{return e}
 if len(nics)==0{return errors.New("Brak aktywnych kart sieciowych")}
 for _,n:=range nics{fmt.Printf("[%d] %s | %s\n",n.Index,n.Name,n.Addresses)}
 index,e:=strconv.Atoi(ask(r,"Numer fizycznej karty ETHERNET do P5: "));if e!=nil{return errors.New("Nieprawidlowy numer")}
 f,e:=os.CreateTemp(".","P5-LAN-*.log");if e!=nil{return e};defer f.Close()
 l:=log.New(io.MultiWriter(os.Stdout,f),"",log.LstdFlags)
 l.Printf("Log: %s; P5: %s; tryb: %s",f.Name(),peer,mode)
 cleanup,e:=prepareIP(index);if e!=nil{return e}
 defer func(){if e:=cleanup();e!=nil{l.Printf("Sprawdz ustawienia karty: %v",e)}else{l.Print("Przywrocono ustawienia dodane przez program.")}}()
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt);defer stop()
 session,cancel:=context.WithTimeout(ctx,sessionDuration(mode));defer cancel()
 var wg sync.WaitGroup
 wg.Add(1)
 go func(){defer wg.Done();observeNetconsole(ctx,peer,l)}()
 defer func(){stop();wg.Wait()}()
 c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.ParseIP(addrPC),Port:69});if e!=nil{return fmt.Errorf("UDP 69: %w; zakoncz inne TFTP lub zezwol programowi w zaporze",e)}
 defer c.Close()
 l.Printf("GOTOWE %s:69. Oczekuje na P5 %s.",addrPC,peer)
 if mode=="3"{l.Print("CZEKAM na oryginalna nazwe ELF. Fabryczne recovery.bin jest ignorowane, sesja nadal czeka.")
 }else{l.Print("Wylacz zasilanie P5, przytrzymaj RESET i wlacz zasilanie. Trzymaj do wykrycia RRQ (test) lub rozpoczecia transferu (stock); 10 s to tylko orientacyjny czas.")}
 if mode=="1"{l.Print("TEST: zero wyslanych bajtow.")}else{l.Printf("Uzbrojono TFTP; plik %s zostanie wyslany dopiero po zgodnym RRQ.",name)}
 progress:=-5
 events:=func(msg string,done int){
  if msg!=""{l.Print(msg)}
  if done>=0&&len(data)>0{
   pct:=int(int64(done)*100/int64(len(data)))
   if pct>=progress+5||pct==100{l.Printf("TFTP: %d%% (%d/%d B)",pct,done,len(data));progress=pct}
  }
 }
 if mode=="1"{
  e=observeRequests(session,c,peer,events)
  if errors.Is(e,context.DeadlineExceeded){l.Print("TEST LAN: BRAK RRQ w czasie 90 s; firmware nie wyslano.")}else if errors.Is(e,context.Canceled){l.Print("TEST LAN: anulowano; firmware nie wyslano.")}
 }else{
  var actualPeer net.IP
  actualPeer,e=receiveOne(session,c,peer,name,data,events,false)
  if e==nil{
   cancel()
   l.Print("Koncowy ACK: transfer zakonczony. Akceptacja obrazu/boot ELF NIE zostaly potwierdzone.")
   l.Print("Nie odlaczaj zasilania routera. Sprawdz jego kontrolki i panel.")
   l.Print("MONITOR PO ACK: 120 s, bez ponownego transferu, Ctrl+C konczy obserwacje.")
   stats,monitorErr:=observePostAck(ctx,c,actualPeer,postAckWindow,postAckGrace,events)
   l.Print(postAckSummary(stats,monitorErr))
   if autoPanel&&monitorErr==nil&&ctx.Err()==nil{_ = c.Close();p:=runPanelCheck(ctx,index,events);l.Print(panelSummary(p,ctx.Err()!=nil))}
  }
 }
 if e!=nil&&session.Err()==nil{l.Printf("STOP: %v",e);return e}
 if e!=nil{l.Printf("Sesja zakonczona: %v",e)}
 return nil
}
func main(){var e error;if len(os.Args)>1&&os.Args[1]=="--gui"{e=runGUI()}else if len(os.Args)>1&&os.Args[1]=="--logs"{e=runLogReport(os.Args[2:])}else if len(os.Args)>1&&os.Args[1]=="--prepare-stock"{if len(os.Args)!=4{e=fmt.Errorf("Użycie: --prepare-stock R21.zip recovery.bin")}else{e=exportStock(os.Args[2],os.Args[3])}}else if len(os.Args)>1&&os.Args[1]=="--inspect"{e=runInspectImage(os.Args[2:])}else{e=run()};if e!=nil{fmt.Println("STOP:",e);os.Exit(1)}}

