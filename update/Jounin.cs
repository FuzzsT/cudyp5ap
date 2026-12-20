using System;
using System.IO;
using System.IO.Compression;
using System.Diagnostics;
using System.Text;
using System.Net;
using System.Net.NetworkInformation;
using System.Net.Sockets;
using System.Security.Cryptography;
using System.Threading;
using System.Threading.Tasks;
using System.Windows.Forms;

// PJO2/tftpd64 v4.74 portable. The server is a separate, visible application.
// Keep its executable and INI outside the directory exposed through TFTP.
internal static class Jounin {
    internal const string Lan = "192.168.1.88";
    internal const string Releases = "https://github.com/PJO2/tftpd64/releases/tag/v4.74";
    internal const string Zip64 = "3ad38a71c0d7d42915429f8f02945e27bcf88161ad1028980d1364af8f76bf22";
    internal const string Zip32 = "3e14c3830af443339bd0d90de9272d2b55662ec53e8479d4b54cbfb94e05a51e";

    internal const int Size64 = 587589, Size32 = 564209;
    internal static string Hash(byte[] bytes) {
        using (var h = SHA256.Create())
            return BitConverter.ToString(h.ComputeHash(bytes)).Replace("-", "").ToLowerInvariant();
    }
    static byte[] PortableExe(string zipPath, out string name) {
        using (var file = File.OpenRead(zipPath)) {
            bool x64 = file.Length == Size64;
            if (!x64 && file.Length != Size32) throw new InvalidDataException("Wybierz oryginalny ZIP portable 4.74.");
            byte[] zip = StockRecovery.ReadExact(file,(int)file.Length);
            if (Hash(zip) != (x64 ? Zip64 : Zip32)) throw new InvalidDataException("Niezgodny SHA-256 ZIP Tftpd 4.74.");
            if (x64 && !Environment.Is64BitOperatingSystem) throw new InvalidDataException("Wybierz Tftpd32 dla 32-bitowego Windows.");
            name = x64 ? "tftpd64.exe" : "tftpd32.exe";
            using (var archive = new ZipArchive(new MemoryStream(zip,false), ZipArchiveMode.Read)) {
                foreach (var e in archive.Entries) {
                    if (!String.Equals(e.Name, name, StringComparison.OrdinalIgnoreCase) || e.Length < 1 || e.Length > 4194304) continue;
                    using (var input = e.Open()) return StockRecovery.ReadExact(input,(int)e.Length);
                }
            }
        }
        throw new InvalidDataException("Brak EXE w paczce portable.");
    }
    static void IsLocal(IPAddress address, int port) {
        if (address.Equals(IPAddress.Loopback) && port > 1024 && port <= 65535) return;
        if (address.ToString() == Lan && port == 69) {
            int matches = 0, subnet = 0;
            foreach (var card in NetworkInterface.GetAllNetworkInterfaces()) {
                if (card.OperationalStatus != OperationalStatus.Up) continue;
                foreach (var item in card.GetIPProperties().UnicastAddresses) {
                    if (item.Address.ToString().StartsWith("192.168.1.",StringComparison.Ordinal)) subnet++;
                    if (item.Address.Equals(address) && card.NetworkInterfaceType == NetworkInterfaceType.Ethernet &&
                        item.IPv4Mask != null && item.IPv4Mask.ToString() == "255.255.255.0") matches++;
                }
            }
            if (matches == 1 && subnet == 1) return;
        }
        throw new IOException("Sprawdz ustawienia Ethernet 192.168.1.88/24 i odlacz inne karty z tej podsieci.");
    }
    static bool Listening(IPAddress address, int port) {
        bool found = false;
        foreach (var ep in IPGlobalProperties.GetIPGlobalProperties().GetActiveUdpListeners()) {
            if (ep.Port != port) continue;
            if (!ep.Address.Equals(address) || found) throw new IOException("Konflikt lub zbyt szeroki nasluch UDP. Sprawdz uslugi TFTP.");
            found = true;
        }
        return found;
    }
    internal static string Profile(string folder, IPAddress address, int port) {
        IsLocal(address,port);
        return "[TFTPD32]\r\nBaseDirectory=" + folder + "\r\nLocalIP=" + address +
            "\r\nTftpPort=" + port + "\r\nServices=1\r\nSecurityLevel=3\r\nEnable IPv4=1\r\nEnable IPv6=0\r\n" +
            "Timeout=3\r\nMaxRetransmit=6\r\nNegociate=1\r\nWinSize=0\r\nDirText=0\r\nMD5=0\r\n" +
            "ShowProgressBar=1\r\nHide=0\r\nTftpLogFile=\r\n[DHCP]\r\nLease_NumLeases=0\r\n";
    }
    internal static Process Start(string zipPath, string served, IPAddress address, int port) {
        string folder = Path.GetFullPath(served);
        if (folder.StartsWith(@"\\") || folder.Length > 188 ||
            (File.GetAttributes(folder) & FileAttributes.ReparsePoint) != 0)
            throw new IOException("Uzyj krotkiej lokalnej sciezki, np. C:\\P5.");
        string ini = Profile(folder,address,port);
        var encoding = Encoding.GetEncoding(0,EncoderFallback.ExceptionFallback,DecoderFallback.ExceptionFallback);
        byte[] settings = encoding.GetBytes(ini);
        if (encoding.GetString(settings) != ini) throw new IOException("Wybierz katalog bez znakow specjalnych.");
        string bin = Path.Combine(folder,"recovery.bin");
        if (Directory.GetFileSystemEntries(folder).Length != 1 || (File.GetAttributes(bin) & FileAttributes.ReparsePoint) != 0)
            throw new IOException("Katalog musi zawierac tylko lokalny recovery.bin.");
        StockRecovery.Local(bin);
        if (new FileInfo(bin).Length != StockRecovery.BinSize) throw new InvalidDataException("Wymagany wypakowany BIN.");
        string name;
        byte[] bytes = PortableExe(zipPath,out name);
        if (Listening(address,port)) throw new IOException("Port UDP jest zajety. Zamknij poprzedni serwer lub monitor.");
        string work = Path.Combine(Path.GetDirectoryName(folder),"P5-Jounin-" + Guid.NewGuid().ToString("N"));
        if (work.Length > 220) throw new IOException("Skroc sciezke do folderu P5.");
        Directory.CreateDirectory(work);
        string file = Path.Combine(work,name), config = Path.Combine(work,"Tftpd32.ini");
        using (var output = new FileStream(config,FileMode.CreateNew,FileAccess.Write,FileShare.None))
            output.Write(settings,0,settings.Length);
        using (var output = new FileStream(file,FileMode.CreateNew,FileAccess.Write,FileShare.None))
            output.Write(bytes,0,bytes.Length);
        var start = new ProcessStartInfo(file) { WorkingDirectory=work, UseShellExecute=false };
        start.EnvironmentVariables["TFTP_INI"] = config;
        start.EnvironmentVariables["TFTP_DIR"] = folder;
        using (var locked = File.OpenRead(file)) {
            if (Hash(StockRecovery.ReadExact(locked,bytes.Length)) != Hash(bytes))
                throw new IOException("Blad zapisu programu Tftpd.");
            return Process.Start(start);
        }
    }

    // Only read the generated stock file back from this PC. Never contact the router.
    internal static void Verify(IPAddress address, int port) {
        IsLocal(address,port);
        var clock = Stopwatch.StartNew();
        while (!Listening(address,port)) {
            if (clock.ElapsedMilliseconds > 12000) throw new IOException("Brak nasluchu Tftpd. Sprawdz okno programu.");
            Thread.Sleep(150);
        }
        using (var client = new UdpClient(new IPEndPoint(address,0))) {
            client.Client.ReceiveTimeout = 4000;
            byte[] rrq = Encoding.ASCII.GetBytes("\0\u0001recovery.bin\0octet\0");
            client.Send(rrq,rrq.Length,new IPEndPoint(address,port));
            IPEndPoint peer = null;
            byte[] image = new byte[StockRecovery.BinSize], ack = {0,4,0,0};
            int offset = 0, expected = 1;
            for (;;) {
                if (clock.ElapsedMilliseconds > 75000) throw new IOException("Limit czasu lokalnego testu TFTP.");
                IPEndPoint from = null;
                byte[] p = client.Receive(ref from);
                if (!from.Address.Equals(address) || (peer != null && !from.Equals(peer))) continue;
                if (p.Length < 4 || p.Length > 516 || p[0] != 0 || p[1] != 3)
                    throw new IOException("Tftpd nie zwrocil danych recovery.bin. Sprawdz katalog i log.");
                if (peer == null) peer = from;
                int id = p[2]*256+p[3];
                if (id == expected - 1 && expected > 1) { client.Send(ack,4,peer); continue; }
                if (id != expected || offset + p.Length - 4 > image.Length) throw new IOException("Niezgodny blok TFTP.");
                Buffer.BlockCopy(p,4,image,offset,p.Length-4);
                offset += p.Length-4;
                ack[2]=p[2]; ack[3]=p[3]; client.Send(ack,4,peer);
                expected++;
                if (p.Length < 516) break;
            }
            if (offset != image.Length || Hash(image) != StockRecovery.BinHash)
                throw new IOException("Niezgodny rozmiar lub SHA-256 po odczycie przez TFTP.");
        }
    }
}

partial class Dashboard {
    async void StartPortable() {
        if (TemporaryInUse()) return;
        if (active != null || listener != null || exporting) { Print("Zatrzymaj poprzednia sesje."); return; }
        if (lastFolder == null || layout.Text != "Stock") { Print("Najpierw przygotuj recovery.bin R21 w tej sesji dla potwierdzonego Stock."); return; }
        string zip = offlineZip;
        if (zip == null)
        using (var pick = new OpenFileDialog { Filter="Tftpd64 lub Tftpd32 portable v4.74|*.zip" }) {
            if (pick.ShowDialog(this) != DialogResult.OK) return;
            zip = pick.FileName;
        }
        if (MessageBox.Show(this,"Uruchomić Tftpd 4.74 po sprawdzeniu SHA-256?\r\n" + Path.GetFileName(zip) + "\r\n" +
            "Wymagany izolowany Ethernet i P5 poza trybem recovery. Program udostepni R21 tylko do odczytu na 192.168.1.88:69 i wykona test na tym PC. " +
            "Serwer pozostanie otwarty w osobnym oknie. Zamknij go po zakonczeniu pracy.",
            "Start serwera TFTP",MessageBoxButtons.YesNo,MessageBoxIcon.Warning,MessageBoxDefaultButton.Button2) != DialogResult.Yes) return;
        exporting=true;
        layout.Enabled=false;
        try {
            var address = IPAddress.Parse(Jounin.Lan);
            Print("Trwa lokalny test. Nie wlaczaj recovery. W logu pojawi sie RRQ z komputera 192.168.1.88.");
            await Task.Run(delegate {
                using (var process = Jounin.Start(zip,lastFolder,address,69)) Jounin.Verify(address,69);
            });
            Print("OK | Odczyt TFTP z tego PC: 22 807 419 B, SHA-256 zgodny z R21. Test nie potwierdza podpisu ani polaczenia z routerem. " +
                "Serwer dziala osobno. Po zakonczeniu zamknij okno Tftpd.");
        } catch (Exception e) {
            if (!IsDisposed) Print("Przerwij przed recovery. " + e.Message + " Zamknij okno Tftpd, jesli sie otworzylo.");
        } finally { exporting=false; if (!IsDisposed) layout.Enabled=true; }
    }
}
