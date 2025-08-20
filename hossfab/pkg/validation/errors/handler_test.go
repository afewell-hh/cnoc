package errors

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestErrorHandler_CreateError(t *testing.T) {
	handler := NewErrorHandler()

	tests := []struct {
		name         string
		errorType    string
		path         string
		message      string
		args         []interface{}
		expectedType string
		expectedPath string
	}{
		{
			name:         "schema error",
			errorType:    "schema.required_field_missing",
			path:         "documents[0].spec.mode",
			message:      "Required field '%s' is missing",
			args:         []interface{}{"mode"},
			expectedType: "schema.required_field_missing",
			expectedPath: "documents[0].spec.mode",
		},
		{
			name:         "unknown error type",
			errorType:    "unknown.error",
			path:         "test.path",
			message:      "Unknown error",
			args:         []interface{}{},
			expectedType: "unknown.error",
			expectedPath: "test.path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.CreateError(tt.errorType, tt.path, tt.message, tt.args...)

			assert.Equal(t, tt.expectedType, err.Type)
			assert.Equal(t, tt.expectedPath, err.Path)
			assert.NotEmpty(t, err.ID)
			assert.NotEmpty(t, err.Message)
			assert.NotZero(t, err.Timestamp)
		})
	}
}

func TestErrorHandler_CreateWarning(t *testing.T) {
	handler := NewErrorHandler()

	warning := handler.CreateWarning("test.warning", "test.path", "Test warning message")

	assert.Equal(t, "test.warning", warning.Type)
	assert.Equal(t, "test.path", warning.Path)
	assert.Equal(t, "Test warning message", warning.Message)
	assert.NotEmpty(t, warning.ID)
	assert.NotZero(t, warning.Timestamp)
}

func TestErrorHandler_GenerateSuggestions(t *testing.T) {
	handler := NewErrorHandler()

	errors := []ValidationError{
		{
			Type:    "schema.required_field_missing",
			Path:    "documents[0].spec.mode",
			Message: "Required field 'mode' is missing",
		},
		{
			Type:    "component.dependency_missing",
			Path:    "components.grafana",
			Message: "Required dependency 'prometheus' is missing",
		},
		{
			Type:    "unknown.error",
			Path:    "test.path",
			Message: "Unknown error",
		},
	}

	suggestions := handler.GenerateSuggestions(errors)

	assert.Len(t, suggestions, 3)
	
	// Check that suggestions are generated for each error
	for _, suggestion := range suggestions {
		assert.NotEmpty(t, suggestion.Message)
		assert.NotEmpty(t, suggestion.Type)
		assert.NotZero(t, suggestion.Priority)
		assert.NotZero(t, suggestion.Timestamp)
	}
}

func TestSuggestionEngine_GenerateSuggestion(t *testing.T) {
	engine := NewSuggestionEngine()

	tests := []struct {
		name     string
		error    ValidationError
		expected string
	}{
		{
			name: "missing required field",
			error: ValidationError{
				Type:    "schema.required_field_missing",
				Path:    "documents[0].spec.mode",
				Message: "Required field 'mode' is missing",
			},
			expected: "Add the missing required field to your configuration",
		},
		{
			name: "invalid type",
			error: ValidationError{
				Type:    "schema.invalid_type",
				Path:    "documents[0].spec.version",
				Message: "Invalid type for field 'version'",
			},
			expected: "Check the field type and update your configuration",
		},
		{
			name: "unknown error",
			error: ValidationError{
				Type:    "unknown.error",
				Path:    "test.path",
				Message: "Unknown error",
			},
			expected: "Review and fix the unknown.error error at test.path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			suggestion := engine.GenerateSuggestion(tt.error)
			require.NotNil(t, suggestion)
			assert.Contains(t, suggestion.Message, tt.expected)
		})
	}
}

func TestSuggestionEngine_matchesRule(t *testing.T) {
	engine := NewSuggestionEngine()

	rule := SuggestionRule{
		Pattern:    "required_field_missing",
		Suggestion: "Add the missing required field",
	}

	tests := []struct {
		name     string
		error    ValidationError
		expected bool
	}{
		{
			name: "matching type",
			error: ValidationError{
				Type:    "schema.required_field_missing",
				Message: "Required field is missing",
			},
			expected: true,
		},
		{
			name: "matching message",
			error: ValidationError{
				Type:    "schema.error",
				Message: "required_field_missing in configuration",
			},
			expected: true,
		},
		{
			name: "no match",
			error: ValidationError{
				Type:    "schema.invalid_type",
				Message: "Invalid type in configuration",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.matchesRule(tt.error, rule)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestLocalizer_Localize(t *testing.T) {
	localizer := NewLocalizer("en")

	// Test default behavior (returns original message)
	message := "Test message"
	result := localizer.Localize(message)
	assert.Equal(t, message, result)
}

func TestGenerateErrorID(t *testing.T) {
	errorType := "schema.required_field_missing"
	path := "documents[0].spec.mode"

	id := generateErrorID(errorType, path)

	assert.NotEmpty(t, id)
	assert.Contains(t, id, errorType)
	assert.Contains(t, id, "documents_0__spec_mode")
}

func TestGenerateSuggestionID(t *testing.T) {
	errorType := "schema.required_field_missing"
	path := "documents[0].spec.mode"

	id := generateSuggestionID(errorType, path)

	assert.NotEmpty(t, id)
	assert.Contains(t, id, "suggestion")
	assert.Contains(t, id, errorType)
	assert.Contains(t, id, "documents_0__spec_mode")
}

func TestLoadMessageTemplates(t *testing.T) {
	templates := loadMessageTemplates()

	assert.NotEmpty(t, templates)

	// Check that expected templates exist
	expectedTemplates := []string{
		"schema.required_field_missing",
		"schema.invalid_type",
		"syntax.yaml_parse_error",
		"component.dependency_missing",
		"component.version_conflict",
		"enterprise.security_requirement",
		"compliance.soc2_violation",
		"deployment.platform_incompatible",
	}

	for _, expected := range expectedTemplates {
		template, exists := templates[expected]
		assert.True(t, exists, "Template %s should exist", expected)
		assert.NotEmpty(t, template.Template)
		assert.NotEmpty(t, template.Severity)
		assert.NotEmpty(t, template.Category)
	}
}

func TestLoadSuggestionRules(t *testing.T) {
	rules := loadSuggestionRules()

	assert.NotEmpty(t, rules)

	// Check that expected rules exist
	expectedRules := []string{
		"missing_required_field",
		"invalid_type",
		"yaml_syntax",
		"dependency_missing",
		"version_conflict",
		"security_requirement",
		"compliance_violation",
		"platform_incompatible",
	}

	for _, expected := range expectedRules {
		rule, exists := rules[expected]
		assert.True(t, exists, "Rule %s should exist", expected)
		assert.NotEmpty(t, rule.Pattern)
		assert.NotEmpty(t, rule.Suggestion)
		assert.NotZero(t, rule.Priority)
	}
}

func TestLoadDocumentationLinks(t *testing.T) {
	links := loadDocumentationLinks()

	assert.NotEmpty(t, links)

	// Check that expected links exist
	expectedLinks := []string{
		"schema",
		"syntax",
		"component",
		"enterprise",
		"compliance",
		"deployment",
		"security",
	}

	for _, expected := range expectedLinks {
		link, exists := links[expected]
		assert.True(t, exists, "Link %s should exist", expected)
		assert.NotEmpty(t, link)
		assert.True(t, strings.HasPrefix(link, "https://"), "Link should be HTTPS")
	}
}

func TestLoadLocalizedMessages(t *testing.T) {
	messages := loadLocalizedMessages()

	assert.NotEmpty(t, messages)

	// Check that expected languages exist
	expectedLanguages := []string{"en", "es", "fr"}

	for _, lang := range expectedLanguages {
		_, exists := messages[lang]
		assert.True(t, exists, "Language %s should exist", lang)
	}
}

func TestErrorHandler_getMessageTemplate(t *testing.T) {
	handler := NewErrorHandler()

	tests := []struct {
		name      string
		errorType string
		expected  bool
	}{
		{
			name:      "existing template",
			errorType: "schema.required_field_missing",
			expected:  true,
		},
		{
			name:      "non-existing template",
			errorType: "unknown.error",
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template := handler.getMessageTemplate(tt.errorType)
			if tt.expected {
				assert.NotNil(t, template)
				assert.Equal(t, tt.errorType, template.ID)
			} else {
				assert.Nil(t, template)
			}
		})
	}
}

func TestValidationError_Fields(t *testing.T) {
	now := time.Now()
	
	err := ValidationError{
		ID:            "test-id",
		Type:          "test.error",
		Severity:      "error",
		Message:       "Test error message",
		Path:          "test.path",
		Line:          10,
		Column:        20,
		Suggestion:    "Fix the error",
		Documentation: "https://docs.example.com",
		Context:       "Test context",
		Timestamp:     now,
	}

	assert.Equal(t, "test-id", err.ID)
	assert.Equal(t, "test.error", err.Type)
	assert.Equal(t, "error", err.Severity)
	assert.Equal(t, "Test error message", err.Message)
	assert.Equal(t, "test.path", err.Path)
	assert.Equal(t, 10, err.Line)
	assert.Equal(t, 20, err.Column)
	assert.Equal(t, "Fix the error", err.Suggestion)
	assert.Equal(t, "https://docs.example.com", err.Documentation)
	assert.Equal(t, "Test context", err.Context)
	assert.Equal(t, now, err.Timestamp)
}

func TestValidationWarning_Fields(t *testing.T) {
	now := time.Now()
	
	warning := ValidationWarning{
		ID:            "test-id",
		Type:          "test.warning",
		Message:       "Test warning message",
		Path:          "test.path",
		Line:          10,
		Column:        20,
		Suggestion:    "Fix the warning",
		Documentation: "https://docs.example.com",
		Context:       "Test context",
		Timestamp:     now,
	}

	assert.Equal(t, "test-id", warning.ID)
	assert.Equal(t, "test.warning", warning.Type)
	assert.Equal(t, "Test warning message", warning.Message)
	assert.Equal(t, "test.path", warning.Path)
	assert.Equal(t, 10, warning.Line)
	assert.Equal(t, 20, warning.Column)
	assert.Equal(t, "Fix the warning", warning.Suggestion)
	assert.Equal(t, "https://docs.example.com", warning.Documentation)
	assert.Equal(t, "Test context", warning.Context)
	assert.Equal(t, now, warning.Timestamp)
}

func TestValidationSuggestion_Fields(t *testing.T) {
	now := time.Now()
	
	suggestion := ValidationSuggestion{
		ID:            "test-id",
		Type:          "test.suggestion",
		Message:       "Test suggestion message",
		Action:        "fix",
		Command:       "hossfab fix",
		Documentation: "https://docs.example.com",
		Priority:      1,
		Timestamp:     now,
	}

	assert.Equal(t, "test-id", suggestion.ID)
	assert.Equal(t, "test.suggestion", suggestion.Type)
	assert.Equal(t, "Test suggestion message", suggestion.Message)
	assert.Equal(t, "fix", suggestion.Action)
	assert.Equal(t, "hossfab fix", suggestion.Command)
	assert.Equal(t, "https://docs.example.com", suggestion.Documentation)
	assert.Equal(t, 1, suggestion.Priority)
	assert.Equal(t, now, suggestion.Timestamp)
}

func BenchmarkErrorHandler_CreateError(b *testing.B) {
	handler := NewErrorHandler()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		handler.CreateError("schema.required_field_missing", "test.path", "Test message", "field")
	}
}

func BenchmarkErrorHandler_GenerateSuggestions(b *testing.B) {
	handler := NewErrorHandler()
	
	errors := []ValidationError{
		{
			Type:    "schema.required_field_missing",
			Path:    "test.path",
			Message: "Test message",
		},
		{
			Type:    "component.dependency_missing",
			Path:    "test.path",
			Message: "Test message",
		},
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		handler.GenerateSuggestions(errors)
	}
}