package main

import (
 "context"
 "fmt"
 "io"
 "net"
 "net/http"
 "strings"
 "time"
)

type panelResult struct{
 HTTPStatus int
 Hint string
 HTTPSPort bool
}
func panelHint(body,location string)string{
 text:=strings.ToLower(body+" "+location)
 cudy:=strings.Contains(text,"cudy")
 luci:=strings.Contains(text,"/cgi-bin/luci")||strings.Contains(text,"luci-static")||strings.Contains(text,"openwrt")
 recovery:=strings.Contains(text,"u-boot")||strings.Contains(text,"web recovery")||strings.Contains(text,"firmware recovery")
 switch{
 case cudy&&luci:return "wzmianki Cudy i LuCI/OpenWrt (nie rozstrzyga wersji systemu)"
 case cudy:return "wzmianka Cudy w odpowiedzi"
 case recovery:return "wzmianka recovery/U-Boot w odpowiedzi"
 case luci:return "wzmianka LuCI/OpenWrt w odpowiedzi"
 default:return "odpowiedź HTTP bez jednoznacznego rozpoznania panelu"
 }
}
// No proxy, redirects, credentials or uploads. The caller supplies only fixed
// local addresses, and the connection is bound to the selected LAN source IP.
func readPanelHTTP(ctx context.Context,local net.IP,url string)(panelResult,error){
 var result panelResult
 dialer:=&net.Dialer{Timeout:1800*time.Millisecond,LocalAddr:&net.TCPAddr{IP:local}}
 transport:=&http.Transport{Proxy:nil,DialContext:dialer.DialContext,DisableKeepAlives:true,DisableCompression:true,MaxResponseHeaderBytes:32768,ResponseHeaderTimeout:2*time.Second}
 defer transport.CloseIdleConnections()
 client:=&http.Client{Transport:transport,Timeout:3*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,url,nil);if e!=nil{return result,e}
 req.Header.Set("User-Agent","Cudy-P5-LAN-Loader/2.0 (read-only)")
 req.Header.Set("Accept","text/html, */*;q=0.1")
 resp,e:=client.Do(req);if e!=nil{return result,e}
 defer resp.Body.Close()
 result.HTTPStatus=resp.StatusCode
 body,_:=io.ReadAll(io.LimitReader(resp.Body,65536))
 result.Hint=panelHint(string(body),resp.Header.Get("Location"))
 return result,nil
}

func probePanelHost(ctx context.Context,local,target net.IP)panelResult{
 addr:=target.String()
 result,_:=readPanelHTTP(ctx,local,"http://"+addr+"/")
 if ctx.Err()!=nil{return result}
 // TCP only on HTTPS: do not skip certificate validation or authenticate.
 dialer:=&net.Dialer{Timeout:1500*time.Millisecond,LocalAddr:&net.TCPAddr{IP:local}}
 conn,e:=dialer.DialContext(ctx,"tcp4",net.JoinHostPort(addr,"443"))
 if e==nil{result.HTTPSPort=true;conn.Close()}
 return result
}

type panelStats struct{HTTP,HTTPS,Skipped,Checked int}
func runPanelCheck(ctx context.Context,index int,events eventFunc)panelStats{
 groups:=[]struct{local string;hosts []string}{
  {"192.168.10.88",[]string{"192.168.10.1"}},
  {addrPC,[]string{"192.168.1.1","192.168.1.119"}},
 }
 var stats panelStats
 for _,g:=range groups{
  if ctx.Err()!=nil{break}
  local:=net.ParseIP(g.local)
  ips:=make([]net.IP,0,len(g.hosts))
  for _,host:=range g.hosts{ips=append(ips,net.ParseIP(host))}
  events("PANEL: przygotowanie tymczasowego "+g.local+"/24",-1)
  cleanup,e:=prepareAddress(index,local,ips)
  if e!=nil{stats.Skipped+=len(ips);events("PANEL POMINIĘTO "+g.local+": "+e.Error(),-1);continue}
  for _,ip:=range ips{
   if ctx.Err()!=nil{break}
   r:=probePanelHost(ctx,local,ip);stats.Checked++
   if r.HTTPStatus!=0{stats.HTTP++;events(fmt.Sprintf("PANEL HTTP %s: %d | %s",ip,r.HTTPStatus,r.Hint),-1)
   }else{events(fmt.Sprintf("PANEL HTTP %s: brak odpowiedzi w czasie testu",ip),-1)}
   if r.HTTPSPort{stats.HTTPS++;events("PANEL TCP 443 "+ip.String()+": otwarty (bez weryfikacji HTTPS)",-1)}
  }
  if e:=cleanup();e!=nil{events("PANEL: sprawdź adres karty: "+e.Error(),-1)}
 }
 return stats
}
func panelSummary(s panelStats,cancelled bool)string{
 state:="zakończony"
 if cancelled{state="anulowany"}
 return fmt.Sprintf("TEST PANELU %s | sprawdzono: %d | odpowiedzi HTTP: %d | otwarte TCP 443: %d | pominięto: %d | wykrycie HTTP nie potwierdza instalacji ani podpisu.",state,s.Checked,s.HTTP,s.HTTPS,s.Skipped)
}
