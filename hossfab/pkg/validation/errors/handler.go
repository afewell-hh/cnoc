package errors

import (
	"fmt"
	"strings"
	"time"
)

// ErrorHandler provides user-friendly error handling and suggestions
type ErrorHandler struct {
	messageTemplates   map[string]*MessageTemplate
	suggestionEngine   *SuggestionEngine
	documentationLinks map[string]string
	localizer          *Localizer
}

// ValidationError represents a validation error
type ValidationError struct {
	ID            string    `json:"id"`
	Type          string    `json:"type"`
	Severity      string    `json:"severity"`
	Message       string    `json:"message"`
	Path          string    `json:"path"`
	Line          int       `json:"line,omitempty"`
	Column        int       `json:"column,omitempty"`
	Suggestion    string    `json:"suggestion,omitempty"`
	Documentation string    `json:"documentation,omitempty"`
	Context       string    `json:"context,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
}

// ValidationWarning represents a validation warning
type ValidationWarning struct {
	ID            string    `json:"id"`
	Type          string    `json:"type"`
	Message       string    `json:"message"`
	Path          string    `json:"path"`
	Line          int       `json:"line,omitempty"`
	Column        int       `json:"column,omitempty"`
	Suggestion    string    `json:"suggestion,omitempty"`
	Documentation string    `json:"documentation,omitempty"`
	Context       string    `json:"context,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
}

// ValidationSuggestion represents a validation suggestion
type ValidationSuggestion struct {
	ID            string    `json:"id"`
	Type          string    `json:"type"`
	Message       string    `json:"message"`
	Action        string    `json:"action"`
	Command       string    `json:"command,omitempty"`
	Documentation string    `json:"documentation,omitempty"`
	Priority      int       `json:"priority"`
	Timestamp     time.Time `json:"timestamp"`
}

// MessageTemplate represents a message template
type MessageTemplate struct {
	ID            string `json:"id"`
	Template      string `json:"template"`
	Severity      string `json:"severity"`
	Category      string `json:"category"`
	Suggestion    string `json:"suggestion"`
	Documentation string `json:"documentation"`
	Context       string `json:"context"`
}

// SuggestionEngine generates automated suggestions
type SuggestionEngine struct {
	rules map[string]SuggestionRule
}

// SuggestionRule represents a suggestion rule
type SuggestionRule struct {
	Pattern     string                 `json:"pattern"`
	Suggestion  string                 `json:"suggestion"`
	Command     string                 `json:"command,omitempty"`
	Priority    int                    `json:"priority"`
	Conditions  map[string]interface{} `json:"conditions,omitempty"`
}

// Localizer provides localization support
type Localizer struct {
	language string
	messages map[string]map[string]string
}

// NewErrorHandler creates a new error handler
func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{
		messageTemplates:   loadMessageTemplates(),
		suggestionEngine:   NewSuggestionEngine(),
		documentationLinks: loadDocumentationLinks(),
		localizer:          NewLocalizer("en"),
	}
}

// NewSuggestionEngine creates a new suggestion engine
func NewSuggestionEngine() *SuggestionEngine {
	return &SuggestionEngine{
		rules: loadSuggestionRules(),
	}
}

// NewLocalizer creates a new localizer
func NewLocalizer(language string) *Localizer {
	return &Localizer{
		language: language,
		messages: loadLocalizedMessages(),
	}
}

// CreateError creates a new validation error
func (eh *ErrorHandler) CreateError(errorType, path, message string, args ...interface{}) ValidationError {
	template := eh.getMessageTemplate(errorType)
	if template == nil {
		template = &MessageTemplate{
			ID:       errorType,
			Template: message,
			Severity: "error",
			Category: "general",
		}
	}

	formattedMessage := fmt.Sprintf(template.Template, args...)
	localizedMessage := eh.localizer.Localize(formattedMessage)

	return ValidationError{
		ID:            generateErrorID(errorType, path),
		Type:          errorType,
		Severity:      template.Severity,
		Message:       localizedMessage,
		Path:          path,
		Suggestion:    template.Suggestion,
		Documentation: template.Documentation,
		Context:       template.Context,
		Timestamp:     time.Now(),
	}
}

// CreateWarning creates a new validation warning
func (eh *ErrorHandler) CreateWarning(warningType, path, message string, args ...interface{}) ValidationWarning {
	template := eh.getMessageTemplate(warningType)
	if template == nil {
		template = &MessageTemplate{
			ID:       warningType,
			Template: message,
			Severity: "warning",
			Category: "general",
		}
	}

	formattedMessage := fmt.Sprintf(template.Template, args...)
	localizedMessage := eh.localizer.Localize(formattedMessage)

	return ValidationWarning{
		ID:            generateErrorID(warningType, path),
		Type:          warningType,
		Message:       localizedMessage,
		Path:          path,
		Suggestion:    template.Suggestion,
		Documentation: template.Documentation,
		Context:       template.Context,
		Timestamp:     time.Now(),
	}
}

// GenerateSuggestions generates suggestions based on errors
func (eh *ErrorHandler) GenerateSuggestions(errors []ValidationError) []ValidationSuggestion {
	suggestions := []ValidationSuggestion{}
	
	for _, err := range errors {
		suggestion := eh.suggestionEngine.GenerateSuggestion(err)
		if suggestion != nil {
			suggestions = append(suggestions, *suggestion)
		}
	}

	return suggestions
}

// GenerateSuggestion generates a suggestion for an error
func (se *SuggestionEngine) GenerateSuggestion(err ValidationError) *ValidationSuggestion {
	// Try to find matching rules
	for _, rule := range se.rules {
		if se.matchesRule(err, rule) {
			return &ValidationSuggestion{
				ID:            generateSuggestionID(err.Type, err.Path),
				Type:          "automated",
				Message:       rule.Suggestion,
				Action:        "fix",
				Command:       rule.Command,
				Documentation: err.Documentation,
				Priority:      rule.Priority,
				Timestamp:     time.Now(),
			}
		}
	}

	// Generate generic suggestion
	return &ValidationSuggestion{
		ID:        generateSuggestionID(err.Type, err.Path),
		Type:      "generic",
		Message:   fmt.Sprintf("Review and fix the %s error at %s", err.Type, err.Path),
		Action:    "review",
		Priority:  5,
		Timestamp: time.Now(),
	}
}

// matchesRule checks if an error matches a suggestion rule
func (se *SuggestionEngine) matchesRule(err ValidationError, rule SuggestionRule) bool {
	// Simple pattern matching - can be enhanced with regex
	return strings.Contains(err.Type, rule.Pattern) || strings.Contains(err.Message, rule.Pattern)
}

// getMessageTemplate gets a message template by type
func (eh *ErrorHandler) getMessageTemplate(errorType string) *MessageTemplate {
	return eh.messageTemplates[errorType]
}

// Localize localizes a message
func (l *Localizer) Localize(message string) string {
	if translations, exists := l.messages[l.language]; exists {
		if translation, exists := translations[message]; exists {
			return translation
		}
	}
	return message
}

// generateErrorID generates a unique error ID
func generateErrorID(errorType, path string) string {
	return fmt.Sprintf("%s_%s_%d", errorType, strings.ReplaceAll(path, ".", "_"), time.Now().Unix())
}

// generateSuggestionID generates a unique suggestion ID
func generateSuggestionID(errorType, path string) string {
	return fmt.Sprintf("suggestion_%s_%s_%d", errorType, strings.ReplaceAll(path, ".", "_"), time.Now().Unix())
}

// loadMessageTemplates loads predefined message templates
func loadMessageTemplates() map[string]*MessageTemplate {
	return map[string]*MessageTemplate{
		"schema.required_field_missing": {
			ID:            "schema.required_field_missing",
			Template:      "Required field '%s' is missing in %s",
			Severity:      "error",
			Category:      "schema",
			Suggestion:    "Add the required field to your configuration",
			Documentation: "https://docs.hoss.hedgehog.com/configuration/schema",
			Context:       "Schema validation ensures all required fields are present",
		},
		"schema.invalid_type": {
			ID:            "schema.invalid_type",
			Template:      "Invalid type for field '%s': expected %s, got %s",
			Severity:      "error",
			Category:      "schema",
			Suggestion:    "Check the field type and update your configuration",
			Documentation: "https://docs.hoss.hedgehog.com/configuration/types",
			Context:       "Field types must match the schema requirements",
		},
		"syntax.yaml_parse_error": {
			ID:            "syntax.yaml_parse_error",
			Template:      "YAML parsing error at line %d: %s",
			Severity:      "error",
			Category:      "syntax",
			Suggestion:    "Check YAML syntax and formatting",
			Documentation: "https://docs.hoss.hedgehog.com/configuration/yaml",
			Context:       "Valid YAML syntax is required for configuration files",
		},
		"component.dependency_missing": {
			ID:            "component.dependency_missing",
			Template:      "Component '%s' requires dependency '%s' which is not enabled",
			Severity:      "error",
			Category:      "component",
			Suggestion:    "Enable the required dependency or disable the component",
			Documentation: "https://docs.hoss.hedgehog.com/components/dependencies",
			Context:       "Components must have all required dependencies enabled",
		},
		"component.version_conflict": {
			ID:            "component.version_conflict",
			Template:      "Version conflict: component '%s' version %s is incompatible with %s version %s",
			Severity:      "error",
			Category:      "component",
			Suggestion:    "Update component versions to compatible versions",
			Documentation: "https://docs.hoss.hedgehog.com/components/compatibility",
			Context:       "Component versions must be compatible with each other",
		},
		"enterprise.security_requirement": {
			ID:            "enterprise.security_requirement",
			Template:      "Security requirement not met: %s",
			Severity:      "error",
			Category:      "enterprise",
			Suggestion:    "Review and update security configuration",
			Documentation: "https://docs.hoss.hedgehog.com/enterprise/security",
			Context:       "Enterprise deployments require specific security configurations",
		},
		"compliance.soc2_violation": {
			ID:            "compliance.soc2_violation",
			Template:      "SOC2 compliance violation: %s",
			Severity:      "error",
			Category:      "compliance",
			Suggestion:    "Review SOC2 requirements and update configuration",
			Documentation: "https://docs.hoss.hedgehog.com/compliance/soc2",
			Context:       "SOC2 compliance requires specific security controls",
		},
		"deployment.platform_incompatible": {
			ID:            "deployment.platform_incompatible",
			Template:      "Configuration is incompatible with platform %s: %s",
			Severity:      "error",
			Category:      "deployment",
			Suggestion:    "Review platform-specific requirements",
			Documentation: "https://docs.hoss.hedgehog.com/deployment/platforms",
			Context:       "Configurations must be compatible with the target platform",
		},
	}
}

// loadSuggestionRules loads predefined suggestion rules
func loadSuggestionRules() map[string]SuggestionRule {
	return map[string]SuggestionRule{
		"missing_required_field": {
			Pattern:    "required_field_missing",
			Suggestion: "Add the missing required field to your configuration",
			Command:    "hossfab config add-field",
			Priority:   1,
		},
		"invalid_type": {
			Pattern:    "invalid_type",
			Suggestion: "Check the field type and update your configuration",
			Command:    "hossfab config validate-types",
			Priority:   2,
		},
		"yaml_syntax": {
			Pattern:    "yaml_parse_error",
			Suggestion: "Check YAML syntax and formatting",
			Command:    "hossfab config validate-yaml",
			Priority:   1,
		},
		"dependency_missing": {
			Pattern:    "dependency_missing",
			Suggestion: "Enable the required dependency or disable the component",
			Command:    "hossfab components enable",
			Priority:   3,
		},
		"version_conflict": {
			Pattern:    "version_conflict",
			Suggestion: "Update component versions to compatible versions",
			Command:    "hossfab components update",
			Priority:   2,
		},
		"security_requirement": {
			Pattern:    "security_requirement",
			Suggestion: "Review and update security configuration",
			Command:    "hossfab enterprise security-check",
			Priority:   1,
		},
		"compliance_violation": {
			Pattern:    "compliance",
			Suggestion: "Review compliance requirements and update configuration",
			Command:    "hossfab enterprise compliance-check",
			Priority:   1,
		},
		"platform_incompatible": {
			Pattern:    "platform_incompatible",
			Suggestion: "Review platform-specific requirements",
			Command:    "hossfab build platform-check",
			Priority:   2,
		},
	}
}

// loadDocumentationLinks loads documentation links
func loadDocumentationLinks() map[string]string {
	return map[string]string{
		"schema":     "https://docs.hoss.hedgehog.com/configuration/schema",
		"syntax":     "https://docs.hoss.hedgehog.com/configuration/yaml",
		"component":  "https://docs.hoss.hedgehog.com/components",
		"enterprise": "https://docs.hoss.hedgehog.com/enterprise",
		"compliance": "https://docs.hoss.hedgehog.com/compliance",
		"deployment": "https://docs.hoss.hedgehog.com/deployment",
		"security":   "https://docs.hoss.hedgehog.com/security",
	}
}

// loadLocalizedMessages loads localized messages
func loadLocalizedMessages() map[string]map[string]string {
	return map[string]map[string]string{
		"en": {
			// English messages (default)
		},
		"es": {
			// Spanish messages
		},
		"fr": {
			// French messages
		},
	}
}