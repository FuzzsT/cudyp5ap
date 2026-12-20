//go:build !windows

package main
import("io";"errors")
func listSerialPorts()([]string,error){return []string{},nil}
func openSerialPort(string)(io.ReadWriteCloser,error){return nil,errors.New("Terminal COM jest dostępny w wersji Windows")}
