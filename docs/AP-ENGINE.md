# R21 AP engine

## Compatibility contract
Use the existing LAN bridge and existing wireless network assignments. Do not assume Ethernet port names or switch numbering. Preserve authentication, firewall input policy, radio calibration and modem configuration.

## AP configuration
- Management address: user-selected static address outside upstream DHCP pool, or upstream DHCP client with documented discovery.
- Disable local LAN DHCP server and local IPv6 RA/DHCPv6 server; preserve bridged upstream traffic.
- Preserve existing Wi-Fi security and country settings.
- Do not bridge WAN until its switch mapping is verified.
- Require configuration backup and a verified rollback path before applying changes.
- Do not install modern apk/fw4 packages on the legacy vendor platform.

## Acceptance tests (pending hardware)
1. Wired and wireless clients receive upstream DHCP leases.
2. Management remains accessible after reboot.
3. IPv6 RA and multicast cross the bridge as intended.
4. No duplicate DHCP server or unintended WAN management exposure.
5. Router mode can be restored from backup.
6. Existing Wi-Fi authentication and modem settings remain unchanged.

Reference: https://github.com/npapatheodorou/cudy-openwrt-tutorial

The [Windows AP planner](../update/README.md) implements input validation and a guided, manual procedure for the stock P5. It reads local adapter settings and does not apply or commit router changes. See the [P5-specific vendor reply to Steve](https://www.cudy.com/en-eu/blogs/faq/how-to-configure-cudy-wi-fi-router-as-an-access-point?page=10).

## LuCI AP assistant (running compatible OpenWrt)

The experimental LuCI view displays configured LAN DHCP/RA/NDP settings, checks the standard board and a syntactically valid static IPv4 management address, and stages only the five LAN DHCP configuration options after confirmation. It refuses to stage when UCI has pending changes and does nothing if the options already match. Use the standard timed Save & Apply, keep a configuration backup and test upstream leases, gateway reachability, Wi-Fi and management access on the actual device. The view does not detect IP conflicts, verify live DHCP/RA traffic, change WAN mapping, or prove physical AP operation. It is not a first-install or recovery tool.

The separate LAN runtime card reads `network.interface.lan status` from netifd. It reports whether the local interface is UP with the expected bridge and at least one configured IPv4 address, and can refresh without staging settings. Unavailable RPC is reported as unknown, not as success. The snapshot is compared with the configuration loaded by the view; it is not an end-to-end network or DHCP probe. The AP ACL adds access to that single read-only method only, with no new write permissions.

Local regression: `node recovery/test-ap.cjs` (mocked LuCI/ubus dependencies; no router hardware).
