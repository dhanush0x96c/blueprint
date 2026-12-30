package cmd

import (
	"errors"
	"fmt"

	"github.com/dhanush0x96c/blueprint/internal/cli"
	"github.com/dhanush0x96c/blueprint/internal/template"
)

// Exit codes as documented in docs/cli.md.
const (
	ExitSuccess          = 0
	ExitGeneralError     = 1
	ExitInvalidArguments = 2
	ExitTemplateNotFound = 3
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
	var invalidTemplateTypeErr *cli.InvalidTemplateTypeError
	var invalidArgErr *cli.InvalidArgumentError

	switch {
	case errors.As(err, &templateNotFoundErr):
		return classifiedError{
			code: ExitTemplateNotFound,
			msg:  fmt.Sprintf("Template not found: %s", templateNotFoundErr.Ref),
			hint: "Run `bp list` to see available templates.",
		}
	case errors.As(err, &invalidTemplateTypeErr):
		return classifiedError{
			code: ExitInvalidArguments,
			msg:  fmt.Sprintf("Invalid template type: %s", invalidTemplateTypeErr.Type),
			hint: "Valid types are: projects, addons",
		}
	case errors.As(err, &invalidArgErr):
		return classifiedError{
			code: ExitInvalidArguments,
			msg:  invalidArgErr.Message,
		}
	default:
		return classifiedError{
			code: ExitGeneralError,
			msg:  err.Error(),
		}
	}
}
