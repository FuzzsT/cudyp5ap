//go:build windows
package main
import("testing";"unsafe")
func TestSerialLayout(t *testing.T){
	d:=serialDCB{}
	if unsafe.Sizeof(d)!=28||unsafe.Offsetof(d.ByteSize)!=18||unsafe.Offsetof(d.Reserved1)!=26||unsafe.Sizeof(serialTimeouts{})!=20{t.Fatal("Win32 serial structure layout")}
	l,e:=listSerialPorts();if e!=nil{t.Fatal(e)};for _,p:=range l{if !validPort(p){t.Fatal(p)}};t.Logf("PASS COM enumeration: %v",l)
}
