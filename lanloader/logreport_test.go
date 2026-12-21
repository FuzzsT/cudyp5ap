package main

import (
 "strings"
 "testing"
)
func TestParseLANLog(t *testing.T){
 raw:=`2026/12/21 11:11:54 Nasluch pasywny UDP 6666 dla 192.168.1.119 (nie wysyla polecen)
2026/12/21 11:11:54 TEST RRQ od 192.168.1.119: "recovery.bin" — połączenie działa; NIE wysłano pliku
2026/12/21 11:11:59 TEST RRQ od 192.168.1.119: "recovery.bin" — połączenie działa; NIE wysłano pliku
ZABLOKOWANE: P5 żąda recovery.bin. Fabryczny tryb nie zażądał ELF. Nic nie wysłano.
`
 r,e:=scanLog(strings.NewReader(raw));if e!=nil||r.StockRRQ!=2||r.Blocked!=1||r.UDP6666!=0||r.Ack!=0{t.Fatal(r,e)}
 if !strings.Contains(renderLogReport(r),"proba ELF zostala zatrzymana"){t.Fatal("missing blocked result")}
}
func TestParseAckAndOtherSignals(t *testing.T){
 r,e:=scanLog(strings.NewReader("Koncowy ACK: transfer zakonczony. Akceptacja obrazu/boot ELF NIE zostaly potwierdzone.\nACK końcowy: transfer zakończony.\nInvalid signature\nUDP 6666 od 192.168.1.119: 6 B\nTEST LAN: BRAK RRQ\nTEST LAN: PASS — RRQ od 192.168.1.119: \"p5-ramtest-NOT-FOR-FLASH.elf\"; wysłano 0 B.\n"))
 if e!=nil||r.Ack!=2||r.SignatureMention!=1||r.UDP6666!=1||r.NoRRQ!=1||r.ELFRRQ!=1{t.Fatal(r,e)}
 if !strings.Contains(renderLogReport(r),"nadal niepotwierdzone"){t.Fatal("wrong ACK conclusion")}
}
func TestParseExplainerIsNotRRQ(t *testing.T){
 r,e:=scanLog(strings.NewReader("P5 żąda recovery.bin (fabryczny tryb RESET/TFTP). Test nie potwierdza akceptacji OpenWrt ani uruchomienia ELF.\nNASLUCH UDP 6666\n"))
 if e!=nil||r.StockRRQ!=0||r.UDP6666!=0||r.Blocked!=0{t.Fatal(r,e)}
}

func TestLogRequestedNotExpectedAndMonitor(t *testing.T){
 raw:=`RRQ od 192.168.1.119: "p5-ramtest-NOT-FOR-FLASH.elf" — odrzucono (oczekiwano 192.168.1.119 / recovery.bin)
RRQ od 192.168.1.119: "other.bin" — odrzucono (oczekiwano 192.168.1.119 / recovery.bin)
P5 192.168.1.119 żąda recovery.bin; ELF NIE wysłano. Nadal czekam na p5-ramtest-NOT-FOR-FLASH.elf.
ACK końcowy: transfer zakończony.
WCZESNE PO ACK RRQ od 192.168.1.119: "recovery.bin" — tylko obserwacja, 0 B wysłanych.
MONITOR PO ACK zakończony | wczesne RRQ: 2 | późniejsze recovery.bin: 4 | ELF: 1 | inne: 1 | nie wysłano ponownie pliku; wynik instalacji niepotwierdzony.
`
 r,e:=scanLog(strings.NewReader(raw))
 if e!=nil||r.StockRRQ!=2||r.ELFRRQ!=1||r.OtherRRQ!=1||r.Blocked!=0||r.ELFWaiting!=1||r.Ack!=1||r.PostAckEarly!=2||r.PostAckStock!=4||r.PostAckELF!=1||r.PostAckOther!=1||r.MonitorSummaries!=1{t.Fatal(r,e)}
 if !strings.Contains(renderLogReport(r),"Nie dowodzi bledu podpisu"){t.Fatal("missing cautious conclusion")}
}

func TestLogPanelOnly(t *testing.T){
 r,e:=scanLog(strings.NewReader("WYBRANO TEST PANELU — bez TFTP, bez firmware.\nTEST PANELU zakończony | sprawdzono: 3 | odpowiedzi HTTP: 1 | otwarte TCP 443: 0 | pominięto: 0 | wykrycie HTTP nie potwierdza instalacji ani podpisu.\n"))
 if e!=nil||r.PanelSummary==""||strings.Contains(renderLogReport(r),"BRAK ROZPOZNANEGO WYNIKU")||r.Ack!=0{t.Fatal(r,e)}
}
