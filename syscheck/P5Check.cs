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
            Console.WriteLine("SHA256 OK | Wybrany BIN: "+input);
            return input;
        }
        if(!File.Exists(dst)) {
            string temp=Path.Combine(root,Guid.NewGuid().ToString("N")+".part");
            try {
                {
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
    static int port=22;
    static string report;
    static void Log(string message) {
        Console.WriteLine(message);
        if(report!=null) File.AppendAllText(report,message+Environment.NewLine);
    }
    static void Test(string host,FileStream file) {
        string script;
        using(var r=new StreamReader(Assembly.GetExecutingAssembly().GetManifestResourceStream("check.sh")))
            script="exec 2>&1\n"+r.ReadToEnd().Replace("\r","");
        string shell="sh -c '"+script.Replace("'","'\\''")+"' p5 "+(file==null?"check":"test");
        string ssh=Path.Combine(Environment.SystemDirectory,"OpenSSH","ssh.exe");
        if(!File.Exists(ssh)) throw new Exception("Zainstaluj klienta OpenSSH Windows.");
        string args="-T "+(port==22?"":"-p "+port+" ")+"-o ConnectTimeout=10 -o StrictHostKeyChecking=ask root@"+Host(host)+" \""+
            Regex.Replace(shell,@"(\\*)""",m=>m.Groups[1].Value+m.Groups[1].Value+"\\\"")+"\"";
        var config=new ProcessStartInfo(ssh,args){UseShellExecute=false,RedirectStandardInput=true,RedirectStandardOutput=true,RedirectStandardError=true};
        if(file!=null) Check(file);
        // Framework builds the stdin writer with Console.InputEncoding and
        // flushes its preamble before BaseStream becomes available.
        using(var p=Process.Start(config)) {
            var errors=new StringBuilder();
            p.ErrorDataReceived+=delegate(object source,DataReceivedEventArgs e) {
                if(e.Data!=null) {
                    Console.Error.WriteLine(e.Data);
                    if(errors.Length<32768) errors.AppendLine(e.Data);
                }
            };
            p.BeginErrorReadLine();
            var output=p.StandardOutput.ReadToEndAsync();
            var sender=System.Threading.Tasks.Task.Run(delegate {
                using(var input=p.StandardInput.BaseStream) {
                    if(file!=null) file.CopyTo(input);
                }
            });
            if(!p.WaitForExit(150000)) {
                p.Kill();
                p.WaitForExit(5000);
                throw new Exception("Timeout SSH (150 s), sprawdz polaczenie i wolne miejsce w /tmp.");
            }
            p.WaitForExit();
            if(!output.Wait(5000)) throw new Exception("Brak konca raportu SSH.");
            string result=output.Result;
            Log(result);
            Log("SSH exit: "+p.ExitCode);
            if(p.ExitCode!=0) Log(Diagnosis.Explain(result+Environment.NewLine+errors.ToString()));
            if(p.ExitCode==255) throw new Exception("Blad SSH. Sprawdz adres, port "+port+", klucz hosta i dostep root.");
            string marker=file==null?"P5_DUAL_OK":"P5_IMAGE_TEST_OK";
            if(p.ExitCode!=0 || !Array.Exists(result.Split('\n'),line=>line.Trim()==marker))
                throw new Exception("Test niezaliczony. Sprawdz raport. Nie wymuszaj aktualizacji.");
            try {if(!sender.Wait(5000)) throw new Exception("Timeout przesylania.");}
            catch(AggregateException) {throw new Exception("Przerwany transfer SSH.");}
        }
    }
    static int Main(string[] args) {
        bool ci=args.Length==1 && args[0]=="--prepare";
        try {
            Console.InputEncoding=new UTF8Encoding(false);
            Console.WriteLine("Cudy P5 | OpenWrt dual | p5-46165681280-1 | BEZ FLASHOWANIA");
            Console.WriteLine("Nie dla fabrycznego panelu Cudy, TFTP ani ubootmod.");
            if(args.Length>1) throw new Exception("Podaj jeden plik.");
            if(ci) {Prepare(null);return 0;}
            if(args.Length==1) {
                string ext=Path.GetExtension(args[0]).ToLowerInvariant();
                if(ext==".txt" || ext==".log") {Diagnosis.Read(args[0]);return 0;}
            }
            Console.WriteLine("Aby przeanalizowac raport offline, przeciagnij TXT lub LOG na P5Check.exe.");
            string path=args.Length==1 ? Prepare(args[0]) : null;
            Console.WriteLine("Diagnostyka SSH bez pobierania: wpisz IP lub IP:port, np. 192.168.1.1:22.");
            Console.Write("ENTER = tylko przygotuj BIN | adres: ");
            string host=(Console.ReadLine()??"").Trim();
            if(host.Length==0 && path==null) {Prepare(null);return 0;}
            if(String.IsNullOrEmpty(host)) return 0;
            Console.WriteLine("Sprawdz odcisk klucza SSH routera. Dwa polaczenia jako root.");
            string[] parts=host.Split(':');
            if(parts.Length>2 || (parts.Length==2 && (!Int32.TryParse(parts[1],out port) || port<1 || port>65535))) throw new Exception("Nieprawidlowy port SSH.");
            host=Host(parts[0]);
            report=Path.Combine(root,"P5-report-"+DateTime.Now.ToString("yyyyMMdd-HHmmss-fff")+".txt");
            Console.WriteLine("Raport: "+report);
            Log("P5Check RC4 | test platformy | SSH");
            Test(host,null);
            Console.Write("ENTER = koniec diagnostyki | TEST = przygotuj BIN, wyslij do /tmp i wykonaj sysupgrade -T: ");
            if(Console.ReadLine()!="TEST") return 0;
            if(path==null) path=Prepare(null);
            Log(Name+" SHA256 OK "+Hash);
            using(var f=File.OpenRead(path)) Test(host,f);
            Console.WriteLine("Test obrazu OK. Bez zapisu NAND. To nie jest gwarancja uruchomienia.");
            return 0;
        } catch(WebException e) {Console.Error.WriteLine("STOP: Pobieranie nieudane. Pobierz BIN na komputerze z internetem i przeciagnij go na EXE: "+Url+" | "+e.Status);return 1;} catch(Exception e) {Console.Error.WriteLine("STOP: "+e.Message);try {if(report!=null) File.AppendAllText(report,"STOP: "+e.Message+Environment.NewLine);} catch(IOException) {} catch(UnauthorizedAccessException) {}return 1;}
        finally {if(!ci && !Console.IsInputRedirected) {Console.WriteLine("ENTER");Console.ReadLine();}}
    }
}
