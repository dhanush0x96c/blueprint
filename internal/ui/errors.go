// Package ui provides terminal output formatting and user interface helpers.
package ui

import (
	"errors"
	"io"

	"github.com/dhanush0x96c/blueprint/internal/cli"
	"github.com/dhanush0x96c/blueprint/internal/template"
)

// TODO: make RenderError generic (accept message and optional hint strings) and move error classification into cmd/errors.go.

// RenderError dispatches the given error to the appropriate renderer based on its type.
func RenderError(w io.Writer, err error) {
	var templateNotFoundErr *template.NotFoundError
	var invalidTemplateTypeErr *cli.InvalidTemplateTypeError
	var invalidArgErr *cli.InvalidArgumentError

	switch {
	case errors.As(err, &templateNotFoundErr):
		renderTemplateNotFound(w, templateNotFoundErr)
	case errors.As(err, &invalidTemplateTypeErr):
		renderInvalidTemplateType(w, invalidTemplateTypeErr)
	case errors.As(err, &invalidArgErr):
		write(w, "✗ %s\n", invalidArgErr.Message)
	default:
		renderDefault(w, err)
	}
}

func renderDefault(w io.Writer, err error) {
	write(w, "error: %v\n", err)
}
