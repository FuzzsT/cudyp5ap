package main

import (
 "context"
 "errors"
 "net"
 "strings"
 "testing"
 "time"
)

func diagnosticRRQ(name string) []byte {
 return append(append([]byte{0,1},[]byte(name)...),[]byte{0,'o','c','t','e','t',0}...)
}

func TestDiagnosticSingleRRQ(t *testing.T) {
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
 defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
 client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
 dst:=listener.LocalAddr().(*net.UDPAddr)
 result:=make(chan error,1)
 messages:=make([]string,0,3)
 go func(){result<-observeRequests(ctx,listener,loop,func(s string,n int){messages=append(messages,s)})}()
 if _,e=client.WriteToUDP([]byte{0,1,0},dst);e!=nil{t.Fatal(e)}
 select{case e:=<-result:t.Fatal("malformed RRQ ended diagnostic",e);case <-time.After(100*time.Millisecond):}
 if _,e=client.WriteToUDP(diagnosticRRQ(stockName),dst);e!=nil{t.Fatal(e)}
 select{case e:=<-result:if e!=nil{t.Fatal(e)};case <-ctx.Done():t.Fatal("diagnostic failed to finish")}
 all:=strings.Join(messages,"\n")
 if !strings.Contains(all,"PASS")||!strings.Contains(all,"recovery.bin")||!strings.Contains(all,"0 B")||len(messages)!=3{t.Fatal(all)}
 _=client.SetReadDeadline(time.Now().Add(150*time.Millisecond))
 if n,_,e:=client.ReadFromUDP(make([]byte,516));e==nil||n!=0{t.Fatal("diagnostic transmitted a datagram",n)}
}

func TestDiagnosticRejectWrongPeer(t *testing.T) {
 ctx,cancel:=context.WithTimeout(context.Background(),350*time.Millisecond)
 defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
 client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
 result:=make(chan error,1)
 count:=0
 go func(){result<-observeRequests(ctx,listener,net.ParseIP("127.0.0.2"),func(string,int){count++})}()
 if _,e=client.WriteToUDP(diagnosticRRQ(stockName),listener.LocalAddr().(*net.UDPAddr));e!=nil{t.Fatal(e)}
 select{
 case e:=<-result:if !errors.Is(e,context.DeadlineExceeded)||count!=0{t.Fatal(e,count)}
 case <-time.After(3*time.Second):t.Fatal("no timeout")
 }
}

func TestDiagnosticDuration(t *testing.T) {
 if sessionDuration("1")!=90*time.Second||sessionDuration("2")!=8*time.Minute||sessionDuration("3")!=8*time.Minute{t.Fatal("incorrect session limits")}
}
