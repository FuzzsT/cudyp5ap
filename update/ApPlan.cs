using System;
using System.Net;
using System.Net.NetworkInformation;
using System.Net.Sockets;
using System.Text;
using System.Windows.Forms;
using System.Drawing;

internal static class ApPlan {
    static uint Number(string text, string label, bool mask) {
        IPAddress ip;
        if (!IPAddress.TryParse(text, out ip) || ip.AddressFamily != AddressFamily.InterNetwork ||
            ip.ToString() != text || (!mask && !Checks.Private(text)))
            throw new ArgumentException("Sprawdz pole " + label + ". Uzyj zapisu IPv4 z kropkami i prywatnych adresow LAN.");
        byte[] b = ip.GetAddressBytes();
        return ((uint)b[0] << 24) | ((uint)b[1] << 16) | ((uint)b[2] << 8) | b[3];
    }
    static string Address(uint n) {
        return new IPAddress(new byte[] { (byte)(n >> 24), (byte)(n >> 16), (byte)(n >> 8), (byte)n }).ToString();
    }
    static uint Host(string text, string label, uint network, uint broadcast) {
        uint host = Number(text, label, false);
        if (host <= network || host >= broadcast)
            throw new ArgumentException(label + " poza podsiecia lub jest adresem sieci albo rozgloszeniowym.");
        return host;
    }
    internal static string Create(string gateway, string mask, string first, string last, string ap, string pc) {
        uint gw = Number(gateway, "Router", false), m = Number(mask, "Maska", true);
        uint span = ~m;
        if (m == 0 || span < 3 || (span & (span + 1)) != 0)
            throw new ArgumentException("Maska musi byc ciagla i zapewniac adresy hostow.");
        uint network = gw & m, broadcast = gw | span;
        if (!Checks.Private(Address(network)) || !Checks.Private(Address(broadcast)))
            throw new ArgumentException("Podaj maske prywatnej podsieci LAN.");
        Host(gateway, "Router", network, broadcast);
        uint lo = Host(first, "Start DHCP", network, broadcast), hi = Host(last, "Koniec DHCP", network, broadcast);
        if (lo > hi || (lo <= gw && gw <= hi)) throw new ArgumentException("Sprawdz kolejnosc i zakres DHCP. Wyklucz adres routera.");
        uint ip = Host(ap, "Adres P5", network, broadcast);
        if (ip == gw || (ip >= lo && ip <= hi) || ip == Number(pc, "Komputer", false))
            throw new ArgumentException("Adres P5 koliduje z routerem, komputerem lub pula DHCP.");
        Host(pc, "Komputer", network, broadcast);
        if (pc == gateway) throw new ArgumentException("Adres komputera pokrywa sie z brama.");
        return "PLAN AP  |  P5 R21  |  tylko instrukcja, bez zmian\r\n" +
            "Siec " + Address(network) + "   Maska " + mask + "   Brama " + gateway + "\r\n" +
            "DHCP glownego routera " + first + " - " + last + "\r\n" +
            "P5 LAN " + ap + "   Panel po zmianie http://" + ap + "/\r\n\r\n" +
            "1. Sprawdz w rezerwacjach i u administratora, czy " + ap + " jest wolny. Program nie wykrywa innych statycznych IP.\r\n" +
            "2. Odlacz P5 od innych sieci. Podlacz PC do LAN P5. Zapisz kopie ustawien w Backup/Restore i dotychczasowy adres.\r\n" +
            "3. Ustaw nazwe i silne haslo glownego Wi-Fi. W Advanced Settings > Network > LAN ustaw " + ap + " i maske " + mask + ". Zapisz.\r\n" +
            "4. Polacz ponownie komputer z P5 i otworz http://" + ap + "/. W razie potrzeby ustaw na PC wolny adres z tej samej podsieci na izolowanym kablu.\r\n" +
            "5. Advanced Settings > Network > DHCP Server: wylacz serwer na P5. Sprawdz, czy P5 nie rozglasza wlasnej bramy IPv6 (RA/DHCPv6). Zapisz.\r\n" +
            "6. Polacz jednym kablem LAN routera z LAN P5. WAN pozostaw pusty. Przywroc automatyczny adres klienta, polacz z Wi-Fi P5, odlacz drugi interfejs testowy.\r\n" +
            "7. Sprawdz brame " + gateway + ", dzierzawe z glownej sieci, Internet i panel P5 pod " + ap + ". Powtorz po restarcie.\r\n" +
            "Powrot: odlacz przewod do routera, podlacz PC do LAN P5, ustaw wolny adres w tej podsieci i przywroc kopie pod http://" + ap + "/.";
    }
}

partial class Dashboard {
    sealed class LanInfo {
        public string Name, IP, Mask, Gateway, Dhcp;
        public override string ToString() { return Name + "   " + IP + "   GW " + Gateway; }
    }

    static void FindClients(ComboBox list) {
        list.Items.Clear();
        foreach (var nic in NetworkInterface.GetAllNetworkInterfaces()) {
            if (nic.OperationalStatus != OperationalStatus.Up ||
                (nic.NetworkInterfaceType != NetworkInterfaceType.Ethernet &&
                 nic.NetworkInterfaceType != NetworkInterfaceType.Wireless80211)) continue;
            try {
                var props = nic.GetIPProperties();
                string dhcp = "-";
                foreach (var server in props.DhcpServerAddresses)
                    if (server.AddressFamily == AddressFamily.InterNetwork) { dhcp = server.ToString(); break; }
                foreach (var a in props.UnicastAddresses) {
                    if (a.Address.AddressFamily != AddressFamily.InterNetwork || a.IPv4Mask == null ||
                        !Checks.Private(a.Address.ToString())) continue;
                    foreach (var g in props.GatewayAddresses) {
                        if (!Checks.Private(g.Address.ToString())) continue;
                        list.Items.Add(new LanInfo { Name = nic.Name, IP = a.Address.ToString(), Mask = a.IPv4Mask.ToString(),
                            Gateway = g.Address.ToString(), Dhcp = dhcp });
                    }
                }
            } catch (NetworkInformationException) { continue; }
        }
        if (list.Items.Count == 1) list.SelectedIndex = 0;
    }

    void PlanAp() {
        using (var win = new Form { Text = "P5 | Plan punktu dostepowego", Font = this.Font,
            ClientSize = new Size(630, 485), StartPosition = FormStartPosition.CenterParent,
            MinimizeBox = false, MaximizeBox = false, FormBorderStyle = FormBorderStyle.FixedDialog,
            AutoScaleMode = AutoScaleMode.Font, AutoScroll = true }) {
            var grid = new TableLayoutPanel { Dock = DockStyle.Fill, ColumnCount = 2, Padding = new Padding(14), AutoScroll = true };
            grid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 39));
            grid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 61));
            win.Controls.Add(grid);
            var heading = new Label { Text = "Zacznij na komputerze podlaczonym do glownego routera. Sprawdz pule DHCP w jego panelu. Program tylko przygotowuje plan.", AutoSize = true, MaximumSize = new Size(575,0) };
            grid.Controls.Add(heading, 0, 0); grid.SetColumnSpan(heading, 2);
            var adapters = new ComboBox { Dock = DockStyle.Top, DropDownStyle = ComboBoxStyle.DropDownList, DropDownWidth = 500 };
            grid.Controls.Add(new Label { Text = "Siec glowna", AutoSize = true }, 0, 1);
            grid.Controls.Add(adapters, 1, 1);
            string[] labels = { "Brama routera", "Maska podsieci", "Adres komputera", "Pierwszy adres DHCP", "Ostatni adres DHCP", "Wolny adres dla P5" };
            var fields = new TextBox[labels.Length];
            for (int i = 0; i < fields.Length; i++) {
                fields[i] = new TextBox { Dock = DockStyle.Top };
                grid.Controls.Add(new Label { Text = labels[i], AutoSize = true, Anchor = AnchorStyles.Left }, 0, i + 2);
                grid.Controls.Add(fields[i], 1, i + 2);
            }
            var status = new Label { AutoSize = true, MaximumSize = new Size(575,0), ForeColor = Color.DarkSlateBlue,
                Text = "Wybierz interfejs lub wpisz adresy recznie." };
            grid.Controls.Add(status, 0, 8); grid.SetColumnSpan(status, 2);
            adapters.SelectedIndexChanged += delegate {
                var row = adapters.SelectedItem as LanInfo;
                if (row == null) return;
                fields[0].Text = row.Gateway; fields[1].Text = row.Mask; fields[2].Text = row.IP;
                for (int i = 3; i < 6; i++) fields[i].Clear();
                status.Text = "Serwer DHCP widoczny na PC: " + row.Dhcp + ". Zakres sprawdz w panelu routera.";
            };
            var submit = new Button { Text = "Sprawdz i pokaz plan", AutoSize = true, Anchor = AnchorStyles.Right };
            grid.Controls.Add(submit, 1, 9);
            submit.Click += delegate {
                try {
                    string plan = ApPlan.Create(fields[0].Text.Trim(), fields[1].Text.Trim(), fields[3].Text.Trim(),
                        fields[4].Text.Trim(), fields[5].Text.Trim(), fields[2].Text.Trim());
                    Print(plan);
                    win.Close();
                } catch (ArgumentException e) { status.Text = e.Message; status.ForeColor = Color.Firebrick; }
            };
            win.AcceptButton = submit;
            try { FindClients(adapters); } catch (NetworkInformationException e) { status.Text = e.Message; }
            win.ShowDialog(this);
        }
    }

    void ShowClients() {
        using (var list = new ComboBox()) {
            FindClients(list);
            Print("Test po podlaczeniu do Wi-Fi P5. Porownaj z planem i sprawdz dzierzawe w glownym routerze.");
            foreach (LanInfo client in list.Items)
                Print(client + "   Maska " + client.Mask + "   DHCP " + client.Dhcp);
            if (list.Items.Count == 0) Print("Brak aktywnego Ethernet lub Wi-Fi z prywatna brama IPv4. Sprawdz DHCP.");
        }
    }
}
