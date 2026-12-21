package main

import (
 "context"
 "errors"
 "net"
 "testing"
 "time"
)
func TestArmedWaitsForMatchingRRQ(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),4*time.Second);defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
 dst:=listener.LocalAddr().(*net.UDPAddr)
 client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
 result:=make(chan error,1)
 go func(){result<-serveWithPolicy(ctx,listener,loop,stockName,[]byte("fixture"),func(string,int){},false)}()
 // No unsolicited packet or session completion before a matching RRQ.
 _=client.SetReadDeadline(time.Now().Add(150*time.Millisecond))
 if n,_,e:=client.ReadFromUDP(make([]byte,516));e==nil||n!=0{t.Fatal("data before RRQ")}
 select{case e:=<-result:t.Fatal("stopped before RRQ",e);default:}
 if _,e=client.WriteToUDP(diagnosticRRQ(stockName),dst);e!=nil{t.Fatal(e)}
 _=client.SetReadDeadline(time.Now().Add(time.Second));b:=make([]byte,516)
 n,from,e:=client.ReadFromUDP(b);if e!=nil||n!=11||string(b[4:n])!="fixture"{t.Fatal(n,e)}
 if _,e=client.WriteToUDP([]byte{0,4,0,1},from);e!=nil{t.Fatal(e)}
 select{case e:=<-result:if e!=nil{t.Fatal(e)};case <-ctx.Done():t.Fatal("missing completion")}
}
func TestArmedCancelWithoutRRQ(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
 result:=make(chan error,1)
 go func(){result<-serveWithPolicy(ctx,listener,loop,stockName,[]byte("fixture"),func(string,int){},false)}()
 cancel()
 select{case e:=<-result:if !errors.Is(e,context.Canceled){t.Fatal(e)};case <-time.After(2*time.Second):t.Fatal("cancel failed")}
}
