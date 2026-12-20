using System;
using System.IO;
using System.Text;
using System.Windows.Forms;
using System.Threading.Tasks;

// Offline summary of Tftpd 4.74 text messages and vendor console diagnostics.
// Keep only counts and flags. No verbatim lines, file paths or device IDs in the report.
internal sealed class RecoveryLog {
    internal const int Limit = 2 * 1024 * 1024;
    internal int Requests, OtherNames, LocalPeers, OtherPeers, CompleteSizes, WrongSizes;
    internal bool SignatureError, FileError, AckError, BadImage, FormatError;

    internal static RecoveryLog ReadFile(string path) {
        using (var stream = new FileStream(path,FileMode.Open,FileAccess.Read,FileShare.ReadWrite)) {
            long length = stream.Length;
            if (length > Limit) throw new InvalidDataException("Wybierz fragment logu do 2 MiB.");
            using (var reader = new BinaryReader(stream)) {
                byte[] snapshot = reader.ReadBytes((int)length);
                using (var text = new StreamReader(new MemoryStream(snapshot),Encoding.UTF8,true))
                    return Parse(text.ReadToEnd());
            }
        }
    }

    internal static RecoveryLog Parse(string body) {
        if (body.Length > Limit || body.IndexOf('\0') >= 0)
            throw new InvalidDataException("Wybierz tekstowy log Tftpd lub UART do 2 MiB.");
        var result = new RecoveryLog();
        using (var input = new StringReader(body)) {
            string row;
            while ((row = input.ReadLine()) != null) {
                if (row.Length > 16384) throw new InvalidDataException("Zbyt długa linia. Zapisz log jako zwykły tekst.");
                result.Observe(row.ToLowerInvariant());
            }
        }
        return result;
    }

    void Observe(string row) {
        if (row.Contains("invalid signature") || row.Contains("bad signature") ||
            row.Contains("signature verification failed") || row.Contains("signature check failed") ||
            row.Contains("signature invalid")) SignatureError = true;
        if (row.Contains("file is invalid") || row.Contains("invalid firmware") ||
            row.Contains("invalid image") || row.Contains("wrong image format") ||
            row.Contains("nand layout mismatch")) BadImage = true;
        if (row.Contains("max retries") || row.Contains("not acked") ||
            row.Contains("timeout waiting for ack") || row.Contains("timeout while waiting for ack"))
            AckError = true;
        if (row.Contains("error eaccess") || row.Contains("file not found") ||
            row.Contains("error 2 in system call") || row.Contains("access violation")) FileError = true;

        const string from = "connection received from ";
        int at = row.IndexOf(from,StringComparison.Ordinal);
        if (at >= 0) {
            string peer = row.Substring(at+from.Length).TrimStart().Split(' ')[0];
            if (peer == Jounin.Lan || peer == "127.0.0.1" || peer == "::1") LocalPeers++;
            else OtherPeers++;
        }
        if (row.Contains("read request for file <")) {
            if (row.Contains("read request for file <recovery.bin>")) Requests++;
            else OtherNames++;
        }
        const string sent = "<recovery.bin>: sent ";
        at = row.IndexOf(sent,StringComparison.Ordinal);
        if (at < 0) return;
        int comma = row.IndexOf(',',at + sent.Length);
        int end = row.IndexOf(" bytes in ",at + sent.Length,StringComparison.Ordinal);
        long bytes;
        if (comma < 0 || end <= comma || !Int64.TryParse(row.Substring(comma+1,end-comma-1).Trim(),
              System.Globalization.NumberStyles.None,System.Globalization.CultureInfo.InvariantCulture,out bytes)) {
            FormatError = true;
        } else if (bytes == StockRecovery.BinSize) CompleteSizes++;
        else WrongSizes++;
    }

    internal string Summary() {
        var b = new StringBuilder("LOG RECOVERY | podsumowanie lokalne\r\n");
        if (SignatureError) b.AppendLine("STOP | Urządzenie zgłosiło błąd podpisu. Przerwij próby. Sprawdź model, rewizję i oryginalną wersję u producenta.");
        if (BadImage) b.AppendLine("STOP | Nieprawidłowy obraz lub układ pamięci. Sprawdź dokładny komunikat urządzenia.");
        if (WrongSizes > 0) b.AppendLine("STOP | Wykryto inną liczbę bajtów niż 22 807 419 dla R21 2.4.27. Sprawdź wybrany plik i pełny przebieg transferu.");
        if (OtherNames > 0) b.AppendLine("Wykryto też żądania innych nazw. Sprawdź nazwę żądaną przez właściwe urządzenie.");
        if (AckError) b.AppendLine("Brak potwierdzenia bloku lub ponowienia. Sprawdź kabel, zasilanie i regułę zapory dla serwera.");
        if (FileError) b.AppendLine("Problem z dostępem do pliku. Sprawdź Current Directory i nazwę recovery.bin.");
        if (LocalPeers > 0) b.AppendLine("Widoczne połączenie z adresu testowego PC. Lokalny test nie potwierdza połączenia P5.");
        if (OtherPeers > 0) b.AppendLine("Są połączenia z innych adresów. Sam adres nie identyfikuje modelu routera.");
        if (FormatError) b.AppendLine("Nie udało się odczytać co najmniej jednego wpisu podsumowania transferu.");
        b.AppendLine("Żądania recovery.bin — " + Requests + ". Wysyłki o rozmiarze R21 — " + CompleteSizes + ".");
        if (CompleteSizes > 0) b.AppendLine("Zgodny rozmiar nie potwierdza treści, podpisu ani uruchomienia systemu.");
        else b.AppendLine("Brak pełnego wpisu o wysłaniu R21. Sprawdź log Tftpd dla tej próby.");
        b.Append("Wpisy z różnych prób są zliczane razem. Do diagnozy wybierz jedną sesję.");
        return b.ToString();
    }
}

partial class Dashboard {
    bool readingLog;
    async void ReadRecoveryLog() {
        if (readingLog) return;
        string path;
        using (var dialog = new OpenFileDialog { Filter="Dziennik Tftpd lub UART|*.log;*.txt|Wszystkie pliki|*.*" }) {
            if (dialog.ShowDialog(this) != DialogResult.OK) return;
            path = dialog.FileName;
        }
        readingLog = true;
        try {
            var result = await Task.Run(() => RecoveryLog.ReadFile(path));
            if (!IsDisposed) Print(result.Summary());
        } catch (Exception e) {
            if (!IsDisposed) Print(e is InvalidDataException ? e.Message : "Nie można odczytać pliku logu.");
        } finally { readingLog = false; }
    }
}
