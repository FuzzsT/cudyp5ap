package main
import (
 "context"
 "crypto/sha256"
 "crypto/tls"
 "fmt"
 "html"
 "io"
 "net"
 "net/http"
 "regexp"
 "strings"
 "time"
 "unicode"
)
var titleRE=regexp.MustCompile("(?is)<title(?:\\s[^>]*)?>(.*?)</title\\s*>")
func cleanTitle(s string) string {
 s=strings.Join(strings.Fields(strings.Map(func(r rune) rune {if unicode.IsControl(r){return ' '};return r},html.UnescapeString(s)))," ")
 a:=[]rune(s);if len(a)>100{return string(a[:100])};return s
}
func panelTitle(b []byte)string{
 m:=titleRE.FindSubmatch(b);if len(m)<2{return ""};return cleanTitle(string(m[1]))
}
func panelType(title string) string{
 s:=strings.ToLower(title)
 switch {
 case strings.Contains(s,"web recovery")||strings.Contains(s,"u-boot"):return "mozliwe Web Recovery"
 case strings.Contains(s,"openwrt")||strings.Contains(s,"luci"):return "mozliwe OpenWrt"
 case strings.Contains(s,"cudy"):return "mozliwy stock Cudy"
 default:return "typ niepotwierdzony"
 }
}
type webResult struct{Status,Title string}
func httpProbe(ctx context.Context,dial *net.Dialer,url string)webResult{
 tr:=&http.Transport{DialContext:dial.DialContext,DisableKeepAlives:true}
 defer tr.CloseIdleConnections()
 c:=http.Client{Transport:tr,Timeout:3*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 req,e:=http.NewRequestWithContext(ctx,"GET",url,nil);if e!=nil{return webResult{}}
 r,e:=c.Do(req);if e!=nil{return webResult{}}
 defer r.Body.Close()
 b,_:=io.ReadAll(io.LimitReader(r.Body,32768))
 return webResult{r.Status,panelTitle(b)}
}
func tlsProbe(ctx context.Context,dial *net.Dialer,addr string)string{
 // Diagnostic handshake only. No HTTP request, credentials or trusted identity claim.
 raw,e:=dial.DialContext(ctx,"tcp4",addr);if e!=nil{return "-"};defer raw.Close()
 _=raw.SetDeadline(time.Now().Add(2*time.Second))
 c:=tls.Client(raw,&tls.Config{InsecureSkipVerify:true,MinVersion:tls.VersionTLS12})
 if e=c.HandshakeContext(ctx);e!=nil{return "TCP OK (TLS niepotwierdzony)"}
 state:=c.ConnectionState()
 if len(state.PeerCertificates)==0{return "TLS OK (brak certyfikatu)"}
 fp:=sha256.Sum256(state.PeerCertificates[0].Raw)
 return fmt.Sprintf("TLS OK, cert SHA256 %x (bez weryfikacji zaufania)",fp)
}
func sshProbe(ctx context.Context,dial *net.Dialer,addr string)string{
 c,e:=dial.DialContext(ctx,"tcp4",addr);if e!=nil{return "-"};defer c.Close()
 _=c.SetReadDeadline(time.Now().Add(time.Second))
 // Read the public protocol greeting only. No authentication or commands.
 b:=make([]byte,256);n,_:=c.Read(b)
 if n>0&&strings.HasPrefix(string(b[:n]),"SSH-"){return "SSH banner "+cleanTitle(strings.SplitN(string(b[:n]),"\n",2)[0])}
 return "TCP 22 OK (protokol niepotwierdzony)"
}
func adminProbe(ctx context.Context,t target)string{
 dial:= &net.Dialer{Timeout:1200*time.Millisecond, LocalAddr:&net.TCPAddr{IP:net.ParseIP(t.source)}}
 a:=make(chan webResult,1);b:=make(chan string,1);c:=make(chan string,1)
 go func(){a<-httpProbe(ctx,dial,"http://"+t.ip+"/")}()
 go func(){b<-tlsProbe(ctx,dial,net.JoinHostPort(t.ip,"443"))}()
 go func(){c<-sshProbe(ctx,dial,net.JoinHostPort(t.ip,"22"))}()
 web,https,ssh:=<-a,<-b,<-c
 status:=web.Status;if status==""{status="-"}
 title:="";if web.Title!=""{title=fmt.Sprintf(" | title=%q | %s",web.Title,panelType(web.Title))}
 return fmt.Sprintf("%s (z %s) | ARP %s | HTTP %s%s | HTTPS %s | SSH %s",t.ip,t.source,arp(t.source,t.ip),status,title,https,ssh)
}
