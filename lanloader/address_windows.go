//go:build windows

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"syscall"
	"time"
	"unsafe"
)

var dll=syscall.NewLazyDLL("iphlpapi.dll")
var initRow=dll.NewProc("InitializeUnicastIpAddressEntry")
var indexLuid=dll.NewProc("ConvertInterfaceIndexToLuid")
var getRow=dll.NewProc("GetUnicastIpAddressEntry")
var createRow=dll.NewProc("CreateUnicastIpAddressEntry")
var deleteRow=dll.NewProc("DeleteUnicastIpAddressEntry")
type row [80]byte
func ptr(r *row)uintptr{return uintptr(unsafe.Pointer(&r[0]))}
func code(r uintptr)error{if r==0{return nil};return syscall.Errno(r)}
func newRow(index int,ip net.IP)(row,error){
	var r row;var luid uint64
	if e:=indexLuid.Find();e!=nil{return r,e}
	if e:=initRow.Find();e!=nil{return r,e}
	v,_,_:=indexLuid.Call(uintptr(index),uintptr(unsafe.Pointer(&luid)));if e:=code(v);e!=nil{return r,e}
	initRow.Call(ptr(&r))
	if r[60]!=255||binary.LittleEndian.Uint32(r[52:56])!=0xffffffff{return r,errors.New("Nieobsługiwany format IP Helper")}
	binary.LittleEndian.PutUint16(r[0:2],2)
	copy(r[4:8],ip.To4())
	binary.LittleEndian.PutUint64(r[32:40],luid)
	binary.LittleEndian.PutUint32(r[44:48],1);binary.LittleEndian.PutUint32(r[48:52],1)
	binary.LittleEndian.PutUint32(r[52:56],600);binary.LittleEndian.PutUint32(r[56:60],600)
	r[60]=24
	return r,nil
}
func readRow(key row)(row,bool,error){
	v,_,_:=getRow.Call(ptr(&key));if v==1168{return key,false,nil};return key,v==0,code(v)
}
func sameIdentity(a,b row)bool{
	return string(a[0:8])==string(b[0:8])&&string(a[32:40])==string(b[32:40])&&
		string(a[44:52])==string(b[44:52])&&a[60]==b[60]&&a[61]==b[61]&&
		string(a[72:80])==string(b[72:80])
}
func addAddress(index int,ip net.IP)(func()error,error){
	key,e:=newRow(index,ip);if e!=nil{return nil,e}
	_,yes,e:=readRow(key);if e!=nil{return nil,e};if yes{return nil,errors.New("Adres już istnieje")}
	v,_,_:=createRow.Call(ptr(&key));if e=code(v);e!=nil{return nil,fmt.Errorf("Dodanie IP: %w. Uruchom START-ADMIN.cmd",e)}
	owned,yes,e:=readRow(key)
	if e!=nil||!yes||binary.LittleEndian.Uint64(owned[72:80])==0||!sameBase(key,owned){
		return nil,errors.New("Nie potwierdzono tożsamości dodanego IP. Sprawdź kartę; adres ma zadaną ważność 10 min.")
	}
	cleanup:=func()error{
		cur,yes,e:=readRow(key);if e!=nil{return e};if !yes{return nil}
		if !sameIdentity(owned,cur)||binary.LittleEndian.Uint32(cur[52:56])>binary.LittleEndian.Uint32(owned[52:56])||binary.LittleEndian.Uint32(cur[56:60])>binary.LittleEndian.Uint32(owned[56:60]){return errors.New("Wpis zmienił się. Sprawdź go ręcznie.")}
		v,_,_:=deleteRow.Call(ptr(&cur));if v==1168{return nil};return code(v)
	}
	for i:=0;i<60;i++{
		cur,yes,e:=readRow(key)
		if e!=nil||!yes||!sameIdentity(owned,cur){_ = cleanup();return nil,errors.New("Windows nie potwierdził wpisu")}
		if binary.LittleEndian.Uint32(cur[52:56])>600||binary.LittleEndian.Uint32(cur[56:60])>600{_ = cleanup();return nil,errors.New("Windows nie potwierdził ważności")}
		state:=binary.LittleEndian.Uint32(cur[64:68])
		if state==4{return cleanup,nil}
		if state!=1{_ = cleanup();return nil,errors.New("Konflikt DAD lub niegotowy adres")}
		time.Sleep(200*time.Millisecond)
	}
	_ = cleanup();return nil,errors.New("Upłynął czas sprawdzenia adresu")
}
func sameBase(a,b row)bool{
	return string(a[:8])==string(b[:8])&&string(a[32:40])==string(b[32:40])&&string(a[44:52])==string(b[44:52])&&a[60]==b[60]&&a[61]==b[61]
}
func prepareIP(index int)(func()error,error){
 return prepareAddress(index,net.ParseIP(addrPC),[]net.IP{net.ParseIP("192.168.1.1"),net.ParseIP("192.168.1.119")})
}
func prepareAddress(index int,local net.IP,routers []net.IP)(func()error,error){
 exists,e:=checkLANFor(index,local,routers);if e!=nil{return nil,e}
 if exists{return func()error{return nil},nil}
 return addAddress(index,local)
}
