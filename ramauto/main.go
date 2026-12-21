package main
import (
 "bufio"
 "context"
 "crypto/sha256"
 _ "embed"
 "fmt"
 "net/http"

 "net"
 "os"
 "unsafe"
 "os/signal"

 "strconv"
 "strings"
 "time"
)

//go:embed p5-ramtest-NOT-FOR-FLASH.elf
var elf []byte
const ramName="p5-ramtest-NOT-FOR-FLASH.elf"
const stockName="recovery.bin"
const maxTFTPImage=428652
func verified(b []byte)bool{return len(b)==maxTFTPImage && fmt.Sprintf("%x",sha256.Sum256(b))=="56ff7582a0c47807115b62d92aa84dcd170c19b470b1e93d2fbadd09e7e00523"}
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
func panel(ctx context.Context,ip net.IP){
 tr:=&http.Transport{DialContext:(&net.Dialer{LocalAddr:&net.TCPAddr{IP:ip}}).DialContext,DisableKeepAlives:true}
 client:=http.Client{Transport:tr,Timeout:2*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 for ctx.Err()==nil{
  req,_:=http.NewRequestWithContext(ctx,"GET","http://192.168.1.1/",nil)
  if r,e:=client.Do(req);e==nil{r.Body.Close();fmt.Println("\nHTTP",r.Status,"Otworz http://192.168.1.1/ i sprawdz rodzaj panelu. Sama odpowiedz nie potwierdza startu ELF.");return}
  select{case <-ctx.Done():return;case <-time.After(5*time.Second):}
 }
}
func eligible(ip net.IP,name string)bool{return ip.Equal(net.ParseIP("192.168.1.1"))&&name==ramName}
func listen(ctx context.Context,c *net.UDPConn)error{
 defer c.Close()
 go func(){<-ctx.Done();c.Close()}()
 buf:=make([]byte,2048)
 for{
  n,p,e:=c.ReadFromUDP(buf);if e!=nil{return e}
  name,ok:=parseRRQ(buf[:n]);if !ok{continue}
  fmt.Printf("TFTP %s prosi o %q\n",p.IP,name)
  if !eligible(p.IP,name){
   if name==stockName{fmt.Println("Fabryczne recovery.bin. ELF nie pasuje. Nie wysylam pliku.")}else{fmt.Println("Nieoczekiwany adres lub plik. Pomijam.")}
   continue
  }
  e=transfer(ctx,c.LocalAddr().(*net.UDPAddr).IP,p,elf,func(_ string,n int){fmt.Printf("\r%d / %d B",n,len(elf))})
  if e!=nil{return e}
  fmt.Println("\nACK TFTP. Rozruch zalezy od bootloadera.")
  return nil
 }
}
func run()error{
 if !verified(elf){return fmt.Errorf("SHA-256 ELF")}
 fmt.Println("P5 LAN Auto RC2 | bez UART | bez zapisu NAND | zamknij Tftpd")
 fmt.Println("Stock RESET nie uruchamia ELF. Tylko bootloader juz skonfigurowany do pobrania ELF moze go odebrac.")
 d,e:=ethernet();if e!=nil{return e}
 fmt.Println("Wybrano:",d.Name,d.HardwareAddr)
 if ask("Potwierdz bezposredni kabel LAN do P5. Wpisz P5: ")!="P5"{return fmt.Errorf("Anulowano")}
 now,e:=net.InterfaceByIndex(d.Index);if e!=nil||now.Name!=d.Name||now.HardwareAddr.String()!=d.HardwareAddr.String(){return fmt.Errorf("Karta zmieniona")}
 cleanup,e:=prepareIP(d.Index);if e!=nil{return e}
 defer func(){if err:=cleanup();err!=nil{fmt.Println("Sprawdz IP:",err)}}()
 parent,stop:=signal.NotifyContext(context.Background(),os.Interrupt);defer stop()
 ctx,cancel:=context.WithTimeout(parent,8*time.Minute);defer cancel()
 ip:=net.ParseIP("192.168.1.88")
 go panel(ctx,ip)
 c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:ip,Port:69})
 if e!=nil{fmt.Println("UDP 69 niedostepny. Zamknij Tftpd.",e)}else{
  fmt.Println("TFTP 192.168.1.88:69 gotowy. Czekam na zadanie routera.")
  go func(){if e:=listen(ctx,c);e!=nil&&ctx.Err()==nil{fmt.Println("TFTP:",e)}}()
 }
 fmt.Println("Test HTTP 192.168.1.1. Enter konczy sesje i usuwa dodany adres. Limit 8 minut.")
 end:=make(chan struct{});go func(){input.ReadString('\n');close(end)}()
 select{case <-end:case <-ctx.Done():}
 return nil
}
func main(){if e:=run();e!=nil{fmt.Println("STOP:",e);ask("Enter zamyka program.")}}
