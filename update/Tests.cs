using System;
using System.IO;
using System.Text;
class Tests {
    static void Check(bool ok,string label){
        if(!ok)throw new Exception(label);
        Console.WriteLine("PASS "+label);
    }
    static void Main(){
        string stock="7728ce76f15d60d2122008429fa442718538a3e28ac5665a73675d5dad882318";
        string mod="70a5f2fcefff009533c4cbd0d64f54bb9e39158376aaaa8a9cf95bcc50684a9b";
        Check(Checks.Match(stock.ToUpperInvariant(),"?").Contains("Stock | Initramfs RAM"),"stock hash");
        Check(!Checks.Match(stock,"?").Contains("BLOCK"),"unknown layout");
        Check(Checks.Match(mod,"Stock").Contains("BLOCK"),"wrong layout");
        Check(Checks.Match(mod,"Mod").Contains("local sample"),"local sample");
        Check(Checks.Match("bad","Mod").Contains("UNKNOWN"),"unknown image");
        Check(Checks.Private("192.168.10.1") && !Checks.Private("8.8.8.8") && !Checks.Private("192.168.10.1/test"),"LAN address");
        byte[] rrq=Encoding.ASCII.GetBytes("\0\u0001recovery.bin\0octet\0blksize\01468\0");
        Check(Checks.Request(rrq)=="recovery.bin","read request");
        rrq[1]=2;
        Check(Checks.Request(rrq)==null,"write ignored");
        Check(Checks.Request(new byte[3])==null,"truncated request");
        string path=Path.GetTempFileName();
        try {
            File.WriteAllBytes(path,Encoding.ASCII.GetBytes("123456789"));
            string report=Checks.Inspect(path,"?");
            Check(report.Contains("CBF43926") && report.Contains("25F9E794323B453885F5181F1B624D0B") && report.Contains("15E2B0D3C33891EBB0F1EF609EC419420C20E320CE94C65FBC8C3312448EB225"),"three checksums");
        }finally{File.Delete(path);}
    }
}
