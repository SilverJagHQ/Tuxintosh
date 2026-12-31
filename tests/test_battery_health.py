# SPDX-License-Identifier: GPL-3.0-or-later
from pathlib import Path
import plistlib
import runpy
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
BATTERY = runpy.run_path(str(ROOT / "scripts/host-battery.py"))


class TestBatteryHealth(unittest.TestCase):
    def test_clear_stale_battery_warning_removes_only_synthetic_serial(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            prefs = root / "Library/Preferences"
            prefs.mkdir(parents=True)
            pl = prefs / "com.apple.PowerManagement.1234.plist"
            pl.write_bytes(plistlib.dumps({
                "BatteryWarn": {"TUXBATTERY001": 1798563905, "OTHERBAT": 1798563999},
                "KeepKey": True,
            }, fmt=plistlib.FMT_BINARY))
            self.assertEqual(BATTERY["clear_stale_battery_warning"](root), 1)
            loaded = plistlib.loads(pl.read_bytes())
            self.assertEqual(loaded, {"BatteryWarn": {"OTHERBAT": 1798563999}, "KeepKey": True})
            pl.write_bytes(plistlib.dumps({
                "BatteryWarn": {"TUXBATTERY001": 1798563905},
                "KeepKey": True,
            }, fmt=plistlib.FMT_BINARY))
            self.assertEqual(BATTERY["clear_stale_battery_warning"](root), 1)
            self.assertEqual(plistlib.loads(pl.read_bytes()), {"KeepKey": True})


if __name__ == "__main__":
    unittest.main()
