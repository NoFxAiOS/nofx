package kernel

import (
	"strings"
	"testing"
)

func TestExtractDecisions_ValidWithTildeAndThousandSeparator(t *testing.T) {
	// Test case from the issue: valid decision with ~ and 1,250 inside reasoning
	response := `[{"symbol":"BTCUSDT","action":"wait","reasoning":"price near ~67,500 resistance, volume 1,250 rising"}]`

	decisions, err := extractDecisions(response)
	if err != nil {
		t.Fatalf("extractDecisions() should accept ~ and thousand separators in string values, got error: %v", err)
	}

	if len(decisions) != 1 {
		t.Fatalf("Expected 1 decision, got %d", len(decisions))
	}

	if decisions[0].Symbol != "BTCUSDT" {
		t.Errorf("Expected symbol BTCUSDT, got %s", decisions[0].Symbol)
	}

	if decisions[0].Action != "wait" {
		t.Errorf("Expected action wait, got %s", decisions[0].Action)
	}

	if !strings.Contains(decisions[0].Reasoning, "~67,500") {
		t.Errorf("Expected reasoning to contain ~67,500, got %s", decisions[0].Reasoning)
	}

	if !strings.Contains(decisions[0].Reasoning, "1,250") {
		t.Errorf("Expected reasoning to contain 1,250, got %s", decisions[0].Reasoning)
	}
}

func TestExtractDecisions_ValidPlainDecision(t *testing.T) {
	response := `[{"symbol":"ETHUSDT","action":"open_long","leverage":5,"position_size_usd":500,"stop_loss":4000,"take_profit":4500,"reasoning":"bullish momentum"}]`

	decisions, err := extractDecisions(response)
	if err != nil {
		t.Fatalf("extractDecisions() failed on valid plain decision: %v", err)
	}

	if len(decisions) != 1 {
		t.Fatalf("Expected 1 decision, got %d", len(decisions))
	}

	if decisions[0].Symbol != "ETHUSDT" {
		t.Errorf("Expected symbol ETHUSDT, got %s", decisions[0].Symbol)
	}

	if decisions[0].Action != "open_long" {
		t.Errorf("Expected action open_long, got %s", decisions[0].Action)
	}
}

func TestExtractDecisions_MalformedThousandSeparatorOutsideString(t *testing.T) {
	// Thousand separator in a numeric value (not in a string) should be rejected
	response := `[{"symbol":"BTCUSDT","action":"open_long","leverage":10,"position_size_usd":1,000,"stop_loss":90000,"take_profit":100000,"reasoning":"test"}]`

	_, err := extractDecisions(response)
	if err == nil {
		t.Fatal("extractDecisions() should reject thousand separator in numeric literal outside strings")
	}

	if !strings.Contains(err.Error(), "thousand separator") {
		t.Errorf("Expected error about thousand separator, got: %v", err)
	}
}

func TestExtractDecisions_TildeOutsideString(t *testing.T) {
	// Tilde in a numeric context (not in a string) should be rejected
	response := `[{"symbol":"BTCUSDT","action":"open_long","leverage":10,"position_size_usd":~1000,"stop_loss":90000,"take_profit":100000,"reasoning":"test"}]`

	_, err := extractDecisions(response)
	if err == nil {
		t.Fatal("extractDecisions() should reject ~ in numeric literal outside strings")
	}

	if !strings.Contains(err.Error(), "range symbol") {
		t.Errorf("Expected error about range symbol, got: %v", err)
	}
}

func TestExtractDecisions_DecisionTag(t *testing.T) {
	response := `<reasoning>
Some analysis here
</reasoning>
<decision>
[{"symbol":"SOLUSDT","action":"open_short","leverage":3,"position_size_usd":200,"stop_loss":150,"take_profit":100,"reasoning":"bearish signal"}]
</decision>`

	decisions, err := extractDecisions(response)
	if err != nil {
		t.Fatalf("extractDecisions() failed with <decision> tag: %v", err)
	}

	if len(decisions) != 1 {
		t.Fatalf("Expected 1 decision, got %d", len(decisions))
	}

	if decisions[0].Symbol != "SOLUSDT" {
		t.Errorf("Expected symbol SOLUSDT, got %s", decisions[0].Symbol)
	}

	if decisions[0].Action != "open_short" {
		t.Errorf("Expected action open_short, got %s", decisions[0].Action)
	}
}

func TestExtractDecisions_JSONFence(t *testing.T) {
	response := `Here is my analysis:

` + "```json" + `
[{"symbol":"XRPUSDT","action":"wait","reasoning":"waiting for breakout"}]
` + "```" + `

That's my decision.`

	decisions, err := extractDecisions(response)
	if err != nil {
		t.Fatalf("extractDecisions() failed with ```json fence: %v", err)
	}

	if len(decisions) != 1 {
		t.Fatalf("Expected 1 decision, got %d", len(decisions))
	}

	if decisions[0].Symbol != "XRPUSDT" {
		t.Errorf("Expected symbol XRPUSDT, got %s", decisions[0].Symbol)
	}
}

func TestExtractDecisions_SafeWaitFallback(t *testing.T) {
	// When no JSON array is present, should return safe-wait fallback
	response := `I think the market is uncertain today. Maybe we should wait for better conditions.`

	decisions, err := extractDecisions(response)
	if err != nil {
		t.Fatalf("extractDecisions() should not error on fallback: %v", err)
	}

	if len(decisions) != 1 {
		t.Fatalf("Expected 1 fallback decision, got %d", len(decisions))
	}

	if decisions[0].Symbol != "ALL" {
		t.Errorf("Expected fallback symbol ALL, got %s", decisions[0].Symbol)
	}

	if decisions[0].Action != "wait" {
		t.Errorf("Expected fallback action wait, got %s", decisions[0].Action)
	}

	if !strings.Contains(decisions[0].Reasoning, "didn't output structured JSON") {
		t.Errorf("Expected fallback reasoning message, got %s", decisions[0].Reasoning)
	}
}

func TestExtractDecisions_MultipleDecisions(t *testing.T) {
	response := `[
		{"symbol":"BTCUSDT","action":"open_long","leverage":5,"position_size_usd":500,"stop_loss":90000,"take_profit":100000,"reasoning":"bullish"},
		{"symbol":"ETHUSDT","action":"wait","reasoning":"uncertain"}
	]`

	decisions, err := extractDecisions(response)
	if err != nil {
		t.Fatalf("extractDecisions() failed on multiple decisions: %v", err)
	}

	if len(decisions) != 2 {
		t.Fatalf("Expected 2 decisions, got %d", len(decisions))
	}

	if decisions[0].Symbol != "BTCUSDT" {
		t.Errorf("Expected first symbol BTCUSDT, got %s", decisions[0].Symbol)
	}

	if decisions[1].Symbol != "ETHUSDT" {
		t.Errorf("Expected second symbol ETHUSDT, got %s", decisions[1].Symbol)
	}
}

func TestExtractDecisions_ComplexReasoningWithSpecialChars(t *testing.T) {
	// Test various special characters in reasoning that should be allowed
	response := `[{"symbol":"BTCUSDT","action":"wait","reasoning":"Price at ~67,500 with volume 1,250,000. Support at 65,000-66,000 range. RSI ~45, MACD showing divergence."}]`

	decisions, err := extractDecisions(response)
	if err != nil {
		t.Fatalf("extractDecisions() should accept special chars in reasoning: %v", err)
	}

	if len(decisions) != 1 {
		t.Fatalf("Expected 1 decision, got %d", len(decisions))
	}

	expected := "Price at ~67,500 with volume 1,250,000. Support at 65,000-66,000 range. RSI ~45, MACD showing divergence."
	if decisions[0].Reasoning != expected {
		t.Errorf("Reasoning mismatch.\nExpected: %s\nGot: %s", expected, decisions[0].Reasoning)
	}
}
