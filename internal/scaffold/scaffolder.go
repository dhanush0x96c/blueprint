// Package scaffold orchestrates template tree resolution, variable collection, rendering, and file writing.
package scaffold

import (
	"fmt"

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

// Prompter defines the interactive prompting operations required by Scaffolder.
type Prompter interface {
	vars.Prompter
	PromptIncludes(includes []template.Include) ([]template.Include, error)
}

// Scaffolder orchestrates the complete scaffolding process
type Scaffolder struct {
	engine   Engine
	prompter Prompter
	writer   *Writer
}

// NewScaffolder creates a new scaffolder with the given template engine and prompter.
func NewScaffolder(eng Engine, prompter Prompter) *Scaffolder {
	return &Scaffolder{
		engine:   eng,
		prompter: prompter,
		writer:   NewWriter(),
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
	confirm := confirmDefaultIncludes
	if opts.Interactive {
		confirm = s.prompter.PromptIncludes
	}
	confirm = withIncludeOverrides(opts.EnabledIncludes, confirm)

	tree, err := s.engine.Compose(loaded, confirm)
	if err != nil {
		return nil, err
	}

	if err := s.engine.ValidateTree(tree); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	pipeline := newVariablePipeline(tree, s.engine, s.prompter, opts.Variables, opts.Interactive)
	contexts, err := pipeline.Collect()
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
	renderResult, err := s.engine.RenderNode(plan.Tree, plan.Contexts)
	if err != nil {
		return nil, fmt.Errorf("failed to render template tree: %w", err)
	}

	files, err := collectFiles(plan.Tree, renderResult, plan.Contexts)
	if err != nil {
		return nil, err
	}

	if !opts.DryRun {
		if err := s.writer.WriteFiles(plan.OutputDir, files, opts.Overwrite); err != nil {
			return nil, err
		}
	}

	written := make([]string, len(files))
	for i, file := range files {
		written[i] = file.Path
	}

	return &Result{
		FilesWritten: written,
		PostInitCmds: plan.Tree.AllPostInit(),
	}, nil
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
