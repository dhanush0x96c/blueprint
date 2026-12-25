package scaffold

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/dhanush0x96c/blueprint/internal/template"
)

// Writer handles writing files and directories to disk
type Writer struct {
	defaultPerm os.FileMode
	dirPerm     os.FileMode
}

// NewWriter creates a new file writer with default permissions
func NewWriter() *Writer {
	return &Writer{
		defaultPerm: 0644, // rw-r--r--
		dirPerm:     0755, // rwxr-xr-x
	}
}

// WriteFile writes content to a file, creating parent directories if needed
func (w *Writer) WriteFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := w.EnsureDir(dir); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	if err := os.WriteFile(path, content, w.defaultPerm); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// WriteFiles writes multiple rendered files into the given output directory.
// It returns an error if a file already exists and overwrite is false.
func (w *Writer) WriteFiles(outputDir string, files []template.RenderedFile, overwrite bool) error {
	for _, file := range files {
		fullPath := filepath.Join(outputDir, file.Path)

		// TODO: support interactive conflict resolution and --merge for existing files.
		if !overwrite {
			if _, err := os.Stat(fullPath); err == nil {
				return fmt.Errorf("file already exists: %s", file.Path)
			}
		}

		if err := w.WriteFile(fullPath, file.Content); err != nil {
			return fmt.Errorf("failed to write file %s: %w", file.Path, err)
		}
	}

	return nil
}

// EnsureDir creates a directory and all parent directories if they don't exist
func (w *Writer) EnsureDir(path string) error {
	if path == "" || path == "." {
		return nil
	}

	if err := os.MkdirAll(path, w.dirPerm); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return nil
}
