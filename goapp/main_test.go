package main
import(
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)
func fixtureTar(t *testing.T,board string)[]byte{
	t.Helper();var b bytes.Buffer
	w:=tar.NewWriter(&b);s:=[]byte("BOARD="+board+"\n")
	if e:=w.WriteHeader(&tar.Header{Name:"sysupgrade-"+board+"/CONTROL",Mode:0644,Size:int64(len(s)),Typeflag:tar.TypeReg});e!=nil{t.Fatal(e)}
	if _,e:=w.Write(s);e!=nil{t.Fatal(e)};if e:=w.Close();e!=nil{t.Fatal(e)}
	return b.Bytes()
}
func TestImageClassification(t *testing.T){
	f:=fixtureTar(t,"cudy_p5");cat:=[]catalogEntry{{Kind:"luci",Name:"recovery.bin",Size:len(f),SHA:digest(f)}}
	x,e:=makeImage(f,cat);if e!=nil||!x.info.Trusted||tftpEligible(x)||x.info.Kind!="luci"{t.Fatal(x,e)}
	x,e=makeImage(f,nil);if e!=nil||x.info.Trusted||tftpEligible(x){t.Fatal(x,e)}
	f[len(f)-1]^=1;x,e=makeImage(f,cat);if e!=nil||x.info.Trusted{t.Fatal("modified file accepted")}
	other:=fixtureTar(t,"cudy_p5-ubootmod");x,e=makeImage(other,nil);if e!=nil||x.info.Trusted||!strings.Contains(x.info.Kind,"ubootmod"){t.Fatal(x,e)}
	elf:=[]byte{0x7f,'E','L','F',1};cat=append(cat,catalogEntry{"ram",ramName,len(elf),digest(elf)})
	x,e=makeImage(elf,cat);if e!=nil||!tftpEligible(x){t.Fatal(x,e)}
	x,e=makeImage([]byte{0x7f,'E','L','F',0},cat);if e!=nil||x.info.Trusted{t.Fatal(x,e)}
	if _,e=makeImage([]byte("PK\x03\x04bad"),cat);e==nil{t.Fatal("bad stock zip accepted")}
}
func packet(op byte,name string)[]byte{return append([]byte{0,op},[]byte(name+"\x00octet\x00")...)}
func TestRRQ(t *testing.T){
	for _,c:=range []struct{p []byte;ok bool}{{packet(1,stockName),true},{packet(1,ramName),true},{packet(2,stockName),false},{packet(1,"../recovery.bin"),false},{packet(1,"unknown.bin"),false},{[]byte{0,1,1},false},{append(packet(1,stockName),[]byte("blksize\x001468\x00")...),true}}{
		_,ok:=rrq(c.p);if ok!=c.ok{t.Fatal(c,ok)}
	}
}
func transferTest(t *testing.T,data []byte,drop bool){
	t.Helper();ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
	loop:=net.ParseIP("127.0.0.1")
	s,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer s.Close()
	c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:loop});if e!=nil{t.Fatal(e)};defer c.Close()
	done:=make(chan error,1)
	go func(){done<-serve(ctx,s,loop,stockName,data,func(string,int){})}()
	dst:=s.LocalAddr().(*net.UDPAddr);_,_=c.WriteToUDP(packet(2,stockName),dst)
	_,_=c.WriteToUDP(packet(1,"wrong.bin"),dst)
	_,_=c.WriteToUDP(packet(1,stockName),dst)
	buf:=make([]byte,516)
	var got bytes.Buffer
	for id:=1;;id++{
		_ = c.SetReadDeadline(time.Now().Add(5*time.Second))
		n,peer,e:=c.ReadFromUDP(buf);if e!=nil{t.Fatal(e)}
		if drop&&id==1{
			orig:=append([]byte(nil),buf[:n]...)
			n,peer,e=c.ReadFromUDP(buf);if e!=nil||!bytes.Equal(orig,buf[:n]){t.Fatal("lost ACK retry",e)}
		}
		if n<4||buf[0]!=0||buf[1]!=3||int(buf[2])*256+int(buf[3])!=id{t.Fatal("bad DATA",n,id)}
		got.Write(buf[4:n]);if _,e=c.WriteToUDP([]byte{0,4,buf[2],buf[3]},peer);e!=nil{t.Fatal(e)}
		if n<516{break}
	}
	if !bytes.Equal(data,got.Bytes()){t.Fatal("transfer mismatch")}
	select{case e:=<-done:if e!=nil{t.Fatal(e)};case <-ctx.Done():t.Fatal(ctx.Err())}
	t.Logf("PASS full transfer %d bytes SHA256 %s",len(data),digest(got.Bytes()))
}
func TestTFTP(t *testing.T){transferTest(t,bytes.Repeat([]byte{7},512),true);transferTest(t,bytes.Repeat([]byte{8},428652),false)}
func TestActualStock(t *testing.T){
	p:=os.Getenv("P5_TEST_R21");if p==""{t.Skip("no real stock fixture")}
	b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)}
	i,e:=makeImage(b,nil);if e!=nil||i.info.Kind!="stock"||!tftpEligible(i){t.Fatal(e)}
	transferTest(t,i.data,false);original:=i;changed:=append([]byte(nil),i.data...);changed[len(changed)-1]^=1;i,e=makeImage(changed,nil);if e!=nil||i.info.Trusted{t.Fatal("mutation accepted")};r:=compareImages(original,i);if r.Identical||r.CommonPrefix!=stockSize-1||r.FirstDifference!=stockSize-1||!r.Reference.Trusted||r.Candidate.Trusted{t.Fatal(r)}
}
func TestHTTPBoundary(t *testing.T){
	a:=&app{state:report{Status:"ready"}}
	h:=a.handler("127.0.0.1:1234","/s/test")
	for _,c:=range []struct{host,origin,path string;code int}{{"127.0.0.1:1234","","/s/test/status",200},{"evil.local","","/s/test/status",404},{"127.0.0.1:1234","https://evil.local","/s/test/status",403},{"127.0.0.1:1234","","/status",404}}{
		r:=httptest.NewRequest(http.MethodGet,fmt.Sprintf("http://%s%s",c.host,c.path),nil);r.Header.Set("Origin",c.origin)
		w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=c.code{t.Fatal(c,w.Code)}
	}
}
func TestEmbeddedCatalog(t *testing.T){
	c,e:=entries();if e!=nil{t.Fatal(e)};for _,v:=range c{t.Log(v.Kind,v.Size,v.SHA)}
}
