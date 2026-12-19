package scaffold_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dhanush0x96c/blueprint/internal/scaffold"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriter_ValidateOutputDir(t *testing.T) {
	writer := scaffold.NewWriter()

	t.Run("non-existent directory", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "does-not-exist")
		assert.NoError(t, writer.ValidateOutputDir(dir))
	})

	t.Run("empty directory", func(t *testing.T) {
		dir := t.TempDir()
		assert.NoError(t, writer.ValidateOutputDir(dir))
	})

	t.Run("non-empty directory", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "file.txt"), []byte("hi"), 0644))

		err := writer.ValidateOutputDir(dir)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "is not empty")
	})

	t.Run("path is a file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "file.txt")
		require.NoError(t, os.WriteFile(path, []byte("hi"), 0644))

		err := writer.ValidateOutputDir(path)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "is not a directory")
	})
}
