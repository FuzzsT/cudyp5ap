using System;
using System.IO;
using System.Security.Cryptography;

class P5Kit {
    const string RamHash = "42fde89785f27d8018603858ac2f44eebb71082304d5033a9959f25fb8b133bc";
    static string Hash(string path) {
        using (var f = File.OpenRead(path))
        using (var h = SHA256.Create())
            return BitConverter.ToString(h.ComputeHash(f)).Replace("-","").ToLowerInvariant();
    }
    static int Main(string[] args) {
        bool menu = args.Length == 0;
        try {
            string root = AppDomain.CurrentDomain.BaseDirectory;
            Console.WriteLine("Cudy P5 | TFTP | Przygotowanie plikow bez zapisu do routera");
            if (menu) {
                Console.WriteLine("1  Web Recovery RAM (UART + TFTP). Tylko kontrola pliku.");
                Console.WriteLine("2  Pobierz oryginal Cudy R21 2.4.27 dla zgodnego P5.");
                Console.WriteLine("0  Koniec. Mozesz tez przeciagnac ZIP lub BIN R21 na P5Kit.exe.");
                string choice = Console.ReadLine();
                if (choice == "0") return 0;
                if (choice != "1" && choice != "2") return 2;
                args = new [] {choice == "1" ? "--ram" : "--stock"};
            }
            if (args.Length != 1) throw new Exception("Wybierz jeden plik.");
            string path;
            if (args[0] == "--ram") {
                string folder = Path.Combine(root,"RAM-ONLY");
                path = Path.Combine(folder,"webrecovery.bin");
                if (Directory.GetFileSystemEntries(folder).Length != 1 || Hash(path) != RamHash)
                    throw new Exception("Nieprawidlowa zawartosc RAM-ONLY. Rozpakuj ponownie.");
                Console.WriteLine("ELF do RAM. UART wymagany. Nigdy nie zapisuj do NAND. CRC32 8baac9f6");
            } else {
                Console.WriteLine("Przywracanie OEM moze nadpisac OpenWrt. Program tylko przygotowuje plik.");
                var bytes = args[0] == "--stock" ? StockRecovery.Download() : StockRecovery.Local(args[0]);
                path = StockRecovery.Export(bytes,root);
            }
            Console.WriteLine("Tftpd64 > Current Directory: " + Path.GetDirectoryName(path));
            Console.WriteLine("Plik: " + Path.GetFileName(path));
            Console.WriteLine("SHA256: " + Hash(path));
            return 0;
        } catch (Exception ex) { Console.Error.WriteLine("STOP: " + ex.Message); return 1; }
        finally { if ((menu || (args.Length == 1 && !args[0].StartsWith("--"))) && !Console.IsInputRedirected) { Console.WriteLine("ENTER"); Console.ReadLine(); } }
    }
}
