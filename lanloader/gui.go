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
 Phase string
 DeadlineMS int64
 AckMS int64
 Mode string
 Selected string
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
func (a *guiApp) setPhase(phase string){
 a.mu.Lock();defer a.mu.Unlock()
 a.state.Phase=phase
}
func (a *guiApp) event(message string,done int,logger *log.Logger){
 a.mu.Lock();defer a.mu.Unlock()
 if done>=0{a.state.Done=done}
 if message!=""{
  a.state.Status=message
  a.state.Log=append(a.state.Log,time.Now().Format("15:04:05")+" "+message)
  if len(a.state.Log)>350{a.state.Log=a.state.Log[len(a.state.Log)-350:]}
  if logger!=nil{logger.Print(message)}
 }
}
func (a *guiApp) note(s string,l *log.Logger){
 a.mu.Lock();defer a.mu.Unlock()
 a.state.Log=append(a.state.Log,time.Now().Format("15:04:05")+" "+s)
 if len(a.state.Log)>350{a.state.Log=a.state.Log[len(a.state.Log)-350:]}
 if l!=nil{l.Print(s)}
}
type eventWriter func(string)
func (w eventWriter) Write(b []byte)(int,error){w(strings.TrimSpace(string(b)));return len(b),nil}
func (a *guiApp) stop(){
 a.mu.Lock();defer a.mu.Unlock()
 if a.cancel!=nil{a.cancel()}
}
func (a *guiApp) begin(index int,mode,name string,peer net.IP,data []byte,autoPanel bool,auto map[string][]byte)error{
 a.mu.Lock()
 if a.state.Running{a.mu.Unlock();return fmt.Errorf("Sesja już działa")}
 if a.parent.Err()!=nil{a.mu.Unlock();return fmt.Errorf("Program jest zamykany")}
 ctx,cancel:=context.WithCancel(a.parent)
 transferCtx,cancelTransfer:=context.WithTimeout(ctx,sessionDuration(mode))
 a.cancel=cancel
 deadline,_:=transferCtx.Deadline()
 a.state=guiStatus{Running:true,Status:"Konfiguruję kartę Ethernet...",Phase:"preparing",DeadlineMS:deadline.UnixMilli(),Mode:mode,Total:len(data),Log:[]string{}}
 a.wg.Add(1)
 a.mu.Unlock()
 go func(){
  defer a.wg.Done()
  defer cancelTransfer()
  defer func(){cancel();a.mu.Lock();a.state.Running=false;a.cancel=nil;if a.state.Phase=="preparing"||a.state.Phase=="waiting-reset"||a.state.Phase=="transferring"||a.state.Phase=="post-ack"||a.state.Phase=="checking-panel"{a.state.Phase="error"};a.mu.Unlock()}()
  f,e:=os.CreateTemp(".","P5-LAN-GUI-*.log")
  if e!=nil{a.event("STOP: nie można zapisać logu: "+e.Error(),-1,nil);return}
  defer f.Close()
  logger:=log.New(f,"",log.LstdFlags)
  report:=func(msg string,done int){
   if mode!="1"&&done==0&&strings.HasPrefix(msg,"RRQ "){a.setPhase("transferring")}
   a.event(msg,done,logger)
  }
  report("Log: "+f.Name(),-1)
  checkPanels:=func(){
   a.setPhase("checking-panel");a.event("Sprawdzam dostępność panelu WWW (tylko odczyt).",-1,logger)
   stats:=runPanelCheck(ctx,index,report)
   a.setPhase("panel-done");a.event(panelSummary(stats,ctx.Err()!=nil),-1,logger)
  }
  if mode=="7"||mode=="9"{
   cancelTransfer()
   if mode=="9"{a.note("OpenWrt — "+name+" | START uruchamia tylko test panelu; nie wysyłam firmware. Sysupgrade RC3: użyj SEND-OPENWRT.cmd po uruchomieniu zgodnego OpenWrt.",logger)
   }else{a.note("WYBRANO TEST PANELU — bez TFTP, bez firmware.",logger)}
   checkPanels();return
  }
  if mode=="1"{a.note("WYBRANO TEST LAN — 0 B, bez transferu.",logger)
  }else if mode=="8"{
   a.note(fmt.Sprintf("AUTO RRQ: %s (%d B) lub %s (%d B). Pierwsze zgodne RRQ, tylko jeden transfer.",stockName,len(auto[stockName]),ramName,len(auto[ramName])),logger)
  }else{a.note(fmt.Sprintf("WYBRANO TRANSFER TFTP — %s | %d B | SHA-256 %s",name,len(data),digest(data)),logger)}
  cleanup,e:=prepareIP(index)
  if e!=nil{report("STOP: "+e.Error()+"; jeżeli potrzeba, uruchom START.cmd jako administrator.",-1);return}
  defer func(){if e:=cleanup();e!=nil{report("Sprawdź adres karty: "+e.Error(),-1)}else{logger.Print("Adres dodany przez program usunięto.")}}()
  if ctx.Err()!=nil{a.setPhase("cancelled");report("Sesja anulowana.",-1);return}
  var mon sync.WaitGroup
  mon.Add(1)
  go func(){defer mon.Done();observeNetconsole(ctx,peer,log.New(eventWriter(func(s string){a.note(s,logger)}),"",0))}()
  defer func(){cancel();mon.Wait()}()
  listener,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.ParseIP(addrPC),Port:69})
  if e!=nil{report("STOP UDP 69: "+e.Error()+". Zamknij inne serwery TFTP.",-1);return}
  defer listener.Close()
  target:="automatyczny adres P5, tylko odizolowana sieć"
  if peer!=nil{target=peer.String()}
  a.setPhase("waiting-reset")
  report("GOTOWE "+addrPC+":69; "+target+". Czekam na właściwe RRQ.",0)
  if mode=="8"{
   a.note("AUTO: recovery.bin = oryginalny stock; nazwa ELF = RAM-only. Nie zamieniam obrazów. Po pierwszym transferze koniec wysyłania. Wyłącz zasilanie P5, przytrzymaj RESET i włącz zasilanie, aby przywrócić stock.",logger)
  }else if mode=="3"{
   a.note("CZEKAM na oryginalną nazwę ELF. RRQ recovery.bin jest ignorowane; sesja pozostaje w nasłuchu.",logger)
  }else{
   a.note("Wyłącz zasilanie, przytrzymaj RESET i włącz P5. Trzymaj RESET do RRQ (test) lub rozpoczęcia transferu (stock). 10 s to wskazówka.",logger)
  }
  if mode=="1"{a.note("Test: nie wysyłam firmware.",logger)}else if mode!="8"{a.note("Uzbrojono TFTP dla "+name+"; transfer dopiero po zgodnym RRQ.",logger)}
  if mode=="6"{a.note("WŁASNY recovery BIN — podpis i zgodność z NAND NIE POTWIERDZONE; wysyłam oryginalne bajty bez modyfikacji.",logger)}
  var actualPeer net.IP
  if mode=="1"{e=observeRequests(transferCtx,listener,peer,report)}else{
   candidates:=auto
   if mode!="8"{candidates=map[string][]byte{name:data}}
   actualPeer,name,e=receiveSelected(transferCtx,listener,peer,candidates,report,false,func(chosen string,total int){
    a.mu.Lock();a.state.Selected=chosen;a.state.Total=total;a.mu.Unlock()
   })
   data=candidates[name]
  }
  if e!=nil&&transferCtx.Err()==nil{a.setPhase("error");report("STOP: "+e.Error(),-1);return}
  if e!=nil{
   if transferCtx.Err()==context.DeadlineExceeded{a.setPhase("timeout")}else{a.setPhase("cancelled")}
   if mode=="1"&&transferCtx.Err()==context.DeadlineExceeded{report("TEST LAN: BRAK RRQ w czasie 90 s; firmware nie wysłano.",-1)
   }else if mode=="1"{report("TEST LAN: anulowano; firmware nie wysłano.",-1)
   }else{report("Sesja zakończona/anulowana przed końcowym ACK. Sprawdź log.",-1)}
   return
  }
  cancelTransfer()
  if mode!="1"{
   now:=time.Now()
   a.mu.Lock();a.state.Phase="post-ack";a.state.AckMS=now.UnixMilli();a.state.DeadlineMS=now.Add(postAckWindow).UnixMilli();a.mu.Unlock()
   report("ACK końcowy: transfer zakończony. Instalacja lub BOOT ELF niepotwierdzone; nie odłączaj zasilania P5.",len(data))
   a.note("MONITOR PO ACK: 120 s, ten sam klient "+actualPeer.String()+", bez ponownego transferu; wczesne RRQ mogą być zaległe.",logger)
   stats,monitorErr:=observePostAck(ctx,listener,actualPeer,postAckWindow,postAckGrace,func(msg string,done int){a.note(msg,logger)})
   a.setPhase("ack")
   report(postAckSummary(stats,monitorErr),len(data))
   if monitorErr==nil&&ctx.Err()==nil&&autoPanel{_ = listener.Close();checkPanels()}
  }else{a.setPhase("test-pass")}
 }()
 return nil
}
// Read and validate uploads in a temporary local file; never expose a serving
// directory or select a transfer mode from an unverified extension alone.
func saveGUIUpload(r *http.Request)(path,ext string,e error){
 return saveNamedUpload(r,"firmware")
}
func saveNamedUpload(r *http.Request,field string)(path,ext string,e error){
 src,h,e:=r.FormFile(field);if e!=nil{return "","",e}
 defer src.Close()
 ext=strings.ToLower(filepath.Ext(h.Filename))
 switch ext{case ".bin",".zip",".elf",".itb",".ubi",".mbn",".fip":default:return "","",fmt.Errorf("Wybierz BIN, ZIP, ELF, ITB, UBI, MBN lub FIP")}
 tmp,e:=os.CreateTemp("","p5-lan-upload-*"+ext);if e!=nil{return "","",e}
 path=tmp.Name()
 n,err:=io.Copy(tmp,io.LimitReader(src,33*1024*1024+1));ce:=tmp.Close()
 if err!=nil||ce!=nil||n==0||n>33*1024*1024{os.Remove(path);return "","",fmt.Errorf("Nieprawidłowy rozmiar lub błąd odczytu pliku")}
 return path,ext,nil
}

type guiInspection struct {
 Info imageInfo
 SuggestedMode string
 ManualCandidate bool
 Hint string
}

func inspectGUIUpload(path,ext string)(guiInspection,error){
 var out guiInspection
 info,e:=inspectImage(path);if e!=nil{return out,e}
 out.Info=info
 effective:=effectiveInfo(info)
 if effective.Route=="foreign"||foreignTransition(effective.SHA256){
  out.Hint="BLOKADA: identyfikator modelu/platformy lub layout nie odpowiada P5 R21. Nie wysyłać pod nazwą recovery.bin."
  return out,nil
 }
 if ext==".bin"||ext==".zip"{
  if _,name,e:=readPayload(path,"2");e==nil&&name==stockName{
   out.SuggestedMode="2"
   out.Hint="Rozpoznano oryginalny R21 2.4.27. TFTP udostępni go jako recovery.bin po potwierdzeniu. To przywraca Cudy, nie instaluje OpenWrt."
   return out,nil
  }
 }
 if ext==".elf"{
  if _,name,e:=readPayload(path,"3");e==nil&&name==ramName{
   out.SuggestedMode="3"
   out.Hint="Rozpoznano RAM-only ELF RC3. TFTP odpowie wyłącznie na oryginalną nazwę ELF; sam transfer nie uruchomi bootelf."
   return out,nil
  }
 }
 if effective.Route=="openwrt"{
  out.SuggestedMode="9"
  out.Hint="Wybrano ścieżkę OpenWrt: przycisk START sprawdzi panel bez TFTP. Sysupgrade RC3 wymaga zgodnego uruchomionego OpenWrt; SEND-OPENWRT.cmd umożliwia przesłanie przypiętego RC3 przez SSH do /tmp i sysupgrade -T. Initramfs/UBI używaj tylko w odpowiednim Web Recovery. Nie zmieniaj nazwy na fabryczne recovery.bin."
  return out,nil
 }
 if ext==".bin"||ext==".zip"{
  if _,_,e:=readManualRecovery(path);e==nil{
   out.ManualCandidate=true
   if effective.Route=="stock"||effective.Route=="r21-candidate"{out.SuggestedMode="6"}
   out.Hint="Własne recovery BIN: wybierz tryb 6, sprawdź automatyczny SHA-256 i potwierdź przeznaczenie dla P5. Podpis producenta nie jest potwierdzony."
   if effective.Route=="r21-candidate"{out.Hint+=" Rozpoznano kontener FIT R21; wymagany niezależny SHA-256 od dostawcy."}
   return out,nil
  }else{out.Hint="Własne recovery: "+e.Error()}
 }
 if out.Hint==""{out.Hint="Brak zweryfikowanego trybu transferu. Sprawdź model, format i ścieżkę instalacji."}

 return out,nil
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
 mux.HandleFunc(prefix+"inspect",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if a.snapshot().Running{guiError(w,409,fmt.Errorf("Zatrzymaj sesję przed analizą"));return}
  r.Body=http.MaxBytesReader(w,r.Body,35*1024*1024)
  if e:=r.ParseMultipartForm(1<<20);e!=nil{guiError(w,400,e);return}
  if r.MultipartForm!=nil{defer r.MultipartForm.RemoveAll()}
  path,ext,e:=saveGUIUpload(r);if e!=nil{guiError(w,400,e);return}
  defer os.Remove(path)
  result,e:=inspectGUIUpload(path,ext);if e!=nil{guiError(w,400,e);return}
  guiJSON(w,result)
 })
 mux.HandleFunc(prefix+"prepare-stock",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if a.snapshot().Running{guiError(w,409,fmt.Errorf("Zatrzymaj sesję przed eksportem"));return}
  r.Body=http.MaxBytesReader(w,r.Body,35*1024*1024)
  if e:=r.ParseMultipartForm(1<<20);e!=nil{guiError(w,400,e);return}
  if r.MultipartForm!=nil{defer r.MultipartForm.RemoveAll()}
  path,ext,e:=saveGUIUpload(r);if e!=nil{guiError(w,400,e);return}
  defer os.Remove(path)
  if ext!=".bin"&&ext!=".zip"{guiError(w,400,fmt.Errorf("Wybierz oryginalny R21 BIN/ZIP"));return}
  data,_,e:=readPayload(path,"2");if e!=nil{guiError(w,400,e);return}
  w.Header().Set("Content-Type","application/octet-stream")
  w.Header().Set("Content-Disposition","attachment; filename=recovery.bin")
  w.Header().Set("X-Content-SHA256",stockSHA)
  _,_=w.Write(data)
 })
 mux.HandleFunc(prefix+"start",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if a.snapshot().Running{guiError(w,409,fmt.Errorf("Sesja już działa"));return}
  r.Body=http.MaxBytesReader(w,r.Body,35*1024*1024)
  if e:=r.ParseMultipartForm(1<<20);e!=nil{guiError(w,400,e);return}
  if r.MultipartForm!=nil{defer r.MultipartForm.RemoveAll()}
  mode:=r.FormValue("mode")
  if mode!="1"&&mode!="2"&&mode!="3"&&mode!="6"&&mode!="7"&&mode!="8"&&mode!="9"{guiError(w,400,fmt.Errorf("Wybierz tryb"));return}
  if r.FormValue("isolated")!="yes"{guiError(w,400,fmt.Errorf("Potwierdź własny P5 i odizolowany LAN"));return}
  idx,e:=strconv.Atoi(r.FormValue("interface"));if e!=nil||idx<=0{guiError(w,400,fmt.Errorf("Wybierz kartę Ethernet"));return}
  var peer net.IP
  if s:=strings.TrimSpace(r.FormValue("peer"));s!=""&&mode!="7"&&mode!="9"{peer,e=peerAddress(s);if e!=nil{guiError(w,400,e);return}}
  var data []byte
  var name string
  var auto map[string][]byte
  if mode=="9"{
   path,ext,err:=saveGUIUpload(r);if err!=nil{guiError(w,400,err);return}
   defer os.Remove(path)
   inspection,err:=inspectGUIUpload(path,ext);if err!=nil{guiError(w,400,err);return}
   selected:=effectiveInfo(inspection.Info)
   if inspection.SuggestedMode!="9"||selected.SHA256!=r.FormValue("inspectedSHA"){guiError(w,400,fmt.Errorf("Nieprawidłowy obraz OpenWrt P5 lub zmiana SHA-256; rozpoznaj ponownie"));return}
   if err=checkExpectedSHA(r.FormValue("expectedSHA"),selected.SHA256);err!=nil{guiError(w,400,err);return}
   name=selected.Known+" | SHA-256 "+selected.SHA256
  }else if mode=="8"{
   if r.FormValue("consent")!="yes"{guiError(w,400,fmt.Errorf("Potwierdź oba tryby: stock może przywrócić ustawienia fabryczne; ELF tylko RAM"));return}
   path,ext,err:=saveGUIUpload(r);if err!=nil{guiError(w,400,err);return}
   defer os.Remove(path)
   if ext!=".bin"&&ext!=".zip"{guiError(w,400,fmt.Errorf("AUTO wymaga oryginalnego R21 BIN/ZIP jako stock"));return}
   stock,_,err:=readPayload(path,"2");if err!=nil{guiError(w,400,err);return}
   ep,ee,err:=saveNamedUpload(r,"elfFirmware")
   if err==http.ErrMissingFile{ep=filepath.Join("RAM-ONLY",ramName)
   }else if err!=nil{guiError(w,400,err);return
   }else{defer os.Remove(ep);if ee!=".elf"{guiError(w,400,fmt.Errorf("Drugi obraz musi być ELF"));return}}
   elf,_,err:=readPayload(ep,"3");if err!=nil{guiError(w,400,err);return}
   auto,e=autoPayloads(stock,elf)
  }else if mode=="3"{
   if r.FormValue("consent")!="yes"{guiError(w,400,fmt.Errorf("Potwierdź konfigurację bootloadera RAM-only"));return}
   path,ext,err:=saveGUIUpload(r)
   if err==http.ErrMissingFile{
    data,name,e=readPayload(filepath.Join("RAM-ONLY",ramName),"3")
   }else if err!=nil{guiError(w,400,err);return
   }else{
    defer os.Remove(path)
    if ext!=".elf"{guiError(w,400,fmt.Errorf("W trybie RAM-only wybierz plik ELF"));return}
    data,name,e=readPayload(path,"3")
   }
  } else if mode=="2"{
   if r.FormValue("consent")!="yes"{guiError(w,400,fmt.Errorf("Potwierdź możliwość przywrócenia fabrycznego systemu i utraty ustawień"));return}
   path,ext,err:=saveGUIUpload(r);if err!=nil{guiError(w,400,err);return}
   defer os.Remove(path)
   if ext!=".bin"&&ext!=".zip"{guiError(w,400,fmt.Errorf("Wymagany oryginalny BIN lub ZIP"));return}
   data,name,e=readPayload(path,"2")
  }
  if mode=="6"{
   if r.FormValue("consent")!="yes"{guiError(w,400,fmt.Errorf("Potwierdź zgodność własnego obrazu z urządzeniem i ryzyko zapisu"));return}
   path,ext,err:=saveGUIUpload(r);if err!=nil{guiError(w,400,err);return}
   defer os.Remove(path)
   if ext!=".bin"&&ext!=".zip"{guiError(w,400,fmt.Errorf("Wybierz BIN lub ZIP przeznaczony do recovery P5"));return}
   data,name,e=readManualRecovery(path)
   if e==nil&&digest(data)!=r.FormValue("inspectedSHA"){e=fmt.Errorf("Plik nie odpowiada ostatniej analizie SHA-256. Rozpoznaj go ponownie.")}
   if e==nil&&payloadInfo(data).Route=="r21-candidate"&&strings.TrimSpace(r.FormValue("expectedSHA"))==""{e=fmt.Errorf("Nowy, nieprzypięty FIT R21 wymaga SHA-256 z niezależnego źródła dostawcy.")}
   if peer==nil{peer=net.ParseIP("192.168.1.119")}
  }
  if e==nil&&mode!="1"&&mode!="7"&&mode!="9"{
   actual:=data;if mode=="8"{actual=auto[stockName]}
   if len(actual)>0{e=checkExpectedSHA(r.FormValue("expectedSHA"),digest(actual))}
  }
  if e!=nil{guiError(w,400,e);return}
  if e=a.begin(idx,mode,name,peer,data,r.FormValue("panelAfter")=="yes",auto);e!=nil{guiError(w,409,e);return}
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
 a:=&guiApp{parent:ctx,state:guiStatus{Status:"Gotowy. Wybierz właściwą kartę Ethernet.",Phase:"idle"}}
 srv:=&http.Server{Handler:a.handler(prefix,origin),ReadHeaderTimeout:5*time.Second,ReadTimeout:2*time.Minute,WriteTimeout:2*time.Minute,MaxHeaderBytes:32768}
 url:=origin+prefix
 fmt.Println("Cudy P5 LAN Loader 2.3 — panel lokalny:",url)
 fmt.Println("Zamknij program przez Ctrl+C po zatrzymaniu TFTP.")
 if runtime.GOOS=="windows"{_ = exec.Command("rundll32","url.dll,FileProtocolHandler",url).Start()}else{_ = exec.Command("xdg-open",url).Start()}
 go func(){<-ctx.Done();a.stop();shutdown,c:=context.WithTimeout(context.Background(),3*time.Second);defer c();_ = srv.Shutdown(shutdown)}()
 e=srv.Serve(listener)
 cancel();a.stop();a.wg.Wait()
 if e==http.ErrServerClosed{return nil}
 return e
}

