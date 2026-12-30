// Package ui provides terminal output formatting and user interface helpers.
package ui

import "io"

// RenderError formats and writes an error message with an optional hint.
func RenderError(w io.Writer, msg, hint string) {
	write(w, "✗ %s\n", msg)
	if hint != "" {
		writeln(w, "")
		writeln(w, "Hint:")
		write(w, "  %s\n", hint)
	}
}
