package main

import (
 "context"
 "fmt"
 "net"
 "time"
)

const postAckWindow=120*time.Second
const postAckGrace=2*time.Second

type postAckStats struct{ Early,Stock,ELF,Other int }

// No DATA, ERROR or other packets are transmitted here. Keep the existing
// socket/address, lock to the client that completed the transfer, and record
// follow-up RRQ. Early messages may have been queued during the transfer.
func observePostAck(parent context.Context, listener *net.UDPConn, peer net.IP, duration,grace time.Duration, events eventFunc)(postAckStats,error){
 var stats postAckStats
 if peer==nil{return stats,fmt.Errorf("Nieznany klient transferu")}
 start:=time.Now()
 ctx,cancel:=context.WithTimeout(parent,duration);defer cancel()
 buf:=make([]byte,2048)
 var lastNote time.Time
 for{
  if parent.Err()!=nil{return stats,parent.Err()}
  if ctx.Err()!=nil{return stats,nil}
  deadline:=time.Now().Add(250*time.Millisecond)
  if end,ok:=ctx.Deadline();ok&&end.Before(deadline){deadline=end}
  if e:=listener.SetReadDeadline(deadline);e!=nil{return stats,e}
  n,from,e:=listener.ReadFromUDP(buf)
  if e!=nil{
   if ne,ok:=e.(net.Error);ok&&ne.Timeout(){continue}
   return stats,e
  }
  if parent.Err()!=nil{return stats,parent.Err()}
  if ctx.Err()!=nil{return stats,nil}
  name,ok:=parseRRQ(buf[:n]);if !ok||!from.IP.Equal(peer){continue}
  early:=time.Since(start)<grace
  if early{stats.Early++}else{switch name{case stockName:stats.Stock++;case ramName:stats.ELF++;default:stats.Other++}}
  if time.Since(lastNote)>=time.Second{
   label:="PO ACK RRQ"
   if early{label="WCZESNE PO ACK RRQ"}
   events(fmt.Sprintf("%s od %s: %q — tylko obserwacja, 0 B wysłanych.",label,from.IP,name),-1)
   lastNote=time.Now()
  }
 }
}

func postAckSummary(s postAckStats,e error)string{
 state:="zakończony"
 if e!=nil{state="przerwany: "+e.Error()}
 return fmt.Sprintf("MONITOR PO ACK %s | wczesne RRQ: %d | późniejsze recovery.bin: %d | ELF: %d | inne: %d | nie wysłano ponownie pliku; wynik instalacji niepotwierdzony.",state,s.Early,s.Stock,s.ELF,s.Other)
}
