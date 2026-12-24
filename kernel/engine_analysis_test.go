package kernel

import (
	"strings"
	"testing"
)

// A valid decision whose reasoning mentions a range and a thousands separator
// in plain prose must not be rejected: those characters are inside a JSON
// string value, not part of a numeric literal.
func TestValidateJSONFormatAllowsRangeAndThousandsInsideStrings(t *testing.T) {
	jsonStr := `[{"symbol":"BTCUSDT","action":"wait","reasoning":"price near ~67,500 resistance, volume 1,250 rising"}]`

	if err := validateJSONFormat(jsonStr); err != nil {
		t.Fatalf("valid decision with ~ and 1,250 inside reasoning was rejected: %v", err)
	}
}

// Escaped quotes inside a string must not end the string state early, so a
// later "~" or "1,250" in the same reasoning is still treated as prose.
func TestValidateJSONFormatHandlesEscapedQuotesInsideStrings(t *testing.T) {
	jsonStr := `[{"symbol":"BTCUSDT","action":"wait","reasoning":"he said \"near ~67,500 and 1,250\" then left"}]`

	if err := validateJSONFormat(jsonStr); err != nil {
		t.Fatalf("valid decision with escaped quotes in reasoning was rejected: %v", err)
	}
}

func TestValidateJSONFormatRejectsMalformedNumbersOutsideStrings(t *testing.T) {
	tests := []struct {
		name    string
		jsonStr string
		wantErr string
	}{
		{
			name:    "thousand separator in numeric literal",
			jsonStr: `[{"symbol":"BTCUSDT","action":"open_long","leverage":1,000,"reasoning":"ok"}]`,
			wantErr: "thousand separator",
		},
		{
			name:    "range symbol in numeric literal",
			jsonStr: `[{"symbol":"BTCUSDT","action":"open_long","price":100~200,"reasoning":"ok"}]`,
			wantErr: "range symbol",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateJSONFormat(tt.jsonStr)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestExtractDecisionsPlainArray(t *testing.T) {
	response := `[{"symbol":"BTCUSDT","action":"wait","reasoning":"momentum is flat"}]`

	decisions, err := extractDecisions(response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	if decisions[0].Symbol != "BTCUSDT" || decisions[0].Action != "wait" || decisions[0].Reasoning != "momentum is flat" {
		t.Fatalf("unexpected decision: %+v", decisions[0])
	}
}

func TestExtractDecisionsRangeAndThousandsInsideReasoning(t *testing.T) {
	decisionJSON := `[{"symbol":"BTCUSDT","action":"wait","reasoning":"price near ~67,500 resistance, volume 1,250 rising"}]`

	tests := []struct {
		name     string
		response string
	}{
		{name: "plain JSON array", response: decisionJSON},
		{name: "decision tag", response: "Let me think about the trend.\n<decision>" + decisionJSON + "</decision>"},
		{name: "json code fence", response: "Here is my decision:\n```json\n" + decisionJSON + "\n```"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decisions, err := extractDecisions(tt.response)
			if err != nil {
				t.Fatalf("valid decision should parse, got error: %v", err)
			}
			if len(decisions) != 1 {
				t.Fatalf("expected 1 decision, got %d", len(decisions))
			}
			d := decisions[0]
			if d.Symbol != "BTCUSDT" || d.Action != "wait" {
				t.Fatalf("unexpected decision: %+v", d)
			}
			if !strings.Contains(d.Reasoning, "~67,500") || !strings.Contains(d.Reasoning, "1,250") {
				t.Fatalf("reasoning was not preserved: %q", d.Reasoning)
			}
		})
	}
}

func TestExtractDecisionsRejectsMalformedThousandSeparator(t *testing.T) {
	response := `[{"symbol":"BTCUSDT","action":"open_long","leverage":1,000,"reasoning":"ok"}]`

	_, err := extractDecisions(response)
	if err == nil {
		t.Fatal("expected malformed numeric literal with thousand separator to be rejected")
	}
	if !strings.Contains(err.Error(), "thousand separator") {
		t.Fatalf("expected thousand separator error, got: %v", err)
	}
}

func TestExtractDecisionsSafeWaitFallback(t *testing.T) {
	decisions, err := extractDecisions("I am not confident enough to produce a structured decision right now.")
	if err != nil {
		t.Fatalf("safe-wait fallback should not return an error, got: %v", err)
	}
	if len(decisions) != 1 {
		t.Fatalf("expected 1 fallback decision, got %d", len(decisions))
	}
	d := decisions[0]
	if d.Symbol != "ALL" || d.Action != "wait" {
		t.Fatalf("expected ALL/wait fallback, got %+v", d)
	}
	if !strings.Contains(d.Reasoning, "entering safe wait") {
		t.Fatalf("expected safe-wait reasoning, got %q", d.Reasoning)
	}
}
