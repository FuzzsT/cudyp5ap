package main
import("testing";"fmt";"hash/crc32";"bytes";"context";"time")
func TestSafety(t *testing.T){
 b:=bytes.Clone(elf);b[0]^=1
 if !verified(elf)||verified(b)||!countOK("Bytes transferred = 428652 (68a6c hex)")||countOK("Bytes transferred = 0"){t.Fatal("size or SHA")}
 s:=fmt.Sprintf("CRC32 for 44000000 ... 44068a6b ==> %08x",crc32.ChecksumIEEE(elf))
 if !crcOK(s)||crcOK(s+s)||crcOK("CRC32 for 44000000 ==> 00000000"){t.Fatal("crc")}
 if !prompt.MatchString("\nIPQ5018# ")||prompt.MatchString("root@OpenWrt:~# ")||len(bootCommands)!=9{t.Fatal("UART")}
 var buf bytes.Buffer
 buf.WriteString("Hit any key to stop autoboot: 1\r\nIPQ5018# ")
 if _,e:=receive(context.Background(),&buf,time.Second,true);e!=nil{t.Fatal(e)}
}
