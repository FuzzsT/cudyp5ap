package main

import (
 "bytes"
 "context"
 "net"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestAutoRRQDispatch(t *testing.T){
 for _,want:=range []string{stockName,ramName}{
  t.Run(want,func(t *testing.T){
   ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
   loop:=net.ParseIP("127.0.0.1")
   listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
   client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
   dst:=listener.LocalAddr().(*net.UDPAddr)
   payloads:=map[string][]byte{stockName:[]byte("stock fixture"),ramName:[]byte("elf fixture")}
   done:=make(chan error,1)
   go func(){_,selected,e:=receiveSelected(ctx,listener,loop,payloads,func(string,int){},false,func(n string,size int){if n!=want||size!=len(payloads[want]){t.Errorf("selected %s / %d",n,size)}});if e==nil&&selected!=want{t.Errorf("unexpected filename %s",selected)};done<-e}()
   for _,bad:=range []string{"unknown.bin","../recovery.bin","RECOVERY.BIN"}{
    if _,e=client.WriteToUDP(diagnosticRRQ(bad),dst);e!=nil{t.Fatal(e)}
    _=client.SetReadDeadline(time.Now().Add(60*time.Millisecond))
    if n,_,e:=client.ReadFromUDP(make([]byte,516));e==nil||n!=0{t.Fatal("unapproved RRQ got payload",bad)}
   }
   if _,e=client.WriteToUDP(diagnosticRRQ(want),dst);e!=nil{t.Fatal(e)}
   _=client.SetReadDeadline(time.Now().Add(time.Second));buf:=make([]byte,516)
   n,from,e:=client.ReadFromUDP(buf);if e!=nil||n<4||!bytes.Equal(buf[4:n],payloads[want]){t.Fatal(n,e)}
   if _,e=client.WriteToUDP([]byte{0,4,0,1},from);e!=nil{t.Fatal(e)}
   select{case e:=<-done:if e!=nil{t.Fatal(e)};case <-ctx.Done():t.Fatal("no completion")}
   // The dispatcher returns after a single verified name; no second payload.
   other:=stockName;if want==stockName{other=ramName}
   _,_=client.WriteToUDP(diagnosticRRQ(other),dst)
   _=client.SetReadDeadline(time.Now().Add(100*time.Millisecond))
   if n,_,e:=client.ReadFromUDP(buf);e==nil||n!=0{t.Fatal("second transfer")}
  })
 }
}

func TestForeignBootloaderBlocked(t *testing.T){
 for _,magic:=range [][]byte{[]byte("SPINAND!"),{0x01,0x00,0x64,0xaa}}{
  b:=manualFixture();copy(b,magic)
  if _,_,e:=validateManualRecovery(b);e==nil{t.Fatal("foreign bootloader accepted")}
 }
 for _,sha:=range []string{
  "768d3fe92e8119472ca48302d94d0306ea86b3b9ca5741e4cfba98e5f8248519",
  "c8eecc165d88c95bba8d8f9107be3ecf89bd5ee2f0a759501956b0327e69b108",
  "87afecbfd4a95daa99dc24622c8c3070790ab67c4959e09f49a5c6c8d12dc4eb",
  "2687f7496a62141b0e6d046ea494bba5300bb2599789d46f45da0d1615032346",
 }{if !foreignM3000(sha)||!strings.Contains(knownImage(sha,0),"BLOKADA"){t.Fatal(sha)}}
 if _,e:=autoPayloads([]byte("fake stock"),[]byte("fake elf"));e==nil{t.Fatal("unverified pair accepted")}
}
func TestExportPinnedStock(t *testing.T){
 path:=os.Getenv("P5_TEST_R21");if path==""{t.Skip("no real stock ZIP fixture")}
 dest:=filepath.Join(t.TempDir(),stockName)
 if e:=exportStock(path,dest);e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(dest);if e!=nil||len(b)!=stockSize||digest(b)!=stockSHA{t.Fatal("export mismatch",e)}
 if e=exportStock(path,dest);e==nil{t.Fatal("overwriting existing file allowed")}
 if e=exportStock(dest+"missing",dest+"2");e==nil{t.Fatal("unverified export allowed")}
}
func TestAutoPinnedPair(t *testing.T){
 stockPath,elfPath:=os.Getenv("P5_TEST_R21"),os.Getenv("P5_TEST_ELF")
 if stockPath==""||elfPath==""{t.Skip("no real fixtures")}
 stock,_,e:=readPayload(stockPath,"2");if e!=nil{t.Fatal(e)}
 elf,_,e:=readPayload(elfPath,"3");if e!=nil{t.Fatal(e)}
 m,e:=autoPayloads(stock,elf);if e!=nil||len(m)!=2||digest(m[stockName])!=stockSHA||digest(m[ramName])!=ramSHA{t.Fatal("pair mismatch",e)}
}

func TestAutoGUIRejectsUnverifiedAndExportsOnlyStock(t *testing.T){
 app:=&guiApp{parent:context.Background()}
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){app.handler("/secret/","http://"+r.Host).ServeHTTP(w,r)}));defer server.Close()
 fields:=map[string]string{"mode":"8","isolated":"yes","consent":"yes","interface":"10"}
 status,b:=uploadForTest(t,server.URL,"/secret/start","wrong.bin",strings.NewReader("invalid"),fields)
 if status!=400||app.snapshot().Running{t.Fatal(status,string(b))}
 status,b=uploadForTest(t,server.URL,"/secret/prepare-stock","wrong.bin",strings.NewReader("invalid"),nil)
 if status!=400||app.snapshot().Running{t.Fatal(status,string(b))}
 path:=os.Getenv("P5_TEST_R21");if path==""{t.Skip("no real stock ZIP fixture")}
 f,e:=os.Open(path);if e!=nil{t.Fatal(e)};defer f.Close()
 status,b=uploadForTest(t,server.URL,"/secret/prepare-stock",filepath.Base(path),f,nil)
 if status!=200||len(b)!=stockSize||digest(b)!=stockSHA||app.snapshot().Running{t.Fatal("wrong export",status,len(b))}
}
