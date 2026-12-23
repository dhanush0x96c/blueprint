// Package cli provides CLI validation logic and error types.
package cli

import "fmt"

// InvalidTemplateTypeError is returned when an invalid template type is provided.
type InvalidTemplateTypeError struct {
	Type string
}

func (e *InvalidTemplateTypeError) Error() string {
	return fmt.Sprintf("invalid template type: %s", e.Type)
}

// InvalidArgumentError is returned when a CLI flag or argument value is invalid.
type InvalidArgumentError struct {
	Message string
}

func (e *InvalidArgumentError) Error() string {
	return e.Message
}
