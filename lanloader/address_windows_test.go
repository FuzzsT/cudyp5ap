//go:build windows
package main
import (
	"net"
	"os"
	"testing"
)
func TestIPHelperLoopback(t *testing.T){
	if os.Getenv("P5_TEST_IP_HELPER")!="1"{t.Skip("requires Windows runner loopback")}
	ifaces,e:=net.Interfaces();if e!=nil{t.Fatal(e)}
	for _,nic:=range ifaces{
		if nic.Flags&net.FlagLoopback==0||nic.Flags&net.FlagUp==0{continue}
		ip:=net.ParseIP("192.0.2.88")
		cleanup,e:=addAddress(nic.Index,ip);if e!=nil{t.Fatal(e)}
		defer cleanup();key,e:=newRow(nic.Index,ip);if e!=nil{t.Fatal(e)}
		_,ok,e:=readRow(key);if e!=nil||!ok{t.Fatal("missing temporary address",e)}
		if e=cleanup();e!=nil{t.Fatal(e)}
		_,ok,e=readRow(key);if e!=nil||ok{t.Fatal("temporary address remained",e)}
		t.Log("PASS Windows IP Helper created and removed an address on software loopback")
		return
	}
	t.Fatal("No software loopback")
}
