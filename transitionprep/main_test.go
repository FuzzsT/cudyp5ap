package main
import("bytes";"os";"path/filepath";"strings";"testing")
func fixture()[]byte{b:=make([]byte,8193);for i:=range b{b[i]=byte(i*13+3)};return b}
func TestByteExactAndTransport(t *testing.T){
 b:=fixture();dir:=t.TempDir();src:=filepath.Join(dir,"signed-fixture.bin")
 if e:=os.WriteFile(src,b,0600);e!=nil{t.Fatal(e)}
 for _,mode:=range []string{"tftp","web"}{
  p,e:=prepare(src,sum(b),mode,"synthetic test only",dir,true);if e!=nil{t.Fatal(e)}
  name:="vendor-intermediate.bin";if mode=="tftp"{name="recovery.bin"}
  got,e:=os.ReadFile(filepath.Join(p,name));if e!=nil||!bytes.Equal(b,got){t.Fatal(e)}
  j,e:=os.ReadFile(filepath.Join(p,"manifest.json"));if e!=nil||!strings.Contains(string(j),"NIE WERYFIKOWANO"){t.Fatal(e)}
 }
}
func TestMissingEvidenceAndHash(t *testing.T){
 b:=fixture()
 for _,tc:=range []struct{hash,mode,ref string;yes bool}{{sum(b),"tftp","",true},{sum(b),"tftp","fixture",false},{strings.Repeat("a",64),"tftp","fixture",true},{sum(b),"anything","fixture",true}}{
  if _,e:=checkCandidate(b,tc.hash,tc.mode,tc.ref,tc.yes);e==nil{t.Fatal("unexpected candidate")}
 }
}
func TestIncompatibleFormats(t *testing.T){
 for _,magic:=range [][]byte{{0x7f,'E','L','F'},{'U','B','I','#'},{'P','K',3,4},{0x1f,0x8b}}{
  b:=fixture();copy(b,magic)
  if _,e:=checkCandidate(b,sum(b),"tftp","fixture",true);e==nil{t.Fatal("accepted incompatible magic")}
 }
}
func TestKnownHashes(t *testing.T){if len(knownNotTransition)<12{t.Fatal("missing known excluded images")}}
