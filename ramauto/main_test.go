package main
import("testing";"net";"context";"bytes";"time";"encoding/binary")
func TestLAN(t *testing.T){
 up,off:=candidates([]net.Interface{{Name:"USB LAN",Flags:net.FlagUp},{Flags:net.FlagLoopback|net.FlagUp},{Name:"down"}})
 if len(up)!=1||len(off)!=1||up[0].Name!="USB LAN"{t.Fatal("adapter")}
 all,e:=net.Interfaces();if e!=nil{t.Fatal(e)}
 for _,d:=range all{t.Log(d.Index,wired(d.Index))}
 ip:=net.ParseIP("192.168.1.1")
 if !verified(elf)||verified(elf[1:])||eligible(ip,stockName)||eligible(net.ParseIP("192.168.1.119"),ramName)||!eligible(ip,ramName){t.Fatal("filter")}
}
func TestTransfer(t *testing.T){
 ip:=net.IPv4(127,0,0,1)
 c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:ip});if e!=nil{t.Fatal(e)};defer c.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 done:=make(chan error,1)
 go func(){done<-transfer(ctx,ip,c.LocalAddr().(*net.UDPAddr),elf,func(string,int){})}()
 c.SetReadDeadline(time.Now().Add(14*time.Second))
 var got []byte
 b:=make([]byte,520)
 for i:=1;;i++{
 n,p,e:=c.ReadFromUDP(b);if e!=nil||n<4||b[1]!=3||int(binary.BigEndian.Uint16(b[2:4]))!=i{t.Fatal(i,e)}
 got=append(got,b[4:n]...);b[1]=4
 if _,e=c.WriteToUDP(b[:4],p);e!=nil{t.Fatal(e)}
 if n<516{break}
 }
 if e:=<-done;e!=nil||!bytes.Equal(got,elf){t.Fatal("transfer",e)}
}
