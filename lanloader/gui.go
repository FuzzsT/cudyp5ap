package main

import (
 "context"
 "crypto/rand"
 _ "embed"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "log"
 "net"
 "net/http"
 "os"
 "os/exec"
 "os/signal"
 "path/filepath"
 "runtime"
 "strconv"
 "strings"
 "sync"
 "time"
)

//go:embed gui.html
var guiPage string

type guiStatus struct {
 Running bool
 Status string
 Mode string
 Done,Total int
 Log []string
}
type guiApp struct {
 mu sync.Mutex
 state guiStatus
 parent context.Context
 cancel context.CancelFunc
 wg sync.WaitGroup
}
func (a *guiApp) snapshot()guiStatus{
 a.mu.Lock();defer a.mu.Unlock()
 out:=a.state;out.Log=append([]string(nil),out.Log...);return out
}
func (a *guiApp) event(message string,done int,logger *log.Logger){
 a.mu.Lock();defer a.mu.Unlock()
 if done>=0{a.state.Done=done}
 if message!=""{
  a.state.Status=message
  a.state.Log=append(a.state.Log,time.Now().Format("15:04:05")+" "+message)
  if len(a.state.Log)>100{a.state.Log=a.state.Log[len(a.state.Log)-100:]}
  if logger!=nil{logger.Print(message)}
 }
}
func (a *guiApp) note(s string,l *log.Logger){
 a.mu.Lock();defer a.mu.Unlock()
 a.state.Log=append(a.state.Log,time.Now().Format("15:04:05")+" "+s)
 if len(a.state.Log)>100{a.state.Log=a.state.Log[len(a.state.Log)-100:]}
 if l!=nil{l.Print(s)}
}
type eventWriter func(string)
func (w eventWriter) Write(b []byte)(int,error){w(strings.TrimSpace(string(b)));return len(b),nil}
func (a *guiApp) stop(){
 a.mu.Lock();defer a.mu.Unlock()
 if a.cancel!=nil{a.cancel()}
}
func (a *guiApp) begin(index int,mode,name string,peer net.IP,data []byte)error{
 a.mu.Lock()
 if a.state.Running{a.mu.Unlock();return fmt.Errorf("Sesja już działa")}
 if a.parent.Err()!=nil{a.mu.Unlock();return fmt.Errorf("Program jest zamykany")}
 ctx,cancel:=context.WithTimeout(a.parent,sessionDuration(mode))
 a.cancel=cancel
 a.state=guiStatus{Running:true,Status:"Konfiguruję kartę Ethernet...",Mode:mode,Total:len(data),Log:[]string{}}
 a.wg.Add(1)
 a.mu.Unlock()
 go func(){
  defer a.wg.Done()
  defer func(){cancel();a.mu.Lock();a.state.Running=false;a.cancel=nil;a.mu.Unlock()}()
  f,e:=os.CreateTemp(".","P5-LAN-GUI-*.log")
  if e!=nil{a.event("STOP: nie można zapisać logu: "+e.Error(),-1,nil);return}
  defer f.Close()
  logger:=log.New(f,"",log.LstdFlags)
  report:=func(msg string,done int){a.event(msg,done,logger)}
  report("Log: "+f.Name(),-1)
  cleanup,e:=prepareIP(index)
  if e!=nil{report("STOP: "+e.Error()+"; jeżeli potrzeba, uruchom START.cmd jako administrator.",-1);return}
  defer func(){if e:=cleanup();e!=nil{report("Sprawdź adres karty: "+e.Error(),-1)}else{logger.Print("Adres dodany przez program usunięto.")}}()
  if ctx.Err()!=nil{report("Sesja anulowana.",-1);return}
  var mon sync.WaitGroup
  mon.Add(1)
  go func(){defer mon.Done();observeNetconsole(ctx,peer,log.New(eventWriter(func(s string){a.note(s,logger)}),"",0))}()
  defer func(){cancel();mon.Wait()}()
  listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.ParseIP(addrPC),Port:69})
  if e!=nil{report("STOP UDP 69: "+e.Error()+". Zamknij inne serwery TFTP.",-1);return}
  defer listener.Close()
  target:="automatyczny adres P5, tylko odizolowana sieć"
  if peer!=nil{target=peer.String()}
  report("GOTOWE "+addrPC+":69; "+target+". Włącz odpowiedni tryb P5.",0)
  if mode=="1"{e=observeRequests(ctx,listener,peer,report)}else{e=serveWithPolicy(ctx,listener,peer,name,data,report,mode=="3")}
  if e==errStockRecoveryRequested{
   report("ZABLOKOWANE: P5 żąda recovery.bin. Fabryczny tryb nie zażądał ELF. Nic nie wysłano.",-1)
   return
  }
  if e!=nil&&ctx.Err()==nil{report("STOP: "+e.Error(),-1);return}
  if ctx.Err()!=nil{
   if mode=="1"&&ctx.Err()==context.DeadlineExceeded{report("TEST LAN: BRAK RRQ w czasie 90 s; firmware nie wysłano.",-1)
   }else if mode=="1"{report("TEST LAN: anulowano; firmware nie wysłano.",-1)
   }else{report("Sesja zakończona/anulowana. Sprawdź log.",-1)}
   return
  }
  if mode!="1"{report("ACK końcowy: transfer zakończony. Instalacja lub BOOT ELF niepotwierdzone; nie odłączaj zasilania P5.",len(data))}
 }()
 return nil
}
func guiJSON(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");_ = json.NewEncoder(w).Encode(v)}
func guiError(w http.ResponseWriter,status int,e error){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(map[string]string{"error":e.Error()})}
func (a *guiApp) handler(prefix,origin string)http.Handler{
 mux:=http.NewServeMux()
 mux.HandleFunc(prefix,func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!=prefix||r.Method!="GET"{http.NotFound(w,r);return}
  w.Header().Set("Content-Type","text/html; charset=utf-8")
  w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
  _,_=io.WriteString(w,guiPage)
 })
 mux.HandleFunc(prefix+"interfaces",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"{http.Error(w,"method",405);return}
  n,e:=interfaces();if e!=nil{guiError(w,500,e);return};guiJSON(w,n)
 })
 mux.HandleFunc(prefix+"status",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"{http.Error(w,"method",405);return};guiJSON(w,a.snapshot())
 })
 mux.HandleFunc(prefix+"stop",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return};a.stop();guiJSON(w,map[string]bool{"ok":true})
 })
 mux.HandleFunc(prefix+"start",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if a.snapshot().Running{guiError(w,409,fmt.Errorf("Sesja już działa"));return}
  r.Body=http.MaxBytesReader(w,r.Body,35*1024*1024)
  if e:=r.ParseMultipartForm(1<<20);e!=nil{guiError(w,400,e);return}
  if r.MultipartForm!=nil{defer r.MultipartForm.RemoveAll()}
  mode:=r.FormValue("mode")
  if mode!="1"&&mode!="2"&&mode!="3"{guiError(w,400,fmt.Errorf("Wybierz tryb"));return}
  if r.FormValue("isolated")!="yes"{guiError(w,400,fmt.Errorf("Potwierdź własny P5 i odizolowany LAN"));return}
  idx,e:=strconv.Atoi(r.FormValue("interface"));if e!=nil||idx<=0{guiError(w,400,fmt.Errorf("Wybierz kartę Ethernet"));return}
  var peer net.IP
  if s:=strings.TrimSpace(r.FormValue("peer"));s!=""{peer,e=peerAddress(s);if e!=nil{guiError(w,400,e);return}}
  var data []byte
  var name string
  if mode=="3"{
   if r.FormValue("consent")!="yes"{guiError(w,400,fmt.Errorf("Potwierdź konfigurację bootloadera RAM-only"));return}
   data,name,e=readPayload(filepath.Join("RAM-ONLY",ramName),"3")
  } else if mode=="2"{
   if r.FormValue("consent")!="yes"{guiError(w,400,fmt.Errorf("Potwierdź możliwość przywrócenia fabrycznego systemu i utraty ustawień"));return}
   src,h,err:=r.FormFile("firmware");if err!=nil{guiError(w,400,fmt.Errorf("Wybierz fabryczny BIN lub ZIP"));return}
   defer src.Close()
   ext:=strings.ToLower(filepath.Ext(h.Filename))
   if ext!=".bin"&&ext!=".zip"{guiError(w,400,fmt.Errorf("Wymagany BIN lub ZIP"));return}
   tmp,err:=os.CreateTemp("","p5-lan-upload-*"+ext);if err!=nil{guiError(w,500,err);return}
   defer os.Remove(tmp.Name())
   n,err:=io.Copy(tmp,io.LimitReader(src,33*1024*1024+1));ce:=tmp.Close()
   if err!=nil||ce!=nil||n>33*1024*1024{guiError(w,400,fmt.Errorf("Nieprawidłowy upload"));return}
   data,name,e=readPayload(tmp.Name(),"2")
  }
  if e!=nil{guiError(w,400,e);return}
  if e=a.begin(idx,mode,name,peer,data);e!=nil{guiError(w,409,e);return}
  guiJSON(w,map[string]bool{"ok":true})
 })
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Referrer-Policy","no-referrer")
  if r.Host!=strings.TrimPrefix(origin,"http://"){http.Error(w,"Forbidden",403);return}
  if r.Method=="POST"&&r.Header.Get("Origin")!=""&&r.Header.Get("Origin")!=origin{http.Error(w,"Forbidden",403);return}
  mux.ServeHTTP(w,r)
 })
}
func runGUI()error{
 listener,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{return e}
 defer listener.Close()
 var raw [24]byte
 if _,e=rand.Read(raw[:]);e!=nil{return e}
 prefix:="/"+hex.EncodeToString(raw[:])+"/"
 origin:="http://"+listener.Addr().String()
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt);defer cancel()
 a:=&guiApp{parent:ctx,state:guiStatus{Status:"Gotowy. Wybierz właściwą kartę Ethernet."}}
 srv:=&http.Server{Handler:a.handler(prefix,origin),ReadHeaderTimeout:5*time.Second,ReadTimeout:2*time.Minute,WriteTimeout:2*time.Minute,MaxHeaderBytes:32768}
 url:=origin+prefix
 fmt.Println("Cudy P5 LAN Loader 1.3 — panel lokalny:",url)
 fmt.Println("Zamknij program przez Ctrl+C po zatrzymaniu TFTP.")
 if runtime.GOOS=="windows"{_ = exec.Command("rundll32","url.dll,FileProtocolHandler",url).Start()}else{_ = exec.Command("xdg-open",url).Start()}
 go func(){<-ctx.Done();a.stop();shutdown,c:=context.WithTimeout(context.Background(),3*time.Second);defer c();_ = srv.Shutdown(shutdown)}()
 e=srv.Serve(listener)
 cancel();a.stop();a.wg.Wait()
 if e==http.ErrServerClosed{return nil}
 return e
}
