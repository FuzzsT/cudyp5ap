package main

import (
 "bytes"
 "encoding/binary"
 "fmt"
 "os/exec"
 "runtime"
 "unicode/utf16"
)

func copyReport(s string)error{
 if runtime.GOOS!="windows"{return fmt.Errorf("Kopiowanie do schowka jest dostępne w Windows")}
 words:=utf16.Encode([]rune(s))
 data:=make([]byte,2+2*len(words))
 binary.LittleEndian.PutUint16(data[:2],0xfeff)
 for i,w:=range words{binary.LittleEndian.PutUint16(data[2+i*2:],w)}
 cmd:=exec.Command("clip.exe")
 cmd.Stdin=bytes.NewReader(data)
 return cmd.Run()
}
