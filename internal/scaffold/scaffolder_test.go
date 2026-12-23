package scaffold_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/dhanush0x96c/blueprint/internal/scaffold"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/testutil"
	"github.com/dhanush0x96c/blueprint/internal/vars"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeEngine struct {
	tree                *template.Node
	renderResult        *template.RenderResult
	validateContextsErr error

	composeFn func(loaded *template.LoadedTemplate, confirm template.ConfirmIncludes) (*template.Node, error)

	capturedContexts template.RenderContexts
}

func (f *fakeEngine) Compose(loaded *template.LoadedTemplate, confirm template.ConfirmIncludes) (*template.Node, error) {
	if f.composeFn != nil {
		return f.composeFn(loaded, confirm)
	}
	return f.tree, nil
}

func (f *fakeEngine) ValidateTree(_ *template.Node) error {
	return nil
}

func (f *fakeEngine) ValidateContexts(_ *template.Node, contexts template.RenderContexts) error {
	f.capturedContexts = contexts
	return f.validateContextsErr
}

func (f *fakeEngine) RenderNode(_ *template.Node, contexts template.RenderContexts) (*template.RenderResult, error) {
	f.capturedContexts = contexts
	if f.renderResult != nil {
		return f.renderResult, nil
	}
	return &template.RenderResult{Files: map[string][]template.RenderedFile{}}, nil
}

func projectNameVar(defaultName string) template.Variable {
	return template.Variable{
		Name:    "name",
		Prompt:  "Project name?",
		Type:    template.VariableTypeString,
		Role:    template.RoleProjectName,
		Default: defaultName,
	}
}

func TestScaffolder_OutputDir(t *testing.T) {
	t.Run("explicit output dir writes files and returns relative paths", func(t *testing.T) {
		root := testutil.NewNode("root", testutil.NewTemplate("app",
			testutil.WithVariable(projectNameVar("ignored-app")),
		))
		eng := &fakeEngine{
			tree: root,
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"root": {
						{Path: "README.md", Content: []byte("hello")},
						{Path: "cmd/main.go", Content: []byte("package main")},
					},
				},
			},
		}

		outDir := filepath.Join(t.TempDir(), "custom-out")
		res, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: outDir,
		})
		require.NoError(t, err)

		assert.Equal(t, []string{"README.md", filepath.Join("cmd", "main.go")}, res.FilesWritten)

		readme, err := os.ReadFile(filepath.Join(outDir, "README.md"))
		require.NoError(t, err)
		assert.Equal(t, "hello", string(readme))

		mainGo, err := os.ReadFile(filepath.Join(outDir, "cmd", "main.go"))
		require.NoError(t, err)
		assert.Equal(t, "package main", string(mainGo))
	})

	t.Run("empty output dir falls back to project name", func(t *testing.T) {
		cwd := t.TempDir()
		t.Chdir(cwd)

		root := testutil.NewNode("root", testutil.NewTemplate("app",
			testutil.WithVariable(projectNameVar("my-app")),
		))
		eng := &fakeEngine{
			tree: root,
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"root": {
						{Path: "README.md", Content: []byte("generated")},
					},
				},
			},
		}

		res, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{})
		require.NoError(t, err)

		assert.Equal(t, []string{"README.md"}, res.FilesWritten)

		content, err := os.ReadFile(filepath.Join(cwd, "my-app", "README.md"))
		require.NoError(t, err)
		assert.Equal(t, "generated", string(content))
	})
}

func TestScaffolder_IncludeSelection(t *testing.T) {
	includes := []template.Include{
		{Ref: "default-inc", EnabledByDefault: true},
		{Ref: "optional-inc", EnabledByDefault: false},
	}

	t.Run("confirmDefaultIncludes enables only EnabledByDefault true", func(t *testing.T) {
		var chosen []template.Include
		root := testutil.NewNode("root", testutil.NewTemplate("app"))
		eng := &fakeEngine{
			composeFn: func(_ *template.LoadedTemplate, confirm template.ConfirmIncludes) (*template.Node, error) {
				var err error
				chosen, err = confirm(includes)
				return root, err
			},
		}

		_, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: t.TempDir(),
		})
		require.NoError(t, err)

		assert.Equal(t, []template.Include{{Ref: "default-inc", EnabledByDefault: true}}, chosen)
	})

	t.Run("EnabledIncludes overrides both optional on and default off", func(t *testing.T) {
		var chosen []template.Include
		root := testutil.NewNode("root", testutil.NewTemplate("app"))
		eng := &fakeEngine{
			composeFn: func(_ *template.LoadedTemplate, confirm template.ConfirmIncludes) (*template.Node, error) {
				var err error
				chosen, err = confirm(includes)
				return root, err
			},
		}

		_, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: t.TempDir(),
			EnabledIncludes: map[string]bool{
				"default-inc":  false,
				"optional-inc": true,
			},
		})
		require.NoError(t, err)

		assert.Equal(t, []template.Include{{Ref: "optional-inc", EnabledByDefault: false}}, chosen)
	})
}

func TestScaffolder_Variables(t *testing.T) {
	t.Run("defaults apply, CLI variables override defaults, and inheritance passes parent values to children", func(t *testing.T) {
		child := testutil.NewNode("child", testutil.NewTemplate("addon",
			testutil.WithType(template.TypeAddon),
			testutil.WithVariable(template.Variable{
				Name:   "parent_app",
				Prompt: "Parent app?",
				Type:   template.VariableTypeString,
			}),
		), testutil.WithInherited("parent_app", "app_name"))

		root := testutil.NewNode("root", testutil.NewTemplate("app",
			testutil.WithVariable(template.Variable{
				Name:    "app_name",
				Prompt:  "App name?",
				Type:    template.VariableTypeString,
				Role:    template.RoleProjectName,
				Default: "default-app",
			}),
			testutil.WithVariable(template.Variable{
				Name:    "lang",
				Prompt:  "Language?",
				Type:    template.VariableTypeString,
				Default: "go",
			}),
		), testutil.WithChild(child))

		eng := &fakeEngine{tree: root}
		_, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: t.TempDir(),
			Variables: vars.Variables{Global: map[string]string{"lang": "rust"}},
		})
		require.NoError(t, err)

		require.NotNil(t, eng.capturedContexts["root"])
		require.NotNil(t, eng.capturedContexts["child"])
		assert.Equal(t, "default-app", eng.capturedContexts["root"].Variables["app_name"])
		assert.Equal(t, "rust", eng.capturedContexts["root"].Variables["lang"])
		assert.Equal(t, "default-app", eng.capturedContexts["child"].Variables["parent_app"])
	})

	t.Run("missing required variable returns context validation failed", func(t *testing.T) {
		root := testutil.NewNode("root", testutil.NewTemplate("app"))
		eng := &fakeEngine{
			tree:                root,
			validateContextsErr: errors.New("required variable missing"),
		}

		_, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: t.TempDir(),
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "context validation failed")
	})
}

func TestScaffolder_DirValidation(t *testing.T) {
	t.Run("TypeProject non-empty dir fails when Overwrite is false", func(t *testing.T) {
		outDir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(outDir, "existing.txt"), []byte("keep"), 0o644))

		eng := &fakeEngine{
			tree: testutil.NewNode("root", testutil.NewTemplate("app", testutil.WithType(template.TypeProject))),
		}

		_, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: outDir,
			Overwrite: false,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "is not empty")
	})

	t.Run("TypeProject non-empty dir succeeds when Overwrite is true", func(t *testing.T) {
		outDir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(outDir, "existing.txt"), []byte("old"), 0o644))

		eng := &fakeEngine{
			tree: testutil.NewNode("root", testutil.NewTemplate("app", testutil.WithType(template.TypeProject))),
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"root": {{Path: "new.txt", Content: []byte("new")}},
				},
			},
		}

		res, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: outDir,
			Overwrite: true,
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"new.txt"}, res.FilesWritten)
	})

	t.Run("TypeAddon non-existent dir fails", func(t *testing.T) {
		missingDir := filepath.Join(t.TempDir(), "does-not-exist")
		eng := &fakeEngine{
			tree: testutil.NewNode("root", testutil.NewTemplate("addon", testutil.WithType(template.TypeAddon))),
		}

		_, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: missingDir,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not exist")
	})

	t.Run("TypeAddon existing dir succeeds", func(t *testing.T) {
		outDir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(outDir, "existing.txt"), []byte("keep"), 0o644))

		eng := &fakeEngine{
			tree: testutil.NewNode("root", testutil.NewTemplate("addon", testutil.WithType(template.TypeAddon))),
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"root": {{Path: "addon.txt", Content: []byte("added")}},
				},
			},
		}

		res, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: outDir,
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"addon.txt"}, res.FilesWritten)
	})
}

func TestScaffolder_DryRun(t *testing.T) {
	tmpl := testutil.NewTemplate("app")
	tmpl.PostInit = []template.PostInit{{Command: "go mod tidy"}}

	outDir := filepath.Join(t.TempDir(), "dry-run-out")
	eng := &fakeEngine{
		tree: testutil.NewNode("root", tmpl),
		renderResult: &template.RenderResult{
			Files: map[string][]template.RenderedFile{
				"root": {{Path: "main.go", Content: []byte("package main")}},
			},
		},
	}

	res, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
		OutputDir: outDir,
		DryRun:    true,
	})
	require.NoError(t, err)

	assert.Equal(t, []string{"main.go"}, res.FilesWritten)
	assert.Equal(t, []template.PostInit{{Command: "go mod tidy"}}, res.PostInitCmds)

	_, statErr := os.Stat(outDir)
	assert.ErrorIs(t, statErr, os.ErrNotExist)
}

func TestScaffolder_ChildOutputPaths(t *testing.T) {
	addonChild := testutil.NewNode("addon", testutil.NewTemplate("ci", testutil.WithType(template.TypeAddon)))

	mountedProject := testutil.NewNode("mounted", testutil.NewTemplate("api",
		testutil.WithType(template.TypeProject),
		testutil.WithVariable(projectNameVar("api-service")),
	))
	mountedProject.Mount = "services/api"

	unmountedProject := testutil.NewNode("unmounted", testutil.NewTemplate("worker",
		testutil.WithType(template.TypeProject),
		testutil.WithVariable(projectNameVar("worker")),
	))

	root := testutil.NewNode("root", testutil.NewTemplate("monorepo"),
		testutil.WithChild(addonChild),
		testutil.WithChild(mountedProject),
		testutil.WithChild(unmountedProject),
	)

	eng := &fakeEngine{
		tree: root,
		renderResult: &template.RenderResult{
			Files: map[string][]template.RenderedFile{
				"addon":     {{Path: "addon.txt", Content: []byte("addon")}},
				"mounted":   {{Path: "main.go", Content: []byte("mounted")}},
				"unmounted": {{Path: "job.go", Content: []byte("unmounted")}},
			},
		},
	}

	outDir := filepath.Join(t.TempDir(), "out")
	res, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
		OutputDir: outDir,
	})
	require.NoError(t, err)

	expected := []string{
		"addon.txt",
		filepath.Join("services", "api", "main.go"),
		filepath.Join("worker", "job.go"),
	}
	assert.Equal(t, expected, res.FilesWritten)

	for _, rel := range expected {
		_, statErr := os.Stat(filepath.Join(outDir, rel))
		assert.NoError(t, statErr)
	}
}

func TestScaffolder_FileConflicts(t *testing.T) {
	t.Run("same node duplicate output path", func(t *testing.T) {
		eng := &fakeEngine{
			tree: testutil.NewNode("root", testutil.NewTemplate("app")),
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"root": {
						{Path: "dup.txt", Content: []byte("one")},
						{Path: "dup.txt", Content: []byte("two")},
					},
				},
			},
		}

		_, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: t.TempDir(),
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "produced multiple times by")
	})

	t.Run("two nodes emitting the same path", func(t *testing.T) {
		child := testutil.NewNode("child", testutil.NewTemplate("addon", testutil.WithType(template.TypeAddon)))
		root := testutil.NewNode("root", testutil.NewTemplate("app"), testutil.WithChild(child))

		eng := &fakeEngine{
			tree: root,
			renderResult: &template.RenderResult{
				Files: map[string][]template.RenderedFile{
					"root":  {{Path: "shared.txt", Content: []byte("from root")}},
					"child": {{Path: "shared.txt", Content: []byte("from child")}},
				},
			},
		}

		_, err := scaffold.NewScaffolder(eng).Scaffold(&template.LoadedTemplate{}, scaffold.Options{
			OutputDir: t.TempDir(),
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "produced by both")
	})
}
