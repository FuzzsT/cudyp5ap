using System;
using System.IO;
using System.Net;
using System.Net.NetworkInformation;
using System.Threading.Tasks;
using System.Windows.Forms;

partial class Dashboard {
    bool exporting;
    string lastFolder;

    void CheckTftpd() {
        const string address = "192.168.1.88";
        int eligible = 0, sameSubnet = 0;
        Print("Tftpd64 | Kontrola przed startem na izolowanym LAN. Adres PC wg ogolnej instrukcji Cudy: " + address + "/24.");
        foreach (var nic in NetworkInterface.GetAllNetworkInterfaces()) {
            if (nic.OperationalStatus != OperationalStatus.Up) continue;
            foreach (var u in nic.GetIPProperties().UnicastAddresses) {
                if (!u.Address.ToString().StartsWith("192.168.1.", StringComparison.Ordinal)) continue;
                sameSubnet++;
                Print(nic.Name + " | " + u.Address + " | " + u.IPv4Mask);
                if (nic.NetworkInterfaceType == NetworkInterfaceType.Ethernet &&
                    u.Address.ToString() == address && u.IPv4Mask != null && u.IPv4Mask.ToString() == "255.255.255.0")
                    eligible++;
            }
        }
        bool taken = false;
        foreach (var ep in IPGlobalProperties.GetIPGlobalProperties().GetActiveUdpListeners())
            if (ep.Port == 69 && (ep.Address.Equals(IPAddress.Any) || ep.Address.Equals(IPAddress.IPv6Any) ||
                ep.Address.ToString() == address)) taken = true;
        if (eligible != 1) Print("Nie wykryto jednego aktywnego Ethernet 192.168.1.88/24. Sprawdz kabel i adres karty.");
        if (sameSubnet > 1) Print("Kilka adresow w 192.168.1.0/24. Sprawdz trasy i odlacz zbedne interfejsy.");
        if (taken) Print("UDP 69 zajety. Jesli dziala Tftpd64, nie uruchamiaj drugiego serwera ani monitora.");
        if (eligible == 1 && sameSubnet == 1 && !taken)
            Print("Adres Ethernet pasuje, port UDP 69 wolny w chwili testu. To nie potwierdza zgodnosci bootloadera.");
        Print("Nie zmieniono ustawien karty ani zapory. Tftpd64: tylko TFTP Server, w Settings > TFTP ogranicz nasluch do 192.168.1.88. Lista Server interfaces nie ogranicza nasluchu. Sprawdz nazwe w logu RRQ.");
    }

    async void PrepareStock(bool online) {
        if (exporting || active != null || listener != null) {
            Print("Zatrzymaj poprzednia sesje i poczekaj na zakonczenie przygotowania.");
            return;
        }
        if (layout.Text != "Stock") { Print("Wymagany potwierdzony fabryczny uklad P5. Przy nieznanym lub zmienionym ukladzie wstrzymaj recovery."); return; }
        string source = null;
        if (!online) {
            using (var d = new OpenFileDialog { Filter = "Cudy P5 R21 2.4.27|*.zip;*.bin|Wszystkie pliki|*.*" }) {
                if (d.ShowDialog(this) != DialogResult.OK) return;
                source = d.FileName;
            }
        }
        string parent;
        using (var d = new FolderBrowserDialog { Description = "Wybierz folder nadrzedny. Nowy katalog TFTP bedzie zawieral tylko recovery.bin." }) {
            if (d.ShowDialog(this) != DialogResult.OK) return;
            parent = d.SelectedPath;
        }
        string prompt = (online ? "Pobrac ZIP z www.cudy.com" : "Uzyc lokalnego pliku") +
            " i przygotowac kopie fabrycznego R21 2.4.27 dla P5 EU V1.0?\r\n\r\n" +
            "Potwierdz model z etykiety, fabryczny bootloader i fabryczny uklad NAND. " +
            "Recovery moze nadpisac firmware i ustawienia. To nie jest rozruch w RAM. Do samego AP uzyj planu AP.";
        if (MessageBox.Show(this, prompt, "Tylko przygotowanie pliku", MessageBoxButtons.YesNo,
            MessageBoxIcon.Warning, MessageBoxDefaultButton.Button2) != DialogResult.Yes) return;
        exporting = true;
        layout.Enabled = false;
        lastFolder = null;
        offlineZip = null;
        try {
            Print(online ? "Pobieranie ZIP Cudy i kontrola SHA-256..." : "Kontrola lokalnej paczki Cudy...");
            string path = await Task.Run(() => StockRecovery.Export(
                online ? StockRecovery.Download() : StockRecovery.Local(source), parent));
            if (IsDisposed) return;
            lastFolder = Path.GetDirectoryName(path);
            Print("Zapisano kopie R21 2.4.27. Niczego nie wyslano do routera.\r\n" + path +
                "\r\n" + StockRecovery.BinSize + " B | SHA-256 " + StockRecovery.BinHash +
                "\r\nSprawdzono zgodnosc z probka. Podpis ocenia urzadzenie. Przy Invalid signature przerwij.\r\n" +
                "Uzyj Start i test Tftpd lub recznie ustaw Current Directory przez Kopiuj folder TFTP.");
        } catch (Exception e) {
            if (!IsDisposed) Print("Brak nowego pliku recovery. " + e.Message +
                (online ? "\r\nJesli pobieranie nie dziala, wybierz oryginalny ZIP z dysku." : ""));
        } finally {
            exporting = false;
            if (!IsDisposed) layout.Enabled = true;
        }
    }

    void CopyTftpFolder() {
        if (lastFolder == null || !File.Exists(Path.Combine(lastFolder, "recovery.bin"))) {
            Print("Najpierw przygotuj plik R21."); return;
        }
        Clipboard.SetText(lastFolder);
        Print("Skopiowano sciezke katalogu do schowka. Przed uzyciem sprawdz zawartosc folderu i SHA-256.");
    }
}
