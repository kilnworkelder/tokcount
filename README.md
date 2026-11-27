# tokcount

[![CI](https://github.com/kilnworkelder/tokcount/actions/workflows/ci.yml/badge.svg)](https://github.com/kilnworkelder/tokcount/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/kilnworkelder/tokcount.svg)](https://pkg.go.dev/github.com/kilnworkelder/tokcount)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Offline token counts and cost estimates for LLM prompts. The BPE tables are
embedded, so the binary never calls the network and works on any OS.

```console
$ tokcount --text "tiktoken is great!" --model gpt-4-turbo --cost --output-tokens 10
<text>: 6 tokens, 18 chars, 18 bytes
model: gpt-4-turbo (cl100k_base)
input cost: $0.00006
output cost (10 tokens): $0.0003
total cost: $0.00036
```

## Install

Requires Go 1.22 or newer.

```console
go install github.com/kilnworkelder/tokcount/cmd/tokcount@latest
```

Prebuilt archives for Linux, macOS, and Windows (amd64/arm64) are attached to
each [release](https://github.com/kilnworkelder/tokcount/releases).

## Usage

```console
# One file.
tokcount README.md

# Stdin, with a cost estimate for a 500-token completion.
cat prompt.txt | tokcount --model gpt-4o --cost --output-tokens 500

# Several files at once: one table plus a total row.
tokcount docs/*.md

# Machine-readable output.
tokcount --text "hello world" --json

# List built-in models, encodings, and prices.
tokcount models
tokcount encodings
```

`-` reads stdin explicitly, so it composes with pipelines:

```console
git diff | tokcount --model gpt-4.1 -
```

### Flags

| Flag | Meaning |
| --- | --- |
| `--model` | Model id (default `gpt-4o-mini`). Dated snapshots resolve by longest prefix. |
| `--encoding` | Override the tokenizer: `o200k_base`, `cl100k_base`, `p50k_base`, `r50k_base`. |
| `--text` | Count a literal string instead of files. |
| `--json` | Emit a JSON report. |
| `--cost` | Include cost estimates. Auto-enabled by `--output-tokens`. |
| `--output-tokens` | Hypothetical completion length used for the output cost. |
| `--input-price` / `--output-price` | Override list prices in USD per 1M tokens. |

## Accuracy

- **Exact** for OpenAI models: `o200k_base` (GPT-4o, GPT-4.1, o-series),
  `cl100k_base` (GPT-4, GPT-3.5, embeddings), and the legacy `p50k_base` /
  `r50k_base` encodings.
- **Approximate** for Anthropic and Gemini models, which do not publish their
  tokenizers. They are counted with `cl100k_base` and every report marks them
  (`"approximate": true` in JSON, `, approximate` in text).
- Counts cover the raw text you pass in. Chat framing tokens (roughly 3–4 per
  message) and tool schemas are not included.
- Prices are list prices in USD per 1M tokens, last reviewed 2026-11, and are
  easy to override. Always confirm with the provider before acting on an
  estimate.

## Library

```go
package main

import (
	"fmt"

	"github.com/kilnworkelder/tokcount"
)

func main() {
	c, err := tokcount.New("gpt-4o-mini", "")
	if err != nil {
		panic(err)
	}
	u := c.Usage("hello world", 500, nil)
	fmt.Println(u.Tokens)
	fmt.Println(u.TotalCostUSD)
}
```

`Counter.Count` is just the token count. `Counter.Usage` also reports chars,
bytes, and costs. Call `New` once and reuse the counter; loading a BPE table is
the expensive part.

## Development

```console
go test ./...
go vet ./...
go build ./...
```

Tests cover exact `cl100k_base` counts, Unicode char/byte accounting, model
resolution and prefix snapshots, price overrides, JSON and human reports, and
multi-file totals.

## Release

1. Update `CHANGELOG.md` and tag a semver version:

   ```console
   git tag -a v0.1.0 -m "v0.1.0"
   git push origin main --tags
   ```

2. The `Release` workflow runs GoReleaser, cross-compiles, adds checksums, and
   attaches archives to the GitHub release. The tag also makes the module
   available through `proxy.golang.org` for `go install ...@v0.1.0`, and
   pkg.go.dev indexes the library automatically.

## License

MIT — see [LICENSE](LICENSE).
