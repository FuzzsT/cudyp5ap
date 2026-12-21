package main
import("testing";"net";"context";"bytes";"time";"encoding/binary")
func nic(index int,s string)interfaceInfo{ip,n,_:=net.ParseCIDR(s);n.IP=ip;return interfaceInfo{net.Interface{Index:index,Flags:net.FlagUp},[]net.Addr{n}}}
func TestSubnets(t *testing.T){
 a:=nic(10,"192.168.10.88/24");b:=nic(11,"192.168.10.2/24")
 if yes,e:=checkAddressOn([]interfaceInfo{a},10,net.ParseIP("192.168.10.88"));e!=nil||!yes{t.Fatal(yes,e)}
 if yes,e:=checkAddressOn([]interfaceInfo{a},10,net.ParseIP("192.168.1.88"));e!=nil||yes{t.Fatal(yes,e)}
 if _,e:=checkAddressOn([]interfaceInfo{a,b},10,net.ParseIP("192.168.10.88"));e==nil{t.Fatal("conflict")}
 if _,e:=checkAddressOn([]interfaceInfo{nic(10,"192.168.1.119/24")},10,net.ParseIP("192.168.1.88"));e==nil{t.Fatal("router IP")}
}
func TestRequest(t *testing.T){
 p:=net.ParseIP("192.168.1.119")
 if !stockRRQ(p,stockName)||stockRRQ(p,ramName)||stockRRQ(net.ParseIP("192.168.1.1"),stockName)||verifyStock(make([]byte,stockSize)){t.Fatal("stock gate")}
}
func TestFullTransfer(t *testing.T){
 ip:=net.IPv4(127,0,0,1);c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:ip});if e!=nil{t.Fatal(e)};defer c.Close()
 data:=make([]byte,stockSize);for i:=range data{data[i]=byte(i%251)}
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 done:=make(chan error,1)
 go func(){done<-transfer(ctx,ip,c.LocalAddr().(*net.UDPAddr),data,func(string,int){})}()
 c.SetReadDeadline(time.Now().Add(89*time.Second))
 var got []byte;b:=make([]byte,520)
 for i:=1;;i++{
 n,p,e:=c.ReadFromUDP(b);if e!=nil||n<4||b[1]!=3||int(binary.BigEndian.Uint16(b[2:4]))!=i{t.Fatal(i,e)}
 got=append(got,b[4:n]...);b[1]=4
 if _,e=c.WriteToUDP(b[:4],p);e!=nil{t.Fatal(e)}
 if n<516{break}
 }
 if e:=<-done;e!=nil||!bytes.Equal(got,data){t.Fatal("transfer",e)}
}
