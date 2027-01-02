package cmd

import (
	"fmt"
	"strings"

	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/vars"
)

// parseTemplateType normalizes a template type filter value, accepting both singular and plural forms.
func parseTemplateType(arg string) (template.Type, bool) {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "project", "projects":
		return template.TypeProject, true
	case "addon", "addons":
		return template.TypeAddon, true
	default:
		return "", false
	}
}

// parseVarFlags parses --var flag values into structured global, name-scoped, and node-scoped variables.
func parseVarFlags(flags []string) (vars.Variables, error) {
	parsed := vars.Variables{
		Global:       make(map[string]string),
		NameSpecific: make(map[string]map[string]string),
		NodeSpecific: make(map[string]map[string]string),
	}

	if len(flags) == 0 {
		return parsed, nil
	}

	for _, f := range flags {
		scope, key, value, err := parseVarFlag(f)
		if err != nil {
			return parsed, err
		}

		if strings.HasPrefix(scope, "#") {
			nodeID := scope[1:]
			if parsed.NodeSpecific[nodeID] == nil {
				parsed.NodeSpecific[nodeID] = make(map[string]string)
			}
			parsed.NodeSpecific[nodeID][key] = value
			continue
		}

		if scope != "" {
			if parsed.NameSpecific[scope] == nil {
				parsed.NameSpecific[scope] = make(map[string]string)
			}
			parsed.NameSpecific[scope][key] = value
			continue
		}

		parsed.Global[key] = value
	}

	return parsed, nil
}

func parseVarFlag(flag string) (scope, key, value string, err error) {
	left, value, ok := strings.Cut(flag, "=")
	if !ok {
		return "", "", "", &invalidArgumentError{
			Message: fmt.Sprintf("invalid variable format %q: expected key=value", flag),
		}
	}

	if !strings.Contains(left, ":") {
		return "", left, value, nil
	}

	scope, key, ok = strings.Cut(left, ":")
	if !ok || key == "" {
		return "", "", "", &invalidArgumentError{
			Message: fmt.Sprintf("invalid variable format %q: expected scope:key=value", flag),
		}
	}

	return scope, key, value, nil
}

// parseIncludeFlags parses --include and --exclude flag values into a map of template names to enabled state.
func parseIncludeFlags(includeFlags, excludeFlags []string) (map[string]bool, error) {
	if len(includeFlags) == 0 && len(excludeFlags) == 0 {
		return nil, nil
	}

	includes := make(map[string]bool)

	// Process include flags
	for _, name := range includeFlags {
		if name == "" {
			return nil, &invalidArgumentError{
				Message: "invalid include flag: empty template name",
			}
		}
		includes[name] = true
	}

	// Process exclude flags
	for _, name := range excludeFlags {
		if name == "" {
			return nil, &invalidArgumentError{
				Message: "invalid exclude flag: empty template name",
			}
		}
		if _, exists := includes[name]; exists {
			return nil, &invalidArgumentError{
				Message: fmt.Sprintf("template %q cannot be both included and excluded", name),
			}
		}
		includes[name] = false
	}

	return includes, nil
}
