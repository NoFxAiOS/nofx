package market

import (
	"math"
	"testing"
)

func flatKlines(n int, price float64) []Kline {
	klines := make([]Kline, n)
	for i := range klines {
		klines[i] = Kline{Close: price}
	}
	return klines
}

func TestCalculateRSIFlatPriceIsNeutral(t *testing.T) {
	if got := calculateRSI(flatKlines(10, 100), 7); got != 50 {
		t.Fatalf("calculateRSI() = %.1f for an unchanged price, want 50", got)
	}
}

func TestCalculateRSIExtremes(t *testing.T) {
	rising := make([]Kline, 10)
	for i := range rising {
		rising[i] = Kline{Close: 100 + float64(i)}
	}
	if got := calculateRSI(rising, 7); got != 100 {
		t.Fatalf("calculateRSI() = %.1f for only gains, want 100", got)
	}

	falling := make([]Kline, 10)
	for i := range falling {
		falling[i] = Kline{Close: 100 - float64(i)}
	}
	if got := calculateRSI(falling, 7); got != 0 {
		t.Fatalf("calculateRSI() = %.1f for only losses, want 0", got)
	}
}

func TestIndicatorAvailability(t *testing.T) {
	short := flatKlines(7, 100)
	if calculateEMAValue(short, 20) != nil || calculateMACDValue(short) != nil || calculateRSIValue(short, 7) != nil {
		t.Fatal("indicators must be nil when there are too few klines")
	}

	long := flatKlines(60, 100)
	if calculateEMAValue(long, 20) == nil || calculateMACDValue(long) == nil || calculateRSIValue(long, 7) == nil {
		t.Fatal("indicators must be measured when there are enough klines")
	}
}

func TestBuildDataFromKlinesMarksMissingIndicators(t *testing.T) {
	short, err := BuildDataFromKlines("NEWUSDT", flatKlines(7, 100), nil)
	if err != nil {
		t.Fatalf("BuildDataFromKlines() error: %v", err)
	}
	if short.CurrentEMA20 != nil || short.CurrentMACD != nil || short.CurrentRSI7 != nil {
		t.Fatalf("7 klines must leave EMA20, MACD and RSI7 unavailable: %+v %+v %+v",
			short.CurrentEMA20, short.CurrentMACD, short.CurrentRSI7)
	}

	data, err := BuildDataFromKlines("BTCUSDT", flatKlines(60, 100), nil)
	if err != nil {
		t.Fatalf("BuildDataFromKlines() error: %v", err)
	}
	if data.CurrentEMA20 == nil || *data.CurrentEMA20 != 100 {
		t.Fatalf("EMA20 = %v, want 100", data.CurrentEMA20)
	}
	if data.CurrentMACD == nil || *data.CurrentMACD != 0 {
		t.Fatalf("MACD = %v, want 0", data.CurrentMACD)
	}
	if data.CurrentRSI7 == nil || *data.CurrentRSI7 != 50 {
		t.Fatalf("RSI7 = %v, want 50 for a flat price", data.CurrentRSI7)
	}
}

func TestTimeframeSeriesComputesMACDSignalAndHistogram(t *testing.T) {
	klines := make([]Kline, 34)
	for i := range klines {
		klines[i] = Kline{Close: 100 + float64(i)*float64(i%3)}
	}

	series := calculateTimeframeSeries(klines, "5m", 34)

	if len(series.MACDValues) != 9 {
		t.Fatalf("MACDValues length = %d, want 9", len(series.MACDValues))
	}
	if len(series.MACDSignalValues) != 1 || len(series.MACDHistogramValues) != 1 {
		t.Fatalf("signal/histogram lengths = %d/%d, want 1/1", len(series.MACDSignalValues), len(series.MACDHistogramValues))
	}

	signal := 0.0
	for _, v := range series.MACDValues {
		signal += v
	}
	signal /= float64(len(series.MACDValues))

	if math.Abs(series.MACDSignalValues[0]-signal) > 1e-9 {
		t.Fatalf("MACD signal = %.6f, want %.6f", series.MACDSignalValues[0], signal)
	}
	if math.Abs(series.MACDHistogramValues[0]-(series.MACDValues[8]-signal)) > 1e-9 {
		t.Fatalf("MACD histogram = %.6f, want %.6f", series.MACDHistogramValues[0], series.MACDValues[8]-signal)
	}
	if len(calculateTimeframeSeries(flatKlines(20, 100), "5m", 20).MACDSignalValues) != 0 {
		t.Fatal("MACD signal must stay empty when there are too few klines")
	}
}
