package main

import (
 "bufio"
 "context"
 "fmt"
 "io"
 "log"
 "os"
 "os/signal"
 "strconv"
)
func runPanelCLI(r *bufio.Reader)error{
 nics,e:=interfaces();if e!=nil{return e}
 if len(nics)==0{return fmt.Errorf("Brak aktywnych kart sieciowych")}
 for _,n:=range nics{fmt.Printf("[%d] %s | %s\n",n.Index,n.Name,n.Addresses)}
 index,e:=strconv.Atoi(ask(r,"Numer fizycznej karty ETHERNET do P5: "));if e!=nil||index<=0{return fmt.Errorf("Nieprawidłowy numer")}
 f,e:=os.CreateTemp(".","P5-LAN-PANEL-*.log");if e!=nil{return e};defer f.Close()
 l:=log.New(io.MultiWriter(os.Stdout,f),"",log.LstdFlags)
 l.Print("WYBRANO TEST PANELU — bez TFTP, bez firmware.")
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt);defer cancel()
 stats:=runPanelCheck(ctx,index,func(msg string,_ int){l.Print(msg)})
 l.Print(panelSummary(stats,ctx.Err()!=nil))
 return nil
}
