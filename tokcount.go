// Package tokcount counts LLM tokens offline and estimates request costs.
//
// Token counts are exact for OpenAI encodings (o200k_base, cl100k_base,
// p50k_base, r50k_base) because the BPE tables are embedded in the binary.
// Anthropic and Gemini models use cl100k_base as an approximation, which is
// reported through Counter.Approx.
package tokcount

import (
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/pkoukk/tiktoken-go"
	tiktoken_loader "github.com/pkoukk/tiktoken-go-loader"
)

// DefaultModel is used when no model is specified.
const DefaultModel = "gpt-4o-mini"

func init() {
	// Never touch the network at runtime: the loader embeds all four BPE
	// tables in the binary.
	tiktoken.SetBpeLoader(tiktoken_loader.NewOfflineLoader())
}

// EncodingInfo describes an embedded encoding.
type EncodingInfo struct {
	Name        string
	Description string
}

var encodingInfo = []EncodingInfo{
	{"o200k_base", "GPT-4o, GPT-4.1, o-series"},
	{"cl100k_base", "GPT-4, GPT-3.5, embeddings"},
	{"p50k_base", "legacy GPT-3"},
	{"r50k_base", "legacy GPT-3"},
}

// Encodings returns the embedded encodings in preference order.
func Encodings() []EncodingInfo {
	out := make([]EncodingInfo, len(encodingInfo))
	copy(out, encodingInfo)
	return out
}

func encodingNames() []string {
	out := make([]string, len(encodingInfo))
	for i, e := range encodingInfo {
		out[i] = e.Name
	}
	return out
}

func isSupportedEncoding(name string) bool {
	for _, e := range encodingInfo {
		if e.Name == name {
			return true
		}
	}
	return false
}

var (
	encMu    sync.Mutex
	encCache = make(map[string]*tiktoken.Tiktoken)
)

func loadEncoding(name string) (*tiktoken.Tiktoken, error) {
	encMu.Lock()
	defer encMu.Unlock()
	if enc, ok := encCache[name]; ok {
		return enc, nil
	}
	enc, err := tiktoken.GetEncoding(name)
	if err != nil {
		return nil, err
	}
	encCache[name] = enc
	return enc, nil
}

// Pricing overrides model prices. Values are USD per one million tokens.
type Pricing struct {
	InputPerM  float64
	OutputPerM float64
}

// Usage is the result of counting one input.
type Usage struct {
	Tokens        int
	Chars         int
	Bytes         int
	OutputTokens  int
	InputCostUSD  float64
	OutputCostUSD float64
	TotalCostUSD  float64
	CostKnown     bool
	Approx        bool
}

// Counter counts tokens for one model/encoding pair.
type Counter struct {
	// Model is the resolved model, including its prices.
	Model Model
	// Encoding is the resolved tokenizer encoding.
	Encoding string
	// Approx reports that the encoding is only an approximation of the
	// model's real tokenizer.
	Approx bool

	enc *tiktoken.Tiktoken
}

// New resolves modelID and encoding and loads the tokenizer.
//
// If encoding is empty the model's encoding is used. Unknown model IDs are
// accepted when they match a tokenizer known to tiktoken or when encoding is
// supplied; in that case no pricing information is available.
func New(modelID, encoding string) (*Counter, error) {
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		modelID = DefaultModel
	}
	encName := strings.ToLower(strings.TrimSpace(encoding))

	m, known := LookupModel(modelID)
	approx := false
	switch {
	case known:
		if encName == "" {
			encName = m.Encoding
		}
		approx = m.Approx
	case encName == "":
		e, ok := encodingForModel(modelID)
		if !ok {
			return nil, fmt.Errorf("unknown model %q: pass --encoding or run `tokcount models`", modelID)
		}
		encName = e
		m = Model{ID: modelID, Encoding: e}
	default:
		m = Model{ID: modelID, Encoding: encName}
	}
	if !isSupportedEncoding(encName) {
		return nil, fmt.Errorf("unsupported encoding %q (want %s)",
			encName, strings.Join(encodingNames(), ", "))
	}
	enc, err := loadEncoding(encName)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", encName, err)
	}
	return &Counter{Model: m, Encoding: encName, Approx: approx, enc: enc}, nil
}

// encodingForModel consults tiktoken's built-in model map, preferring the
// longest matching prefix.
func encodingForModel(model string) (string, bool) {
	if e, ok := tiktoken.MODEL_TO_ENCODING[model]; ok {
		return e, true
	}
	bestPrefix := ""
	best := ""
	for prefix, e := range tiktoken.MODEL_PREFIX_TO_ENCODING {
		if strings.HasPrefix(model, prefix) && len(prefix) > len(bestPrefix) {
			bestPrefix = prefix
			best = e
		}
	}
	if bestPrefix == "" {
		return "", false
	}
	return best, true
}

// Count returns the number of tokens in text.
func (c *Counter) Count(text string) int {
	return len(c.enc.Encode(text, nil, nil))
}

// Usage counts text and, when pricing is available, estimates costs.
// outputTokens is the hypothetical completion length. A non-nil pricing
// argument always enables cost output, even when both values are zero.
func (c *Counter) Usage(text string, outputTokens int, pricing *Pricing) Usage {
	tokens := c.Count(text)
	u := Usage{
		Tokens:       tokens,
		Chars:        utf8.RuneCountInString(text),
		Bytes:        len(text),
		OutputTokens: outputTokens,
		Approx:       c.Approx,
	}
	var inPerM, outPerM float64
	switch {
	case pricing != nil:
		inPerM, outPerM = pricing.InputPerM, pricing.OutputPerM
		u.CostKnown = true
	case c.Model.Priced():
		inPerM, outPerM = c.Model.InputPerM, c.Model.OutputPerM
		u.CostKnown = true
	}
	if u.CostKnown {
		u.InputCostUSD, u.OutputCostUSD, u.TotalCostUSD = cost(inPerM, outPerM, tokens, outputTokens)
	}
	return u
}

func cost(inPerM, outPerM float64, in, out int) (float64, float64, float64) {
	input := float64(in) * inPerM / 1_000_000
	output := float64(out) * outPerM / 1_000_000
	return input, output, input + output
}
