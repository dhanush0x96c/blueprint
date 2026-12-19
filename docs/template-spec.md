# Blueprint Template Specification

This document defines the authoritative specification for Blueprint templates. All templates — whether projects or
addons — MUST follow this format.

Blueprint is built around a single core principle:

> Everything is a template.

Projects and addons share the exact same structure and are processed by the same engine.

## Table of Contents

- [1. Template File Location](#1-template-file-location)
- [2. Top-Level Fields](#2-top-level-fields)
  - [2.1 `name`](#21-name)
  - [2.2 `type`](#22-type)
  - [2.3 `description`](#23-description)
  - [2.4 `tags`](#24-tags)
- [3. Variables](#3-variables)
  - [3.1 Variable Fields](#31-variable-fields)
  - [3.2 Roles](#32-roles)
- [4. Includes (Template Composition)](#4-includes-template-composition)
  - [4.1 Fields](#41-fields)
  - [4.2 Resolution Rules](#42-resolution-rules)
  - [4.3 Mount and Inheritance](#43-mount-and-inheritance)
- [5. Files](#5-files)
  - [5.1 Fields](#51-fields)
  - [5.2 File Processing](#52-file-processing)
  - [5.3 Directory Processing](#53-directory-processing)
  - [5.4 Rendering Context](#54-rendering-context)
- [6. Post-Init Commands](#6-post-init-commands)
- [7. Validation Rules](#7-validation-rules)
- [8. Design Principles](#8-design-principles)

---

## 1. Template File Location

Each template MUST live in its own directory and contain a `template.yaml` file at its root.

Example:

```text
templates/
  projects/
    go-cli/
      template.yaml
      main.go.tmpl
```

The canonical template system structure is documented in the repository README and reflected in the reference directory
layout.

---

## 2. Top-Level Fields

Every `template.yaml` defines the following top-level metadata fields:

```yaml
name: go-cli
type: project|addon
description: "Short human-readable description"
tags: ["web", "api", "cli"]
```

| Field         | Required | Description                                   |
| ------------- | -------- | --------------------------------------------- |
| `name`        | Yes      | Unique template identifier                    |
| `type`        | Yes      | Template type (`project` or `addon`)          |
| `description` | No       | Short human-readable description              |
| `tags`        | No       | List of tags for categorization and discovery |

### 2.1 `name`

- Unique within its namespace.
- Lowercase, kebab-case recommended.

### 2.2 `type`

Allowed values:

- `project`
- `addon`

Both types share the same schema and are loaded, composed, and rendered by the same engine. However, `type` affects validation, output directory resolution, and listing:

- **Validation:** Only `project` templates must define a single `string` variable with `role: project_name`. Addons cannot include projects, and only addon includes are rejected when duplicated at the same level.
- **Output directory:** Non-root `project` templates are written into a subdirectory (`mount`, or their `project_name` if unset). Non-root `addon` templates always write directly into the parent directory (`mount` is ignored).
- **Listing & UI:** `blueprint list` sorts `project` templates before `addon` templates, color-codes them differently, and filters by an optional positional argument (`projects` or `addons`).

### 2.3 `description`

- Short explanation displayed in `blueprint list`.

### 2.4 `tags`

- List of tags for categorization and filtering.
- Lowercase, kebab-case recommended.
- Examples: `["web", "api", "cli", "microservice", "testing"]`

---

## 3. Variables

Templates may declare interactive variables.

```yaml
variables:
  - name: app_name
    prompt: "What is your application name?"
    type: string
    role: project_name
    default: my-app
```

### 3.1 Variable Fields

| Field     | Required | Description                                      |
| --------- | -------- | ------------------------------------------------ |
| `name`    | Yes      | Unique identifier                                |
| `prompt`  | Yes      | Question shown to user                           |
| `type`    | Yes      | `string`, `int`, `bool`, `select`, `multiselect` |
| `default` | No       | Default value                                    |
| `role`    | No       | Special semantic meaning                         |
| `options` | Cond.    | List of options for `select` and `multiselect`   |

### 3.2 Roles

Roles provide semantic meaning to variables.

Currently supported roles:

#### `project_name`

This role defines the canonical name of the generated project.

**STRICT RULES:**

- Only templates of type `project` MUST have exactly one variable with `role: project_name`.
- Templates of type `addon` SHOULD NOT have a `project_name` role.
- The variable with this role MUST be of type `string`.

This guarantees:

- Deterministic output directory naming
- Predictable module name resolution
- Clear ownership of the root project identity

---

## 4. Includes (Template Composition)

Templates may include other templates.

```yaml
includes:
  - ref: go-testing
    enabled_by_default: true
```

### 4.1 Fields

| Field                | Required | Description                                                                                                                                                                           |
| -------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ref`                | Yes      | Template reference (local/builtin name, or remote ref such as `github:user/repo`, `gitlab:user/repo`, `host/path`, or `https`/`http`/`ssh`/`git`/`file` URL, with optional `@tag`)     |
| `enabled_by_default` | No       | Default inclusion state (default: `false`)                                                                                                                                            |
| `mount`              | No       | Subdirectory to place the included template (projects only)                                                                                                                           |
| `inherits`           | No       | Mapping of parent variables to child variables                                                                                                                                        |

### 4.2 Resolution Rules

- Includes are resolved recursively.
- Cycles MUST be detected and rejected.
- Each node in the resolved template tree keeps its own isolated variable context; parent values are only passed to children explicitly listed in `inherits`.
- Files are rendered and tracked per node, then written relative to that node's resolved output directory.

### 4.3 Mount and Inheritance

#### `mount`

When a `project` template includes another `project` template, the `mount` field specifies the subdirectory where the included project will be scaffolded. If `mount` is not provided, the included project's `project_name` variable is used as the directory name.

`mount` has no effect when including `addon` templates.

#### `inherits`

The `inherits` field allows a parent template to pass its variable values to an included template. This is useful for sharing configuration (like `app_name`) without prompting the user twice.

```yaml
includes:
  - ref: go-api
    inherits:
      api_name: project_name # child variable 'api_name' takes value of parent 'project_name'
```

---

## 5. Files

Templates define files to be rendered or copied.

```yaml
files:
  - src: "main.go.tmpl"
    dest: "main.go"
  - src: "static/"
    dest: "static/"
```

### 5.1 Fields

| Field  | Required | Description                                                                         |
| ------ | -------- | ----------------------------------------------------------------------------------- |
| `src`  | Yes      | Source file or directory relative to template root                                  |
| `dest` | Yes      | Output path relative to the node's resolved output directory (can be a Go template) |

### 5.2 File Processing

Files are processed based on their extension:

- **Template files (`.tmpl`)**: Rendered using Go `text/template` with all collected variables. The `.tmpl` extension is stripped from the output.
- **Non-template files**: Copied as-is without any processing.

The `dest` field itself is also processed as a template, allowing for dynamic file paths:

```yaml
files:
  - src: "handler.go.tmpl"
    dest: "internal/handlers/{{ .handler_name }}.go"
```

### 5.3 Directory Processing

When `src` is a directory, Blueprint recursively processes all files within:

- Each file with `.tmpl` extension is rendered and the `.tmpl` extension is automatically stripped from the output filename.
- All other files are copied without modification.
- The directory structure is preserved in the destination.

### 5.4 Rendering Context

- Uses Go `text/template`.
- Each template node is rendered with its own isolated context containing its collected variables and any values inherited from its parent via `inherits`.

#### Template Functions

Blueprint provides a set of built-in functions for use in templates:

- **Strings:** `toLower`, `toUpper`, `title`, `trim`, `trimLeft`, `trimRight`, `replace`, `contains`, `hasPrefix`, `hasSuffix`, `split`, `join`.
- **Paths:** `base`, `dir`, `ext`, `joinPath`.
- **Conversions:** `toString`, `toInt`, `toBool`.
- **Utilities:** `default`, `empty`, `coalesce`.

Example usage:
`{{ .app_name | toLower }}`
`{{ default "default_value" .optional_var }}`

---

## 6. Post-Init Commands

Templates may define commands suggested for execution after scaffolding.

```yaml
post_init:
  - command: "go mod tidy"
    workdir: "./"
```

### 6.1 Fields

| Field     | Required | Description                                          |
| --------- | -------- | ---------------------------------------------------- |
| `command` | Yes      | Command to execute                                   |
| `workdir` | No       | Working directory for the command (relative to root) |

Post-init commands from composed templates are collected in resolution order and displayed in the result summary upon completion.

---

## 7. Validation Rules

A valid template MUST satisfy:

- Required top-level fields present (`name`, `type`).
- Required fields present on nested entries: variable (`name`, `prompt`, `type`), include (`ref`), file (`src`, `dest`), post-init (`command`).
- `type` is one of `project`, `addon`.
- `project` templates MUST have exactly one `project_name` role variable, and it MUST be of type `string`.
- Variable names MUST be unique within a template.
- Addons MUST NOT include project templates.
- Addons CANNOT be included twice at the same level.
- No cyclic includes.
- All referenced template paths exist.
- All referenced `src` files exist.
- Variable `options` are required for `select` and `multiselect` types, forbidden for all other types, and must be non-empty and unique.
- Default values must match the variable `type`, and for `select`/`multiselect` must be valid members of `options`.

Validation occurs before any filesystem writes.

---

## 8. Design Principles

The specification enforces:

- Single responsibility per template
- Infinite composition
- Deterministic output
- Explicit validation
- Zero hidden magic

Projects and addons share the same schema and pipeline, with `type`-specific rules enforced explicitly during validation and output directory resolution.

The result is a minimal, composable, and predictable scaffolding system aligned with the core design philosophy
documented in the project.
