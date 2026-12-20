using System;
using System.Net;
using System.Net.NetworkInformation;
using System.Net.Sockets;
using System.Collections.Generic;
using System.IO;
using System.Windows.Forms;
using System.Drawing;

internal sealed class ApPlan {
    internal readonly string Gateway, Mask, First, Last, AP, PC, Server, Instructions;
    readonly uint start, end, network, broadcast;

    internal static uint Number(string text, string label, bool mask) {
        IPAddress ip;
        if (!IPAddress.TryParse(text, out ip) || ip.AddressFamily != AddressFamily.InterNetwork ||
            ip.ToString() != text || (!mask && !Checks.Private(text)))
            throw new ArgumentException("Sprawdź pole " + label + ". Użyj prywatnego adresu IPv4 lub maski w zapisie z kropkami.");
        byte[] b = ip.GetAddressBytes();
        return ((uint)b[0] << 24) | ((uint)b[1] << 16) | ((uint)b[2] << 8) | b[3];
    }
    static string Address(uint n) {
        return new IPAddress(new byte[] { (byte)(n >> 24), (byte)(n >> 16), (byte)(n >> 8), (byte)n }).ToString();
    }
    static uint Host(string text, string label, uint network, uint broadcast) {
        uint host = Number(text, label, false);
        if (host <= network || host >= broadcast)
            throw new ArgumentException(label + " poza podsiecią lub jest adresem sieci albo rozgłoszeniowym.");
        return host;
    }
    internal ApPlan(string gateway, string mask, string first, string last, string ap, string pc, string server = "", bool suggest = false) {
        uint gw = Number(gateway, "Router", false), m = Number(mask, "Maska", true);
        uint span = ~m;
        if (m == 0 || span < 3 || (span & (span + 1)) != 0)
            throw new ArgumentException("Maska musi być ciągła i zapewniać adresy hostów.");
        network = gw & m;
        broadcast = gw | span;
        if (!Checks.Private(Address(network)) || !Checks.Private(Address(broadcast)))
            throw new ArgumentException("Podaj maskę prywatnej podsieci LAN.");
        Host(gateway, "Router", network, broadcast);
        uint lo = Host(first, "Start DHCP", network, broadcast), hi = Host(last, "Koniec DHCP", network, broadcast);
        if (lo > hi || (lo <= gw && gw <= hi)) throw new ArgumentException("Sprawdź kolejność i zakres DHCP. Wyklucz adres routera.");
        if (suggest) {
            uint candidate = network + 1;
            // Skip the entire pool in one step, even with a large subnet.
            while (candidate < broadcast) {
                if (candidate >= lo && candidate <= hi) { candidate = hi + 1; continue; }
                string text = Address(candidate);
                if (candidate != gw && text != pc && text != server) break;
                candidate++;
            }
            if (candidate >= broadcast)
                throw new ArgumentException("Brak adresu poza pulą DHCP i podanymi urządzeniami. Sprawdź zakres adresów.");
            ap = Address(candidate);
        }
        uint ip = Host(ap, "Adres P5", network, broadcast);
        if (ip == gw || (ip >= lo && ip <= hi) || ip == Number(pc, "Komputer", false))
            throw new ArgumentException("Adres P5 koliduje z routerem, komputerem lub pulą DHCP.");
        Host(pc, "Komputer", network, broadcast);
        if (pc == gateway) throw new ArgumentException("Adres komputera pokrywa się z bramą.");
        if (server != "") {
            Number(server, "Serwer DHCP", false);
            if (server == ap) throw new ArgumentException("P5 nie może przejąć adresu serwera DHCP.");
            if (server == pc) throw new ArgumentException("Adres serwera DHCP należy do komputera.");
        }
        Gateway = gateway; Mask = mask; First = first; Last = last; AP = ap; PC = pc; Server = server;
        start = lo; end = hi;
        Instructions = "PLAN AP  |  P5 R21  |  tylko instrukcja, bez zmian\r\n" +
            "Sieć " + Address(network) + "   Maska " + mask + "   Brama " + gateway + "\r\n" +
            "Pula DHCP " + first + " - " + last + "\r\n" +
            "Serwer DHCP " + (server.Length == 0 ? "nieustalony" : server) + "\r\n" +
            "P5 LAN " + ap + "   Panel po zmianie http://" + ap + "/\r\n\r\n" +
            "1. Sprawdź w rezerwacjach i u administratora, czy " + ap + " jest wolny. Program nie wykrywa innych statycznych adresów IP.\r\n" +
            "2. Odłącz P5 od innych sieci. Podłącz PC do LAN P5. Zapisz kopię ustawień w Backup/Restore i dotychczasowy adres.\r\n" +
            "3. Ustaw nazwę i silne hasło głównego Wi-Fi. W Advanced Settings > Network > LAN ustaw " + ap + " i maskę " + mask + ". Zapisz.\r\n" +
            "4. Połącz ponownie komputer z P5 i otwórz http://" + ap + "/. W razie potrzeby ustaw na PC wolny adres z tej samej podsieci na izolowanym kablu.\r\n" +
            "5. Advanced Settings > Network > DHCP Server: wyłącz serwer na P5. Sprawdź, czy P5 nie rozgłasza własnej bramy IPv6 (RA/DHCPv6). Zapisz.\r\n" +
            "6. Połącz jednym kablem LAN routera z LAN P5. WAN pozostaw pusty. Przywróć DHCP na komputerze. Połącz się z Wi-Fi P5 i odłącz pozostałe karty testowe.\r\n" +
            "7. Sprawdź bramę " + gateway + ", dzierżawę z głównej sieci, Internet i panel P5 pod " + ap + ". Powtórz po restarcie.\r\n" +
            "Powrót do poprzednich ustawień. Odłącz przewód do routera, podłącz PC do LAN P5, ustaw wolny adres w tej podsieci i przywróć kopię pod http://" + ap + "/.";
    }

    internal string Encode() {
        return String.Join("|", new[] {"P5AP1", Gateway, Mask, First, Last, AP, PC, Server});
    }
    internal static ApPlan Parse(string raw) {
        if (raw.Length > 256 || raw.IndexOfAny(new char[]{'\r','\n','\0'}) >= 0)
            throw new InvalidDataException("Nieprawidłowy format planu AP.");
        var f = raw.Split('|');
        if (f.Length != 8 || f[0] != "P5AP1") throw new InvalidDataException("Wybierz zapisany plik .p5ap.");
        return new ApPlan(f[1],f[2],f[3],f[4],f[5],f[6],f[7]);
    }
    internal static ApPlan ReadFile(string path) {
        using (var file = File.OpenRead(path)) {
            if (file.Length > 256) throw new InvalidDataException("Plik planu AP jest za duży.");
            using (var reader = new StreamReader(file)) return Parse(reader.ReadToEnd());
        }
    }

    // Evaluate each IPv4 address independently. A matching lease alone cannot identify the access point.
    internal string Assess(ClientAddress item, bool ambiguous) {
        bool matched;
        return Assess(item, ambiguous, out matched);
    }
    internal string Assess(ClientAddress item, bool ambiguous, out bool matched) {
        matched = false;
        var fail = new List<string>();
        var check = new List<string>();
        if (item.IP == "-") return "BŁĄD | Brak IPv4. Sprawdź kabel lub połączenie Wi-Fi oraz DHCP.";
        if (item.IP.StartsWith("169.254.",StringComparison.Ordinal))
            return "BŁĄD | Adres lokalny 169.254.x.x. Sprawdź połączenie LAN–LAN i DHCP głównego routera.";
        uint host;
        try { host = Host(item.IP, "Adres klienta", network, broadcast); }
        catch (ArgumentException) { return "BŁĄD | Adres klienta poza zaplanowaną siecią LAN."; }
        if (host < start || host > end) check.Add("adres poza pulą, sprawdź rezerwacje");
        if (item.IP == AP || item.IP == Gateway || item.IP == Server) fail.Add("kolizja adresu klienta z urządzeniem sieciowym");
        if (item.Mask != Mask) fail.Add("oczekiwana maska " + Mask);
        if (item.Gateway == "*") check.Add("kilka bram IPv4 na jednej karcie");
        else if (item.Gateway == AP) fail.Add("P5 pełni rolę bramy, sprawdź port WAN i DHCP na P5");
        else if (item.Gateway != Gateway) fail.Add("oczekiwana brama " + Gateway);
        if (!item.Leased) check.Add("brak potwierdzonej dzierżawy DHCP, sprawdź ręczne IP");
        if (item.Dhcp == AP) fail.Add("P5 przydziela adresy, wyłącz na nim serwer DHCP");
        else if (!Checks.Private(item.Dhcp)) check.Add("nie ustalono serwera DHCP tej karty");
        else if (Server == "") check.Add("brak serwera DHCP w planie, porównaj go z główną siecią");
        else if (item.Dhcp != Server) fail.Add("inny serwer DHCP niż w planie (" + Server + ")");
        if (ambiguous) check.Add("aktywnych jest kilka adresów, powtórz test na jednym połączeniu");
        matched = fail.Count + check.Count == 0;
        if (matched) return "ZGODNE | Adres z puli, maska, brama i serwer DHCP pasują do planu.";
        string label = fail.Count > 0 ? "BŁĄD" : "SPRAWDŹ";
        fail.AddRange(check);
        return label + " | " + String.Join(". ", fail) + ".";
    }
}

internal sealed class ClientAddress {
    internal string Name, IP = "-", Mask = "-", Gateway = "-", Dhcp = "-";
    internal bool Leased, Wireless;
    public override string ToString() { return (Wireless ? "Wi-Fi  " : "Ethernet  ") + Name + "   " + IP + "   Brama " + Gateway; }
    internal static string SingleV4(IEnumerable<IPAddress> values) {
        string found = "-";
        foreach (var value in values) {
            if (value.AddressFamily != AddressFamily.InterNetwork || value.Equals(IPAddress.Any)) continue;
            if (found != "-" && found != value.ToString()) return "*";
            found = value.ToString();
        }
        return found;
    }
    internal static List<ClientAddress> Find() {
        var list = new List<ClientAddress>();
        foreach (var nic in NetworkInterface.GetAllNetworkInterfaces()) {
            if (nic.OperationalStatus != OperationalStatus.Up ||
                (nic.NetworkInterfaceType != NetworkInterfaceType.Ethernet &&
                 nic.NetworkInterfaceType != NetworkInterfaceType.Wireless80211)) continue;
            bool wireless = nic.NetworkInterfaceType == NetworkInterfaceType.Wireless80211;
            int count = list.Count;
            try {
                var props = nic.GetIPProperties();
                var gateways = new List<IPAddress>();
                foreach (var g in props.GatewayAddresses) gateways.Add(g.Address);
                string gateway = SingleV4(gateways), dhcp = SingleV4(props.DhcpServerAddresses);
                var ipv4 = props.GetIPv4Properties();
                foreach (var a in props.UnicastAddresses) {
                    if (a.Address.AddressFamily != AddressFamily.InterNetwork) continue;
                    bool leased = ipv4 != null && ipv4.IsDhcpEnabled && a.PrefixOrigin == PrefixOrigin.Dhcp;
                    list.Add(new ClientAddress { Wireless = wireless, Name = nic.Name, IP = a.Address.ToString(),
                        Mask = a.IPv4Mask == null ? "-" : a.IPv4Mask.ToString(), Gateway = gateway,
                        Dhcp = dhcp, Leased = leased });
                }
            } catch (NetworkInformationException) {
                list.Add(new ClientAddress { Wireless = wireless, Name = nic.Name + " (brak danych karty)" });
            }
            if (list.Count == count) list.Add(new ClientAddress { Wireless = wireless, Name = nic.Name });
        }
        return list;
    }
}

partial class Dashboard {
    ApPlan currentPlan;

    void PlanAp() {
        if (TemporaryInUse()) return;
        using (var win = new Form { Text = "P5 | Plan punktu dostępowego", Font = this.Font,
            ClientSize = new Size(630, 525), StartPosition = FormStartPosition.CenterParent,
            MinimizeBox = false, MaximizeBox = false, FormBorderStyle = FormBorderStyle.FixedDialog,
            AutoScaleMode = AutoScaleMode.Font, AutoScroll = true }) {
            var grid = new TableLayoutPanel { Dock = DockStyle.Fill, ColumnCount = 2, Padding = new Padding(14), AutoScroll = true };
            grid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 39));
            grid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 61));
            win.Controls.Add(grid);
            var heading = new Label { Text = "Połącz komputer z głównym routerem. Sprawdź jego pulę DHCP. Jeśli adres serwera DHCP jest nieznany, pozostaw ostatnie pole puste.", AutoSize = true, MaximumSize = new Size(575,0) };
            grid.Controls.Add(heading, 0, 0); grid.SetColumnSpan(heading, 2);
            var adapters = new ComboBox { Dock = DockStyle.Top, DropDownStyle = ComboBoxStyle.DropDownList, DropDownWidth = 500 };
            grid.Controls.Add(new Label { Text = "Sieć główna", AutoSize = true }, 0, 1);
            grid.Controls.Add(adapters, 1, 1);
            string[] labels = { "Brama routera", "Maska podsieci", "Adres komputera", "Pierwszy adres DHCP", "Ostatni adres DHCP", "Wolny adres dla P5", "Serwer DHCP (opcjonalnie)" };
            var fields = new TextBox[labels.Length];
            for (int i = 0; i < fields.Length; i++) {
                fields[i] = new TextBox { Dock = DockStyle.Top };
                grid.Controls.Add(new Label { Text = labels[i], AutoSize = true, Anchor = AnchorStyles.Left }, 0, i + 2);
                grid.Controls.Add(fields[i], 1, i + 2);
            }
            var status = new Label { AutoSize = true, MaximumSize = new Size(575,0), ForeColor = Color.DarkSlateBlue,
                Text = "Wybierz interfejs lub wpisz adresy ręcznie." };
            grid.Controls.Add(status, 0, 9); grid.SetColumnSpan(status, 2);
            adapters.SelectedIndexChanged += delegate {
                var row = adapters.SelectedItem as ClientAddress;
                if (row == null) return;
                fields[0].Text = row.Gateway; fields[1].Text = row.Mask; fields[2].Text = row.IP;
                for (int i = 3; i < 6; i++) fields[i].Clear();
                fields[6].Text = row.Leased && Checks.Private(row.Dhcp) ? row.Dhcp : "";
                status.ForeColor = Color.DarkSlateBlue;
                status.Text = fields[6].Text == "" ? "Sprawdź adres serwera DHCP na głównym routerze." :
                    "Adres serwera pobrano z Windows. Sprawdź początek i koniec puli.";
            };
            var propose = new Button { Text = "Zaproponuj IP dla P5", AutoSize = true, Anchor=AnchorStyles.Left };
            grid.Controls.Add(propose,0,10);
            propose.Click += delegate {
                try {
                    var proposal = new ApPlan(fields[0].Text.Trim(), fields[1].Text.Trim(), fields[3].Text.Trim(),
                        fields[4].Text.Trim(), "", fields[2].Text.Trim(), fields[6].Text.Trim(), true);
                    fields[5].Text = proposal.AP;
                    status.ForeColor = Color.DarkSlateBlue;
                    status.Text = "Propozycja poza pulą DHCP. Sprawdź w rezerwacjach i na innych urządzeniach, czy adres jest wolny.";
                } catch (ArgumentException e) { status.Text = e.Message; status.ForeColor = Color.Firebrick; }
            };
            var submit = new Button { Text = "Sprawdź i pokaż plan", AutoSize = true, Anchor = AnchorStyles.Right };
            grid.Controls.Add(submit, 1, 10);
            submit.Click += delegate {
                try {
                    var plan = new ApPlan(fields[0].Text.Trim(), fields[1].Text.Trim(), fields[3].Text.Trim(),
                        fields[4].Text.Trim(), fields[5].Text.Trim(), fields[2].Text.Trim(), fields[6].Text.Trim());
                    SetPlan(plan);
                    win.Close();
                } catch (ArgumentException e) { status.Text = e.Message; status.ForeColor = Color.Firebrick; }
            };
            win.AcceptButton = submit;
            try {
                foreach (var row in ClientAddress.Find())
                    if (Checks.Private(row.IP) && Checks.Private(row.Gateway)) adapters.Items.Add(row);
                if (currentPlan != null) {
                    var values = new [] { currentPlan.Gateway, currentPlan.Mask, currentPlan.PC, currentPlan.First,
                        currentPlan.Last, currentPlan.AP, currentPlan.Server };
                    for (int i = 0; i < fields.Length; i++) fields[i].Text = values[i];
                    status.Text = "Edycja planu. Wybór karty zastąpi adresy i wyczyści zakres DHCP.";
                } else if (adapters.Items.Count == 1) adapters.SelectedIndex = 0;
            } catch (NetworkInformationException e) { status.Text = e.Message; }
            win.ShowDialog(this);
        }
    }

    void SetPlan(ApPlan plan) {
        currentPlan = plan;
        Print(plan.Instructions);
        Print("Zachowaj plan przyciskiem „Zapisz plan AP”. Wybierz „Asystent AP” lub po przełączeniu na Wi-Fi P5 uruchom „Test AP”.");
    }

    bool HavePlan() {
        if (currentPlan != null) return true;
        Print("Najpierw utwórz lub wczytaj plan AP.");
        return false;
    }

    void SavePlan() {
        if (!HavePlan()) return;
        using (var d = new SaveFileDialog { FileName="Cudy-P5.p5ap", Filter="Plan P5|*.p5ap", DefaultExt="p5ap" }) {
            if (d.ShowDialog(this) != DialogResult.OK) return;
            File.WriteAllText(d.FileName, currentPlan.Encode());
            Print("Zapisano plan AP. Zawiera adresy sieciowe. Nie zawiera danych logowania.");
        }
    }

    void LoadPlan() {
        if (TemporaryInUse()) return;
        using (var d = new OpenFileDialog { Filter="Plan P5|*.p5ap" }) {
            if (d.ShowDialog(this) == DialogResult.OK) SetPlan(ApPlan.ReadFile(d.FileName));
        }
    }

    void PanelAfterChange() {
        if (!HavePlan()) return;
        ip.Text = currentPlan.AP;
        Open("/");
    }

    void ShowClients() {
        var list = ClientAddress.Find();
        Print("TEST AP | " + DateTime.Now.ToString("yyyy-MM-dd HH:mm:ss") +
              "\r\nPołącz się tylko z testowanym Wi-Fi lub LAN P5. Zgodność IPv4 nie identyfikuje nadajnika Wi-Fi.");
        if (currentPlan == null) Print("Tryb podglądu. Utwórz lub wczytaj plan AP, aby porównać adresy.");
        if (list.Count == 0) Print("Brak aktywnego Ethernet lub Wi-Fi. Sprawdź połączenie.");
        foreach (var item in list) {
            var message = item + "\r\nMaska " + item.Mask + "   DHCP " + item.Dhcp +
                (item.Leased ? "   Adres z DHCP" : "   Brak potwierdzonej dzierżawy");
            if (currentPlan != null) message += "\r\n" + currentPlan.Assess(item, list.Count > 1);
            if (!item.Wireless) message += "\r\nTo połączenie Ethernet. Wynik nie potwierdza działania Wi-Fi P5.";
            Print(message);
        }
        Print("Sprawdź też dzierżawę na głównym routerze, otwarcie panelu P5 i dostęp do Internetu. Znak * oznacza wiele adresów, a - brak danych.");
    }
}
