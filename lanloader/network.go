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
func checkLAN(index int)(bool,error){return checkLANFor(index,net.ParseIP(addrPC),[]net.IP{net.ParseIP("192.168.1.1"),net.ParseIP("192.168.1.119")})}
func checkLANFor(index int,target net.IP,routers []net.IP)(bool,error){
	all,e:=net.Interfaces();if e!=nil{return false,e}
	if target.To4()==nil{return false,fmt.Errorf("Nieprawidłowy adres lokalny")}
	sub:=&net.IPNet{IP:target.To4().Mask(net.CIDRMask(24,32)),Mask:net.CIDRMask(24,32)}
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
				for _,router:=range routers{if ip.Equal(router){return false,fmt.Errorf("Karta %s ma adres routera %s. Wybierz inny adres komputera.",i.Name,router)}}
				if ip.Equal(target){if existing{return false,fmt.Errorf("Powielony adres %s",target)};existing=true}
				continue // inny adres w tej samej /24 na wybranym izolowanym LAN
			}
			return false,fmt.Errorf("Konflikt podsieci na %s (%s). Odłącz pozostałe karty lub zmień konfigurację przed testem/transferem.",i.Name,a)
		}
	}
	if !found{return false,fmt.Errorf("Brak wybranej aktywnej karty Ethernet")}
	return existing,nil
}
