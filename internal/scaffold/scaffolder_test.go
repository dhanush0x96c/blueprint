// Package scaffold_test contains unit tests for the scaffold package.
package scaffold_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/dhanush0x96c/blueprint/internal/prompt"
	"github.com/dhanush0x96c/blueprint/internal/scaffold"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/testutil"
	"github.com/dhanush0x96c/blueprint/internal/vars"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeEngine struct {
	tree               *template.Node
	composeErr         error
	validateTreeErr    error
	validateContextErr error
	renderResult       *template.RenderResult
	renderErr          error

	lastConfirm template.ConfirmIncludes
}

func (f *fakeEngine) Compose(_ *template.LoadedTemplate, confirm template.ConfirmIncludes) (*template.Node, error) {
	f.lastConfirm = confirm
	if f.composeErr != nil {
		return nil, f.composeErr
	}
	return f.tree, nil
}

func (f *fakeEngine) ValidateTree(_ *template.Node) error {
	return f.validateTreeErr
}

func (f *fakeEngine) ValidateContexts(_ *template.Node, _ template.RenderContexts) error {
	return f.validateContextErr
}

func (f *fakeEngine) RenderNode(_ *template.Node, _ template.RenderContexts) (*template.RenderResult, error) {
	if f.renderErr != nil {
		return nil, f.renderErr
	}
	if f.renderResult == nil {
		return &template.RenderResult{Files: map[string][]template.RenderedFile{}}, nil
	}
	return f.renderResult, nil
}

type fakePrompter struct {
	includeSelection []template.Include
	includeErr       error
	includeCalled    bool
	gotIncludes      []template.Include

	variableValues map[string]any
	variableErr    error
	promptedGroups []prompt.VariableGroup
}

func (f *fakePrompter) PromptIncludes(includes []template.Include) ([]template.Include, error) {
	f.includeCalled = true
	f.gotIncludes = includes
	if f.includeErr != nil {
		return nil, f.includeErr
	}
	return f.includeSelection, nil
}

func (f *fakePrompter) PromptVariables(group prompt.VariableGroup) (*template.Context, error) {
	f.promptedGroups = append(f.promptedGroups, group)
	if f.variableErr != nil {
		return nil, f.variableErr
	}
	values := make(map[string]any)
	for _, v := range group.Variables {
		if override, ok := f.variableValues[v.Name]; ok {
			values[v.Name] = override
		} else if v.Value != nil {
			values[v.Name] = v.Value
		}
	}
	return template.NewTemplateContext(values), nil
}

// TODO: Move to internal/testutil as ProjectNameVar(name string, defaultVal any) and reuse across test packages.
func projectNameVar(defaultVal any) template.Variable {
	return template.Variable{
		Name:    "name",
		Prompt:  "Project name",
		Type:    template.VariableTypeString,
		Role:    template.RoleProjectName,
		Default: defaultVal,
	}
}

func TestScaffolderPrepare(t *testing.T) {
	t.Run("non-interactive confirms only default includes", func(t *testing.T) {
		tmpl := testutil.NewTemplate("app", testutil.WithVariable(projectNameVar("my-app")))
		tree := testutil.NewNode("0", tmpl)
		eng := &fakeEngine{tree: tree}
		prompter := &fakePrompter{}
		s := scaffold.NewScaffolder(eng, prompter)

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{})
		require.NoError(t, err)

		includes := []template.Include{
			{Ref: "enabled", EnabledByDefault: true},
			{Ref: "disabled", EnabledByDefault: false},
		}
		chosen, err := eng.lastConfirm(includes)
		require.NoError(t, err)
		assert.Equal(t, []template.Include{{Ref: "enabled", EnabledByDefault: true}}, chosen)
		assert.False(t, prompter.includeCalled)
	})

	t.Run("interactive delegates include selection to prompter", func(t *testing.T) {
		tmpl := testutil.NewTemplate("app", testutil.WithVariable(projectNameVar("my-app")))
		tree := testutil.NewNode("0", tmpl)
		eng := &fakeEngine{tree: tree}
		selected := []template.Include{{Ref: "opt-in"}}
		prompter := &fakePrompter{includeSelection: selected}
		s := scaffold.NewScaffolder(eng, prompter)

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{
			Interactive: true,
		})
		require.NoError(t, err)

		includes := []template.Include{{Ref: "opt-in"}, {Ref: "other"}}
		chosen, err := eng.lastConfirm(includes)
		require.NoError(t, err)
		assert.True(t, prompter.includeCalled)
		assert.Equal(t, includes, prompter.gotIncludes)
		assert.Equal(t, selected, chosen)
	})

	t.Run("enabled includes override skips next when all decided", func(t *testing.T) {
		tmpl := testutil.NewTemplate("app", testutil.WithVariable(projectNameVar("my-app")))
		tree := testutil.NewNode("0", tmpl)
		eng := &fakeEngine{tree: tree}
		prompter := &fakePrompter{}
		s := scaffold.NewScaffolder(eng, prompter)

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{
			Interactive: true,
			EnabledIncludes: map[string]bool{
				"a": true,
				"b": false,
			},
		})
		require.NoError(t, err)

		includes := []template.Include{
			{Ref: "a", EnabledByDefault: false},
			{Ref: "b", EnabledByDefault: true},
		}
		chosen, err := eng.lastConfirm(includes)
		require.NoError(t, err)
		assert.Equal(t, []template.Include{{Ref: "a", EnabledByDefault: false}}, chosen)
		assert.False(t, prompter.includeCalled)
	})

	t.Run("enabled includes passes only undecided includes to next", func(t *testing.T) {
		tmpl := testutil.NewTemplate("app", testutil.WithVariable(projectNameVar("my-app")))
		tree := testutil.NewNode("0", tmpl)
		eng := &fakeEngine{tree: tree}
		prompter := &fakePrompter{includeSelection: []template.Include{{Ref: "c"}}}
		s := scaffold.NewScaffolder(eng, prompter)

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{
			Interactive: true,
			EnabledIncludes: map[string]bool{
				"a": true,
				"b": false,
			},
		})
		require.NoError(t, err)

		includes := []template.Include{
			{Ref: "a"},
			{Ref: "b"},
			{Ref: "c"},
		}
		chosen, err := eng.lastConfirm(includes)
		require.NoError(t, err)
		assert.True(t, prompter.includeCalled)
		assert.Equal(t, []template.Include{{Ref: "c"}}, prompter.gotIncludes)
		assert.Equal(t, []template.Include{{Ref: "a"}, {Ref: "c"}}, chosen)
	})

	t.Run("enabled includes propagates error from next", func(t *testing.T) {
		tmpl := testutil.NewTemplate("app", testutil.WithVariable(projectNameVar("my-app")))
		tree := testutil.NewNode("0", tmpl)
		eng := &fakeEngine{tree: tree}
		prompter := &fakePrompter{includeErr: errors.New("cancelled")}
		s := scaffold.NewScaffolder(eng, prompter)

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{
			Interactive: true,
			EnabledIncludes: map[string]bool{
				"a": true,
			},
		})
		require.NoError(t, err)

		_, err = eng.lastConfirm([]template.Include{{Ref: "a"}, {Ref: "b"}})
		require.ErrorContains(t, err, "cancelled")
	})

	t.Run("returns compose error", func(t *testing.T) {
		eng := &fakeEngine{composeErr: errors.New("compose boom")}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		_, err := s.Prepare(&template.LoadedTemplate{}, scaffold.PrepareOptions{})
		require.ErrorContains(t, err, "compose boom")
	})

	t.Run("wraps tree validation error", func(t *testing.T) {
		tmpl := testutil.NewTemplate("app")
		eng := &fakeEngine{
			tree:            testutil.NewNode("0", tmpl),
			validateTreeErr: errors.New("bad tree"),
		}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{})
		require.ErrorContains(t, err, "validation failed")
		require.ErrorContains(t, err, "bad tree")
	})

	t.Run("collects defaults, CLI overrides, prompts, and inheritance", func(t *testing.T) {
		childTmpl := testutil.NewTemplate(
			"child",
			testutil.WithVariable(template.Variable{Name: "service", Prompt: "Service", Type: template.VariableTypeString}),
			testutil.WithVariable(template.Variable{Name: "port", Prompt: "Port", Type: template.VariableTypeString}),
		)
		childNode := testutil.NewNode(
			"0.0",
			childTmpl,
			testutil.WithInherited("service", "name"),
		)
		rootTmpl := testutil.NewTemplate(
			"app",
			testutil.WithVariable(projectNameVar("default-app")),
			testutil.WithVariable(template.Variable{Name: "author", Prompt: "Author", Type: template.VariableTypeString, Default: "anon"}),
		)
		rootNode := testutil.NewNode("0", rootTmpl, testutil.WithChild(childNode))

		eng := &fakeEngine{tree: rootNode}
		prompter := &fakePrompter{variableValues: map[string]any{"port": "8080"}}
		s := scaffold.NewScaffolder(eng, prompter)

		plan, err := s.Prepare(&template.LoadedTemplate{Template: rootTmpl}, scaffold.PrepareOptions{
			Interactive: true,
			Variables:   vars.Variables{Global: map[string]string{"name": "cli-app"}},
		})
		require.NoError(t, err)

		rootName, _ := plan.Contexts["0"].Get("name")
		rootAuthor, _ := plan.Contexts["0"].Get("author")
		childService, _ := plan.Contexts["0.0"].Get("service")
		childPort, _ := plan.Contexts["0.0"].Get("port")
		assert.Equal(t, "cli-app", rootName)
		assert.Equal(t, "anon", rootAuthor)
		assert.Equal(t, "cli-app", childService)
		assert.Equal(t, "8080", childPort)
		require.Len(t, prompter.promptedGroups, 2)
		assert.Len(t, prompter.promptedGroups[0].Variables, 2)
		require.Len(t, prompter.promptedGroups[1].Variables, 1)
		assert.Equal(t, "port", prompter.promptedGroups[1].Variables[0].Name)
	})

	t.Run("non-interactive skips prompt collector", func(t *testing.T) {
		tmpl := testutil.NewTemplate(
			"app",
			testutil.WithVariable(projectNameVar("my-app")),
			testutil.WithVariable(template.Variable{Name: "missing", Prompt: "Missing", Type: template.VariableTypeString}),
		)
		eng := &fakeEngine{tree: testutil.NewNode("0", tmpl)}
		prompter := &fakePrompter{variableErr: errors.New("should not prompt")}
		s := scaffold.NewScaffolder(eng, prompter)

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{
			Interactive: false,
		})
		require.NoError(t, err)
		assert.Empty(t, prompter.promptedGroups)
	})

	t.Run("wraps prompt variable error", func(t *testing.T) {
		tmpl := testutil.NewTemplate(
			"app",
			testutil.WithVariable(projectNameVar("my-app")),
			testutil.WithVariable(template.Variable{Name: "extra", Prompt: "Extra", Type: template.VariableTypeString}),
		)
		eng := &fakeEngine{tree: testutil.NewNode("0", tmpl)}
		prompter := &fakePrompter{variableErr: errors.New("prompt failed")}
		s := scaffold.NewScaffolder(eng, prompter)

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{
			Interactive: true,
		})
		require.ErrorContains(t, err, "failed to collect variables")
		require.ErrorContains(t, err, "prompt failed")
	})

	t.Run("wraps context validation error", func(t *testing.T) {
		tmpl := testutil.NewTemplate("app", testutil.WithVariable(projectNameVar("my-app")))
		eng := &fakeEngine{
			tree:               testutil.NewNode("0", tmpl),
			validateContextErr: errors.New("missing required var"),
		}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{})
		require.ErrorContains(t, err, "context validation failed")
		require.ErrorContains(t, err, "missing required var")
	})

	t.Run("uses explicit output dir when provided", func(t *testing.T) {
		tmpl := testutil.NewTemplate("app")
		eng := &fakeEngine{tree: testutil.NewNode("0", tmpl)}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		plan, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{
			OutputDir: "/custom/dir",
		})
		require.NoError(t, err)
		assert.Equal(t, "/custom/dir", plan.OutputDir)
	})

	t.Run("errors when output dir is empty and root has no project_name variable", func(t *testing.T) {
		tmpl := testutil.NewTemplate("app")
		eng := &fakeEngine{tree: testutil.NewNode("0", tmpl)}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		_, err := s.Prepare(&template.LoadedTemplate{Template: tmpl}, scaffold.PrepareOptions{})
		require.ErrorContains(t, err, "project_name")
	})
}

func TestScaffolderExecute(t *testing.T) {
	t.Run("writes rendered files and collects post-init commands", func(t *testing.T) {
		outDir := t.TempDir()

		addonTmpl := testutil.NewTemplate("addon", testutil.WithType(template.TypeAddon))
		addonTmpl.PostInit = []template.PostInit{{Command: "addon-cmd"}}
		addonNode := testutil.NewNode("0.0", addonTmpl)

		rootTmpl := testutil.NewTemplate("root")
		rootTmpl.PostInit = []template.PostInit{{Command: "root-cmd"}}
		rootNode := testutil.NewNode("0", rootTmpl, testutil.WithChild(addonNode))

		eng := &fakeEngine{
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"0":   {{Path: "main.go", Content: []byte("package main")}},
					"0.0": {{Path: "addon.txt", Content: []byte("addon")}},
				},
			},
		}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		res, err := s.Execute(&scaffold.Plan{
			Tree:      rootNode,
			Contexts:  template.RenderContexts{},
			OutputDir: outDir,
		}, scaffold.ExecuteOptions{})
		require.NoError(t, err)

		assert.Equal(t, []string{"main.go", "addon.txt"}, res.FilesWritten)
		assert.Equal(t, []template.PostInit{{Command: "root-cmd"}, {Command: "addon-cmd"}}, res.PostInitCmds)

		mainContent, err := os.ReadFile(filepath.Join(outDir, "main.go"))
		require.NoError(t, err)
		assert.Equal(t, "package main", string(mainContent))

		addonContent, err := os.ReadFile(filepath.Join(outDir, "addon.txt"))
		require.NoError(t, err)
		assert.Equal(t, "addon", string(addonContent))
	})

	t.Run("dry run skips writing files to disk", func(t *testing.T) {
		outDir := t.TempDir()
		rootNode := testutil.NewNode("0", testutil.NewTemplate("root"))
		eng := &fakeEngine{
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"0": {{Path: "hello.txt", Content: []byte("hi")}},
				},
			},
		}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		res, err := s.Execute(&scaffold.Plan{
			Tree:      rootNode,
			Contexts:  template.RenderContexts{},
			OutputDir: outDir,
		}, scaffold.ExecuteOptions{DryRun: true})
		require.NoError(t, err)

		assert.Equal(t, []string{"hello.txt"}, res.FilesWritten)
		_, err = os.Stat(filepath.Join(outDir, "hello.txt"))
		assert.True(t, os.IsNotExist(err))
	})

	t.Run("respects overwrite option", func(t *testing.T) {
		outDir := t.TempDir()
		existingPath := filepath.Join(outDir, "file.txt")
		require.NoError(t, os.WriteFile(existingPath, []byte("old"), 0o644))

		rootNode := testutil.NewNode("0", testutil.NewTemplate("root"))
		eng := &fakeEngine{
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"0": {{Path: "file.txt", Content: []byte("new")}},
				},
			},
		}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})
		plan := &scaffold.Plan{
			Tree:      rootNode,
			Contexts:  template.RenderContexts{},
			OutputDir: outDir,
		}

		_, err := s.Execute(plan, scaffold.ExecuteOptions{Overwrite: false})
		require.ErrorContains(t, err, "file already exists")

		_, err = s.Execute(plan, scaffold.ExecuteOptions{Overwrite: true})
		require.NoError(t, err)

		content, err := os.ReadFile(existingPath)
		require.NoError(t, err)
		assert.Equal(t, "new", string(content))
	})

	t.Run("wraps render error", func(t *testing.T) {
		rootNode := testutil.NewNode("0", testutil.NewTemplate("root"))
		eng := &fakeEngine{renderErr: errors.New("render boom")}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		_, err := s.Execute(&scaffold.Plan{
			Tree:      rootNode,
			Contexts:  template.RenderContexts{},
			OutputDir: t.TempDir(),
		}, scaffold.ExecuteOptions{})
		require.ErrorContains(t, err, "failed to render template tree")
		require.ErrorContains(t, err, "render boom")
	})

	t.Run("resolves child project dirs via mount and project name", func(t *testing.T) {
		mountedChild := testutil.NewNode("0.0", testutil.NewTemplate("svc-mounted"))
		mountedChild.Mount = "services/api"

		namedChild := testutil.NewNode("0.1", testutil.NewTemplate("svc-named", testutil.WithVariable(projectNameVar("worker"))))
		nestedChild := testutil.NewNode("0.1.0", testutil.NewTemplate("nested", testutil.WithVariable(projectNameVar("sub"))))
		namedChild.Children = append(namedChild.Children, nestedChild)

		rootNode := testutil.NewNode(
			"0",
			testutil.NewTemplate("root"),
			testutil.WithChild(mountedChild),
			testutil.WithChild(namedChild),
		)

		eng := &fakeEngine{
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"0.0":   {{Path: "main.go", Content: []byte("api")}},
					"0.1":   {{Path: "main.go", Content: []byte("worker")}},
					"0.1.0": {{Path: "sub.go", Content: []byte("sub")}},
				},
			},
		}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		res, err := s.Execute(&scaffold.Plan{
			Tree: rootNode,
			Contexts: template.RenderContexts{
				"0.1":   testutil.Context(map[string]any{"name": "worker"}),
				"0.1.0": testutil.Context(map[string]any{"name": "sub"}),
			},
			OutputDir: t.TempDir(),
		}, scaffold.ExecuteOptions{DryRun: true})
		require.NoError(t, err)

		assert.Equal(t, []string{
			filepath.Join("services", "api", "main.go"),
			filepath.Join("worker", "main.go"),
			filepath.Join("worker", "sub", "sub.go"),
		}, res.FilesWritten)
	})

	t.Run("errors when child project node has no context", func(t *testing.T) {
		child := testutil.NewNode("0.0", testutil.NewTemplate("svc", testutil.WithVariable(projectNameVar("worker"))))
		rootNode := testutil.NewNode("0", testutil.NewTemplate("root"), testutil.WithChild(child))

		s := scaffold.NewScaffolder(&fakeEngine{}, &fakePrompter{})
		_, err := s.Execute(&scaffold.Plan{
			Tree:      rootNode,
			Contexts:  template.RenderContexts{},
			OutputDir: t.TempDir(),
		}, scaffold.ExecuteOptions{DryRun: true})
		require.ErrorContains(t, err, "no context found for template svc (ID: 0.0)")
	})

	t.Run("errors on duplicate file path from same node", func(t *testing.T) {
		rootNode := testutil.NewNode("0", testutil.NewTemplate("root"))
		eng := &fakeEngine{
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"0": {
						{Path: "a.txt", Content: []byte("1")},
						{Path: "./a.txt", Content: []byte("2")},
					},
				},
			},
		}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		_, err := s.Execute(&scaffold.Plan{
			Tree:      rootNode,
			Contexts:  template.RenderContexts{},
			OutputDir: t.TempDir(),
		}, scaffold.ExecuteOptions{DryRun: true})
		require.ErrorContains(t, err, "produced multiple times by root (ID: 0)")
	})

	t.Run("errors on duplicate file path across nodes", func(t *testing.T) {
		child := testutil.NewNode("0.0", testutil.NewTemplate("addon", testutil.WithType(template.TypeAddon)))
		rootNode := testutil.NewNode("0", testutil.NewTemplate("root"), testutil.WithChild(child))
		eng := &fakeEngine{
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"0":   {{Path: "README.md", Content: []byte("root")}},
					"0.0": {{Path: "README.md", Content: []byte("addon")}},
				},
			},
		}
		s := scaffold.NewScaffolder(eng, &fakePrompter{})

		_, err := s.Execute(&scaffold.Plan{
			Tree:      rootNode,
			Contexts:  template.RenderContexts{},
			OutputDir: t.TempDir(),
		}, scaffold.ExecuteOptions{DryRun: true})
		require.ErrorContains(t, err, "produced by both root (ID: 0) and addon (ID: 0.0)")
	})
}
