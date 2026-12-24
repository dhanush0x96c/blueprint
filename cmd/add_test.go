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

func buildAddApp(t *testing.T) (*app.Context, string) {
	t.Helper()

	base := t.TempDir()

	tmpl := testutil.NewTemplate("my-addon",
		testutil.WithType(template.TypeAddon),
		testutil.WithDescription("A simple addon template"),
		testutil.WithVariable(template.Variable{
			Name:    "service_name",
			Prompt:  "Service name",
			Type:    template.VariableTypeString,
			Default: "api",
		}),
		testutil.WithFile(template.File{
			Src:  "Dockerfile.tmpl",
			Dest: "Dockerfile",
		}),
	)
	templateDir := filepath.Join(base, "addons", "my-addon")
	testutil.WriteTemplateStruct(t, templateDir, tmpl)

	dockerfileTmpl := "LABEL service={{.service_name}}\n"
	require.NoError(t, os.WriteFile(filepath.Join(templateDir, "Dockerfile.tmpl"), []byte(dockerfileTmpl), 0o644))

	src := catalog.Source{Type: catalog.SourceTypeUser, Filesystem: os.DirFS(base)}
	res := resolver.NewFSResolver(src)

	return &app.Context{Resolver: resolver.NewChainResolver(res)}, base
}

func executeAddCmd(t *testing.T, appCtx *app.Context, args ...string) (string, string, error) {
	t.Helper()

	c := cmd.NewAddCmd(appCtx)
	var stdout, stderr bytes.Buffer
	c.SetOut(&stdout)
	c.SetErr(&stderr)
	c.SetArgs(args)
	err := c.Execute()
	return stdout.String(), stderr.String(), err
}

func TestNewAddCmd_Metadata(t *testing.T) {
	appCtx := &app.Context{}
	c := cmd.NewAddCmd(appCtx)

	assert.Equal(t, "add <template>", c.Use)
	assert.NotEmpty(t, c.Short)
	assert.NotEmpty(t, c.Long)

	targetFlag := c.Flags().Lookup("target")
	require.NotNil(t, targetFlag)
	assert.Equal(t, ".", targetFlag.DefValue)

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

func TestNewAddCmd_ArgCount(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		argCountErr bool
	}{
		{"no args", nil, true},
		{"too many args", []string{"my-addon", "extra"}, true},
		{"one arg", []string{"my-addon"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appCtx, _ := buildAddApp(t)
			appCtx.Options.DryRun = true

			targetDir := t.TempDir()
			args := append(append([]string{}, tt.args...), "--target", targetDir, "--yes")
			_, _, err := executeAddCmd(t, appCtx, args...)
			if tt.argCountErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "accepts 1 arg(s)")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestNewAddCmd_TemplateNotFound(t *testing.T) {
	appCtx, _ := buildAddApp(t)

	_, _, err := executeAddCmd(t, appCtx, "nonexistent", "--target", t.TempDir())
	require.Error(t, err)

	var notFound *template.NotFoundError
	assert.ErrorAs(t, err, &notFound)
	assert.Equal(t, "nonexistent", notFound.Ref)
	assert.Contains(t, err.Error(), "nonexistent")
}

func TestNewAddCmd_RejectsProjectTemplate(t *testing.T) {
	appCtx, base := buildAddApp(t)

	projectTmpl := testutil.NewTemplate("my-project",
		testutil.WithType(template.TypeProject),
		testutil.WithDescription("A project template"),
		testutil.WithVariable(template.Variable{
			Name:    "app_name",
			Prompt:  "Application name",
			Type:    template.VariableTypeString,
			Role:    template.RoleProjectName,
			Default: "my-project",
		}),
	)
	testutil.WriteTemplateStruct(t, filepath.Join(base, "projects", "my-project"), projectTmpl)

	_, _, err := executeAddCmd(t, appCtx, "my-project", "--target", t.TempDir(), "--yes")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `template is of type "project", expected "addon"`)
}

func TestNewAddCmd_TargetDirValidation(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "not-a-dir.txt")
	require.NoError(t, os.WriteFile(filePath, []byte("hi"), 0o644))

	missingDir := filepath.Join(t.TempDir(), "does-not-exist")

	tests := []struct {
		name          string
		target        string
		expectedError string
	}{
		{name: "empty target flag", target: "", expectedError: "invalid target flag: empty directory path"},
		{name: "nonexistent target", target: missingDir, expectedError: "does not exist"},
		{name: "target is a file", target: filePath, expectedError: "is not a directory"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appCtx, _ := buildAddApp(t)

			_, _, err := executeAddCmd(t, appCtx, "my-addon", "--target", tt.target, "--yes")
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedError)
		})
	}
}

func TestNewAddCmd_DryRun(t *testing.T) {
	appCtx, _ := buildAddApp(t)
	appCtx.Options.DryRun = true

	targetDir := t.TempDir()
	stdout, _, err := executeAddCmd(t, appCtx,
		"my-addon",
		"--target", targetDir,
		"--yes",
		"--var", "service_name=worker",
	)
	require.NoError(t, err)

	assert.Contains(t, stdout, "Files to be written (dry run):")
	assert.Contains(t, stdout, "Dockerfile")
	assert.Contains(t, stdout, "No files were written.")

	entries, readErr := os.ReadDir(targetDir)
	require.NoError(t, readErr)
	assert.Empty(t, entries)
}

func TestNewAddCmd_WritesFilesToExistingDir(t *testing.T) {
	appCtx, _ := buildAddApp(t)

	targetDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(targetDir, "existing.txt"), []byte("keep me"), 0o644))

	stdout, _, err := executeAddCmd(t, appCtx,
		"my-addon",
		"--target", targetDir,
		"--yes",
		"--var", "service_name=billing",
	)
	require.NoError(t, err)

	assert.Contains(t, stdout, "Files written:")
	assert.Contains(t, stdout, "Dockerfile")

	data, readErr := os.ReadFile(filepath.Join(targetDir, "Dockerfile"))
	require.NoError(t, readErr)
	assert.Equal(t, "LABEL service=billing\n", string(data))

	existingData, readErr := os.ReadFile(filepath.Join(targetDir, "existing.txt"))
	require.NoError(t, readErr)
	assert.Equal(t, "keep me", string(existingData))
}

func TestNewAddCmd_DefaultsToCurrentDir(t *testing.T) {
	appCtx, _ := buildAddApp(t)

	tmpWD := t.TempDir()
	originalWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(originalWD) })
	require.NoError(t, os.Chdir(tmpWD))

	_, _, err = executeAddCmd(t, appCtx,
		"my-addon",
		"--yes",
		"--var", "service_name=cwd-service",
	)
	require.NoError(t, err)

	data, readErr := os.ReadFile(filepath.Join(tmpWD, "Dockerfile"))
	require.NoError(t, readErr)
	assert.Equal(t, "LABEL service=cwd-service\n", string(data))
}

func TestNewAddCmd_RefusesOverwriteWithoutForce(t *testing.T) {
	appCtx, _ := buildAddApp(t)

	targetDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(targetDir, "Dockerfile"), []byte("old"), 0o644))

	_, _, err := executeAddCmd(t, appCtx,
		"my-addon",
		"--target", targetDir,
		"--yes",
		"--var", "service_name=new",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "file already exists: Dockerfile")

	data, readErr := os.ReadFile(filepath.Join(targetDir, "Dockerfile"))
	require.NoError(t, readErr)
	assert.Equal(t, "old", string(data))
}

func TestNewAddCmd_ForceOverwritesExistingFiles(t *testing.T) {
	appCtx, _ := buildAddApp(t)

	targetDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(targetDir, "Dockerfile"), []byte("old"), 0o644))

	stdout, _, err := executeAddCmd(t, appCtx,
		"my-addon",
		"--target", targetDir,
		"--yes",
		"--force",
		"--var", "service_name=updated",
	)
	require.NoError(t, err)
	assert.Contains(t, stdout, "Files written:")

	data, readErr := os.ReadFile(filepath.Join(targetDir, "Dockerfile"))
	require.NoError(t, readErr)
	assert.Equal(t, "LABEL service=updated\n", string(data))
}

// TODO: add end-to-end tests with a composed template tree verifying global, name-scoped, and node-scoped --var precedence on disk.
func TestNewAddCmd_VarFlags(t *testing.T) {
	tests := []struct {
		name          string
		varArg        string
		expectedValue string
		expectedError string
	}{
		{name: "global var", varArg: "service_name=global", expectedValue: "LABEL service=global\n"},
		{name: "scoped var", varArg: "my-addon:service_name=scoped", expectedValue: "LABEL service=scoped\n"},
		{name: "invalid format", varArg: "service_name", expectedError: "invalid variable format"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appCtx, _ := buildAddApp(t)
			targetDir := t.TempDir()

			_, _, err := executeAddCmd(t, appCtx,
				"my-addon",
				"--target", targetDir,
				"--yes",
				"--var", tt.varArg,
			)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				return
			}

			require.NoError(t, err)
			data, readErr := os.ReadFile(filepath.Join(targetDir, "Dockerfile"))
			require.NoError(t, readErr)
			assert.Equal(t, tt.expectedValue, string(data))
		})
	}
}

// TODO: add end-to-end tests with a composed template tree verifying --exclude omits default-enabled included addon files.
func TestNewAddCmd_IncludeExcludeFlags(t *testing.T) {
	t.Run("validation errors", func(t *testing.T) {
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
				flags:         []string{"--include", "extra", "--exclude", "extra"},
				expectedError: "cannot be both included and excluded",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				appCtx, _ := buildAddApp(t)

				args := append([]string{
					"my-addon",
					"--target", t.TempDir(),
					"--yes",
				}, tt.flags...)
				_, _, err := executeAddCmd(t, appCtx, args...)

				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			})
		}
	})

	t.Run("includes optional nested addon", func(t *testing.T) {
		base := t.TempDir()

		extraTmpl := testutil.NewTemplate("extra",
			testutil.WithType(template.TypeAddon),
			testutil.WithDescription("Optional extra addon"),
			testutil.WithFile(template.File{
				Src:  "EXTRA.txt",
				Dest: "EXTRA.txt",
			}),
		)
		extraDir := filepath.Join(base, "addons", "extra")
		testutil.WriteTemplateStruct(t, extraDir, extraTmpl)
		require.NoError(t, os.WriteFile(filepath.Join(extraDir, "EXTRA.txt"), []byte("extra\n"), 0o644))

		mainTmpl := testutil.NewTemplate("main-addon",
			testutil.WithType(template.TypeAddon),
			testutil.WithDescription("Main addon with optional include"),
			testutil.WithFile(template.File{
				Src:  "MAIN.txt",
				Dest: "MAIN.txt",
			}),
			testutil.WithInclude(template.Include{
				Ref:              "extra",
				EnabledByDefault: false,
			}),
		)
		mainDir := filepath.Join(base, "addons", "main-addon")
		testutil.WriteTemplateStruct(t, mainDir, mainTmpl)
		require.NoError(t, os.WriteFile(filepath.Join(mainDir, "MAIN.txt"), []byte("main\n"), 0o644))

		src := catalog.Source{Type: catalog.SourceTypeUser, Filesystem: os.DirFS(base)}
		appCtx := &app.Context{Resolver: resolver.NewChainResolver(resolver.NewFSResolver(src))}

		targetWithout := t.TempDir()
		_, _, err := executeAddCmd(t, appCtx, "main-addon", "--target", targetWithout, "--yes")
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(targetWithout, "MAIN.txt"))
		assert.NoFileExists(t, filepath.Join(targetWithout, "EXTRA.txt"))

		targetWith := t.TempDir()
		_, _, err = executeAddCmd(t, appCtx, "main-addon", "--target", targetWith, "--yes", "--include", "extra")
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(targetWith, "MAIN.txt"))
		assert.FileExists(t, filepath.Join(targetWith, "EXTRA.txt"))
	})
}
