using System;
using System.IO;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using System.Windows.Forms;

// Build an offline folder on the user's PC. No vendor images or servers are bundled in CI artifacts.
internal sealed class OfflineKit {
    internal const string Name64 = "tftpd64_portable_v4.74.zip";
    internal const string Name32 = "tftpd32_portable_v4.74.zip";
    const string Release = "https://github.com/PJO2/tftpd64/releases/download/v4.74/";
    internal readonly string Root, Served, Portable;
    OfflineKit(string root) {
        Root = root;
        Served = Path.Combine(root,"TFTP");
        Portable = Path.Combine(root,Environment.Is64BitOperatingSystem ? Name64 : Name32);
    }

    internal static bool Allowed(Uri uri) {
        return uri.IsAbsoluteUri && uri.Scheme == "https" && uri.IsDefaultPort && uri.UserInfo.Length == 0 &&
            (uri.Host == "release-assets.githubusercontent.com" || uri.Host == "objects.githubusercontent.com" ||
             (uri.Host == "github.com" && (uri.AbsoluteUri == Release + Name64 || uri.AbsoluteUri == Release + Name32)));
    }
    static void CheckPath(string path) {
        if (path.StartsWith(@"\\",StringComparison.Ordinal) || path.Length > 172)
            throw new IOException("Wybierz krótki folder lokalny, np. C:\\P5.");
        DirectoryInfo node = new DirectoryInfo(path);
        for (; node != null; node = node.Parent)
            if (!node.Exists || (node.Attributes & FileAttributes.ReparsePoint) != 0)
                throw new IOException("Użyj zwykłego katalogu na lokalnym dysku, bez dowiązań i przekierowań.");
    }
    static void CheckSize(string path,int size) {
        var file = new FileInfo(path);
        if (!file.Exists || (file.Attributes & FileAttributes.ReparsePoint) != 0 || file.Length != size)
            throw new InvalidDataException("Brak, dowiązanie lub błędny rozmiar pliku " + file.Name + ".");
    }
    static void VerifyZip(string root,string name,int size,string expected) {
        string path = Path.Combine(root,name);
        CheckSize(path,size);
        using (var file = File.OpenRead(path)) {
            if (Jounin.Hash(StockRecovery.ReadExact(file,size)) != expected)
                throw new InvalidDataException("Błąd SHA-256 w " + name + ". Pobierz świeży pakiet.");
        }
    }
    internal static OfflineKit Open(string path) {
        var kit = new OfflineKit(Path.GetFullPath(path));
        CheckPath(kit.Served);
        if (Directory.GetFileSystemEntries(kit.Served).Length != 1)
            throw new InvalidDataException("W katalogu TFTP może znajdować się wyłącznie recovery.bin.");
        string bin = Path.Combine(kit.Served,"recovery.bin");
        CheckSize(bin,StockRecovery.BinSize);
        StockRecovery.Local(bin);
        VerifyZip(kit.Root,Name64,Jounin.Size64,Jounin.Zip64);
        VerifyZip(kit.Root,Name32,Jounin.Size32,Jounin.Zip32);
        return kit;
    }
    static void WriteZip(string root,string name,int size,string expected,CancellationToken cancel) {
        var data = StockRecovery.Fetch(Release+name,size,Allowed,cancel);
        if (Jounin.Hash(data) != expected) throw new InvalidDataException("Odrzucono zmienioną paczkę " + name);
        cancel.ThrowIfCancellationRequested();
        File.WriteAllBytes(Path.Combine(root,name),data);
    }
    internal static OfflineKit Create(string parent, CancellationToken cancel, IProgress<string> progress) {
        parent=Path.GetFullPath(parent);
        CheckPath(parent);
        string id=Guid.NewGuid().ToString("N");
        string pending=Path.Combine(parent,".p5-pending-"+id);
        string ready=Path.Combine(parent,"P5-Offline-"+id.Substring(0,10));
        if (pending.Length + 5 > 172) throw new IOException("Wybierz krótszą ścieżkę, np. C:\\P5.");
        cancel.ThrowIfCancellationRequested();
        Directory.CreateDirectory(pending);
        try {
            if (progress != null) progress.Report("1/4  Pobieranie i sprawdzanie Cudy R21 2.4.27…");
            byte[] image = StockRecovery.Download(cancel);
            cancel.ThrowIfCancellationRequested();
            string output = StockRecovery.Export(image,pending);
            Directory.Move(Path.GetDirectoryName(output),Path.Combine(pending,"TFTP"));
            if (progress != null) progress.Report("2/4  Tftpd64 4.74 z wydania PJO2…");
            WriteZip(pending,Name64,Jounin.Size64,Jounin.Zip64,cancel);
            if (progress != null) progress.Report("3/4  Tftpd32 4.74 z wydania PJO2…");
            WriteZip(pending,Name32,Jounin.Size32,Jounin.Zip32,cancel);
            if (progress != null) progress.Report("4/4  Odczyt wszystkich plików z dysku i porównanie SHA-256…");
            File.WriteAllText(Path.Combine(pending,"SHA256SUMS"),
                StockRecovery.BinHash+"  TFTP/recovery.bin\r\n"+Jounin.Zip64+"  "+Name64+"\r\n"+Jounin.Zip32+"  "+Name32+"\r\n",Encoding.ASCII);
            File.WriteAllText(Path.Combine(pending,"INSTRUKCJA-PL.txt"),
                "Cudy P5 EU V1.0, fabryczny R21 2.4.27. Ten obraz przywraca system i może nadpisać dane.\r\n" +
                "Do uruchomienia AP na działającym P5 użyj planu AP w aplikacji. Recovery jest zbędne.\r\n\r\n" +
                "Do przywracania używaj tylko potwierdzonego fabrycznego układu i bootloadera. Zrób kopię konfiguracji.\r\n" +
                "W aplikacji AIO wybierz TFTP > Stock > Wczytaj pakiet offline. Wskaż katalog P5-Offline z tym plikiem.\r\n" +
                "Na odizolowanym LAN sprawdź ustawienia karty i wybierz Start i test Tftpd. Pierwsze żądanie pochodzi z PC.\r\n" +
                "Przy ręcznej obsłudze udostępniaj tylko podkatalog TFTP w trybie odczytu. Wyłącz DHCP serwera Tftpd.\r\n" +
                "Nie rozpoczynaj recovery przy rozbieżności lub błędzie podpisu. Po zakończeniu zamknij Tftpd.\r\n" +
                "Oryginały: " + StockRecovery.Vendor + " oraz " + Jounin.Releases + "\r\n", Encoding.UTF8);
            Open(pending);
            cancel.ThrowIfCancellationRequested();
            Directory.Move(pending,ready);
            return new OfflineKit(ready);
        } catch {
            // Remove only this operation's private staging directory. Never touch a prior export.
            try { Directory.Delete(pending,true); } catch (IOException) {} catch (UnauthorizedAccessException) {}
            throw;
        }
    }
}

partial class Dashboard {
    string offlineZip;
    CancellationTokenSource offlineCancel;

    void CancelOffline() {
        if (offlineCancel != null) offlineCancel.Cancel();
        else Print("Nie trwa przygotowanie pakietu offline.");
    }
    async void Offline(bool create) {
        if (exporting || active != null || listener != null) { Print("Zatrzymaj poprzednią sesję."); return; }
        if (layout.Text != "Stock") { Print("Pakiet offline dotyczy tylko potwierdzonego układu Stock P5 EU V1.0."); return; }
        string folder;
        using (var d = new FolderBrowserDialog {
            Description=create ? "Wybierz folder nadrzędny dla nowego pakietu offline." :
            "Wskaż folder P5-Offline zawierający dwa archiwa ZIP i podkatalog TFTP." }) {
            if (d.ShowDialog(this) != DialogResult.OK) return;
            folder=d.SelectedPath;
        }
        if (MessageBox.Show(this,(create ? "Pobrać fabryczny R21 2.4.27 z Cudy i dwie paczki portable Tftpd 4.74 z GitHuba?" :
            "Sprawdzić zapisany pakiet i wybrać go do użycia w tej sesji?") +
            "\r\nPotwierdź P5 EU V1.0 i fabryczny bootloader. Nie zostanie uruchomiony serwer ani zapis na routerze.",
            "Pakiet offline",MessageBoxButtons.YesNo,MessageBoxIcon.Question,MessageBoxDefaultButton.Button2) != DialogResult.Yes) return;
        exporting=true;
        layout.Enabled=false;
        lastFolder=null;
        offlineZip=null;
        var source = new CancellationTokenSource();
        if (create) { offlineCancel=source; source.CancelAfter(180000); }
        var progress = new Progress<string>(message=>{ if (!IsDisposed) Print(message); });
        try {
            var kit = await Task.Run(()=>create ? OfflineKit.Create(folder,source.Token,progress) : OfflineKit.Open(folder));
            lastFolder=kit.Served;
            offlineZip=kit.Portable;
            if (!IsDisposed) Print("Pakiet sprawdzony.\r\n" + kit.Root + "\r\nTFTP → " + lastFolder +
                "\r\nWybrano " + Path.GetFileName(offlineZip) +
                ".\r\nTeraz możesz odłączyć Internet. Przed recovery sprawdź sieć i uruchom „Start i test Tftpd”.");
        } catch (Exception e) {
            if (!IsDisposed) Print(source.IsCancellationRequested ? "Anulowano lub upłynął limit 3 minut." :
                "Pakiet nie jest gotowy. " + e.Message + " Możesz też wybrać osobne oryginalne pliki z dysku.");
        } finally {
            exporting=false; offlineCancel=null; source.Dispose();
            if (!IsDisposed) layout.Enabled=true;
        }
    }
}
