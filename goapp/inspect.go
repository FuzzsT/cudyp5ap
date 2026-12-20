package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type marker struct {
	Type string
	Offset int
}

type inspection struct {
	Format string
	OpenWrtControl string
	FITDeclaredSize uint32
	FITSizeWithinFile bool
	Markers []marker
	Caution string
}

func inspectImage(b []byte) inspection {
	r:=inspection{Format:"Nieustalony",Markers:[]marker{},Caution:"Rozpoznawanie formatu i sum nie weryfikuje podpisu Cudy ani zgodności z NAND."}
	switch {
	case bytes.HasPrefix(b,[]byte{0xd0,0x0d,0xfe,0xed}):
		r.Format="FDT/FIT (nagłówek)"
		if len(b)>=8{
			r.FITDeclaredSize=binary.BigEndian.Uint32(b[4:8])
			r.FITSizeWithinFile=r.FITDeclaredSize>=40 && uint64(r.FITDeclaredSize)<=uint64(len(b))
		}
	case bytes.HasPrefix(b,[]byte("UBI#")):
		r.Format="UBI (nagłówek)"
	case bytes.HasPrefix(b,[]byte{0x7f,'E','L','F'}):
		r.Format="ELF (nagłówek)"
	case len(b)>=262 && bytes.Equal(b[257:262],[]byte("ustar")):
		r.Format="TAR (nagłówek)"
	case bytes.HasPrefix(b,[]byte("hsqs")):
		r.Format="SquashFS (nagłówek)"
	}
	r.OpenWrtControl=likelyTar(b)
	for _,m:=range []struct{name string;magic []byte}{
		{"FDT/FIT",[]byte{0xd0,0x0d,0xfe,0xed}},
		{"ELF",[]byte{0x7f,'E','L','F'}},
		{"UBI",[]byte("UBI#")},
		{"SquashFS",[]byte("hsqs")},
		{"TAR ustar",[]byte("ustar")},
	}{
		if i:=bytes.Index(b,m.magic);i>=0{r.Markers=append(r.Markers,marker{m.name,i})}
	}
	return r
}

type comparisonReport struct {
	Reference imageInfo
	Candidate imageInfo
	Identical bool
	SizeDelta int
	CommonPrefix int
	CommonSuffix int
	FirstDifference int
	Conclusion string
}

func compareImages(ref,candidate *image) comparisonReport {
	a,b:=ref.data,candidate.data
	n:=len(a);if len(b)<n{n=len(b)}
	p:=0;for p<n&&a[p]==b[p]{p++}
	q:=0;for q<n-p&&a[len(a)-1-q]==b[len(b)-1-q]{q++}
	r:=comparisonReport{Reference:ref.info,Candidate:candidate.info,Identical:p==len(a)&&p==len(b),SizeDelta:len(b)-len(a),CommonPrefix:p,CommonSuffix:q,FirstDifference:p}
	if r.Identical {
		r.FirstDifference=-1
		r.Conclusion="Obrazy po rozpakowaniu są identyczne bajtowo. Nie zmieniono uprawnień TFTP."
	}else{
		r.Conclusion=fmt.Sprintf("Różne obrazy: pierwsza różnica na pozycji %d (0x%X). Nie przenoś nagłówka ani podpisu. Zgodność fragmentów i przeliczenie sum nie wystarczą do akceptacji przez R21.",p,p)
	}
	return r
}
