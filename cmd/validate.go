package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dhanush0x96c/blueprint/internal/template"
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

// validateExistingDir ensures dir exists and is a directory.
func validateExistingDir(dir string) error {
	info, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("target directory %s does not exist", dir)
	}
	if err != nil {
		return fmt.Errorf("failed to check target directory: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("target path %s exists and is not a directory", dir)
	}

	return nil
}

// validateEmptyOrNewDir ensures dir either does not exist or is an empty directory.
func validateEmptyOrNewDir(dir string) error {
	info, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to check output directory: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("output path %s exists and is not a directory", dir)
	}

	f, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("failed to open output directory: %w", err)
	}
	defer func() { _ = f.Close() }()

	_, err = f.Readdirnames(1)
	if err == nil {
		return fmt.Errorf("output directory %s is not empty", dir)
	}
	if !errors.Is(err, io.EOF) {
		return fmt.Errorf("failed to read output directory: %w", err)
	}

	return nil
}
