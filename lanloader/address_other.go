//go:build !windows
package main
import ("fmt";"net")
func prepareIP(index int)(func()error,error){
 return prepareAddress(index,net.ParseIP(addrPC),[]net.IP{net.ParseIP("192.168.1.1"),net.ParseIP("192.168.1.119")})
}
func prepareAddress(index int,local net.IP,routers []net.IP)(func()error,error){
 exists,e:=checkLANFor(index,local,routers);if e!=nil{return nil,e}
 if !exists{return nil,fmt.Errorf("Ustaw ręcznie %s/24 na izolowanej karcie LAN",local)}
 return func()error{return nil},nil
}
