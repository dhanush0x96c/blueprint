// Package scaffold orchestrates template tree resolution, variable collection, rendering, and file writing.
package scaffold

import (
	"fmt"
	"path/filepath"

	"github.com/dhanush0x96c/blueprint/internal/prompt"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/template/composer"
	"github.com/dhanush0x96c/blueprint/internal/template/engine"
	"github.com/dhanush0x96c/blueprint/internal/vars"
)

// Scaffolder orchestrates the complete scaffolding process
type Scaffolder struct {
	engine       *engine.Engine
	promptEngine *prompt.Engine
	writer       *Writer
}

// NewScaffolder creates a new scaffolder with the given template resolver.
func NewScaffolder(resolver composer.Resolver) *Scaffolder {
	return &Scaffolder{
		engine:       engine.NewEngine(resolver),
		promptEngine: prompt.NewEngine(),
		writer:       NewWriter(),
	}
}

// Options contains options for scaffolding
type Options struct {
	TemplateRef     template.Ref    // Template reference to scaffold
	OutputDir       string          // Output directory for scaffolded files
	Variables       vars.Variables  // Pre-provided variables
	EnabledIncludes map[string]bool // Pre-selected includes (skip prompt)
	Interactive     bool            // Whether to prompt for variables
	DryRun          bool            // If true, don't write files
	Overwrite       bool            // Whether to overwrite existing files
}

// Result contains the results of a scaffolding operation
type Result struct {
	FilesWritten []string            // List of files written
	FilesSkipped []string            // List of files skipped (already exist)
	PostInitCmds []template.PostInit // Post-init commands to run
}

// Scaffold performs the complete scaffolding operation
func (s *Scaffolder) Scaffold(opts Options) (*Result, error) {
	tree, err := s.resolveTemplateTree(opts)
	if err != nil {
		return nil, err
	}

	contexts, err := s.collectVariables(tree, opts)
	if err != nil {
		return nil, err
	}

	outputDir := opts.OutputDir
	if outputDir == "" {
		outputDir, err = projectNameForNode(tree, contexts)
		if err != nil {
			return nil, err
		}
	}

	// TODO: validate the target directory for addon templates (e.g., reject existing non-directory paths).
	if tree.Template.Type != template.TypeAddon && !opts.Overwrite && !opts.DryRun {
		if err := s.writer.ValidateOutputDir(outputDir); err != nil {
			return nil, err
		}
	}

	renderResult, err := s.render(tree, contexts)
	if err != nil {
		return nil, err
	}

	written, skipped, err := s.writeFiles(tree, renderResult, contexts, outputDir, opts)
	if err != nil {
		return nil, err
	}

	return &Result{
		FilesWritten: written,
		FilesSkipped: skipped,
		PostInitCmds: tree.AllPostInit(),
	}, nil
}

func (s *Scaffolder) resolveTemplateTree(opts Options) (*template.Node, error) {
	var confirm template.ConfirmIncludes
	if opts.Interactive {
		// FIXME: respect opts.EnabledIncludes (--include/--exclude) in interactive mode
		// by locking in flag overrides and prompting only for undecided addons.
		confirm = s.promptEngine.PromptIncludes
	} else {
		confirm = s.confirmIncludesFromOptions(opts.EnabledIncludes)
	}

	tree, err := s.engine.GetFullTree(opts.TemplateRef, confirm)
	if err != nil {
		return nil, err
	}

	return tree, nil
}

func (s *Scaffolder) confirmIncludesFromOptions(enabledIncludes map[string]bool) template.ConfirmIncludes {
	return func(includes []template.Include) ([]template.Include, error) {
		var enabled []template.Include
		for _, inc := range includes {
			isEnabled := inc.EnabledByDefault
			if enabledIncludes != nil {
				if val, ok := enabledIncludes[inc.Ref]; ok {
					isEnabled = val
				}
			}
			if isEnabled {
				enabled = append(enabled, inc)
			}
		}
		return enabled, nil
	}
}

func (s *Scaffolder) collectVariables(tree *template.Node, opts Options) (template.RenderContexts, error) {
	pipeline := newVariablePipeline(tree, s.engine, s.promptEngine, opts)
	return pipeline.Collect()
}

func (s *Scaffolder) render(tree *template.Node, contexts template.RenderContexts) (*template.RenderResult, error) {
	renderResult, err := s.engine.RenderNode(tree, contexts)
	if err != nil {
		return nil, fmt.Errorf("failed to render template tree: %w", err)
	}
	return renderResult, nil
}

func (s *Scaffolder) writeFiles(
	tree *template.Node,
	renderResult *template.RenderResult,
	contexts template.RenderContexts,
	outputDir string,
	opts Options,
) ([]string, []string, error) {
	if opts.DryRun {
		// TODO: collect and report the files that would be written/skipped in dry-run mode
		return make([]string, 0), make([]string, 0), nil
	}

	files, err := s.collectFiles(tree, renderResult, contexts)
	if err != nil {
		return nil, nil, err
	}

	writeResult, err := s.writer.WriteFiles(outputDir, files, opts.Overwrite)
	if err != nil {
		return nil, nil, err
	}

	return writeResult.Written, writeResult.Skipped, nil
}

func (s *Scaffolder) collectFiles(
	tree *template.Node,
	renderResult *template.RenderResult,
	contexts template.RenderContexts,
) ([]template.RenderedFile, error) {
	var collected []template.RenderedFile
	seen := make(map[string]string)

	if err := s.collectNodeFiles(tree, renderResult, contexts, "", seen, &collected); err != nil {
		return nil, err
	}

	return collected, nil
}

func (s *Scaffolder) collectNodeFiles(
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
		childRelDir, err := s.resolveNodeOutputDir(child, contexts, relDir)
		if err != nil {
			return err
		}
		if err := s.collectNodeFiles(child, renderResult, contexts, childRelDir, seen, collected); err != nil {
			return err
		}
	}

	return nil
}

func (s *Scaffolder) resolveNodeOutputDir(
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
