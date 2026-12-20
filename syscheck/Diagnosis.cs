using System;
using System.IO;
using System.Collections.Generic;
using System.Text;
using System.Text.RegularExpressions;

internal static class Diagnosis {
    // Match only known messages. Never execute, upload or echo input lines.
    static readonly string[,] rules = {
        {"SSH-KEY","remote host identification has changed|host key verification failed","Sprawdz odcisk klucza routera przez zaufany kanal. Nie akceptuj nieznanego klucza."},
        {"SSH-AUTH","permission denied \\(|authentication failed|no supported authentication methods","Sprawdz uprawnienia konta root oraz metode logowania SSH."},
        {"SSH-PORT","connection refused","Polaczenie odrzucone. Sprawdz usluge SSH i port w panelu. Wpisz IP:port."},
        {"SSH-LAN","connection timed out|no route to host|network is unreachable|timeout ssh","Sprawdz kabel LAN, podsiec, IP routera i port SSH."},
        {"SSH-CLIENT","zainstaluj klienta openssh|ssh.exe.*not found","Zainstaluj klienta OpenSSH w funkcjach opcjonalnych Windows."},
        {"OEM","board:\\s*(r21|cudy,r21)\\b|wykryto r21","R21: przerwij. Ten BIN jest przeznaczony dla dzialajacego OpenWrt cudy,p5."},
        {"LAYOUT","board:\\s*cudy,p5-ubootmod|nand layout mismatch|expected one 36 mib|brak jednoznacznego slotu|profil niezgodny z bin","Sprawdz /proc/mtd. Wymagane dwa sloty po 36 MiB. Nie wymuszaj instalacji."},
        {"MODEL","not supported by this image|device .* not supported|nie potwierdzono cudy,p5|expected openwrt cudy,p5","Porownaj board_name z cudy,p5 oraz model i rewizje. Przerwij przy rozbieznosci."},
        {"SPACE","no space left on device|need 32 mib free|not enough space","Sprawdz df -k /tmp. P5Check wymaga 32 MiB wolnego miejsca w /tmp."},
        {"HASH","sha256(sum)?.*(mismatch|failed)|niezgodny rozmiar lub sha256|stop: sha256|bad data crc","Pobierz ponownie ten sam build do pustego katalogu i sprawdz SHA256."},
        {"SIGNATURE","invalid signatures?|signature check failed|signature verification failed|failed to verify signature","Weryfikacja podpisu nie powiodla sie. Sprawdz zrodlo obrazu i typ panelu. Nie wymuszaj zapisu."},
        {"METADATA","image metadata not found|missing metadata|metadata is missing","Wskaz wlasciwy sysupgrade.bin. Nie podawaj ZIP, UBI ani obrazu RAM."},
        {"TEST","no sysupgrade -t","Nie potwierdzono trybu testowego sysupgrade -T. Przerwij."},
        {"IMAGE","invalid image|image is invalid|file is invalid|image check failed|image rejected by installed openwrt","Obraz odrzucony. Sam komunikat nie wskazuje przyczyny. Sprawdz model, uklad NAND i pelny wynik testu."}
    };
    public static string Explain(string text) {
        var found=new Dictionary<string,string>();
        int line=0;
        using(var reader=new StringReader(text)) {
            string s;
            while((s=reader.ReadLine())!=null) {
                line++;
                s=s.ToLowerInvariant();
                for(int i=0;i<rules.GetLength(0);i++) {
                    string key=rules[i,0];
                    if(!found.ContainsKey(key) && Regex.IsMatch(s,rules[i,1],RegexOptions.CultureInvariant,TimeSpan.FromMilliseconds(300)))
                        found.Add(key,"["+key+"] wiersz "+line+" | "+rules[i,2]);
                }
            }
        }
        if(found.Count==0) return "[UNKNOWN] Brak rozpoznanej przyczyny. To nie potwierdza zgodnosci BIN.";
        return String.Join(Environment.NewLine,found.Values);
    }
    public static void Read(string path) {
        using(var f=File.OpenRead(path)) {
            if(f.Length>2097152) throw new Exception("Maksymalny rozmiar logu to 2 MiB.");
            using(var r=new StreamReader(f,Encoding.UTF8,true)) {
                Console.WriteLine("Analiza lokalna TXT/LOG. Wskazowki na podstawie komunikatow:");
                Console.WriteLine(Explain(r.ReadToEnd()));
            }
        }
    }
}
