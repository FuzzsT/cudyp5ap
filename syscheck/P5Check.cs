using System;
using System.IO;
using System.Text;
using System.Net;
using System.Diagnostics;
using System.Security.Cryptography;
using System.Reflection;
using System.Text.RegularExpressions;

class P5Check {
    const string Name="openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-sysupgrade.bin";
    const string Url="https://github.com/MayorBug/openwrtP5nss/releases/download/p5-46165681280-1/openwrt-qualcommax-ipq50xx-cudy_p5-squashfs-sysupgrade.bin";
    const string Hash="8f1d9861ff93befe9c33d90d02af3abcdceef06478f173df519aad223d50c022";
    static string root=AppDomain.CurrentDomain.BaseDirectory;
    static void Check(Stream f) {
        f.Position=0;
        using(var sha=SHA256.Create())
            if(f.Length!=16343297 || BitConverter.ToString(sha.ComputeHash(f)).Replace("-","").ToLowerInvariant()!=Hash)
                throw new Exception("Niezgodny rozmiar lub SHA256. Tylko wskazany build cudy_p5 dual.");
        f.Position=0;
    }
    static string Prepare(string input) {
        string dst=Path.Combine(root,Name);
        if(input!=null) {
            using(var f=File.OpenRead(input)) Check(f);
        }
        if(!File.Exists(dst)) {
            string temp=Path.Combine(root,Guid.NewGuid().ToString("N")+".part");
            try {
                if(input!=null) File.Copy(input,temp);
                else {
                    Console.WriteLine("Pobieranie z MayorBug/openwrtP5nss...");
                    ServicePointManager.SecurityProtocol=SecurityProtocolType.Tls12;
                    using(var w=new WebClient()) {w.Headers["User-Agent"]="P5Check"; w.DownloadFile(Url,temp);}
                }
                using(var f=File.OpenRead(temp)) Check(f);
                File.Move(temp,dst);
            } finally {if(File.Exists(temp)) File.Delete(temp);}
        }
        using(var f=File.OpenRead(dst)) Check(f);
        Console.WriteLine("SHA256 OK | Plik do sprawdzenia: "+dst);
        return dst;
    }
    static string Host(string ip) {
        if(ip==null || !Regex.IsMatch(ip,@"\A(?:10|192\.168|172\.(?:1[6-9]|2[0-9]|3[01]))\.[0-9.]+\z"))
            throw new Exception("Wymagany prywatny IPv4.");
        IPAddress addr;
        if(!IPAddress.TryParse(ip,out addr) || addr.ToString()!=ip || ip.Split('.').Length!=4)
            throw new Exception("Bledny IPv4");
        return ip;
    }
    static void Test(string host,FileStream file) {
        string script;
        using(var r=new StreamReader(Assembly.GetExecutingAssembly().GetManifestResourceStream("check.sh")))
            script=r.ReadToEnd().Replace("\r","");
        string shell="sh -c '"+script.Replace("'","'\\''")+"' p5 "+(file==null?"check":"test");
        string ssh=Path.Combine(Environment.SystemDirectory,"OpenSSH","ssh.exe");
        if(!File.Exists(ssh)) throw new Exception("Zainstaluj klienta OpenSSH Windows.");
        string args="-T -o ConnectTimeout=10 -o StrictHostKeyChecking=ask root@"+Host(host)+" \""+
            Regex.Replace(shell,@"(\\*)""",m=>m.Groups[1].Value+m.Groups[1].Value+"\\\"")+"\"";
        var config=new ProcessStartInfo(ssh,args){UseShellExecute=false,RedirectStandardInput=true,RedirectStandardOutput=true};
        using(var p=Process.Start(config)) {
            var output=p.StandardOutput.ReadToEndAsync();
            if(file!=null) {Check(file);file.CopyTo(p.StandardInput.BaseStream);}
            p.StandardInput.Close();
            if(!p.WaitForExit(150000)) {p.Kill(); throw new Exception("Timeout SSH");}
            string result=output.Result;
            Console.WriteLine(result);
            if(p.ExitCode!=0 || !result.Contains(file==null?"P5_DUAL_OK":"P5_IMAGE_TEST_OK"))
                throw new Exception("Test SSH niezaliczony. Nie instaluj i nie wymuszaj aktualizacji.");
        }
    }
    static int Main(string[] args) {
        bool ci=args.Length==1 && args[0]=="--prepare";
        try {
            Console.WriteLine("Cudy P5 | OpenWrt dual | p5-46165681280-1 | BEZ FLASHOWANIA");
            Console.WriteLine("Nie dla fabrycznego panelu Cudy, TFTP ani ubootmod.");
            if(args.Length>1) throw new Exception("Podaj jeden plik.");
            string path=Prepare(ci || args.Length==0 ? null : args[0]);
            if(ci) return 0;
            Console.Write("Adres IP OpenWrt (ENTER = koniec bez testu): ");
            string host=Console.ReadLine();
            if(String.IsNullOrEmpty(host)) return 0;
            Console.WriteLine("Sprawdz odcisk klucza SSH routera. Dwa polaczenia jako root.");
            Test(host,null);
            Console.Write("Wyslac BIN do /tmp i wykonac sysupgrade -T? Wpisz TEST: ");
            if(Console.ReadLine()!="TEST") return 0;
            using(var f=File.OpenRead(path)) Test(host,f);
            Console.WriteLine("Test obrazu OK. Bez zapisu NAND. To nie jest gwarancja uruchomienia.");
            return 0;
        } catch(Exception e) {Console.Error.WriteLine("STOP: "+e.Message);return 1;}
        finally {if(!ci && !Console.IsInputRedirected) {Console.WriteLine("ENTER");Console.ReadLine();}}
    }
}
