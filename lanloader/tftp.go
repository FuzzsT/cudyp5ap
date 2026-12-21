package main

import (
	"bytes"
	"context"
 "crypto/sha256"
 "hash/crc32"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

func parseRRQ(p []byte)(string,bool) {
	if len(p)<10||len(p)>512||p[0]!=0||p[1]!=1||p[len(p)-1]!=0{return "",false}
	fields:=bytes.Split(p[2:len(p)-1],[]byte{0})
	if len(fields)<2||len(fields)%2!=0||!strings.EqualFold(string(fields[1]),"octet"){return "",false}
	for _,f:=range fields{if len(f)==0{return "",false};for _,c:=range f{if c<32||c>126{return "",false}}}
	return string(fields[0]),true
}
func rrq(p []byte)(string,bool){
	name,ok:=parseRRQ(p);return name,ok&&(name==stockName||name==ramName)
}

type eventFunc func(string,int)
func transfer(ctx context.Context, bind net.IP, peer *net.UDPAddr, data []byte, update eventFunc)error{
	if len(data)>maxTFTPImage{return errors.New("Obraz przekracza limit TFTP 16-bit block")}
	c,e:=net.DialUDP("udp4",&net.UDPAddr{IP:bind},peer);if e!=nil{return e}
	defer c.Close()
	finished:=make(chan struct{});defer close(finished)
 go func(){select{case <-ctx.Done():c.Close();case <-finished:}}()
	packet:=make([]byte,516);packet[1]=3
 started:=time.Now()
 sha:=sha256.New()
 crc:=crc32.NewIEEE()
 expectedSHA:=digest(data)
 expectedCRC:=crc32.ChecksumIEEE(data)
 confirmed,blocks,retries,datagrams:=0,0,0,0
 complete:=false
 update(fmt.Sprintf("AUDYT TFTP START | %d B | SHA256=%s | CRC32=%08x",len(data),expectedSHA,expectedCRC),-1)
 defer func(){
  result:="NIEPELNY"
  actualSHA:=fmt.Sprintf("%x",sha.Sum(nil))
  if complete&&confirmed==len(data)&&actualSHA==expectedSHA&&crc.Sum32()==expectedCRC{result="ZGODNY"}else if complete{result="ROZNICA"}
  elapsed:=time.Since(started)
  update(fmt.Sprintf("AUDYT TFTP %s | ACK=%d/%d B | bloki=%d | datagramy=%d | ponowienia=%d | czas=%s | SHA256=%s | CRC32=%08x | podpis/zapis NAND niepotwierdzone",result,confirmed,len(data),blocks,datagrams,retries,elapsed.Round(time.Millisecond),actualSHA,crc.Sum32()),-1)
 }()

	ack:=make([]byte,516)
	for offset,id:=0,1;;id++{
		if e=ctx.Err();e!=nil{return e}
		count:=len(data)-offset;if count>512{count=512}
		binary.BigEndian.PutUint16(packet[2:4],uint16(id));copy(packet[4:],data[offset:offset+count])
		ok:=false
		for attempt:=0;attempt<5&&!ok;attempt++{
			if attempt>0{retries++}
            if _,e=c.Write(packet[:4+count]);e!=nil{return e}
            datagrams++
			deadline:=time.Now().Add(1500*time.Millisecond);_ = c.SetReadDeadline(deadline)
			for{
				n,e:=c.Read(ack);if e!=nil{if ctx.Err()!=nil{return ctx.Err()};if v,yes:=e.(net.Error);yes&&v.Timeout(){break};return e}
				if n>=4&&ack[0]==0&&ack[1]==5{return fmt.Errorf("TFTP ERROR %d",binary.BigEndian.Uint16(ack[2:4]))}
				if n==4&&ack[0]==0&&ack[1]==4&&binary.BigEndian.Uint16(ack[2:4])==uint16(id){ok=true;break}
			}
		}
		if !ok{return fmt.Errorf("Brak ACK bloku %d",id)}
		// Only count each payload once, after its matching ACK.
        _,_=sha.Write(packet[4:4+count])
        _,_=crc.Write(packet[4:4+count])
        confirmed+=count
        blocks++
        offset+=count
        if id%2048==0{
         update(fmt.Sprintf("AUDYT TFTP POSTEP | blok=%d | ACK=%d/%d B | ponowienia=%d",id,confirmed,len(data),retries),-1)
        }
        if id%64==0||count<512{update("",offset)}
		if count<512{complete=true;return nil}
	}
}
func peerAllowed(expected,actual net.IP)bool{
 if expected!=nil{return actual.Equal(expected)}
 _,e:=peerAddress(actual.String())
 return e==nil
}

var errStockRecoveryRequested=errors.New("P5 prosi o recovery.bin: tryb fabryczny RESET/TFTP, nie ELF. Nie wyslano pliku.")
func serve(ctx context.Context, listener *net.UDPConn, expected net.IP, name string, data []byte, events eventFunc)error{
 return serveWithPolicy(ctx,listener,expected,name,data,events,false)
}
func serveWithPolicy(ctx context.Context, listener *net.UDPConn, expected net.IP, name string, data []byte, events eventFunc, stopOnStock bool)error{
	defer listener.Close()
	_,e:=receiveOne(ctx,listener,expected,name,data,events,stopOnStock)
	return e
}

// receiveOne leaves the listening socket open for passive post-ACK monitoring.
func receiveOne(ctx context.Context, listener *net.UDPConn, expected net.IP, name string, data []byte, events eventFunc, stopOnStock bool)(net.IP,error){
 peer,_,e:=receiveSelected(ctx,listener,expected,map[string][]byte{name:data},events,stopOnStock,nil)
 return peer,e
}

// receiveSelected dispatches exactly one approved payload by an exact RRQ name.
// A second RRQ after completion is observed, never automatically transferred.
func receiveSelected(ctx context.Context, listener *net.UDPConn, expected net.IP, payloads map[string][]byte, events eventFunc, stopOnStock bool, selected func(string,int))(net.IP,string,error){
 buf:=make([]byte,2048)
 var lastReject time.Time
 for{
  if e:=ctx.Err();e!=nil{return nil,"",e}
  _=listener.SetReadDeadline(time.Now().Add(250*time.Millisecond))
  n,peer,e:=listener.ReadFromUDP(buf)
  if e!=nil{
   if ctx.Err()!=nil{return nil,"",ctx.Err()}
   if ne,ok:=e.(net.Error);ok&&ne.Timeout(){continue}
   return nil,"",e
  }
  if ctx.Err()!=nil{return nil,"",ctx.Err()}
  request,ok:=parseRRQ(buf[:n])
  if !ok||!peerAllowed(expected,peer.IP){continue}
  data,available:=payloads[request]
  if !available||(request!=stockName&&request!=ramName)||len(data)==0{
   if request==stockName&&payloads[ramName]!=nil&&stopOnStock{return nil,"",errStockRecoveryRequested}
   if time.Since(lastReject)>time.Second{
    if request==stockName&&payloads[ramName]!=nil{
     events(fmt.Sprintf("P5 %s żąda recovery.bin; ELF NIE wysłano. Nadal czekam na %s.",peer.IP,ramName),-1)
    }else{
     events(fmt.Sprintf("RRQ od %s: %q — brak uzbrojonego obrazu dla tej nazwy. 0 B; nadal czekam.",peer.IP,request),-1)
    }
    lastReject=time.Now()
   }
   continue
  }
  if selected!=nil{selected(request,len(data))}
  events("RRQ "+request+" od "+peer.IP.String(),0)
  bind:=listener.LocalAddr().(*net.UDPAddr).IP
  return append(net.IP(nil),peer.IP...),request,transfer(ctx,bind,peer,data,events)
 }
}

// observeRequests is a passive single-result test. It sends no datagrams.
func observeRequests(ctx context.Context, listener *net.UDPConn, expected net.IP, events eventFunc) error {
 defer listener.Close()
 go func(){<-ctx.Done();listener.Close()}()
 buf:=make([]byte,2048)
 for{
  n,peer,e:=listener.ReadFromUDP(buf)
  if e!=nil{if ctx.Err()!=nil{return ctx.Err()};return e}
  if ctx.Err()!=nil{return ctx.Err()}
  name,ok:=parseRRQ(buf[:n])
  if !ok||!peerAllowed(expected,peer.IP){continue}
  events(fmt.Sprintf("TEST LAN: PASS — RRQ od %s: %q; wysłano 0 B.",peer.IP,name),-1)
  if name==stockName{
   events("P5 żąda recovery.bin (fabryczny tryb RESET/TFTP). Test nie potwierdza akceptacji OpenWrt ani uruchomienia ELF.",-1)
  }else if name==ramName{
   events("P5 żąda nazwy ELF. Test nie potwierdza wykonania bootelf.",-1)
  }else{
   events("P5 żąda innej nazwy pliku. Zapisano ją w logu; nie wysłano firmware.",-1)
  }
  events("TEST LAN: PASS — zakończono nasłuch, firmware nie wysłano.",-1)
  return nil
 }
}

