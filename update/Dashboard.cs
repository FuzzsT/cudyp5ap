using System;
using System.IO;
using System.Text;
using System.Net;
using System.Net.Sockets;
using System.Net.NetworkInformation;
using System.Security.Cryptography;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.Threading;
using System.Windows.Forms;

static class Checks {
    static readonly Dictionary<string,string> refs = new Dictionary<string,string>(StringComparer.OrdinalIgnoreCase) {
        {"7728ce76f15d60d2122008429fa442718538a3e28ac5665a73675d5dad882318","Stock | Initramfs RAM"},
        {"84a5f174c45b1b000a0eff05f1e70a55fac6da69951362a13773a433d46e7c92","Mod | Initramfs RAM"},
        {"e6dedabfaf1b664c804b62c039c7bf22d7b8fee78c02951c2286e3270785d41a","Stock | Factory UBI"},
        {"d32546b07c8576b1c48c14b217ee25a81938f9a7ebcc13b7b8fd894031fef338","Mod | Factory UBI"},
        {"8f1d9861ff93befe9c33d90d02af3abcdceef06478f173df519aad223d50c022","Stock | Sysupgrade"},
        {"70a5f2fcefff009533c4cbd0d64f54bb9e39158376aaaa8a9cf95bcc50684a9b","Mod | Sysupgrade (local sample)"}
    };
    public static string Match(string hash, string layout) {
        if (String.Equals(hash,StockRecovery.ZipHash,StringComparison.OrdinalIgnoreCase) ||
            String.Equals(hash,StockRecovery.BinHash,StringComparison.OrdinalIgnoreCase))
            return "Cudy R21 2.4.27 | " + (String.Equals(hash,StockRecovery.ZipHash,StringComparison.OrdinalIgnoreCase) ? "ZIP" : "BIN") +
                (layout == "Stock" ? " | zgodny SHA-256 probki, sprawdz etykiete i bootloader" : " | BLOCK: wymagany fabryczny uklad") +
                "\r\nNie jest to ramdysk. Podpis weryfikuje router.";
        if(string.Equals(hash,Ram.Hash,StringComparison.OrdinalIgnoreCase))return "MayorBug RAM ELF | Tylko UART + TFTP | Nigdy nie zapisuj do NAND";
        string kind;
        if(!refs.TryGetValue(hash,out kind)) return "UNKNOWN SHA256 | Nie instaluj";
        string result = "REFERENCE HASH MATCH | "+kind;
        if(layout=="?") result+=" | NAND niepotwierdzony";
        else if(!kind.StartsWith(layout+" |")) result+=" | BLOCK: NAND mismatch";
        else result+=" | Zgodny z wybranym profilem";
        return result+"\r\nFabryczny panel Cudy: nie instaluj tego obrazu.";
    }
    public static string Inspect(string path,string layout) {
        using(var f=File.OpenRead(path))
        using(var sha=SHA256.Create())
        using(var md=MD5.Create()){
            if(f.Length<1 || f.Length>134217728) throw new IOException("Limit 1 B - 128 MiB");
            byte[] buf=new byte[65536];
            uint crc=0xffffffff;
            int n;
            while((n=f.Read(buf,0,buf.Length))>0){
                sha.TransformBlock(buf,0,n,buf,0);
                md.TransformBlock(buf,0,n,buf,0);
                for(int i=0;i<n;i++){
                    crc ^= buf[i];
                    for(int j=0;j<8;j++) crc=(crc&1)==0 ? crc>>1 : (crc>>1)^0xedb88320u;
                }
            }
            sha.TransformFinalBlock(buf,0,0);
            md.TransformFinalBlock(buf,0,0);
            string h=BitConverter.ToString(sha.Hash).Replace("-","");
            return path+" ("+f.Length+" B)\r\nSHA256 "+h+"\r\nMD5 "+BitConverter.ToString(md.Hash).Replace("-","")+
                "\r\nCRC32 "+(~crc).ToString("X8")+"\r\n"+Match(h,layout);
        }
    }
    public static string Request(byte[] p) {
        if(p.Length<10 || p.Length>512 || p[0]!=0 || p[1]!=1 || p[p.Length-1]!=0) return null;
        string[] fields=Encoding.ASCII.GetString(p,2,p.Length-2).Split('\0');
        if(fields.Length%2!=1 || fields.Length<3 || !fields[1].Equals("octet",StringComparison.OrdinalIgnoreCase)) return null;
        for(int i=0;i<fields.Length-1;i++) if(fields[i].Length==0) return null;
        for(int i=2;i<p.Length;i++) if(p[i]!=0 && (p[i]<32 || p[i]>126)) return null;
        return fields[0];
    }
    public static bool Private(string input) {
        IPAddress ip;
        if(!IPAddress.TryParse(input,out ip) || ip.ToString()!=input) return false;
        byte[] b=ip.GetAddressBytes();
        return b.Length==4 && (b[0]==10 || (b[0]==172 && b[1]>=16 && b[1]<=31) || (b[0]==192 && b[1]==168));
    }
}

partial class Dashboard : Form {
    const string Updates="https://github.com/FuzzsT/cudyp5ap/actions/workflows/windows-aio.yml";
    TextBox ip=new TextBox(), log=new TextBox();
    ComboBox layout=new ComboBox(), ethernet=new ComboBox();
    readonly TabControl sections = new TabControl { Dock=DockStyle.Left, Width=292 };
    FlowLayoutPanel menu;
    void Page(string title) {
        var page = new TabPage(title) { BackColor=Color.FromArgb(15,28,44) };
        menu = new FlowLayoutPanel { Dock=DockStyle.Fill, Padding=new Padding(8,6,6,10), WrapContents=false,
            FlowDirection=FlowDirection.TopDown, AutoScroll=true, BackColor=page.BackColor };
        page.Controls.Add(menu);
        sections.TabPages.Add(page);
    }
    void SaveReport() {
        using (var d = new SaveFileDialog { FileName="P5-report.txt", Filter="Tekst|*.txt" })
            if (d.ShowDialog(this) == DialogResult.OK) File.WriteAllText(d.FileName,log.Text);
    }
    UdpClient listener;
    bool busy;
    [STAThread] static void Main(string[] args) {
        Application.EnableVisualStyles();
        if(args.Length>0 && args[0]=="/guided-recovery"){GuidedRecovery.Run(args);return;}
        if(args.Length>0 && args[0]=="/temporary-ap"){
            TemporaryWindow.Run(args);
            return;
        }
        if(args.Length==1 && args[0].Equals("/update",StringComparison.OrdinalIgnoreCase)){
            Process.Start(Updates);
            return;
        }
        Application.Run(new Dashboard(args));
    }
    void Print(string s) {
        if (log.TextLength > 1500000) {
            log.Select(0, 500000);
            log.SelectedText = "[Pominięto początek długiego raportu]\r\n";
        }
        log.AppendText(s+"\r\n\r\n");
    }
    void Add(string title,Action action) {
        Button b=new Button{Text=title,Width=242,Height=35,FlatStyle=FlatStyle.Flat,BackColor=Color.FromArgb(34,54,76),ForeColor=Color.White};
        b.Click+=delegate { try{action();}catch(Exception e){Print(e.Message);} };
        menu.Controls.Add(b);
    }
    void LabelFor(string s){
        menu.Controls.Add(new Label{Text=s,AutoSize=true,ForeColor=Color.LightSkyBlue,Margin=new Padding(3,10,3,3)});
    }
    void Open(string path){
        if(!Checks.Private(ip.Text.Trim())){Print("Podaj prywatny adres IPv4.");return;}
        Process.Start("http://"+ip.Text.Trim()+path);
    }
    async void Scan(string[] paths) {
        if(busy){Print("Poczekaj na zakonczenie analizy.");return;}
        busy=true;
        string profile=layout.Text;
        try{
            foreach(string path in paths){
                if(IsDisposed) return;
                try{
                    string result=await System.Threading.Tasks.Task.Run(()=>Checks.Inspect(path,profile));
                    if(!IsDisposed) Print("Profil "+profile+" | "+result);
                }catch(Exception e){if(!IsDisposed)Print(e.Message);}
            }
        }finally{busy=false;}
    }
    void Network(){
        if(active!=null || listener!=null){Print("Najpierw zatrzymaj monitor.");return;}
        ethernet.Items.Clear();
        foreach(var nic in NetworkInterface.GetAllNetworkInterfaces()){
            if(nic.OperationalStatus!=OperationalStatus.Up) continue;
            foreach(var addr in nic.GetIPProperties().UnicastAddresses){
                if(addr.Address.AddressFamily!=AddressFamily.InterNetwork)continue;
                Print(nic.Name+" | "+addr.Address);
                if(nic.NetworkInterfaceType==NetworkInterfaceType.Ethernet)
                    ethernet.Items.Add(addr.Address+" | "+nic.Name);
            }
        }
        if(ethernet.Items.Count==1)ethernet.SelectedIndex=0;
        if(ethernet.Items.Count==0)Print("Brak aktywnego Ethernet IPv4. Analiza plikow pozostaje dostepna.");
    }
    void Stop(){
        if(active!=null)active.Cancel();
        var c=listener; listener=null;
        if(c!=null){c.Close();Print("Monitor zatrzymany.");}
    }
    async void Listen(){
        if (TemporaryInUse()) return;
        if(active!=null || listener!=null || exporting){Print("Inna sesja jest aktywna.");return;}
        if(ethernet.SelectedIndex<0){Print("Wybierz Ethernet IPv4.");return;}
        UdpClient c=null;
        try{
            var addr=IPAddress.Parse(ethernet.Text.Split(' ')[0]);
            c=new UdpClient(new IPEndPoint(addr,69));
            listener=c;
            ethernet.Enabled=false;
            Print("Nasluch UDP "+addr+":69 | bez wysylania firmware");
            while(listener==c){
                var packet=await c.ReceiveAsync();
                if(listener!=c)break;
                string file=Checks.Request(packet.Buffer);
                if(file!=null)Print(DateTime.Now.ToString("HH:mm:ss")+" RRQ "+packet.RemoteEndPoint+" | "+file);
            }
        }catch(Exception e){if(!IsDisposed && (listener==c || c==null))Print(e.Message);}
        finally{
            if(c!=null)c.Close();
            if(listener==c)listener=null;
            if(!IsDisposed && listener==null)ethernet.Enabled=true;
        }
    }
    public Dashboard(string[] args){
        Text="Cudy P5 AIO 1.11.0 | AP i Tftpd64";
        Size=new Size(1040,790); MinimumSize=new Size(760,540);
        Font=new Font("Segoe UI",10);
        AutoScaleMode=AutoScaleMode.Font;
        log.Dock=DockStyle.Fill;log.Multiline=true;log.ReadOnly=true;
        log.ScrollBars=ScrollBars.Vertical;log.MaxLength=2000000;
        log.Font=new Font("Consolas",10);log.BackColor=Color.FromArgb(9,18,30);
        log.ForeColor=Color.FromArgb(154,239,210);
        var bar = new ToolStrip { Dock=DockStyle.Bottom, GripStyle=ToolStripGripStyle.Hidden, Padding=new Padding(8,4,8,4) };
        bar.Items.Add("Zapisz raport",null,delegate { try { SaveReport(); } catch(Exception e) { Print(e.Message); } });
        bar.Items.Add("Wyczyść",null,delegate { log.Clear(); });
        bar.Items.Add(new ToolStripSeparator());
        bar.Items.Add("GitHub Actions",null,delegate { try { Process.Start(Updates); } catch(Exception e) { Print(e.Message); } });
        Controls.Add(log);Controls.Add(sections);Controls.Add(bar);
        Page("AP");
        LabelFor("01   SIEĆ GŁÓWNA");
        Add("Asystent AP",StartGuide);
        Add("Plan AP bez flashowania",PlanAp);
        Add("Zapisz plan AP",SavePlan);
        Add("Wczytaj plan AP",LoadPlan);
        LabelFor("02   ADRES PANELU CUDY");
        ip.Text="192.168.10.1";ip.Width=242;menu.Controls.Add(ip);
        Add("Otwórz aktualny adres",()=>Open("/"));
        Add("Użyj nowego IP z planu",PanelAfterChange);
        Add("Sprawdź dostęp do panelu",CheckPanel);
        Add("Tymczasowe IP na 10 min",OpenTemporaryAddress);
        LabelFor("03   PO PODŁĄCZENIU P5");
        Add("Test AP",ShowClients);
        Page("TFTP");
        LabelFor("01   PROFIL NAND");
        layout.Width=242;layout.DropDownStyle=ComboBoxStyle.DropDownList;
        layout.Items.AddRange(new object[]{"?","Stock","Mod"});layout.SelectedIndex=0;menu.Controls.Add(layout);
        Add("Wybierz ZIP, BIN, ITB lub UBI",delegate{
            using(var d=new OpenFileDialog{Multiselect=true,Filter="Firmware|*.zip;*.bin;*.itb;*.ubi;*.elf|All|*.*"})
                if(d.ShowDialog()==DialogResult.OK)Scan(d.FileNames);
        });
        Add("Sprawdź folder EXE",delegate{
            var files=new List<string>();
            foreach(string path in Directory.GetFiles(Application.StartupPath)){
                string ext=Path.GetExtension(path).ToLowerInvariant();
                if(ext==".zip" || ext==".bin" || ext==".ubi" || ext==".itb")files.Add(path);
            }
            if(files.Count==0) Print("Brak obrazow obok EXE.");
            else Scan(files.ToArray());
        });
        LabelFor("02   PAKIET OFFLINE");
        Add("Pobierz pakiet offline",()=>Offline(true));
        Add("Wczytaj pakiet offline",()=>Offline(false));
        Add("Anuluj pobieranie pakietu",CancelOffline);
        LabelFor("03   POJEDYNCZE PLIKI");
        Add("ZIP lub BIN > recovery.bin",()=>PrepareStock(false));
        Add("Pobierz R21 > recovery.bin",()=>PrepareStock(true));
        LabelFor("04   SERWER TFTPD");
        Add("Recovery R21 | auto IP + TFTP",StartGuidedRecovery);
        Add("Kopiuj folder TFTP",CopyTftpFolder);
        Add("Test sieci dla Tftpd64",CheckTftpd);
        Add("Pobierz Tftpd 4.74 | ZIP",()=>Process.Start(Jounin.Releases));
        Add("Start i test Tftpd",StartPortable);
        Add("Strona Cudy | P5 1.0",()=>Process.Start(StockRecovery.Vendor));
        Add("Analizuj log Tftpd lub UART",ReadRecoveryLog);
        Page("Panel");
        LabelFor("ADRES Z ZAKŁADKI AP");
        Add("Panel Cudy",()=>Open("/"));
        Add("Ustawienia zaawansowane",()=>Open("/cgi-bin/luci/admin/panel"));
        Add("DHCP",()=>Open("/cgi-bin/luci/admin/services/dhcp/config/general"));
        Add("Diagnostyka Cudy",()=>Open("/cgi-bin/luci/admin/tools"));
        Add("Cudy | Firmware",()=>Open("/cgi-bin/luci/admin/system/autoupgrade"));
        Add("OpenWrt | Kopia i aktualizacja",delegate{
            if(MessageBox.Show("Czy router uruchomil juz OpenWrt? Dla firmware Cudy wybierz Nie.","Panel",MessageBoxButtons.YesNo,MessageBoxIcon.Question,MessageBoxDefaultButton.Button2)==DialogResult.Yes)Open("/cgi-bin/luci/admin/system/flash");
            else Open("/cgi-bin/luci/admin/system/autoupgrade");
        });
        Add("P5 LuCI Recovery",()=>Open("/cgi-bin/luci/admin/system/p5-aio-update"));
        Add("Kompilacje OpenWrt + LuCI",()=>Process.Start("https://github.com/FuzzsT/cudyp5ap/actions/workflows/p5-luci.yml"));
        Add("Kompilacje Web Recovery",()=>Process.Start("https://github.com/FuzzsT/cudyp5ap/actions/workflows/p5-web-recovery.yml"));
        Page("Monitor");
        LabelFor("MONITOR I UART");
        ethernet.Width=242;ethernet.DropDownStyle=ComboBoxStyle.DropDownList;menu.Controls.Add(ethernet);
        Add("Odśwież interfejsy",Network);
        Add("Monitor | tylko nasłuch",Listen);
        Add("Pobierz ELF | GitHub",()=>Process.Start(Ram.Release));
        Add("TFTP RAM | Start",ServeRam);
        Add("Instrukcja UART",()=>Process.Start("https://github.com/MayorBug/ubootP5webui/blob/main/INSTALL.md"));
        Add("Panel Recovery 192.168.1.1",()=>Process.Start("http://192.168.1.1/"));
        Add("Stop monitora lub RAM",delegate{Stop();if(active==null)ethernet.Enabled=true;});
        Add("Analizuj log Tftpd lub UART",ReadRecoveryLog);
        log.AllowDrop=true;
        log.DragEnter+=(s,e)=>{if(e.Data.GetDataPresent(DataFormats.FileDrop))e.Effect=DragDropEffects.Copy;};
        log.DragDrop+=(s,e)=>Scan((string[])e.Data.GetData(DataFormats.FileDrop));
        FormClosing+=delegate(object sender,FormClosingEventArgs e){
            if(exporting && e.CloseReason == CloseReason.UserClosing){e.Cancel=true;Print("Poczekaj na zakończenie operacji lub anuluj pobieranie pakietu.");return;}
            Stop();
        };
        Shown+=delegate{
            Print("Cudy P5 EU V1.0   /   R21\r\n\r\n1. Połącz komputer z głównym routerem.\r\n2. Wybierz „Asystent AP” i podaj zakres DHCP z głównego routera.\r\n3. Postępuj według instrukcji w oknie asystenta. Zmiany zapisujesz w panelu P5.");
            Print("TFTP służy do przywracania oryginalnego systemu. Przeciągnij obraz tutaj, aby sprawdzić sumy. W zakładce TFTP możesz też przeanalizować log.");
            try{Network();}catch(Exception e){Print(e.Message);}
            if(args.Length>0)Scan(args);
        };
    }
}
