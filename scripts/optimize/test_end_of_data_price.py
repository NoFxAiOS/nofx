"""Regression tests for end-of-data liquidation pricing (issue #1655).

End-of-data liquidation must exit at the same final-cycle price used for
mark-to-market (``price_at`` at the final cycle), falling back to the last
known price / entry only when no final price exists.
"""
import unittest
from datetime import datetime, timedelta, timezone

from simulate import Simulator, Params

T0 = datetime(2026, 1, 1, tzinfo=timezone.utc)
T1 = T0 + timedelta(minutes=30)
SYM = "BTCUSDT"


class Inspect(Simulator):
    def _metrics(self, equity, trades, curve, bankrupt):
        self.closed_trades = trades
        return super()._metrics(equity, trades, curve, bankrupt)


def run_case(side="long", candles=((1, 100), (2, 100)), currents=None):
    cycles = [(1, T0, 100.0), (2, T1, 100.0)]
    decisions = {1: [{"symbol": SYM, "action": "open_" + side,
                      "confidence": 100, "price": 100,
                      "stop_loss": 0, "take_profit": 0}]}
    if currents is None:
        currents = {(1, SYM): 100, (2, SYM): 120}
    candle_rows, times = [], []
    for cyc, px in candles:
        ts = T0 if cyc == 1 else T1
        candle_rows.append((ts, px, px, px, px))  # (cts, o, h, low, c)
        times.append(ts)
    data = (cycles, decisions, currents, {SYM: candle_rows}, {SYM: times})
    sim = Inspect(data)
    sim.run(Params(ratio=1, leverage=1))
    assert len(sim.closed_trades) == 1, sim.closed_trades
    return sim.closed_trades[0]


class EndOfDataPriceTest(unittest.TestCase):
    def assert_end_of_data(self, tr):
        self.assertEqual(tr.reason, "end_of_data")
        self.assertEqual(tr.exit_ts, T1)

    def test_long_uses_final_current_price(self):
        tr = run_case("long", currents={(1, SYM): 100, (2, SYM): 120})
        self.assertEqual(tr.exit, 120)
        self.assert_end_of_data(tr)

    def test_short_uses_final_current_price(self):
        tr = run_case("short", currents={(1, SYM): 100, (2, SYM): 80})
        self.assertEqual(tr.exit, 80)
        self.assert_end_of_data(tr)

    def test_current_price_precedes_final_candle(self):
        tr = run_case("long", candles=((1, 100), (2, 110)),
                      currents={(1, SYM): 100, (2, SYM): 120})
        self.assertEqual(tr.exit, 120)

    def test_candle_fallback_when_no_current_price(self):
        tr = run_case("long", candles=((1, 100), (2, 110)),
                      currents={(1, SYM): 100})
        self.assertEqual(tr.exit, 110)

    def test_no_final_market_data_exits_at_last_known_price(self):
        tr = run_case("long", candles=((1, 100),), currents={(1, SYM): 100})
        self.assertEqual(tr.exit, 100)

    def test_zero_current_price_is_ignored(self):
        tr = run_case("long", candles=((1, 100), (2, 110)),
                      currents={(1, SYM): 100, (2, SYM): 0})
        self.assertEqual(tr.exit, 110)
        self.assertNotEqual(tr.exit, 0)


if __name__ == "__main__":
    unittest.main()
