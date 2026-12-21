package market

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type frRoundTripper func(*http.Request) (*http.Response, error)

func (f frRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFetchFundingRate(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		body   string
		want   float64
		bad    bool
	}{
		{"known positive", 200, `{"symbol":"BTCUSDT","lastFundingRate":"0.00010000"}`, 0.0001, false},
		{"known negative", 200, `{"symbol":"BTCUSDT","lastFundingRate":"-0.00025000"}`, -0.00025, false},
		{"measured zero", 200, `{"symbol":"BTCUSDT","lastFundingRate":"0.00000000"}`, 0, false},
		{"rate limited", 429, `{"code":-1003,"msg":"rate limit"}`, 0, true},
		{"geo blocked", 451, `<html>Unavailable For Legal Reasons</html>`, 0, true},
		{"server error with numeric body", 503, `{"lastFundingRate":"0.0001"}`, 0, true},
		{"missing", 200, `{}`, 0, true},
		{"API error", 200, `{"code":-1121,"msg":"Invalid symbol"}`, 0, true},
		{"empty", 200, `{"lastFundingRate":""}`, 0, true},
		{"invalid number", 200, `{"lastFundingRate":"unknown"}`, 0, true},
		{"nan", 200, `{"lastFundingRate":"NaN"}`, 0, true},
		{"infinity", 200, `{"lastFundingRate":"+Inf"}`, 0, true},
		{"overflow", 200, `{"lastFundingRate":"1e999"}`, 0, true},
		{"wrong JSON type", 200, `{"lastFundingRate":0.0001}`, 0, true},
		{"malformed JSON", 200, `{`, 0, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := &http.Client{Transport: frRoundTripper(func(req *http.Request) (*http.Response, error) {
				if req.URL.Host != "fapi.binance.com" || req.URL.Path != "/fapi/v1/premiumIndex" || req.URL.Query().Get("symbol") != "BTCUSDT" {
					t.Fatalf("unexpected funding rate request: %s", req.URL)
				}
				return &http.Response{StatusCode: tt.status, Body: io.NopCloser(strings.NewReader(tt.body)), Header: make(http.Header)}, nil
			})}
			got, err := fetchFundingRate(client, "BTCUSDT")
			if tt.bad {
				if err == nil {
					t.Fatalf("unavailable funding rate must return an error, got %v", got)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("got %v, %v; want observed funding rate %v", got, err, tt.want)
			}
		})
	}
}

func TestFetchFundingRateNetworkFailure(t *testing.T) {
	client := &http.Client{Transport: frRoundTripper(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("offline")
	})}
	if got, err := fetchFundingRate(client, "BTCUSDT"); err == nil {
		t.Fatalf("network failure must not become zero funding rate: %v", got)
	}
}

func TestFormatFundingUnavailable(t *testing.T) {
	data, err := BuildDataFromKlines("BTCUSDT", generateTestKlines(40), nil)
	if err != nil {
		t.Fatal(err)
	}
	if data.FundingRateAvailable {
		t.Fatal("candles alone must not imply a measured zero funding rate")
	}
	if formatted := Format(data); !strings.Contains(formatted, "Funding Rate: unavailable") {
		t.Fatalf("missing funding rate must be explicit in market text: %s", formatted)
	}
}

func TestFormatFundingAvailable(t *testing.T) {
	data, err := BuildDataFromKlines("BTCUSDT", generateTestKlines(40), nil)
	if err != nil {
		t.Fatal(err)
	}
	data.FundingRate = -0.0001
	data.FundingRateAvailable = true
	if formatted := Format(data); !strings.Contains(formatted, "Funding Rate: -1.00e-04") {
		t.Fatalf("measured funding rate missing from market text: %s", formatted)
	}
}
