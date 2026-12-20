# Blueprint CLI Reference

Complete command-line reference for Blueprint, the universal project scaffolding tool.

## Table of Contents

- [Global Options](#global-options)
- [Commands](#commands)
  - [bp init](#bp-init)
  - [bp add](#bp-add)
  - [bp list](#bp-list)
  - [bp search](#bp-search)
  - [bp version](#bp-version)
  - [bp completion](#bp-completion)
- [Configuration](#configuration)
- [Template References](#template-references)
- [Examples](#examples)

---

## Global Options

These flags are available for all commands:

```text
--config string         Config file path (default: <user config dir>/blueprint/config.yaml)
--dry-run               Preview actions without writing files
--verbose, -v           Enable verbose logging
--help, -h              Show help for any command
```

**Environment Variables:**

- `BLUEPRINT_CONFIG` - Path to configuration file
- `BLUEPRINT_TEMPLATES_DIR` - Custom template directory location
- `BLUEPRINT_CACHE_DIR` - Custom cache directory for cloned remote templates
- `GITHUB_TOKEN` - Optional GitHub personal access token for higher API rate limits when using `bp search`

---

## Commands

### bp init

Initialize a new project from a template.

```bash
bp init <template-ref> [output-dir] [flags]
```

**Arguments:**

- `<template-ref>` - Template reference (e.g., `go-cli`, `github:username/repo`, `https://gitlab.com/username/repo`)
- `[output-dir]` - Output directory (optional, default: derived from project name)

**Flags:**

```text
--var stringArray         Set template variable. Supports scoping (see Scoped Variables).
--yes, -y                 Skip interactive prompts, use defaults
--include stringArray     Force-enable optional addons
--exclude stringArray     Force-disable default addons
--force, -f               Overwrite existing files
```

**Scoped Variables:**

Variables can be targeted at different levels using the `--var` flag:

- `key=value`: **Global scope**. Applies to all templates in the composition tree that use this variable.
- `template-name:key=value`: **Template scope**. Only applies to the template with the matching name.
- `#node-id:key=value`: **Node scope**. Targets a specific node in the composition tree by its unique ID.

**Examples:**

```bash
# Interactive initialization
bp init go-cli

# Remote template via short reference
bp init github:username/repo

# Remote template pinned to a specific tag
bp init github:username/repo@v0.2.9

# Remote template via full URL
bp init https://gitlab.com/username/repo

# Non-interactive with scoped variables
bp init go-api --yes \
  --var app_name=my-service \
  --var go-database-postgres:port=5432

# Custom output directory
bp init python-api-fastapi ./backend

# Force-enable specific addons
bp init go-cli --include go-testing

# Dry run to preview
bp init node-api-express --dry-run

# Skip confirmation on overwrite
bp init go-cli existing-dir --force
```

**Interactive Prompts:**

When run without `--yes`, Blueprint will:

1. Offer optional addons (from template includes)
2. Prompt for required variables (with defaults pre-filled)

Press `Ctrl+C` at any prompt to cancel safely.

---

### bp add

Add addons to an existing project.

```bash
bp add <template-ref> [flags]
```

**Arguments:**

- `<template-ref>` - Addon template reference (local/builtin name or remote reference)

**Flags:**

```text
--target string          Target directory (default: ".")
--var stringArray        Set template variable (supports scoping)
--include stringArray    Force-enable optional addons
--exclude stringArray    Force-disable default addons
--yes, -y                Skip interactive prompts
--force, -f              Overwrite existing files
```

**Examples:**

```bash
# Add testing to current project
bp add go-testing

# Add Docker configuration
bp add docker

# Add multiple addons
bp add go-logging
bp add go-database-postgres

# Add to specific directory
bp add node-linting --target ./backend

# Non-interactive mode
bp add ci-github-actions --yes

# Preview changes
bp add go-config --dry-run
```

**Existing Files:**

Existing files cause an error by default. Pass `--force` to overwrite existing files. Interactive conflict resolution and `--merge` are not yet implemented.

---

### bp list

List available templates.

```bash
bp list [projects|addons] [flags]
```

**Subcommands:**

- `projects` - List only project templates
- `addons` - List only addon templates

**Flags:**

```text
--source, -s string      Filter by source: builtin, user, downloaded (default: all)
--quiet, -q              Show compact output (name only)
--tags, -t stringSlice    Filter by tags (comma-separated). Matches templates that contain ANY of the specified tags.
```

**Examples:**

```bash
# List only project templates
bp list projects

# List only builtin templates
bp list addons --source builtin

# List user-defined addons
bp list addons --source user

# Quiet output for scripting
bp list projects --quiet

# Filter by tags
bp list addons --tags testing,database

# Combine filters
bp list addons --source builtin --tags docker,ci-cd
```

**Output Format:**

Templates are grouped by source and display their type when listing all templates:

```text
BUILTIN
  go-cli           project    Command-line application
  go-api           project    HTTP API service
  go-testing       addon      Testing framework setup
  go-logging       addon      Structured logging setup
  docker           addon      Docker configuration

USER
  company-api      project    Company API template
  auth             addon      Authentication module
```

**Quiet Output:**

```bash
$ bp list projects --quiet
go-cli
go-api
node-api-express
company-api
```

---

### bp search

> **Status: Not yet implemented**

Search remote template repositories on GitHub. Only remote templates are searched; use [`bp list`](#bp-list) to inspect local and builtin templates.

```bash
bp search [<query>] [flags]
```

With no query, Blueprint returns the first 30 matching template repositories sorted by stars.

**Discovery Convention:**

Blueprint queries GitHub repositories tagged with the `bp-template` topic. Repositories may also add `bp-project` or `bp-addon` so users can filter by template type. See [Template Naming Conventions](template-naming.md#github-discovery-topics) for details.

**Arguments:**

- `<query>` - Optional search query (matches repository name, description, and README/topics on GitHub)

**Flags:**

```text
--limit, -l int          Maximum number of repositories to fetch (default: 30)
--sort string            Sort fetched repositories: stars, updated, best-match (default: best-match; stars when no query is given)
--owner strings          Filter results by repository owner or organization
--type string            Filter by template type: project, addon (matches bp-project / bp-addon topic)
--tags stringSlice       Filter by additional GitHub topics (comma-separated, matches ALL specified topics)
--web, -w                Open the search query in your default web browser
```

> **Note:** `--type` and `--tags` filter solely on GitHub repository topics. Blueprint does not read or validate `template.yaml` during remote search. Unlike `bp list --tags` (which matches ANY tag), GitHub topic filters require repositories to match ALL specified `--tags`.

**Authentication:**

Requests are unauthenticated by default. If `GITHUB_TOKEN` is set in the environment, Blueprint sends it to GitHub to increase API rate limits.

**Examples:**

```bash
# List top remote templates by stars
bp search

# Search for API templates
bp search api

# Fetch up to 50 templates sorted by stars
bp search --limit 50 --sort stars

# Filter by template type and owner
bp search --type addon --owner my-org

# Filter by tags
bp search web --tags go,rest

# Open search results in the browser
bp search api --web
```

---

### bp version

Display version information.

```bash
bp version
```

The version command uses the global `--verbose` flag to control output detail.

**Examples:**

```bash
# Basic version
bp version

# Detailed version with build info
bp version --verbose
```

**Output:**

Basic output:

```text
Blueprint v0.1.0
```

Verbose output:

```text
Blueprint v0.1.0
Git Commit: a1b2c3d
Build Date: 2024-02-15T10:30:00Z
```

---

### bp completion

Generate shell completion scripts.

```bash
bp completion <shell>
```

**Arguments:**

- `<shell>` - Target shell: `bash`, `zsh`, `fish`, `powershell`

**Examples:**

```bash
# Bash
bp completion bash > /etc/bash_completion.d/bp

# Zsh
bp completion zsh > "${fpath[1]}/_bp"

# Fish
bp completion fish > ~/.config/fish/completions/bp.fish

# PowerShell
bp completion powershell > bp.ps1
```

**Setup Instructions:**

**Bash:**

```bash
echo 'source <(bp completion bash)' >> ~/.bashrc
```

**Zsh:**

```bash
echo 'source <(bp completion zsh)' >> ~/.zshrc
# Or for Oh My Zsh users:
mkdir -p ~/.oh-my-zsh/completions
bp completion zsh > ~/.oh-my-zsh/completions/_bp
```

**Fish:**

```bash
bp completion fish > ~/.config/fish/completions/bp.fish
```

---

## Configuration

Blueprint looks for configuration in the following locations (in order):

1. `--config` flag
2. `$BLUEPRINT_CONFIG` environment variable
3. `<user config dir>/blueprint/config.yaml` (via `os.UserConfigDir()`, e.g., `$XDG_CONFIG_HOME/blueprint/config.yaml` or `~/.config/blueprint/config.yaml` on Linux)

**Template Sources:**

Blueprint can pull templates from multiple sources:

- Local filesystem (default)
- Remote Git repositories (GitHub, GitLab, or any Git URL)
- HTTP endpoints (coming soon)

---

## Template References

Templates are resolved using unique references (`Ref`). While template names might not be globally unique across all templates, the template reference is unique:

- **Local and builtin templates:** The reference is the template name itself (e.g., `go-cli`).
- **Remote templates:** The reference is either:
  - A short provider reference: `github:username/repo` or `gitlab:username/repo`
  - A bare host/path reference: `github.com/username/repo` (expanded to `https://github.com/username/repo`)
  - A full Git URL: `https://github.com/username/repo` or `https://gitlab.com/username/repo`
  - Any supported scheme: `https://`, `http://`, `ssh://git@github.com/username/repo`, `git://…`, `file:///path/to/repo`

**Tag pinning:** Append `@<tag>` to any remote ref to pin the clone to a specific Git tag:

```bash
# Pin to a specific release tag
bp init github:username/repo@v0.2.9

# Pin via full URL
bp init https://github.com/username/repo@v1.0.0
```

Each `(url, tag)` pair is cached independently, so different tagged versions of the same repository coexist safely in the local cache.

**Reference Resolution:**

1. Resolution follows the resolver chain priority (Remote → User → Builtin).
2. Remote resolver strips the `@tag` suffix, expands short references (`github:` → `https://github.com/`, `gitlab:` → `https://gitlab.com/`) and bare host/path references (e.g., `github.com/username/repo` → `https://github.com/username/repo`), validates the scheme (`https`, `http`, `ssh`, `git`, `file`), and strips any trailing `.git` suffix so `repo` and `repo.git` share the same cache entry.
3. Local/User and Builtin resolvers match the reference against the template's `name` in `template.yaml`.

---

## Examples

### Complete Workflows

**Create a new Go CLI application:**

```bash
# Initialize with interactive prompts
bp init go-cli

# Add testing framework
cd my-app
bp add go-testing

# Add configuration management
bp add go-config

# Add logging
bp add go-logging
```

**Create a Go API with database:**

```bash
# Initialize API project
bp init go-api user-service \
  --var port=8080

cd user-service

# Add PostgreSQL support
bp add go-database-postgres

# Add Docker configuration
bp add docker

# Add GitHub Actions CI
bp add ci-github-actions

# Add monitoring
bp add prometheus
```

**Non-interactive scripting:**

```bash
#!/bin/bash
# Automated project setup

bp init go-api ./services/inventory \
  --yes \
  --var port=3000 \
  --include go-testing \
  --include go-logging

cd services/inventory

bp add go-database-postgres --yes
bp add docker --yes --force
bp add ci-github-actions --yes

go mod tidy
git init
git add .
git commit -m "Initial commit via Blueprint"
```

**List and explore:**

```bash
# Preview what a template includes
bp init go-api --dry-run

# See all project templates
bp list projects

# Filter addons by tag
bp list addons --tags database
```

---

## Exit Codes

Blueprint defines standard exit codes:

- `0` - Success
- `1` - General error (runtime failures, validation errors, filesystem issues)
- `2` - Misuse of command (invalid arguments or unsupported template type)
- `3` - Template not found

_Note: Exit codes `4` (validation failed), `5` (filesystem error), and `130` (interrupted) are defined constants reserved for granular error reporting._

Use exit codes in scripts:

```bash
if ! bp init go-cli --yes; then
    echo "Failed to initialize project"
    exit 1
fi
```

---

## Getting Help

- `bp --help` - Show available commands
- `bp <command> --help` - Show command-specific help
- `bp <command> <subcommand> --help` - Show subcommand help

**Quick References:**

```bash
bp init --help          # Init command help
bp add -h               # Short help flag
bp list --help          # List command help
```

---

## Tips & Tricks

**Shell Aliases:**

```bash
# ~/.bashrc or ~/.zshrc
alias bpi='bp init'
alias bpa='bp add'
alias bpl='bp list'
```

**Preview Multiple Templates:**

```bash
for template in go-cli go-api node-api-express; do
    echo "=== $template ==="
    bp init $template --dry-run
done
```

**Batch Add Addons:**

```bash
addons=(
    "go-testing"
    "go-logging"
    "go-config"
)

for addon in "${addons[@]}"; do
    bp add "$addon" --yes
done
```

**Targeted Variables:**

Use scoped variables to avoid name collisions or to target specific nodes in a complex composition:

```bash
# Target a specific template by name
bp init go-api --var go-database-postgres:port=5432

# Target a specific node ID (useful if the same template is included multiple times)
bp init complex-project --var #node-1:port=8080 --var #node-2:port=9090
```

---

## Troubleshooting

**Template not found:**

```bash
# List available project templates
bp list projects

# Or list all types
bp list addons

# Check template directory
echo $BLUEPRINT_TEMPLATES_DIR
ls -la ~/.config/blueprint/templates/
```

**Permission denied:**

```bash
# Check output directory permissions
ls -ld ./output-dir

# Use sudo only if necessary
sudo bp init go-cli /opt/my-app
```

**Conflict resolution:**

```bash
# Preview changes first
bp add go-testing --dry-run

# Force overwrite if confident
bp add go-testing --force

# Or handle conflicts interactively
bp add go-testing  # prompts for each conflict
```

**Variables not set:**

```bash
# Use --var flag
bp init go-cli --var app_name=myapp
```

---

## Further Reading

- [Template Specification](template-spec.md) - How to write templates
- [Template Naming](template-naming.md) - Naming conventions
- [Architecture](architecture.md) - How Blueprint works internally
