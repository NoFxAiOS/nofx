package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"nofx/store"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAdanosCredentialNeverEntersSharedStrategyConfig(t *testing.T) {
	st, err := store.New(t.TempDir() + "/nofx.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	t.Setenv("ADANOS_API_KEY", "fixture-server-only")
	s := &Server{store: st}
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", c.GetHeader("X-Fixture-User")); c.Next() })
	router.POST("/strategies", s.handleCreateStrategy)
	router.GET("/public", s.handlePublicStrategies)
	router.POST("/strategies/:id/duplicate", s.handleDuplicateStrategy)
	request := func(method, path, user, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Fixture-User", user)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		return recorder
	}
	created := request(http.MethodPost, "/strategies", "owner", `{"name":"Fixture","is_public":true,"config_visible":true,"config":{"strategy_type":"ai_trading","ai_config":{"indicators":{"enable_adanos_sentiment":true,"adanos_api_key":"fixture-unshipped-config-key","adanos_source":"reddit_crypto"}}}}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create status %d", created.Code)
	}
	var id struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &id); err != nil {
		t.Fatal(err)
	}
	public := request(http.MethodGet, "/public", "", "")
	if public.Code != http.StatusOK {
		t.Fatalf("public status %d", public.Code)
	}
	if strings.Contains(public.Body.String(), "fixture-unshipped-config-key") || strings.Contains(public.Body.String(), "adanos_api_key") || strings.Contains(public.Body.String(), "fixture-server-only") {
		t.Error("public config exposed an Adanos credential")
	}
	duplicate := request(http.MethodPost, "/strategies/"+id.ID+"/duplicate", "owner", `{"name":"Duplicate"}`)
	if duplicate.Code != http.StatusOK {
		t.Fatalf("duplicate status %d", duplicate.Code)
	}
	var dupID struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(duplicate.Body.Bytes(), &dupID); err != nil {
		t.Fatal(err)
	}
	dup, err := st.Strategy().Get("owner", dupID.ID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(dup.Config, "adanos_api_key") {
		t.Error("duplicate persisted an Adanos credential")
	}
	denied := request(http.MethodPost, "/strategies/"+id.ID+"/duplicate", "other", `{"name":"Unauthorized"}`)
	if denied.Code == http.StatusOK {
		t.Error("cross-user duplicate unexpectedly allowed")
	}
	var listing struct {
		Strategies []struct {
			Config json.RawMessage `json:"config"`
		} `json:"strategies"`
	}
	if err := json.Unmarshal(public.Body.Bytes(), &listing); err != nil {
		t.Fatal(err)
	}
	if len(listing.Strategies) != 1 {
		t.Fatalf("public rows=%d", len(listing.Strategies))
	}
	copyBody, err := json.Marshal(map[string]any{"name": "Public copy", "config": listing.Strategies[0].Config})
	if err != nil {
		t.Fatal(err)
	}
	copyResponse := request(http.MethodPost, "/strategies", "other", string(copyBody))
	if copyResponse.Code != http.StatusOK {
		t.Fatalf("copy status %d", copyResponse.Code)
	}
	if err := json.Unmarshal(copyResponse.Body.Bytes(), &dupID); err != nil {
		t.Fatal(err)
	}
	copied, err := st.Strategy().Get("other", dupID.ID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(copied.Config, "adanos_api_key") {
		t.Error("public cross-user copy persisted an Adanos credential")
	}
}

func TestAdanosPartialUpdatePreservesTradingConfig(t *testing.T) {
	st, err := store.New(t.TempDir() + "/nofx.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	config := store.GetDefaultStrategyConfig("en")
	config.CoinSource.SourceType = "static"
	config.CoinSource.StaticCoins = []string{"xyz:AAPL"}
	config.CoinSource.ExcludedCoins = []string{"BTCUSDT"}
	config.Indicators.EnableEMA = true
	config.RiskControl.BTCETHMaxLeverage = 3
	config.RiskControl.AltcoinMaxLeverage = 5
	config.ClampLimits()
	strategy := &store.Strategy{ID: "fixture", UserID: "owner", Name: "Fixture", IsPublic: true, ConfigVisible: true}
	if err := strategy.SetConfig(&config); err != nil {
		t.Fatal(err)
	}
	if err := st.Strategy().Create(strategy); err != nil {
		t.Fatal(err)
	}
	want, err := strategy.ParseConfig()
	if err != nil {
		t.Fatal(err)
	}
	want.Indicators.EnableAdanosSentiment = true
	want.Indicators.AdanosSource = "reddit_stocks"
	want.Indicators.AdanosDays = 3
	want.Indicators.AdanosMaxSymbols = 2
	s := &Server{store: st}
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", "owner"); c.Next() })
	router.PUT("/strategies/:id", s.handleUpdateStrategy)
	req := httptest.NewRequest(http.MethodPut, "/strategies/fixture", strings.NewReader(`{"is_public":true,"config_visible":true,"config":{"ai_config":{"indicators":{"enable_adanos_sentiment":true,"adanos_source":"reddit_stocks","adanos_days":3,"adanos_max_symbols":2,"adanos_api_key":"fixture-must-drop"}}}}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("update status %d", recorder.Code)
	}
	updated, err := st.Strategy().Get("owner", "fixture")
	if err != nil {
		t.Fatal(err)
	}
	got, err := updated.ParseConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("optional update changed trading config: got=%+v want=%+v", got, want)
	}
	if !updated.IsPublic || !updated.ConfigVisible || strings.Contains(updated.Config, "adanos_api_key") {
		t.Fatal("optional update changed sharing or persisted credentials")
	}
}
