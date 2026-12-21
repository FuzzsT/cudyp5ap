package main

import (
 "bytes"
 "context"
 "encoding/json"
 "io"
 "mime/multipart"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func uploadForTest(t *testing.T,server,route,filename string,reader io.Reader,fields map[string]string)(int,[]byte){
 t.Helper()
 var body bytes.Buffer;form:=multipart.NewWriter(&body)
 for k,v:=range fields{if e:=form.WriteField(k,v);e!=nil{t.Fatal(e)}}
 part,e:=form.CreateFormFile("firmware",filename);if e!=nil{t.Fatal(e)}
 if _,e=io.Copy(part,reader);e!=nil{t.Fatal(e)}
 if e=form.Close();e!=nil{t.Fatal(e)}
 resp,e:=http.Post(server+route,form.FormDataContentType(),&body);if e!=nil{t.Fatal(e)}
 defer resp.Body.Close()
 b,e:=io.ReadAll(resp.Body);if e!=nil{t.Fatal(e)}
 return resp.StatusCode,b
}
func TestInspectGUIUnknownAndSelectedELF(t *testing.T){
 app:=&guiApp{parent:context.Background()}
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){app.handler("/secret/","http://"+r.Host).ServeHTTP(w,r)}));defer server.Close()
 status,b:=uploadForTest(t,server.URL,"/secret/inspect","recovery.bin",strings.NewReader("unknown"),nil)
 var r guiInspection;err:=json.Unmarshal(b,&r)
 if status!=200||err!=nil||r.SuggestedMode!=""||app.snapshot().Running{t.Fatal(status,string(b),err)}
 // Selecting ELF rather than using the bundled fixture still validates the bytes.
 status,b=uploadForTest(t,server.URL,"/secret/start","chosen.elf",strings.NewReader("fake ELF"),map[string]string{"mode":"3","isolated":"yes","consent":"yes","interface":"10"})
 if status!=400||app.snapshot().Running{t.Fatal(status,string(b))}
}
func TestInspectGUIPinnedFiles(t *testing.T){
 stock:=os.Getenv("P5_TEST_R21");elf:=os.Getenv("P5_TEST_ELF");if stock==""||elf==""{t.Skip("no real fixtures")}
 app:=&guiApp{parent:context.Background()}
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){app.handler("/secret/","http://"+r.Host).ServeHTTP(w,r)}));defer server.Close()
 for i,fixture:=range []string{stock,elf}{
  f,e:=os.Open(fixture);if e!=nil{t.Fatal(e)}
  status,b:=uploadForTest(t,server.URL,"/secret/inspect",filepath.Base(fixture),f,nil);f.Close()
  var r guiInspection;e=json.Unmarshal(b,&r)
  want:=[]string{"2","3"}[i]
  if status!=200||e!=nil||r.SuggestedMode!=want||app.snapshot().Running{t.Fatal(status,e,string(b))}
 }
}
