#!/bin/sh
# Runs only on an existing OpenWrt installation. No flash, reboot or configuration changes.
set -eu
stop() { printf 'STOP | %s\n' "$*" >&2; exit 1; }
image=/tmp/p5-luci-sysupgrade.bin
expected='@P5_IMAGE_SHA256@'
[ "$#" -eq 0 ] || stop 'Uruchom bez parametrów.'
for tool in ubus jsonfilter sha256sum awk; do
    command -v "$tool" >/dev/null 2>&1 || stop "Brak $tool"
done
id="$(ubus call system board)" || stop 'Brak danych z system.board'
board="$(jsonfilter -s "$id" -e '@.board_name')" || stop 'Brak board_name'
target="$(jsonfilter -s "$id" -e '@.release.target')" || stop 'Brak release.target'
printf 'Board | %s\nTarget | %s\n' "$board" "$target"
[ "$board" = cudy,p5 ] && [ "$target" = qualcommax/ipq50xx ] || stop 'Oczekiwano cudy,p5 oraz qualcommax/ipq50xx.'
[ "$(cat /tmp/sysinfo/board_name)" = cudy,p5 ] || stop 'Niespójny identyfikator płyty.'
awk '
BEGIN {
    size["\"rootfs\""]="02400000"; size["\"rootfs_1\""]="02400000"
    size["\"0:bootconfig\""]="00040000"; size["\"0:bootconfig1\""]="00040000"
}
$4 in size {
    print
    if (NF != 4 || $1 !~ /^mtd[0-9]+:$/ || seen[$1]++ || ++count[$4] != 1 ||
        "x" $2 != "x" size[$4] || "x" $3 != "x00020000") bad=1
}
END {
    for (s in size) if (count[s] != 1) bad=1
    exit bad
}' /proc/mtd || stop 'Nie potwierdzono dwóch slotów 36 MiB i obu bootconfig.'
[ -r /lib/upgrade/platform.sh ] && [ -x /sbin/sysupgrade ] && [ -x /usr/libexec/validate_firmware_image ] ||
    stop 'Brak obsługi aktualizacji OpenWrt.'
[ -f "$image" ] && [ ! -L "$image" ] || stop "Prześlij plik z LuCI-ONLY jako $image do RAM."
[ "$(wc -c < "$image")" -le 37748736 ] || stop 'Zbyt duży obraz.'
sum="$(sha256sum "$image")" || stop 'Nie udało się policzyć SHA-256.'
[ "$expected" = "${sum%% *}" ] || stop 'SHA-256 nie zgadza się z tą kompilacją.'
printf 'SHA-256 | %s\n' "$expected"
/sbin/sysupgrade -T "$image" || stop 'OpenWrt odrzucił obraz. Nie wymuszaj zapisu.'
printf '%s\n' 'PASS | Test lokalny zakończony. Nie wykonano aktualizacji ani restartu.'
