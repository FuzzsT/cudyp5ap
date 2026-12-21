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
 if !strings.EqualFold(filepath.Ext(path),".bin"){return nil,"",fmt.Errorf("Własne recovery wymaga pliku BIN, nie ELF/ITB/UBI/ZIP")}
 f,e:=os.Open(path);if e!=nil{return nil,"",e};defer f.Close()
 st,e:=f.Stat();if e!=nil{return nil,"",e}
 if !st.Mode().IsRegular()||st.Size()<4096||st.Size()>int64(maxTFTPImage){
  return nil,"",fmt.Errorf("Własne recovery: wymagany regularny BIN od 4096 B do %d B",maxTFTPImage)
 }
 data,e:=io.ReadAll(io.LimitReader(f,int64(maxTFTPImage)+1));if e!=nil{return nil,"",e}
 if int64(len(data))!=st.Size(){return nil,"",fmt.Errorf("Rozmiar pliku zmienił się podczas odczytu")}
 return validateManualRecovery(data)
}
func validateManualRecovery(data []byte)([]byte,string,error){
 if len(data)<4096||len(data)>maxTFTPImage{return nil,"",fmt.Errorf("Nieprawidłowy rozmiar recovery")}
 sum:=digest(data)
 known:=knownImage(sum,int64(len(data)))
 if foreignM3000(sum){return nil,"",fmt.Errorf("Niezgodna platforma: M3000 MediaTek/filogic, wymagany Cudy P5 Qualcomm R21")}
 // Known OEM images may use a container otherwise treated as opaque.
 if strings.HasPrefix(known,"Oryginalny Cudy P5 R21 "){return data,stockName,nil}
 if strings.HasPrefix(known,"OpenWrt P5 RC3")||sum==ramSHA{return nil,"",fmt.Errorf("Ten obraz nie jest fabrycznym recovery P5; użyj właściwego trybu instalacji")}
 format,_:=identifyImageHeader(data[:512],int64(len(data)))
 if format!="nierozpoznany naglowek lub surowy kontener"{
  return nil,"",fmt.Errorf("Rozpoznano %s; nie udostępniam jako recovery.bin",format)
 }
 // Reject blank erased/raw dummy data.
 same:=true
 for _,b:=range data[1:]{if b!=data[0]{same=false;break}}
 if same{return nil,"",fmt.Errorf("Pusty/jednorodny obraz")}
 return data,stockName,nil
}

