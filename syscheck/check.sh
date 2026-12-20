set -eu
fail() { echo "STOP: $*" >&2; exit 1; }
board=$(cat /tmp/sysinfo/board_name) || fail board
echo "Board: $board"
grep -E 'DISTRIB_(RELEASE|TARGET)=' /etc/openwrt_release || true
grep -E '"rootfs(_1)?"$' /proc/mtd || true
case "$board" in
 cudy,p5) ;;
 cudy,p5-ubootmod) fail 'U-Boot mod: profil niezgodny z BIN dla dual.' ;;
 R21|r21|cudy,r21) fail 'Wykryto R21. Ten BIN nie jest aktualizacja OEM.' ;;
 *) fail 'Nie potwierdzono cudy,p5. Zatrzymano przed przeslaniem obrazu.' ;;
esac
grep -qx "DISTRIB_ID='OpenWrt'" /etc/openwrt_release || fail 'Nie rozpoznano dystrybucji OpenWrt'
for slot in rootfs rootfs_1; do
  count=$(grep -Ec "^mtd[0-9]+:[[:space:]]+02400000[[:space:]]+00020000[[:space:]]+\"$slot\"[[:space:]]*$" /proc/mtd || true)
  [ "$count" = 1 ] || fail "Brak jednoznacznego slotu 36 MiB: $slot"
done
[ -x /sbin/sysupgrade ] || fail sysupgrade
/sbin/sysupgrade -h 2>&1 | grep -Eq '(^|[[:space:]])-T([[:space:],]|$)' || fail 'No sysupgrade -T'
command -v sha256sum >/dev/null || fail sha256sum
free=$(df -k /tmp | awk 'END {print $4}')
echo "Wolne /tmp: $free KiB"
[ "$free" -ge 32768 ] || fail 'Need 32 MiB free in /tmp'
echo 'P5_DUAL_OK'
if [ "$1" = check ]; then exit 0; fi
umask 077
dir=$(mktemp -d /tmp/p5test.XXXXXX) || fail mktemp
image="$dir/sysupgrade.bin"
trap 'rm -f "$image"; rmdir "$dir"' EXIT
trap 'exit 1' HUP INT TERM
cat > "$image" || fail upload
echo '8f1d9861ff93befe9c33d90d02af3abcdceef06478f173df519aad223d50c022  '"$image" | sha256sum -c - || fail SHA256
/sbin/sysupgrade -T "$image" || fail 'Image rejected by installed OpenWrt'
echo 'P5_IMAGE_TEST_OK'
