package tokcount

import "strings"

// Model describes a model's tokenizer and list prices.
type Model struct {
	// ID is the canonical model name.
	ID string
	// Encoding is the tokenizer used for this model.
	Encoding string
	// InputPerM and OutputPerM are USD per one million tokens.
	InputPerM  float64
	OutputPerM float64
	// Approx is true when Encoding only approximates the model's real
	// tokenizer (Anthropic and Gemini models).
	Approx bool
	// Note is optional extra context shown by `tokcount models`.
	Note string
}

// Priced reports whether the model has list prices.
func (m Model) Priced() bool { return m.InputPerM > 0 || m.OutputPerM > 0 }

// Cost returns input, output, and total cost for the given token counts.
func (m Model) Cost(inputTokens, outputTokens int) (input, output, total float64) {
	return cost(m.InputPerM, m.OutputPerM, inputTokens, outputTokens)
}

// registry is intentionally small and easy to edit. Prices are USD per one
// million tokens and are illustrative: verify them with the provider before
// relying on an estimate. Last reviewed 2026-11.
var registry = []Model{
	// OpenAI — exact tokenizers.
	{ID: "gpt-4o-mini", Encoding: "o200k_base", InputPerM: 0.15, OutputPerM: 0.60},
	{ID: "gpt-4o", Encoding: "o200k_base", InputPerM: 2.50, OutputPerM: 10.00},
	{ID: "gpt-4.1", Encoding: "o200k_base", InputPerM: 2.00, OutputPerM: 8.00},
	{ID: "gpt-4.1-mini", Encoding: "o200k_base", InputPerM: 0.40, OutputPerM: 1.60},
	{ID: "gpt-4.1-nano", Encoding: "o200k_base", InputPerM: 0.10, OutputPerM: 0.40},
	{ID: "o3", Encoding: "o200k_base", InputPerM: 2.00, OutputPerM: 8.00},
	{ID: "o3-mini", Encoding: "o200k_base", InputPerM: 1.10, OutputPerM: 4.40},
	{ID: "o4-mini", Encoding: "o200k_base", InputPerM: 1.10, OutputPerM: 4.40},
	{ID: "o1", Encoding: "o200k_base", InputPerM: 15.00, OutputPerM: 60.00},
	{ID: "o1-mini", Encoding: "o200k_base", InputPerM: 1.10, OutputPerM: 4.40},
	{ID: "gpt-4-turbo", Encoding: "cl100k_base", InputPerM: 10.00, OutputPerM: 30.00},
	{ID: "gpt-3.5-turbo", Encoding: "cl100k_base", InputPerM: 0.50, OutputPerM: 1.50},
	{ID: "text-embedding-3-small", Encoding: "cl100k_base", InputPerM: 0.02,
		Note: "embeddings have no output tokens"},
	{ID: "text-embedding-3-large", Encoding: "cl100k_base", InputPerM: 0.13,
		Note: "embeddings have no output tokens"},

	// Anthropic — approximate tokenizer, exact list prices.
	{ID: "claude-sonnet-4", Encoding: "cl100k_base", InputPerM: 3.00, OutputPerM: 15.00, Approx: true},
	{ID: "claude-opus-4", Encoding: "cl100k_base", InputPerM: 15.00, OutputPerM: 75.00, Approx: true},
	{ID: "claude-3-7-sonnet", Encoding: "cl100k_base", InputPerM: 3.00, OutputPerM: 15.00, Approx: true},
	{ID: "claude-3-5-haiku", Encoding: "cl100k_base", InputPerM: 0.80, OutputPerM: 4.00, Approx: true},

	// Google — approximate tokenizer, exact list prices.
	{ID: "gemini-2.5-pro", Encoding: "cl100k_base", InputPerM: 1.25, OutputPerM: 10.00, Approx: true},
	{ID: "gemini-2.5-flash", Encoding: "cl100k_base", InputPerM: 0.30, OutputPerM: 2.50, Approx: true},
}

var modelIndex = func() map[string]Model {
	m := make(map[string]Model, len(registry))
	for _, model := range registry {
		m[model.ID] = model
	}
	return m
}()

// Models returns a copy of the built-in registry.
func Models() []Model {
	out := make([]Model, len(registry))
	copy(out, registry)
	return out
}

// LookupModel finds a model by exact ID, then by the longest matching
// prefix, so dated snapshots such as gpt-4o-mini-2024-07-18 resolve.
func LookupModel(id string) (Model, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	if m, ok := modelIndex[id]; ok {
		return m, true
	}
	var best Model
	found := false
	for _, m := range registry {
		if strings.HasPrefix(id, m.ID) && (!found || len(m.ID) > len(best.ID)) {
			best = m
			found = true
		}
	}
	return best, found
}
