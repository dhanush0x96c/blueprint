# Blueprint Architecture

High-level overview of Blueprint's package layout, runtime wiring, and end-to-end execution flows.

## Design Overview

Blueprint is a Go CLI structured around a single core principle: **everything is a template**. Project and addon templates share the same `template.yaml` schema, composition tree (`template.Node`), variable pipeline, and rendering engine.

```mermaid
flowchart TD
    Main["cmd/bp/main.go"] --> Cmd["cmd (Cobra CLI)"]
    Cmd --> Config["internal/config"]
    Cmd --> App["internal/app.Context"]
    App --> Catalog["internal/catalog"]
    App --> Resolver["internal/resolver"]
    Catalog --> Builtin["internal/builtin/templates (embed.FS)"]
    Resolver --> Builtin
    Cmd --> Scaffold["internal/scaffold.Scaffolder"]
    Scaffold --> Engine["internal/template/engine"]
    Scaffold --> Vars["internal/vars"]
    Scaffold --> Prompt["internal/prompt (huh)"]
    Scaffold --> Writer["internal/scaffold.Writer"]
    Engine --> Loader["loader"]
    Engine --> Composer["composer"]
    Engine --> Validator["validator"]
    Engine --> Renderer["renderer"]
    Cmd --> Search["internal/search (go-github)"]
    Cmd --> UI["internal/ui"]
```

## Entrypoint & Runtime Wiring

1. `cmd/bp/main.go` calls `cmd.Execute()`, which builds the Cobra root command (`cmd.NewRootCmd()`), runs it, classifies any error with `classifyError`, renders it with `ui.RenderError`, and returns the classified exit code.
2. `PersistentPreRunE` loads configuration via `config.Loader` in order: OS defaults -> config file -> environment variables (`BLUEPRINT_*`, `GITHUB_TOKEN`) -> CLI args.
   - Default config file: `<os.UserConfigDir()>/blueprint/config.yaml` (override with `--config` or `BLUEPRINT_CONFIG`; missing file is ignored).
   - Default directories: `templates_dir` at `<os.UserConfigDir()>/blueprint/templates` and `cache_dir` at `<os.UserCacheDir()>/blueprint` (override with `BLUEPRINT_TEMPLATES_DIR` / `BLUEPRINT_CACHE_DIR`).
   - `GITHUB_TOKEN` is read exclusively from the environment (not YAML config) and exposed via `app.Context.Config.GitHubToken` for `bp search`.
3. `app.NewContext(cfg, opts)` constructs the three template sources and wires both discovery and resolution:
   - **Sources**: `user` (`cfg.TemplatesDir`), `downloaded` (`cfg.CacheDir`), and `builtin` (embedded `embed.FS`).
   - **Discoverer** (`catalog.MultiSourceDiscoverer`): scans `user`, `downloaded`, and `builtin` for `list`.
   - **Resolver** (`resolver.ChainResolver`): tries `RemoteResolver(cfg.CacheDir)` -> `FSResolver(user)` -> `FSResolver(builtin)` in order, returning the first match (or joined errors).

Implemented subcommands:

- `init <template> [output-dir]` — composes, prompts/collects variables, validates, renders, and writes files.
- `add <template>` — adds an addon template into an existing target directory using the same scaffolding pipeline.
- `list [projects|addons]` — discovers and displays templates grouped by source.
- `search [<query>]` — searches remote template repositories on GitHub tagged with `bp-template`.
- `version` — prints build metadata injected via ldflags into `internal/version`.

## Package Map

| Package                        | Responsibility                                                                                                                                     |
| ------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/`                         | Cobra commands (`root`, `init`, `add`, `list`, `search`, `version`); flag parsing, argument/directory validation, typed CLI errors, and exit codes |
| `internal/app/`                | Runtime `Context`, `Options`, and dependency injection wiring                                                                                      |
| `internal/config/`             | Layered config loader and OS-aware default paths                                                                                                   |
| `internal/builtin/templates/`  | `//go:embed all:*` embedded project and addon templates                                                                                            |
| `internal/catalog/`            | `Source` types, single-source `Discoverer`, and filtering/sorting `MultiSourceDiscoverer`                                                          |
| `internal/resolver/`           | `Resolver` interface, `ChainResolver`, `FSResolver`, and Git-backed `RemoteResolver` + cache                                                       |
| `internal/search/`             | GitHub repository search via `go-github` (`bp-template` discovery topic)                                                                           |
| `internal/scaffold/`           | `Scaffolder` orchestration, `variablePipeline`, and filesystem `Writer`                                                                            |
| `internal/template/`           | Domain models (`Template`, `Metadata`, `Node`, `Context`, `Ref`, etc.) and `NotFoundError`                                                         |
| `internal/template/engine/`    | Unified facade over `loader`, `composer`, `validator`, and `renderer`                                                                              |
| `internal/template/loader/`    | Parses `template.yaml` manifests and metadata, running validation                                                                                  |
| `internal/template/composer/`  | Recursively expands `includes` into a `template.Node` tree with cycle detection                                                                    |
| `internal/template/validator/` | Struct-tag (`validator/v10`) and semantic checks for templates, trees, files, and contexts                                                         |
| `internal/template/renderer/`  | `text/template` rendering, default `FuncMap`, `.tmpl` stripping, and static file copying                                                           |
| `internal/vars/`               | Variable `Collector` stages (`default`, `cli`, `prompt`) and top-down inheritance                                                                  |
| `internal/prompt/`             | Interactive `charmbracelet/huh` forms for addon selection and variable entry                                                                       |
| `internal/ui/`                 | Terminal rendering (`RenderTemplateList`, `RenderResult`, `RenderError`)                                                                           |
| `internal/version/`            | Build-time `Version`, `GitCommit`, and `BuildDate` variables                                                                                       |
| `internal/testutil/`           | Shared test fakes, builders, and helpers                                                                                                           |

## Core Execution Flows

### Template Discovery (`bp list`)

1. If a positional argument is given, `validateTemplateTypeArg` validates `projects` or `addons`.
2. `catalog.MultiSourceDiscoverer.Discover` iterates over matching sources (`--source`, case-insensitive) and calls `catalog.Discoverer.Discover` on each.
3. Each single-source discoverer walks its `fs.FS` for `template.yaml` files and loads only `template.Metadata` via `loader.LoadMetadata`. `list` passes `IgnoreErrors: true` so a broken template does not block listing others.
4. Results are filtered by type and tags (case-insensitive ANY match), grouped by source, and sorted (`project` before `addon`, then alphabetically by name).
5. `ui.RenderTemplateList` outputs either plain names (`--quiet`) or a color-coded table via `fatih/color`.

### Template Resolution

`resolver.ChainResolver` delegates to each resolver until one succeeds:

- **`RemoteResolver`**: normalizes URLs, provider short-refs (`github:user/repo`, `gitlab:user/repo`), and bare host/path refs (`github.com/user/repo`). It strips optional `@tag` suffixes only from the path portion (preserving SSH userinfo `@`), validates schemes (`https`, `http`, `ssh`, `git`, `file`), and trims trailing `.git` so equivalent refs share one cache entry. `repoCache` performs a shallow (`Depth: 1`) `go-git` clone into `cacheDir/<sha256(url[@tag])>` and reuses it on subsequent runs.
- **`FSResolver`**: discovers templates in a `catalog.Source` and matches `Metadata.Name == string(ref)`. Because `user` precedes `builtin`, local user templates override embedded ones with the same name.

### Scaffolding Pipeline (`bp init` / `bp add`)

`cmd/init.go` and `cmd/add.go` create an `engine.Engine` and `prompt.Engine`, load the root template via `engine.LoadTemplate`, verify its `Type` (`project` for `init`, `addon` for `add`) before any prompts or scaffolding run, and drive `scaffold.NewScaffolder` (which accepts `scaffold.Engine` and `scaffold.Prompter`, the latter embedding `vars.Prompter`) in two phases (`Prepare` then `Execute`) with directory validation owned by the CLI layer (`cmd/`):

```mermaid
flowchart LR
    Compose["1. Compose & Validate"] --> Vars["2. Collect Variables"]
    Vars --> Dir["3. Validate Output Dir (CLI)"]
    Dir --> Render["4. Render Tree"]
    Render --> Write["5. Write Files"]
```

- **Prepare** (`Scaffolder.Prepare`) returns a `*scaffold.Plan` containing the composed `Tree`, collected `Contexts`, and resolved `OutputDir`:
  1. **Compose & Validate** (`engine.Compose` + `engine.ValidateTree`):
     - `composer.Compose` recursively resolves `includes` for the loaded root template, calling `ConfirmIncludes`: `prompt.Engine.PromptIncludes` in interactive mode, or `EnabledByDefault` overlaid with `--include`/`--exclude` when `--yes` is set.
     - Assigns deterministic tree node IDs (`"0"` for root, `"0.0"`, `"0.1"`, ... for children), rejects circular dependencies by tracking the ancestor stack, and attaches `Mount` and `Inherits` metadata to each child node.
     - `validator.ValidateTree` checks struct tags, variable definitions and defaults, exactly one `string` variable with `role: project_name` per `project`, existence of declared `src` files, no addon-including-project, and no duplicate addons at the same level.
  2. **Collect Variables & Resolve Output Directory** (`variablePipeline.Collect`):
     - Runs `vars.Collector` stages in increasing precedence:
       1. `DefaultCollector` — fills `default` values for non-inherited variables.
       2. `CLICollector` — applies `--var` values from global (`key=value`), template-name (`name:key=value`), and node-ID (`#node-id:key=value`) scopes.
       3. `PromptCollector` — interactive mode only; opens one `huh` form per node for non-inherited variables, pre-filled with previously collected values.
     - `vars.ApplyInheritance` propagates parent context values to children top-down according to `Include.Inherits`.
     - `validator.ValidateTreeContexts` verifies every declared variable is present and matches its type and allowed `options`.
     - Uses `[output-dir]` / `--target` if provided, otherwise the root template's `project_name` variable.
- **Validate Output Directory** (`cmd/validate.go`, called from `cmd/init.go` / `cmd/add.go`): 3. For `add`, `cmd/add.go` calls `validateExistingDir` before resolving or prompting, requiring the target path to already exist and be a directory (even with `--force` or `--dry-run`; existing non-empty directories are allowed). For `init`, unless `--force` is set, `cmd/init.go` calls `validateEmptyOrNewDir` (up front when `[output-dir]` is passed, or on `plan.OutputDir` after `Prepare` when derived from `project_name`), rejecting paths that are non-directories or non-empty directories.
- **Execute** (`Scaffolder.Execute`): 4. **Render Tree** (`engine.RenderNode` / `renderer.RenderAll`):
  - Walks the node tree and renders each node's `files` against that node's context using `text/template` and the default `FuncMap` (string, path, conversion, and `default`/`empty`/`coalesce` helpers).
  - Destination paths (`dest`) are also evaluated as templates. Directories are walked recursively; `.tmpl` files are rendered with the suffix stripped, and all other files are copied verbatim.
  5. **Write Files** (`scaffold.Writer`):
     - In `--dry-run` mode, returns early without writing to disk.
     - Otherwise collects all rendered files across the tree with cleaned root-relative paths: child `project` nodes resolve under `parentDir/<mount>` (or `parentDir/<project_name>`), while `addon` nodes share `parentDir`. Duplicate destination paths return a conflict error before any files are written.
     - Creates directories (`0755`), writes files (`0644`), returns an error if a file already exists unless `--force` is set, and returns `FilesWritten` and all `PostInit` commands collected via `tree.AllPostInit()` for `ui.RenderResult`.

## Error Handling & Exit Codes

`cmd/errors.go` classifies errors via `classifyError` into an exit code, message, and optional hint, and `cmd.Execute()` passes the message and hint to the generic `ui.RenderError` helper (which prints `✗ <msg>` and an optional `Hint:` section). `*template.NotFoundError` maps to `3` (`ExitTemplateNotFound`), `*invalidTemplateTypeError` and `*invalidArgumentError` map to `2` (`ExitInvalidArguments`), and all other errors fall back to `1` (`ExitGeneralError`) with `err.Error()` (`ExitSuccess = 0`, `ExitValidationFailed = 4`, `ExitFilesystemError = 5`, and `ExitInterrupted = 130` are defined as constants for future mapping).
