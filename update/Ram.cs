using System;
using System.IO;
using System.Net;
using System.Net.Sockets;
using System.Threading;
using System.Threading.Tasks;
using System.Security.Cryptography;
using System.Windows.Forms;

static class Ram {
    public const string FileName="p5-ramtest-NOT-FOR-FLASH.elf";
    public const string Release="https://github.com/MayorBug/ubootP5webui/releases/tag/p5-47195808246-1";
    public const string Hash="56ff7582a0c47807115b62d92aa84dcd170c19b470b1e93d2fbadd09e7e00523";
    public static string Crc(byte[] data){
        uint c=0xffffffff;
        foreach(byte b in data){c^=b;for(int i=0;i<8;i++)c=(c&1)==0?c>>1:(c>>1)^0xedb88320u;}
        return (~c).ToString("X8");
    }
    public static bool Valid(byte[] data){
        if(data.Length!=428652)return false;
        using(var sha=SHA256.Create())return BitConverter.ToString(sha.ComputeHash(data)).Replace("-","").ToLowerInvariant()==Hash;
    }
    public static bool Allowed(IPAddress ip,byte[] packet){
        return ip.Equals(IPAddress.Parse("192.168.1.1")) && Checks.Request(packet)==FileName;
    }
    public static void Send(IPAddress local,IPEndPoint peer,byte[] data,CancellationToken cancel,int timeout){
        using(var socket=new UdpClient(new IPEndPoint(local,0))){
            socket.Connect(peer);
            for(int offset=0,id=1;;offset+=512,id++){
                cancel.ThrowIfCancellationRequested();
                int count=Math.Min(512,data.Length-offset);
                byte[] p=new byte[count+4];
                p[1]=3;p[2]=(byte)(id>>8);p[3]=(byte)id;
                Buffer.BlockCopy(data,offset,p,4,count);
                bool ok=false;
                for(int attempt=0;attempt<5 && !ok;attempt++){
                    cancel.ThrowIfCancellationRequested();
                    socket.Send(p,p.Length);
                    var clock=System.Diagnostics.Stopwatch.StartNew();
                    while(clock.ElapsedMilliseconds<timeout){
                        cancel.ThrowIfCancellationRequested();
                        if(!socket.Client.Poll(50000,SelectMode.SelectRead))continue;
                        IPEndPoint src=null;
                        byte[] a=socket.Receive(ref src);
                        if(a.Length>=4 && a[0]==0 && a[1]==5)throw new IOException("TFTP ERROR "+(a[2]*256+a[3]));
                        if(a.Length==4 && a[0]==0 && a[1]==4 && a[2]==p[2] && a[3]==p[3]){ok=true;break;}
                    }
                }
                if(!ok)throw new IOException("Brak ACK dla bloku "+id);
                if(count<512)return;
            }
        }
    }
}

partial class Dashboard {
    CancellationTokenSource active;
    async void ServeRam(){
        if (TemporaryInUse()) return;
        if(active!=null || listener!=null || exporting){Print("Zatrzymaj poprzednia sesje.");return;}
        if(!ethernet.Text.StartsWith("192.168.1.88 | ")){Print("Ustaw Ethernet 192.168.1.88/24, odswiez liste i wybierz ten adres.");return;}
        byte[] image;
        try{
            using(var d=new OpenFileDialog{Filter="RAM test ELF|*.elf",FileName=Ram.FileName}){
                if(d.ShowDialog()!=DialogResult.OK)return;
                using(var f=File.OpenRead(d.FileName)){
                    if(f.Length!=428652)throw new IOException("Rozmiar ELF nie pasuje do wydania.");
                    image=new BinaryReader(f).ReadBytes(428652);
                }
            }
            if(!Ram.Valid(image)){Print("Nieprawidlowa suma ELF. Transfer zablokowany.");return;}
            if(MessageBox.Show("Tylko P5 256 MiB RAM / 128 MiB NAND, izolowany LAN i konsola UART 115200. Udostepnic ELF do jednego testu RAM?","MayorBug RAM",MessageBoxButtons.YesNo,MessageBoxIcon.Warning,MessageBoxDefaultButton.Button2)!=DialogResult.Yes)return;
        }catch(Exception e){Print(e.Message);return;}
        var token=new CancellationTokenSource();
        active=token;ethernet.Enabled=false;
        try{
            var local=IPAddress.Parse("192.168.1.88");
            using(var server=new UdpClient(new IPEndPoint(local,69)))
            using(token.Token.Register(()=>server.Close())){
                token.CancelAfter(300000);
                Print("TFTP RAM | 192.168.1.88:69 | 5 min | "+Ram.FileName+"\r\nSHA256 "+Ram.Hash+"\r\n428652 B | CRC32 "+Ram.Crc(image)+" | Sprawdz obie wartosci w UART przed bootelf.");
                for(;;){
                    var rrq=await server.ReceiveAsync();
                    if(!Ram.Allowed(rrq.RemoteEndPoint.Address,rrq.Buffer))continue;
                    Print("Transfer RAM do "+rrq.RemoteEndPoint);
                    await Task.Run(()=>Ram.Send(local,rrq.RemoteEndPoint,image,token.Token,1500));
                    Print("ACK ostatniego bloku. Sprawdz rozmiar i CRC32 w UART. Transfer nie potwierdza uruchomienia.");
                    break;
                }
            }
        }catch(Exception e){if(!IsDisposed)Print(token.IsCancellationRequested?"TFTP zatrzymany lub uplynal limit czasu.":e.Message);}
        finally{active=null;token.Dispose();if(!IsDisposed)ethernet.Enabled=true;}
    }
}
