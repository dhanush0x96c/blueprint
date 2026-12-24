package cmd_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/dhanush0x96c/blueprint/cmd"
	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/catalog"
	"github.com/dhanush0x96c/blueprint/internal/resolver"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildInitApp(t *testing.T) (*app.Context, string) {
	t.Helper()

	base := t.TempDir()

	tmpl := testutil.NewTemplate("my-app",
		testutil.WithType(template.TypeProject),
		testutil.WithDescription("A simple app template"),
		testutil.WithVariable(template.Variable{
			Name:    "app_name",
			Prompt:  "Application name",
			Type:    template.VariableTypeString,
			Role:    template.RoleProjectName,
			Default: "my-app",
		}),
		testutil.WithFile(template.File{
			Src:  "README.md.tmpl",
			Dest: "README.md",
		}),
	)
	templateDir := filepath.Join(base, "projects", "my-app")
	testutil.WriteTemplateStruct(t, templateDir, tmpl)

	readmeTmpl := "# {{.app_name}}\n"
	require.NoError(t, os.WriteFile(filepath.Join(templateDir, "README.md.tmpl"), []byte(readmeTmpl), 0o644))

	src := catalog.Source{Type: catalog.SourceTypeUser, Filesystem: os.DirFS(base)}
	res := resolver.NewFSResolver(src)

	return &app.Context{Resolver: resolver.NewChainResolver(res)}, base
}

func executeInitCmd(t *testing.T, appCtx *app.Context, args ...string) (string, string, error) {
	t.Helper()

	c := cmd.NewInitCmd(appCtx)
	var stdout, stderr bytes.Buffer
	c.SetOut(&stdout)
	c.SetErr(&stderr)
	c.SetArgs(args)
	err := c.Execute()
	return stdout.String(), stderr.String(), err
}

func TestNewInitCmd_Metadata(t *testing.T) {
	appCtx := &app.Context{}
	c := cmd.NewInitCmd(appCtx)

	assert.Equal(t, "init <template> [output-dir]", c.Use)
	assert.NotEmpty(t, c.Short)
	assert.NotEmpty(t, c.Long)

	forceFlag := c.Flags().Lookup("force")
	require.NotNil(t, forceFlag)
	assert.Equal(t, "f", forceFlag.Shorthand)
	assert.Equal(t, "false", forceFlag.DefValue)

	yesFlag := c.Flags().Lookup("yes")
	require.NotNil(t, yesFlag)
	assert.Equal(t, "y", yesFlag.Shorthand)
	assert.Equal(t, "false", yesFlag.DefValue)

	require.NotNil(t, c.Flags().Lookup("var"))
	require.NotNil(t, c.Flags().Lookup("include"))
	require.NotNil(t, c.Flags().Lookup("exclude"))
}

func TestNewInitCmd_ArgCount(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		argCountErr bool
	}{
		{"no args", nil, true},
		{"too many args", []string{"tmpl", "outdir", "extra"}, true},
		{"one arg (template only)", []string{"my-app"}, false},
		{"two args (template + output dir)", []string{"my-app", "outdir"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appCtx, _ := buildInitApp(t)
			appCtx.Options.DryRun = true
			_, _, err := executeInitCmd(t, appCtx, append(tt.args, "--yes")...)
			if tt.argCountErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "accepts between 1 and 2 arg(s)")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestNewInitCmd_TemplateNotFound(t *testing.T) {
	appCtx, _ := buildInitApp(t)

	_, _, err := executeInitCmd(t, appCtx, "nonexistent", t.TempDir())
	require.Error(t, err)

	var notFound *template.NotFoundError
	assert.ErrorAs(t, err, &notFound)
	assert.Equal(t, "nonexistent", notFound.Ref)
	assert.Contains(t, err.Error(), "nonexistent")
}

func TestNewInitCmd_RejectsAddonTemplate(t *testing.T) {
	appCtx, base := buildInitApp(t)

	addonTmpl := testutil.NewTemplate("my-addon",
		testutil.WithType(template.TypeAddon),
		testutil.WithDescription("An addon template"),
	)
	testutil.WriteTemplateStruct(t, filepath.Join(base, "addons", "my-addon"), addonTmpl)

	_, _, err := executeInitCmd(t, appCtx, "my-addon", t.TempDir(), "--yes")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `template is of type "addon", expected "project"`)
}

func TestNewInitCmd_DryRun(t *testing.T) {
	appCtx, _ := buildInitApp(t)
	appCtx.Options.DryRun = true

	outputDir := t.TempDir()
	stdout, _, err := executeInitCmd(t, appCtx,
		"my-app", outputDir,
		"--yes",
		"--var", "app_name=testproject",
	)
	require.NoError(t, err)

	assert.Contains(t, stdout, "Files to be written (dry run):")
	assert.Contains(t, stdout, "README.md")
	assert.Contains(t, stdout, "No files were written.")

	entries, readErr := os.ReadDir(outputDir)
	require.NoError(t, readErr)
	assert.Empty(t, entries)
}

func TestNewInitCmd_WritesFiles(t *testing.T) {
	appCtx, _ := buildInitApp(t)

	outputDir := t.TempDir()
	stdout, _, err := executeInitCmd(t, appCtx,
		"my-app", outputDir,
		"--yes",
		"--var", "app_name=myproject",
	)
	require.NoError(t, err)

	assert.Contains(t, stdout, "Files written:")
	assert.Contains(t, stdout, "README.md")

	data, readErr := os.ReadFile(filepath.Join(outputDir, "README.md"))
	require.NoError(t, readErr)
	assert.Contains(t, string(data), "myproject")
}

func TestNewInitCmd_OutputDirDerivedFromProjectName(t *testing.T) {
	appCtx, _ := buildInitApp(t)

	tmpWD := t.TempDir()
	originalWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(originalWD) })
	require.NoError(t, os.Chdir(tmpWD))

	_, _, err = executeInitCmd(t, appCtx,
		"my-app",
		"--yes",
		"--var", "app_name=derived-name",
	)
	require.NoError(t, err)

	_, statErr := os.Stat(filepath.Join(tmpWD, "derived-name"))
	assert.NoError(t, statErr)
}

func TestNewInitCmd_RefusesNonEmptyOutputDir(t *testing.T) {
	appCtx, _ := buildInitApp(t)

	outputDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outputDir, "existing.txt"), []byte("hi"), 0o644))

	_, _, err := executeInitCmd(t, appCtx,
		"my-app", outputDir,
		"--yes",
		"--var", "app_name=myproject",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not empty")
}

func TestNewInitCmd_DryRunRefusesNonEmptyOutputDir(t *testing.T) {
	appCtx, _ := buildInitApp(t)
	appCtx.Options.DryRun = true

	outputDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outputDir, "existing.txt"), []byte("hi"), 0o644))

	_, _, err := executeInitCmd(t, appCtx,
		"my-app", outputDir,
		"--yes",
		"--var", "app_name=myproject",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not empty")
}

func TestNewInitCmd_ForceOverwritesNonEmptyDir(t *testing.T) {
	appCtx, _ := buildInitApp(t)

	outputDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outputDir, "existing.txt"), []byte("hi"), 0o644))

	_, _, err := executeInitCmd(t, appCtx,
		"my-app", outputDir,
		"--yes",
		"--force",
		"--var", "app_name=myproject",
	)
	require.NoError(t, err)

	_, statErr := os.Stat(filepath.Join(outputDir, "README.md"))
	assert.NoError(t, statErr)
}

func TestNewInitCmd_ForceOverwritesExistingFiles(t *testing.T) {
	appCtx, _ := buildInitApp(t)

	outputDir := t.TempDir()

	_, _, err := executeInitCmd(t, appCtx,
		"my-app", outputDir,
		"--yes",
		"--var", "app_name=myproject",
	)
	require.NoError(t, err)

	stdout, _, err := executeInitCmd(t, appCtx,
		"my-app", outputDir,
		"--yes",
		"--force",
		"--var", "app_name=myproject",
	)
	require.NoError(t, err)
	assert.Contains(t, stdout, "Files written:")
}

// TODO: add end-to-end tests with a composed template tree verifying global, name-scoped, and node-scoped --var precedence on disk.
func TestParseVarFlag(t *testing.T) {
	tests := []struct {
		name          string
		varArg        string
		expectedValue string
		expectedError string
	}{
		{name: "global var", varArg: "app_name=globalvalue", expectedValue: "globalvalue"},
		{name: "scoped var", varArg: "my-app:app_name=scopedvalue", expectedValue: "scopedvalue"},
		{name: "node-scoped var", varArg: "#0:app_name=nodevalue"},
		{name: "invalid format", varArg: "app_name", expectedError: "invalid variable format"},
		{name: "scoped var missing key", varArg: "my-app:=value", expectedError: "invalid variable format"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appCtx, _ := buildInitApp(t)
			outputDir := t.TempDir()

			_, _, err := executeInitCmd(t, appCtx,
				"my-app", outputDir,
				"--yes",
				"--var", tt.varArg,
			)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				return
			}

			require.NoError(t, err)
			if tt.expectedValue != "" {
				data, readErr := os.ReadFile(filepath.Join(outputDir, "README.md"))
				require.NoError(t, readErr)
				assert.Contains(t, string(data), tt.expectedValue)
			}
		})
	}
}

// TODO: add end-to-end tests with a composed template tree verifying --include/--exclude control which included template files are written.
func TestParseIncludeExcludeFlags(t *testing.T) {
	tests := []struct {
		name          string
		flags         []string
		expectedError string
	}{
		{
			name:          "empty include",
			flags:         []string{"--include", ""},
			expectedError: "empty template name",
		},
		{
			name:          "empty exclude",
			flags:         []string{"--exclude", ""},
			expectedError: "empty template name",
		},
		{
			name:          "conflicting include and exclude",
			flags:         []string{"--include", "feat", "--exclude", "feat"},
			expectedError: "cannot be both included and excluded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appCtx, _ := buildInitApp(t)

			args := append([]string{
				"my-app", t.TempDir(),
				"--yes",
				"--var", "app_name=myproject",
			}, tt.flags...)
			_, _, err := executeInitCmd(t, appCtx, args...)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedError)
		})
	}
}
