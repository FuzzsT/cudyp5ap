package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)
func TestInspectCompare(t *testing.T) {
	ref,e:=makeImage([]byte("abcd-tail"),nil);if e!=nil{t.Fatal(e)}
	candidate,e:=makeImage([]byte("abcX-tail"),nil);if e!=nil{t.Fatal(e)}
	r:=compareImages(ref,candidate)
	if r.Identical||r.CommonPrefix!=3||r.CommonSuffix!=5||r.FirstDifference!=3||r.SizeDelta!=0{t.Fatal(r)}
	same:=compareImages(ref,ref);if !same.Identical||same.FirstDifference!=-1||same.CommonPrefix!=len(ref.data)||same.CommonSuffix!=0{t.Fatal(same)}
	short,e:=makeImage([]byte("abc"),nil);if e!=nil{t.Fatal(e)}
	r=compareImages(ref,short);if r.Identical||r.FirstDifference!=3||r.CommonSuffix!=0||r.SizeDelta!=-6{t.Fatal(r)}
	elf:=inspectImage([]byte{0x7f,'E','L','F',1});if !strings.HasPrefix(elf.Format,"ELF")||len(elf.Markers)!=1||elf.Markers[0].Offset!=0{t.Fatal(elf)}
	fit:=make([]byte,40);copy(fit,[]byte{0xd0,0x0d,0xfe,0xed,0,0,0,40});i:=inspectImage(fit)
	if !i.FITSizeWithinFile||i.FITDeclaredSize!=40{t.Fatal(i)}
	fit[7]=41;i=inspectImage(fit);if i.FITSizeWithinFile{t.Fatal(i)}
	if inspectImage(fixtureTar(t,"cudy_p5")).OpenWrtControl!="OpenWrt sysupgrade cudy_p5"{t.Fatal("missing board")}
}
func TestCompareHTTPReadOnly(t *testing.T) {
	data:=fixtureTar(t,"cudy_p5")
	cat:=[]catalogEntry{{Kind:"luci",Name:"recovery.bin",Size:len(data),SHA:digest(data)}}
	a:=&app{catalog:cat}
	h:=a.handler("127.0.0.1:1234","/s/test")
	call:=func(method,path string,b []byte)*httptest.ResponseRecorder{
		w:=httptest.NewRecorder()
		r:=httptest.NewRequest(method,"http://127.0.0.1:1234/s/test/"+path,bytes.NewReader(b))
		h.ServeHTTP(w,r);return w
	}
	if w:=call(http.MethodPost,"compare",data);w.Code!=400{t.Fatal(w.Code)}
	if w:=call(http.MethodGet,"report",nil);w.Code!=400{t.Fatal(w.Code)}
	if w:=call(http.MethodPost,"select",data);w.Code!=200{t.Fatal(w.Code,w.Body.String())}
	ref:=a.current
	candidate:=[]byte{0x7f,'E','L','F',7}
	w:=call(http.MethodPost,"compare",candidate);if w.Code!=200{t.Fatal(w.Code,w.Body.String())}
	var r comparisonReport
	if e:=json.Unmarshal(w.Body.Bytes(),&r);e!=nil||r.Identical||r.Candidate.Trusted||r.Reference.Kind!="luci"||a.current!=ref||a.current.info.SHA!=digest(data){t.Fatal(r,e)}
	if tftpEligible(a.current){t.Fatal("comparison changed TFTP eligibility")}
	w=call(http.MethodGet,"prepare",nil);if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data){t.Fatal("comparison modified output")}
	w=call(http.MethodGet,"report",nil)
	if w.Code!=200||!strings.Contains(w.Header().Get("Content-Disposition"),"p5-image-report.json")||!strings.Contains(w.Body.String(),digest(candidate)){t.Fatal(w.Code,w.Body.String())}
	if w:=call(http.MethodPost,"clear",nil);w.Code!=200||a.state.Comparison!=nil{t.Fatal("stale comparison")}
}
