package main

import (
 "context"
 "net"
 "testing"
 "time"
)
func TestPostAckMonitorNoResend(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),4*time.Second);defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
 dst:=listener.LocalAddr().(*net.UDPAddr)
 client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
 type result struct{peer net.IP;err error}
 acquired:=make(chan result,1)
 go func(){p,e:=receiveOne(ctx,listener,loop,stockName,[]byte("fixture"),func(string,int){},false);acquired<-result{p,e}}()
 if _,e=client.WriteToUDP(diagnosticRRQ(stockName),dst);e!=nil{t.Fatal(e)}
 _=client.SetReadDeadline(time.Now().Add(time.Second));b:=make([]byte,516)
 n,from,e:=client.ReadFromUDP(b);if e!=nil||n!=11||string(b[4:n])!="fixture"{t.Fatal(n,e)}
 if _,e=client.WriteToUDP([]byte{0,4,0,1},from);e!=nil{t.Fatal(e)}
 var actual net.IP
 select{case r:=<-acquired:if r.err!=nil||!r.peer.Equal(loop){t.Fatal(r)};actual=r.peer;case <-ctx.Done():t.Fatal("missing ACK")}
 type observed struct{stats postAckStats;err error}
 done:=make(chan observed,1)
 go func(){s,e:=observePostAck(ctx,listener,actual,600*time.Millisecond,0,func(string,int){});done<-observed{s,e}}()
 for _,name:=range []string{stockName,ramName,"another.bin"}{if _,e=client.WriteToUDP(diagnosticRRQ(name),dst);e!=nil{t.Fatal(e)}}
 _=client.SetReadDeadline(time.Now().Add(250*time.Millisecond))
 if n,_,e=client.ReadFromUDP(b);e==nil||n!=0{t.Fatal("post-ACK monitor must not transmit")}
 select{case r:=<-done:if r.err!=nil||r.stats.Stock!=1||r.stats.ELF!=1||r.stats.Other!=1{t.Fatal(r)};case <-ctx.Done():t.Fatal("monitor didn't complete")}
}
func TestPostAckEarlyAndForeignClient(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
 client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
 dst:=listener.LocalAddr().(*net.UDPAddr)
 if _,e=client.WriteToUDP(diagnosticRRQ(stockName),dst);e!=nil{t.Fatal(e)}
 s,e:=observePostAck(ctx,listener,loop,300*time.Millisecond,time.Second,func(string,int){})
 if e!=nil||s.Early!=1||s.Stock!=0{t.Fatal(s,e)}
 if _,e=client.WriteToUDP(diagnosticRRQ(stockName),dst);e!=nil{t.Fatal(e)}
 s,e=observePostAck(ctx,listener,net.ParseIP("127.0.0.2"),300*time.Millisecond,0,func(string,int){})
 if e!=nil||s.Early+s.Stock+s.ELF+s.Other!=0{t.Fatal(s,e)}
}
func TestPostAckCancellation(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background())
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.ParseIP("127.0.0.1")});if e!=nil{t.Fatal(e)};defer listener.Close()
 done:=make(chan error,1)
 go func(){_,e:=observePostAck(ctx,listener,net.ParseIP("127.0.0.1"),postAckWindow,postAckGrace,func(string,int){});done<-e}()
 cancel()
 select{case e:=<-done:if e!=context.Canceled{t.Fatal(e)};case <-time.After(time.Second):t.Fatal("monitor cancellation failed")}
}
