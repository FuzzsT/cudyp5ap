using System;
using System.ComponentModel;
using System.Net;
using System.Net.NetworkInformation;
using System.Net.Sockets;
using System.Runtime.InteropServices;

// IP Helper API. Only create a short-lived unicast address. Never change DHCP,
// DNS, gateway settings, existing address lifetimes or persistent configuration.
[StructLayout(LayoutKind.Explicit, Size=80)]
internal struct AddressRow {
    // MIB_UNICASTIPADDRESS_ROW starts with SOCKADDR_INET (28 bytes) then aligned NET_LUID.
    [FieldOffset(0)] internal ushort Family;
    [FieldOffset(4)] internal uint IPv4;
    [FieldOffset(32)] internal ulong Luid;
    [FieldOffset(40)] internal uint Index;
    [FieldOffset(44)] internal uint PrefixOrigin;
    [FieldOffset(48)] internal uint SuffixOrigin;
    [FieldOffset(52)] internal uint Valid;
    [FieldOffset(56)] internal uint Preferred;
    [FieldOffset(60)] internal byte Prefix;
    [FieldOffset(61)] internal byte SkipAsSource;
    [FieldOffset(64)] internal uint DadState;
    [FieldOffset(72)] internal long Created;
}

internal interface IAddressStore {
    AddressRow? Find(AddressRow key);
    void Create(AddressRow entry);
    void Remove(AddressRow entry);
}

internal sealed class WindowsAddressStore : IAddressStore {
    [DllImport("iphlpapi.dll", ExactSpelling=true)]
    [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
    static extern void InitializeUnicastIpAddressEntry(ref AddressRow row);
    [DllImport("iphlpapi.dll", ExactSpelling=true)]
    [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
    static extern uint ConvertInterfaceGuidToLuid(ref Guid guid,out ulong luid);
    [DllImport("iphlpapi.dll", ExactSpelling=true)]
    [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
    static extern uint GetUnicastIpAddressEntry(ref AddressRow row);
    [DllImport("iphlpapi.dll", ExactSpelling=true)]
    [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
    static extern uint CreateUnicastIpAddressEntry(ref AddressRow row);
    [DllImport("iphlpapi.dll", ExactSpelling=true)]
    [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
    static extern uint DeleteUnicastIpAddressEntry(ref AddressRow row);

    internal static ulong Luid(Guid id) {
        ulong result;
        Check(ConvertInterfaceGuidToLuid(ref id,out result));
        return result;
    }
    static void Check(uint code) {
        if (code != 0) throw new Win32Exception((int)code);
    }
    internal static AddressRow Key(ulong luid, string address) {
        var row = new AddressRow();
        InitializeUnicastIpAddressEntry(ref row);
        if (luid == 0 || !BitConverter.IsLittleEndian || row.Prefix != 255 ||
            row.Valid != UInt32.MaxValue || row.Preferred != UInt32.MaxValue)
            throw new InvalidOperationException("Nieobsługiwany format wpisu adresowego Windows.");
        byte[] bytes = IPAddress.Parse(address).GetAddressBytes();
        if (bytes.Length != 4) throw new ArgumentException("Wymagany adres IPv4.");
        row.Family = (ushort)AddressFamily.InterNetwork;
        row.IPv4 = BitConverter.ToUInt32(bytes,0);
        row.Luid = luid;
        return row;
    }
    internal static AddressRow ForPlan(ulong luid, ApPlan plan) {
        var row = Key(luid,plan.PC);
        uint mask = ApPlan.Number(plan.Mask,"Maska",true);
        byte width = 0;
        while (mask != 0) { width++; mask <<= 1; }
        row.Prefix = width;
        row.Valid = row.Preferred = TemporaryAddress.Seconds;
        row.PrefixOrigin = row.SuffixOrigin = 1; // Manual
        return row;
    }
    public AddressRow? Find(AddressRow key) {
        uint code = GetUnicastIpAddressEntry(ref key);
        if (code == 1168) return null; // ERROR_NOT_FOUND
        Check(code);
        return key;
    }
    public void Create(AddressRow entry) { Check(CreateUnicastIpAddressEntry(ref entry)); }
    public void Remove(AddressRow entry) {
        uint code = DeleteUnicastIpAddressEntry(ref entry);
        if (code != 1168) Check(code);
    }
}

internal sealed class TemporaryAddress {
    internal const uint Seconds = 600;
    readonly IAddressStore store;
    readonly AddressRow key;
    AddressRow? owned;

    internal TemporaryAddress(IAddressStore store, AddressRow key) {
        this.store = store;
        this.key = key;
    }
    internal void Begin() {
        if (owned.HasValue || store.Find(key).HasValue)
            throw new InvalidOperationException("Adres jest już przypisany. Nie zmieniono istniejącego wpisu.");
        store.Create(key);
        var current = store.Find(key);
        if (!current.HasValue || current.Value.Created <= 0 ||
            current.Value.Luid != key.Luid || current.Value.IPv4 != key.IPv4 ||
            current.Value.Prefix != key.Prefix || current.Value.Family != key.Family ||
            current.Value.PrefixOrigin != key.PrefixOrigin || current.Value.SuffixOrigin != key.SuffixOrigin)
            throw new InvalidOperationException("Nie potwierdzono tożsamości nowego wpisu. Sprawdź kartę przed ponownym podłączeniem sieci.");
        owned = current;
        if (current.Value.Valid > Seconds || current.Value.Preferred > Seconds) {
            End();
            throw new InvalidOperationException("Windows nie potwierdził limitu czasu.");
        }
    }
    AddressRow? Current() {
        if (!owned.HasValue) return null;
        var found = store.Find(key);
        if (!found.HasValue) { owned=null; return null; }
        var a = owned.Value;
        var b = found.Value;
        if (a.Created != b.Created || a.Family != b.Family || a.IPv4 != b.IPv4 || a.Luid != b.Luid ||
            a.Prefix != b.Prefix || b.Valid > a.Valid || b.Preferred > a.Preferred ||
            a.PrefixOrigin != b.PrefixOrigin || a.SuffixOrigin != b.SuffixOrigin || a.SkipAsSource != b.SkipAsSource) {
            owned = null;
            throw new InvalidOperationException("Wpis zmienił się poza aplikacją. Pozostawiono go bez zmian.");
        }
        return found;
    }
    internal bool Ready() {
        var item = Current();
        if (!item.HasValue) throw new InvalidOperationException("Windows usunął adres lub minął czas sesji.");
        switch (item.Value.DadState) {
            case 4: return true;
            case 1: return false;
            case 2: throw new InvalidOperationException("Windows wykrył inny komputer z tym adresem.");
            default: throw new InvalidOperationException("Adres nie jest gotowy do użytku.");
        }
    }
    internal void End() {
        var item = Current();
        if (item.HasValue) store.Remove(item.Value);
        owned = null;
    }

    internal static bool Overlap(ApPlan plan, string host, string mask) {
        IPAddress ip, netmask;
        if (!IPAddress.TryParse(host,out ip) || ip.AddressFamily != AddressFamily.InterNetwork ||
            !IPAddress.TryParse(mask,out netmask) || netmask.AddressFamily != AddressFamily.InterNetwork) return false;
        byte[] a=ip.GetAddressBytes(), b=IPAddress.Parse(plan.PC).GetAddressBytes();
        byte[] m=netmask.GetAddressBytes(), n=IPAddress.Parse(plan.Mask).GetAddressBytes();
        for (int i=0;i<4;i++) if (((a[i]^b[i]) & m[i] & n[i])!=0) return false;
        return true;
    }

    internal static ulong CheckAdapter(Guid selected, ApPlan plan, bool allowSelectedGateway = false) {
        bool present = false;
        foreach (var nic in NetworkInterface.GetAllNetworkInterfaces()) {
            if (nic.OperationalStatus != OperationalStatus.Up ||
                nic.NetworkInterfaceType == NetworkInterfaceType.Loopback) continue;
            Guid id;
            bool chosen = Guid.TryParse(nic.Id,out id) && selected == id;
            var props=nic.GetIPProperties();
            if (chosen) {
                if (nic.NetworkInterfaceType != NetworkInterfaceType.Ethernet ||
                    !nic.Supports(NetworkInterfaceComponent.IPv4))
                    throw new InvalidOperationException("Wybierz aktywną kartę Ethernet z IPv4.");
                foreach (var gateway in props.GatewayAddresses) {
                    if (!allowSelectedGateway && gateway.Address.AddressFamily==AddressFamily.InterNetwork &&
                        !gateway.Address.Equals(IPAddress.Any))
                        throw new InvalidOperationException("Ta karta ma już bramę IPv4. Użyj bezpośredniego kabla do LAN P5 i sprawdź obecny dostęp przed zmianami.");
                }
                present=true;
            }
            foreach (var a in props.UnicastAddresses) {
                if (a.Address.AddressFamily != AddressFamily.InterNetwork || a.IPv4Mask == null) continue;
                if (Overlap(plan,a.Address.ToString(),a.IPv4Mask.ToString()))
                    throw new InvalidOperationException("Karta " + nic.Name + " ma już adres w pokrywającej się sieci. Sprawdź dostęp do panelu i pozostałe karty.");
            }
        }
        if (!present) throw new InvalidOperationException("Wybrana karta Ethernet jest odłączona lub niedostępna.");
        return WindowsAddressStore.Luid(selected);
    }
}
