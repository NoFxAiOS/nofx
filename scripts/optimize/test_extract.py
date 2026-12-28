import csv
import os
import sqlite3
import sys
import tempfile
import unittest
from datetime import datetime, timezone
from unittest import mock

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import extract


def utc(*a):
    return datetime(*a, tzinfo=timezone.utc)


class CandleTsTest(unittest.TestCase):
    def test_leap_day_in_non_leap_cycle_year(self):
        self.assertEqual(extract.candle_ts(utc(2025, 3, 1), 2, 29, 12, 0), utc(2024, 2, 29, 12, 0))

    def test_leap_day_several_years_back(self):
        self.assertEqual(extract.candle_ts(utc(2027, 3, 1), 2, 29, 0, 0), utc(2024, 2, 29, 0, 0))

    def test_year_rollover(self):
        self.assertEqual(extract.candle_ts(utc(2025, 1, 1, 0, 5), 12, 31, 23, 45), utc(2024, 12, 31, 23, 45))


class MainTest(unittest.TestCase):
    def test_utf8_export_and_db_roundtrip(self):
        with tempfile.TemporaryDirectory() as d:
            db = os.path.join(d, "d b.db")
            c = sqlite3.connect(db)
            c.execute("CREATE TABLE decision_records (id INTEGER, timestamp TEXT, input_prompt TEXT, decisions TEXT)")
            c.execute(
                "INSERT INTO decision_records VALUES (1, '2025-03-01 00:00:00', '', ?)",
                ('[{"action":"open_long","symbol":"BTCUSDT","error":"錯誤 \u2705"}]',),
            )
            c.commit()
            c.close()
            out = os.path.join(d, "out")
            with mock.patch("builtins.open", wraps=open) as m, mock.patch.object(
                sys, "argv", ["extract.py", "--db", db, "--out", out]
            ):
                extract.main()
            with open(os.path.join(out, "decisions.csv"), encoding="utf-8", newline="") as f:
                rows = list(csv.reader(f))
            self.assertEqual(rows[1][-1], "錯誤 \u2705")
            self.assertTrue(all(
                c.kwargs.get("encoding") == "utf-8" for c in m.call_args_list if len(c.args) > 1 and c.args[1] == "w"
            ))


if __name__ == "__main__":
    unittest.main()
