package ui_test

import (
	"bytes"
	"testing"

	"github.com/dhanush0x96c/blueprint/internal/ui"
	"github.com/dhanush0x96c/blueprint/internal/version"
	"github.com/stretchr/testify/assert"
)

func TestRenderVersion(t *testing.T) {
	info := version.Info{
		Version:   "1.2.3",
		GitCommit: "abc1234",
		BuildDate: "2026-01-01",
	}

	t.Run("default output", func(t *testing.T) {
		var buf bytes.Buffer
		ui.RenderVersion(&buf, info, false)
		assert.Equal(t, "Blueprint 1.2.3\n", buf.String())
	})

	t.Run("verbose output", func(t *testing.T) {
		var buf bytes.Buffer
		ui.RenderVersion(&buf, info, true)
		assert.Equal(t, "Blueprint 1.2.3\nGit Commit: abc1234\nBuild Date: 2026-01-01\n", buf.String())
	})
}
