package scaffold

import (
	"fmt"

	"github.com/dhanush0x96c/blueprint/internal/prompt"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/vars"
)

type variablePipeline struct {
	tree         *template.Node
	engine       Engine
	promptEngine *prompt.Engine
	variables    vars.Variables
	interactive  bool
}

func newVariablePipeline(
	tree *template.Node,
	engine Engine,
	promptEngine *prompt.Engine,
	variables vars.Variables,
	interactive bool,
) *variablePipeline {
	return &variablePipeline{
		tree:         tree,
		engine:       engine,
		promptEngine: promptEngine,
		variables:    variables,
		interactive:  interactive,
	}
}

func (p *variablePipeline) Collect() (template.RenderContexts, error) {
	contexts := make(template.RenderContexts)

	for _, collector := range p.collectors() {
		if err := collector.Collect(contexts); err != nil {
			return nil, fmt.Errorf("failed to collect variables: %w", err)
		}
	}

	vars.ApplyInheritance(p.tree, contexts)

	if err := p.engine.ValidateContexts(p.tree, contexts); err != nil {
		return nil, fmt.Errorf("context validation failed: %w", err)
	}

	return contexts, nil
}

func (p *variablePipeline) collectors() []vars.Collector {
	collectors := []vars.Collector{
		vars.NewDefaultCollector(p.tree),
		vars.NewCLICollector(p.tree, p.variables),
	}

	if p.interactive {
		collectors = append(collectors, vars.NewPromptCollector(p.tree, p.promptEngine))
	}

	return collectors
}
