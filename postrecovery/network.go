package main
import("fmt";"net")
type interfaceInfo struct{ iface net.Interface; addrs []net.Addr }
func checkAddressOn(all []interfaceInfo,index int,target net.IP)(bool,error){
 subnet:=&net.IPNet{IP:target.Mask(net.CIDRMask(24,32)),Mask:net.CIDRMask(24,32)}
 found,exists:=false,false
 for _,d:=range all{
  i:=d.iface
  if i.Flags&net.FlagUp==0||i.Flags&net.FlagLoopback!=0{continue}
  if i.Index==index{found=true}
  for _,a:=range d.addrs{
   ip,n,e:=net.ParseCIDR(a.String());if e!=nil||ip.To4()==nil{continue}
   if !subnet.Contains(ip)&&!n.Contains(target){continue}
   ones,bits:=n.Mask.Size()
   if i.Index!=index||ones!=24||bits!=32{return false,fmt.Errorf("Konflikt podsieci %s (%s)",i.Name,a)}
   if ip.To4()[3]==1||ip.Equal(net.ParseIP("192.168.1.119")){return false,fmt.Errorf("Komputer uzywa adresu routera %s",ip)}
   if ip.Equal(target){if exists{return false,fmt.Errorf("Powielony adres")};exists=true}
  }
 }
 if !found{return false,fmt.Errorf("Karta nieaktywna")}
 return exists,nil
}
func checkAddress(index int,target net.IP)(bool,error){
 all,e:=net.Interfaces();if e!=nil{return false,e}
 var infos []interfaceInfo
 for _,i:=range all{
  if i.Flags&net.FlagUp==0||i.Flags&net.FlagLoopback!=0{continue}
  a,e:=i.Addrs();if e!=nil{return false,e};infos=append(infos,interfaceInfo{i,a})
 }
 return checkAddressOn(infos,index,target)
}
func checkLAN(index int)(bool,error){return checkAddress(index,net.ParseIP("192.168.1.88"))}
