package cmd

import (
	"errors"
	"fmt"
	"testing"

	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/stretchr/testify/assert"
)

func TestClassifyError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want classifiedError
	}{
		{
			name: "template not found",
			err:  &template.NotFoundError{Ref: "missing"},
			want: classifiedError{
				code: ExitTemplateNotFound,
				msg:  "Template not found: missing",
				hint: "Run `bp list` to see available templates.",
			},
		},
		{
			name: "wrapped template not found",
			err:  fmt.Errorf("resolve: %w", &template.NotFoundError{Ref: "missing"}),
			want: classifiedError{
				code: ExitTemplateNotFound,
				msg:  "Template not found: missing",
				hint: "Run `bp list` to see available templates.",
			},
		},
		{
			name: "invalid argument with hint",
			err:  &invalidArgumentError{Message: "invalid template type: bogus", Hint: "Valid types are: projects, addons"},
			want: classifiedError{
				code: ExitInvalidArguments,
				msg:  "invalid template type: bogus",
				hint: "Valid types are: projects, addons",
			},
		},
		{
			name: "invalid argument",
			err:  &invalidArgumentError{Message: "bad arg"},
			want: classifiedError{
				code: ExitInvalidArguments,
				msg:  "bad arg",
			},
		},
		{
			name: "wrapped invalid argument",
			err:  fmt.Errorf("validate: %w", &invalidArgumentError{Message: "bad arg"}),
			want: classifiedError{
				code: ExitInvalidArguments,
				msg:  "bad arg",
			},
		},
		{
			name: "general error",
			err:  errors.New("boom"),
			want: classifiedError{
				code: ExitGeneralError,
				msg:  "boom",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, classifyError(tt.err))
		})
	}
}
