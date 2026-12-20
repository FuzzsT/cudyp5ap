package main
import (
	"fmt"
	"net"
)
type nicInfo struct{Index int;Name,Addresses string}
func interfaces()([]nicInfo,error){
	all,e:=net.Interfaces();if e!=nil{return nil,e}
	out:=[]nicInfo{}
	for _,i:=range all{
		if i.Flags&net.FlagUp==0||i.Flags&net.FlagLoopback!=0{continue}
		a,e:=i.Addrs();if e!=nil{return nil,e}
		s:="";for _,v:=range a{if p,_,e:=net.ParseCIDR(v.String());e==nil&&p.To4()!=nil{s+=v.String()+" "}}
		out=append(out,nicInfo{i.Index,i.Name,s})
	}
	return out,nil
}
func checkLAN(index int)(bool,error){
	all,e:=net.Interfaces();if e!=nil{return false,e}
	target:=net.ParseIP("192.168.1.88")
	_,sub,_:=net.ParseCIDR("192.168.1.0/24")
	found:=false;existing:=false
	for _,i:=range all{
		if i.Flags&net.FlagUp==0||i.Flags&net.FlagLoopback!=0{continue}
		if i.Index==index{found=true}
		addrs,e:=i.Addrs();if e!=nil{return false,e}
		for _,a:=range addrs{
			ip,n,e:=net.ParseCIDR(a.String());if e!=nil||ip.To4()==nil{continue}
			if !sub.Contains(ip)&&!n.Contains(target){continue}
			ones,bits:=n.Mask.Size()
			if i.Index==index&&ones==24&&bits==32{
				if ip.Equal(net.ParseIP("192.168.1.1")){return false,fmt.Errorf("Karta %s ma adres routera 192.168.1.1. Wybierz inny adres komputera.",i.Name)}
				if ip.Equal(target){if existing{return false,fmt.Errorf("Powielony adres 192.168.1.88")};existing=true}
				continue // inny adres w tej samej /24 na wybranym izolowanym LAN
			}
			return false,fmt.Errorf("Konflikt podsieci na %s (%s). Odłącz pozostałe karty lub zmień konfigurację przed TFTP.",i.Name,a)
		}
	}
	if !found{return false,fmt.Errorf("Brak wybranej aktywnej karty Ethernet")}
	return existing,nil
}
