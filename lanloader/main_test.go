package main

import (
 "bytes"
 "context"
 "encoding/binary"
 "net"
 "os"
 "testing"
 "time"
)

func TestPeer(t *testing.T){
 for _,s:=range []string{"192.168.1.119","192.168.1.1","192.168.1.254"}{if _,e:=peerAddress(s);e!=nil{t.Error(s,e)}}
 for _,s:=range []string{"192.168.1.88","192.168.1.0","192.168.1.255","192.168.10.1","1.1.1.1","::1","localhost"}{if _,e:=peerAddress(s);e==nil{t.Error("accepted",s)}}
}
func TestWrongImage(t *testing.T){
 for _,mode:=range []string{"2","3"}{
  if _,_,e:=validatePayload([]byte("arbitrary"),mode);e==nil{t.Fatal("unverified accepted")}
 }
 if _,_,e:=validatePayload(make([]byte,ramSize),"3");e==nil{t.Fatal("fake ELF accepted")}
}
func transferRoundtrip(t *testing.T,data []byte,name string,wrong string){
 t.Helper()
 ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
 client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
 done:=make(chan error,1)
 go func(){done<-serve(ctx,listener,loop,name,data,func(string,int){})}()
 req:=func(n string)[]byte{return append(append([]byte{0,1},[]byte(n)...),[]byte{0,'o','c','t','e','t',0}...)}
 if _,e=client.WriteToUDP(req(wrong),listener.LocalAddr().(*net.UDPAddr));e!=nil{t.Fatal(e)}
 _=client.SetReadDeadline(time.Now().Add(150*time.Millisecond))
 if n,_,e:=client.ReadFromUDP(make([]byte,516));e==nil||n!=0{t.Fatal("wrong name got data")}
 if _,e=client.WriteToUDP(req(name),listener.LocalAddr().(*net.UDPAddr));e!=nil{t.Fatal(e)}
 got:=make([]byte,0,len(data));buf:=make([]byte,516)
 for id:=1;;id++{
  _=client.SetReadDeadline(time.Now().Add(5*time.Second))
  n,from,e:=client.ReadFromUDP(buf);if e!=nil{t.Fatal(e)}
  if n<4||buf[0]!=0||buf[1]!=3||binary.BigEndian.Uint16(buf[2:4])!=uint16(id){t.Fatal("bad DATA block",id,n)}
  got=append(got,buf[4:n]...)
  ack:=[]byte{0,4,0,0};binary.BigEndian.PutUint16(ack[2:],uint16(id))
  if _,e=client.WriteToUDP(ack,from);e!=nil{t.Fatal(e)}
  if n<516{break}
 }
 if !bytes.Equal(got,data){t.Fatal("transfer bytes differ")}
 select{case e:=<-done:if e!=nil{t.Fatal(e)};case <-ctx.Done():t.Fatal("server did not complete")}
}
func TestELFNameOnly(t *testing.T){transferRoundtrip(t,bytes.Repeat([]byte{0x42},1024),ramName,stockName)}
func TestStockRoundtrip(t *testing.T){transferRoundtrip(t,bytes.Repeat([]byte{0x43},1025),stockName,ramName)}
func TestPinnedStock(t *testing.T){
 path:=os.Getenv("P5_TEST_R21");if path==""{t.Skip("no real stock ZIP fixture")}
 data,name,e:=readPayload(path,"2");if e!=nil{t.Fatal(e)}
 if name!=stockName||len(data)!=stockSize{t.Fatal("stock mismatch")}
 transferRoundtrip(t,data,name,ramName)
}
func TestPinnedELF(t *testing.T){
 path:=os.Getenv("P5_TEST_ELF");if path==""{t.Skip("no pinned ELF fixture")}
 data,name,e:=readPayload(path,"3");if e!=nil{t.Fatal(e)}
 transferRoundtrip(t,data,name,stockName)
}
