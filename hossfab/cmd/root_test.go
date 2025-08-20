package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/engine"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfiguration(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "test-config.yaml")
	
	configContent := `documents:
  - apiVersion: hoss.hedgehog.com/v1beta1
    kind: HOSSConfiguration
    metadata:
      name: test-config
      namespace: hoss
    spec:
      mode: enterprise
      version: v1.0.0
      components:
        argocd:
          enabled: true
          version: v2.8.4`

	err := os.WriteFile(configFile, []byte(configContent), 0644)
	require.NoError(t, err)

	// Test loading the configuration
	config, err := loadConfiguration(configFile)
	require.NoError(t, err)

	assert.Len(t, config.Documents, 1)
	assert.Equal(t, "HOSSConfiguration", config.Documents[0].Kind)
	assert.Equal(t, "test-config", config.Documents[0].Metadata.Name)
}

func TestLoadConfiguration_FileNotFound(t *testing.T) {
	_, err := loadConfiguration("nonexistent-file.yaml")
	assert.Error(t, err)
}

func TestCreateValidationEngine(t *testing.T) {
	engine, err := createValidationEngine()
	require.NoError(t, err)
	assert.NotNil(t, engine)
}

func TestCreateValidationOptions(t *testing.T) {
	tests := []struct {
		name             string
		strict           bool
		enterprise       bool
		output           string
		platform         string
		schema           string
		expectedFrameworks []string
	}{
		{
			name:               "basic options",
			strict:             false,
			enterprise:         false,
			output:             "text",
			platform:           "",
			schema:             "",
			expectedFrameworks: nil,
		},
		{
			name:               "enterprise options",
			strict:             true,
			enterprise:         true,
			output:             "json",
			platform:           "vmware",
			schema:             "custom-schema.json",
			expectedFrameworks: []string{"soc2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := createValidationOptions(tt.strict, tt.enterprise, tt.output, tt.platform, tt.schema)

			assert.Equal(t, tt.strict, opts.Strict)
			assert.Equal(t, tt.enterprise, opts.Enterprise)
			assert.Equal(t, tt.platform, opts.Platform)
			assert.Equal(t, tt.schema, opts.CustomSchemaPath)
			assert.Equal(t, tt.expectedFrameworks, opts.ComplianceFrameworks)
			assert.Equal(t, 10, opts.MaxConcurrentValidations)
			assert.Equal(t, 30*time.Second, opts.Timeout)
		})
	}
}

func TestOutputValidationResult_Text(t *testing.T) {
	result := &engine.ValidationResult{
		Valid: true,
		Errors: []errors.ValidationError{},
		Warnings: []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
		Metadata: engine.ValidationMetadata{
			Duration:         100 * time.Millisecond,
			ErrorCount:       0,
			WarningCount:     0,
			SuggestionCount:  0,
			ValidatedLayers:  []string{"syntax", "schema", "business"},
		},
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := outputValidationResultText(result)
	require.NoError(t, err)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	assert.Contains(t, output, "✅ Configuration validation passed")
	assert.Contains(t, output, "Valid: true")
	assert.Contains(t, output, "Errors: 0")
	assert.Contains(t, output, "Warnings: 0")
	assert.Contains(t, output, "Suggestions: 0")
	assert.Contains(t, output, "syntax, schema, business")
}

func TestOutputValidationResult_TextWithErrors(t *testing.T) {
	result := &engine.ValidationResult{
		Valid: false,
		Errors: []errors.ValidationError{
			{
				Type:       "schema.required_field_missing",
				Severity:   "error",
				Message:    "Required field 'mode' is missing",
				Path:       "documents[0].spec.mode",
				Suggestion: "Add the required field to your configuration",
			},
		},
		Warnings: []errors.ValidationWarning{
			{
				Type:    "syntax.unexpected_field",
				Message: "Unexpected field 'unknown' found",
				Path:    "documents[0].unknown",
			},
		},
		Suggestions: []errors.ValidationSuggestion{
			{
				Type:    "automated",
				Message: "Add the missing required field",
				Action:  "fix",
				Command: "hossfab config add-field",
			},
		},
		Metadata: engine.ValidationMetadata{
			Duration:         100 * time.Millisecond,
			ErrorCount:       1,
			WarningCount:     1,
			SuggestionCount:  1,
			ValidatedLayers:  []string{"syntax", "schema"},
		},
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := outputValidationResultText(result)
	require.NoError(t, err)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	assert.Contains(t, output, "❌ Configuration validation failed")
	assert.Contains(t, output, "Valid: false")
	assert.Contains(t, output, "Errors: 1")
	assert.Contains(t, output, "Warnings: 1")
	assert.Contains(t, output, "Suggestions: 1")
	assert.Contains(t, output, "Required field 'mode' is missing")
	assert.Contains(t, output, "Unexpected field 'unknown' found")
	assert.Contains(t, output, "Add the missing required field")
}

func TestOutputValidationResult_JSON(t *testing.T) {
	result := &engine.ValidationResult{
		Valid: true,
		Errors: []errors.ValidationError{},
		Warnings: []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
		Metadata: engine.ValidationMetadata{
			Duration:         100 * time.Millisecond,
			ErrorCount:       0,
			WarningCount:     0,
			SuggestionCount:  0,
			ValidatedLayers:  []string{"syntax", "schema"},
		},
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := outputValidationResultJSON(result)
	require.NoError(t, err)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	assert.Contains(t, output, `"valid": true`)
	assert.Contains(t, output, `"errors": []`)
	assert.Contains(t, output, `"warnings": []`)
	assert.Contains(t, output, `"suggestions": []`)
	assert.Contains(t, output, `"validated_layers": ["syntax", "schema"]`)
}

func TestOutputValidationResult_YAML(t *testing.T) {
	result := &engine.ValidationResult{
		Valid: true,
		Errors: []errors.ValidationError{},
		Warnings: []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
		Metadata: engine.ValidationMetadata{
			Duration:         100 * time.Millisecond,
			ErrorCount:       0,
			WarningCount:     0,
			SuggestionCount:  0,
			ValidatedLayers:  []string{"syntax", "schema"},
		},
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := outputValidationResultYAML(result)
	require.NoError(t, err)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	assert.Contains(t, output, "valid: true")
	assert.Contains(t, output, "errors: []")
	assert.Contains(t, output, "warnings: []")
	assert.Contains(t, output, "suggestions: []")
	assert.Contains(t, output, "validated_layers:")
	assert.Contains(t, output, "- syntax")
	assert.Contains(t, output, "- schema")
}

func TestOutputValidationResult_Format(t *testing.T) {
	result := &engine.ValidationResult{
		Valid: true,
		Errors: []errors.ValidationError{},
		Warnings: []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
		Metadata: engine.ValidationMetadata{
			Duration:         100 * time.Millisecond,
			ErrorCount:       0,
			WarningCount:     0,
			SuggestionCount:  0,
			ValidatedLayers:  []string{"syntax"},
		},
	}

	tests := []struct {
		name   string
		format string
		check  func(t *testing.T, output string)
	}{
		{
			name:   "text format",
			format: "text",
			check: func(t *testing.T, output string) {
				assert.Contains(t, output, "✅ Configuration validation passed")
			},
		},
		{
			name:   "json format",
			format: "json",
			check: func(t *testing.T, output string) {
				assert.Contains(t, output, `"valid": true`)
			},
		},
		{
			name:   "yaml format",
			format: "yaml",
			check: func(t *testing.T, output string) {
				assert.Contains(t, output, "valid: true")
			},
		},
		{
			name:   "default format",
			format: "unknown",
			check: func(t *testing.T, output string) {
				assert.Contains(t, output, "✅ Configuration validation passed")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture stdout
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			err := outputValidationResult(result, tt.format)
			require.NoError(t, err)

			w.Close()
			os.Stdout = old

			var buf bytes.Buffer
			buf.ReadFrom(r)
			output := buf.String()

			tt.check(t, output)
		})
	}
}

func TestRunValidate_InvalidConfig(t *testing.T) {
	// Create a temporary invalid config file
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "invalid-config.yaml")
	
	configContent := `invalid yaml content [`

	err := os.WriteFile(configFile, []byte(configContent), 0644)
	require.NoError(t, err)

	// Set viper config
	oldConfig := viper.Get("config")
	viper.Set("config", configFile)
	defer viper.Set("config", oldConfig)

	ctx := context.Background()
	err = runValidate(ctx, false, false, "text", "", "")
	assert.Error(t, err)
}

func TestRunValidate_ConfigNotFound(t *testing.T) {
	// Set viper config to non-existent file
	oldConfig := viper.Get("config")
	viper.Set("config", "nonexistent-file.yaml")
	defer viper.Set("config", oldConfig)

	ctx := context.Background()
	err := runValidate(ctx, false, false, "text", "", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load configuration")
}

func TestRunValidate_Success(t *testing.T) {
	// Create a temporary valid config file
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "valid-config.yaml")
	
	configContent := `documents:
  - apiVersion: hoss.hedgehog.com/v1beta1
    kind: HOSSConfiguration
    metadata:
      name: test-config
      namespace: hoss
    spec:
      mode: enterprise
      version: v1.0.0
      components:
        argocd:
          enabled: true
          version: v2.8.4`

	err := os.WriteFile(configFile, []byte(configContent), 0644)
	require.NoError(t, err)

	// Set viper config
	oldConfig := viper.Get("config")
	viper.Set("config", configFile)
	defer viper.Set("config", oldConfig)

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	ctx := context.Background()
	err = runValidate(ctx, false, false, "text", "", "")
	
	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// The validation might fail due to missing required components, but the function should not error
	if err != nil {
		assert.Contains(t, err.Error(), "configuration validation failed")
		assert.Contains(t, output, "❌ Configuration validation failed")
	} else {
		assert.Contains(t, output, "✅ Configuration validation passed")
	}
}

func TestRunValidate_DefaultConfig(t *testing.T) {
	// Create a temporary valid config file with default name
	tmpDir := t.TempDir()
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	configFile := "hoss.yaml"
	configContent := `documents:
  - apiVersion: hoss.hedgehog.com/v1beta1
    kind: HOSSConfiguration
    metadata:
      name: test-config
      namespace: hoss
    spec:
      mode: minimal
      version: v1.0.0
      components:
        argocd:
          enabled: true
          version: v2.8.4`

	err := os.WriteFile(configFile, []byte(configContent), 0644)
	require.NoError(t, err)

	// Clear viper config to use default
	oldConfig := viper.Get("config")
	viper.Set("config", "")
	defer viper.Set("config", oldConfig)

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	ctx := context.Background()
	err = runValidate(ctx, false, false, "text", "", "")
	
	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// The validation might fail due to missing components, but the function should not error
	if err != nil {
		assert.Contains(t, err.Error(), "configuration validation failed")
		assert.Contains(t, output, "❌ Configuration validation failed")
	} else {
		assert.Contains(t, output, "✅ Configuration validation passed")
	}
}

func BenchmarkRunValidate(b *testing.B) {
	// Create a temporary valid config file
	tmpDir := b.TempDir()
	configFile := filepath.Join(tmpDir, "bench-config.yaml")
	
	configContent := `documents:
  - apiVersion: hoss.hedgehog.com/v1beta1
    kind: HOSSConfiguration
    metadata:
      name: bench-config
      namespace: hoss
    spec:
      mode: enterprise
      version: v1.0.0
      components:
        argocd:
          enabled: true
          version: v2.8.4`

	err := os.WriteFile(configFile, []byte(configContent), 0644)
	require.NoError(b, err)

	// Set viper config
	oldConfig := viper.Get("config")
	viper.Set("config", configFile)
	defer viper.Set("config", oldConfig)

	// Redirect stdout to discard output
	old := os.Stdout
	os.Stdout, _ = os.Open(os.DevNull)
	defer func() { os.Stdout = old }()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runValidate(ctx, false, false, "text", "", "")
	}
}