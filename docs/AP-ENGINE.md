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

The [Windows AP planner](../update/README.md) implements input validation and a guided, manual procedure for the stock P5. It reads local adapter settings. It does not apply or commit router changes. The on-router engine remains a specification. See the [P5-specific vendor reply to Steve](https://www.cudy.com/en-eu/blogs/faq/how-to-configure-cudy-wi-fi-router-as-an-access-point?page=10).
