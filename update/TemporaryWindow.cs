using System;
using System.ComponentModel;
using System.Diagnostics;
using System.Drawing;
using System.Globalization;
using System.Net.NetworkInformation;
using System.Security.Principal;
using System.Windows.Forms;

// The privileged process only manages the optional temporary address.
// Browsing, firmware handling and all download operations remain in the main window.
internal sealed class TemporaryWindow : Form {
    sealed class Adapter {
        internal Guid Id;
        internal string Name;
        public override string ToString() { return Name; }
    }
    readonly ComboBox cards = new ComboBox { DropDownStyle=ComboBoxStyle.DropDownList, Width=470 };
    readonly Label state = new Label { AutoSize=true, MaximumSize=new Size(460,0), ForeColor=Color.DarkSlateBlue };
    readonly Button begin = new Button { Text="Dodaj adres na 10 minut", AutoSize=true };
    readonly Button finish = new Button { Text="Zamknij", AutoSize=true };
    readonly Timer clock = new Timer { Interval=500 };
    readonly ApPlan plan;
    readonly Process ownerProcess;
    readonly Stopwatch elapsed = new Stopwatch();
    TemporaryAddress session;
    bool ended;

    internal TemporaryWindow(ApPlan plan, Process ownerProcess) {
        this.plan=plan;
        this.ownerProcess=ownerProcess;
        Text="P5 | Tymczasowy adres komputera";
        StartPosition=FormStartPosition.CenterScreen;
        AutoScaleMode=AutoScaleMode.Font;
        Font=new Font("Segoe UI",10);
        ClientSize=new Size(530,395);
        MinimizeBox=false;
        MaximizeBox=false;
        FormBorderStyle=FormBorderStyle.FixedDialog;
        var panel=new FlowLayoutPanel { Dock=DockStyle.Fill, Padding=new Padding(17), FlowDirection=FlowDirection.TopDown, WrapContents=false, AutoScroll=true };
        Controls.Add(panel);
        panel.Controls.Add(new Label { AutoSize=true, MaximumSize=new Size(470,0),
            Text="Tylko bezpośredni kabel PC → LAN P5. Odłącz P5 od głównej sieci. Upewnij się, że poniższy adres komputera jest wolny. Nie korzystaj z tej funkcji podczas TFTP ani aktualizacji.\r\n\r\n" +
                "Adres komputera   " + plan.PC + "      Maska   " + plan.Mask +
                "\r\nPanel P5   " + plan.AP + "\r\n" });
        panel.Controls.Add(cards);
        panel.Controls.Add(begin);
        panel.Controls.Add(finish);
        panel.Controls.Add(state);
        foreach (var nic in NetworkInterface.GetAllNetworkInterfaces()) {
            Guid id;
            if (nic.NetworkInterfaceType==NetworkInterfaceType.Ethernet &&
                nic.OperationalStatus==OperationalStatus.Up && Guid.TryParse(nic.Id,out id))
                cards.Items.Add(new Adapter { Id=id, Name=nic.Name+" — "+nic.Description });
        }
        if (cards.Items.Count==1) cards.SelectedIndex=0;
        begin.Enabled=cards.Items.Count>0;
        state.Text=begin.Enabled ? "Wybierz kartę. Zamknięcie okna kończy sesję i usuwa dodany adres." :
            "Brak aktywnej karty Ethernet. Podłącz kabel i ponownie otwórz to okno.";
        begin.Click+=delegate { StartSession(); };
        finish.Click+=delegate { Close(); };
        FormClosing+=delegate { FinishSession(); };
        clock.Tick+=delegate { UpdateState(); };
        clock.Start();
    }

    void StartSession() {
        var card=cards.SelectedItem as Adapter;
        if (card==null || session!=null || ended) { state.Text="Wybierz kartę Ethernet."; return; }
        begin.Enabled=cards.Enabled=false;
        try {
            ulong luid=TemporaryAddress.CheckAdapter(card.Id,plan);
            session=new TemporaryAddress(new WindowsAddressStore(),WindowsAddressStore.ForPlan(luid,plan));
            elapsed.Restart();
            session.Begin();
            finish.Text="Usuń dodany adres i zakończ";
            state.Text="Windows sprawdza, czy adres jest wolny…";
        } catch (Exception e) { Fail(e); }
    }

    void UpdateState() {
        try {
            if (ownerProcess.HasExited) { Close(); return; }
            if (session==null || ended) return;
            int left=(int)TemporaryAddress.Seconds-(int)elapsed.Elapsed.TotalSeconds;
            if (left<=0) { Close(); return; }
            if (!session.Ready()) {
                if (elapsed.Elapsed.TotalSeconds>=12) throw new InvalidOperationException("Windows nie potwierdził adresu w ciągu 12 sekund.");
                return;
            }
            state.Text="IP aktywne. W asystencie otwórz panel lub kliknij „Użyj nowego IP z planu” w głównym oknie.\r\n" +
                "Pozostało " + (left/60).ToString("00") + ":" + (left%60).ToString("00") +
                ". Zamknij to okno przed podłączeniem głównej sieci.";
        } catch (Exception e) { Fail(e); }
    }

    void Fail(Exception error) {
        FinishSession();
        finish.Text="Zamknij";
        state.ForeColor=Color.Firebrick;
        state.Text=error.Message+" Sprawdź ustawienia karty przed ponownym podłączeniem sieci.";
    }

    void FinishSession() {
        if (ended) return;
        ended=true;
        clock.Stop();
        if (session==null) return;
        try { session.End(); }
        catch (Exception e) {
            MessageBox.Show(this,e.Message+"\r\nNie potwierdzono usunięcia adresu "+plan.PC+
                ". Przed połączeniem z główną siecią sprawdź kartę w Windows.",
                "Sprawdź adres komputera",MessageBoxButtons.OK,MessageBoxIcon.Warning);
        }
    }

    protected override void Dispose(bool disposing) {
        if (disposing) { FinishSession(); clock.Dispose(); }
        base.Dispose(disposing);
    }

    internal static void Run(string[] args) {
        try {
            if (args.Length!=3) throw new ArgumentException("Uruchom opcję z głównego okna P5.");
            var user=new WindowsPrincipal(WindowsIdentity.GetCurrent());
            if (!user.IsInRole(WindowsBuiltInRole.Administrator))
                throw new InvalidOperationException("Dodanie adresu wymaga potwierdzenia uprawnień administratora w Windows.");
            int pid=Int32.Parse(args[1],CultureInfo.InvariantCulture);
            var parsed=ApPlan.Parse(args[2]);
            using(var owner=Process.GetProcessById(pid))
            using(var window=new TemporaryWindow(parsed,owner)) Application.Run(window);
        } catch(Exception e) {
            MessageBox.Show(e.Message,"Tymczasowy adres IPv4",MessageBoxButtons.OK,MessageBoxIcon.Warning);
        }
    }
}

partial class Dashboard {
    Process addressHelper;
    void OpenTemporaryAddress() { ShowTemporaryAddress(this); }
    void ShowTemporaryAddress(IWin32Window owner) {
        if (!HavePlan()) return;
        if (active!=null || listener!=null || exporting || checkingPanel) {
            Print("Zakończ poprzednią operację przed dodaniem adresu."); return;
        }
        if (addressHelper!=null && !addressHelper.HasExited) {
            Print("Okno tymczasowego adresu jest już aktywne."); return;
        }
        if (MessageBox.Show(owner,"Otworzyć osobne okno z uprawnieniami administratora Windows?\r\n\r\n" +
            "Użyj tej opcji tylko po utracie dostępu do panelu P5 na odizolowanym kablu. " +
            "Dopiero po wyborze karty i kliknięciu „Dodaj adres” Windows dostanie dodatkowe IP " +
            currentPlan.PC+" na maksymalnie 10 minut. Zamknij okno przed ponownym podłączeniem sieci.",
            "Tymczasowy adres komputera",MessageBoxButtons.YesNo,MessageBoxIcon.Question,
            MessageBoxDefaultButton.Button2)!=DialogResult.Yes) return;
        if (addressHelper!=null) { addressHelper.Dispose(); addressHelper=null; }
        string args;
        using (var self=Process.GetCurrentProcess())
            args="/temporary-ap "+self.Id.ToString(CultureInfo.InvariantCulture)+" \""+currentPlan.Encode()+"\"";
        var start=new ProcessStartInfo(Application.ExecutablePath,args) {
            WorkingDirectory=Environment.SystemDirectory, UseShellExecute=true, Verb="runas"
        };
        try {
            addressHelper=Process.Start(start);
            Print("Po potwierdzeniu adresu w dodatkowym oknie użyj nowego IP z planu. Zamknij okno adresu przed powrotem do sieci lub uruchomieniem TFTP.");
        } catch(Win32Exception e) {
            if (e.NativeErrorCode!=1223) throw;
            Print("Anulowano monit Windows. Nie zmieniono adresu.");
        }
    }
    bool HelperRunning() { return addressHelper!=null && !addressHelper.HasExited; }
    bool TemporaryInUse() {
        if (!HelperRunning()) return false;
        Print("Zamknij okno tymczasowego IP przed zmianą planu lub uruchomieniem serwera.");
        return true;
    }
}
