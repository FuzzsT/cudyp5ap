package main

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"
	"strings"
)
func TestLocalRecoveryConsent(t *testing.T){
	raw:=bytes.Repeat([]byte{0x71},1<<20)
	i,e:=makeImage(raw,nil);if e!=nil||!i.info.LocalOEM||i.info.Trusted{t.Fatal(i,e)}
	for _,c:=range []struct{mode,sha string;ack bool}{{"stock",i.info.SHA,true},{"stock-local",i.info.SHA,false},{"stock-local","wrong",true},{"ram",i.info.SHA,true}}{
		if _,e:=selectTransfer(i,c.mode,c.sha,c.ack);e==nil{t.Fatal("unapproved transfer accepted",c)}
	}
	x,e:=selectTransfer(i,"stock-local",i.info.SHA,true)
	if e!=nil||x.Diagnostic||x.Name!=stockName||!bytes.Equal(x.Data,raw)||i.info.Trusted{t.Fatal("approved local BIN not preserved",e)}
	transferTest(t,x.Data,false)
	luci,e:=makeImage(fixtureTar(t,"cudy_p5"),nil)
	if e!=nil||luci.info.LocalOEM{t.Fatal("sysupgrade qualified",e)}
	if _,e=selectTransfer(luci,"stock-local",luci.info.SHA,true);e==nil{t.Fatal("sysupgrade local override")}
	for _,magic:=range [][]byte{{0x7f,'E','L','F'},{'U','B','I','#'},{'h','s','q','s'},{0xd0,0x0d,0xfe,0xed}}{
		b:=make([]byte,1<<20);copy(b,magic);i,e:=makeImage(b,nil);if e!=nil||i.info.LocalOEM{t.Fatal("incompatible image qualified",magic,e)}
	}
	b:=make([]byte,1<<20);copy(b,[]byte{0xd0,0x0d,0xfe,0xed,0,0,0,40});i,e=makeImage(b,nil);if e!=nil||!i.info.LocalOEM{t.Fatal("well-formed unknown FIT should require local consent",e)}
	d,e:=selectTransfer(nil,"diagnostic","",false);if e!=nil||!d.Diagnostic||len(d.Data)!=0{t.Fatal(d,e)}
}
func TestDiagnosticRRQ(t *testing.T){
	ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
	loop:=net.ParseIP("127.0.0.1")
	s,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer s.Close()
	c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer c.Close()
	events:=make(chan string,2);done:=make(chan error,1)
	go func(){done<-observeRequests(ctx,s,func(msg string,_ int){events<-msg})}()
	if _,e=c.WriteToUDP(packet(1,"custom-request.bin"),s.LocalAddr().(*net.UDPAddr));e!=nil{t.Fatal(e)}
	select{case msg:=<-events:if !strings.Contains(msg,"custom-request.bin")||!strings.Contains(msg,"NIE wysłano"){t.Fatal(msg)};case <-ctx.Done():t.Fatal("RRQ not detected")}
	c.SetReadDeadline(time.Now().Add(150*time.Millisecond))
	if n,_,e:=c.ReadFromUDP(make([]byte,516));e==nil||n!=0{t.Fatal("diagnostic emitted data",n,e)}
	cancel();select{case <-done:case <-time.After(time.Second):t.Fatal("diagnostic did not stop")}
}
