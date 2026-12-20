using System;
using System.IO;
using System.Text;
using System.Net;
using System.Net.Sockets;
using System.Threading;
using System.Threading.Tasks;
class Tests {
    static void Check(bool ok,string label){
        if(!ok)throw new Exception(label);
        Console.WriteLine("PASS "+label);
    }
    static void Transfer(int size,bool drop){
        using(var client=new UdpClient(new IPEndPoint(IPAddress.Loopback,0))){
            client.Client.ReceiveTimeout=4000;
            var addr=(IPEndPoint)client.Client.LocalEndPoint;
            byte[] data=new byte[size];new Random(7).NextBytes(data);
            var job=Task.Run(()=>Ram.Send(IPAddress.Loopback,addr,data,CancellationToken.None,350));
            IPEndPoint src=null;
            for(int id=1;id<=size/512+1;id++){
                byte[] p=client.Receive(ref src);
                if(drop && id==1){
                    byte[] retry=client.Receive(ref src);
                    Check(Convert.ToBase64String(p)==Convert.ToBase64String(retry),"retry after lost ACK");
                    client.Send(new byte[]{0,4,0,0},4,src);
                }
                int start=(id-1)*512;
                if(p.Length!=4+Math.Min(512,size-start)||p[0]!=0||p[1]!=3||p[2]*256+p[3]!=id)throw new Exception("DATA");
                for(int i=4;i<p.Length;i++)if(p[i]!=data[start+i-4])throw new Exception("payload");
                client.Send(new byte[]{0,4,p[2],p[3]},4,src);
            }
            Check(job.Wait(3000),"UDP loopback "+size);
        }
    }
    static void Reject<T>(Action action,string label) where T:Exception {
        try { action(); } catch(T) { Check(true,label); return; }
        throw new Exception("Allowed invalid input: "+label);
    }
    static void Plans(){
        const string gw="192.168.1.1",mask="255.255.255.0",lo="192.168.1.100",hi="192.168.1.200",pc="192.168.1.129";
        Check(ApPlan.Create(gw,mask,lo,hi,"192.168.1.2",pc).Contains("http://192.168.1.2/"),"AP plan /24");
        Check(ApPlan.Create("10.0.5.1","255.255.254.0","10.0.4.10","10.0.4.240","10.0.4.255","10.0.4.20").Contains("10.0.4.0"),"AP plan /23");
        foreach(var ap in new[]{gw,lo,hi,"192.168.1.150","192.168.1.0","192.168.1.255","192.168.2.2","192.168.1.02","192.168.1.2/","8.8.8.8","::1",""}) {
            Reject<ArgumentException>(()=>ApPlan.Create(gw,mask,lo,hi,ap,pc),"reject AP "+ap);
        }
        Reject<ArgumentException>(()=>ApPlan.Create(gw,mask,lo,hi,"192.168.1.5","192.168.1.5"),"PC collision");
        Reject<ArgumentException>(()=>ApPlan.Create(gw,mask,hi,lo,"192.168.1.2",pc),"reversed pool");
        Reject<ArgumentException>(()=>ApPlan.Create(gw,mask,gw,hi,"192.168.1.2",pc),"gateway in pool");
        foreach(var m in new[]{"0.0.0.0","255.0.255.0","255.255.255.254","255.255.255.255","255.0.0.0"})
            Reject<ArgumentException>(()=>ApPlan.Create(gw,m,lo,hi,"192.168.1.2",pc),"mask "+m);
    }
    static void Recovery(){
        Check(StockRecovery.ValidHost(new Uri(StockRecovery.Url)),"R21 vendor HTTPS");
        foreach (var url in new[]{"http://www.cudy.com/x","https://www.cudy.com.example.org/x","https://example.org@www.cudy.com/x","https://www.cudy.com:8443/x"})
            Check(!StockRecovery.ValidHost(new Uri(url)),"refuse redirect "+url);
        Check(Checks.Match(StockRecovery.BinHash,"Stock").Contains("R21"),"stock identification");
        Check(Checks.Match(StockRecovery.ZipHash,"Mod").Contains("BLOCK"),"stock ZIP mod layout");
        Reject<InvalidDataException>(()=>StockRecovery.ReadExact(new MemoryStream(new byte[5]),6),"download truncated");
        Reject<InvalidDataException>(()=>StockRecovery.ReadExact(new MemoryStream(new byte[7]),6),"download too large");
        string dir=Directory.CreateDirectory(Path.Combine(Path.GetTempPath(),Guid.NewGuid().ToString("N"))).FullName;
        try{
            string fake=Path.Combine(dir,"recovery.bin");
            foreach(int size in new[]{1,16374010,StockRecovery.ZipSize,StockRecovery.BinSize}) {
                using(var f=File.Create(fake)) f.SetLength(size);
                Reject<InvalidDataException>(()=>StockRecovery.Local(fake),"reject wrong input "+size);
            }
            Reject<InvalidDataException>(()=>StockRecovery.Export(new byte[StockRecovery.BinSize],dir),"recheck before writing");
            Check(Directory.GetDirectories(dir).Length==0 && Directory.GetFiles(dir).Length==1,"failed export leaves no folder");
        }finally{Directory.Delete(dir,true);}
    }
    static void TestJounin(string zip,string folder){
        int port;
        using(var free=new UdpClient(new IPEndPoint(IPAddress.Loopback,0)))
            port=((IPEndPoint)free.Client.LocalEndPoint).Port;
        Console.WriteLine("Testing "+Path.GetFileName(zip)+" on loopback port "+port);
        using(var server=Jounin.Start(zip,folder,IPAddress.Loopback,port)){
            try{
                Jounin.Verify(IPAddress.Loopback,port);
                Check(!server.HasExited,"R21 read back through "+Path.GetFileName(zip)+" with exact length and SHA-256");
            }finally{
                if(!server.HasExited) {server.Kill(); server.WaitForExit(5000);}
            }
        }
    }
    static void RealPackage(string[] args){
        string dir=Directory.CreateDirectory(Path.Combine(Path.GetTempPath(),Guid.NewGuid().ToString("N"))).FullName;
        try{
            byte[] data=StockRecovery.Download();
            Check(data.Length==StockRecovery.BinSize,"pinned Cudy ZIP and inner BIN SHA-256");
            string output=StockRecovery.Export(data,dir);
            var folder=Path.GetDirectoryName(output);
            Check(Path.GetFileName(output)=="recovery.bin" && Directory.GetFileSystemEntries(folder).Length==1,"isolated TFTP folder");
            Check(StockRecovery.Local(output).Length==StockRecovery.BinSize,"reopened stock file "+StockRecovery.BinHash);
            string again=StockRecovery.Export(data,dir);
            Check(output!=again && File.Exists(output),"no overwrite");
            data[data.Length-1]^=1;
            Reject<InvalidDataException>(()=>StockRecovery.Export(data,dir),"one-byte change rejected");
            Check(Directory.GetDirectories(dir).Length==2,"no partial output");
            for(int i=1;i<args.Length;i++) TestJounin(args[i],folder);
        }finally{Directory.Delete(dir,true);}
    }
    [STAThread] static void Main(string[] args){
        if (args.Length>=1 && args[0]=="--check-r21") { RealPackage(args); return; }
        string ini=Jounin.Profile(@"C:\P5\root",IPAddress.Loopback,15069);
        Check(ini.Contains("Services=1\r\nSecurityLevel=3") && ini.Contains("LocalIP=127.0.0.1\r\nTftpPort=15069"),"read-only local profile");
        Reject<IOException>(()=>Jounin.Profile(@"C:\P5\root",IPAddress.Any,69),"wildcard rejected");
        Reject<IOException>(()=>Jounin.Verify(IPAddress.Parse("192.168.1.1"),69),"no TFTP client connection to router");
        Plans();
        Recovery();
        using(var form=new Dashboard(new string[0])) Check(form.Text.Contains("1.6.1"),"construct Windows dashboard");
        Transfer(512,true);
        Transfer(428652,false);
        Check(Ram.Crc(Encoding.ASCII.GetBytes("123456789"))=="CBF43926","RAM CRC");
        Check(!Ram.Valid(new byte[428652]),"invalid ELF blocked");
        var request=Encoding.ASCII.GetBytes("\0\u0001"+Ram.FileName+"\0octet\0");
        Check(Ram.Allowed(IPAddress.Parse("192.168.1.1"),request),"RAM peer");
        Check(!Ram.Allowed(IPAddress.Parse("192.168.1.2"),request),"wrong peer blocked");
        Check(!Ram.Allowed(IPAddress.Parse("192.168.1.1"),Encoding.ASCII.GetBytes("\0\u0001recovery.bin\0octet\0")),"stock RRQ blocked");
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
