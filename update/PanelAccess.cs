using System;
using System.Collections.Generic;
using System.IO;
using System.Net;
using System.Threading.Tasks;
using System.Windows.Forms;

// A user-initiated check of one panel address. Do not send credentials, use a proxy,
// follow redirects, or try other hosts if the selected address is unreachable.
internal static class PanelAccess {
    internal static string SelectLocal(string panel, IList<ClientAddress> clients, ApPlan plan) {
        uint target = ApPlan.Number(panel, "Adres panelu", false);
        string selected = null;
        foreach (var row in clients) {
            if (row.IP == panel) throw new InvalidOperationException("Ten adres jest ustawiony na komputerze. Usuń konflikt IP przed podłączeniem P5.");
            if (!Checks.Private(row.IP) || row.Mask == "-") continue;
            uint mask = ApPlan.Number(row.Mask,"Maska",true);
            uint span = ~mask;
            if (mask == 0 || span < 3 || (span & (span + 1)) != 0) continue;
            uint local = ApPlan.Number(row.IP,"Karta",false);
            if ((local & mask) != (target & mask)) continue;
            if ((target & span) == 0 || (target & span) == span)
                throw new InvalidOperationException("Podany adres jest adresem sieci albo rozgłoszeniowym dla tej karty.");
            if (selected != null)
                throw new InvalidOperationException("Co najmniej dwa adresy komputera prowadzą do tej sieci. Pozostaw tylko kartę połączoną z P5.");
            selected = row.IP;
        }
        if (selected != null) return selected;
        string message = "Brak aktywnego adresu Ethernet lub Wi-Fi w podsieci panelu " + panel + ". ";
        if (plan != null && panel == plan.AP) {
            message += "Odłącz P5 od głównego routera i połącz komputer bezpośrednio z LAN P5. Zapisz ustawienia karty. " +
                "Na czas pracy na tym osobnym kablu możesz użyć poprzedniego IP komputera " + plan.PC +
                " z maską " + plan.Mask + ", o ile jest wolne. Pozostaw bramę i DNS puste. " +
                "Przed ponownym podłączeniem sieci przywróć ustawienia karty.";
        } else message += "Sprawdź połączenie z LAN P5, aktualny adres i maskę. Po zmianie adresu użyj IP z planu.";
        throw new InvalidOperationException(message);
    }

    internal static int Request(Uri url, IPAddress local) {
        bool test = url.Host == "127.0.0.1" && local.Equals(IPAddress.Loopback) && url.Port > 1024;
        if (url.Scheme != "http" || url.PathAndQuery != "/" || url.UserInfo.Length != 0 ||
            (!test && (!Checks.Private(url.Host) || !Checks.Private(local.ToString()) || url.Port != 80)))
            throw new InvalidOperationException("Sprawdź prywatny adres IPv4 panelu.");
        var request = (HttpWebRequest)WebRequest.Create(url);
        request.Method = "GET";
        request.Proxy = null;
        request.AllowAutoRedirect = false;
        request.UseDefaultCredentials = false;
        request.Credentials = null;
        request.PreAuthenticate = false;
        request.KeepAlive = false;
        request.Timeout = 4000;
        request.ReadWriteTimeout = 4000;
        request.MaximumResponseHeadersLength = 32;
        request.CachePolicy = new System.Net.Cache.RequestCachePolicy(System.Net.Cache.RequestCacheLevel.BypassCache);
        var point = request.ServicePoint;
        point.BindIPEndPointDelegate = delegate(ServicePoint service, IPEndPoint remote, int tries) {
            if (tries > 0) throw new IOException("Nie można użyć adresu wybranej karty.");
            return new IPEndPoint(local, 0);
        };
        try {
            using (var response = (HttpWebResponse)request.GetResponse()) return (int)response.StatusCode;
        } catch (WebException e) {
            using (var response = e.Response as HttpWebResponse) {
                if (response == null) throw;
                return (int)response.StatusCode;
            }
        } finally { point.BindIPEndPointDelegate = null; }
    }

    internal static string Describe(int code) {
        if (code == 401 || code == 403) return "Urządzenie wymaga logowania lub odmawia dostępu.";
        if (code >= 300 && code < 400) return "Serwer odpowiedział przekierowaniem. Sprawdź adres docelowy w przeglądarce.";
        if (code >= 200 && code < 300) return "Strona główna odpowiada.";
        return "Serwer odpowiada, ale strona główna zwróciła błąd.";
    }
}

partial class Dashboard {
    bool checkingPanel;
    async void CheckPanel() {
        string result = await ReadPanel(ip.Text.Trim());
        if (!IsDisposed) Print(result);
    }

    async Task<string> ReadPanel(string target) {
        if (checkingPanel) return "Test panelu jest w toku.";
        checkingPanel = true;
        try {
            string local = PanelAccess.SelectLocal(target,ClientAddress.Find(),currentPlan);
            int code = await Task.Run(() => PanelAccess.Request(new Uri("http://" + target + "/"),IPAddress.Parse(local)));
            return "HTTP " + code + "  |  " + local + " → " + target + "  |  " + PanelAccess.Describe(code) +
                "\r\nSam kod HTTP nie potwierdza, że odpowiada P5. Sprawdź urządzenie przed logowaniem.";
        } catch (WebException e) {
            return "Brak odpowiedzi HTTP na " + target + " (" + e.Status + "). Sprawdź adres i przewód. " +
                "Jeśli włączono wyłącznie HTTPS, użyj właściwego adresu w przeglądarce.";
        } catch (Exception e) { return e.Message; }
        finally { checkingPanel = false; }
    }
}
