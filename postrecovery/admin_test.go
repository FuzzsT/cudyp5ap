package main
import("testing";"net";"net/http";"net/http/httptest";"context";"strings";"time";"sync/atomic")
func TestPanelTitle(t *testing.T){
 if title:=panelTitle([]byte("<HTML><TITLE>Cudy &amp; Router</TITLE>"));title!="Cudy & Router"||panelType(title)!="mozliwy stock Cudy"{t.Fatal(title)}
 if panelType("U-Boot Web Recovery")!="mozliwe Web Recovery"||panelType("anything")!="typ niepotwierdzony"{t.Fatal("classification")}
 if len([]rune(cleanTitle(strings.Repeat("x",130))))!=100{t.Fatal("limit")}
}
func TestHTTPProbe(t *testing.T){
 var hits atomic.Int32
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){hits.Add(1);if r.URL.Path=="/redirect"{http.Redirect(w,r,"/other",302);return};_,_=w.Write([]byte("<title>Cudy</title>"))}))
 defer server.Close()
 dial:=&net.Dialer{Timeout:time.Second}
 r:=httpProbe(context.Background(),dial,server.URL)
 if r.Status!="200 OK"||r.Title!="Cudy"{t.Fatal(r)}
 r=httpProbe(context.Background(),dial,server.URL+"/redirect")
 if r.Status!="302 Found"||hits.Load()!=2{t.Fatal(r,hits.Load())}
}
func TestTLSProbe(t *testing.T){
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){t.Error("unexpected HTTPS request")}))
 defer server.Close()
 s:=tlsProbe(context.Background(),&net.Dialer{Timeout:time.Second},server.Listener.Addr().String())
 if !strings.HasPrefix(s,"TLS OK, cert SHA256"){t.Fatal(s)}
}
func TestSSHGreeting(t *testing.T){
 listener,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer listener.Close()
 done:=make(chan struct{})
 go func(){defer close(done);c,e:=listener.Accept();if e!=nil{return};defer c.Close();_,_=c.Write([]byte("SSH-2.0-TestServer\r\n"))}()
 s:=sshProbe(context.Background(),&net.Dialer{Timeout:time.Second},listener.Addr().String())
 <-done
 if s!="SSH banner SSH-2.0-TestServer"{t.Fatal(s)}
}
