package main

import (
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)

// Manual recovery is a byte-for-byte TFTP operation, never a converter.
// Reject recognizable incompatible formats instead of relabelling them.
func readManualRecovery(path string)([]byte,string,error){
 path=strings.Trim(strings.TrimSpace(path),"\"")
 ext:=strings.ToLower(filepath.Ext(path));if ext!=".bin"&&ext!=".zip"{return nil,"",fmt.Errorf("Własne recovery wymaga BIN lub ZIP z jednym właściwym BIN")}
 f,e:=os.Open(path);if e!=nil{return nil,"",e};defer f.Close()
 st,e:=f.Stat();if e!=nil{return nil,"",e}
 if !st.Mode().IsRegular()||st.Size()<4096||st.Size()>int64(maxTFTPImage){
  return nil,"",fmt.Errorf("Własne recovery: wymagany regularny BIN od 4096 B do %d B",maxTFTPImage)
 }
 data,e:=io.ReadAll(io.LimitReader(f,int64(maxTFTPImage)+1));if e!=nil{return nil,"",e}
 if int64(len(data))!=st.Size(){return nil,"",fmt.Errorf("Rozmiar pliku zmienił się podczas odczytu")}
 if ext==".zip"{
  var name string
  data,name,e=singleZipPayload(data);if e!=nil{return nil,"",e}
  if !strings.EqualFold(filepath.Ext(name),".bin"){return nil,"",fmt.Errorf("ZIP musi zawierać BIN przeznaczony dla P5")}
 }
 return validateManualRecovery(data)
}
func validateManualRecovery(data []byte)([]byte,string,error){
 if len(data)<4096||len(data)>maxTFTPImage{return nil,"",fmt.Errorf("Nieprawidłowy rozmiar recovery")}
 info:=payloadInfo(data)
 switch info.Route{
 case "foreign":return nil,"",fmt.Errorf("Niezgodny model/platforma lub layout: %s %s",info.Board,info.Target)
 case "stock","r21-candidate":return data,stockName,nil
 case "openwrt","elf":return nil,"",fmt.Errorf("Ten obraz nie jest fabrycznym recovery P5; użyj właściwego trybu instalacji")
 case "opaque":
 default:return nil,"",fmt.Errorf("Rozpoznano %s; nie udostępniam jako recovery.bin",info.Format)
 }
 // Reject blank erased/raw dummy data.
 same:=true
 for _,b:=range data[1:]{if b!=data[0]{same=false;break}}
 if same{return nil,"",fmt.Errorf("Pusty/jednorodny obraz")}
 return data,stockName,nil
}

