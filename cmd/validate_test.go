package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateEmptyOrNewDir(t *testing.T) {
	t.Run("non-existent directory", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "does-not-exist")
		assert.NoError(t, validateEmptyOrNewDir(dir))
	})

	t.Run("empty directory", func(t *testing.T) {
		dir := t.TempDir()
		assert.NoError(t, validateEmptyOrNewDir(dir))
	})

	t.Run("non-empty directory", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "file.txt"), []byte("hi"), 0o644))

		err := validateEmptyOrNewDir(dir)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "is not empty")
	})

	t.Run("path is a file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "file.txt")
		require.NoError(t, os.WriteFile(path, []byte("hi"), 0o644))

		err := validateEmptyOrNewDir(path)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "is not a directory")
	})
}

func TestValidateExistingDir(t *testing.T) {
	t.Run("non-existent directory", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "does-not-exist")
		err := validateExistingDir(dir)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not exist")
	})

	t.Run("path is a file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "file.txt")
		require.NoError(t, os.WriteFile(path, []byte("hi"), 0o644))

		err := validateExistingDir(path)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "is not a directory")
	})

	t.Run("existing empty directory", func(t *testing.T) {
		assert.NoError(t, validateExistingDir(t.TempDir()))
	})

	t.Run("existing non-empty directory", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "file.txt"), []byte("hi"), 0o644))
		assert.NoError(t, validateExistingDir(dir))
	})
}
