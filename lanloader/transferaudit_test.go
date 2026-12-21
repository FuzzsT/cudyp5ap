package main

import (
 "bytes"
 "context"
 "encoding/binary"
 "fmt"
 "hash/crc32"
 "net"
 "strings"
 "testing"
 "time"
)

func TestTransferAuditRetry(t *testing.T) {
 data:=bytes.Repeat([]byte{0x42},512)
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Second);defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
 var events []string
 done:=make(chan error,1)
 go func(){done<-transfer(ctx,loop,client.LocalAddr().(*net.UDPAddr),data,func(s string,_ int){events=append(events,s)})}()
 buf:=make([]byte,516)
 for i,want:=range []int{1,1,2}{
  _=client.SetReadDeadline(time.Now().Add(4*time.Second))
  n,peer,e:=client.ReadFromUDP(buf);if e!=nil{t.Fatal(e)}
  if n<4||int(binary.BigEndian.Uint16(buf[2:4]))!=want{t.Fatal("unexpected block",n,want)}
  if i==0{continue}
  if want==2&&n!=4{t.Fatal("missing empty final block")}
  ack:=[]byte{0,4,0,0};binary.BigEndian.PutUint16(ack[2:],uint16(want))
  if _,e=client.WriteToUDP(ack,peer);e!=nil{t.Fatal(e)}
 }
 if e=<-done;e!=nil{t.Fatal(e)}
 log:=strings.Join(events,"\n")
 for _,want:=range []string{"AUDYT TFTP ZGODNY","ACK=512/512 B","bloki=2","datagramy=3","ponowienia=1","SHA256="+digest(data),fmt.Sprintf("CRC32=%08x",crc32.ChecksumIEEE(data))}{
  if !strings.Contains(log,want){t.Fatalf("missing %s: %s",want,log)}
 }
 r,e:=scanLog(strings.NewReader(log));if e!=nil||!strings.Contains(renderLogReport(r),"AUDYT TFTP ZGODNY"){t.Fatal("audit absent in report",e)}
}

func TestTransferAuditIncomplete(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Second);defer cancel()
 loop:=net.ParseIP("127.0.0.1")
 client,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer client.Close()
 var events []string
 done:=make(chan error,1)
 go func(){done<-transfer(ctx,loop,client.LocalAddr().(*net.UDPAddr),[]byte("abc"),func(s string,_ int){events=append(events,s)})}()
 _=client.SetReadDeadline(time.Now().Add(3*time.Second))
 if _,_,e=client.ReadFromUDP(make([]byte,516));e!=nil{t.Fatal(e)}
 cancel()
 if e=<-done;e==nil{t.Fatal("expected cancelled transfer")}
 log:=strings.Join(events,"\n")
 if !strings.Contains(log,"AUDYT TFTP NIEPELNY | ACK=0/3 B")||strings.Contains(log,"AUDYT TFTP ZGODNY"){t.Fatal(log)}
}
