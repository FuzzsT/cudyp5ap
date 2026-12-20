using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.Threading.Tasks;
using System.Windows.Forms;

// Only inspect local Ethernet and Wi-Fi adapters. A matching wired lease is
// insufficient when checking a Wi-Fi installation. Never infer the SSID or AP.
internal sealed class WifiWatch {
    internal const int Limit = 30;
    string previous;
    internal bool Finished { get; private set; }
    internal bool Confirmed { get; private set; }
    internal string Status { get; private set; }

    internal void Observe(ApPlan plan, IList<ClientAddress> clients, int seconds) {
        if (Finished) return;
        var rows = new List<string>();
        string candidate = null;
        foreach (var item in clients) {
            if (!item.Wireless) continue;
            bool matched;
            string result = plan.Assess(item, clients.Count != 1, out matched);
            string details = item + "   Maska " + item.Mask + "   DHCP " + item.Dhcp;
            rows.Add(matched ? details : details + "\r\n" + result);
            if (matched) candidate = details;
        }
        if (rows.Count == 0) rows.Add("Brak aktywnego Wi-Fi. Połącz się z siecią P5. Do testu po kablu użyj „Test AP” w oknie głównym.");
        else if (clients.Count > rows.Count) rows.Add("Aktywny jest również Ethernet. Odłącz kabel od komputera na czas testu.");
        Confirmed = candidate != null && previous == candidate;
        previous = candidate;
        Finished = Confirmed || seconds >= Limit;
        string heading = Confirmed ? "ZGODNE | Wi-Fi ma parametry IPv4 z planu w dwóch kolejnych odczytach." :
            Finished ? "SPRAWDŹ | W ciągu 30 s nie potwierdzono dwóch kolejnych zgodnych odczytów." :
            "Odczyt kart sieciowych. Pozostało " + (Limit - seconds) + " s. " +
                (candidate == null ? "" : "Trwa drugie sprawdzenie.");
        Status = heading + "\r\n" + String.Join("\r\n", rows);
    }
}

internal sealed class ApGuide : Form {
    readonly ApPlan plan;
    readonly Action<IWin32Window> temporary;
    readonly Func<bool> helperRunning;
    readonly Func<string,Task<string>> probe;
    readonly Action<string> report;
    internal Action<string> Browse = target => Process.Start("http://" + target + "/");
    internal Func<IList<ClientAddress>> ReadClients = () => ClientAddress.Find();
    readonly Label title = new Label { AutoSize = true, ForeColor = Color.FromArgb(19,64,111) };
    readonly Label summary = new Label { AutoSize = true };
    readonly TextBox instructions = Display();
    readonly FlowLayoutPanel tools = Row();
    readonly Label addressLabel = new Label { AutoSize = true, Anchor = AnchorStyles.Left };
    internal readonly TextBox Address = new TextBox { Width = 144, MaxLength = 15, Name = "panelIP" };
    internal readonly Button OpenPanel = Command("Otwórz panel");
    internal readonly Button ProbePanel = Command("Sprawdź HTTP");
    internal readonly Button Temporary = Command("IP na 10 min");
    readonly Button copyIP = Command("Kopiuj IP P5");
    readonly Button copyMask = Command("Kopiuj maskę");
    internal readonly CheckBox Confirm = new CheckBox { AutoSize = true, Margin = new Padding(3,8,3,8) };
    internal readonly TextBox Status = Display();
    internal readonly Button Back = Command("Wstecz");
    internal readonly Button Forward = Command("Dalej");
    readonly Button exit = Command("Zamknij");
    readonly Timer timer = new Timer { Interval = 2000 };
    readonly Stopwatch elapsed = new Stopwatch();
    WifiWatch watch;
    bool testingPanel;
    internal int Step { get; private set; }
    internal string ConfirmedAddress { get; private set; }
    string original;

    static Button Command(string text) {
        return new Button { AutoSize = true, Text = text, Padding = new Padding(5,3,5,3), Anchor = AnchorStyles.Left };
    }
    static FlowLayoutPanel Row() {
        return new FlowLayoutPanel { AutoSize = true, Dock = DockStyle.Fill, Margin = Padding.Empty };
    }
    static TextBox Display() {
        return new TextBox { Multiline = true, ReadOnly = true, Dock = DockStyle.Fill,
            ScrollBars = ScrollBars.Vertical, BackColor = Color.White, BorderStyle = BorderStyle.FixedSingle };
    }

    internal ApGuide(ApPlan plan, string current, Func<string,Task<string>> probe,
        Action<IWin32Window> temporary, Func<bool> helperRunning, Action<string> report) {
        this.plan = plan;
        this.probe = probe;
        this.temporary = temporary;
        this.helperRunning = helperRunning;
        this.report = report;
        original = Checks.Private(current) ? current : "";
        Text = "Cudy P5  |  Asystent AP";
        StartPosition = FormStartPosition.CenterParent;
        Font = new Font("Segoe UI", 10);
        AutoScaleMode = AutoScaleMode.Font;
        MinimumSize = new Size(680,510);
        ClientSize = new Size(760,560);
        title.Font = new Font(Font.FontFamily, 14, FontStyle.Bold);
        summary.Text = "P5 LAN   " + plan.AP + "     Maska   " + plan.Mask + "     Brama główna   " + plan.Gateway;
        var grid = new TableLayoutPanel { ColumnCount = 1, RowCount = 7, Dock = DockStyle.Fill, Padding = new Padding(15) };
        grid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent,100));
        for (int i = 0; i < 7; i++)
            grid.RowStyles.Add(i == 2 || i == 5 ? new RowStyle(SizeType.Percent, i == 2 ? 52 : 48) : new RowStyle(SizeType.AutoSize));
        var nav = Row();
        tools.Controls.AddRange(new Control[]{addressLabel,Address,OpenPanel,ProbePanel,Temporary,copyIP,copyMask});
        nav.Controls.AddRange(new Control[]{Back,Forward,exit});
        Control[] rows = { title,summary,instructions,tools,Confirm,Status,nav };
        for (int i = 0; i < rows.Length; i++) grid.Controls.Add(rows[i],0,i);
        Controls.Add(grid);
        Confirm.CheckedChanged += delegate { ResetWatch(); EnableActions(); };
        Address.TextChanged += delegate {
            if (Step != 1) return;
            original = Address.Text.Trim();
            Confirm.Checked = false;
            ShowAddressHint();
            EnableActions();
        };
        OpenPanel.Click += delegate { Attempt(() => Browse(Address.Text.Trim())); };
        ProbePanel.Click += delegate { Probe(); };
        Temporary.Click += delegate {
            Attempt(delegate {
                if (!helperRunning()) temporary(this);
                Status.Text = helperRunning() ? "W osobnym oknie sprawdź kartę i stan adresu. Wróć tu i otwórz panel P5." :
                    "Nie otwarto okna adresu. Możesz ponownie sprawdzić panel.";
            });
        };
        copyIP.Click += delegate { Copy(plan.AP); };
        copyMask.Click += delegate { Copy(plan.Mask); };
        Forward.Click += delegate { Attempt(Advance); };
        Back.Click += delegate {
            Page(Step - 1);
            if (Step == 4) Status.Text = "Przed ponowną zmianą ustawień odłącz P5 od głównej sieci i podłącz komputer bezpośrednio do LAN P5.";
        };
        exit.Click += delegate { Close(); };
        timer.Tick += delegate { Poll(); };
        Page(1);
    }

    void Attempt(Action action) {
        try { action(); }
        catch (Exception e) { Status.Text = e.Message; }
    }

    void Copy(string value) {
        Attempt(delegate { Clipboard.SetText(value); Status.Text = "Skopiowano " + value; });
    }

    void ShowAddressHint() {
        Status.Text = !Checks.Private(original) ? "Wpisz prywatny adres IPv4 P5, bez http:// ani ścieżki." :
            (original == plan.Gateway || original == plan.Server) ?
            "Ten adres ma również router lub serwer DHCP w głównej sieci. Odłącz ją od komputera i P5 przed otwarciem panelu." :
            "Sprawdź adres P5 przed otwarciem strony. Jeśli używasz HTTPS, otwórz właściwy adres w przeglądarce.";
    }

    void Page(int step) {
        ResetWatch();
        Step = step;
        if (step <= 3) ConfirmedAddress = null;
        Confirm.Checked = false;
        Address.ReadOnly = step != 1;
        Address.Text = step <= 2 ? original : plan.AP;
        addressLabel.Text = step <= 2 ? "Obecne IP" : "IP z planu";
        ProbePanel.Visible = step == 1 || step == 3 || step == 5;
        Temporary.Visible = step == 3;
        copyIP.Visible = copyMask.Visible = step == 2;
        Back.Enabled = step > 1;
        Forward.Text = step == 5 ? "Test Wi-Fi" : "Dalej";
        Status.Clear();
        string heading;
        switch (step) {
            case 1:
                heading = "Połącz komputer bezpośrednio z P5";
                instructions.Text = "Sprawdź rezerwacje i urządzenia ze stałym IP. Adres " + plan.AP + " musi być wolny lub należeć do P5.\r\n\r\n" +
                    "Zamknij Tftpd. Odłącz P5 i komputer od innych sieci, w tym Wi-Fi. Podłącz komputer kablem do LAN P5. " +
                    "Wpisz aktualny adres P5 i potwierdź połączenie. Po otwarciu strony upewnij się, że to panel właściwego P5.";
                Confirm.Text = "Komputer jest podłączony tylko do LAN P5. Adres z planu jest dostępny.";
                ShowAddressHint();
                break;
            case 2:
                heading = "Zapisz kopię, ustaw Wi-Fi i LAN";
                instructions.Text = "W panelu P5 zapisz kopię ustawień przez Backup/Restore i zanotuj obecny adres " + original +
                    ". Nadaj głównemu Wi-Fi P5 odrębną nazwę na czas testu i ustaw silne hasło.\r\n\r\n" +
                    "W Advanced Settings → Network → LAN ustaw IP " + plan.AP + " i maskę " + plan.Mask +
                    ". Zapisz ustawienia. Poczekaj na ponowne uruchomienie panelu.";
                Confirm.Text = "Mam kopię ustawień. Wi-Fi, adres i maska są zapisane na P5.";
                Status.Text = "Hasło wpisuj wyłącznie w panelu P5. Asystent nie zapisuje zmian w routerze.";
                break;
            case 3:
                heading = "Sprawdź dostęp pod adresem z planu";
                instructions.Text = "Pozostaw kabel między komputerem a LAN P5. Połącz się ponownie i otwórz " + plan.AP +
                    ". Sprawdź model oraz adres w panelu.\r\n\r\nJeśli komputer nie ma IP w tej podsieci, sprawdź ustawienia karty. " +
                    "Opcja „IP na 10 min” jest przeznaczona tylko do osobnego kabla PC → LAN P5.";
                Confirm.Text = "Widzę panel właściwego P5 pod adresem " + plan.AP + ".";
                Status.Text = "Test HTTP jest opcjonalny. Odpowiedź HTTP nie identyfikuje urządzenia. Jeśli panel działa tylko przez HTTPS, sprawdź go ręcznie.";
                break;
            case 4:
                heading = "Wyłącz serwer DHCP na P5";
                instructions.Text = "W panelu P5 pod " + plan.AP + " wybierz Advanced Settings → Network → DHCP Server. " +
                    "Wyłącz serwer DHCP, zapisz i sprawdź, czy P5 nie rozgłasza własnej bramy IPv6 lub DHCPv6. Zachowaj DHCP głównej sieci.\r\n\r\n" +
                    "Zamknij okno tymczasowego IP i sprawdź, czy dodatkowy adres został usunięty. Przywróć ustawienia karty.";
                Confirm.Text = "DHCP na P5 jest wyłączone. Tymczasowe IP usunięte lub nie było używane.";
                Status.Text = "Po zapisaniu zmian komputer może stracić adres z P5. Do testu przygotuj klienta z automatycznym IPv4.";
                break;
            default:
                heading = "Połącz LAN z LAN i sprawdź Wi-Fi";
                instructions.Text = "Odłącz kabel od komputera. Połącz LAN głównego routera z LAN P5 jednym kablem. WAN pozostaw pusty. " +
                    "Połącz komputer tylko z Wi-Fi P5 i zaznacz potwierdzenie. Kliknij „Test Wi-Fi”.\r\n\r\n" +
                    "Sprawdź też panel P5, Internet i dzierżawę na głównym routerze. Powtórz po restarcie i na obu pasmach.";
                Confirm.Text = "Sprawdzam osobną sieć Wi-Fi P5. Komputer pobiera adres automatycznie.";
                Status.Text = "Program sprawdza adres, maskę, bramę i serwer DHCP w Windows. Nazwę sieci i dostęp do Internetu sprawdzasz samodzielnie.";
                break;
        }
        title.Text = step + " / 5     " + heading;
        EnableActions();
    }

    void EnableActions() {
        bool ready = !testingPanel && watch == null;
        bool accessible = Checks.Private(Address.Text.Trim()) && (Step != 1 || Confirm.Checked);
        Back.Enabled = !testingPanel && Step > 1;
        Address.Enabled = !testingPanel;
        OpenPanel.Enabled = ProbePanel.Enabled = accessible && ready;
        Temporary.Enabled = ready;
        Confirm.Enabled = !testingPanel;
        Forward.Enabled = !testingPanel && Confirm.Checked && accessible;
    }

    async void Probe() {
        testingPanel = true;
        EnableActions();
        string target = Address.Text.Trim();
        Status.Text = "Sprawdzam http://" + target + "/ bez logowania…";
        string result;
        try { result = await probe(target); }
        catch (Exception e) { result = e.Message; }
        if (IsDisposed || Disposing || !Visible) return;
        testingPanel = false;
        Status.Text = result;
        report("ASYSTENT AP | Test panelu " + target + "\r\n" + result);
        EnableActions();
    }

    void Advance() {
        if (Step == 5) {
            if (watch != null) { ResetWatch(); EnableActions(); return; }
            watch = new WifiWatch();
            elapsed.Restart();
            Forward.Text = "Zatrzymaj test";
            EnableActions();
            timer.Start();
            Poll();
            return;
        }
        if (Step == 4 && helperRunning()) {
            Status.Text = "Zamknij okno tymczasowego IP i sprawdź usunięcie adresu na komputerze przed podłączeniem głównej sieci.";
            Confirm.Checked = false;
            return;
        }
        if (Step == 3) ConfirmedAddress = plan.AP;
        report("ASYSTENT AP | " + DateTime.Now.ToString("yyyy-MM-dd HH:mm:ss") +
            " | Potwierdzenie użytkownika " + Step + "/5\r\n" + Confirm.Text);
        Page(Step + 1);
    }

    void ResetWatch() {
        timer.Stop();
        elapsed.Stop();
        watch = null;
        if (Step == 5) {
            Forward.Text = "Test Wi-Fi";
            Status.Text = "Wybierz „Test Wi-Fi”, aby uzyskać aktualny wynik. Odczyty dotyczą tylko ustawień IPv4 w Windows.";
        }
    }

    internal void Poll() {
        if (watch == null) return;
        try {
            watch.Observe(plan,ReadClients(),(int)elapsed.Elapsed.TotalSeconds);
            string result = watch.Status;
            if (watch.Finished) {
                ResetWatch();
                EnableActions();
                report("ASYSTENT AP | " + DateTime.Now.ToString("yyyy-MM-dd HH:mm:ss") +
                    " | SSID wskazane przez użytkownika. Odczyt IPv4 z Windows\r\n" + result);
            }
            Status.Text = result;
        } catch (Exception e) {
            ResetWatch();
            EnableActions();
            Status.Text = "Nie udało się odczytać kart sieciowych. " + e.Message;
        }
    }

    protected override void Dispose(bool disposing) {
        if (disposing) timer.Dispose();
        base.Dispose(disposing);
    }
}

partial class Dashboard {
    void StartGuide() {
        if (active != null || listener != null || exporting || checkingPanel) {
            Print("Przed zmianą sieci zakończ bieżącą operację i zamknij Tftpd.");
            return;
        }
        if (currentPlan == null) PlanAp();
        if (currentPlan == null) return;
        using (var guide = new ApGuide(currentPlan,ip.Text.Trim(),ReadPanel,ShowTemporaryAddress,HelperRunning,Print)) {
            guide.ShowDialog(this);
            if (guide.ConfirmedAddress != null) ip.Text = guide.ConfirmedAddress;
        }
        if (HelperRunning()) Print("Przed przyłączeniem sieci zamknij okno tymczasowego IP i sprawdź ustawienia karty.");
    }
}
