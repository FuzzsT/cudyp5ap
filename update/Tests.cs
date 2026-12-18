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
    static void Main(){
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
