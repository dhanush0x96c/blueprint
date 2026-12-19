package ui

import (
	"io"

	"github.com/dhanush0x96c/blueprint/internal/scaffold"
)

// RenderResult prints a summary of the scaffolding result to stdout.
func RenderResult(w io.Writer, result *scaffold.Result) {
	renderResult(w, result, false)
}

// RenderDryRunResult prints a summary of what scaffolding would do without writing files.
func RenderDryRunResult(w io.Writer, result *scaffold.Result) {
	renderResult(w, result, true)
}

func renderResult(w io.Writer, result *scaffold.Result, dryRun bool) {
	if len(result.FilesWritten) > 0 {
		if dryRun {
			writeln(w, "\nFiles to be written (dry run):")
		} else {
			writeln(w, "\nFiles written:")
		}
		for _, f := range result.FilesWritten {
			write(w, "  ✓ %s\n", f)
		}
	}

	if len(result.PostInitCmds) > 0 {
		writeln(w, "\nPost-init commands:")
		for _, cmd := range result.PostInitCmds {
			write(w, "  $ %s\n", cmd.Command)
		}
	}

	if len(result.FilesWritten) == 0 {
		writeln(w, "No files were written.")
	} else if dryRun {
		writeln(w, "Dry run complete. No files were written.")
	}
}
