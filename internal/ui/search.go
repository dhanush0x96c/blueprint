package ui

import (
	"fmt"
	"io"
	"strconv"

	"github.com/dhanush0x96c/blueprint/internal/search"
	"github.com/fatih/color"
)

var (
	headerColor = color.New(color.FgHiWhite, color.Bold, color.Underline)
	metaColor   = color.New(color.FgWhite)
)

// RenderSearchResults renders remote template search results as a colored table.
func RenderSearchResults(w io.Writer, results []search.Result) {
	if len(results) == 0 {
		writeln(w, "No templates found.")
		return
	}

	refWidth := len("REF")
	typeWidth := len("TYPE")
	starsWidth := len("STARS")
	updatedWidth := len("UPDATED")

	rows := make([]struct {
		ref     string
		typ     string
		stars   string
		updated string
		desc    string
	}, 0, len(results))

	for _, r := range results {
		updated := "-"
		if !r.UpdatedAt.IsZero() {
			updated = r.UpdatedAt.Format("2006-01-02")
		}
		typ := string(r.Type)
		stars := strconv.Itoa(r.Stars)

		if len(r.Ref) > refWidth {
			refWidth = len(r.Ref)
		}
		if len(typ) > typeWidth {
			typeWidth = len(typ)
		}
		if len(stars) > starsWidth {
			starsWidth = len(stars)
		}
		if len(updated) > updatedWidth {
			updatedWidth = len(updated)
		}

		rows = append(rows, struct {
			ref     string
			typ     string
			stars   string
			updated string
			desc    string
		}{
			ref:     r.Ref,
			typ:     typ,
			stars:   stars,
			updated: updated,
			desc:    r.Description,
		})
	}

	refWidth += columnPadding
	typeWidth += columnPadding
	starsWidth += columnPadding
	updatedWidth += columnPadding

	_, _ = headerColor.Fprintf(w, "%-*s %-*s %-*s %-*s %s\n",
		refWidth, "REF",
		typeWidth, "TYPE",
		starsWidth, "STARS",
		updatedWidth, "UPDATED",
		"DESCRIPTION",
	)

	for i, row := range rows {
		_, _ = nameColor.Fprintf(w, "%-*s ", refWidth, row.ref)
		if row.typ != "" {
			_, _ = colorForType(results[i].Type).Fprintf(w, "%-*s ", typeWidth, row.typ)
		} else {
			write(w, "%s", fmt.Sprintf("%-*s ", typeWidth, "-"))
		}
		_, _ = metaColor.Fprintf(w, "%-*s ", starsWidth, row.stars)
		_, _ = metaColor.Fprintf(w, "%-*s ", updatedWidth, row.updated)
		_, _ = descColor.Fprintln(w, row.desc)
	}
}
