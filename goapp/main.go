package main
import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"time"
)
//go:embed index.html
var page string

type report struct {
	Image *imageInfo
	Comparison *comparisonReport
	Running bool
	TFTPReady,TransferComplete bool
	TFTPMode string
	Status string
	Done,Total int
	Log []string
}
type app struct{
	mu sync.Mutex
	current *image
	state report
	cancel context.CancelFunc
	catalog []catalogEntry
	exit context.CancelFunc
	uart uartManager
	work *editedImage
}
func(a *app)log(s string,done int){
	a.mu.Lock();defer a.mu.Unlock()
	if done>=0{a.state.Done=done}
	if s!=""{a.state.Status=s;a.state.Log=append(a.state.Log,time.Now().Format("15:04:05")+" "+s);if len(a.state.Log)>80{a.state.Log=a.state.Log[len(a.state.Log)-80:]}}
}
func(a *app)note(s string){
	a.mu.Lock();defer a.mu.Unlock()
	a.state.Log=append(a.state.Log,time.Now().Format("15:04:05")+" "+s)
	if len(a.state.Log)>80{a.state.Log=a.state.Log[len(a.state.Log)-80:]}
}
func(a *app)snapshot()report{
	a.mu.Lock();defer a.mu.Unlock()
	s:=a.state;s.Log=append([]string(nil),s.Log...)
	return s
}
func(a *app)selectImage(i *image)error{
	a.mu.Lock();defer a.mu.Unlock()
	if a.state.Running{return errors.New("Zakończ sesję TFTP")}
	a.current=i;a.work=nil;a.uart.reset();a.state.TFTPReady=false;a.state.TransferComplete=false;a.state.TFTPMode="";a.state.Image=&i.info;a.state.Comparison=nil;a.state.Done=0;a.state.Total=i.info.Size;a.state.Log=nil
	a.state.Status=i.info.Guide
	return nil
}
func(a *app)start(index int,mode,sha string,localConfirmed bool)error{
	a.mu.Lock()
	if a.state.Running{a.mu.Unlock();return errors.New("Sesja TFTP już działa")}
	selection,e:=selectTransfer(a.current,mode,sha,localConfirmed)
	if e!=nil{a.mu.Unlock();return e}
	ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);a.cancel=cancel
	a.uart.reset();a.state.TFTPReady=false;a.state.TransferComplete=false;a.state.TFTPMode=mode;a.state.Running=true;a.state.Done=0;a.state.Total=len(selection.Data);a.state.Status="Konfiguruję wybraną kartę..."
	a.state.Log=nil
	a.mu.Unlock()
	go func(){
		defer cancel()
		defer func(){a.mu.Lock();a.state.Running=false;a.state.TFTPReady=false;a.cancel=nil;a.mu.Unlock()}()
		cleanup,e:=prepareIP(index);if e!=nil{a.log("STOP: "+e.Error(),-1);return}
		defer func(){if e:=cleanup();e!=nil{a.note("SPRAWDŹ IP: "+e.Error())}else{a.note("Sesja zakończona. Dodane IP usunięto; istniejące ustawienia zachowano.")}}()
		if ctx.Err()!=nil{return}
		bind:=net.ParseIP("192.168.1.88")
		c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:bind,Port:69});if e!=nil{a.log("STOP UDP 69: "+e.Error()+". Zamknij Tftpd64/32 lub inny serwer i sprawdź adres karty.",-1);return}
		if selection.Diagnostic{
			a.log("TEST UDP 69 GOTOWE. Nasłuchuję RRQ; żaden firmware nie zostanie wysłany.",0)
			e=observeRequests(ctx,c,a.log)
			if ctx.Err()!=nil{a.log("Test nasłuchu zakończony.",-1)}else if e!=nil{a.log("STOP test: "+e.Error(),-1)}
			return
		}
		if mode=="stock-local"{a.note("Własny fabryczny BIN: potwierdzenie użytkownika, SHA-256 "+sha+". Dane bez zmian; podpis sprawdza router.")}
		a.mu.Lock();a.state.TFTPReady=true;a.mu.Unlock()
		a.log("GOTOWE 192.168.1.88:69. Oczekuję RRQ "+selection.Name+" od 192.168.1.1.",0)
		e=serve(ctx,c,net.ParseIP("192.168.1.1"),selection.Name,selection.Data,a.log)
		a.mu.Lock();a.state.TFTPReady=false;a.state.TransferComplete=e==nil;a.mu.Unlock()
		if e!=nil{if ctx.Err()==nil{a.log("STOP transfer: "+e.Error(),-1)}else{a.log("Nasłuch anulowany / upłynął czas.",-1)};return}
		a.log("ACK końcowy odebrany. Transfer zakończony. Akceptację i rozruch sprawdź przez UART / panel. Nie wyłączaj zasilania w trakcie zapisu.",len(selection.Data))
		<-ctx.Done()
	}()
	return nil
}
func(a *app)stop(){a.mu.Lock();defer a.mu.Unlock();if a.cancel!=nil{a.cancel()}}
func respond(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");_ = json.NewEncoder(w).Encode(v)}
func problem(w http.ResponseWriter,e error){w.WriteHeader(http.StatusBadRequest);respond(w,map[string]string{"error":e.Error()})}
func (a *app) handler(host,prefix string)http.Handler{
	mux:=http.NewServeMux()
	mux.HandleFunc("GET "+prefix+"/",func(w http.ResponseWriter,r *http.Request){if r.URL.Path!=prefix+"/"{http.NotFound(w,r);return};w.Header().Set("Content-Type","text/html; charset=utf-8");fmt.Fprint(w,page)})
	mux.HandleFunc("GET "+prefix+"/status",func(w http.ResponseWriter,r *http.Request){respond(w,a.snapshot())})
	mux.HandleFunc("GET "+prefix+"/nics",func(w http.ResponseWriter,r *http.Request){n,e:=interfaces();if e!=nil{problem(w,e);return};respond(w,n)})
	mux.HandleFunc("POST "+prefix+"/clear",func(w http.ResponseWriter,r *http.Request){
		a.mu.Lock();defer a.mu.Unlock();if a.state.Running{problem(w,errors.New("Zakończ sesję TFTP"));return};a.current=nil;a.work=nil;a.uart.reset();a.state.TFTPReady=false;a.state.TransferComplete=false;a.state.TFTPMode="";a.state.Image=nil;a.state.Comparison=nil;a.state.Total=0;a.state.Done=0;a.state.Status="Wybierz plik";a.state.Log=nil;respond(w,a.state)
	})
	mux.HandleFunc("POST "+prefix+"/select",func(w http.ResponseWriter,r *http.Request){
		b,e:=readLimited(http.MaxBytesReader(w,r.Body,maxImage),maxImage)
		if e!=nil{problem(w,e);return}
		i,e:=makeImage(b,a.catalog);if e==nil{e=a.selectImage(i)}
		if e!=nil{problem(w,e);return};respond(w,i.info)
	})
	mux.HandleFunc("POST "+prefix+"/compare",func(w http.ResponseWriter,r *http.Request){
		a.mu.Lock();ref:=a.current;running:=a.state.Running;a.mu.Unlock()
		if ref==nil||running{problem(w,errors.New("Najpierw wybierz obraz referencyjny; zakończ transfer TFTP"));return}
		b,e:=readLimited(http.MaxBytesReader(w,r.Body,maxImage),maxImage)
		if e!=nil{problem(w,e);return}
		candidate,e:=makeImage(b,a.catalog);if e!=nil{problem(w,e);return}
		result:=compareImages(ref,candidate)
		a.mu.Lock();defer a.mu.Unlock()
		if a.current!=ref||a.state.Running{problem(w,errors.New("Obraz referencyjny lub stan sesji zmienił się"));return}
		a.state.Comparison=&result
		respond(w,result)
	})
	mux.HandleFunc("GET "+prefix+"/report",func(w http.ResponseWriter,r *http.Request){
		a.mu.Lock();i:=a.state.Image;comp:=a.state.Comparison;a.mu.Unlock()
		if i==nil{problem(w,errors.New("Wybierz obraz do analizy"));return}
		w.Header().Set("Content-Type","application/json; charset=utf-8");w.Header().Set("Content-Disposition","attachment; filename=p5-image-report.json")
		enc:=json.NewEncoder(w);enc.SetIndent("","  ");_ = enc.Encode(struct{Image *imageInfo; Comparison *comparisonReport}{i,comp})
	})
	mux.HandleFunc("GET "+prefix+"/prepare",func(w http.ResponseWriter,r *http.Request){
		a.mu.Lock();i:=a.current;a.mu.Unlock()
		if i==nil||!i.info.Trusted{problem(w,errors.New("Najpierw wybierz sprawdzony obraz"));return}
		w.Header().Set("Content-Type","application/octet-stream");w.Header().Set("Content-Disposition","attachment; filename=\""+i.info.Name+"\"")
		http.ServeContent(w,r,i.info.Name,time.Time{},bytes.NewReader(i.data))
	})
	mux.HandleFunc("POST "+prefix+"/start",func(w http.ResponseWriter,r *http.Request){
		var req struct{Index int;Mode,SHA string;Confirmed,LocalConfirmed bool}
		if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&req);e!=nil||!req.Confirmed||req.Index<=0{problem(w,errors.New("Wybierz kartę i potwierdź izolowane połączenie oraz właściwy tryb"));return}
		if e:=a.start(req.Index,req.Mode,req.SHA,req.LocalConfirmed);e!=nil{problem(w,e);return};respond(w,a.snapshot())
	})
	mux.HandleFunc("POST "+prefix+"/stop",func(w http.ResponseWriter,r *http.Request){a.stop();respond(w,a.snapshot())})
	mux.HandleFunc("POST "+prefix+"/exit",func(w http.ResponseWriter,r *http.Request){a.stop();respond(w,map[string]bool{"ok":true});go func(){time.Sleep(250*time.Millisecond);a.exit()}()})
	mux.HandleFunc("POST "+prefix+"/panel",func(w http.ResponseWriter,r *http.Request){
		var req struct{IP string}
		if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&req);e!=nil{problem(w,e);return}
		ip:=net.ParseIP(req.IP);if ip==nil||ip.To4()==nil||!ip.IsPrivate()||ip.String()!=req.IP{problem(w,errors.New("Podaj prywatny adres IPv4 P5"));return}
		client:=&http.Client{Timeout:4*time.Second,Transport:&http.Transport{Proxy:nil},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
		res,e:=client.Get("http://"+ip.String()+"/");if e!=nil{problem(w,e);return};res.Body.Close()
		respond(w,map[string]string{"message":fmt.Sprintf("HTTP %d z %s. Potwierdź model i typ panelu w przeglądarce.",res.StatusCode,ip)})
	})
	a.installUART(mux,prefix)
	a.installWorkbench(mux,prefix)
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.Host!=host||!strings.HasPrefix(r.URL.Path,prefix+"/"){http.NotFound(w,r);return}
		if origin:=r.Header.Get("Origin");origin!=""&&origin!="http://"+host{http.Error(w,"Origin denied",403);return}
		w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
		w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("X-Frame-Options","DENY")
		w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src data:; form-action 'none'; frame-ancestors 'none'; base-uri 'none'")
		mux.ServeHTTP(w,r)
	})
}
func browse(url string){
	var c *exec.Cmd
	switch runtime.GOOS{case "windows":c=exec.Command("rundll32.exe","url.dll,FileProtocolHandler",url);case "darwin":c=exec.Command("open",url);default:c=exec.Command("xdg-open",url)}
	_ = c.Start()
}
func main(){
	cat,e:=entries();if e!=nil{log.Fatal(e)}
	ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt);defer stop()
	secret:=make([]byte,24);if _,e=rand.Read(secret);e!=nil{log.Fatal(e)}
	prefix:="/s/"+hex.EncodeToString(secret)
	l,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{log.Fatal(e)}
	host:=l.Addr().String()
	a:=&app{catalog:cat,exit:stop,state:report{Status:"Wybierz plik z paczki lub oryginalny R21."}}
	server:=&http.Server{Handler:a.handler(host,prefix),ReadHeaderTimeout:5*time.Second,IdleTimeout:30*time.Second}
	go func(){if e:=server.Serve(l);e!=nil&&!errors.Is(e,http.ErrServerClosed){log.Print(e);stop()}}()
	url:="http://"+host+prefix+"/";fmt.Println("Cudy P5 AIO Go 2.1 RC3 | panel lokalny\n"+url+"\nZamknij przez przycisk Zakończ lub Ctrl+C.")
	if len(os.Args)==2{
		if f,e:=os.Open(os.Args[1]);e==nil{b,err:=readLimited(f,maxImage);f.Close();if err==nil{if i,err:=makeImage(b,cat);err==nil{_ = a.selectImage(i)}else{a.log(err.Error(),-1)}}}
	}
	browse(url);<-ctx.Done();a.stop();a.uart.disconnect()
	// Give the worker time to remove only its own temporary address.
	for start:=time.Now();a.snapshot().Running&&time.Since(start)<15*time.Second;{time.Sleep(100*time.Millisecond)}
	t,cancel:=context.WithTimeout(context.Background(),2*time.Second);defer cancel();_ = server.Shutdown(t)
}
