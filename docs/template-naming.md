# Blueprint Template Naming Convention

This document defines the official naming convention for all Blueprint templates. The goal is to ensure consistency,
predictability, discoverability, and long‑term scalability across builtin and community templates.

## Table of Contents

- [Core Principles](#core-principles)
- [General Format](#general-format)
- [Template Names vs Paths](#template-names-vs-paths)
- [Archetypes](#archetypes)
  - [Supported Archetypes](#supported-archetypes)
- [Variants](#variants)
  - [Subvariants](#subvariants)
- [Language Positioning](#language-positioning)
- [When to Omit Variants](#when-to-omit-variants)
- [Addons](#addons)
- [GitHub Discovery Topics](#github-discovery-topics)
- [Reserved Patterns](#reserved-patterns)
- [Stability Rules](#stability-rules)
- [Examples (Canonical v1 Set)](#examples-canonical-v1-set)
- [Design Philosophy](#design-philosophy)

---

## Core Principles

1. **Names must be predictable** – Users should be able to guess a template name.
2. **Names must be composable** – Variants should follow a clear structural pattern.
3. **Names must be CLI-friendly** – Short, lowercase, kebab-case only.
4. **Names must reflect architecture, not marketing terms.**

---

## General Format

Templates use kebab-case and follow this structure:

```text
<language>-<archetype>[-<variant>]
```

Where:

- `language` – Primary implementation language (go, node, python, etc.)
- `archetype` – Architectural category (cli, api, lib, worker, etc.)
- `variant` – Optional framework or specialization (express, fastapi, grpc, etc.)

Examples:

```text
go-cli
go-api
go-api-grpc
node-api-express
python-api-fastapi
```

---

## Template Names vs Paths

Blueprint uses a flat namespace for template resolution. While templates may be organized into directories (e.g., `projects/go-api`, `addons/go/testing`), local and builtin templates are referenced in the CLI and in `includes` by their **reference** (for local and builtin templates, this is the template name from `template.yaml`), not their filesystem path. Remote templates are referenced by their short reference (e.g., `github:username/repo`) or full Git URL.

**Names should be unique within a source.** When resolving across sources, Blueprint checks resolvers in precedence order (`remote` → `user` → `builtin`), so a local user template shadows a builtin template with the same name.

---

## Archetypes

Archetypes describe architectural intent. They must remain stable and limited in number.

### Supported Archetypes

- `cli` – Command-line application
- `web` – Web Application
- `api` – HTTP API service (REST or similar)
- `lib` – Reusable library (no executable entrypoint)
- `worker` – Background job processor
- `service` – Long-running service (non-HTTP)

New archetypes should be introduced sparingly.

---

## Variants

Variants specify frameworks or implementation details.

Examples:

- `node-api-express`
- `node-api-fastify`
- `python-api-fastapi`
- `go-api-grpc`

Variants should not duplicate archetype meaning.

Incorrect:

```text
node-web-api-express
```

Correct:

```text
node-api-express
```

---

### Subvariants

Subvariants are additional refinement segments appended after a variant.

```text
python-api-fastapi-sqlalchemy
```

Ordering must follow general → specific:

- `fastapi` → framework
- `sqlalchemy` → persistence integration

Each segment must narrow the implementation of the previous one. Reversing the order is not allowed.

## Language Positioning

Language always appears first.

Correct:

```text
go-api
node-api-express
```

Incorrect:

```text
api-go
express-node
```

---

## When to Omit Variants

If a language has a clear default implementation, the variant may be omitted.

Example:

```text
go-api
```

This implies a canonical HTTP stack defined by Blueprint.

If multiple frameworks are supported, the variant must be explicit:

```text
node-api-express
node-api-fastify
```

---

## Addons

Addons follow the same naming rules when language-specific:

```text
go-database-postgres
go-logging
node-auth-jwt
```

Language-agnostic addons omit the language prefix:

```text
docker
ci-github-actions
license-mit
```

---

## GitHub Discovery Topics

To make a remote template repository discoverable by `bp search`, add the `bp-template` topic on GitHub.

- **Required:** `bp-template` — marks the repository as a Blueprint template.
- **Optional:**
  - `bp-project` — marks the template as a project template (matched by `bp search --type project`).
  - `bp-addon` — marks the template as an addon template (matched by `bp search --type addon`).

Additional topics (such as language or framework names like `go`, `fastapi`, or `docker`) can be used for filtering with `bp search --tags`.

> **Note:** `bp search` filters solely on GitHub repository topics and does not read `template.yaml`. Keep repository topics aligned with `type` and `tags` in `template.yaml` so remote search results stay accurate.

---

## Reserved Patterns

The following patterns are not allowed:

- CamelCase names
- Underscores
- Framework-first naming (e.g., `express-api-node`)
- Redundant segments (e.g., `node-web-api-express`)

---

## Stability Rules

- Template names are part of the public API.
- Renaming a template is a breaking change.
- Archetype vocabulary must remain small and stable.

---

## Examples (Canonical v1 Set)

```text
go-cli
go-api
node-api-express
python-api-fastapi
```

These serve as the baseline pattern for future additions.

---

## Design Philosophy

Blueprint prioritizes:

- Architectural clarity over brevity
- Consistency over clever inference
- Long-term scalability over short-term convenience

Template names should feel mechanical and predictable, not creative or descriptive.

If a name requires explanation, it is likely too complex.
