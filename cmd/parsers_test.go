package cmd

import (
	"testing"

	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/vars"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTemplateType(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   template.Type
		wantOK bool
	}{
		{name: "singular project", input: "project", want: template.TypeProject, wantOK: true},
		{name: "plural projects", input: "projects", want: template.TypeProject, wantOK: true},
		{name: "uppercase project", input: "PROJECT", want: template.TypeProject, wantOK: true},
		{name: "whitespace around projects", input: "  projects  ", want: template.TypeProject, wantOK: true},
		{name: "singular addon", input: "addon", want: template.TypeAddon, wantOK: true},
		{name: "plural addons", input: "addons", want: template.TypeAddon, wantOK: true},
		{name: "mixed case addon", input: "AdDoN", want: template.TypeAddon, wantOK: true},
		{name: "whitespace around addon", input: " addon ", want: template.TypeAddon, wantOK: true},
		{name: "empty string", input: "", want: "", wantOK: false},
		{name: "unknown type", input: "unknown", want: "", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseTemplateType(tt.input)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseVarFlags(t *testing.T) {
	tests := []struct {
		name          string
		flags         []string
		expected      vars.Variables
		expectedError string
	}{
		{
			name:  "empty flags",
			flags: nil,
			expected: vars.Variables{
				Global:       map[string]string{},
				NameSpecific: map[string]map[string]string{},
				NodeSpecific: map[string]map[string]string{},
			},
		},
		{
			name:  "global, name-scoped, and node-scoped",
			flags: []string{"app=demo", "web:port=8080", "#0:host=localhost"},
			expected: vars.Variables{
				Global:       map[string]string{"app": "demo"},
				NameSpecific: map[string]map[string]string{"web": {"port": "8080"}},
				NodeSpecific: map[string]map[string]string{"0": {"host": "localhost"}},
			},
		},
		{
			name:          "missing equals",
			flags:         []string{"app"},
			expectedError: "invalid variable format",
		},
		{
			name:          "scoped missing key",
			flags:         []string{"web:=8080"},
			expectedError: "invalid variable format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseVarFlags(tt.flags)
			if tt.expectedError != "" {
				require.Error(t, err)
				var invalidArgErr *invalidArgumentError
				assert.ErrorAs(t, err, &invalidArgErr)
				assert.Contains(t, err.Error(), tt.expectedError)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestParseIncludeFlags(t *testing.T) {
	tests := []struct {
		name          string
		includeFlags  []string
		excludeFlags  []string
		expected      map[string]bool
		expectedError string
	}{
		{
			name:     "empty flags",
			expected: nil,
		},
		{
			name:         "include and exclude distinct",
			includeFlags: []string{"docker", "ci"},
			excludeFlags: []string{"lint"},
			expected: map[string]bool{
				"docker": true,
				"ci":     true,
				"lint":   false,
			},
		},
		{
			name:          "empty include",
			includeFlags:  []string{""},
			expectedError: "empty template name",
		},
		{
			name:          "empty exclude",
			excludeFlags:  []string{""},
			expectedError: "empty template name",
		},
		{
			name:          "conflicting include and exclude",
			includeFlags:  []string{"docker"},
			excludeFlags:  []string{"docker"},
			expectedError: "cannot be both included and excluded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseIncludeFlags(tt.includeFlags, tt.excludeFlags)
			if tt.expectedError != "" {
				require.Error(t, err)
				var invalidArgErr *invalidArgumentError
				assert.ErrorAs(t, err, &invalidArgErr)
				assert.Contains(t, err.Error(), tt.expectedError)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expected, got)
		})
	}
}
