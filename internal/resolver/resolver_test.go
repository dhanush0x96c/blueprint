package resolver_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dhanush0x96c/blueprint/internal/catalog"
	"github.com/dhanush0x96c/blueprint/internal/resolver"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFSResolver_Resolve(t *testing.T) {
	base := t.TempDir()
	fsys := os.DirFS(base)
	src := catalog.Source{Type: catalog.SourceTypeUser, Filesystem: fsys}

	testutil.WriteTemplateStruct(
		t,
		filepath.Join(base, "projects", "go-cli"),
		testutil.NewTemplate("go-cli",
			testutil.WithVariable(template.Variable{
				Name:   "app",
				Role:   template.RoleProjectName,
				Prompt: "?",
				Type:   template.VariableTypeString,
			}),
		),
	)

	brokenDir := filepath.Join(base, "broken")
	require.NoError(t, os.MkdirAll(brokenDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(brokenDir, "template.yaml"), []byte("invalid: yaml: ["), 0o600))

	r := resolver.NewFSResolver(src)

	t.Run("resolves existing template successfully", func(t *testing.T) {
		res, err := r.Resolve(template.Ref{Name: "go-cli"})
		require.NoError(t, err)
		assert.Equal(t, "projects/go-cli", res.Path)
		assert.Equal(t, fsys, res.FS)
	})

	t.Run("returns NotFoundError for nonexistent template", func(t *testing.T) {
		_, err := r.Resolve(template.Ref{Name: "missing"})
		require.Error(t, err)
		var notFound *template.NotFoundError
		assert.ErrorAs(t, err, &notFound)
		assert.Equal(t, "missing", notFound.Name)
	})
}

func TestChainResolver_Resolve(t *testing.T) {
	userBase := t.TempDir()
	builtinBase := t.TempDir()

	userFS := os.DirFS(userBase)
	builtinFS := os.DirFS(builtinBase)

	testutil.WriteTemplateStruct(t, filepath.Join(userBase, "projects", "app"), testutil.NewTemplate("app",
		testutil.WithVariable(template.Variable{Name: "app", Role: template.RoleProjectName, Prompt: "?", Type: template.VariableTypeString})))
	testutil.WriteTemplateStruct(t, filepath.Join(builtinBase, "projects", "app"), testutil.NewTemplate("app",
		testutil.WithDescription("builtin app"),
		testutil.WithVariable(template.Variable{Name: "app", Role: template.RoleProjectName, Prompt: "?", Type: template.VariableTypeString})))
	testutil.WriteTemplateStruct(t, filepath.Join(builtinBase, "features", "docker"), testutil.NewTemplate("docker",
		testutil.WithType(template.TypeFeature)))

	userSource := catalog.Source{Type: catalog.SourceTypeUser, Filesystem: userFS}
	builtinSource := catalog.Source{Type: catalog.SourceTypeBuiltin, Filesystem: builtinFS}

	chain := resolver.NewChainResolver(
		resolver.NewFSResolver(userSource),
		resolver.NewFSResolver(builtinSource),
	)

	t.Run("resolves from first source when present in both (precedence)", func(t *testing.T) {
		res, err := chain.Resolve(template.Ref{Name: "app"})
		require.NoError(t, err)
		assert.Equal(t, "projects/app", res.Path)
		assert.Equal(t, userFS, res.FS)
	})

	t.Run("resolves from second source when absent from first", func(t *testing.T) {
		res, err := chain.Resolve(template.Ref{Name: "docker"})
		require.NoError(t, err)
		assert.Equal(t, "features/docker", res.Path)
		assert.Equal(t, builtinFS, res.FS)
	})

	t.Run("returns error when absent from all sources", func(t *testing.T) {
		_, err := chain.Resolve(template.Ref{Name: "unknown"})
		require.Error(t, err)
		var notFound *template.NotFoundError
		assert.ErrorAs(t, err, &notFound)
	})

	t.Run("empty chain returns NotFoundError", func(t *testing.T) {
		emptyChain := resolver.NewChainResolver()
		_, err := emptyChain.Resolve(template.Ref{Name: "anything"})
		require.Error(t, err)
		var notFound *template.NotFoundError
		assert.ErrorAs(t, err, &notFound)
	})

	t.Run("works with arbitrary resolver implementations", func(t *testing.T) {
		fake := &testutil.FakeResolver{
			Templates: map[string]*template.Template{
				"custom": testutil.NewTemplate("custom"),
			},
		}
		customChain := resolver.NewChainResolver(fake)
		res, err := customChain.Resolve(template.Ref{Name: "custom"})
		require.NoError(t, err)
		assert.Equal(t, "custom", res.Path)
	})
}
