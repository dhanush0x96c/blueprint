# Blueprint — Agent Guide

## Project

Go CLI tool for universal project scaffolding via composable YAML templates.  
Module: `github.com/dhanush0x96c/blueprint` | Go 1.26.3

## Documentation

- Start with `README.md` for setup and quick usage.
- See `docs/cli.md` for command and flag behavior.
- See `docs/template-spec.md` for template schema and semantics.
- See `docs/architecture.md` for system design and flow.
- See `docs/template-naming.md` for naming conventions.
- **Architecture Docs**: Update `docs/architecture.md` whenever there is an architectural change (e.g., packages, commands, runtime wiring, sources/resolvers, or core execution flows).

## Entrypoint

`cmd/bp/main.go` → `cmd.Execute()` → `cmd.NewRootCmd()` (Cobra)

## Key Packages

| Package                       | Role                                                                                            |
| ----------------------------- | ----------------------------------------------------------------------------------------------- |
| `cmd/`                        | Cobra commands: `init`, `list`, `version`                                                       |
| `internal/app/context.go`     | DI wiring: Config, Discoverer, ChainResolver                                                    |
| `internal/scaffold/`          | Orchestrates: resolve tree → collect vars → render → write                                      |
| `internal/template/`          | Core models, node methods; subpackages: `validator`, `loader`, `composer`, `renderer`, `engine` |
| `internal/vars/`              | Variable collector pipeline: defaults → CLI flags → prompts → inheritance                       |
| `internal/prompt/`            | TUI via charmbracelet/huh                                                                       |
| `internal/catalog/`           | Template sources and discovery: `Discoverer`, `MultiSourceDiscoverer`                           |
| `internal/resolver/`          | Template resolution across sources: `FSResolver`, `ChainResolver`                               |
| `internal/config/`            | Config loader (env prefix: `BLUEPRINT`), default templates path `~/.config/blueprint/templates` |
| `internal/builtin/templates/` | `//go:embed all:*` — embedded project/addon templates                                           |
| `internal/cli/`               | CLI argument validation and error types                                                         |
| `internal/ui/`                | Terminal output formatting, result and error rendering                                          |
| `internal/version/`           | Version build metadata (Version, GitCommit, BuildDate)                                          |
| `internal/testutil/`          | Shared test fakes, helpers, and YAML fixtures reused across package tests                       |

## Commands

Task runner: `just` (see `justfile` or run `just --list`)

```bash
just build                       # build bp binary with version ldflags
just test                        # run all tests
just check                       # format, vet, lint, build, and test
just lint                        # run golangci-lint
just lint-md                     # run markdownlint on markdown files
just fmt-md                      # format markdown files via markdownlint
just tidy                        # go mod tidy
just snapshot                    # test goreleaser release locally
```

- **Verification**: Always and only run `just check` to verify changes.

## Dependency Management & Nix

- Whenever Go dependencies change (`go.mod` or `go.sum` modified via `go get` / `go mod tidy`), the `vendorHash` in `flake.nix` **must** be updated.
- To update `vendorHash`:
  1. Set `vendorHash = pkgs.lib.fakeHash;` (or empty `""`) in `flake.nix`.
  2. Run `nix build` and copy the expected hash from the failure message (`got: sha256-...`).
  3. Update `vendorHash` in `flake.nix` with the new hash.
  4. Run `nix build` to verify the build succeeds.

## Test Conventions

- Package tests use external `_test` packages (e.g. `catalog_test`, `resolver_test`) for black-box coverage
- testify helpers: `require.NoError` / `assert.Equal` etc.
- Tests use `t.TempDir()` + `os.DirFS` for temp filesystem
- Shared fakes/helpers/fixtures live in `internal/testutil` (instead of being duplicated per test file)
