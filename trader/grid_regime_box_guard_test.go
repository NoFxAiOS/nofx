package trader

import (
	"math"
	"testing"

	"nofx/market"
)

func validBox() *market.BoxData {
	return &market.BoxData{
		ShortUpper: 100, ShortLower: 90,
		MidUpper: 110, MidLower: 80,
		LongUpper: 120, LongLower: 70,
	}
}

func TestValidBoxPrice(t *testing.T) {
	cases := []struct {
		price float64
		want  bool
	}{
		{100, true}, {0, false}, {-1, false},
		{math.NaN(), false}, {math.Inf(1), false}, {math.Inf(-1), false},
	}
	for _, c := range cases {
		if got := isValidBoxPrice(c.price); got != c.want {
			t.Errorf("isValidBoxPrice(%v) = %v, want %v", c.price, got, c.want)
		}
	}
}

func TestValidBoxTier(t *testing.T) {
	cases := []struct {
		name         string
		upper, lower float64
		want         bool
	}{
		{"valid", 110, 90, true},
		{"equal bounds", 100, 100, false},
		{"zero upper", 0, 90, false},
		{"zero lower", 110, 0, false},
		{"both zero", 0, 0, false},
		{"inverted", 90, 110, false},
		{"negative", -1, -2, false},
		{"nan upper", math.NaN(), 90, false},
		{"inf upper", math.Inf(1), 90, false},
		{"inf lower", 110, math.Inf(-1), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := validBoxTier(c.upper, c.lower); got != c.want {
				t.Fatalf("validBoxTier(%v, %v) = %v, want %v", c.upper, c.lower, got, c.want)
			}
		})
	}
}

// Regression tests for issue #1669: malformed or uninitialized box data must
// never produce a false breakout, while valid breakouts keep working.
func TestDetectBoxBreakoutInvalidData(t *testing.T) {
	cases := []struct {
		name string
		box  *market.BoxData
	}{
		{"nil box", nil},
		{"zero price", &market.BoxData{ShortUpper: 100, ShortLower: 90, CurrentPrice: 0}},
		{"negative price", &market.BoxData{ShortUpper: 100, ShortLower: 90, CurrentPrice: -5}},
		{"nan price", &market.BoxData{ShortUpper: 100, ShortLower: 90, CurrentPrice: math.NaN()}},
		{"inf price", &market.BoxData{ShortUpper: 100, ShortLower: 90, CurrentPrice: math.Inf(1)}},
		{"zero bounds", &market.BoxData{CurrentPrice: 100}},
		{"inverted bounds", &market.BoxData{ShortUpper: 90, ShortLower: 110, MidUpper: 80, MidLower: 120, LongUpper: 70, LongLower: 130, CurrentPrice: 100}},
		{"equal bounds far from price", &market.BoxData{ShortUpper: 95, ShortLower: 95, MidUpper: 95, MidLower: 95, LongUpper: 95, LongLower: 95, CurrentPrice: 120}},
		{"nan bounds", &market.BoxData{ShortUpper: math.NaN(), ShortLower: 90, MidUpper: math.Inf(1), MidLower: 80, LongUpper: 120, LongLower: math.NaN(), CurrentPrice: 100}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			level, dir := detectBoxBreakout(c.box)
			if level != market.BreakoutNone || dir != "" {
				t.Fatalf("detectBoxBreakout = (%v, %q), want (BreakoutNone, \"\")", level, dir)
			}
		})
	}
}

func TestDetectBoxBreakoutPartialInvalidTier(t *testing.T) {
	box := &market.BoxData{
		ShortUpper: 100, ShortLower: 90,
		MidUpper: 105, MidLower: 85,
		LongUpper: 0, LongLower: 0,
		CurrentPrice: 95,
	}
	if level, dir := detectBoxBreakout(box); level != market.BreakoutNone || dir != "" {
		t.Fatalf("partial uninitialized long box triggered breakout: (%v, %q)", level, dir)
	}
	box.CurrentPrice = 101
	if level, dir := detectBoxBreakout(box); level != market.BreakoutShort || dir != "up" {
		t.Fatalf("valid short breakout lost when long tier is invalid: (%v, %q)", level, dir)
	}
}

func TestDetectBoxBreakoutValidBehaviorUnchanged(t *testing.T) {
	cases := []struct {
		name      string
		price     float64
		wantLevel market.BreakoutLevel
		wantDir   string
	}{
		{"long up", 121, market.BreakoutLong, "up"},
		{"long down", 69, market.BreakoutLong, "down"},
		{"mid up", 115, market.BreakoutMid, "up"},
		{"mid down", 75, market.BreakoutMid, "down"},
		{"short up", 101, market.BreakoutShort, "up"},
		{"short down", 89, market.BreakoutShort, "down"},
		{"inside boxes", 95, market.BreakoutNone, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			box := validBox()
			box.CurrentPrice = c.price
			level, dir := detectBoxBreakout(box)
			if level != c.wantLevel || dir != c.wantDir {
				t.Fatalf("detectBoxBreakout(price=%v) = (%v, %q), want (%v, %q)", c.price, level, dir, c.wantLevel, c.wantDir)
			}
		})
	}
}

func TestRecoveryGuardsRejectInvalidData(t *testing.T) {
	invalid := []*market.BoxData{
		nil,
		{CurrentPrice: 0, ShortLower: 0, ShortUpper: 0},
		{CurrentPrice: 95, ShortLower: 100, ShortUpper: 90},
		{CurrentPrice: math.NaN(), ShortLower: 90, ShortUpper: 100},
		{CurrentPrice: math.Inf(1), ShortLower: 90, ShortUpper: 100},
		{CurrentPrice: 95, ShortLower: math.NaN(), ShortUpper: 100},
		{CurrentPrice: 95, ShortLower: 90, ShortUpper: math.Inf(1)},
	}
	for i, box := range invalid {
		for _, dir := range []market.GridDirection{market.GridDirectionLong, market.GridDirectionShort} {
			price := 95.0
			if box != nil {
				price = box.CurrentPrice
			}
			if got := determineRecoveryDirection(price, box, dir); got != dir {
				t.Errorf("case %d: determineRecoveryDirection returned %v, want %v", i, got, dir)
			}
			if shouldRecoverDirection(box, dir) {
				t.Errorf("case %d: shouldRecoverDirection returned true for invalid box", i)
			}
		}
	}

	valid := &market.BoxData{CurrentPrice: 95, ShortLower: 90, ShortUpper: 100}
	if !shouldRecoverDirection(valid, market.GridDirectionLong) {
		t.Fatal("shouldRecoverDirection rejected a valid box")
	}
	if got := determineRecoveryDirection(95, valid, market.GridDirectionLong); got != market.GridDirectionLongBias {
		t.Fatalf("valid recovery returned %v, want %v", got, market.GridDirectionLongBias)
	}
}
