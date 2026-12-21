//go:build !windows
package main
import "errors"
func prepareIP(index int)(func()error,error){
	exists,e:=checkLAN(index);if e!=nil{return nil,e}
	if !exists{return nil,errors.New("Ustaw ręcznie 192.168.1.88/24 na izolowanej karcie LAN")}
	return func()error{return nil},nil
}
