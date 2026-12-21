package main

import(
 "context"
 "net"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)
func TestPanelProbeNoRedirect(t *testing.T){
 var hits atomic.Int32
 destination:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){hits.Add(1);w.WriteHeader(200)}));defer destination.Close()
 start:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"||r.URL.Path!="/"||r.Header.Get("Authorization")!=""{t.Error("unexpected request")}
  w.Header().Set("Location",destination.URL+"/cgi-bin/luci");w.WriteHeader(http.StatusFound)
 }));defer start.Close()
 r,e:=readPanelHTTP(context.Background(),net.ParseIP("127.0.0.1"),start.URL+"/")
 if e!=nil||r.HTTPStatus!=302||!strings.Contains(r.Hint,"LuCI")||hits.Load()!=0{t.Fatal(r,e,hits.Load())}
}
func TestPanelHints(t *testing.T){
 for _,c:=range []struct{body,loc,want string}{
  {"<title>Cudy</title>","","Cudy"},
  {"<title>Cudy</title>","/cgi-bin/luci/","Cudy i LuCI"},
  {"<html><title>U-Boot Web Recovery</title>","","recovery"},
  {"","/cgi-bin/luci/","LuCI"},
  {"<title>Router</title>","","bez jednoznacznego"},
 }{if got:=panelHint(c.body,c.loc);!strings.Contains(got,c.want){t.Fatal(got,c.want)}}
}
func TestPanelHTTPRequiresActualResponse(t *testing.T){
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(401);_,_=w.Write([]byte("Cudy"))}))
 url:=server.URL;server.Close()
 r,e:=readPanelHTTP(context.Background(),net.ParseIP("127.0.0.1"),url)
 if e==nil||r.HTTPStatus!=0{t.Fatal(r,e)}
}
