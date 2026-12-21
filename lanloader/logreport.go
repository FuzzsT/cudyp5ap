package main

import (
 "bufio"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)

const maxLogBytes int64 = 4*1024*1024
const maxLogFiles = 200

type logReport struct{
 Lines,StockRRQ,ELFRRQ,OtherRRQ,Blocked,Ack,SignatureMention,NoRRQ,UDP6666,Errors int
}

func scanLog(reader io.Reader)(logReport,error){
 var r logReport
 s:=bufio.NewScanner(io.LimitReader(reader,maxLogBytes+1))
 s.Buffer(make([]byte,4096),256*1024)
 for s.Scan(){
  r.Lines++
  line:=strings.ToLower(s.Text())
  // Match observed request messages, not general guidance or listener startup.
  isRequest:=strings.Contains(line,"rrq od ")||strings.Contains(line,"rrq recovery.bin od ")||strings.Contains(line,"rrq "+strings.ToLower(ramName)+" od ")
  if isRequest{
   switch{
   case strings.Contains(line,stockName):r.StockRRQ++
   case strings.Contains(line,strings.ToLower(ramName)):r.ELFRRQ++
   default:r.OtherRRQ++
   }
  }
  if strings.Contains(line,"recovery.bin")&&(strings.Contains(line,"zablokowane:")||strings.Contains(line,"elf nie wyslano")||strings.Contains(line,"elf nie wysłano")||strings.Contains(line,"nie elf. nie wyslano")){r.Blocked++}
  finalAck:=strings.Contains(line,"ack końcowy")||strings.Contains(line,"końcowy ack")||strings.Contains(line,"ack koncowy")||strings.Contains(line,"koncowy ack")
  if finalAck&&(strings.Contains(line,"transfer zakonczony")||strings.Contains(line,"transfer zakończony")){r.Ack++}
  if strings.Contains(line,"invalid signature"){r.SignatureMention++}
  if strings.Contains(line,"brak rrq"){r.NoRRQ++}
  if strings.Contains(line,"udp 6666 od "){r.UDP6666++}
  if strings.Contains(line,"stop:")||strings.Contains(line,"stop udp")||strings.Contains(line,"tftp error"){r.Errors++}
 }
 return r,s.Err()
}

func renderLogReport(r logReport)string{
 var b strings.Builder
 fmt.Fprintf(&b,"Linie: %d | RRQ recovery.bin: %d | RRQ ELF: %d | inne RRQ: %d\n",r.Lines,r.StockRRQ,r.ELFRRQ,r.OtherRRQ)
 fmt.Fprintf(&b,"Zablokowany ELF: %d | koncowy ACK: %d | wzmianki Invalid signature: %d | brak RRQ: %d | odebrane UDP 6666: %d | komunikaty STOP/ERROR: %d\n",r.Blocked,r.Ack,r.SignatureMention,r.NoRRQ,r.UDP6666,r.Errors)
 if r.Blocked>0{b.WriteString("WYNIK: P5 zada recovery.bin; proba ELF zostala zatrzymana.\n")}
 if r.StockRRQ>0{b.WriteString("LAN: odebrano zadanie recovery.bin. Nie jest to potwierdzenie autoryzacji lub flashowania.\n")}
 if r.ELFRRQ>0{b.WriteString("LAN: odebrano zadanie nazwy ELF. Nie potwierdza wykonania bootelf.\n")}
 if r.Ack>0{b.WriteString("TFTP: odnotowano koncowy ACK. Akceptacja obrazu i uruchomienie nadal niepotwierdzone.\n")}
 if r.SignatureMention>0{b.WriteString("W logu jest wzmianka Invalid signature; sprawdz jej kontekst i komunikat routera.\n")}
 if r.NoRRQ>0{b.WriteString("Co najmniej jedna sesja zglosila brak RRQ.\n")}
 if r.StockRRQ+r.ELFRRQ+r.OtherRRQ+r.Blocked+r.Ack+r.NoRRQ==0{b.WriteString("BRAK ROZPOZNANEGO WYNIKU: sprawdz pelny log.\n")}
 return b.String()
}

func runLogReport(args []string)error{
 dir:="."
 if len(args)>1{return fmt.Errorf("Podaj jeden folder z logami P5-LAN*.log")}
 if len(args)==1{dir=args[0]}
 entries,e:=os.ReadDir(dir);if e!=nil{return e}
 var out strings.Builder
 out.WriteString("CUDY P5 LAN LOADER 1.7 — RAPORT LOKALNY\n")
 out.WriteString("Raport rozpoznaje komunikaty programu. Nie weryfikuje bootloadera ani podpisu.\n\n")
 count:=0
 for _,entry:=range entries{
  name:=entry.Name()
  lower:=strings.ToLower(name)
  if !strings.HasPrefix(lower,"p5-lan-")||!strings.HasSuffix(lower,".log")||!entry.Type().IsRegular(){continue}
  count++
  if count>maxLogFiles{out.WriteString("Limit 200 plikow. Dalsze logi nie zostaly przeanalizowane.\n");break}
  fmt.Fprintf(&out,"=== %s ===\n",name)
  info,e:=entry.Info();if e!=nil||info.Size()>maxLogBytes{out.WriteString("Pominieto: nie mozna odczytac lub plik przekracza 4 MiB.\n\n");continue}
  file,e:=os.Open(filepath.Join(dir,name));if e!=nil{out.WriteString("Nie mozna otworzyc logu.\n\n");continue}
  r,e:=scanLog(file);file.Close()
  if e!=nil{out.WriteString("Blad odczytu; brak pelnego wyniku.\n\n");continue}
  out.WriteString(renderLogReport(r));out.WriteString("\n")
 }
 if count==0{return fmt.Errorf("Nie znaleziono P5-LAN*.log. Skopiuj logi do folderu programu lub przeciagnij folder na ANALIZUJ-LOGI.cmd")}
 f,e:=os.CreateTemp(dir,"P5-LAN-ANALIZA-*.txt");if e!=nil{return e}
 name:=f.Name()
 _,e=io.WriteString(f,out.String());ce:=f.Close()
 if e!=nil{return e};if ce!=nil{return ce}
 fmt.Print(out.String())
 fmt.Println("Zapisano:",name)
 return nil
}
