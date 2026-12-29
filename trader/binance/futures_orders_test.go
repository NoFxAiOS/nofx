package binance

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/adshao/go-binance/v2/futures"
)

type mockTransport struct {
	mu      sync.Mutex
	legacy  []string
	algo    []string
	respond func(method, path string, query url.Values) (int, string)
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	query := req.URL.Query()
	var idVal url.Values = query

	if req.Method == "DELETE" {
		if req.Body != nil {
			bodyBytes, _ := io.ReadAll(req.Body)
			req.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))
			if parsed, err := url.ParseQuery(string(bodyBytes)); err == nil && len(parsed) > 0 {
				idVal = parsed
			}
		}
		m.mu.Lock()
		switch {
		case strings.HasSuffix(req.URL.Path, "/algoOrder"):
			m.algo = append(m.algo, idVal.Get("algoId"))
		case strings.HasSuffix(req.URL.Path, "/order"):
			m.legacy = append(m.legacy, idVal.Get("orderId"))
		}
		m.mu.Unlock()
	}

	status, body := m.respond(req.Method, req.URL.Path, query)
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Request:    req,
	}, nil
}
func (m *mockTransport) snapshot() (legacy, algo []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.legacy...), append([]string(nil), m.algo...)
}

func newMockTrader(t *testing.T, respond func(method, path string, query url.Values) (int, string)) (*FuturesTrader, *mockTransport) {
	t.Helper()
	transport := &mockTransport{respond: respond}
	client := futures.NewClient("key", "secret")
	client.HTTPClient = &http.Client{Transport: transport}
	return &FuturesTrader{client: client, cacheDuration: 0}, transport
}

func defaultRespond(method, path string, query url.Values) (int, string) {
	switch {
	case method == "GET" && strings.HasSuffix(path, "/positionRisk"):
		return 200, `[{"symbol":"BTCUSDT","positionAmt":"0.5","entryPrice":"50000","markPrice":"50500","unRealizedProfit":"0","liquidationPrice":"45000","leverage":"10","positionSide":"LONG"}]`
	case method == "POST" && strings.HasSuffix(path, "/leverage"):
		return 200, `{"leverage":10,"maxNotionalValue":"1000000","symbol":"BTCUSDT"}`
	case method == "GET" && strings.HasSuffix(path, "/exchangeInfo"):
		return 200, `{"symbols":[{"symbol":"BTCUSDT","status":"TRADING","filters":[{"filterType":"PRICE_FILTER","tickSize":"0.01"},{"filterType":"LOT_SIZE","stepSize":"0.001"}]}]}`
	case method == "GET" && strings.HasSuffix(path, "/ticker/price"):
		return 200, `[{"symbol":"BTCUSDT","price":"50000.00"}]`
	case method == "POST" && strings.HasSuffix(path, "/order"):
		return 200, `{"orderId":999,"symbol":"BTCUSDT","status":"FILLED","origQty":"0.010","executedQty":"0.010","avgPrice":"50000.00"}`
	case method == "GET" && strings.HasSuffix(path, "/openOrders"):
		return 200, `[]`
	case method == "GET" && strings.HasSuffix(path, "/openAlgoOrders"):
		return 200, `[]`
	case method == "DELETE" && strings.HasSuffix(path, "/order"):
		return 200, `{"orderId":1,"symbol":"BTCUSDT","status":"CANCELED"}`
	case method == "DELETE" && strings.HasSuffix(path, "/algoOrder"):
		return 200, `{"algoId":11,"symbol":"BTCUSDT","algoStatus":"CANCELED"}`
	default:
		return 404, fmt.Sprintf(`{"code":-1,"msg":"unhandled %s %s"}`, method, path)
	}
}

func testLegacyID(timestamp string) string {
	return futuresBrokerPrefix + timestamp + "abcdef12"
}

func testOpenOrder(id int, clientID, orderType, side, posSide string) map[string]interface{} {
	return map[string]interface{}{
		"orderId": id, "clientOrderId": clientID, "symbol": "BTCUSDT",
		"type": orderType, "side": side, "positionSide": posSide,
		"origQty": "0.01", "status": "NEW",
	}
}

func testAlgoOrder(id int, clientID, orderType, side, posSide string) map[string]interface{} {
	return map[string]interface{}{
		"algoId": id, "clientAlgoId": clientID, "symbol": "BTCUSDT",
		"orderType": orderType, "side": side, "positionSide": posSide,
		"quantity": "0.01", "triggerPrice": "48000", "algoStatus": "NEW",
	}
}

func marshalOrders(orders []map[string]interface{}) string {
	if len(orders) == 0 {
		return "[]"
	}
	var b strings.Builder
	b.WriteByte('[')
	for i, o := range orders {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(marshalOne(o))
	}
	b.WriteByte(']')
	return b.String()
}

func marshalOne(o map[string]interface{}) string {
	var parts []string
	for k, v := range o {
		switch val := v.(type) {
		case string:
			parts = append(parts, fmt.Sprintf(`%q:%q`, k, val))
		case int:
			parts = append(parts, fmt.Sprintf(`%q:%d`, k, val))
		default:
			parts = append(parts, fmt.Sprintf(`%q:%v`, k, val))
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func TestOpenPreservesUnrelatedOpenOrders(t *testing.T) {
	longID := testLegacyID("012345678901") // leading-zero timestamp, shorter than 13 digits
	shortID := testLegacyID("1234567890123")
	gridID := testLegacyID("1234567890124")
	executionID := futuresBrokerPrefix + "AbCdEfGhIjKlMnOpQrStUv" // 32 chars

	openOrders := []map[string]interface{}{
		testOpenOrder(1, longID, "STOP_MARKET", "SELL", "LONG"),
		testOpenOrder(2, shortID, "STOP_MARKET", "BUY", "SHORT"),
		testOpenOrder(7, gridID, "LIMIT", "BUY", "LONG"),
		testOpenOrder(8, "manual-order", "STOP_MARKET", "SELL", "LONG"),
		testOpenOrder(9, executionID, "STOP_MARKET", "SELL", "LONG"),
	}
	algoOrders := []map[string]interface{}{
		testAlgoOrder(11, longID, "STOP_MARKET", "SELL", "LONG"),
		testAlgoOrder(12, shortID, "STOP_MARKET", "BUY", "SHORT"),
		testAlgoOrder(17, executionID, "STOP_MARKET", "SELL", "LONG"),
	}

	cases := []struct {
		name       string
		call       func(*FuturesTrader) (map[string]interface{}, error)
		wantLegacy string
		wantAlgo   string
	}{
		{
			name:       "OpenLong preserves opposite-side, grid, manual and Frontier orders",
			call:       func(tr *FuturesTrader) (map[string]interface{}, error) { return tr.OpenLong("BTCUSDT", 0.01, 10) },
			wantLegacy: "1",
			wantAlgo:   "11",
		},
		{
			name:       "OpenShort preserves opposite-side, grid, manual and Frontier orders",
			call:       func(tr *FuturesTrader) (map[string]interface{}, error) { return tr.OpenShort("BTCUSDT", 0.01, 10) },
			wantLegacy: "2",
			wantAlgo:   "12",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			openJSON := marshalOrders(openOrders)
			algoJSON := marshalOrders(algoOrders)
			tr, transport := newMockTrader(t, func(method, path string, query url.Values) (int, string) {
				if method == "GET" && strings.HasSuffix(path, "/openOrders") {
					return 200, openJSON
				}
				if method == "GET" && strings.HasSuffix(path, "/openAlgoOrders") {
					return 200, algoJSON
				}
				return defaultRespond(method, path, query)
			})

			if _, err := tc.call(tr); err != nil {
				t.Fatalf("open failed: %v", err)
			}

			legacy, algo := transport.snapshot()
			if len(legacy) != 1 || legacy[0] != tc.wantLegacy {
				t.Fatalf("legacy cancellations = %v, want [%s]", legacy, tc.wantLegacy)
			}
			if len(algo) != 1 || algo[0] != tc.wantAlgo {
				t.Fatalf("algo cancellations = %v, want [%s]", algo, tc.wantAlgo)
			}
		})
	}
}

func TestCancelStaleProtectiveOrdersScopesByMode(t *testing.T) {
	longID := testLegacyID("012345678901")
	shortID := testLegacyID("1234567890123")
	gridID := testLegacyID("1234567890124")
	executionID := futuresBrokerPrefix + "AbCdEfGhIjKlMnOpQrStUv"

	hedgeOpen := []map[string]interface{}{
		testOpenOrder(1, longID, "STOP_MARKET", "SELL", "LONG"),
		testOpenOrder(2, shortID, "STOP_MARKET", "BUY", "SHORT"),
		testOpenOrder(7, gridID, "LIMIT", "BUY", "LONG"),
		testOpenOrder(8, "manual-order", "STOP_MARKET", "SELL", "LONG"),
		testOpenOrder(9, executionID, "STOP_MARKET", "SELL", "LONG"),
	}
	hedgeAlgo := []map[string]interface{}{
		testAlgoOrder(11, longID, "STOP_MARKET", "SELL", "LONG"),
		testAlgoOrder(12, shortID, "STOP_MARKET", "BUY", "SHORT"),
		testAlgoOrder(17, executionID, "STOP_MARKET", "SELL", "LONG"),
	}

	bothOpen := []map[string]interface{}{
		testOpenOrder(3, longID, "TAKE_PROFIT_MARKET", "SELL", "BOTH"),
		testOpenOrder(4, shortID, "STOP_MARKET", "BUY", "BOTH"),
		testOpenOrder(7, gridID, "LIMIT", "BUY", "BOTH"),
		testOpenOrder(9, executionID, "STOP_MARKET", "SELL", "BOTH"),
	}
	bothAlgo := []map[string]interface{}{
		testAlgoOrder(13, longID, "TAKE_PROFIT_MARKET", "SELL", "BOTH"),
		testAlgoOrder(14, shortID, "STOP_MARKET", "BUY", "BOTH"),
		testAlgoOrder(17, executionID, "STOP_MARKET", "SELL", "BOTH"),
	}

	emptyOpen := []map[string]interface{}{
		testOpenOrder(5, longID, "STOP_MARKET", "SELL", ""),
		testOpenOrder(6, shortID, "STOP_MARKET", "BUY", ""),
		testOpenOrder(9, executionID, "STOP_MARKET", "SELL", ""),
	}
	emptyAlgo := []map[string]interface{}{
		testAlgoOrder(15, longID, "STOP_MARKET", "SELL", ""),
		testAlgoOrder(16, shortID, "STOP_MARKET", "BUY", ""),
		testAlgoOrder(17, executionID, "STOP_MARKET", "SELL", ""),
	}

	cases := []struct {
		name         string
		openOrders   []map[string]interface{}
		algoOrders   []map[string]interface{}
		positionSide string
		wantLegacy   string
		wantAlgo     string
	}{
		{"hedge long", hedgeOpen, hedgeAlgo, "LONG", "1", "11"},
		{"hedge short", hedgeOpen, hedgeAlgo, "SHORT", "2", "12"},
		{"one-way BOTH long", bothOpen, bothAlgo, "LONG", "3", "13"},
		{"one-way BOTH short", bothOpen, bothAlgo, "SHORT", "4", "14"},
		{"one-way empty long", emptyOpen, emptyAlgo, "LONG", "5", "15"},
		{"one-way empty short", emptyOpen, emptyAlgo, "SHORT", "6", "16"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			openJSON := marshalOrders(tc.openOrders)
			algoJSON := marshalOrders(tc.algoOrders)
			tr, transport := newMockTrader(t, func(method, path string, query url.Values) (int, string) {
				if method == "GET" && strings.HasSuffix(path, "/openOrders") {
					return 200, openJSON
				}
				if method == "GET" && strings.HasSuffix(path, "/openAlgoOrders") {
					return 200, algoJSON
				}
				return defaultRespond(method, path, query)
			})

			if err := tr.cancelStaleProtectiveOrders("BTCUSDT", tc.positionSide); err != nil {
				t.Fatalf("cancel failed: %v", err)
			}

			legacy, algo := transport.snapshot()
			if len(legacy) != 1 || legacy[0] != tc.wantLegacy {
				t.Fatalf("legacy cancellations = %v, want [%s]", legacy, tc.wantLegacy)
			}
			if len(algo) != 1 || algo[0] != tc.wantAlgo {
				t.Fatalf("algo cancellations = %v, want [%s]", algo, tc.wantAlgo)
			}
		})
	}
}

func TestMatchesProtectionSide(t *testing.T) {
	cases := []struct {
		name         string
		posSide      futures.PositionSideType
		side         futures.SideType
		positionSide string
		want         bool
	}{
		{"hedge long closes", futures.PositionSideTypeLong, futures.SideTypeSell, "LONG", true},
		{"hedge long wrong side", futures.PositionSideTypeLong, futures.SideTypeBuy, "LONG", false},
		{"hedge short closes", futures.PositionSideTypeShort, futures.SideTypeBuy, "SHORT", true},
		{"hedge short wrong side", futures.PositionSideTypeShort, futures.SideTypeSell, "SHORT", false},
		{"one-way BOTH long closes", futures.PositionSideTypeBoth, futures.SideTypeSell, "LONG", true},
		{"one-way BOTH short closes", futures.PositionSideTypeBoth, futures.SideTypeBuy, "SHORT", true},
		{"one-way BOTH wrong for long", futures.PositionSideTypeBoth, futures.SideTypeBuy, "LONG", false},
		{"one-way BOTH wrong for short", futures.PositionSideTypeBoth, futures.SideTypeSell, "SHORT", false},
		{"one-way empty long closes", "", futures.SideTypeSell, "LONG", true},
		{"one-way empty short closes", "", futures.SideTypeBuy, "SHORT", true},
		{"one-way empty wrong for long", "", futures.SideTypeBuy, "LONG", false},
		{"one-way empty wrong for short", "", futures.SideTypeSell, "SHORT", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchesProtectionSide(tc.posSide, tc.side, tc.positionSide); got != tc.want {
				t.Fatalf("matchesProtectionSide(%q, %q, %q) = %v, want %v",
					tc.posSide, tc.side, tc.positionSide, got, tc.want)
			}
		})
	}
}

func TestCancelStaleProtectiveOrdersReportsFailures(t *testing.T) {
	longID := testLegacyID("1234567890123")
	openJSON := marshalOrders([]map[string]interface{}{testOpenOrder(1, longID, "STOP_MARKET", "SELL", "LONG")})
	algoJSON := marshalOrders([]map[string]interface{}{testAlgoOrder(11, longID, "STOP_MARKET", "SELL", "LONG")})

	t.Run("list failure does not skip algo cleanup", func(t *testing.T) {
		tr, transport := newMockTrader(t, func(method, path string, query url.Values) (int, string) {
			if method == "GET" && strings.HasSuffix(path, "/openOrders") {
				return 500, `{"code":-1000,"msg":"boom"}`
			}
			if method == "GET" && strings.HasSuffix(path, "/openAlgoOrders") {
				return 200, algoJSON
			}
			return defaultRespond(method, path, query)
		})

		err := tr.cancelStaleProtectiveOrders("BTCUSDT", "LONG")
		if err == nil {
			t.Fatal("expected joined error from failed open-order listing")
		}
		legacy, algo := transport.snapshot()
		if len(legacy) != 0 {
			t.Fatalf("legacy cancellations = %v, want none", legacy)
		}
		if len(algo) != 1 || algo[0] != "11" {
			t.Fatalf("algo cancellations = %v, want [11]", algo)
		}
	})

	t.Run("cancel failure is surfaced and algo cleanup continues", func(t *testing.T) {
		tr, transport := newMockTrader(t, func(method, path string, query url.Values) (int, string) {
			if method == "GET" && strings.HasSuffix(path, "/openOrders") {
				return 200, openJSON
			}
			if method == "GET" && strings.HasSuffix(path, "/openAlgoOrders") {
				return 200, algoJSON
			}
			if method == "DELETE" && strings.HasSuffix(path, "/order") {
				return 500, `{"code":-1000,"msg":"cancel failed"}`
			}
			return defaultRespond(method, path, query)
		})

		err := tr.cancelStaleProtectiveOrders("BTCUSDT", "LONG")
		if err == nil {
			t.Fatal("expected joined error from failed legacy cancel")
		}
		legacy, algo := transport.snapshot()
		if len(legacy) != 1 || legacy[0] != "1" {
			t.Fatalf("legacy cancel attempts = %v, want [1]", legacy)
		}
		if len(algo) != 1 || algo[0] != "11" {
			t.Fatalf("algo cancellations = %v, want [11]", algo)
		}
	})
}

func TestLegacyOwnershipHeuristicMatchesGetBrOrderID(t *testing.T) {
	for i := 0; i < 1000; i++ {
		id := getBrOrderID()
		if len(id) > 31 {
			t.Fatalf("getBrOrderID produced %d chars: %q", len(id), id)
		}
		if !isLegacyOwnedProtectiveOrder(id) {
			t.Fatalf("isLegacyOwnedProtectiveOrder rejected getBrOrderID output: %q", id)
		}
	}

	leadingZero := futuresBrokerPrefix + "012345678901" + "abcdef12"
	if !isLegacyOwnedProtectiveOrder(leadingZero) {
		t.Fatalf("leading-zero timestamp legacy ID rejected: %q", leadingZero)
	}

	tr := &FuturesTrader{}
	execID, err := tr.RouteClientID("00112233445566778899aabbccddeeff")
	if err != nil {
		t.Fatalf("RouteClientID failed: %v", err)
	}
	if len(execID) != 32 {
		t.Fatalf("RouteClientID length = %d, want 32: %q", len(execID), execID)
	}
	if isLegacyOwnedProtectiveOrder(execID) {
		t.Fatalf("execution RouteClientID must not be treated as legacy ownership: %q", execID)
	}
}
