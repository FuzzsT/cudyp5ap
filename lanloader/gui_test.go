package main

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "mime/multipart"
 "net"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestAutoPeer(t *testing.T){
 if !peerAllowed(nil,net.ParseIP("192.168.1.119"))||!peerAllowed(nil,net.ParseIP("192.168.1.1")){t.Fatal("P5 address rejected")}
 for _,ip:=range []string{"192.168.1.88","192.168.1.255","192.168.10.1","127.0.0.1","8.8.8.8"}{
  if peerAllowed(nil,net.ParseIP(ip)){t.Fatal("unexpected peer accepted",ip)}
 }
 if peerAllowed(net.ParseIP("192.168.1.119"),net.ParseIP("192.168.1.1")){t.Fatal("manual peer bypass")}
}
func TestStopELFOnStockRRQ(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer listener.Close()
 c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer c.Close()
 done:=make(chan error,1)
 go func(){done<-serveWithPolicy(ctx,listener,loop,ramName,[]byte("test"),func(string,int){},true)}()
 req:=append(append([]byte{0,1},[]byte(stockName)...),[]byte{0,'o','c','t','e','t',0}...)
 if _,e=c.WriteToUDP(req,listener.LocalAddr().(*net.UDPAddr));e!=nil{t.Fatal(e)}
 select{case e:=<-done:if !errors.Is(e,errStockRecoveryRequested){t.Fatal(e)};case <-ctx.Done():t.Fatal("did not stop after stock RRQ")}
 _=c.SetReadDeadline(time.Now().Add(150*time.Millisecond))
 if n,_,e:=c.ReadFromUDP(make([]byte,516));e==nil||n!=0{t.Fatal("sent bytes to stock RRQ")}
}
func TestGUIEndpoints(t *testing.T){
 a:=&guiApp{parent:context.Background(),state:guiStatus{Status:"Gotowy"}}
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){a.handler("/secret/","http://"+r.Host).ServeHTTP(w,r)}))
 defer server.Close()
 c:=server.Client()
 r,e:=c.Get(server.URL+"/secret/");if e!=nil{t.Fatal(e)}
 b:=new(bytes.Buffer);_,_=b.ReadFrom(r.Body);r.Body.Close()
 if r.StatusCode!=200||!strings.Contains(b.String(),"Cudy P5 LAN Loader"){t.Fatal("bad page")}
 r,e=c.Get(server.URL+"/secret/status");if e!=nil{t.Fatal(e)}
 var s guiStatus;e=json.NewDecoder(r.Body).Decode(&s);r.Body.Close();if e!=nil||s.Status!="Gotowy"{t.Fatal(s,e)}
 req,e:=http.NewRequest("POST",server.URL+"/secret/stop",nil);if e!=nil{t.Fatal(e)}
 req.Header.Set("Origin","https://unrelated.example");r,e=c.Do(req);if e!=nil{t.Fatal(e)};r.Body.Close()
 if r.StatusCode!=403{t.Fatal("foreign origin accepted",r.StatusCode)}
 var body bytes.Buffer;form:=multipart.NewWriter(&body)
 _=form.WriteField("mode","2");_=form.WriteField("isolated","yes");_=form.WriteField("consent","yes");_=form.WriteField("interface","10")
 part,e:=form.CreateFormFile("firmware","invalid.bin");if e!=nil{t.Fatal(e)};_,_=part.Write([]byte("not firmware"));form.Close()
 r,e=c.Post(server.URL+"/secret/start",form.FormDataContentType(),&body);if e!=nil{t.Fatal(e)};r.Body.Close()
 if r.StatusCode!=400||a.snapshot().Running{t.Fatal("bad upload was not blocked",r.StatusCode)}
}
