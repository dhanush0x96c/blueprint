# Blueprint Architecture

This document describes the internal architecture of Blueprint — how the system is structured, how data flows through
it, and how the major components interact.

## Table of Contents

- [1. High-Level Overview](#1-high-level-overview)
- [2. Directory Structure](#2-directory-structure)
- [3. Package Responsibilities](#3-package-responsibilities)
  - [3.1 `cmd`](#31-cmd)
  - [3.2 `internal/app`](#32-internalapp)
  - [3.3 `internal/catalog`](#33-internalcatalog)
  - [3.4 `internal/resolver`](#34-internalresolver)
  - [3.5 `internal/template`](#35-internaltemplate)
  - [3.6 `internal/vars`](#36-internalvars)
  - [3.7 `internal/prompt`](#37-internalprompt)
  - [3.8 `internal/scaffold`](#38-internalscaffold)
  - [3.9 `internal/config`](#39-internalconfig)
  - [3.10 `internal/ui`](#310-internalui)
  - [3.11 `internal/builtin/templates`](#311-internalbuiltintemplates)
  - [3.12 `internal/cli`](#312-internalcli)
  - [3.13 `internal/version`](#313-internalversion)
  - [3.14 `internal/testutil`](#314-internaltestutil)
- [4. Core Data Flow](#4-core-data-flow)
  - [4.1 `blueprint init` Lifecycle](#41-blueprint-init-lifecycle)
  - [4.2 `blueprint list` Lifecycle](#42-blueprint-list-lifecycle)
- [5. Template Resolution](#5-template-resolution)
  - [5.1 Template Reference (`Ref`)](#51-template-reference-ref)
  - [5.2 Source Model](#52-source-model)
  - [5.3 Resolver Interface](#53-resolver-interface)
  - [5.4 Chain Resolver](#54-chain-resolver)
- [6. Template Engine](#6-template-engine)
  - [6.1 Loading](#61-loading)
  - [6.2 Tree-based Composition](#62-tree-based-composition)
  - [6.3 Rendering](#63-rendering)
- [7. Variable Context & Collection](#7-variable-context--collection)
- [8. Error Handling](#8-error-handling)
- [9. Design Principles](#9-design-principles)

---

## 1. High-Level Overview

Blueprint follows a pipeline architecture centered around a **Template Tree**. A user command enters through the CLI layer, resolves a template from a source, constructs a tree of templates (root + selected includes), collects variables through a multi-stage pipeline, renders all files in the tree, and writes them to disk.

```text
CLI Command
    │
    ▼
App Context (config, sources, resolver)
    │
    ▼
Template Resolution (Chain: User → Builtin)
    │
    ▼
Template Tree Construction (Composition + Include Selection)
    │
    ▼
Variable Collection Pipeline (Defaults → CLI → Prompts → Inheritance)
    │
    ▼
Template Rendering (Recursive walk of the tree)
    │
    ▼
Writer (Files to disk)
    │
    ▼
UI Output (Result summary)
```

---

## 2. Directory Structure

```text
blueprint/
├── main.go                          # Entry point → cmd.Execute()
├── cmd/                             # Cobra commands
│   ├── root.go                      # Context setup & global flags
│   ├── init.go                      # Scaffolding command
│   ├── list.go                      # Discovery command
│   └── version.go                   # Version command
├── internal/
│   ├── app/                         # Runtime context & DI
│   │   └── context.go               # Context (Config, Discoverer, Resolver)
│   ├── catalog/                     # Template source models & discovery
│   │   ├── source.go                # Source model (locally stored templates)
│   │   ├── discoverer.go            # Single-source template discovery
│   │   └── multi.go                 # Multi-source template discovery
│   ├── resolver/                    # FS-backed, remote, & chain-of-responsibility resolvers
│   │   ├── ref.go                   # Ref parsing, provider expansion & URL normalization
│   │   ├── cache.go                 # repoCache: clone-on-miss & cache key hashing
│   │   ├── remote.go                # RemoteResolver: thin orchestrator for remote Git repos
│   │   ├── fs.go                    # FSResolver implementation
│   │   └── chain.go                 # ChainResolver implementation
│   ├── template/                    # Core template domain models & interfaces
│   │   ├── model.go                 # Data structures (Template, Node, Context, Ref)
│   │   ├── post_init.go             # Node post-init methods
│   │   ├── errors.go                # NotFoundError
│   │   ├── validator/               # Struct tag & semantic validation
│   │   ├── loader/                  # YAML parsing & manifest loading
│   │   ├── composer/                # Tree construction & cycle detection
│   │   ├── renderer/                # text/template processing
│   │   └── engine/                  # Orchestrator facade
│   ├── vars/                        # Variable collection pipeline
│   │   ├── collector.go             # Collector interface
│   │   ├── cli.go                   # CLI flag collector
│   │   ├── default.go               # Default value collector
│   │   ├── inheritance.go           # Parent -> Child variable mapping
│   │   └── prompt.go                # Interactive TUI collector
│   ├── prompt/                      # TUI rendering (bubbletea/huh)
│   │   └── engine.go                # Input, Select, MultiSelect prompts
│   ├── scaffold/                    # Scaffolding orchestration
│   │   ├── scaffolder.go            # Workflow coordinator
│   │   ├── variables.go             # Variable pipeline execution
│   │   └── writer.go                # Safe file writing
│   ├── config/                      # Configuration management
│   ├── ui/                          # Terminal output formatting
│   ├── cli/                         # CLI argument validation & error types
│   ├── version/                     # Build version metadata
│   ├── testutil/                    # Shared test fakes, helpers & fixtures
│   └── builtin/templates/           # Embedded templates (go:embed)
```

---

## 3. Package Responsibilities

### 3.1 `cmd`

The CLI layer built on Cobra. It translates flags and arguments into `app.Context` and `scaffold.Options`.

### 3.2 `internal/app`

Wires together configuration, template sources, and resolvers. It initializes the `ChainResolver` with resolvers for user-defined and builtin sources.

### 3.3 `internal/catalog`

Handles template sources and discovery:

- **`catalog`:** Core models (`Source`, `SourceType`), single-source discovery (`Discoverer`), and multi-source discovery (`MultiSourceDiscoverer`) with sorting, filtering, and source grouping.

### 3.4 `internal/resolver`

Handles template resolution across sources. The package is split into focused files:

- **`ref.go`:** Parses raw user-facing references — strips the optional `@tag` suffix, expands provider short-refs (`github:`, `gitlab:`), and validates the resulting URL.
- **`cache.go`:** `repoCache` type — maps a `(url, tag)` pair to a content-addressed cache directory and performs shallow Git clones on first use.
- **`remote.go`:** `RemoteResolver` — thin orchestrator that calls `normalizeRef` and delegates cache/clone work to `repoCache`.
- **`fs.go`:** `FSResolver` — resolves templates from a local `fs.FS` source.
- **`chain.go`:** `ChainResolver` — composite resolver that tries each resolver in priority order (Remote → User → Builtin).

### 3.5 `internal/template`

The domain foundation and processing engine of Blueprint. It is organized into modular subpackages:

- **`template` (root):** Core domain models (`Template`, `Node`, `Context`, `Variable`), node methods (`AllPostInit`), and reference models (`Ref`, `ResolvedTemplate`).
- **`template/validator`:** Struct tag and semantic validation for templates, includes, and contexts.
- **`template/loader`:** Manifest YAML parsing (`template.yaml`) and metadata loading.
- **`template/composer`:** Recursively resolves includes to build the `Node` tree. Supports `ConfirmIncludes` callback for interactive selection and cycle detection.
- **`template/renderer`:** Renders files using Go's `text/template` with a rich function map and dynamic path interpolation.
- **`template/engine`:** High-level orchestrator facade unifying loader, composer, renderer, and validator.

### 3.6 `internal/vars`

A dedicated package for populating variable contexts.

- **Collector:** Interface for mutation of `RenderContexts`.
- **Inheritance:** Automatically propagates variables from parent nodes to child nodes based on `inherits` mappings in `template.yaml`.
- **Pipeline:** Collects variables in a specific order: Template Defaults → CLI flags → Interactive Prompts → Inheritance propagation.

### 3.7 `internal/prompt`

Low-level TUI interaction using [charmbracelet/huh](https://github.com/charmbracelet/huh). It is used by the `vars.PromptCollector` to interact with the user.

### 3.8 `internal/scaffold`

Orchestrates the high-level workflow:

1. Load root template metadata.
2. Construct template tree (composing includes).
3. Run the variable collection pipeline.
4. Render the tree into a list of files.
5. Write files to the destination directory.

### 3.9 `internal/config`

Handles application configuration loading from YAML files, environment variables, and CLI flags with sensible defaults.

### 3.10 `internal/ui`

Provides terminal output formatting, user-facing messaging, and styling for CLI commands.

### 3.11 `internal/builtin/templates`

Contains embedded project, feature, and component templates packaged directly into the binary using `go:embed`.

### 3.12 `internal/cli`

Provides CLI argument validation (e.g. template type filters) and associated error types (`InvalidTemplateTypeError`).

### 3.13 `internal/version`

Holds version and build metadata (`Version`, `GitCommit`, `BuildDate`) injected during compilation via ldflags.

### 3.14 `internal/testutil`

Shared test helpers, filesystem fakes, and YAML fixtures reused across package tests.

---

## 4. Core Data Flow

### 4.1 `blueprint init` Lifecycle

```text
1. Resolve template reference (Ref → Resolver)
2. Load root template (YAML parsing + validation)
3. Compose Tree:
   - Walk includes recursively
   - If include is optional, call ConfirmIncludes (TUI Multi-select)
   - Create Node tree
4. Collect Variables (for each node in tree):
   - Apply default values (DefaultCollector)
   - Apply --var flags (CLICollector)
   - Prompt for remaining missing values (PromptCollector)
   - Propagate inherited values from parents (ApplyInheritance)
5. Render Tree:
   - Walk tree recursively
   - Render destination paths
   - Render file content (.tmpl) or copy as-is
6. Write Files:
   - Create directories
   - Write content with safe-write semantics (don't overwrite unless forced)
7. Render Result Summary (UI)
```

### 4.2 `blueprint list` Lifecycle

```text
1. Initialize App Context and ChainResolver
2. Discover templates across registered sources (User, Builtin)
3. Filter templates by type or tags if specified
4. Render formatted template list or quiet output to terminal via UI
```

---

## 5. Template Resolution

### 5.1 Template Reference (`Ref`)

A template reference (`type Ref string`) uniquely identifies a template to resolve. Three forms are supported:

- **Local/Builtin:** The template name (e.g. `go-cli`).
- **Short provider ref:** `github:username/repo` or `gitlab:username/repo` — expanded to `https://github.com/…` or `https://gitlab.com/…` by `expandRef`.
- **Full Git URL:** Any URL with a supported scheme (`https`, `http`, `ssh`, `git`, `file`), e.g. `https://github.com/username/repo`.

**Tag pinning:** Any remote ref may have an `@tag` suffix to pin the clone to a specific Git tag:

```text
github:username/repo@v0.2.9
https://github.com/username/repo@v1.0.0
```

The tag is stripped from the ref before URL normalization and passed to `git.CloneOptions.ReferenceName`. Each `(url, tag)` pair gets its own cache directory, so multiple tagged versions of the same repo coexist safely.

### 5.2 Source Model

A `Source` represents a location where templates are locally stored. It pairs a `SourceType` (`builtin`, `user`, or `downloaded`) with an `io/fs.FS` filesystem:

- **User:** Local filesystem directory (`os.DirFS`), defaulting to `~/.config/blueprint/templates` (allows local overrides).
- **Builtin:** Templates embedded directly in the binary (`embed.FS`).
- **Downloaded:** Cache directory for cloned remote repositories.

### 5.3 Resolver Interface

```go
type Ref string

type Resolver interface {
    Resolve(ref Ref) (*ResolvedTemplate, error)
}
```

### 5.4 Chain Resolver

Templates are resolved by delegating to a chain of resolvers in priority order:

1. **Remote Resolver (`RemoteResolver`):** Handles any ref that normalizes to a valid Git URL. Expands short-refs (`github:`, `gitlab:`), strips optional `@tag` suffixes, clones the repository into a content-addressed cache directory on first use, and pins to the specified tag when provided.
2. **User FS Resolver:** Resolves against `~/.config/blueprint/templates` (allows local overrides of builtin templates).
3. **Builtin FS Resolver:** Resolves against embedded templates compiled into the binary.

---

## 6. Template Engine

### 6.1 Loading

`Loader` parses `template.yaml` and validates it against a strict schema using `go-playground/validator`. It supports semantic types: `project`, `feature`, and `component`.

### 6.2 Tree-based Composition

Unlike many scaffolders that "flatten" templates, Blueprint preserves a tree structure. Each node in the tree (`Node`) has its own:

- Metadata & Files
- Isolated variable context
- Mount point (relative path in the output)
- Inheritance rules

### 6.3 Rendering

The `Renderer` processes the tree recursively.

- **Destination Rendering:** Paths themselves can contain variables (e.g., `cmd/{{.ProjectName}}/main.go`).
- **Content Rendering:** Files ending in `.tmpl` are processed via `text/template`.
- **Context Isolation:** Each node is rendered with its specific context, but can access inherited values.

---

## 7. Variable Context & Collection

`RenderContexts` is a map of `NodeID` to `Context`. This allows the same variable name to have different values in different parts of the tree, while `Inheritance` provides a mechanism for sharing values (e.g., `project_name`) down the tree.

---

## 8. Error Handling

Blueprint handles errors systematically across pipeline stages:

- `template.NotFoundError`: Returned when a template reference cannot be resolved from any source.
- `cli.InvalidTemplateTypeError`: Returned when an invalid template type argument is passed to CLI commands.
- **Circular Dependencies:** Composition recursively checks the active include stack and returns an error detailing the dependency cycle.
- **Validation Failures:** Struct tags (`go-playground/validator`) and domain rules (e.g., single `project_name` role, option lists) are validated and joined using `errors.Join`.

---

## 9. Design Principles

- **Tree over Flat:** Preserving the hierarchy allows for more complex composition and cleaner variable scoping.
- **Explicit over Implicit:** Variable inheritance must be explicitly defined in the template manifest.
- **Safe by Default:** Never overwrite existing files unless `--force` is used.
- **Pluggable Sources:** The resolver architecture supports local filesystems, embedded templates, and remote Git repositories. New source types can be added by implementing the `Resolver` interface.
- **Minimal Magic:** Standard Go templates and standard YAML.
