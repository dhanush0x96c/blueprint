package catalog_test

import (
	"os"
	"path/filepath"
	"testing"

	source "github.com/dhanush0x96c/blueprint/internal/catalog"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscoverer_Discover(t *testing.T) {
	base := t.TempDir()
	d := source.NewDiscoverer(source.Source{
		Type:       source.SourceTypeUser,
		Filesystem: os.DirFS(base),
	})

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
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(base, "projects", "go-api"),
		testutil.NewTemplate("go-api",
			testutil.WithVariable(template.Variable{Name: "app", Role: template.RoleProjectName, Prompt: "?", Type: template.VariableTypeString}),
			testutil.WithTags("go", "api"),
		),
	)
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(base, "features", "testing"),
		testutil.NewTemplate("testing", testutil.WithType(template.TypeFeature)),
	)
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(base, "features", "auth"),
		testutil.NewTemplate("auth",
			testutil.WithType(template.TypeFeature),
			testutil.WithTags("auth", "security"),
		),
	)

	t.Run("discovers all templates without options", func(t *testing.T) {
		results, err := d.Discover()
		require.NoError(t, err)
		require.Len(t, results, 4)

		nameMap := make(map[string]source.Result)
		for _, res := range results {
			require.NotNil(t, res.FS)
			require.NotEmpty(t, res.Path)
			require.NotNil(t, res.Metadata)
			nameMap[res.Metadata.Name] = res
		}

		assert.Contains(t, nameMap, "go-cli")
		assert.Equal(t, "projects/go-cli", nameMap["go-cli"].Path)
		assert.Contains(t, nameMap, "go-api")
		assert.Equal(t, "projects/go-api", nameMap["go-api"].Path)
		assert.Contains(t, nameMap, "testing")
		assert.Equal(t, "features/testing", nameMap["testing"].Path)
		assert.Contains(t, nameMap, "auth")
		assert.Equal(t, "features/auth", nameMap["auth"].Path)
	})

	t.Run("returns valid templates and combined error on invalid template", func(t *testing.T) {
		brokenDir := filepath.Join(base, "broken")
		require.NoError(t, os.MkdirAll(brokenDir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(brokenDir, "template.yaml"), []byte("invalid: yaml: ["), 0o600))

		results, err := d.Discover()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to load metadata")
		// Valid templates should still be returned
		assert.Len(t, results, 4)
	})

	t.Run("empty or nil filesystem", func(t *testing.T) {
		nilD := source.NewDiscoverer(source.Source{
			Type:       source.SourceTypeUser,
			Filesystem: nil,
		})
		results, err := nilD.Discover()
		require.NoError(t, err)
		assert.Nil(t, results)

		emptyDir := t.TempDir()
		emptyD := source.NewDiscoverer(source.Source{
			Type:       source.SourceTypeUser,
			Filesystem: os.DirFS(emptyDir),
		})
		results, err = emptyD.Discover()
		require.NoError(t, err)
		assert.Empty(t, results)
	})
}

func TestMultiSourceDiscoverer_Discover(t *testing.T) {
	userBase := t.TempDir()
	builtinBase := t.TempDir()

	testutil.WriteTemplateStruct(
		t,
		filepath.Join(userBase, "projects", "my-cli"),
		testutil.NewTemplate("my-cli",
			testutil.WithVariable(template.Variable{
				Name:   "app",
				Role:   template.RoleProjectName,
				Prompt: "?",
				Type:   template.VariableTypeString,
			}),
		),
	)
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(userBase, "features", "custom-auth"),
		testutil.NewTemplate("custom-auth",
			testutil.WithType(template.TypeFeature),
			testutil.WithTags("auth"),
		),
	)

	testutil.WriteTemplateStruct(
		t,
		filepath.Join(builtinBase, "components", "readme"),
		testutil.NewTemplate("readme", testutil.WithType(template.TypeComponent)),
	)
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(builtinBase, "projects", "go-api"),
		testutil.NewTemplate("go-api",
			testutil.WithVariable(template.Variable{
				Name:   "app",
				Role:   template.RoleProjectName,
				Prompt: "?",
				Type:   template.VariableTypeString,
			}),
			testutil.WithTags("go", "api"),
		),
	)
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(builtinBase, "features", "docker"),
		testutil.NewTemplate("docker",
			testutil.WithType(template.TypeFeature),
			testutil.WithTags("devops"),
		),
	)

	userSource := source.Source{Type: source.SourceTypeUser, Filesystem: os.DirFS(userBase)}
	builtinSource := source.Source{Type: source.SourceTypeBuiltin, Filesystem: os.DirFS(builtinBase)}

	multi := source.NewMultiSourceDiscoverer(userSource, builtinSource)

	t.Run("discovers all templates grouped by source with count and sorted", func(t *testing.T) {
		groups, err := multi.Discover(source.Options{})
		require.NoError(t, err)
		require.Len(t, groups, 2)

		// First group: User
		assert.Equal(t, source.SourceTypeUser, groups[0].Source)
		assert.Equal(t, 2, groups[0].Count)
		require.Len(t, groups[0].Results, 2)
		assert.Equal(t, "my-cli", groups[0].Results[0].Metadata.Name)      // project
		assert.Equal(t, "custom-auth", groups[0].Results[1].Metadata.Name) // feature

		// Second group: Builtin, sorted by Project -> Feature -> Component
		assert.Equal(t, source.SourceTypeBuiltin, groups[1].Source)
		assert.Equal(t, 3, groups[1].Count)
		require.Len(t, groups[1].Results, 3)
		assert.Equal(t, "go-api", groups[1].Results[0].Metadata.Name) // project
		assert.Equal(t, "docker", groups[1].Results[1].Metadata.Name) // feature
		assert.Equal(t, "readme", groups[1].Results[2].Metadata.Name) // component
	})

	t.Run("filter by template type", func(t *testing.T) {
		groups, err := multi.Discover(source.Options{
			Type: template.TypeProject,
		})
		require.NoError(t, err)
		require.Len(t, groups, 2)

		assert.Equal(t, source.SourceTypeUser, groups[0].Source)
		assert.Equal(t, 1, groups[0].Count)
		assert.Equal(t, "my-cli", groups[0].Results[0].Metadata.Name)

		assert.Equal(t, source.SourceTypeBuiltin, groups[1].Source)
		assert.Equal(t, 1, groups[1].Count)
		assert.Equal(t, "go-api", groups[1].Results[0].Metadata.Name)
	})

	t.Run("filter by source", func(t *testing.T) {
		groups, err := multi.Discover(source.Options{
			Source: source.SourceTypeBuiltin,
		})
		require.NoError(t, err)
		require.Len(t, groups, 1)

		assert.Equal(t, source.SourceTypeBuiltin, groups[0].Source)
		assert.Equal(t, 3, groups[0].Count)
	})

	t.Run("filter by tag", func(t *testing.T) {
		groups, err := multi.Discover(source.Options{
			Tags: []string{"auth"},
		})
		require.NoError(t, err)
		require.Len(t, groups, 1)

		assert.Equal(t, source.SourceTypeUser, groups[0].Source)
		assert.Equal(t, 1, groups[0].Count)
		assert.Equal(t, "custom-auth", groups[0].Results[0].Metadata.Name)
	})

	t.Run("filter by multiple tags", func(t *testing.T) {
		groups, err := multi.Discover(source.Options{
			Tags: []string{"auth", "devops"},
		})
		require.NoError(t, err)
		require.Len(t, groups, 2)

		assert.Equal(t, source.SourceTypeUser, groups[0].Source)
		assert.Equal(t, 1, groups[0].Count)
		assert.Equal(t, "custom-auth", groups[0].Results[0].Metadata.Name)

		assert.Equal(t, source.SourceTypeBuiltin, groups[1].Source)
		assert.Equal(t, 1, groups[1].Count)
		assert.Equal(t, "docker", groups[1].Results[0].Metadata.Name)
	})

	t.Run("filter by type and tag", func(t *testing.T) {
		groups, err := multi.Discover(source.Options{
			Type: template.TypeFeature,
			Tags: []string{"devops"},
		})
		require.NoError(t, err)
		require.Len(t, groups, 1)

		assert.Equal(t, source.SourceTypeBuiltin, groups[0].Source)
		assert.Equal(t, 1, groups[0].Count)
		assert.Equal(t, "docker", groups[0].Results[0].Metadata.Name)
	})

	t.Run("grouping multiple sources with same type", func(t *testing.T) {
		extraUserBase := t.TempDir()
		testutil.WriteTemplateStruct(t, filepath.Join(extraUserBase, "projects", "extra-cli"), testutil.NewTemplate("extra-cli",
			testutil.WithVariable(template.Variable{Name: "app", Role: template.RoleProjectName, Prompt: "?", Type: template.VariableTypeString})))

		extraUserSource := source.Source{Type: source.SourceTypeUser, Filesystem: os.DirFS(extraUserBase)}
		multiSame := source.NewMultiSourceDiscoverer(userSource, extraUserSource)

		groups, err := multiSame.Discover(source.Options{})
		require.NoError(t, err)
		require.Len(t, groups, 1)
		assert.Equal(t, source.SourceTypeUser, groups[0].Source)
		assert.Equal(t, 3, groups[0].Count)
		// sorted: my-cli and extra-cli are projects, custom-auth is feature
		assert.Equal(t, "extra-cli", groups[0].Results[0].Metadata.Name)
		assert.Equal(t, "my-cli", groups[0].Results[1].Metadata.Name)
		assert.Equal(t, "custom-auth", groups[0].Results[2].Metadata.Name)
	})

	t.Run("error handling with IgnoreErrors false and true", func(t *testing.T) {
		errBase := t.TempDir()
		brokenDir := filepath.Join(errBase, "broken")
		require.NoError(t, os.MkdirAll(brokenDir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(brokenDir, "template.yaml"), []byte("invalid: yaml: ["), 0o600))

		errSource := source.Source{Type: source.SourceTypeUser, Filesystem: os.DirFS(errBase)}
		multiErr := source.NewMultiSourceDiscoverer(errSource, builtinSource)

		// With IgnoreErrors false, returns error
		_, err := multiErr.Discover(source.Options{IgnoreErrors: false})
		require.Error(t, err)

		// With IgnoreErrors true, ignores error and discovers valid templates
		groups, err := multiErr.Discover(source.Options{IgnoreErrors: true})
		require.NoError(t, err)
		require.Len(t, groups, 1)
		assert.Equal(t, source.SourceTypeBuiltin, groups[0].Source)
	})
}
