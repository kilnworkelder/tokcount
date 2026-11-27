# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-11-26

### Added

- Offline token counting with embedded `o200k_base`, `cl100k_base`,
  `p50k_base`, and `r50k_base` BPE tables.
- Model registry with list prices for OpenAI, Anthropic, and Gemini models.
- `--text`, file, and stdin input; single-file summaries and multi-file tables.
- `--json` reports with per-file counts, totals, and optional cost breakdowns.
- `--cost` / `--output-tokens` estimates with `--input-price` and
  `--output-price` overrides.
- `models` and `encodings` discovery commands.
- Approximate-tokenizer labelling for models without a public tokenizer.
