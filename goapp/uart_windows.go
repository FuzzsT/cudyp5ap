//go:build windows

package main

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"sync"
	"syscall"
	"unsafe"
)

var serialKernel=syscall.NewLazyDLL("kernel32.dll")
var queryDOS=serialKernel.NewProc("QueryDosDeviceW")
var getCommState=serialKernel.NewProc("GetCommState")
var setCommState=serialKernel.NewProc("SetCommState")
var setCommTimeouts=serialKernel.NewProc("SetCommTimeouts")

type serialDCB struct{
	Length,Baud,Flags uint32
	Reserved,XonLim,XoffLim uint16
	ByteSize,Parity,StopBits,XonChar,XoffChar,ErrorChar,EofChar,EvtChar byte
	Reserved1 uint16
}
type serialTimeouts struct{Interval,ReadMultiplier,ReadConstant,WriteMultiplier,WriteConstant uint32}
func listSerialPorts()([]string,error){
	for size:=32768;size<=262144;size*=2{
		buf:=make([]uint16,size)
		n,_,e:=queryDOS.Call(0,uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)))
		if n==0{if e==syscall.Errno(122){continue};return nil,fmt.Errorf("QueryDosDevice: %w",e)}
		ports:=[]string{};start:=0
		for i:=0;i<int(n);i++{if buf[i]!=0{continue};if i==start{break}
			name:=syscall.UTF16ToString(buf[start:i]);start=i+1
			if validPort(name){ports=append(ports,name)}
		}
		sort.Slice(ports,func(i,j int)bool{a,_:=strconv.Atoi(ports[i][3:]);b,_:=strconv.Atoi(ports[j][3:]);return a<b})
		return ports,nil
	}
	return nil,fmt.Errorf("Nie można pobrać listy COM")
}
type windowsSerial struct{mu sync.Mutex;handle syscall.Handle;closed bool}
func openSerialPort(name string)(io.ReadWriteCloser,error){
	if !validPort(name){return nil,fmt.Errorf("Nieprawidłowy COM")}
	path,e:=syscall.UTF16PtrFromString("\\\\.\\"+name);if e!=nil{return nil,e}
	h,e:=syscall.CreateFile(path,syscall.GENERIC_READ|syscall.GENERIC_WRITE,0,nil,syscall.OPEN_EXISTING,0,nil)
	if e!=nil{return nil,fmt.Errorf("%s: %w (zamknij inne terminale)",name,e)}
	ok:=false;defer func(){if !ok{_ = syscall.CloseHandle(h)}}()
	d:=serialDCB{Length:uint32(unsafe.Sizeof(serialDCB{}))}
	r,_,e:=getCommState.Call(uintptr(h),uintptr(unsafe.Pointer(&d)));if r==0{return nil,fmt.Errorf("GetCommState: %w",e)}
	d.Baud=115200;d.Flags=1;d.ByteSize=8;d.Parity=0;d.StopBits=0
	d.XonChar=17;d.XoffChar=19
	r,_,e=setCommState.Call(uintptr(h),uintptr(unsafe.Pointer(&d)));if r==0{return nil,fmt.Errorf("SetCommState: %w",e)}
	t:=serialTimeouts{Interval:0xffffffff,ReadMultiplier:0xffffffff,ReadConstant:150,WriteConstant:1000}
	r,_,e=setCommTimeouts.Call(uintptr(h),uintptr(unsafe.Pointer(&t)));if r==0{return nil,fmt.Errorf("SetCommTimeouts: %w",e)}
	ok=true;return &windowsSerial{handle:h},nil
}
func(p *windowsSerial)Read(b []byte)(int,error){
	p.mu.Lock();defer p.mu.Unlock()
	if p.closed{return 0,io.ErrClosedPipe}
	var n uint32;e:=syscall.ReadFile(p.handle,b,&n,nil)
	return int(n),e
}
func(p *windowsSerial)Write(b []byte)(int,error){
	p.mu.Lock();defer p.mu.Unlock()
	if p.closed{return 0,io.ErrClosedPipe}
	var n uint32;e:=syscall.WriteFile(p.handle,b,&n,nil)
	return int(n),e
}
func(p *windowsSerial)Close()error{
	p.mu.Lock();defer p.mu.Unlock()
	if p.closed{return nil};p.closed=true
	return syscall.CloseHandle(p.handle)
}
