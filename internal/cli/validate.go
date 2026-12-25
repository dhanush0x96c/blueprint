package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dhanush0x96c/blueprint/internal/template"
)

// ValidateTemplateTypeArg checks if the given argument is a valid template type filter.
func ValidateTemplateTypeArg(arg string) (template.Type, error) {
	switch strings.ToLower(arg) {
	case "projects":
		return template.TypeProject, nil
	case "addons":
		return template.TypeAddon, nil
	default:
		return "", &InvalidTemplateTypeError{Type: arg}
	}
}

// ValidateExistingDir ensures dir exists and is a directory.
func ValidateExistingDir(dir string) error {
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

// ValidateEmptyOrNewDir ensures dir either does not exist or is an empty directory.
func ValidateEmptyOrNewDir(dir string) error {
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
