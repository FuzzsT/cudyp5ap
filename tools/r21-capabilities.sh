#!/bin/sh
# Read-only capability probe; no configuration changes or secret output.
# Reference: https://github.com/npapatheodorou/cudy-openwrt-tutorial
set -eu
printf 'Kernel: '; uname -r
for cmd in uci opkg apk fw3 fw4 iptables nft wg tc iw iwinfo ubus; do
  if command -v "$cmd" >/dev/null 2>&1; then printf '%s: available\n' "$cmd"; else printf '%s: absent\n' "$cmd"; fi
done
for svc in uhttpd dnsmasq odhcpd firewall network sqm adblock pbr; do
  if [ -f "/etc/init.d/$svc" ]; then printf 'service %s: present\n' "$svc"; else printf 'service %s: absent\n' "$svc"; fi
done
if [ -r /proc/sys/net/ipv6/conf/all/disable_ipv6 ]; then printf 'IPv6 disabled: '; cat /proc/sys/net/ipv6/conf/all/disable_ipv6; fi
printf 'Bridge interfaces:\n'
for p in /sys/class/net/*/bridge; do [ -d "$p" ] || continue; basename "${p%/bridge}"; done
printf 'Probe complete; presence does not establish compatibility.\n'
