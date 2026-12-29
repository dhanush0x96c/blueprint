package scaffold_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dhanush0x96c/blueprint/internal/scaffold"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriterWriteFile(t *testing.T) {
	t.Run("creates parent directories and writes content", func(t *testing.T) {
		w := scaffold.NewWriter()
		target := filepath.Join(t.TempDir(), "nested", "dir", "file.txt")

		err := w.WriteFile(target, []byte("hello"))
		require.NoError(t, err)

		content, err := os.ReadFile(target)
		require.NoError(t, err)
		assert.Equal(t, "hello", string(content))
	})

	t.Run("returns error when parent path is a file", func(t *testing.T) {
		w := scaffold.NewWriter()
		blocker := filepath.Join(t.TempDir(), "blocker")
		require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o644))

		err := w.WriteFile(filepath.Join(blocker, "file.txt"), []byte("hello"))
		require.ErrorContains(t, err, "failed to create directory")
	})
}

func TestWriterWriteFiles(t *testing.T) {
	t.Run("writes multiple files", func(t *testing.T) {
		w := scaffold.NewWriter()
		outDir := t.TempDir()
		files := []template.RenderedFile{
			{Path: "a.txt", Content: []byte("alpha")},
			{Path: filepath.Join("sub", "b.txt"), Content: []byte("beta")},
		}

		err := w.WriteFiles(outDir, files, false)
		require.NoError(t, err)

		for _, f := range files {
			content, readErr := os.ReadFile(filepath.Join(outDir, f.Path))
			require.NoError(t, readErr)
			assert.Equal(t, string(f.Content), string(content))
		}
	})

	t.Run("returns error when file exists and overwrite is false", func(t *testing.T) {
		w := scaffold.NewWriter()
		outDir := t.TempDir()
		existing := filepath.Join(outDir, "a.txt")
		require.NoError(t, os.WriteFile(existing, []byte("old"), 0o644))

		err := w.WriteFiles(outDir, []template.RenderedFile{
			{Path: "a.txt", Content: []byte("new")},
		}, false)
		require.ErrorContains(t, err, "file already exists: a.txt")

		content, readErr := os.ReadFile(existing)
		require.NoError(t, readErr)
		assert.Equal(t, "old", string(content))
	})

	t.Run("overwrites existing file when overwrite is true", func(t *testing.T) {
		w := scaffold.NewWriter()
		outDir := t.TempDir()
		existing := filepath.Join(outDir, "a.txt")
		require.NoError(t, os.WriteFile(existing, []byte("old"), 0o644))

		err := w.WriteFiles(outDir, []template.RenderedFile{
			{Path: "a.txt", Content: []byte("new")},
		}, true)
		require.NoError(t, err)

		content, readErr := os.ReadFile(existing)
		require.NoError(t, readErr)
		assert.Equal(t, "new", string(content))
	})
}

func TestWriterEnsureDir(t *testing.T) {
	w := scaffold.NewWriter()

	t.Run("no-ops on empty and dot paths", func(t *testing.T) {
		require.NoError(t, w.EnsureDir(""))
		require.NoError(t, w.EnsureDir("."))
	})

	t.Run("creates nested directories", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "a", "b", "c")
		require.NoError(t, w.EnsureDir(dir))

		info, err := os.Stat(dir)
		require.NoError(t, err)
		assert.True(t, info.IsDir())
	})

	t.Run("returns error when path is an existing file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file")
		require.NoError(t, os.WriteFile(file, []byte("x"), 0o644))

		err := w.EnsureDir(file)
		require.ErrorContains(t, err, "failed to create directory")
	})
}
