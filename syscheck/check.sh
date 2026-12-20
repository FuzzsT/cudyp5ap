set -eu
fail() { echo "STOP: $*" >&2; exit 1; }
board=$(cat /tmp/sysinfo/board_name) || fail board
echo "Board: $board"
[ "$board" = cudy,p5 ] || fail 'Expected OpenWrt cudy,p5. No OEM R21 or ubootmod support.'
grep -qx "DISTRIB_ID='OpenWrt'" /etc/openwrt_release || fail 'Unrecognized OpenWrt distribution'
grep -E 'DISTRIB_(RELEASE|TARGET)=' /etc/openwrt_release || true
grep -E '"rootfs(_1)?"$' /proc/mtd || true
for slot in rootfs rootfs_1; do
  count=$(grep -Ec "^mtd[0-9]+: 02400000 00020000 \"$slot\"$" /proc/mtd || true)
  [ "$count" = 1 ] || fail "Expected one 36 MiB slot: $slot"
done
[ -x /sbin/sysupgrade ] || fail sysupgrade
/sbin/sysupgrade -h 2>&1 | grep -Eq '(^|[[:space:]])-T([[:space:],]|$)' || fail 'No sysupgrade -T'
command -v sha256sum >/dev/null || fail sha256sum
free=$(df -k /tmp | awk 'END {print $4}')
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
