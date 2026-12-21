package main
import (
 "bufio"
 "context"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "hash/crc32"
 "io"
 "log"
 "net"
 "net/http"
 "os"
 "os/signal"
 "strconv"
 "strings"
 "sync"
 "time"
 "unsafe"
)
const stockName="recovery.bin"
const ramName="p5-ramtest-NOT-FOR-FLASH.elf"
const stockSize=22807419
const maxTFTPImage=33553919
const stockSHA="4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62"
var input=bufio.NewReader(os.Stdin)
func ask(q string)string{fmt.Print(q);s,_:=input.ReadString('\n');return strings.TrimSpace(s)}
func candidates(all []net.Interface)(active,other []net.Interface){
 for _,d:=range all{
  if d.Flags&net.FlagLoopback!=0{continue}
  if d.Flags&net.FlagUp!=0{active=append(active,d)}else{other=append(other,d)}
 }
 return
}
func wired(id int)bool{
 var row [512]uint32
 row[128]=uint32(id)
 rc,_,_:=dll.NewProc("GetIfEntry").Call(uintptr(unsafe.Pointer(&row[0])))
 return rc==0&&row[129]==6
}
func ethernet()(net.Interface,error){
 for {
  all,e:=net.Interfaces();if e!=nil{return net.Interface{},e}
  up,down:=candidates(all)
  def:=-1;count:=0
  for i,d:=range up{
   tag:="inny";if wired(d.Index){tag="Ethernet";count++;def=i}
   fmt.Printf("%d. %s | %s | MAC %s | index %d\n",i+1,d.Name,tag,d.HardwareAddr,d.Index)
  }
  for _,d:=range down{fmt.Println("Nieaktywna:",d.Name)}
  if count==1{fmt.Println("Enter = proponowana karta:",up[def].Name)}
  s:=ask("Numer karty LAN / R odswiez / Q wyjdz: ")
  if strings.EqualFold(s,"Q")||s==""&&count!=1{return net.Interface{},fmt.Errorf("Anulowano")}
  if strings.EqualFold(s,"R"){continue}
  if s==""{return up[def],nil}
  n,e:=strconv.Atoi(s);if e==nil&&n>0&&n<=len(up){return up[n-1],nil}
  fmt.Println("Wybierz aktywna karte lub wcisnij R.")
 }
}

func verifyStock(b []byte)bool{return len(b)==stockSize&&fmt.Sprintf("%x",sha256.Sum256(b))==stockSHA}
func readStock(path string)([]byte,error){
 f,e:=os.Open(strings.Trim(path,"\""));if e!=nil{return nil,e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,stockSize+1));if e!=nil{return nil,e}
 if !verifyStock(b){return nil,fmt.Errorf("Niezgodny rozmiar lub SHA-256. Wymagany oryginalny P5 R21 2.4.27")}
 return b,nil
}
type target struct{ip,source string}
var targets=[]target{
 {"192.168.1.1","192.168.1.88"},
 {"192.168.1.119","192.168.1.88"},
 {"192.168.10.1","192.168.10.88"},
}
func arp(source,dest string)string{
 var mac [8]byte;size:=uint32(len(mac))
 src:=binary.LittleEndian.Uint32(net.ParseIP(source).To4());dst:=binary.LittleEndian.Uint32(net.ParseIP(dest).To4())
 r,_,_:=dll.NewProc("SendARP").Call(uintptr(dst),uintptr(src),uintptr(unsafe.Pointer(&mac[0])),uintptr(unsafe.Pointer(&size)))
 if r!=0||size!=6{return "-"}
 return net.HardwareAddr(mac[:size]).String()
}
func check(ctx context.Context,t target)string{
 dial:= &net.Dialer{Timeout:1200*time.Millisecond, LocalAddr:&net.TCPAddr{IP:net.ParseIP(t.source)}}
 tr:=&http.Transport{DialContext:dial.DialContext,DisableKeepAlives:true}
 defer tr.CloseIdleConnections()
 c:=http.Client{Transport:tr,Timeout:2*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 httpStatus:="-"
 req,e:=http.NewRequestWithContext(ctx,"GET","http://"+t.ip+"/",nil)
 if e==nil{if r,e:=c.Do(req);e==nil{httpStatus=r.Status;r.Body.Close()}}
 https:="-"
 if p,e:=dial.DialContext(ctx,"tcp4",net.JoinHostPort(t.ip,"443"));e==nil{https="TCP OK";p.Close()}
 return fmt.Sprintf("%s (z %s) | ARP %s | HTTP %s | HTTPS %s",t.ip,t.source,arp(t.source,t.ip),httpStatus,https)
}
func monitor(ctx context.Context,d net.Interface,ready map[string]bool){
 start:=time.Now();old:=""
 for ctx.Err()==nil{
  if now,e:=net.InterfaceByIndex(d.Index);e==nil{
   a,e:=now.Addrs();if e==nil{
    s:=fmt.Sprint(a);if s!=old{log.Println("Adresy wybranej karty:",s);old=s}
   }
   if now.Flags&net.FlagUp==0{log.Println("Karta bez polaczenia. Oczekuje na restart P5.")}
  }
  var wg sync.WaitGroup
  for _,t:=range targets{if !ready[t.source]{continue};wg.Add(1);go func(t target){defer wg.Done();exists,e:=checkAddress(d.Index,net.ParseIP(t.source));if e!=nil||!exists{log.Printf("%s: brak bezpiecznej trasy/IP: %v",t.ip,e);return};log.Println(check(ctx,t))}(t)}
  wg.Wait()
  log.Printf("Czas monitorowania %s | HTTP 200/302/401 oznacza odpowiedz panelu; TCP 443 tylko otwarty port.",time.Since(start).Round(time.Second))
  select{case <-ctx.Done():return;case <-time.After(5*time.Second):}
 }
}
func stockRRQ(ip net.IP,name string)bool{return name==stockName&&ip.Equal(net.ParseIP("192.168.1.119"))}
func tftpSession(ctx context.Context,c *net.UDPConn,data []byte){
 defer c.Close()
 go func(){<-ctx.Done();c.Close()}()
 buf:=make([]byte,2048)
 sent:=false
 for ctx.Err()==nil{
  n,p,e:=c.ReadFromUDP(buf);if e!=nil{if ctx.Err()==nil{log.Println("TFTP:",e)};return}
  name,ok:=parseRRQ(buf[:n]);if !ok{continue}
  log.Printf("RRQ %s %q",p.IP,name)
  if sent||len(data)==0||!stockRRQ(p.IP,name){log.Println("Tylko obserwacja RRQ, nie wysylam pliku.");continue}
  sent=true
  start:=time.Now()
  log.Printf("STOCK: %d B SHA256 %s CRC32 %08x",len(data),stockSHA,crc32.ChecksumIEEE(data))
  e=transfer(ctx,net.ParseIP("192.168.1.88"),p,data,func(_ string,n int){if n==len(data)||n%(1024*1024)==0{log.Printf("ACK %d/%d",n,len(data))}})
  if e!=nil{log.Println("TRANSFER NIEUKONCZONY:",e);continue}
  log.Printf("KONCOWY ACK: %d B w %s. Zapis NAND i uruchomienie niepotwierdzone. Nie odlaczaj zasilania.",len(data),time.Since(start))
  log.Println("Monitoruje panel oraz ewentualne kolejne RRQ. Automatyczna ponowna wysylka jest wylaczona.")
 }
}
func run()error{
 log.SetFlags(log.Ltime)
 f,e:=os.OpenFile("P5-Post-Recovery-"+time.Now().Format("20060102-150405")+".log",os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600)
 if e==nil{defer f.Close();log.SetOutput(io.MultiWriter(os.Stdout,f));defer log.SetOutput(os.Stdout)}else{log.Println("Nie utworzono logu:",e)}
 log.Println("P5 Post-Recovery Diagnostic | Bez UART")
 log.Println("1. Monitor HTTP/ARP/TFTP bez wysylania firmware (domyslnie)")
 log.Println("2. Przywroc oryginalny stock R21 2.4.27 przez TFTP i monitoruj rozruch")
 mode:=ask("Tryb [1/2]: ")
 if mode!=""&&mode!="1"&&mode!="2"{return fmt.Errorf("Anulowano")}
 var stock []byte
 if mode=="2"{
  stock,e=readStock(ask("Sciezka do oryginalnego BIN: "));if e!=nil{return e}
  if ask("Przywrocenie stock moze usunac ustawienia. Wpisz STOCK aby potwierdzic: ")!="STOCK"{return fmt.Errorf("Anulowano")}
 }
 d,e:=ethernet();if e!=nil{return e}
 if ask("Potwierdz izolowany kabel LAN do P5. Wpisz P5: ")!="P5"{return fmt.Errorf("Anulowano")}
 now,e:=net.InterfaceByIndex(d.Index);if e!=nil||now.Name!=d.Name||now.HardwareAddr.String()!=d.HardwareAddr.String(){return fmt.Errorf("Karta zmieniona")}
 ready:=map[string]bool{}
 for _,s:=range []string{"192.168.1.88","192.168.10.88"}{
  ip:=net.ParseIP(s);exists,e:=checkAddress(d.Index,ip)
  if e!=nil{log.Println(s,"POMINIETO:",e);continue}
  if !exists{
   cleanup,e:=addAddress(d.Index,ip);if e!=nil{log.Println(s,"POMINIETO:",e);continue}
   defer func(){if e:=cleanup();e!=nil{log.Println("Sprawdz tymczasowe IP:",e)}}()
  }
  ready[s]=true;log.Println("IP gotowe",s)
 }
 if !ready["192.168.1.88"]&&!ready["192.168.10.88"]{return fmt.Errorf("Brak gotowego adresu")}
 if mode=="2"&&!ready["192.168.1.88"]{return fmt.Errorf("Brak adresu TFTP")}
 parent,stop:=signal.NotifyContext(context.Background(),os.Interrupt);defer stop()
 ctx,cancel:=context.WithTimeout(parent,8*time.Minute);defer cancel()
 var wg sync.WaitGroup
 if ready["192.168.1.88"]{
  c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.ParseIP("192.168.1.88"),Port:69})
  if e!=nil{if mode=="2"{return e};log.Println("UDP 69 zajety. Mozesz uzywac zewnetrznego Tftpd; monitor HTTP/ARP dziala.",e)}else{
   log.Println("UDP 69 GOTOWE")
   wg.Add(1);go func(){defer wg.Done();tftpSession(ctx,c,stock)}()
  }
 }
 wg.Add(1);go func(){defer wg.Done();monitor(ctx,d,ready)}()
 log.Println("Limit 8 minut. Enter konczy monitoring. Podczas przywracania stock nie odlaczaj zasilania.")
 end:=make(chan struct{});go func(){_,_=input.ReadString('\n');close(end)}()
 select{case <-ctx.Done():case <-end:}
 cancel();wg.Wait()
 return nil
}
func main(){if e:=run();e!=nil{fmt.Println("STOP:",e);ask("Enter zamyka program.")}}
