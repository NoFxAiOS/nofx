import unittest
from datetime import datetime
import sys
import os

# Add the current directory to sys.path to allow importing simulate
sys.path.append(os.path.dirname(os.path.abspath(__file__)))
from simulate import Simulator, Params, FEE_RATE

class TestSimulatorFee(unittest.TestCase):
    def test_round_trip_fee_accounting(self):
        # Mock dataset for a single round-trip trade with 0 price movement
        ts1 = datetime(2025, 1, 1, 10, 0)
        ts2 = datetime(2025, 1, 1, 11, 0)
        ts3 = datetime(2025, 1, 1, 12, 0)
        
        cycles = [
            (1, ts1, 100.0),
            (2, ts2, None),
            (3, ts3, None),
        ]
        
        decisions = {
            1: [{"symbol": "BTC", "action": "open_long", "price": 100.0, 
                 "stop_loss": 90.0, "take_profit": 110.0, "confidence": 100.0}],
            2: [{"symbol": "BTC", "action": "close_long", "price": 100.0, 
                 "stop_loss": 90.0, "take_profit": 110.0, "confidence": 100.0}],
        }
        
        prices = {
            (1, "BTC"): 100.0,
            (2, "BTC"): 100.0,
        }
        
        candles = {
            "BTC": [
                (ts1, 100.0, 100.0, 100.0, 100.0),
                (ts2, 100.0, 100.0, 100.0, 100.0),
                (ts3, 100.0, 100.0, 100.0, 100.0),
            ]
        }
        candle_times = {"BTC": [ts1, ts2, ts3]}
        
        dataset = (cycles, decisions, prices, candles, candle_times)
        
        sim = Simulator(dataset, start_equity=100.0)
        # Mock _metrics to return what we need
        sim._metrics = lambda equity, trades, curve, bankrupt=False: {'equity': equity, 'trades': trades}
        
        params = Params(
            min_confidence=0.0,
            min_hold_h=0.0,
            noise_hold_extra_h=0.0,
            ratio=1.0, # notional = 1.0 * equity = 100.0
            leverage=1.0
        )
        
        # Run simulation
        results = sim.run(params)
        
        # Initial equity was 100.0
        # Entry notional = 100.0. Entry fee = 100.0 * 0.000784 = 0.0784
        # Exit notional = 100.0. Exit fee = 100.0 * 0.000784 = 0.0784
        # Total expected fee = 0.1568
        # Expected final equity = 100.0 - 0.1568 = 99.8432
        
        expected_fee = 2 * 100.0 * FEE_RATE
        expected_equity = 100.0 - expected_fee
        
        self.assertIsNotNone(results, "Simulation returned None")
        self.assertEqual(len(results['trades']), 1)
        trade = results['trades'][0]
        
        # Check trade fees
        self.assertAlmostEqual(trade.fees, expected_fee, places=6)
        # Check trade PnL (net of fees)
        self.assertAlmostEqual(trade.pnl, -expected_fee, places=6)
        # Check final equity
        self.assertAlmostEqual(results['equity'], expected_equity, places=6)

if __name__ == '__main__':
    unittest.main()