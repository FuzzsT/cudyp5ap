package main

import (
 "bytes"
 "context"
 "encoding/json"
 "net"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

// Synthetic byte sequence is only a local protocol fixture, not firmware.
func manualFixture()[]byte{
 data:=make([]byte,8193)
 for i:=range data{data[i]=byte(i*17+3)}
 return data
}
func TestManualRecoveryRoundtrip(t *testing.T){
 data:=manualFixture()
 payload,name,e:=validateManualRecovery(data)
 if e!=nil||name!=stockName||!bytes.Equal(payload,data){t.Fatal(name,e)}
 transferRoundtrip(t,payload,name,ramName)
}
func TestManualRecoveryRejectsWrongFormats(t *testing.T){
 for _,magic:=range [][]byte{{0x7f,'E','L','F'},{0xd0,0x0d,0xfe,0xed},{'U','B','I','#'},{0x27,0x05,0x19,0x56},{'P','K',3,4},{0x1f,0x8b}}{
  data:=manualFixture();copy(data,magic)
  if _,_,e:=validateManualRecovery(data);e==nil{t.Fatal("wrong format accepted",magic)}
 }
 data:=manualFixture();copy(data[257:],[]byte("ustar"))
 if _,_,e:=validateManualRecovery(data);e==nil{t.Fatal("tar accepted")}
 if _,_,e:=validateManualRecovery(make([]byte,8192));e==nil{t.Fatal("blank accepted")}
 if _,_,e:=validateManualRecovery([]byte("short"));e==nil{t.Fatal("short accepted")}
}
func TestManualGUIRequiresConsentAndMatchingInspection(t *testing.T){
 app:=&guiApp{parent:context.Background()}
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){app.handler("/secret/","http://"+r.Host).ServeHTTP(w,r)}));defer server.Close()
 data:=manualFixture()
 status,b:=uploadForTest(t,server.URL,"/secret/inspect","recovery.bin",bytes.NewReader(data),nil)
 var v guiInspection;e:=json.Unmarshal(b,&v)
 if status!=200||e!=nil||!v.ManualCandidate||v.SuggestedMode!=""||app.snapshot().Running{t.Fatal(status,string(b),e)}
 fields:=map[string]string{"mode":"6","isolated":"yes","interface":"10","inspectedSHA":digest(data)}
 status,b=uploadForTest(t,server.URL,"/secret/start","recovery.bin",bytes.NewReader(data),fields)
 if status!=400||app.snapshot().Running{t.Fatal("accepted without consent",status,string(b))}
 fields["consent"]="yes";fields["inspectedSHA"]="bad"
 status,b=uploadForTest(t,server.URL,"/secret/start","recovery.bin",bytes.NewReader(data),fields)
 if status!=400||app.snapshot().Running{t.Fatal("accepted wrong inspected hash",status,string(b))}
}
func TestELFKeepsWaitingAfterRecoveryRRQ(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),4*time.Second);defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
 dst:=listener.LocalAddr().(*net.UDPAddr)
 client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
 result:=make(chan error,1)
 go func(){result<-serveWithPolicy(ctx,listener,loop,ramName,[]byte("elf-fixture"),func(string,int){},false)}()
 if _,e=client.WriteToUDP(diagnosticRRQ(stockName),dst);e!=nil{t.Fatal(e)}
 _=client.SetReadDeadline(time.Now().Add(180*time.Millisecond))
 if n,_,e:=client.ReadFromUDP(make([]byte,516));e==nil||n!=0{t.Fatal("sent bytes to recovery request")}
 select{case e:=<-result:t.Fatal("stopped on recovery RRQ",e);default:}
 if _,e=client.WriteToUDP(diagnosticRRQ(ramName),dst);e!=nil{t.Fatal(e)}
 _=client.SetReadDeadline(time.Now().Add(time.Second));b:=make([]byte,516)
 n,from,e:=client.ReadFromUDP(b);if e!=nil||n!=15||string(b[4:n])!="elf-fixture"{t.Fatal(n,e)}
 if _,e=client.WriteToUDP([]byte{0,4,0,1},from);e!=nil{t.Fatal(e)}
 select{case e:=<-result:if e!=nil{t.Fatal(e)};case <-ctx.Done():t.Fatal("did not finish ELF")}
}
