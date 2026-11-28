# Contributing to tokcount

Thanks for helping improve tokcount!

## Development

- Go 1.26 or newer (`go version` to check).
- `make test` (or `go test -count=1 ./...`) must pass.
- `make vet` (or `go vet ./...`) and `gofmt` must be clean.
- CI runs the test matrix on Linux, macOS, and Windows, plus
  golangci-lint, on every push and pull request.

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org/) prefixes
(`feat:`, `fix:`, `docs:`, `chore:`). GoReleaser derives release changelogs
from these messages.

## Pull requests

1. Branch from `main`.
2. Add or update tests for any behaviour change — token-count expectations
   belong in `tokcount_test.go`, CLI behaviour in `internal/cli/root_test.go`.
3. Keep the JSON output shape stable; it is documented in the README.
4. When adding models, keep list prices sourced from the provider and mark
   approximations with `Approx: true`.

## Releases

Maintainers release by tagging:

```console
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

GoReleaser cross-compiles, attaches archives to the GitHub release, and the
module proxy serves the tag for `go install ...@vX.Y.Z`.
