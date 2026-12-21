package main
import(
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"net/http"
	"sort"
	"strconv"
	"strings"
)
type patchRequest struct{Offset,Old,New string}
type patchSummary struct{Offset,Length int;Old,New string}
type editReport struct{BaseSHA,SHA,CRC,Warning string;Size int;Patches []patchSummary}
type editedImage struct{data []byte; report editReport}
func offsetValue(s string)(int,error){
	s=strings.TrimSpace(s);base:=10
	if strings.HasPrefix(strings.ToLower(s),"0x"){base=16;s=s[2:]}
	v,e:=strconv.ParseUint(s,base,32);if e!=nil||v>maxImage{return 0,errors.New("Offset poza zakresem")}
	return int(v),nil
}
func hexBytes(s string)([]byte,error){
	s=strings.ReplaceAll(strings.TrimSpace(s)," ","")
	if len(s)==0||len(s)>8192{return nil,errors.New("Nieprawidłowa długość danych HEX")}
	return hex.DecodeString(s)
}
func patchCopy(i *image,sha string,patches []patchRequest)(*editedImage,error){
	if i==nil||sha!=i.info.SHA{return nil,errors.New("Wybierz aktualny plik")}
	if len(patches)==0||len(patches)>64{return nil,errors.New("Dozwolone 1–64 zmian")}
	total:=0
	list:=[]patchSummary{}
	for _,p:=range patches{
		o,e:=offsetValue(p.Offset);if e!=nil{return nil,e}
		old,e:=hexBytes(p.Old);if e!=nil{return nil,e};fresh,e:=hexBytes(p.New);if e!=nil{return nil,e}
		total+=len(old);if total>4096||len(old)!=len(fresh)||o>len(i.data)-len(old){return nil,errors.New("Zmiana musi mieścić się w pliku, zachować długość i nie przekraczać 4096 bajtów łącznie")}
		if !bytes.Equal(i.data[o:o+len(old)],old){return nil,fmt.Errorf("Niezgodne oryginalne bajty na 0x%X",o)}
		if bytes.Equal(old,fresh){return nil,fmt.Errorf("Brak zmiany na 0x%X",o)}
		list=append(list,patchSummary{o,len(old),hex.EncodeToString(old),hex.EncodeToString(fresh)})
	}
	sort.Slice(list,func(a,b int)bool{return list[a].Offset<list[b].Offset})
	for j:=1;j<len(list);j++{if list[j-1].Offset+list[j-1].Length>list[j].Offset{return nil,errors.New("Zmiany nakładają się")}}
	out:=append([]byte(nil),i.data...)
	for _,p:=range list{b,_:=hex.DecodeString(p.New);copy(out[p.Offset:],b)}
	return &editedImage{out,editReport{i.info.SHA,digest(out),fmt.Sprintf("%08X",crc32.ChecksumIEEE(out)),"Kopia robocza, NIEZWERYFIKOWANA. Nie naprawia ani nie tworzy podpisu, sum wewnętrznych formatu ani metadanych. Nie flashuj bez właściwej przebudowy i testu.",len(out),list}},nil
}
func(a *app)installWorkbench(m *http.ServeMux,p string){
	m.HandleFunc("GET "+p+"/hex",func(w http.ResponseWriter,r *http.Request){
		o,e:=offsetValue(r.URL.Query().Get("offset"));if e!=nil{problem(w,e);return}
		a.mu.Lock();i:=a.current;a.mu.Unlock()
		if i==nil||o>=len(i.data){problem(w,errors.New("Offset poza plikiem"));return}
		n:=len(i.data)-o;if n>128{n=128}
		respond(w,map[string]any{"Offset":o,"Hex":hex.Dump(i.data[o:o+n]),"SHA":i.info.SHA})
	})
	m.HandleFunc("POST "+p+"/edit",func(w http.ResponseWriter,r *http.Request){
		var v struct{SHA string;Patches []patchRequest}
		if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,32768)).Decode(&v);e!=nil{problem(w,e);return}
		a.mu.Lock();i:=a.current;running:=a.state.Running;a.mu.Unlock()
		if running{problem(w,errors.New("Zakończ TFTP przed edycją"));return}
		work,e:=patchCopy(i,v.SHA,v.Patches);if e!=nil{problem(w,e);return}
		a.mu.Lock();defer a.mu.Unlock()
		if a.current!=i||a.state.Running{problem(w,errors.New("Stan pliku zmienił się"));return}
		a.work=work;respond(w,work.report)
	})
	m.HandleFunc("GET "+p+"/edited",func(w http.ResponseWriter,r *http.Request){
		a.mu.Lock();v:=a.work;a.mu.Unlock()
		if v==nil{problem(w,errors.New("Najpierw utwórz kopię roboczą"));return}
		w.Header().Set("Content-Type","application/octet-stream");w.Header().Set("Content-Disposition","attachment; filename=p5-edited-NOT-VERIFIED.bin")
		_,_=w.Write(v.data)
	})
	m.HandleFunc("GET "+p+"/edit-report",func(w http.ResponseWriter,r *http.Request){
		a.mu.Lock();v:=a.work;a.mu.Unlock()
		if v==nil{problem(w,errors.New("Brak edycji"));return}
		w.Header().Set("Content-Type","application/json; charset=utf-8");w.Header().Set("Content-Disposition","attachment; filename=p5-edit-report.json")
		enc:=json.NewEncoder(w);enc.SetIndent("","  ");_ = enc.Encode(v.report)
	})
}
