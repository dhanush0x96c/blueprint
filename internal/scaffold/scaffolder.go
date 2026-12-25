// Package scaffold orchestrates template tree resolution, variable collection, rendering, and file writing.
package scaffold

import (
	"fmt"
	"path/filepath"

	"github.com/dhanush0x96c/blueprint/internal/prompt"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/vars"
)

// Engine defines the template engine operations required by Scaffolder.
type Engine interface {
	Compose(loaded *template.LoadedTemplate, confirm template.ConfirmIncludes) (*template.Node, error)
	ValidateTree(node *template.Node) error
	ValidateContexts(node *template.Node, contexts template.RenderContexts) error
	RenderNode(node *template.Node, contexts template.RenderContexts) (*template.RenderResult, error)
}

// Scaffolder orchestrates the complete scaffolding process
type Scaffolder struct {
	engine       Engine
	promptEngine *prompt.Engine
	writer       *Writer
}

// NewScaffolder creates a new scaffolder with the given template engine.
func NewScaffolder(eng Engine) *Scaffolder {
	return &Scaffolder{
		engine:       eng,
		promptEngine: prompt.NewEngine(),
		writer:       NewWriter(),
	}
}

// PrepareOptions contains options for preparing a scaffolding plan.
type PrepareOptions struct {
	OutputDir       string          // Output directory for scaffolded files
	Variables       vars.Variables  // Pre-provided variables
	EnabledIncludes map[string]bool // Pre-selected includes (skip prompt)
	Interactive     bool            // Whether to prompt for includes and variables
}

// ExecuteOptions contains options for executing a prepared scaffolding plan.
type ExecuteOptions struct {
	DryRun    bool // If true, don't write files
	Overwrite bool // Whether to overwrite existing files
}

// Plan holds the resolved template tree, collected variables, and target output
// directory produced by Prepare before rendering and writing files.
type Plan struct {
	Tree      *template.Node
	Contexts  template.RenderContexts
	OutputDir string
}

// Result contains the results of a scaffolding operation
type Result struct {
	FilesWritten []string            // List of files written (or that would be written in dry-run mode)
	PostInitCmds []template.PostInit // Post-init commands to run
}

// Prepare resolves the template tree, collects variables, and determines the output directory.
func (s *Scaffolder) Prepare(loaded *template.LoadedTemplate, opts PrepareOptions) (*Plan, error) {
	tree, err := s.resolveTemplateTree(loaded, opts)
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

	return &Plan{
		Tree:      tree,
		Contexts:  contexts,
		OutputDir: outputDir,
	}, nil
}

// Execute renders the prepared template tree and writes its files to disk (unless DryRun is set).
func (s *Scaffolder) Execute(plan *Plan, opts ExecuteOptions) (*Result, error) {
	renderResult, err := s.render(plan.Tree, plan.Contexts)
	if err != nil {
		return nil, err
	}

	written, err := s.writeFiles(plan.Tree, renderResult, plan.Contexts, plan.OutputDir, opts)
	if err != nil {
		return nil, err
	}

	return &Result{
		FilesWritten: written,
		PostInitCmds: plan.Tree.AllPostInit(),
	}, nil
}

func (s *Scaffolder) resolveTemplateTree(loaded *template.LoadedTemplate, opts PrepareOptions) (*template.Node, error) {
	confirm := confirmDefaultIncludes
	if opts.Interactive {
		confirm = s.promptEngine.PromptIncludes
	}
	confirm = withIncludeOverrides(opts.EnabledIncludes, confirm)

	tree, err := s.engine.Compose(loaded, confirm)
	if err != nil {
		return nil, err
	}

	if err := s.engine.ValidateTree(tree); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return tree, nil
}

func confirmDefaultIncludes(includes []template.Include) ([]template.Include, error) {
	var enabled []template.Include
	for _, inc := range includes {
		if inc.EnabledByDefault {
			enabled = append(enabled, inc)
		}
	}
	return enabled, nil
}

func withIncludeOverrides(
	enabledIncludes map[string]bool,
	next template.ConfirmIncludes,
) template.ConfirmIncludes {
	if len(enabledIncludes) == 0 {
		return next
	}

	return func(includes []template.Include) ([]template.Include, error) {
		var enabled, undecided []template.Include
		for _, inc := range includes {
			val, ok := enabledIncludes[inc.Ref]
			if !ok {
				undecided = append(undecided, inc)
				continue
			}
			if val {
				enabled = append(enabled, inc)
			}
		}

		if len(undecided) == 0 {
			return enabled, nil
		}

		chosen, err := next(undecided)
		if err != nil {
			return nil, err
		}

		return append(enabled, chosen...), nil
	}
}

func (s *Scaffolder) collectVariables(tree *template.Node, opts PrepareOptions) (template.RenderContexts, error) {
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
	opts ExecuteOptions,
) ([]string, error) {
	files, err := s.collectFiles(tree, renderResult, contexts)
	if err != nil {
		return nil, err
	}

	if !opts.DryRun {
		if err := s.writer.WriteFiles(outputDir, files, opts.Overwrite); err != nil {
			return nil, err
		}
	}

	written := make([]string, len(files))
	for i, file := range files {
		written[i] = file.Path
	}

	return written, nil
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
