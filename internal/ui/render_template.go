package ui

import (
	"io"

	"github.com/dhanush0x96c/blueprint/internal/cli"
	"github.com/dhanush0x96c/blueprint/internal/template"
)

func renderTemplateNotFound(w io.Writer, err *template.NotFoundError) {
	write(w, "✗ Template not found: %s\n", err.Name)
	writeln(w, "")
	writeln(w, "Hint:")
	writeln(w, "  Run `blueprint list` to see available templates.")
}

func renderInvalidTemplateType(w io.Writer, err *cli.InvalidTemplateTypeError) {
	write(w, "✗ Invalid template type: %s\n", err.Type)
	writeln(w, "")
	writeln(w, "Hint:")
	writeln(w, "  Valid types are: projects, features, components")
}
