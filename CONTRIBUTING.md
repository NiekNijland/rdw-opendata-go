# Contributing

Contributions are welcome through pull requests.

Run `scripts/check.sh` before opening a pull request. It runs `go mod tidy -diff`, formatting, `go vet`, golangci-lint, the tests with `-race -shuffle=on`, govulncheck and typos; set `FULL=1` to add the 85% coverage gate. See [docs/testing.md](docs/testing.md) for the testing guide. Include a regression test for a bug fix and update the Markdown examples when changing the public API. Follow the [Effective Go](https://go.dev/doc/effective_go) conventions and the house rules in `.golangci.yml`: exported identifiers carry doc comments, errors are values wrapped with `%w`, every method that does I/O takes a `context.Context`, and fallible operations return typed errors rather than panic on expected failures.

The record and field files `*_gen.go` in the repository root are generated. Change `schema/*.json` and run `go run tools/generate/main.go` followed by `golangci-lint fmt`, never edit them by hand. See [docs/schema-regeneration.md](docs/schema-regeneration.md).

Keep `go.sum` committed. Do not add a dependency without a reason; the module depends on the standard library only.
