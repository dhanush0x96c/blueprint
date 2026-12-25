package scaffold

import (
	"fmt"
	"path/filepath"

	"github.com/dhanush0x96c/blueprint/internal/template"
)

func collectFiles(
	tree *template.Node,
	renderResult *template.RenderResult,
	contexts template.RenderContexts,
) ([]template.RenderedFile, error) {
	var collected []template.RenderedFile
	seen := make(map[string]string)

	if err := collectNodeFiles(tree, renderResult, contexts, "", seen, &collected); err != nil {
		return nil, err
	}

	return collected, nil
}

func collectNodeFiles(
	node *template.Node,
	renderResult *template.RenderResult,
	contexts template.RenderContexts,
	relDir string,
	seen map[string]string,
	collected *[]template.RenderedFile,
) error {
	source := fmt.Sprintf("%s (ID: %s)", node.Template.Name, node.ID)

	for _, file := range renderResult.Files[node.ID] {
		relPath := filepath.Clean(filepath.Join(relDir, file.Path))
		if existing, exists := seen[relPath]; exists {
			if existing == source {
				// TODO: move same-node duplicate path validation to template validator (static) and renderer (dynamic).
				return fmt.Errorf("file conflict on %q: produced multiple times by %s", relPath, source)
			}
			// TODO: handle merge conflicts between overlapping rendered files instead of returning an error.
			return fmt.Errorf("file conflict on %q: produced by both %s and %s", relPath, existing, source)
		}
		seen[relPath] = source
		*collected = append(*collected, template.RenderedFile{
			Path:    relPath,
			Content: file.Content,
		})
	}

	for _, child := range node.Children {
		childRelDir, err := resolveNodeOutputDir(child, contexts, relDir)
		if err != nil {
			return err
		}
		if err := collectNodeFiles(child, renderResult, contexts, childRelDir, seen, collected); err != nil {
			return err
		}
	}

	return nil
}

func resolveNodeOutputDir(
	node *template.Node,
	contexts template.RenderContexts,
	parentDir string,
) (string, error) {
	if node.Template.Type != template.TypeProject {
		return parentDir, nil
	}

	if node.Mount != "" {
		return filepath.Join(parentDir, node.Mount), nil
	}

	projectName, err := projectNameForNode(node, contexts)
	if err != nil {
		return "", err
	}

	return filepath.Join(parentDir, projectName), nil
}

func projectNameForNode(node *template.Node, contexts template.RenderContexts) (string, error) {
	ctx, ok := contexts[node.ID]
	if !ok {
		return "", fmt.Errorf("no context found for template %s (ID: %s)", node.Template.Name, node.ID)
	}

	return node.Template.ProjectName(ctx)
}
