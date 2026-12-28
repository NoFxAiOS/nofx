"""Regression tests for scripts/optimize/extract.py."""

import csv
import json
import os
import sqlite3
import sys
import tempfile
import unittest
from datetime import datetime, timezone

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import extract


class ExtractTests(unittest.TestCase):
    def test_candle_ts_leap_day_anchored_to_prior_leap_year(self):
        cycle_ts = datetime(2025, 3, 1, 0, 0, tzinfo=timezone.utc)
        ts = extract.candle_ts(cycle_ts, 2, 29, 23, 45)
        self.assertEqual(ts, datetime(2024, 2, 29, 23, 45, tzinfo=timezone.utc))

    def test_candle_ts_year_rollover_december_candle(self):
        cycle_ts = datetime(2026, 1, 1, 1, 0, tzinfo=timezone.utc)
        ts = extract.candle_ts(cycle_ts, 12, 31, 23, 45)
        self.assertEqual(ts, datetime(2025, 12, 31, 23, 45, tzinfo=timezone.utc))

    def test_extract_main_writes_utf8_and_closes_db(self):
        with tempfile.TemporaryDirectory() as tmp:
            db_path = os.path.join(tmp, "data.db")
            out_dir = os.path.join(tmp, "out")
            conn = sqlite3.connect(db_path)
            conn.execute(
                "CREATE TABLE decision_records ("
                "id INTEGER PRIMARY KEY, timestamp TEXT, input_prompt TEXT, decisions TEXT)"
            )
            prompt = (
                "Account: Equity 1000.50\n"
                "=== BTCUSDT Market Data ===\n"
                "current_price = 95000.0\n"
                "12-31 23:45 94000 95100 93900 95000 12.5\n"
            )
            decisions = json.dumps(
                [
                    {
                        "action": "open_long",
                        "symbol": "BTCUSDT",
                        "leverage": 5,
                        "price": 95000.0,
                        "stop_loss": 93000.0,
                        "take_profit": 98000.0,
                        "confidence": 85,
                        "success": False,
                        "error": "余额不足 ⚠️",
                    }
                ],
                ensure_ascii=False,
            )
            conn.execute(
                "INSERT INTO decision_records VALUES (1, ?, ?, ?)",
                ("2026-01-01T00:15:00Z", prompt, decisions),
            )
            conn.commit()
            conn.close()

            old_argv = sys.argv
            try:
                sys.argv = ["extract.py", "--db", db_path, "--out", out_dir]
                extract.main()
            finally:
                sys.argv = old_argv

            with open(os.path.join(out_dir, "decisions.csv"), encoding="utf-8", newline="") as f:
                rows = list(csv.DictReader(f))
            self.assertEqual(len(rows), 1)
            self.assertEqual(rows[0]["recorded_error"], "余额不足 ⚠️")

            with open(os.path.join(out_dir, "candles.csv"), encoding="utf-8", newline="") as f:
                candles = list(csv.DictReader(f))
            self.assertEqual(len(candles), 1)
            self.assertEqual(candles[0]["ts"], "2025-12-31T23:45:00+00:00")


if __name__ == "__main__":
    unittest.main(verbosity=2)
