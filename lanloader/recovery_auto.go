package main

import (
 "fmt"
 "os"
)

// These four public M3000 v1/v2 25.12.7 artifacts are incompatible with P5.
func foreignM3000(sum string)bool{
 switch sum{
 case "768d3fe92e8119472ca48302d94d0306ea86b3b9ca5741e4cfba98e5f8248519",
 "c8eecc165d88c95bba8d8f9107be3ecf89bd5ee2f0a759501956b0327e69b108",
 "87afecbfd4a95daa99dc24622c8c3070790ab67c4959e09f49a5c6c8d12dc4eb",
 "2687f7496a62141b0e6d046ea494bba5300bb2599789d46f45da0d1615032346":
 return true
 }
 return false
}

func autoPayloads(stock,elf []byte)(map[string][]byte,error){
 a,n,e:=validatePayload(stock,"2");if e!=nil{return nil,e}
 b,m,e:=validatePayload(elf,"3");if e!=nil{return nil,e}
 return map[string][]byte{n:a,m:b},nil
}

// Export only the unchanged pinned OEM image for third-party TFTP software.
// Create-exclusive avoids overwriting any existing recovery file.
func exportStock(path,dest string)error{
 data,_,e:=readPayload(path,"2");if e!=nil{return e}
 f,e:=os.OpenFile(dest,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
 _,e=f.Write(data);ce:=f.Close()
 if e!=nil||ce!=nil{_ = os.Remove(dest);if e!=nil{return e};return ce}
 fmt.Printf("STOCK recovery.bin: %d B, SHA-256 %s. Przywraca Cudy, nie instaluje OpenWrt.\n",len(data),digest(data))
 return nil
}
