import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import verify_ap_sysupgrade as ap


def acl(methods=('status',), write=None):
    return json.dumps({'p5-ap-config': {'read': {'ubus': {'network.interface.lan': list(methods)}},
                                       'write': {'uci': ['dhcp']} if write is None else write}}).encode()


class VerifyAPTests(unittest.TestCase):
    def test_acl_expected(self):
        ap.check_ap_acl(acl())

    def test_acl_no_extra_method(self):
        with self.assertRaises(ValueError):
            ap.check_ap_acl(acl(('status', 'up')))

    def test_acl_no_extra_write_rights(self):
        with self.assertRaises(ValueError):
            ap.check_ap_acl(acl(write={'uci': ['dhcp', 'network']}))

    def test_exact_overlay_comparison(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            values = [b'AP view source', acl()]
            for rel, data in zip(ap.AP_FILES, values):
                file = root / rel
                file.parent.mkdir(parents=True, exist_ok=True)
                file.write_bytes(data)
            with patch.object(ap.subprocess, 'check_output', side_effect=values):
                ap.check_ap_files(root / 'mock.squashfs', root)
            with patch.object(ap.subprocess, 'check_output', return_value=b'wrong content'):
                with self.assertRaises(ValueError):
                    ap.check_ap_files(root / 'mock.squashfs', root)


if __name__ == '__main__':
    unittest.main()
