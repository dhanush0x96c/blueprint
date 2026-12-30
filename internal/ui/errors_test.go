package ui_test

import (
	"bytes"
	"testing"

	"github.com/dhanush0x96c/blueprint/internal/ui"
	"github.com/stretchr/testify/assert"
)

func TestRenderError(t *testing.T) {
	t.Run("without hint", func(t *testing.T) {
		var buf bytes.Buffer
		ui.RenderError(&buf, "something went wrong", "")
		assert.Equal(t, "✗ something went wrong\n", buf.String())
	})

	t.Run("with hint", func(t *testing.T) {
		var buf bytes.Buffer
		ui.RenderError(&buf, "Template not found: missing", "Run `bp list` to see available templates.")
		assert.Equal(t, "✗ Template not found: missing\n\nHint:\n  Run `bp list` to see available templates.\n", buf.String())
	})
}
