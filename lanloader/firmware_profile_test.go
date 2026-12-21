package main

import (
 "archive/zip"
 "bytes"
 "context"
 "encoding/binary"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func metadataFixture(dev,board,target string)[]byte{
 data:=manualFixture()
 return append(data,[]byte(`{"metadata_version":"1.1","supported_devices":["`+dev+`"],"version":{"dist":"OpenWrt","version":"23.05","target":"`+target+`","board":"`+board+`"}}`)...)
}
func zipFixture(t *testing.T,b []byte,extra bool)[]byte{
 t.Helper()
 var out bytes.Buffer
 z:=zip.NewWriter(&out)
 w,e:=z.Create("vendor/recovery.bin");if e!=nil{t.Fatal(e)}
 if _,e=w.Write(b);e!=nil{t.Fatal(e)}
 if extra{if _,e=z.Create("other.itb");e!=nil{t.Fatal(e)}}
 if e=z.Close();e!=nil{t.Fatal(e)}
 return out.Bytes()
}
func TestTransitionForeignMetadataAndZip(t *testing.T){
 for _,x:=range []struct{dev,board,target string}{
  {"R37","cudy_m3000-v1","mediatek/filogic"},
  {"R68","cudy_ap3000wall-v1","mediatek/filogic"},
  {"R103","cudy_tr3000-256mb-v1","mediatek/filogic"},
  {"R100","cudy_lt300-v3","ramips/mt76x8"},
  {"cudy,wr1300","cudy_wr1300v2","ramips/mt7621"},
  {"cudy,p5","cudy_p5-ubootmod","qualcommax/ipq50xx"},
 }{
  b:=metadataFixture(x.dev,x.board,x.target)
  // Foreign metadata is decisive even if the raw filename/header is opaque.
  i:=payloadInfo(b);if i.Route!="foreign"||i.Board!=x.board{t.Fatalf("%+v",i)}
  if _,_,e:=validateManualRecovery(b);e==nil{t.Fatal("foreign accepted",x.dev)}
  z:=inspectBytes(zipFixture(t,b,false))
  if z.Payload==nil||z.Route!="foreign"||z.Payload.SHA256!=digest(b){t.Fatalf("%+v",z)}
 }
 if i:=inspectBytes(zipFixture(t,metadataFixture("R37","m3000","mediatek/filogic"),true));i.Payload!=nil||i.ArchiveNote==""{t.Fatal("ambiguous ZIP accepted")}
}
func TestProfileOpenWrtRoute(t *testing.T){
 b:=metadataFixture("cudy,p5","cudy_p5","qualcommax/ipq50xx")
 copy(b[257:],[]byte("ustar"))
 i:=payloadInfo(b)
 if i.Route!="openwrt"||i.Format!="tar"{t.Fatalf("%+v",i)}
 if _,_,e:=validateManualRecovery(b);e==nil{t.Fatal("sysupgrade accepted as recovery")}
 p:=filepath.Join(t.TempDir(),"sysupgrade.bin")
 if e:=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)}
 g,e:=inspectGUIUpload(p,".bin");if e!=nil||g.SuggestedMode!="9"||g.ManualCandidate{t.Fatalf("%+v %v",g,e)}
}
func makeCandidateR21()[]byte{
 b:=make([]byte,8192)
 // Minimal synthetic FIT root description and string table, no real firmware.
 vals:=[]uint32{0xd00dfeed,128,56,96,40,17,16,0,12,32}
 for j,v:=range vals{binary.BigEndian.PutUint32(b[j*4:],v)}
 for j,v:=range []uint32{1,0,3,4,0}{binary.BigEndian.PutUint32(b[56+j*4:],v)}
 copy(b[76:],[]byte("R21\x00"));copy(b[96:],[]byte("description\x00"))
 return append(b,[]byte(`{"supported_devices":["R21"],"version":{"dist":"OpenWrt","version":"18.06.9","board":"ipq"}}`)...)
}
func TestR21CandidateAndExpectedSHA(t *testing.T){
 b:=makeCandidateR21()
 if !r21FIT(b)||payloadInfo(b).Route!="r21-candidate"{t.Fatalf("%+v",payloadInfo(b))}
 if _,_,e:=validateManualRecovery(b);e!=nil{t.Fatal(e)}
 if e:=checkExpectedSHA(strings.ToUpper(digest(b))+"  recovery.bin",digest(b));e!=nil{t.Fatal(e)}
 if e:=checkExpectedSHA(strings.Repeat("0",64),digest(b));e==nil{t.Fatal("wrong checksum")}
 if e:=checkExpectedSHA("not sha",digest(b));e==nil{t.Fatal("bad checksum accepted")}
 wrong:=append([]byte(nil),b...);copy(wrong[76:],[]byte("R37\x00"))
 if r21FIT(wrong)||payloadInfo(wrong).Route=="r21-candidate"{t.Fatal("wrong root description")}
 app:=&guiApp{parent:context.Background()}
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){app.handler("/secret/","http://"+r.Host).ServeHTTP(w,r)}));defer server.Close()
 fields:=map[string]string{"mode":"6","isolated":"yes","consent":"yes","interface":"10","inspectedSHA":digest(b)}
 status,body:=uploadForTest(t,server.URL,"/secret/start","candidate.bin",bytes.NewReader(b),fields)
 if status!=400||app.snapshot().Running{t.Fatal(status,string(body))}
 fields["expectedSHA"]=strings.Repeat("0",64)
 status,body=uploadForTest(t,server.URL,"/secret/start","candidate.bin",bytes.NewReader(b),fields)
 if status!=400||app.snapshot().Running{t.Fatal(status,string(body))}
}
func TestProfileStockZIPFixture(t *testing.T){
 path:=os.Getenv("P5_TEST_R21");if path==""{t.Skip("no real stock ZIP fixture")}
 i,e:=inspectImage(path)
 if e!=nil||i.Payload==nil||i.Payload.Route!="stock"||i.Payload.SHA256!=stockSHA||i.Payload.Board!="ipq"{t.Fatalf("%+v / %+v / %v",i,i.Payload,e)}
 b,_,e:=readPayload(path,"2");if e!=nil||!r21FIT(b){t.Fatal("real root R21",e)}
}
func TestOpenWrtRouteGUIRejectsChangedHash(t *testing.T){
 b:=metadataFixture("cudy,p5","cudy_p5","qualcommax/ipq50xx")
 copy(b[257:],[]byte("ustar"))
 app:=&guiApp{parent:context.Background()}
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){app.handler("/secret/","http://"+r.Host).ServeHTTP(w,r)}));defer server.Close()
 status,body:=uploadForTest(t,server.URL,"/secret/inspect","sysupgrade.bin",bytes.NewReader(b),nil)
 var v guiInspection;e:=json.Unmarshal(body,&v)
 if status!=200||e!=nil||v.SuggestedMode!="9"||v.Info.SHA256!=digest(b){t.Fatal(status,string(body),e)}
 fields:=map[string]string{"mode":"9","isolated":"yes","interface":"10","inspectedSHA":"wrong"}
 status,body=uploadForTest(t,server.URL,"/secret/start","sysupgrade.bin",bytes.NewReader(b),fields)
 if status!=400||app.snapshot().Running{t.Fatal(status,string(body))}
}
func TestProfileExactUserRC3Fixture(t *testing.T){
 path:=os.Getenv("P5_TEST_SYSUPGRADE");if path==""{t.Skip("no real RC3 sysupgrade fixture")}
 i,e:=inspectImage(path)
 if e!=nil||i.SHA256!="83066ddbb380c06ae47eae5a5f2fe31c3660ca431e9247ee1f02a10cc8228aa9"||i.Size!=16466179||i.Route!="openwrt"||i.Format!="tar"{t.Fatalf("RC3 profile: %+v / %v",i,e)}
 g,e:=inspectGUIUpload(path,".bin")
 if e!=nil||g.SuggestedMode!="9"||g.ManualCandidate{t.Fatalf("RC3 GUI route: %+v / %v",g,e)}
 if _,_,e=readManualRecovery(path);e==nil{t.Fatal("RC3 misrouted to factory TFTP")}
}
