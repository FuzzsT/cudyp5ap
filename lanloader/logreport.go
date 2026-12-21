package main

import (
 "bufio"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
)

const maxLogBytes int64 = 4*1024*1024
const maxLogFiles = 200

type logReport struct{
 Lines,StockRRQ,ELFRRQ,OtherRRQ,Blocked,Ack,SignatureMention,NoRRQ,UDP6666,Errors int
 ELFWaiting,PostAckEarly,PostAckStock,PostAckELF,PostAckOther int
 MonitorSummaries int
 PanelSummary string
 TransferAudit string
 TransferStart string
 Selected string
}

// Parse the actual filename, not the name in "(oczekiwano ...)".
var rrqQuoted=regexp.MustCompile(`(?i)\brrq od [^: ]+:\s*"([^"]+)"`)
var rrqDirect=regexp.MustCompile(`(?i)\brrq ([^ ]+) od [^ ]+`)
var postSummary=regexp.MustCompile(`(?i)wczesne rrq: (\d+) \| późniejsze recovery\.bin: (\d+) \| elf: (\d+) \| inne: (\d+)`)

func requestedName(line string)string{
 if m:=rrqQuoted.FindStringSubmatch(line);len(m)>1{return strings.ToLower(m[1])}
 if m:=rrqDirect.FindStringSubmatch(line);len(m)>1&&strings.ToLower(m[1])!="od"{return strings.ToLower(m[1])}
 if strings.Contains(line,"recovery.bin; elf nie wys")&&(strings.Contains(line,"żąda")||strings.Contains(line,"zada")){return stockName}
 return ""
}

func scanLog(reader io.Reader)(logReport,error){
 var r logReport
 s:=bufio.NewScanner(io.LimitReader(reader,maxLogBytes+1))
 s.Buffer(make([]byte,4096),256*1024)
 for s.Scan(){
  r.Lines++
  line:=strings.ToLower(s.Text())
  if i:=strings.Index(line,"wybrano ");i>=0{r.Selected=s.Text()[i:]}
  if i:=strings.Index(line,"test panelu ");i>=0&&(strings.Contains(line,"odpowiedzi http:")||strings.Contains(line,"otwarte tcp 443:")){r.PanelSummary=s.Text()[i:]}
  if i:=strings.Index(line,"audyt tftp start");i>=0{r.TransferStart=s.Text()[i:]}
  for _,status:=range []string{"zgodny","niepelny","roznica"}{if i:=strings.Index(line,"audyt tftp "+status);i>=0{r.TransferAudit=s.Text()[i:]}}
  name:=requestedName(line)
  if name!=""{
   switch name{case stockName:r.StockRRQ++;case strings.ToLower(ramName):r.ELFRRQ++;default:r.OtherRRQ++}
   if strings.Contains(line,"wczesne po ack rrq"){r.PostAckEarly++
   }else if strings.Contains(line,"po ack rrq"){
    switch name{case stockName:r.PostAckStock++;case strings.ToLower(ramName):r.PostAckELF++;default:r.PostAckOther++}
   }
  }
  if strings.Contains(line,"monitor po ack") {
   if m:=postSummary.FindStringSubmatch(line);len(m)==5{
    r.PostAckEarly,_=strconv.Atoi(m[1]);r.PostAckStock,_=strconv.Atoi(m[2]);r.PostAckELF,_=strconv.Atoi(m[3]);r.PostAckOther,_=strconv.Atoi(m[4]);r.MonitorSummaries++
   }
  }
  if strings.Contains(line,"recovery.bin")&&(strings.Contains(line,"elf nie wyslano")||strings.Contains(line,"elf nie wysłano"))&&strings.Contains(line,"nadal czekam"){r.ELFWaiting++
  }else if strings.Contains(line,"recovery.bin")&&(strings.Contains(line,"zablokowane:")||strings.Contains(line,"elf nie wyslano")||strings.Contains(line,"elf nie wysłano")||strings.Contains(line,"nie elf. nie wyslano")){r.Blocked++}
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
 if r.Selected!=""{fmt.Fprintln(&b,r.Selected)}
 if r.PanelSummary!=""{fmt.Fprintln(&b,r.PanelSummary)}
 if r.TransferStart!=""{fmt.Fprintln(&b,r.TransferStart)}
 if r.TransferAudit!=""{fmt.Fprintln(&b,r.TransferAudit)}
 fmt.Fprintf(&b,"Linie: %d | RRQ recovery.bin: %d | RRQ ELF: %d | inne RRQ: %d\n",r.Lines,r.StockRRQ,r.ELFRRQ,r.OtherRRQ)
 fmt.Fprintf(&b,"Zablokowany ELF: %d | koncowy ACK: %d | wzmianki Invalid signature: %d | brak RRQ: %d | odebrane UDP 6666: %d | komunikaty STOP/ERROR: %d\n",r.Blocked,r.Ack,r.SignatureMention,r.NoRRQ,r.UDP6666,r.Errors)
 if r.Blocked>0{b.WriteString("WYNIK: P5 zada recovery.bin; proba ELF zostala zatrzymana.\n")}
 if r.ELFWaiting>0{fmt.Fprintf(&b,"ELF: %d zadania recovery.bin pominiete; nasluch ELF kontynuowano.\n",r.ELFWaiting)}
 if r.MonitorSummaries>0||r.PostAckEarly+r.PostAckStock+r.PostAckELF+r.PostAckOther>0{
  fmt.Fprintf(&b,"PO ACK: wczesne RRQ=%d; pozniejsze recovery.bin=%d, ELF=%d, inne=%d.\n",r.PostAckEarly,r.PostAckStock,r.PostAckELF,r.PostAckOther)
  if r.PostAckStock>0{b.WriteString("P5 ponawia zadanie recovery.bin po transferze; mozliwe pozostanie/powrot do recovery. Nie dowodzi bledu podpisu.\n")}
  if r.MonitorSummaries==0{b.WriteString("Brak koncowego podsumowania monitora; dane moga byc niepelne.\n")}
 }
 if r.StockRRQ>0{b.WriteString("LAN: odebrano zadanie recovery.bin. Nie jest to potwierdzenie autoryzacji lub flashowania.\n")}
 if r.ELFRRQ>0{b.WriteString("LAN: odebrano zadanie nazwy ELF. Nie potwierdza wykonania bootelf.\n")}
 if r.Ack>0{b.WriteString("TFTP: odnotowano koncowy ACK. Akceptacja obrazu i uruchomienie nadal niepotwierdzone.\n")}
 if r.SignatureMention>0{b.WriteString("W logu jest wzmianka Invalid signature; sprawdz jej kontekst i komunikat routera.\n")}
 if r.NoRRQ>0{b.WriteString("Co najmniej jedna sesja zglosila brak RRQ.\n")}
 if r.StockRRQ+r.ELFRRQ+r.OtherRRQ+r.Blocked+r.Ack+r.NoRRQ==0&&r.PanelSummary==""{b.WriteString("BRAK ROZPOZNANEGO WYNIKU: sprawdz pelny log.\n")}
 return b.String()
}

func runLogReport(args []string)error{
 dir:="."
 copyRequested:=len(args)>0&&args[0]=="--copy"
 if copyRequested{args=args[1:]}
 if len(args)>1{return fmt.Errorf("Podaj jeden folder z logami P5-LAN*.log")}
 if len(args)==1{dir=args[0]}
 entries,e:=os.ReadDir(dir);if e!=nil{return e}
 var out strings.Builder
 out.WriteString("CUDY P5 LAN LOADER 2.1 — RAPORT LOKALNY\n")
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
 if copyRequested{if e:=copyReport(out.String());e!=nil{return fmt.Errorf("Raport zapisano, ale nie skopiowano: %w",e)};fmt.Println("Raport skopiowany. Przejdz do okna rozmowy i nacisnij Ctrl+V.")}
 fmt.Println("Aby udostepnic wynik, skopiuj tresc raportu i wklej ja do rozmowy (Ctrl+V).")
 return nil
}
