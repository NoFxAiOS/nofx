package market

import (
	"strings"
	"testing"
)

func TestIntradayIntervalLabel(t *testing.T) {
	for _, tt := range []struct{ tf, want string }{
		{"3m", "3-minute"}, {"5m", "5-minute"}, {"15m", "15-minute"}, {"1h", "60-minute"}, {"bogus", "bogus"},
	} {
		if got := intradayIntervalLabel(tt.tf); got != tt.want {
			t.Fatalf("intradayIntervalLabel(%q) = %q, want %q", tt.tf, got, tt.want)
		}
	}
}

func TestCalculatePriceChangeByBarsInterval(t *testing.T) {
	// 25 bars, Close = 1..25. 5m: 12 bars back -> price 13, last 25 -> +92.3077%.
	// 3m: 20 bars back -> price 5, last 25 -> +400%.
	bars := make([]Kline, 25)
	for i := range bars {
		bars[i] = Kline{Close: float64(i + 1)}
	}
	if got := calculatePriceChangeByBars(bars, "5m", 60); got < 92.30 || got > 92.31 {
		t.Fatalf("1h change on 5m bars = %v, want 92.3077", got)
	}
	if got := calculatePriceChangeByBars(bars, "3m", 60); got != 400 {
		t.Fatalf("1h change on 3m bars = %v, want 400", got)
	}
}

func TestFormatUsesIntradayInterval(t *testing.T) {
	data, err := BuildDataFromKlines("BTCUSDT", generateTestKlines(40), nil)
	if err != nil {
		t.Fatal(err)
	}
	if f := Format(data); !strings.Contains(f, "Intraday series (3-minute intervals") || !strings.Contains(f, "3m ATR (14") {
		t.Fatalf("legacy data must keep 3-minute labels: %s", f)
	}

	data.IntradayInterval = "5m"
	f := Format(data)
	if !strings.Contains(f, "Intraday series (5-minute intervals") {
		t.Fatalf("5m series mislabeled: %s", f)
	}
	if !strings.Contains(f, "5m ATR (14") {
		t.Fatalf("5m ATR mislabeled: %s", f)
	}
	if strings.Contains(f, "3-minute intervals") || strings.Contains(f, "3m ATR") {
		t.Fatalf("5m data still claims 3-minute labels: %s", f)
	}
}
