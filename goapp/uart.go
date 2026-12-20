package main
import(
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)
const uartLogLimit=64<<10
var comPattern=regexp.MustCompile("^COM[1-9][0-9]{0,3}$")
func validPort(s string)bool{return comPattern.MatchString(s)}
type uartState struct{ Port string; Connected bool; Log,Error string; Next int }
type uartManager struct{
	mu sync.Mutex
	port io.ReadWriteCloser
	name,log,err,audit,bootSHA string
	next int
	auditOn bool
}
func tailString(a,b string,limit int)string{
	s:=a+b
	if len(s)>limit{s=s[len(s)-limit:]}
	return s
}
func(u *uartManager)snapshot()uartState{
	u.mu.Lock();defer u.mu.Unlock()
	return uartState{u.name,u.port!=nil,u.log,u.err,u.next}
}
func(u *uartManager)resetLocked(){u.next=0;u.auditOn=false;u.audit="";u.bootSHA=""}
func(u *uartManager)reset(){u.mu.Lock();defer u.mu.Unlock();u.resetLocked()}
func(u *uartManager)connect(name string)error{
	u.mu.Lock();defer u.mu.Unlock()
	if u.port!=nil{return errors.New("Najpierw rozłącz UART")}
	p,e:=openSerialPort(name);if e!=nil{return e}
	u.port=p;u.name=name;u.err="";u.log="";u.resetLocked()
	go u.readLoop(p)
	return nil
}
func(u *uartManager)readLoop(p io.ReadWriteCloser){
	buf:=make([]byte,4096)
	for{
		n,e:=p.Read(buf)
		u.mu.Lock()
		if u.port!=p{u.mu.Unlock();return}
		if n>0{
			s:=string(buf[:n]);u.log=tailString(u.log,s,uartLogLimit)
			if u.auditOn{u.audit=tailString(u.audit,s,uartLogLimit)}
		}
		if e!=nil{u.err=e.Error();u.port=nil;u.resetLocked();u.mu.Unlock();_ = p.Close();return}
		u.mu.Unlock()
		if n==0{time.Sleep(10*time.Millisecond)}
	}
}
func(u *uartManager)disconnect(){
	u.mu.Lock();p:=u.port;u.port=nil;u.resetLocked();u.mu.Unlock()
	if p!=nil{_ = p.Close()}
}
func(u *uartManager)writeLocked(s string)error{
	if u.port==nil{return errors.New("Połącz port COM")}
	n,e:=u.port.Write([]byte(s));if e!=nil{return e}
	if n!=len(s){return io.ErrShortWrite};return nil
}
func(u *uartManager)manual(s string,enter bool)error{
	if len(s)>512||strings.ContainsAny(s,"\r\n\x00"){return errors.New("Wyślij pojedyncze polecenie (bez nowych linii)")}
	u.mu.Lock();defer u.mu.Unlock()
	u.resetLocked()
	if enter{s+="\r"}
	if s==""{return errors.New("Puste polecenie")}
	return u.writeLocked(s)
}
var bootCommands=[]string{
	"setenv ethact eth1",
	"setenv ipaddr 192.168.1.1",
	"setenv serverip 192.168.1.88",
	"setenv netmask 255.255.255.0",
	"setenv autostart no",
	"ping 192.168.1.88",
	"tftpboot 0x44000000 192.168.1.88:"+ramName,
	"crc32 0x44000000 ${filesize}",
	"setenv autostart yes",
	"bootelf -s 0x44000000",
}
type ramPlan struct{SHA,CRC string;Size int; Commands []string;Ready,Transferred bool}
func(a *app)ramPlanLocked()(ramPlan,error){
	i:=a.current
	if !tftpEligible(i)||i.info.Kind!="ram" {return ramPlan{},errors.New("Wybierz zweryfikowany ELF Web Recovery")}
	return ramPlan{SHA:i.info.SHA,CRC:i.info.CRC,Size:i.info.Size,Commands:bootCommands,Ready:a.state.Running&&a.state.TFTPMode=="ram"&&a.state.TFTPReady,Transferred:a.state.Running&&a.state.TFTPMode=="ram"&&a.state.TransferComplete},nil
}
var byteCountRE=regexp.MustCompile("(?im)Bytes transferred\\s*=\\s*([0-9]+)\\b")
var crcRE=regexp.MustCompile("(?im)CRC32\\s+for\\s+(?:0x)?44000000\\b[^\\r\\n]*?==>\\s*([0-9a-f]{8})\\b")
func countMatches(log string,size int)bool{
	ms:=byteCountRE.FindAllStringSubmatch(log,-1)
	if len(ms)==0{return false};v,e:=strconv.Atoi(ms[len(ms)-1][1]);return e==nil&&v==size
}
func crcMatches(log,expected string)bool{
	ms:=crcRE.FindAllStringSubmatch(log,-1)
	return len(ms)>0&&strings.EqualFold(ms[len(ms)-1][1],expected)
}
func(u *uartManager)step(p ramPlan,index int,sha string,confirmed bool)error{
	u.mu.Lock();defer u.mu.Unlock()
	if !confirmed||sha!=p.SHA||index<0||index>=len(bootCommands)||index!=u.next{return errors.New("Potwierdź gotowy prompt U-Boot oraz aktualny krok")}
	if u.port==nil{return errors.New("Połącz UART")}
	if index==0 {u.bootSHA=sha}else if u.bootSHA!=sha{return errors.New("ELF zmienił się — zresetuj kreator")}
	if index<=6&&!p.Ready{return errors.New("Najpierw uruchom TFTP RAM i poczekaj na GOTOWE")}
	if index==6{u.audit="";u.auditOn=true}
	if index>=7&&(!p.Transferred||!countMatches(u.audit,p.Size)){return fmt.Errorf("Oczekuję końcowego ACK i raportu UART Bytes transferred = %d",p.Size)}
	if index>=8&&!crcMatches(u.audit,p.CRC){return fmt.Errorf("Oczekuję CRC32 %s z adresu 0x44000000; nie uruchamiam ELF",p.CRC)}
	if e:=u.writeLocked(bootCommands[index]+"\r");e!=nil{return e}
	u.next++
	return nil
}
