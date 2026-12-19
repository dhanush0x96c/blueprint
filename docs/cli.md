# Blueprint CLI Reference

Complete command-line reference for Blueprint, the universal project scaffolding tool.

## Table of Contents

- [Global Options](#global-options)
- [Commands](#commands)
  - [blueprint init](#blueprint-init)
  - [blueprint add](#blueprint-add)
  - [blueprint list](#blueprint-list)
  - [blueprint search](#blueprint-search)
  - [blueprint version](#blueprint-version)
  - [blueprint completion](#blueprint-completion)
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

---

## Commands

### blueprint init

Initialize a new project from a template.

```bash
blueprint init <template-ref> [output-dir] [flags]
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
blueprint init go-cli

# Remote template via short reference
blueprint init github:username/repo

# Remote template pinned to a specific tag
blueprint init github:username/repo@v0.2.9

# Remote template via full URL
blueprint init https://gitlab.com/username/repo

# Non-interactive with scoped variables
blueprint init go-api --yes \
  --var app_name=my-service \
  --var go-database-postgres:port=5432

# Custom output directory
blueprint init python-api-fastapi ./backend

# Force-enable specific addons
blueprint init go-cli --include go-testing

# Dry run to preview
blueprint init node-api-express --dry-run

# Skip confirmation on overwrite
blueprint init go-cli existing-dir --force
```

**Interactive Prompts:**

When run without `--yes`, Blueprint will:

1. Offer optional addons (from template includes)
2. Prompt for required variables (with defaults pre-filled)

Press `Ctrl+C` at any prompt to cancel safely.

---

### blueprint add

> **Status: Not yet implemented**

Add addons to an existing project.

```bash
blueprint add <template-name> [flags]
```

**Arguments:**

- `<template-name>` - Addon template to add

**Flags:**

```text
--target string          Target directory (default: current directory)
--var stringArray        Set template variable (supports scoping)
--yes, -y                Skip interactive prompts
--force, -f              Overwrite existing files
--merge                  Attempt to merge conflicts intelligently
```

**Examples:**

```bash
# Add testing to current project
blueprint add go-testing

# Add Docker configuration
blueprint add docker

# Add multiple addons
blueprint add go-logging
blueprint add go-database-postgres

# Add to specific directory
blueprint add node-linting --target ./backend

# Non-interactive mode
blueprint add ci-github-actions --yes

# Preview changes
blueprint add go-config --dry-run
```

**Conflict Resolution:**

When files already exist:

- Blueprint will prompt for each conflict
- Options: `[o]verwrite`, `[s]kip`, `[m]erge`, `[a]bort`
- Use `--force` to overwrite all automatically
- Use `--merge` to attempt intelligent merging

---

### blueprint list

List available templates.

```bash
blueprint list [projects|addons] [flags]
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
blueprint list projects

# List only builtin templates
blueprint list addons --source builtin

# List user-defined addons
blueprint list addons --source user

# Quiet output for scripting
blueprint list projects --quiet

# Filter by tags
blueprint list addons --tags testing,database

# Combine filters
blueprint list addons --source builtin --tags docker,ci-cd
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
$ blueprint list projects --quiet
go-cli
go-api
node-api-express
company-api
```

---

### blueprint search

> **Status: Not yet implemented**

Search templates by name, tags, or language.

```bash
blueprint search <query> [flags]
```

**Arguments:**

- `<query>` - Search term (matches name, description, tags)

**Flags:**

```text
--language string        Filter by language
--type string            Filter by type (project, addon)
--tags stringArray       Filter by tags
--format string          Output format: table, json (default: table)
```

**Examples:**

```bash
# Search for API templates
blueprint search api

# Search with language filter
blueprint search database --language go

# Search by tags
blueprint search --tags rest,http

# Search Go testing addons
blueprint search test --language go --type addon

# Fuzzy matching (automatically applied)
blueprint search "web api"
```

**Search Algorithm:**

- Fuzzy matching on template names
- Full-text search in descriptions
- Tag matching (exact)
- Language filtering (exact)
- Results ranked by relevance

---

### blueprint version

Display version information.

```bash
blueprint version
```

The version command uses the global `--verbose` flag to control output detail.

**Examples:**

```bash
# Basic version
blueprint version

# Detailed version with build info
blueprint version --verbose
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

### blueprint completion

Generate shell completion scripts.

```bash
blueprint completion <shell>
```

**Arguments:**

- `<shell>` - Target shell: `bash`, `zsh`, `fish`, `powershell`

**Examples:**

```bash
# Bash
blueprint completion bash > /etc/bash_completion.d/blueprint

# Zsh
blueprint completion zsh > "${fpath[1]}/_blueprint"

# Fish
blueprint completion fish > ~/.config/fish/completions/blueprint.fish

# PowerShell
blueprint completion powershell > blueprint.ps1
```

**Setup Instructions:**

**Bash:**

```bash
echo 'source <(blueprint completion bash)' >> ~/.bashrc
```

**Zsh:**

```bash
echo 'source <(blueprint completion zsh)' >> ~/.zshrc
# Or for Oh My Zsh users:
mkdir -p ~/.oh-my-zsh/completions
blueprint completion zsh > ~/.oh-my-zsh/completions/_blueprint
```

**Fish:**

```bash
blueprint completion fish > ~/.config/fish/completions/blueprint.fish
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
blueprint init github:username/repo@v0.2.9

# Pin via full URL
blueprint init https://github.com/username/repo@v1.0.0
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
blueprint init go-cli

# Add testing framework
cd my-app
blueprint add go-testing

# Add configuration management
blueprint add go-config

# Add logging
blueprint add go-logging
```

**Create a Go API with database:**

```bash
# Initialize API project
blueprint init go-api user-service \
  --var port=8080

cd user-service

# Add PostgreSQL support
blueprint add go-database-postgres

# Add Docker configuration
blueprint add docker

# Add GitHub Actions CI
blueprint add ci-github-actions

# Add monitoring
blueprint add prometheus
```

**Non-interactive scripting:**

```bash
#!/bin/bash
# Automated project setup

blueprint init go-api ./services/inventory \
  --yes \
  --var port=3000 \
  --include go-testing \
  --include go-logging

cd services/inventory

blueprint add go-database-postgres --yes
blueprint add docker --yes --force
blueprint add ci-github-actions --yes

go mod tidy
git init
git add .
git commit -m "Initial commit via Blueprint"
```

**Search and explore:**

```bash
# Find all Go API templates
blueprint search api --language go

# List all database addons
blueprint search database --type addon

# Preview what a template includes
blueprint init go-api --dry-run

# See all project templates
blueprint list projects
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
if ! blueprint init go-cli --yes; then
    echo "Failed to initialize project"
    exit 1
fi
```

---

## Getting Help

- `blueprint --help` - Show available commands
- `blueprint <command> --help` - Show command-specific help
- `blueprint <command> <subcommand> --help` - Show subcommand help

**Quick References:**

```bash
blueprint init --help          # Init command help
blueprint add -h               # Short help flag
blueprint search --help        # Search syntax
```

---

## Tips & Tricks

**Shell Aliases:**

```bash
# ~/.bashrc or ~/.zshrc
alias bpi='blueprint init'
alias bpa='blueprint add'
alias bpl='blueprint list'
alias bps='blueprint search'
```

**Find Template Before Init:**

```bash
# Search, then use fzf to select
blueprint search api | fzf | awk '{print $2}' | xargs blueprint init
```

**Preview Multiple Templates:**

```bash
for template in go-cli go-api node-api-express; do
    echo "=== $template ==="
    blueprint init $template --dry-run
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
    blueprint add "$addon" --yes
done
```

**Targeted Variables:**

Use scoped variables to avoid name collisions or to target specific nodes in a complex composition:

```bash
# Target a specific template by name
blueprint init go-api --var go-database-postgres:port=5432

# Target a specific node ID (useful if the same template is included multiple times)
blueprint init complex-project --var #node-1:port=8080 --var #node-2:port=9090
```

---

## Troubleshooting

**Template not found:**

```bash
# List available project templates
blueprint list projects

# Or list all types
blueprint list addons

# Search by name
blueprint search <name>

# Check template directory
echo $BLUEPRINT_TEMPLATES_DIR
ls -la ~/.config/blueprint/templates/
```

**Permission denied:**

```bash
# Check output directory permissions
ls -ld ./output-dir

# Use sudo only if necessary
sudo blueprint init go-cli /opt/my-app
```

**Conflict resolution:**

```bash
# Preview changes first
blueprint add go-testing --dry-run

# Force overwrite if confident
blueprint add go-testing --force

# Or handle conflicts interactively
blueprint add go-testing  # prompts for each conflict
```

**Variables not set:**

```bash
# Use --var flag
blueprint init go-cli --var app_name=myapp
```

---

## Further Reading

- [Template Specification](template-spec.md) - How to write templates
- [Template Naming](template-naming.md) - Naming conventions
- [Architecture](architecture.md) - How Blueprint works internally
