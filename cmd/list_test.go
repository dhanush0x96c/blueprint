package cmd_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dhanush0x96c/blueprint/cmd"
	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/catalog"
	"github.com/dhanush0x96c/blueprint/internal/cli"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/testutil"
	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	color.NoColor = true
	os.Exit(m.Run())
}

func setupTestApp(t *testing.T) *app.Context {
	t.Helper()

	userBase := t.TempDir()
	builtinBase := t.TempDir()

	testutil.WriteTemplateStruct(
		t,
		filepath.Join(userBase, "projects", "my-cli"),
		testutil.NewTemplate("my-cli",
			testutil.WithType(template.TypeProject),
			testutil.WithDescription("CLI application starter"),
			testutil.WithTags("cli", "go"),
		),
	)
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(userBase, "features", "custom-auth"),
		testutil.NewTemplate("custom-auth",
			testutil.WithType(template.TypeFeature),
			testutil.WithDescription("Custom authentication module"),
			testutil.WithTags("auth", "security"),
		),
	)
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(userBase, "components", "logger"),
		testutil.NewTemplate("logger",
			testutil.WithType(template.TypeComponent),
			testutil.WithDescription("Logging utility module"),
			testutil.WithTags("logging"),
		),
	)

	testutil.WriteTemplateStruct(
		t,
		filepath.Join(builtinBase, "projects", "go-api"),
		testutil.NewTemplate("go-api",
			testutil.WithType(template.TypeProject),
			testutil.WithDescription("REST API server starter"),
			testutil.WithTags("api", "go"),
		),
	)
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(builtinBase, "features", "docker"),
		testutil.NewTemplate("docker",
			testutil.WithType(template.TypeFeature),
			testutil.WithDescription("Containerization setup"),
			testutil.WithTags("devops", "docker"),
		),
	)
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(builtinBase, "components", "readme"),
		testutil.NewTemplate("readme",
			testutil.WithType(template.TypeComponent),
			testutil.WithDescription("Project documentation file"),
			testutil.WithTags("docs"),
		),
	)

	userSource := catalog.Source{Type: catalog.SourceTypeUser, Filesystem: os.DirFS(userBase)}
	builtinSource := catalog.Source{Type: catalog.SourceTypeBuiltin, Filesystem: os.DirFS(builtinBase)}

	return &app.Context{
		Discoverer: catalog.NewMultiSourceDiscoverer(userSource, builtinSource),
	}
}

func executeCmd(t *testing.T, appCtx *app.Context, args ...string) (string, string, error) {
	t.Helper()
	c := cmd.NewListCmd(appCtx)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	c.SetOut(&stdout)
	c.SetErr(&stderr)
	c.SetArgs(args)
	err := c.Execute()
	return stdout.String(), stderr.String(), err
}

func TestNewListCmd_Metadata(t *testing.T) {
	appCtx := &app.Context{}
	c := cmd.NewListCmd(appCtx)

	assert.Equal(t, "list [projects|features|components]", c.Use)
	assert.NotEmpty(t, c.Short)
	assert.NotEmpty(t, c.Long)

	sourceFlag := c.Flags().Lookup("source")
	require.NotNil(t, sourceFlag)
	assert.Equal(t, "s", sourceFlag.Shorthand)
	assert.Equal(t, "", sourceFlag.DefValue)

	quietFlag := c.Flags().Lookup("quiet")
	require.NotNil(t, quietFlag)
	assert.Equal(t, "q", quietFlag.Shorthand)
	assert.Equal(t, "false", quietFlag.DefValue)

	tagsFlag := c.Flags().Lookup("tags")
	require.NotNil(t, tagsFlag)
	assert.Equal(t, "t", tagsFlag.Shorthand)
	assert.Equal(t, "[]", tagsFlag.DefValue)
}

func TestNewListCmd_DefaultListing(t *testing.T) {
	appCtx := setupTestApp(t)

	stdout, stderr, err := executeCmd(t, appCtx)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// Source headers present
	assert.Contains(t, stdout, "USER")
	assert.Contains(t, stdout, "BUILTIN")

	// Template names present
	assert.Contains(t, stdout, "my-cli")
	assert.Contains(t, stdout, "custom-auth")
	assert.Contains(t, stdout, "logger")
	assert.Contains(t, stdout, "go-api")
	assert.Contains(t, stdout, "docker")
	assert.Contains(t, stdout, "readme")

	// When no type arg is passed, showType is true, so types are displayed
	assert.Contains(t, stdout, "project")
	assert.Contains(t, stdout, "feature")
	assert.Contains(t, stdout, "component")

	// Template descriptions present
	assert.Contains(t, stdout, "CLI application starter")
	assert.Contains(t, stdout, "Custom authentication module")
	assert.Contains(t, stdout, "Logging utility module")
	assert.Contains(t, stdout, "REST API server starter")
	assert.Contains(t, stdout, "Containerization setup")
	assert.Contains(t, stdout, "Project documentation file")
}

func TestNewListCmd_TypeFilter(t *testing.T) {
	appCtx := setupTestApp(t)

	tests := []struct {
		name            string
		arg             string
		notContainsType string
	}{
		{
			name:            "projects omits project type column",
			arg:             "projects",
			notContainsType: "project",
		},
		{
			name:            "features omits feature type column",
			arg:             "features",
			notContainsType: "feature",
		},
		{
			name:            "components omits component type column",
			arg:             "components",
			notContainsType: "component",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, err := executeCmd(t, appCtx, tt.arg)
			require.NoError(t, err)
			assert.Empty(t, stderr)
			assert.NotContains(t, stdout, tt.notContainsType)
		})
	}
}

func TestNewListCmd_SourceFilter(t *testing.T) {
	appCtx := setupTestApp(t)

	tests := []struct {
		name        string
		args        []string
		contains    []string
		notContains []string
	}{
		{
			name:        "user source contains only USER header",
			args:        []string{"--source", "user"},
			contains:    []string{"USER"},
			notContains: []string{"BUILTIN"},
		},
		{
			name:        "builtin source contains only BUILTIN header",
			args:        []string{"--source", "builtin"},
			contains:    []string{"BUILTIN"},
			notContains: []string{"USER"},
		},
		{
			name:        "nonexistent source contains no headers",
			args:        []string{"--source", "nonexistent"},
			notContains: []string{"USER", "BUILTIN"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, err := executeCmd(t, appCtx, tt.args...)
			require.NoError(t, err)
			assert.Empty(t, stderr)

			for _, s := range tt.contains {
				assert.Contains(t, stdout, s)
			}
			for _, s := range tt.notContains {
				assert.NotContains(t, stdout, s)
			}
		})
	}
}

func TestNewListCmd_FilterTable(t *testing.T) {
	appCtx := setupTestApp(t)

	tests := []struct {
		name     string
		args     []string
		expected []string
	}{
		// Type filtering
		{
			name:     "type projects",
			args:     []string{"projects", "--quiet"},
			expected: []string{"my-cli", "go-api"},
		},
		{
			name:     "type features",
			args:     []string{"features", "--quiet"},
			expected: []string{"custom-auth", "docker"},
		},
		{
			name:     "type components",
			args:     []string{"components", "--quiet"},
			expected: []string{"logger", "readme"},
		},

		// Source filtering
		{
			name:     "source user",
			args:     []string{"--source", "user", "--quiet"},
			expected: []string{"my-cli", "custom-auth", "logger"},
		},
		{
			name:     "source builtin",
			args:     []string{"--source", "builtin", "--quiet"},
			expected: []string{"go-api", "docker", "readme"},
		},
		{
			name:     "source nonexistent",
			args:     []string{"--source", "nonexistent", "--quiet"},
			expected: nil,
		},

		// Tag filtering
		{
			name:     "tag single with --tags",
			args:     []string{"--tags", "api", "--quiet"},
			expected: []string{"go-api"},
		},

		{
			name:     "tag matching multiple sources",
			args:     []string{"--tags", "go", "--quiet"},
			expected: []string{"my-cli", "go-api"},
		},
		{
			name:     "multiple tags comma-separated",
			args:     []string{"--tags", "security,docs", "--quiet"},
			expected: []string{"custom-auth", "readme"},
		},
		{
			name:     "multiple tags repeated flags",
			args:     []string{"--tags", "security", "--tags", "docs", "--quiet"},
			expected: []string{"custom-auth", "readme"},
		},
		{
			name:     "tag unmatched",
			args:     []string{"--tags", "nonexistent", "--quiet"},
			expected: nil,
		},

		// Combined filtering
		{
			name:     "combined type and source",
			args:     []string{"projects", "--source", "user", "--quiet"},
			expected: []string{"my-cli"},
		},
		{
			name:     "combined type and tag",
			args:     []string{"features", "--tags", "auth", "--quiet"},
			expected: []string{"custom-auth"},
		},
		{
			name:     "combined source and tag",
			args:     []string{"--source", "builtin", "--tags", "docker", "--quiet"},
			expected: []string{"docker"},
		},
		{
			name:     "combined type, source, and tag",
			args:     []string{"features", "--source", "builtin", "--tags", "devops", "--quiet"},
			expected: []string{"docker"},
		},
		{
			name:     "combined filters with no match",
			args:     []string{"projects", "--source", "builtin", "--tags", "cli", "--quiet"},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, err := executeCmd(t, appCtx, tt.args...)
			require.NoError(t, err)
			assert.Empty(t, stderr)

			var got []string
			trimmed := strings.TrimSpace(stdout)
			if trimmed != "" {
				got = strings.Split(trimmed, "\n")
			}
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestNewListCmd_InvalidType(t *testing.T) {
	appCtx := setupTestApp(t)

	_, _, err := executeCmd(t, appCtx, "unknown")
	require.Error(t, err)

	var invalidErr *cli.InvalidTemplateTypeError
	require.ErrorAs(t, err, &invalidErr)
	assert.Equal(t, "unknown", invalidErr.Type)
	assert.Equal(t, "invalid template type: unknown", err.Error())
}

func TestNewListCmd_TooManyArgs(t *testing.T) {
	appCtx := setupTestApp(t)

	_, _, err := executeCmd(t, appCtx, "projects", "extra")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "accepts at most 1 arg(s)")
}

func TestNewListCmd_Quiet(t *testing.T) {
	appCtx := setupTestApp(t)

	stdout, stderr, err := executeCmd(t, appCtx, "--quiet")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	expected := []string{
		"my-cli",
		"custom-auth",
		"logger",
		"go-api",
		"docker",
		"readme",
	}
	assert.Equal(t, expected, lines)

	// Verify absence of headers, types, and descriptions
	assert.NotContains(t, stdout, "USER")
	assert.NotContains(t, stdout, "BUILTIN")
	assert.NotContains(t, stdout, "project")
	assert.NotContains(t, stdout, "starter")
}

func TestNewListCmd_EmptyCatalog(t *testing.T) {
	emptyUser := t.TempDir()
	emptyBuiltin := t.TempDir()

	appCtx := &app.Context{
		Discoverer: catalog.NewMultiSourceDiscoverer(
			catalog.Source{Type: catalog.SourceTypeUser, Filesystem: os.DirFS(emptyUser)},
			catalog.Source{Type: catalog.SourceTypeBuiltin, Filesystem: os.DirFS(emptyBuiltin)},
		),
	}

	stdout, stderr, err := executeCmd(t, appCtx)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Empty(t, stdout)
}

func TestNewListCmd_SkippedEmptyGroup(t *testing.T) {
	userBase := t.TempDir()
	emptyBuiltin := t.TempDir()

	testutil.WriteTemplateStruct(
		t,
		filepath.Join(userBase, "projects", "only-user"),
		testutil.NewTemplate("only-user",
			testutil.WithType(template.TypeProject),
			testutil.WithDescription("Only user template"),
		),
	)

	appCtx := &app.Context{
		Discoverer: catalog.NewMultiSourceDiscoverer(
			catalog.Source{Type: catalog.SourceTypeUser, Filesystem: os.DirFS(userBase)},
			catalog.Source{Type: catalog.SourceTypeBuiltin, Filesystem: os.DirFS(emptyBuiltin)},
		),
	}

	stdout, stderr, err := executeCmd(t, appCtx)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	assert.Contains(t, stdout, "USER")
	assert.Contains(t, stdout, "only-user")
	// BUILTIN group should be completely omitted because it has 0 templates
	assert.NotContains(t, stdout, "BUILTIN")
}

func TestNewListCmd_IgnoresCorruptTemplates(t *testing.T) {
	userBase := t.TempDir()

	// Valid template
	testutil.WriteTemplateStruct(
		t,
		filepath.Join(userBase, "projects", "valid-app"),
		testutil.NewTemplate("valid-app",
			testutil.WithType(template.TypeProject),
			testutil.WithDescription("A valid template"),
		),
	)

	// Corrupted template
	corruptDir := filepath.Join(userBase, "broken")
	require.NoError(t, os.MkdirAll(corruptDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(corruptDir, "template.yaml"), []byte("invalid: yaml: ["), 0o600))

	appCtx := &app.Context{
		Discoverer: catalog.NewMultiSourceDiscoverer(
			catalog.Source{Type: catalog.SourceTypeUser, Filesystem: os.DirFS(userBase)},
		),
	}

	stdout, stderr, err := executeCmd(t, appCtx)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	assert.Contains(t, stdout, "USER")
	assert.Contains(t, stdout, "valid-app")
}

// TestNewListCmd_CaseInsensitivity verifies that commands produce identical
// output regardless of the case used for type and source arguments.
func TestNewListCmd_CaseInsensitivity(t *testing.T) {
	appCtx := setupTestApp(t)

	tests := []struct {
		name      string
		canonical []string
		variant   []string
	}{
		{
			name:      "type arg: projects vs PROJECTS",
			canonical: []string{"projects"},
			variant:   []string{"PROJECTS"},
		},
		{
			name:      "type arg: features vs FEATURES",
			canonical: []string{"features"},
			variant:   []string{"FEATURES"},
		},
		{
			name:      "type arg: components vs COMPONENTS",
			canonical: []string{"components"},
			variant:   []string{"COMPONENTS"},
		},
		{
			name:      "source arg: user vs USER",
			canonical: []string{"--source", "user", "--quiet"},
			variant:   []string{"--source", "USER", "--quiet"},
		},
		{
			name:      "source arg: builtin vs BUILTIN",
			canonical: []string{"--source", "builtin", "--quiet"},
			variant:   []string{"--source", "BUILTIN", "--quiet"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			canonical, _, err := executeCmd(t, appCtx, tt.canonical...)
			require.NoError(t, err)

			variant, _, err := executeCmd(t, appCtx, tt.variant...)
			require.NoError(t, err)

			assert.Equal(t, canonical, variant)
		})
	}
}
