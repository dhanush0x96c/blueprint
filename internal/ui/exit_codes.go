package ui

import (
	"errors"

	"github.com/dhanush0x96c/blueprint/internal/cli"
	"github.com/dhanush0x96c/blueprint/internal/template"
)

// TODO: move exit code constants and ExitCode mapping into cmd (e.g. cmd/errors.go).

// Exit codes as documented in docs/cli.md
const (
	ExitSuccess          = 0
	ExitGeneralError     = 1
	ExitInvalidArguments = 2
	ExitTemplateNotFound = 3
	ExitValidationFailed = 4
	ExitFilesystemError  = 5
	ExitInterrupted      = 130
)

// ExitCode returns an exit code for a given error.
func ExitCode(err error) int {
	var templateNotFoundErr *template.NotFoundError
	var invalidTemplateTypeErr *cli.InvalidTemplateTypeError
	var invalidArgErr *cli.InvalidArgumentError

	switch {
	case errors.As(err, &templateNotFoundErr):
		return ExitTemplateNotFound
	case errors.As(err, &invalidTemplateTypeErr), errors.As(err, &invalidArgErr):
		return ExitInvalidArguments
	default:
		return ExitGeneralError
	}
}
