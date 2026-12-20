using System;
using System.IO;
using System.Text;
using System.Net;
using System.Net.Sockets;
using System.Net.NetworkInformation;
using System.Runtime.InteropServices;
using System.Threading;
using System.Threading.Tasks;
using System.Windows.Forms;

class Tests {
    static void Check(bool ok,string label){
        if(!ok)throw new Exception(label);
        Console.WriteLine("PASS "+label);
    }
    static void Transfer(int size,bool drop){
        byte[] data=new byte[size];new Random(7).NextBytes(data);
        TransferBytes(data,drop);
    }
    static void TransferBytes(byte[] data,bool drop){
        int size=data.Length;
        using(var client=new UdpClient(new IPEndPoint(IPAddress.Loopback,0))){
            client.Client.ReceiveTimeout=4000;
            var addr=(IPEndPoint)client.Client.LocalEndPoint;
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
        Check(new ApPlan(gw,mask,lo,hi,"192.168.1.2",pc).Instructions.Contains("http://192.168.1.2/"),"AP plan /24");
        Check(new ApPlan("10.0.5.1","255.255.254.0","10.0.4.10","10.0.4.240","10.0.4.255","10.0.4.20").Instructions.Contains("10.0.4.0"),"AP plan /23");
        foreach(var ap in new[]{gw,lo,hi,"192.168.1.150","192.168.1.0","192.168.1.255","192.168.2.2","192.168.1.02","192.168.1.2/","8.8.8.8","::1",""}) {
            Reject<ArgumentException>(()=>new ApPlan(gw,mask,lo,hi,ap,pc),"reject AP "+ap);
        }
        Reject<ArgumentException>(()=>new ApPlan(gw,mask,lo,hi,"192.168.1.5","192.168.1.5"),"PC collision");
        Reject<ArgumentException>(()=>new ApPlan(gw,mask,hi,lo,"192.168.1.2",pc),"reversed pool");
        Reject<ArgumentException>(()=>new ApPlan(gw,mask,gw,hi,"192.168.1.2",pc),"gateway in pool");
        foreach(var m in new[]{"0.0.0.0","255.0.255.0","255.255.255.254","255.255.255.255","255.0.0.0"})
            Reject<ArgumentException>(()=>new ApPlan(gw,m,lo,hi,"192.168.1.2",pc),"mask "+m);
    }
    static void ApComparison(){
        const string gw="192.168.10.1",mask="255.255.255.0",lo="192.168.10.50",hi="192.168.10.80",pc="192.168.10.51";
        const string ap="192.168.10.2",dhcp="192.168.10.4";
        var plan=new ApPlan(gw,mask,lo,hi,ap,pc,dhcp);
        var item=new ClientAddress { IP=pc, Mask=mask, Gateway=gw, Dhcp=dhcp, Leased=true };
        Check(plan.Assess(item,false).StartsWith("ZGODNE"),"separate DHCP and gateway");
        Check(plan.Assess(item,true).StartsWith("SPRAWDŹ"),"multiple interfaces ambiguous");
        Check(new ApPlan(gw,mask,lo,hi,ap,pc).Assess(item,false).StartsWith("SPRAWDŹ"),"missing DHCP baseline");
        item.Dhcp=ap;
        Check(plan.Assess(item,false).Contains("P5 przydziela"),"P5 DHCP server still active");
        item.Dhcp=gw;
        Check(plan.Assess(item,false).StartsWith("BŁĄD"),"changed DHCP server");
        item.Dhcp=dhcp;
        item.Gateway=ap;
        Check(plan.Assess(item,false).Contains("P5 pełni"),"P5 still routing");
        item.Gateway="-";
        Check(plan.Assess(item,false).StartsWith("BŁĄD"),"missing gateway");
        item.Gateway=gw; item.Mask="255.255.0.0";
        Check(plan.Assess(item,false).StartsWith("BŁĄD"),"wrong mask");
        item.Mask=mask; item.Leased=false;
        Check(plan.Assess(item,false).StartsWith("SPRAWDŹ"),"static IP");
        item.Leased=true;
        foreach (var ip in new[]{ap,gw,dhcp,"169.254.1.9","192.168.11.51","-","192.168.10.255"}) {
            item.IP=ip;
            Check(plan.Assess(item,false).StartsWith("BŁĄD"),"bad lease "+ip);
        }
        foreach (var ip in new[]{lo,hi}) {
            item.IP=ip;
            Check(plan.Assess(item,false).StartsWith("ZGODNE"),"DHCP boundary "+ip);
        }
        item.IP="192.168.10.100";
        Check(plan.Assess(item,false).StartsWith("SPRAWDŹ"),"possible DHCP reservation");
        Check(ClientAddress.SingleV4(new[]{IPAddress.Any,IPAddress.IPv6Loopback,IPAddress.Parse(gw)})==gw,"IPv4 gateway only");
        Check(ClientAddress.SingleV4(new[]{IPAddress.Parse(gw),IPAddress.Parse(ap)})=="*","many gateways");
        Check(ClientAddress.SingleV4(new IPAddress[0])=="-","missing DHCP reported");
        Check(ApPlan.Parse(plan.Encode()).Instructions==plan.Instructions,"round trip plan");
        Reject<ArgumentException>(()=>new ApPlan(gw,mask,lo,hi,ap,pc,ap),"P5 conflicts with DHCP");
        Reject<InvalidDataException>(()=>ApPlan.Parse("P5AP1|broken"),"incomplete plan");
        Reject<InvalidDataException>(()=>ApPlan.Parse(plan.Encode()+"\nother"),"extra line");
        Reject<ArgumentException>(()=>ApPlan.Parse(plan.Encode().Replace(ap,"http://example.org")),"invalid imported host");
        string path=Path.GetTempFileName();
        try {
            File.WriteAllText(path,plan.Encode());
            Check(ApPlan.ReadFile(path).Encode()==plan.Encode(),"plan disk round trip");
            File.WriteAllBytes(path,new byte[257]);
            Reject<InvalidDataException>(()=>ApPlan.ReadFile(path),"oversized plan");
        } finally {File.Delete(path);}
    }
    static void LogCases(){
        const string ok="Connection received from 192.168.1.88 on port 50011\r\nRead request for file <recovery.bin>. Mode octet\r\n<recovery.bin>: sent 44546 blks, 22807419 bytes in 2 s. 0 blks resent\r\n";
        var a=RecoveryLog.Parse(ok);
        Check(a.Requests==1 && a.CompleteSizes==1 && a.LocalPeers==1 && a.OtherPeers==0 && !a.SignatureError,"self-test recognised");
        var b=RecoveryLog.Parse(ok+"Connection received from 192.168.1.1 on port 3500\nInvalid signatures!\nIMEI=000000000000000");
        Check(b.OtherPeers==1 && b.SignatureError && b.Summary().Contains("STOP"),"device rejection even after complete transfer");
        Check(!b.Summary().Contains("IMEI") && !b.Summary().Contains("0000000"),"raw log excluded");
        Check(RecoveryLog.Parse("Bad signature").SignatureError,"signature message");
        Check(RecoveryLog.Parse("File is invalid").BadImage,"vendor panel message");
        Check(RecoveryLog.Parse("Read request for file <other.bin>. Mode octet").OtherNames==1,"unexpected request");
        Check(RecoveryLog.Parse(ok.Replace("22807419","230")).WrongSizes==1,"partial transfer");
        Check(RecoveryLog.Parse(ok.Replace("22807419","invalid")).FormatError,"bad byte count");
        Check(RecoveryLog.Parse("MAX RETRIES while waiting for Ack block 20").AckError,"ack loss");
        Check(RecoveryLog.Parse("File <recovery.bin> : error 2 in system call").FileError,"file access error");
        Check(RecoveryLog.Parse("unrelated line").CompleteSizes==0,"no inferred upload");
        Reject<InvalidDataException>(()=>RecoveryLog.Parse("a\0b"),"binary file");
        Reject<InvalidDataException>(()=>RecoveryLog.Parse(new string('x',RecoveryLog.Limit+1)),"oversized log");
        string path=Path.GetTempFileName();
        try{
            File.WriteAllText(path,ok,Encoding.Unicode);
            Check(RecoveryLog.ReadFile(path).CompleteSizes==1,"UTF16 Tftpd log");
        } finally {File.Delete(path);}
    }
    sealed class FakeAddresses:IAddressStore {
        internal AddressRow? entry;
        internal int adds, removes;
        public AddressRow? Find(AddressRow key){ return entry; }
        public void Create(AddressRow item){
            if (entry.HasValue) throw new Exception("unexpected duplicate");
            adds++;
            item.Created=7654321;
            item.DadState=1;
            entry=item;
        }
        public void Remove(AddressRow item){
            if (!entry.HasValue || item.Created!=entry.Value.Created) throw new Exception("unowned entry");
            removes++;
            entry=null;
        }
    }

    static void TemporaryTests(){
        var plan=new ApPlan("192.168.10.1","255.255.254.0","192.168.10.100","192.168.10.150",
                            "192.168.10.2","192.168.10.101","192.168.10.1");
        Check(TemporaryAddress.Overlap(plan,"192.168.11.252","255.255.255.0"),"reject overlapping /24");
        Check(TemporaryAddress.Overlap(plan,"192.168.90.4","255.255.0.0"),"reject overlapping /16");
        Check(!TemporaryAddress.Overlap(plan,"169.254.7.6","255.255.0.0"),"APIPA link allowed");
        Check(!TemporaryAddress.Overlap(plan,"192.168.12.1","255.255.255.0"),"disjoint networks");
        Check(Marshal.SizeOf(typeof(AddressRow))==80 && Marshal.OffsetOf(typeof(AddressRow),"Created").ToInt32()==72,"Windows address ABI");
        var key=WindowsAddressStore.ForPlan(123,plan);
        Check(key.Valid==600 && key.Preferred==600 && key.Prefix==23 && key.Family==2 && key.Luid==123 &&
            new IPAddress(BitConverter.GetBytes(key.IPv4)).ToString()==plan.PC,"IP helper request fields");
        var db=new FakeAddresses();
        var session=new TemporaryAddress(db,key);
        session.Begin();
        Check(!session.Ready(),"wait for DAD");
        var live=db.entry.Value;
        live.DadState=4; live.Valid=live.Preferred=598; db.entry=live;
        Check(session.Ready(),"address ready after DAD");
        session.End(); session.End();
        Check(db.adds==1 && db.removes==1 && !db.entry.HasValue,"remove owned address exactly once");
        db.entry=live;
        var existing=new TemporaryAddress(db,key);
        Reject<InvalidOperationException>(existing.Begin,"existing address blocked");
        existing.End();
        Check(db.entry.HasValue && db.removes==1,"original address retained");
        db.entry=null;
        var expired=new TemporaryAddress(db,key); expired.Begin(); db.entry=null;
        expired.End();
        Check(db.removes==1,"no delete after expiry");
        var conflict=new TemporaryAddress(db,key); conflict.Begin();
        live=db.entry.Value; live.DadState=2; db.entry=live;
        Reject<InvalidOperationException>(()=>conflict.Ready(),"duplicate detected");
        conflict.End();
        Check(!db.entry.HasValue,"duplicate rolled back");
        for (int i=0;i<5;i++){
            db.entry=null;
            var changed=new TemporaryAddress(db,key); changed.Begin();
            live=db.entry.Value;
            if(i==0)live.Created++;
            if(i==1)live.Luid++;
            if(i==2)live.Prefix--;
            if(i==3)live.Valid=UInt32.MaxValue;
            if(i==4)live.SkipAsSource=1;
            db.entry=live;
            Reject<InvalidOperationException>(changed.End,"changed row not removed "+i);
            Check(db.entry.HasValue && db.removes==2,"preserve replacement "+i);
        }
        using(var owner=System.Diagnostics.Process.GetCurrentProcess())
        using(var dialog=new TemporaryWindow(plan,owner)){
            dialog.Show(); Application.DoEvents();
            Check(dialog.Visible,"temporary dialog opens without changes");
            dialog.Close();
        }
    }

    // Only the explicit CI invocation runs this check. No physical NIC is eligible.
    static void LoopbackAddress(){
        var db=new WindowsAddressStore();
        foreach(var nic in NetworkInterface.GetAllNetworkInterfaces()){
            if(nic.NetworkInterfaceType!=NetworkInterfaceType.Loopback || !nic.Supports(NetworkInterfaceComponent.IPv4)) continue;
            ulong luid=WindowsAddressStore.Luid(Guid.Parse(nic.Id));
            var seed=WindowsAddressStore.Key(luid,"127.0.0.1");
            var loopback=db.Find(seed);
            Check(loopback.HasValue && loopback.Value.Luid==luid && loopback.Value.IPv4==seed.IPv4 &&
                loopback.Value.Index==nic.GetIPProperties().GetIPv4Properties().Index,"IP Helper sees IPv4 software loopback");
            // A local, documentation-only /32. It cannot change a physical interface, DNS or the default gateway.
            var test=WindowsAddressStore.Key(luid,"192.0.2.191");
            test.Prefix=32; test.Preferred=test.Valid=60;
            test.PrefixOrigin=test.SuffixOrigin=1;
            var session=new TemporaryAddress(db,test);
            Check(!db.Find(test).HasValue,"loopback address not already assigned");
            try {
                session.Begin();
                for(int n=0;n<40 && !session.Ready();n++) Thread.Sleep(150);
                Check(session.Ready(),"native loopback DAD ready");
                var live=db.Find(test);
                Check(live.HasValue && live.Value.Valid<=60 && live.Value.Created>0,"native finite lifetime and creation stamp");
            } finally {session.End();}
            Check(!db.Find(test).HasValue && db.Find(seed).HasValue,"native temporary IP removed and loopback retained");
            return;
        }
        throw new Exception("Cannot find Windows software loopback.");
    }

    static void CheckGuideLayout(ApGuide form) {
        Application.DoEvents();
        foreach(Control control in new Control[] { form.Address, form.OpenPanel, form.ProbePanel,
            form.Temporary, form.Confirm, form.Status, form.Back, form.Forward }) {
            if (!control.Visible) continue;
            var bounds=form.RectangleToClient(control.RectangleToScreen(control.ClientRectangle));
            if (bounds.Width<=0 || bounds.Height<=0 || !form.ClientRectangle.Contains(bounds))
                throw new Exception("AP layout step "+form.Step+" / "+control.GetType().Name+" / "+bounds);
        }
        Check(form.Status.Height>=45,"usable AP guide at step "+form.Step);
    }
    static void WifiChecks(){
        var plan=new ApPlan("192.168.10.1","255.255.255.0","192.168.10.10","192.168.10.180",
            "192.168.10.2","192.168.10.14","192.168.10.3");
        var wireless=new ClientAddress { Wireless=true, Name="Radio 1", IP=plan.PC, Mask=plan.Mask,
            Gateway=plan.Gateway, Dhcp=plan.Server, Leased=true };
        var wired=new ClientAddress { Name="LAN 1", IP=plan.PC, Mask=plan.Mask,
            Gateway=plan.Gateway, Dhcp=plan.Server, Leased=true };
        var rows=new[]{wireless};
        var watch=new WifiWatch();
        watch.Observe(plan,new ClientAddress[0],0);
        Check(!watch.Finished && watch.Status.Contains("Brak aktywnego Wi-Fi"),"Wi-Fi waits for a connection");
        watch.Observe(plan,new[]{wired},2);
        watch.Observe(plan,new[]{wired},4);
        Check(!watch.Confirmed && !watch.Status.Contains("ZGODNE"),"wired DHCP alone cannot verify Wi-Fi");
        watch.Observe(plan,new[]{wired,wireless},6);
        Check(!watch.Confirmed && watch.Status.Contains("Ethernet") && watch.Status.Contains("SPRAWDŹ"),"Wi-Fi with connected cable ambiguous");
        watch.Observe(plan,rows,8);
        Check(!watch.Finished,"a single matching sample is insufficient");
        wireless.IP="169.254.1.12";
        watch.Observe(plan,rows,10);
        Check(!watch.Confirmed && watch.Status.Contains("169.254"),"link-local interrupts Wi-Fi confirmation");
        wireless.IP=plan.PC;
        watch.Observe(plan,rows,12);
        Check(!watch.Finished,"new DHCP pair needed after a loss");
        wireless.IP=plan.Last;
        watch.Observe(plan,rows,14);
        Check(!watch.Confirmed,"different valid leases do not form a stable pair");
        wireless.Name="Radio 2";
        watch.Observe(plan,rows,16);
        Check(!watch.Finished,"Wi-Fi adapter change resets pair");
        watch.Observe(plan,rows,18);
        Check(watch.Finished && watch.Confirmed && watch.Status.StartsWith("ZGODNE"),"two stable wireless IPv4 observations");
        watch=new WifiWatch();
        wireless.Dhcp=plan.AP;
        watch.Observe(plan,rows,0);
        watch.Observe(plan,rows,WifiWatch.Limit);
        Check(watch.Finished && !watch.Confirmed && watch.Status.Contains("P5 przydziela"),"P5 DHCP still active at timeout");
        wireless.Dhcp=plan.Server;
        watch=new WifiWatch();
        var unknown=new ApPlan(plan.Gateway,plan.Mask,plan.First,plan.Last,plan.AP,plan.PC);
        watch.Observe(unknown,rows,0);
        watch.Observe(unknown,rows,WifiWatch.Limit);
        Check(watch.Finished && !watch.Confirmed && watch.Status.Contains("brak serwera"),"unknown DHCP baseline cannot confirm Wi-Fi");

        bool helper=false;
        string opened="",probed="",report="";
        var reply=new TaskCompletionSource<string>();
        using(var form=new ApGuide(plan,plan.Gateway,
            target=>{ probed=target; return reply.Task; },owner=>{helper=true;},()=>helper,s=>{report+=s;})){
            form.Browse=target=>{opened=target;};
            form.ReadClients=()=>rows;
            form.Show();
            form.Size=form.MinimumSize;
            CheckGuideLayout(form);
            Check(form.Step==1 && !form.OpenPanel.Enabled && !form.Forward.Enabled && form.Status.Text.Contains("głównej sieci"),
                "shared gateway stays closed until isolation confirmed");
            form.Confirm.Checked=true;
            form.Address.Text="example.org";
            form.Confirm.Checked=true;
            Check(!form.OpenPanel.Enabled && !form.ProbePanel.Enabled && !form.Forward.Enabled,"guide rejects hostnames");
            form.Address.Text="192.168.8.1";
            Check(!form.Confirm.Checked,"editing current IP clears confirmation");
            form.Confirm.Checked=true;
            form.OpenPanel.PerformClick();
            Check(opened=="192.168.8.1","guide uses explicit current IP");
            form.Forward.PerformClick();
            CheckGuideLayout(form);
            Check(form.Step==2 && !form.Forward.Enabled && form.Address.ReadOnly,"confirm LAN change separately");
            form.Confirm.Checked=true;
            form.Forward.PerformClick();
            CheckGuideLayout(form);
            Check(form.Step==3 && !form.Forward.Enabled && form.Address.Text==plan.AP && form.Temporary.Visible,"guide switches to planned P5 IP");
            form.OpenPanel.PerformClick();
            Check(opened==plan.AP && !form.Forward.Enabled,"opening the browser is not identity confirmation");
            form.ProbePanel.PerformClick();
            Check(probed==plan.AP && !form.Back.Enabled && !form.Confirm.Enabled && !form.Temporary.Enabled,"pending HTTP cannot race navigation");
            reply.SetResult("HTTP 200");
            Application.DoEvents();
            Check(form.Status.Text=="HTTP 200" && !form.Forward.Enabled && form.Confirm.Enabled,"HTTP success does not confirm identity");
            form.Temporary.PerformClick();
            Check(helper,"optional address helper requested explicitly");
            form.Confirm.Checked=true;
            form.Forward.PerformClick();
            CheckGuideLayout(form);
            Check(form.Step==4 && !form.Forward.Enabled && form.ConfirmedAddress==plan.AP,"DHCP only after panel confirmation");
            form.Confirm.Checked=true;
            form.Forward.PerformClick();
            Check(form.Step==4 && !form.Confirm.Checked && form.Status.Text.Contains("Zamknij"),"wait for temporary IP helper to close");
            helper=false;
            form.Confirm.Checked=true;
            form.Forward.PerformClick();
            CheckGuideLayout(form);
            Check(form.Step==5 && !form.Forward.Enabled && !form.Temporary.Visible,"require user-selected SSID before test");
            form.Confirm.Checked=true;
            form.Forward.PerformClick();
            Check(form.Forward.Text.Contains("Zatrzymaj") && !report.Contains("ZGODNE"),"first Wi-Fi sample not logged as final result");
            form.Forward.PerformClick();
            form.Poll();
            Check(!report.Contains("ZGODNE") && form.Forward.Text=="Test Wi-Fi","stop cancels old polls");
            form.Forward.PerformClick();
            form.Poll();
            Check(form.Status.Text.StartsWith("ZGODNE") && report.Contains("ZGODNE") && report.Contains("Potwierdzenie użytkownika"),
                "guide logs user confirmations and measured IPv4 separately");
            form.ReadClients=()=>{throw new NetworkInformationException();};
            form.Forward.PerformClick();
            Check(form.Status.Text.Contains("Nie udało") && form.Forward.Enabled,"recover from interface enumeration error");
            form.ReadClients=()=>rows;
            form.Forward.PerformClick();
            form.Back.PerformClick();
            form.Poll();
            Check(form.Step==4 && !form.Confirm.Checked && !form.Status.Text.Contains("ZGODNE"),"back cancels Wi-Fi check and clears confirmation");
            form.Back.PerformClick();
            Check(form.Step==3 && !form.Forward.Enabled && form.ConfirmedAddress==null,"reconfirm new address after going back");
            form.Close();
        }
    }

    static void Forms(){
        using(var form=new Dashboard(new string[0])){
            Check(form.Text.Contains("1.11.1"),"construct Windows dashboard");
            form.Show();
            Application.DoEvents();
            TabControl tabs=null;
            foreach(Control c in form.Controls) if(c is TabControl) tabs=(TabControl)c;
            Check(tabs!=null && tabs.TabCount==4,"dashboard sections");
            for(int i=0;i<tabs.TabCount;i++){
                tabs.SelectedIndex=i;
                Application.DoEvents();
                var menu=(FlowLayoutPanel)tabs.SelectedTab.Controls[0];
                Check(menu.Visible && menu.Controls.Count>0 && !menu.HorizontalScroll.Visible,"usable "+tabs.SelectedTab.Text);
            }
            form.Close();
        }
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
    static void PanelAndAddress(){
        const string gw="192.168.10.1",mask="255.255.255.0",lo="192.168.10.2",hi="192.168.10.200";
        var plan=new ApPlan(gw,mask,lo,hi,"","192.168.10.201","192.168.10.202",true);
        Check(plan.AP=="192.168.10.203","suggestion skips router, pool, PC and DHCP server");
        Check(new ApPlan("10.0.0.1","255.0.0.0","10.0.0.2","10.254.255.255","","10.2.0.3","",true).AP=="10.255.0.0","skip large pool");
        Reject<ArgumentException>(()=>new ApPlan(gw,mask,lo,"192.168.10.254","","192.168.10.25","",true),"pool leaves no AP address");
        var local=new ClientAddress { IP="192.168.10.87", Mask=mask };
        var other=new ClientAddress { IP="192.168.1.88", Mask=mask };
        Check(PanelAccess.SelectLocal(plan.AP,new[]{local,other},plan)==local.IP,"panel via matching network");
        Reject<InvalidOperationException>(()=>PanelAccess.SelectLocal(plan.AP,new[]{other},plan),"wrong network");
        Reject<InvalidOperationException>(()=>PanelAccess.SelectLocal(plan.AP,new[]{local,local},plan),"ambiguous network");
        Reject<InvalidOperationException>(()=>PanelAccess.SelectLocal("192.168.10.255",new[]{local},plan),"no broadcast request");
        Reject<InvalidOperationException>(()=>PanelAccess.SelectLocal(local.IP,new[]{local},plan),"PC and panel collision");
        Reject<ArgumentException>(()=>PanelAccess.SelectLocal("example.org",new[]{local},plan),"hostname refused");
        Reject<InvalidOperationException>(()=>PanelAccess.Request(new Uri("http://192.168.10.1/admin"),IPAddress.Parse(local.IP)),"non-root request rejected");
        Reject<InvalidOperationException>(()=>PanelAccess.Request(new Uri("http://203.0.113.8/"),IPAddress.Parse(local.IP)),"non-private request rejected");
        foreach (var status in new [] {200,302,401,404}){
            var listener=new TcpListener(IPAddress.Loopback,0);
            listener.Start();
            try {
                var endpoint=(IPEndPoint)listener.LocalEndpoint;
                var url=new Uri("http://127.0.0.1:"+endpoint.Port+"/");
                var job=Task.Run(()=> {
                    using(var tcp=listener.AcceptTcpClient()){
                        tcp.ReceiveTimeout=3000;
                        using(var stream=tcp.GetStream())
                        using(var reader=new StreamReader(stream,Encoding.ASCII)){
                            string request=reader.ReadLine();
                            if(request==null || !request.StartsWith("GET / HTTP/")) throw new Exception("panel GET");
                            string line;
                            while(!String.IsNullOrEmpty(line=reader.ReadLine()))
                                if(line.StartsWith("Authorization:",StringComparison.OrdinalIgnoreCase) || line.StartsWith("Cookie:",StringComparison.OrdinalIgnoreCase)) throw new Exception("unexpected credentials");
                            var reply=Encoding.ASCII.GetBytes("HTTP/1.1 "+status+" Test\r\n"+
                                (status==302 ? "Location: /other\r\n" : "")+"Connection: close\r\nContent-Length: 0\r\n\r\n");
                            stream.Write(reply,0,reply.Length);
                        }
                    }
                });
                int received=PanelAccess.Request(url,IPAddress.Loopback);
                Check(received==status && job.Wait(5000) && !listener.Pending(),"panel "+status+" no credentials or redirect");
            } finally { listener.Stop(); }
        }
        Check(OfflineKit.Allowed(new Uri("https://github.com/PJO2/tftpd64/releases/download/v4.74/"+OfflineKit.Name64)),"pinned server URL");
        foreach (string url in new[]{"https://github.com/other/other.zip","https://release-assets.githubusercontent.com.example.org/file","http://release-assets.githubusercontent.com/file","https://user@release-assets.githubusercontent.com/file"})
            Check(!OfflineKit.Allowed(new Uri(url)),"refuse archive redirect "+url);
        string parent=Directory.CreateDirectory(Path.Combine(Path.GetTempPath(),Guid.NewGuid().ToString("N"))).FullName;
        try {
            Reject<OperationCanceledException>(()=>OfflineKit.Create(parent,new CancellationToken(true),null),"cancel before download");
            Check(Directory.GetFileSystemEntries(parent).Length==0,"cancelled kit leaves no output");
        } finally {Directory.Delete(parent,true);}
    }
    static void RealPackage(){
        string dir=Directory.CreateDirectory(Path.Combine(Path.GetTempPath(),Guid.NewGuid().ToString("N"))).FullName;
        try{
            var saved=OfflineKit.Create(dir,CancellationToken.None,null);
            Check(Directory.GetDirectories(dir).Length==1,"one complete offline directory");
            var kit=OfflineKit.Open(saved.Root);
            Check(File.Exists(kit.Portable) && Directory.GetFileSystemEntries(kit.Served).Length==1,"reopen kit from disk without internet");
            Check(File.ReadAllText(Path.Combine(kit.Root,"SHA256SUMS")).Contains(StockRecovery.BinHash),"hash list provided");
            byte[] data=StockRecovery.Local(Path.Combine(kit.Served,"recovery.bin"));
            Check(data.Length==StockRecovery.BinSize,"pinned Cudy ZIP and inner BIN SHA-256");
            TransferBytes(data,false);
            Check(true,"full original R21 over built-in TFTP sender (loopback)");
            string output=StockRecovery.Export(data,dir);
            var folder=Path.GetDirectoryName(output);
            Check(Path.GetFileName(output)=="recovery.bin" && Directory.GetFileSystemEntries(folder).Length==1,"isolated TFTP folder");
            Check(StockRecovery.Local(output).Length==StockRecovery.BinSize,"reopened stock file "+StockRecovery.BinHash);
            string again=StockRecovery.Export(data,dir);
            Check(output!=again && File.Exists(output),"no overwrite");
            string originalCrc=Ram.Crc(data);
            data[data.Length-1]^=1;
            Check(Ram.Crc(data)!=originalCrc && Jounin.Hash(data)!=StockRecovery.BinHash,"modified payload CRC and SHA both differ");
            File.WriteAllText(Path.Combine(dir,"changed-checksums.txt"),Ram.Crc(data)+" "+Jounin.Hash(data));
            Reject<InvalidDataException>(()=>StockRecovery.Export(data,dir),"one-byte change rejected");
            Check(Directory.GetDirectories(dir).Length==3,"no partial output");
            string zip64=Path.Combine(kit.Root,OfflineKit.Name64);
            string zip32=Path.Combine(kit.Root,OfflineKit.Name32);
            TestJounin(zip64,kit.Served);
            TestJounin(zip32,kit.Served);
            string extra=Path.Combine(kit.Served,"unexpected.txt");
            File.WriteAllText(extra,"private");
            Reject<InvalidDataException>(()=>OfflineKit.Open(kit.Root),"unrelated file in TFTP root");
            File.Delete(extra);
            byte[] portable=File.ReadAllBytes(zip64);
            portable[55]^=1;
            File.WriteAllBytes(zip64,portable);
            File.WriteAllText(Path.Combine(kit.Root,"SHA256SUMS"),Jounin.Hash(portable));
            Reject<InvalidDataException>(()=>OfflineKit.Open(kit.Root),"altered archive rejected even with changed local manifest");
            portable[55]^=1;
            File.WriteAllBytes(zip64,portable);
            File.WriteAllBytes(Path.Combine(kit.Served,"recovery.bin"),data);
            Reject<InvalidDataException>(()=>OfflineKit.Open(kit.Root),"modified recovery rejected on reopen");
        }finally{Directory.Delete(dir,true);}
    }
    [STAThread] static void Main(string[] args){
        if (args.Length==1 && args[0]=="--check-address") { LoopbackAddress(); return; }
        if (args.Length>=1 && args[0]=="--check-r21") { RealPackage(); return; }
        string ini=Jounin.Profile(@"C:\P5\root",IPAddress.Loopback,15069);
        Check(ini.Contains("Services=1\r\nSecurityLevel=3") && ini.Contains("LocalIP=127.0.0.1\r\nTftpPort=15069"),"read-only local profile");
        Reject<IOException>(()=>Jounin.Profile(@"C:\P5\root",IPAddress.Any,69),"wildcard rejected");
        Reject<IOException>(()=>Jounin.Verify(IPAddress.Parse("192.168.1.1"),69),"no TFTP client connection to router");
        Plans();
        Recovery();
        ApComparison();
        PanelAndAddress();
        LogCases();
        TemporaryTests();
        WifiChecks();
        Forms();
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
        Check(GuidedRecovery.Allowed(IPAddress.Parse("192.168.1.1"),rrq),"stock recovery exact source and name");
        Check(!GuidedRecovery.Allowed(IPAddress.Parse("192.168.1.2"),rrq),"stock recovery wrong peer");
        rrq[1]=2;
        Check(Checks.Request(rrq)==null,"write ignored");
        Check(!GuidedRecovery.Allowed(IPAddress.Parse("192.168.1.1"),rrq),"stock recovery write ignored");
        Check(Checks.Request(new byte[3])==null,"truncated request");
        string path=Path.GetTempFileName();
        try {
            File.WriteAllBytes(path,Encoding.ASCII.GetBytes("123456789"));
            string report=Checks.Inspect(path,"?");
            Check(report.Contains("CBF43926") && report.Contains("25F9E794323B453885F5181F1B624D0B") && report.Contains("15E2B0D3C33891EBB0F1EF609EC419420C20E320CE94C65FBC8C3312448EB225"),"three checksums");
        }finally{File.Delete(path);}
    }
}
