package rules

import (
	"context"
	stderrors "errors"
	"time"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
)

// ValidationResult represents the result of a validation operation
type ValidationResult struct {
	Valid       bool                          `json:"valid"`
	Errors      []errors.ValidationError      `json:"errors,omitempty"`
	Warnings    []errors.ValidationWarning    `json:"warnings,omitempty"`
	Suggestions []errors.ValidationSuggestion `json:"suggestions,omitempty"`
	Metadata    *ValidationMetadata           `json:"metadata,omitempty"`
}

// ValidationMetadata contains metadata about the validation process
type ValidationMetadata struct {
	StartTime       time.Time     `json:"start_time"`
	EndTime         time.Time     `json:"end_time"`
	Duration        time.Duration `json:"duration"`
	ValidatedLayers []string      `json:"validated_layers"`
	TotalDocuments  int           `json:"total_documents"`
	ErrorCount      int           `json:"error_count"`
	WarningCount    int           `json:"warning_count"`
	SuggestionCount int           `json:"suggestion_count"`
}

// ValidationOptions contains options for validation
type ValidationOptions struct {
	Strict                   bool          `json:"strict"`
	Enterprise               bool          `json:"enterprise"`
	Platform                 string        `json:"platform,omitempty"`
	CustomSchemaPath         string        `json:"custom_schema_path,omitempty"`
	EnabledLayers            []string      `json:"enabled_layers,omitempty"`
	DisabledLayers           []string      `json:"disabled_layers,omitempty"`
	ComplianceFrameworks     []string      `json:"compliance_frameworks,omitempty"`
	MaxConcurrentValidations int           `json:"max_concurrent_validations"`
	Timeout                  time.Duration `json:"timeout"`
}

// Validator interface for all validation rules
type Validator interface {
	Validate(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) (*ValidationResult, error)
}

// RuleEngine manages validation rules
type RuleEngine struct {
	rules map[string]ValidationRule
}

// ValidationRule represents a single validation rule
type ValidationRule struct {
	ID          string                                                                                         `json:"id"`
	Name        string                                                                                         `json:"name"`
	Description string                                                                                         `json:"description"`
	Severity    string                                                                                         `json:"severity"`
	Category    string                                                                                         `json:"category"`
	Validator   func(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) error `json:"-"`
}

// NewRuleEngine creates a new rule engine
func NewRuleEngine() *RuleEngine {
	return &RuleEngine{
		rules: make(map[string]ValidationRule),
	}
}

// RegisterRule registers a new validation rule
func (re *RuleEngine) RegisterRule(rule ValidationRule) {
	re.rules[rule.ID] = rule
}

// GetRule retrieves a validation rule by ID
func (re *RuleEngine) GetRule(id string) (ValidationRule, bool) {
	rule, exists := re.rules[id]
	return rule, exists
}

// ListRules returns all registered rules
func (re *RuleEngine) ListRules() []ValidationRule {
	rules := make([]ValidationRule, 0, len(re.rules))
	for _, rule := range re.rules {
		rules = append(rules, rule)
	}
	return rules
}

// ExecuteRule executes a specific validation rule
func (re *RuleEngine) ExecuteRule(ctx context.Context, ruleID string, config *config.HOSSConfiguration, opts *ValidationOptions) error {
	rule, exists := re.rules[ruleID]
	if !exists {
		return stderrors.New("rule not found: " + ruleID)
	}

	return rule.Validator(ctx, config, opts)
}

// ExecuteRules executes all rules in a category
func (re *RuleEngine) ExecuteRules(ctx context.Context, category string, config *config.HOSSConfiguration, opts *ValidationOptions) []error {
	var errors []error
	
	for _, rule := range re.rules {
		if rule.Category == category {
			if err := rule.Validator(ctx, config, opts); err != nil {
				errors = append(errors, err)
			}
		}
	}
	
	return errors
}