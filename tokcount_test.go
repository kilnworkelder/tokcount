package tokcount

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestCountCl100k(t *testing.T) {
	c, err := New("gpt-4-turbo", "cl100k_base")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Count("tiktoken is great!"); got != 6 {
		t.Fatalf("tokens = %d, want 6", got)
	}
	if got := c.Count(""); got != 0 {
		t.Fatalf("empty tokens = %d, want 0", got)
	}
}

func TestUsageUnicode(t *testing.T) {
	c, err := New("gpt-4-turbo", "cl100k_base")
	if err != nil {
		t.Fatal(err)
	}
	u := c.Usage("héllo", 0, nil)
	if u.Chars != 5 {
		t.Errorf("chars = %d, want 5", u.Chars)
	}
	if u.Bytes != 6 {
		t.Errorf("bytes = %d, want 6", u.Bytes)
	}
	if u.Tokens == 0 {
		t.Error("tokens = 0")
	}
}

func TestUnknownModel(t *testing.T) {
	if _, err := New("definitely-not-a-model", ""); err == nil {
		t.Fatal("expected an error")
	}
}

func TestEncodingOverride(t *testing.T) {
	c, err := New("gpt-4o", "cl100k_base")
	if err != nil {
		t.Fatal(err)
	}
	if c.Encoding != "cl100k_base" {
		t.Errorf("encoding = %s", c.Encoding)
	}
	if c.Approx {
		t.Error("OpenAI models should not be approximate")
	}
}

func TestApproxModel(t *testing.T) {
	c, err := New("claude-sonnet-4", "")
	if err != nil {
		t.Fatal(err)
	}
	if !c.Approx {
		t.Error("claude-sonnet-4 should be approximate")
	}
	if c.Encoding != "cl100k_base" {
		t.Errorf("encoding = %s", c.Encoding)
	}
}

func TestPrefixLookup(t *testing.T) {
	for id, want := range map[string]string{
		"gpt-4o-mini-2024-07-18": "gpt-4o-mini",
		"gpt-4o-2024-08-06":      "gpt-4o",
		"o3-mini-2025-01-31":     "o3-mini",
		"GPT-4.1-MINI":           "gpt-4.1-mini",
	} {
		m, ok := LookupModel(id)
		if !ok || m.ID != want {
			t.Errorf("LookupModel(%q) = %q, %v; want %q", id, m.ID, ok, want)
		}
	}
}

func TestModelCost(t *testing.T) {
	m := Model{InputPerM: 0.15, OutputPerM: 0.60}
	in, out, total := m.Cost(1_000_000, 500_000)
	if !near(in, 0.15) || !near(out, 0.30) || !near(total, 0.45) {
		t.Fatalf("cost = %v, %v, %v", in, out, total)
	}
}

func TestUsagePricingOverride(t *testing.T) {
	c, err := New("gpt-4-turbo", "cl100k_base")
	if err != nil {
		t.Fatal(err)
	}
	p := Pricing{InputPerM: 1_000_000, OutputPerM: 2_000_000}
	u := c.Usage("tiktoken is great!", 3, &p)
	if u.Tokens != 6 {
		t.Fatalf("tokens = %d", u.Tokens)
	}
	if !near(u.InputCostUSD, 6) || !near(u.OutputCostUSD, 6) || !near(u.TotalCostUSD, 12) {
		t.Fatalf("cost = %v, %v, %v", u.InputCostUSD, u.OutputCostUSD, u.TotalCostUSD)
	}
	if !u.CostKnown {
		t.Error("CostKnown = false")
	}
}

func TestUsageModelPricing(t *testing.T) {
	c, err := New("gpt-4o-mini", "")
	if err != nil {
		t.Fatal(err)
	}
	u := c.Usage("hello", 10, nil)
	if !u.CostKnown {
		t.Fatal("CostKnown = false")
	}
	want := float64(u.Tokens) * 0.15 / 1_000_000
	if !near(u.InputCostUSD, want) {
		t.Errorf("input cost = %v, want %v", u.InputCostUSD, want)
	}
}

func TestUnsupportedEncoding(t *testing.T) {
	if _, err := New("gpt-4o", "bogus_base"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestEncodings(t *testing.T) {
	names := map[string]bool{}
	for _, e := range Encodings() {
		names[e.Name] = true
	}
	for _, want := range []string{"o200k_base", "cl100k_base", "p50k_base", "r50k_base"} {
		if !names[want] {
			t.Errorf("missing encoding %s", want)
		}
	}
}

func TestRegistryIsConsistent(t *testing.T) {
	for _, m := range Models() {
		if !isSupportedEncoding(m.Encoding) {
			t.Errorf("%s uses unsupported encoding %s", m.ID, m.Encoding)
		}
		if m.InputPerM < 0 || m.OutputPerM < 0 {
			t.Errorf("%s has negative price", m.ID)
		}
	}
}
