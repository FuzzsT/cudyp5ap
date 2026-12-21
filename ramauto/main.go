package main
import (
 "bufio"
 "context"
 "crypto/sha256"
 _ "embed"
 "fmt"
 "hash/crc32"
 "io"
 "net"
 "os"
 "os/exec"
 "os/signal"
 "regexp"
 "strconv"
 "strings"
 "time"
)

//go:embed p5-ramtest-NOT-FOR-FLASH.elf
var elf []byte
const ramName="p5-ramtest-NOT-FOR-FLASH.elf"
const stockName="recovery.bin"
const maxTFTPImage=428652
func validPort(s string)bool{return regexp.MustCompile("^COM[1-9][0-9]{0,3}$").MatchString(s)}
func verified(b []byte)bool{return len(b)==maxTFTPImage && fmt.Sprintf("%x",sha256.Sum256(b))=="56ff7582a0c47807115b62d92aa84dcd170c19b470b1e93d2fbadd09e7e00523"}
var input=bufio.NewReader(os.Stdin)
func ask(q string)string{fmt.Print(q);s,_:=input.ReadString('\n');return strings.TrimSpace(s)}
func pick(items []string,label string)(int,error){
 if len(items)==0{return 0,fmt.Errorf("Brak %s. Podlacz przewod i sprawdz sterownik.",label)}
 if len(items)==1{fmt.Println(label,items[0]);return 0,nil}
 for i,s:=range items{fmt.Println(i+1,s)}
 n,e:=strconv.Atoi(ask("Wybierz numer "+label+": "));if e!=nil||n<1||n>len(items){return 0,fmt.Errorf("Anulowano")}
 return n-1,nil
}
func ethernet()(int,error){
 ps:=os.Getenv("SystemRoot")+"\\System32\\WindowsPowerShell\\v1.0\\powershell.exe"
 out,e:=exec.Command(ps,"-NoProfile","-NonInteractive","-Command","$ErrorActionPreference='Stop'; Get-NetAdapter -Physical | Where-Object { $_.Status -eq 'Up' -and $_.ifType -eq 6 } | ForEach-Object { $_.ifIndex }").Output()
 if e!=nil{return 0,fmt.Errorf("Get-NetAdapter: %w",e)}
 var labels []string;var ids []int
 for _,s:=range strings.Fields(string(out)){
  id,e:=strconv.Atoi(s);if e!=nil{return 0,e}
  dev,e:=net.InterfaceByIndex(id);if e!=nil{return 0,e}
  labels=append(labels,fmt.Sprintf("%s [%s]",dev.Name,dev.HardwareAddr));ids=append(ids,id)
 }
 i,e:=pick(labels,"Ethernet");if e!=nil{return 0,e};return ids[i],nil
}
var prompt=regexp.MustCompile("(?i)(?:^|[\\r\\n])(?:IPQ[0-9A-Za-z_-]*\\s*[#>]|=>|U-Boot\\s*[#>])[ \\t]*$")
func receive(ctx context.Context,p io.ReadWriter,wait time.Duration,interrupt bool)(string,error){
 var b strings.Builder;buf:=make([]byte,1024)
 for end:=time.Now().Add(wait);time.Now().Before(end);{
  if ctx.Err()!=nil{return "",ctx.Err()}
  n,e:=p.Read(buf);if e!=nil{return "",e};if n==0{continue}
  b.Write(buf[:n]);fmt.Print(string(buf[:n]))
  if b.Len()>256000{return "",fmt.Errorf("Limit UART")}
  s:=b.String()
  if prompt.MatchString(s){return s,nil}
  if interrupt&&strings.Contains(strings.ToLower(s),"hit any key to stop autoboot"){
   if _,e:=io.WriteString(p,"\r");e!=nil{return "",e};interrupt=false
  }
 }
 return "",fmt.Errorf("Brak promptu U-Boot. Sprawdz UART 115200, LAN i zapore")}
func match(s string,r string,want string)bool{
 m:=regexp.MustCompile(r).FindAllStringSubmatch(s,-1)
 return len(m)==1&&strings.EqualFold(m[0][1],want)
}
func countOK(s string)bool{return match(s,"(?i)Bytes transferred\\s*=\\s*([0-9]+)\\b",strconv.Itoa(len(elf)))}
func crcOK(s string)bool{return len(regexp.MustCompile("(?i)crc32\\s+for").FindAllString(s,-1))==1 && strings.Count(s,"==>")==1 && match(s,"(?i)CRC32\\s+for\\s+(?:0x)?44000000\\b[^\\r\\n]*?==>\\s*([0-9a-f]{8})\\b",fmt.Sprintf("%08x",crc32.ChecksumIEEE(elf)))}
var bootCommands=[]string{
	"setenv ethact eth1",
	"setenv ipaddr 192.168.1.1",
	"setenv serverip 192.168.1.88",
	"setenv netmask 255.255.255.0",
	"setenv autostart no",

	"tftpboot 0x44000000 192.168.1.88:"+ramName,
	"crc32 0x44000000 ${filesize}",
	"setenv autostart yes",
	"bootelf -s 0x44000000",
}
func run()error{
 if !verified(elf){return fmt.Errorf("SHA-256 ELF")}
 fmt.Printf("Cudy P5 EU V1.0 | RAM ONLY | %d B | CRC32 %08x\n",len(elf),crc32.ChecksumIEEE(elf))
 fmt.Println("Podlacz wlaczony P5 bezposrednio do LAN i UART 115200. Zamknij Tftpd i terminal.")
 id,e:=ethernet();if e!=nil{return e}
 ports,e:=listSerialPorts();if e!=nil{return e}
 i,e:=pick(ports,"UART");if e!=nil{return e}
 if ask("Potwierdz izolowany LAN, wlasciwy COM i rozruch RAM. Wpisz P5: ")!="P5"{return fmt.Errorf("Anulowano")}
 p,e:=openSerialPort(ports[i]);if e!=nil{return e};defer p.Close()
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt);defer cancel()
 fmt.Println("Teraz zrestartuj zasilanie P5 bez RESET. Czekam na autoboot...")
 if _,e=receive(ctx,p,100*time.Second,true);e!=nil{return e}
 fmt.Println("\nU-Boot gotowy. Czekam na LAN...")
 for j:=0;j<20;j++{if d,err:=net.InterfaceByIndex(id);err==nil&&d.Flags&net.FlagUp!=0{break};time.Sleep(time.Second)}
 cleanup,e:=prepareIP(id);if e!=nil{return e}
 defer func(){if err:=cleanup();err!=nil{fmt.Println("Sprawdz IP:",err)}}()
 ctx2,stop:=context.WithTimeout(ctx,8*time.Minute);defer stop()
 c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.ParseIP("192.168.1.88"),Port:69});if e!=nil{return e}
 done:=make(chan error,1)
 go func(){done<-serve(ctx2,c,net.ParseIP("192.168.1.1"),ramName,elf,func(msg string,n int){if msg!=""{fmt.Println(msg)}})}()
 for k,cmd:=range bootCommands{
  if ctx2.Err()!=nil{return ctx2.Err()}
  if n,err:=io.WriteString(p,cmd+"\r");err!=nil||n!=len(cmd)+1{return fmt.Errorf("Blad zapisu UART %v",err)}
  if k==8{break}
  s,err:=receive(ctx2,p,60*time.Second,false);if err!=nil{return err}
  if regexp.MustCompile("(?i)unknown command|error|failed|usage:|not defined").MatchString(s){return fmt.Errorf("U-Boot odrzucil %s",cmd)}
  if k==5{
   if !countOK(s){return fmt.Errorf("Nie potwierdzono rozmiaru TFTP")}
   select{case err:=<-done:if err!=nil{return err};case <-time.After(4*time.Second):return fmt.Errorf("Brak ACK")}
  }
  if k==6&&!crcOK(s){return fmt.Errorf("Nie potwierdzono CRC32")}
 }
 fmt.Println("\nWyslano bootelf. Otworz http://192.168.1.1/ . Adres tymczasowy do 8 minut. Ctrl+C konczy sesje.")
 <-ctx2.Done();return nil
}
func main(){if e:=run();e!=nil{fmt.Println("\nSTOP:",e);ask("Enter zamyka program.")}}
