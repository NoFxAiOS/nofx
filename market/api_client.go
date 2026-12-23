package market

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"nofx/hook"
	"strconv"
	"time"
)

const (
	baseURL = "https://fapi.binance.com"
)

type APIClient struct {
	client *http.Client
}

func NewAPIClient() *APIClient {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	hookRes := hook.HookExec[hook.SetHttpClientResult](hook.SET_HTTP_CLIENT, client)
	if hookRes != nil && hookRes.Error() == nil {
		log.Printf("Using HTTP client set by Hook")
		client = hookRes.GetResult()
	}

	return &APIClient{
		client: client,
	}
}

func (c *APIClient) GetExchangeInfo() (*ExchangeInfo, error) {
	url := fmt.Sprintf("%s/fapi/v1/exchangeInfo", baseURL)
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var exchangeInfo ExchangeInfo
	err = json.Unmarshal(body, &exchangeInfo)
	if err != nil {
		return nil, err
	}

	return &exchangeInfo, nil
}

func (c *APIClient) GetKlines(symbol, interval string, limit int) ([]Kline, error) {
	url := fmt.Sprintf("%s/fapi/v1/klines", baseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("symbol", symbol)
	q.Add("interval", interval)
	q.Add("limit", strconv.Itoa(limit))
	req.URL.RawQuery = q.Encode()

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var klineResponses []KlineResponse
	err = json.Unmarshal(body, &klineResponses)
	if err != nil {
		log.Printf("Failed to get K-line data, response content: %s", string(body))
		return nil, err
	}

	var klines []Kline
	for _, kr := range klineResponses {
		kline, err := parseKline(kr)
		if err != nil {
			log.Printf("Failed to parse K-line data: %v", err)
			continue
		}
		klines = append(klines, kline)
	}

	return klines, nil
}

func parseKline(kr KlineResponse) (Kline, error) {
	var kline Kline

	if len(kr) < 11 {
		return kline, fmt.Errorf("invalid kline data")
	}

	// Parse each field
	var err error
	kline.OpenTime = int64(kr[0].(float64))
	if kline.Open, err = strconv.ParseFloat(kr[1].(string), 64); err != nil {
		return kline, fmt.Errorf("parse kline open: %w", err)
	}
	if kline.High, err = strconv.ParseFloat(kr[2].(string), 64); err != nil {
		return kline, fmt.Errorf("parse kline high: %w", err)
	}
	if kline.Low, err = strconv.ParseFloat(kr[3].(string), 64); err != nil {
		return kline, fmt.Errorf("parse kline low: %w", err)
	}
	if kline.Close, err = strconv.ParseFloat(kr[4].(string), 64); err != nil {
		return kline, fmt.Errorf("parse kline close: %w", err)
	}
	if kline.Volume, err = strconv.ParseFloat(kr[5].(string), 64); err != nil {
		return kline, fmt.Errorf("parse kline volume: %w", err)
	}
	kline.CloseTime = int64(kr[6].(float64))
	if kline.QuoteVolume, err = strconv.ParseFloat(kr[7].(string), 64); err != nil {
		return kline, fmt.Errorf("parse kline quoteVolume: %w", err)
	}
	kline.Trades = int(kr[8].(float64))
	if kline.TakerBuyBaseVolume, err = strconv.ParseFloat(kr[9].(string), 64); err != nil {
		return kline, fmt.Errorf("parse kline takerBuyBaseVolume: %w", err)
	}
	if kline.TakerBuyQuoteVolume, err = strconv.ParseFloat(kr[10].(string), 64); err != nil {
		return kline, fmt.Errorf("parse kline takerBuyQuoteVolume: %w", err)
	}

	return kline, nil
}

func (c *APIClient) GetCurrentPrice(symbol string) (float64, error) {
	url := fmt.Sprintf("%s/fapi/v1/ticker/price", baseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, err
	}

	q := req.URL.Query()
	q.Add("symbol", symbol)
	req.URL.RawQuery = q.Encode()

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	var ticker PriceTicker
	err = json.Unmarshal(body, &ticker)
	if err != nil {
		return 0, err
	}

	price, err := strconv.ParseFloat(ticker.Price, 64)
	if err != nil {
		return 0, err
	}

	return price, nil
}
