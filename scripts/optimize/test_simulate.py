import unittest
from datetime import datetime
import sys
import os

# Add the directory containing simulate.py to the path
sys.path.append(os.path.dirname(os.path.abspath(__file__)))
from simulate import Simulator, Params, FEE_RATE

class MockDataset:
    def __init__(self):
        # 1. cycles: (cycle_id, ts, equity)
        self.cycles = [
            (1, datetime(2024, 1, 1, 10, 0), 100.0),
            (2, datetime(2024, 1, 1, 10, 30), None),
            (3, datetime(2024, 1, 1, 11, 0), None),
        ]
        # 2. decisions: {cycle_id: [decision_dict]}
        self.decisions = {
            1: [{
                "symbol": "BTC",
                "action": "open_long",
                "confidence": 90.0,
                "price": 100.0,
                "stop_loss": 0.0,
                "take_profit": 0.0
            }],
            2: [{
                "symbol": "BTC",
                "action": "close_long",
                "confidence": 90.0,
                "price": 100.0,
                "stop_loss": 0.0,
                "take_profit": 0.0
            }]
        }
        # 3. prices: {(cycle_id, symbol): price}
        self.prices = {
            (1, "BTC"): 100.0,
            (2, "BTC"): 100.0,
            (3, "BTC"): 100.0,
        }
        # 4. candles: {symbol: [(ts, o, h, l, c)]}
        self.candles = {
            "BTC": [
                (datetime(2024, 1, 1, 10, 0), 100.0, 100.0, 100.0, 100.0),
                (datetime(2024, 1, 1, 10, 30), 100.0, 100.0, 100.0, 100.0),
                (datetime(2024, 1, 1, 11, 0), 100.0, 100.0, 100.0, 100.0),
            ]
        }
        # 5. candle_times: {symbol: [ts]}
        self.candle_times = {
            "BTC": [c[0] for c in self.candles["BTC"]]
        }

    def get_tuple(self):
        return (self.cycles, self.decisions, self.prices, self.candles, self.candle_times)

class TestFeeAccounting(unittest.TestCase):
    def test_round_trip_fees(self):
        """Verify that round-trip equity change equals gross - (entry_fee + exit_fee)."""
        dataset = MockDataset().get_tuple()
        sim = Simulator(dataset, start_equity=100.0)
        
        # Use params that ensure the trade opens and closes
        params = Params(
            min_confidence=80.0,
            min_hold_h=0.0,
            noise_hold_extra_h=0.0,
            max_positions=1,
            ratio=1.0,  # notional = 1.0 * equity = 100.0
            leverage=1.0,
            max_opens_per_cycle=1,
            max_opens_per_hour=1
        )
        
        results = sim.run(params)
        
        # Initial equity: 100.0
        # Entry fee: 100.0 * 0.000784 = 0.0784
        # Equity after open: 100.0 - 0.0784 = 99.9216
        # Exit price: 100.0 (0% PnL)
        # Exit fee: 100.0 * 0.000784 = 0.0784
        # Equity after close: 99.9216 + 0.0 - 0.0784 = 99.8432
        
        expected_fee = 2 * 100.0 * FEE_RATE
        expected_equity = 100.0 - expected_fee
        
        self.assertEqual(len(results["trades"]), 1, "Should have recorded 1 trade")
        self.assertAlmostEqual(results["equity"], expected_equity, places=6, msg="Final equity should only deduct fees twice")
        self.assertAlmostEqual(results["trades"][0].fees, expected_fee, places=6)
        self.assertAlmostEqual(results["trades"][0].pnl, -expected_fee, places=6)

if __name__ == "__main__":
    unittest.main()