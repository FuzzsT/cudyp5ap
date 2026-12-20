using System;
using System.IO;
using System.IO.Compression;
using System.Net;
using System.Security.Cryptography;
using System.Threading;

// Only a byte-for-byte copy of the documented Cudy R21 release may leave this module.
// No unpacked path, bootloader command or network listener is derived from the image.
internal static class StockRecovery {
    internal const int ZipSize = 20266575, BinSize = 22807419;
    internal const string ZipHash = "785b2d6029e386fc67c8d523edd361003199be0d4beac76bce3abee63dbd5b6e";
    internal const string BinHash = "4d5d440dbc1a8b86922422eede3cddf349ea11b52806e71cc2112a282f131b62";
    internal const string Vendor = "https://www.cudy.com/en-eu/pages/download-center/p5-1-0";
    internal const string Url = "https://www.cudy.com/cdn/shop/files/P5-R21-2.4.27-20260303-183038-sysupgrade.zip?v=8393908796286737834";

    static string Digest(Stream input) {
        using (var sha = SHA256.Create())
            return BitConverter.ToString(sha.ComputeHash(input)).Replace("-", "").ToLowerInvariant();
    }
    static void Check(byte[] bytes, int size, string expected) {
        using (var input = new MemoryStream(bytes, false)) {
            if (bytes.Length != size || Digest(input) != expected)
                throw new InvalidDataException("Niezgodny rozmiar lub SHA-256. Wymagany oryginalny P5 R21 2.4.27.");
        }
    }
    internal static byte[] ReadExact(Stream input, int size) {
        byte[] bytes = new byte[size];
        int offset = 0;
        while (offset < size) {
            int n = input.Read(bytes, offset, size - offset);
            if (n == 0) throw new InvalidDataException("Przedwczesny koniec danych.");
            offset += n;
        }
        if (input.ReadByte() != -1) throw new InvalidDataException("Nadmiarowe dane w pliku.");
        return bytes;
    }
    static byte[] Unpack(byte[] zip) {
        Check(zip, ZipSize, ZipHash);
        using (var input = new MemoryStream(zip, false))
        using (var archive = new ZipArchive(input, ZipArchiveMode.Read)) {
            ZipArchiveEntry candidate = null;
            foreach (var e in archive.Entries) {
                if (e.Length != BinSize || e.Name.Length == 0) continue;
                if (candidate != null) throw new InvalidDataException("Niejednoznaczna zawartosc ZIP.");
                candidate = e;
            }
            if (candidate == null) throw new InvalidDataException("Brak obrazu R21 w ZIP.");
            using (var stream = candidate.Open()) {
                var image = ReadExact(stream, BinSize);
                Check(image, BinSize, BinHash);
                return image;
            }
        }
    }
    internal static byte[] Local(string path) {
        using (var file = File.OpenRead(path)) {
            if (file.Length == ZipSize) return Unpack(ReadExact(file, ZipSize));
            if (file.Length != BinSize) throw new InvalidDataException("Wybierz oryginalny ZIP lub BIN P5 R21 2.4.27. Odrzucono rozmiar pliku.");
            var image = ReadExact(file, BinSize);
            Check(image, BinSize, BinHash);
            return image;
        }
    }
    internal static bool ValidHost(Uri uri) {
        return uri.IsAbsoluteUri && uri.Scheme == "https" && uri.IsDefaultPort && uri.UserInfo.Length == 0 &&
            (uri.Host == "www.cudy.com" || uri.Host == "cudy.com" || uri.Host == "cdn.shopify.com");
    }
    internal static byte[] Download(CancellationToken token = default(CancellationToken)) {
        return Unpack(Fetch(Url, ZipSize, ValidHost, token));
    }
    internal static byte[] Fetch(string source, int size, Func<Uri,bool> allowed, CancellationToken token) {
        // Older .NET Framework executables may still default to TLS 1.0.
        ServicePointManager.SecurityProtocol = SecurityProtocolType.Tls12;
        var uri = new Uri(source);
        for (int hop = 0; hop < 4; hop++) {
            token.ThrowIfCancellationRequested();
            if (!allowed(uri)) throw new InvalidDataException("Nieoczekiwany adres pobierania. Użyj zweryfikowanej paczki z dysku.");
            var request = (HttpWebRequest)WebRequest.Create(uri);
            request.AllowAutoRedirect = false;
            request.Timeout = 20000;
            request.ReadWriteTimeout = 20000;
            request.UserAgent = "CudyP5-AIO/1.10.0";
            using (token.Register(request.Abort))
            using (var response = (HttpWebResponse)request.GetResponse()) {
                int status = (int)response.StatusCode;
                if (status == 301 || status == 302 || status == 303 || status == 307 || status == 308) {
                    var redirect = response.Headers["Location"];
                    if (String.IsNullOrEmpty(redirect)) break;
                    uri = new Uri(uri, redirect);
                    continue;
                }
                if (status != 200 || (response.ContentLength >= 0 && response.ContentLength != size))
                    throw new InvalidDataException("Nieoczekiwany rozmiar lub status odpowiedzi serwera.");
                using (var body = response.GetResponseStream()) return ReadExact(body, size);
            }
        }
        throw new InvalidDataException("Nie można pobrać ZIP. Wybierz lokalną paczkę.");
    }
    internal static string Export(byte[] image, string parent) {
        Check(image, BinSize, BinHash);
        if (!Directory.Exists(parent)) throw new DirectoryNotFoundException("Wybierz istniejacy folder.");
        string id = Guid.NewGuid().ToString("N");
        string folder = Path.Combine(parent, "P5-R21-TFTP-" + id.Substring(0, 10));
        string pending = Path.Combine(parent, ".p5-" + id);
        // Keep the staging area outside the served directory. Never replace an old recovery.bin.
        Directory.CreateDirectory(pending);
        string tmp = Path.Combine(pending, "recovery.bin");
        try {
            using (var target = new FileStream(tmp, FileMode.CreateNew, FileAccess.ReadWrite, FileShare.None)) {
                target.Write(image, 0, image.Length);
                target.Flush(true);
                target.Position = 0;
                if (target.Length != BinSize || Digest(target) != BinHash)
                    throw new IOException("Blad weryfikacji po zapisie.");
            }
            Directory.Move(pending, folder);
            return Path.Combine(folder, "recovery.bin");
        } catch {
            try { File.Delete(tmp); Directory.Delete(pending); } catch (IOException) {} catch (UnauthorizedAccessException) {}
            throw;
        }
    }
}
