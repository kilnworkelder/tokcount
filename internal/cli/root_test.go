package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func execute(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newRootCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return buf.String(), err
}

func TestModelsCommand(t *testing.T) {
	out, err := execute(t, "models")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"gpt-4o-mini", "claude-sonnet-4", "approximate tokenizer"} {
		if !strings.Contains(out, want) {
			t.Errorf("models output missing %q:\n%s", want, out)
		}
	}
}

func TestEncodingsCommand(t *testing.T) {
	out, err := execute(t, "encodings")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "o200k_base") {
		t.Errorf("encodings output = %s", out)
	}
}

func TestJSONText(t *testing.T) {
	out, err := execute(t, "--text", "tiktoken is great!", "--model", "gpt-4-turbo", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var r report
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if r.TotalTokens != 6 {
		t.Errorf("total tokens = %d, want 6", r.TotalTokens)
	}
	if r.Approximate {
		t.Error("gpt-4-turbo should be exact")
	}
	if r.Cost != nil {
		t.Error("cost should be omitted without --cost")
	}
}

func TestJSONCost(t *testing.T) {
	out, err := execute(t, "--text", "tiktoken is great!", "--model", "gpt-4-turbo",
		"--cost", "--output-tokens", "10", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var r report
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if r.Cost == nil {
		t.Fatal("cost is nil")
	}
	if r.Cost.OutputTokens != 10 {
		t.Errorf("output tokens = %d", r.Cost.OutputTokens)
	}
	if r.Cost.TotalUSD <= 0 {
		t.Errorf("total cost = %v", r.Cost.TotalUSD)
	}
	if len(r.Files) != 1 || r.Files[0].InputCostUSD == nil {
		t.Error("per-file input cost missing")
	}
}

func TestApproximateFlag(t *testing.T) {
	out, err := execute(t, "--text", "hello", "--model", "claude-sonnet-4", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var r report
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if !r.Approximate {
		t.Error("approximate = false, want true")
	}
}

func TestCostWithoutPricingFails(t *testing.T) {
	_, err := execute(t, "--text", "hi", "--model", "unknown-model", "--encoding", "cl100k_base", "--cost")
	if err == nil || !strings.Contains(err.Error(), "no pricing") {
		t.Fatalf("err = %v, want a no-pricing error", err)
	}
}

func TestTextAndFileConflict(t *testing.T) {
	_, err := execute(t, "--text", "hi", "somefile.txt")
	if err == nil || !strings.Contains(err.Error(), "cannot be combined") {
		t.Fatalf("err = %v", err)
	}
}

func TestHumanOutput(t *testing.T) {
	out, err := execute(t, "--text", "tiktoken is great!", "--model", "gpt-4-turbo",
		"--cost", "--output-tokens", "10")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"6 tokens", "$0.00006", "$0.0003", "total cost: $0.00036"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestMultipleFilesTable(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, []byte("tiktoken is great!"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := execute(t, a, b)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "total") || !strings.Contains(out, "a.txt") || !strings.Contains(out, "b.txt") {
		t.Errorf("table output:\n%s", out)
	}
}
