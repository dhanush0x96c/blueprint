package cmd

import (
	"errors"
	"fmt"

	"github.com/dhanush0x96c/blueprint/internal/template"
)

// invalidArgumentError is returned when a CLI flag or argument value is invalid.
type invalidArgumentError struct {
	Message string
	Hint    string
}

func (e *invalidArgumentError) Error() string {
	return e.Message
}

// Exit codes as documented in docs/cli.md.
const (
	ExitSuccess          = 0
	ExitGeneralError     = 1
	ExitInvalidArguments = 2
	ExitTemplateNotFound = 3
	// TODO: handle validation, filesystem, and interrupted errors in classifyError (currently reserved in docs/cli.md and fall through to ExitGeneralError).
	ExitValidationFailed = 4
	ExitFilesystemError  = 5
	ExitInterrupted      = 130
)

type classifiedError struct {
	code int
	msg  string
	hint string
}

func classifyError(err error) classifiedError {
	var templateNotFoundErr *template.NotFoundError
	var invalidArgErr *invalidArgumentError

	switch {
	case errors.As(err, &templateNotFoundErr):
		return classifiedError{
			code: ExitTemplateNotFound,
			msg:  fmt.Sprintf("Template not found: %s", templateNotFoundErr.Ref),
			hint: "Run `bp list` to see available templates.",
		}
	case errors.As(err, &invalidArgErr):
		return classifiedError{
			code: ExitInvalidArguments,
			msg:  invalidArgErr.Message,
			hint: invalidArgErr.Hint,
		}
	default:
		return classifiedError{
			code: ExitGeneralError,
			msg:  err.Error(),
		}
	}
}
