package main
import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)
type mockSerial struct{ bytes.Buffer }
func(m *mockSerial)Read(b []byte)(int,error){return 0,io.EOF}
func(m *mockSerial)Close()error{return nil}

func TestGuidedUART(t *testing.T){
	port:=&mockSerial{};u:=uartManager{port:port,name:"COM12"}
	p:=ramPlan{SHA:"expected",CRC:"BAB08F45",Size:428652,Commands:bootCommands}
	if e:=u.step(p,0,p.SHA,true);e==nil{t.Fatal("command before TFTP ready")}
	p.Ready=true
	if e:=u.step(p,0,p.SHA,false);e==nil{t.Fatal("missing confirmation")}
	for k:=0;k<=6;k++{if e:=u.step(p,k,p.SHA,true);e!=nil{t.Fatal(k,e)}}
	if !strings.Contains(port.String(),"tftpboot 0x44000000 192.168.1.88:"+ramName+"\r"){t.Fatal(port.String())}
	if e:=u.step(p,7,p.SHA,true);e==nil{t.Fatal("CRC before transfer")}
	p.Ready=false;p.Transferred=true;u.audit="Bytes transferred = 99 (63 hex)\r\n"
	if e:=u.step(p,7,p.SHA,true);e==nil{t.Fatal("wrong byte count")}
	u.audit="Bytes transferred = 428652 (68a6c hex)\r\n"
	if e:=u.step(p,7,p.SHA,true);e!=nil{t.Fatal(e)}
	u.audit+="CRC32 for 44000000 ... 44068a6b ==> 00000000\r\n"
	if e:=u.step(p,8,p.SHA,true);e==nil{t.Fatal("wrong CRC accepted")}
	u.audit+="CRC32 for 44000000 ... 44068a6b ==> bab08f45\r\n"
	if e:=u.step(p,8,p.SHA,true);e!=nil{t.Fatal(e)}
	if e:=u.step(p,9,p.SHA,true);e!=nil{t.Fatal(e)}
	if !strings.HasSuffix(port.String(),"bootelf -s 0x44000000\r")||strings.Contains(port.String(),"saveenv"){t.Fatal(port.String())}
	if e:=u.manual("help",true);e!=nil||u.next!=0||u.auditOn{t.Fatal("manual command did not reset guided steps",e)}
	if !validPort("COM1")||!validPort("COM255")||validPort("COM0")||validPort("COM1\\x") {t.Fatal("COM validation")}
}
func TestPatchCopy(t *testing.T){
	raw:=[]byte{0x11,0x22,0x33,0x44,0x55};i,e:=makeImage(raw,nil);if e!=nil{t.Fatal(e)}
	x,e:=patchCopy(i,i.info.SHA,[]patchRequest{{"0x1","22 33","AA BB"},{"4","55","66"}})
	if e!=nil||!bytes.Equal(x.data,[]byte{0x11,0xaa,0xbb,0x44,0x66})||!bytes.Equal(i.data,raw)||x.report.SHA==i.info.SHA{t.Fatal(x,e)}
	for _,p:=range [][]patchRequest{{{"1","AA","BB"}},{{"5","22","33"}},{{"0","1122","AA"}},{{"0","1122","AABB"},{"1","22","CC"}},{{"0","11","11"}}}{
		if _,e:=patchCopy(i,i.info.SHA,p);e==nil{t.Fatal("bad patch accepted",p)}
	}
	if _,e:=patchCopy(i,"wrong",[]patchRequest{{"0","11","22"}});e==nil{t.Fatal("wrong base accepted")}
}
func TestWorkbenchHTTP(t *testing.T){
	a:=&app{};h:=a.handler("127.0.0.1:1234","/s/test")
	call:=func(method,path string,data []byte)*httptest.ResponseRecorder{
		w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(method,"http://127.0.0.1:1234/s/test/"+path,bytes.NewReader(data)));return w
	}
	raw:=[]byte{1,2,3,4,5}
	if w:=call(http.MethodPost,"select",raw);w.Code!=200{t.Fatal(w.Code,w.Body.String())}
	if w:=call(http.MethodGet,"hex?offset=0x1",nil);w.Code!=200||!strings.Contains(w.Body.String(),"02 03 04 05"){t.Fatal(w.Code,w.Body.String())}
	body:=[]byte("{\"SHA\":\""+digest(raw)+"\",\"Patches\":[{\"Offset\":\"0\",\"Old\":\"01\",\"New\":\"FF\"}]}")
	if w:=call(http.MethodPost,"edit",body);w.Code!=200{t.Fatal(w.Code,w.Body.String())}
	if w:=call(http.MethodGet,"edited",nil);w.Code!=200||!bytes.Equal(w.Body.Bytes(),[]byte{255,2,3,4,5}){t.Fatal(w.Code,w.Body.Bytes())}
	if !bytes.Equal(a.current.data,raw)||a.current.info.Trusted{t.Fatal("current changed")}
	if w:=call(http.MethodPost,"clear",nil);w.Code!=200||a.work!=nil{t.Fatal("stale edit")}
}
