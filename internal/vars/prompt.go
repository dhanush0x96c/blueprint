package vars

import (
	"fmt"

	"github.com/dhanush0x96c/blueprint/internal/prompt"
	"github.com/dhanush0x96c/blueprint/internal/template"
)

// Prompter defines the interactive variable prompting operation required by PromptCollector.
type Prompter interface {
	PromptVariables(group prompt.VariableGroup) (*template.Context, error)
}

// PromptCollector interactively prompts users for missing variables.
type PromptCollector struct {
	tree     *template.Node
	prompter Prompter
}

// NewPromptCollector creates a new PromptCollector.
func NewPromptCollector(tree *template.Node, prompter Prompter) *PromptCollector {
	return &PromptCollector{
		tree:     tree,
		prompter: prompter,
	}
}

// Collect prompts the user for missing variables across the template tree.
func (c *PromptCollector) Collect(contexts template.RenderContexts) error {
	return walk(c.tree, func(node *template.Node) error {
		ctx := ensureContext(contexts, node.ID)
		group := c.variableGroup(node, ctx)
		if len(group.Variables) == 0 {
			return nil
		}

		prompted, err := c.prompter.PromptVariables(group)
		if err != nil {
			return fmt.Errorf("failed to collect variables for %s: %w", node.Template.Name, err)
		}

		ctx.Merge(prompted)
		return nil
	})
}

func (c *PromptCollector) variableGroup(node *template.Node, ctx *template.Context) prompt.VariableGroup {
	variables := node.RequiredVariables()
	group := prompt.VariableGroup{
		Title:     fmt.Sprintf("Variables for %s (ID: %s)", node.Template.Name, node.ID),
		Variables: make([]prompt.Variable, 0, len(variables)),
	}

	for _, variable := range variables {
		promptVariable := prompt.Variable{Variable: variable}
		if value, ok := ctx.Get(variable.Name); ok {
			promptVariable.Value = value
		}

		group.Variables = append(group.Variables, promptVariable)
	}

	return group
}
