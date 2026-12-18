// Package scaffold orchestrates template tree resolution, variable collection, rendering, and file writing.
package scaffold

import (
	"fmt"
	"os"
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

	outputDir, err := s.determineOutputDir(tree, contexts, opts)
	if err != nil {
		return nil, err
	}

	if err := s.validateOutputDir(outputDir, opts); err != nil {
		return nil, err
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

func (s *Scaffolder) validateOutputDir(dir string, opts Options) error {
	if opts.Overwrite || opts.DryRun {
		return nil
	}

	info, err := os.Stat(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to check output directory: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("output path %s exists and is not a directory", dir)
	}

	f, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("failed to open output directory: %w", err)
	}
	defer func() { _ = f.Close() }()

	_, err = f.Readdirnames(1)
	if err == nil {
		return fmt.Errorf("output directory %s is not empty", dir)
	}

	return nil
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

func (s *Scaffolder) determineOutputDir(
	tree *template.Node,
	contexts template.RenderContexts,
	opts Options,
) (string, error) {
	if opts.OutputDir != "" {
		return opts.OutputDir, nil
	}

	ctx, ok := contexts[tree.ID]
	if !ok {
		return "", fmt.Errorf("no context found for template %s (ID: %s)", tree.Template.Name, tree.ID)
	}

	projectName, err := tree.Template.ProjectName(ctx)
	if err != nil {
		return "", err
	}

	return projectName, nil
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
	written := make([]string, 0)
	skipped := make([]string, 0)

	if opts.DryRun {
		// TODO: collect and report the files that would be written/skipped in dry-run mode
		return written, skipped, nil
	}

	if err := s.writeNode(tree, renderResult, contexts, outputDir, opts, &written, &skipped); err != nil {
		return nil, nil, err
	}

	return written, skipped, nil
}

func (s *Scaffolder) writeNode(
	node *template.Node,
	renderResult *template.RenderResult,
	contexts template.RenderContexts,
	outputDir string,
	opts Options,
	written *[]string,
	skipped *[]string,
) error {
	nodeOutputDir, err := s.resolveNodeOutputDir(node, contexts, outputDir)
	if err != nil {
		return err
	}

	files, ok := renderResult.Files[node.ID]
	if ok {
		writeResult, err := s.writer.WriteFiles(nodeOutputDir, files, opts.Overwrite)
		if err != nil {
			return err
		}
		*written = append(*written, writeResult.Written...)
		*skipped = append(*skipped, writeResult.Skipped...)
	}

	for _, child := range node.Children {
		if err := s.writeNode(child, renderResult, contexts, nodeOutputDir, opts, written, skipped); err != nil {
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
	if node.IsRootNode() {
		return parentDir, nil
	}

	if node.Template.Type != template.TypeProject {
		return parentDir, nil
	}

	if node.Mount != "" {
		return filepath.Join(parentDir, node.Mount), nil
	}

	ctx, ok := contexts[node.ID]
	if !ok {
		return "", fmt.Errorf("no context found for template %s (ID: %s)", node.Template.Name, node.ID)
	}

	projectName, err := node.Template.ProjectName(ctx)
	if err != nil {
		return "", err
	}

	return filepath.Join(parentDir, projectName), nil
}
