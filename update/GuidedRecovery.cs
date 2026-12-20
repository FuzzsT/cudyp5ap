using System;
using System.IO;
using System.Diagnostics;
using System.Drawing;
using System.Net;
using System.Net.NetworkInformation;
using System.Net.Sockets;
using System.Security.Principal;
using System.Threading;
using System.Threading.Tasks;
using System.Windows.Forms;

// Stock TFTP session: original bytes only, one requested file, temporary address.
// No remote erase or reboot command. The device itself accepts/rejects the upload.
internal sealed class GuidedRecovery : Form {
    static readonly ApPlan RecoveryPlan = new ApPlan("192.168.1.254","255.255.255.0",
        "192.168.1.100","192.168.1.200","192.168.1.1","192.168.1.88");
    internal static bool Allowed(IPAddress ip, byte[] packet) {
        return ip.Equals(IPAddress.Parse("192.168.1.1")) && Checks.Request(packet) == "recovery.bin";
    }
    readonly ComboBox cards = new ComboBox { Width=480, DropDownStyle=ComboBoxStyle.DropDownList };
    readonly TextBox report = new TextBox { Multiline=true,ReadOnly=true,ScrollBars=ScrollBars.Vertical,Width=480,Height=245 };
    readonly Button start = new Button { Text="Ustaw tymczasowe IP i rozpocznij TFTP", AutoSize=true };
    readonly Button close = new Button { Text="Zakończ i usuń dodane IP",AutoSize=true };
    readonly byte[] image;
    CancellationTokenSource active;
    TemporaryAddress address;
    bool sent;
    bool running;
    bool closing;
    sealed class Adapter {
        internal Guid Id;
        internal string Text;
        public override string ToString(){return Text;}
    }

    GuidedRecovery(byte[] data) {
        image=data;
        Text="Cudy P5 | Automatyczne recovery R21";
        StartPosition=FormStartPosition.CenterScreen;
        ClientSize=new Size(525,465);
        AutoScaleMode=AutoScaleMode.Font;
        Font=new Font("Segoe UI",10);
        var panel=new FlowLayoutPanel { Dock=DockStyle.Fill,Padding=new Padding(14),WrapContents=false,FlowDirection=FlowDirection.TopDown,AutoScroll=true };
        Controls.Add(panel);
        panel.Controls.Add(new Label { AutoSize=true,MaximumSize=new Size(480,0),
            Text="Oryginalny R21 2.4.27 dla fabrycznego P5 EU V1.0. Podłącz tylko kabel PC → LAN P5 i odłącz P5 od innych sieci. Zachowujemy istniejące IP, DHCP, bramę i DNS. Najpierw włącz P5, wybierz kartę Ethernet. Po komunikacie GOTOWE dopiero uruchom procedurę recovery RESET. Wgrywanie zależy od bootloadera." });
        foreach(var nic in NetworkInterface.GetAllNetworkInterfaces()) {
            Guid id;
            if(nic.NetworkInterfaceType==NetworkInterfaceType.Ethernet &&
                nic.OperationalStatus==OperationalStatus.Up && Guid.TryParse(nic.Id,out id))
                cards.Items.Add(new Adapter { Id=id,Text=nic.Name+" — "+nic.Description });
        }
        if(cards.Items.Count==1)cards.SelectedIndex=0;
        panel.Controls.Add(cards);panel.Controls.Add(start);panel.Controls.Add(close);panel.Controls.Add(report);
        Write("SHA-256 "+StockRecovery.BinHash+"\r\nCRC32 "+Ram.Crc(data)+" | "+data.Length+" B");
        start.Enabled=cards.Items.Count>0;
        start.Click+=delegate { Begin(); };
        close.Click+=delegate { Close(); };
        FormClosing+=delegate(object o,FormClosingEventArgs e) {
            if(running) {
                if(!sent && MessageBox.Show(this,"Przerwać nasłuch/transfer? Jeśli P5 już rozpoczął zapis, nie odłączaj zasilania.",
                    "Recovery",MessageBoxButtons.YesNo,MessageBoxIcon.Warning,MessageBoxDefaultButton.Button2)!=DialogResult.Yes){e.Cancel=true;return;}
                e.Cancel=true;closing=true;if(active!=null)active.Cancel();
            }
        };
    }

    void Write(string text){if(!IsDisposed)report.AppendText(text+"\r\n");}

    async void Begin() {
        var card=cards.SelectedItem as Adapter;
        if(card==null || running)return;
        if(MessageBox.Show(this,"Potwierdź: P5 EU V1.0, fabryczny bootloader i układ NAND. Oryginalny R21 może zastąpić OpenWrt i usunąć ustawienia. Masz kopię ustawień i potwierdzoną procedurę odzyskiwania?\r\n\r\nDodać tymczasowy adres 192.168.1.88/24 i przyjmować jedno żądanie recovery.bin z 192.168.1.1?",
            "Przygotowanie recovery",MessageBoxButtons.YesNo,MessageBoxIcon.Warning,MessageBoxDefaultButton.Button2)!=DialogResult.Yes)return;
        start.Enabled=cards.Enabled=false;
        running=true;
        var token=new CancellationTokenSource();
        active=token;
        var elapsed=Stopwatch.StartNew();
        token.CancelAfter(480000);
        try {
            ulong luid=TemporaryAddress.CheckAdapter(card.Id,RecoveryPlan,true);
            address=new TemporaryAddress(new WindowsAddressStore(),WindowsAddressStore.ForPlan(luid,RecoveryPlan));
            address.Begin();
            while(!address.Ready()) {
                token.Token.ThrowIfCancellationRequested();
                if(elapsed.ElapsedMilliseconds>12000)throw new IOException("Windows nie potwierdził wolnego adresu.");
                await Task.Delay(200);
            }
            var local=IPAddress.Parse("192.168.1.88");
            using(var server=new UdpClient(AddressFamily.InterNetwork)) {
                server.ExclusiveAddressUse=true;
                server.Client.Bind(new IPEndPoint(local,69));
                using(token.Token.Register(()=>server.Close())) {
                    Write("GOTOWE | 192.168.1.88:69 | 8 min. Teraz uruchom fabryczne recovery przyciskiem RESET zgodnie z instrukcją P5.");
                    for(;;) {
                        var rrq=await server.ReceiveAsync();
                        if(!Allowed(rrq.RemoteEndPoint.Address,rrq.Buffer)) {
                            Write("Pominięto inne żądanie z "+rrq.RemoteEndPoint.Address);
                            continue;
                        }
                        Write("RRQ recovery.bin od "+rrq.RemoteEndPoint.Address+" | przesyłanie...");
                        await Task.Run(()=>Ram.Send(local,rrq.RemoteEndPoint,image,token.Token,1500));
                        sent=true;
                        Write("ACK ostatniego bloku. Transfer zakończony. Sprawdź UART i diody P5. Zapis i podpis ocenia router. Nie odłączaj zasilania.");
                        break;
                    }
                    // Release UDP immediately after one transfer. Hold IP while the router writes.
                }
            }
            while(!token.IsCancellationRequested)
                await Task.Delay(500,token.Token);
        } catch(Exception e) {
            if(!token.IsCancellationRequested)Write("STOP | "+e.Message);
        } finally {
            try { if(address!=null)address.End(); }
            catch(Exception e){Write("Nie potwierdzono usunięcia IP. Sprawdź kartę przed powrotem do sieci. "+e.Message);}
            active=null;token.Dispose();running=false;
            Write("Nasłuch zakończony. Jeżeli P5 zapisuje firmware, pozostaw zasilanie.");
            if(closing)Close();
        }
    }

    internal static void Run(string[] args) {
        try {
            if(args.Length!=2)throw new ArgumentException("Użyj przycisku w TFTP.");
            if(!new WindowsPrincipal(WindowsIdentity.GetCurrent()).IsInRole(WindowsBuiltInRole.Administrator))
                throw new InvalidOperationException("Wymagana zgoda Windows na tymczasowe IP.");
            byte[] data=StockRecovery.Local(args[1]);
            using(var w=new GuidedRecovery(data))Application.Run(w);
        } catch(Exception e){MessageBox.Show(e.Message,"Recovery R21",MessageBoxButtons.OK,MessageBoxIcon.Warning);}
    }
}

partial class Dashboard {
    void StartGuidedRecovery() {
        if(TemporaryInUse())return;
        if(active!=null || listener!=null || exporting || checkingPanel){Print("Zakończ bieżącą operację.");return;}
        string path;
        using(var choose=new OpenFileDialog{Filter="Oryginalny ZIP lub BIN R21|*.zip;*.bin"}) {
            if(choose.ShowDialog(this)!=DialogResult.OK)return;
            path=choose.FileName;
        }
        StockRecovery.Local(path);
        if(path.Contains("\""))throw new IOException("Nieprawidłowa ścieżka.");
        var psi=new ProcessStartInfo(Application.ExecutablePath,"/guided-recovery \""+path+"\"") {
            Verb="runas",UseShellExecute=true,WorkingDirectory=Environment.SystemDirectory
        };
        try {
            if(addressHelper!=null){addressHelper.Dispose();addressHelper=null;}
            addressHelper=Process.Start(psi);
            Print("Otwarto asystenta recovery. Ustawia tylko dodatkowe tymczasowe IP i przesyła oryginalny plik. Nie uruchamiaj drugiego TFTP.");
        }catch(System.ComponentModel.Win32Exception e){if(e.NativeErrorCode!=1223)throw;Print("Anulowano uprawnienia Windows.");}
    }
}
