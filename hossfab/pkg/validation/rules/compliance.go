package rules

import (
	"context"
	"fmt"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/registry"
	"github.com/sirupsen/logrus"
)

// ComplianceValidator validates compliance requirements
type ComplianceValidator struct {
	complianceRegistry *registry.ComplianceRegistry
	errorHandler       *errors.ErrorHandler
}

// NewComplianceValidator creates a new compliance validator
func NewComplianceValidator(complianceRegistry *registry.ComplianceRegistry) *ComplianceValidator {
	return &ComplianceValidator{
		complianceRegistry: complianceRegistry,
		errorHandler:       errors.NewErrorHandler(),
	}
}

// Validate validates compliance requirements
func (cv *ComplianceValidator) Validate(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
	}

	// Determine which compliance frameworks to validate
	frameworks := cv.determineComplianceFrameworks(opts)
	
	if len(frameworks) == 0 {
		// No specific frameworks requested, return early
		return result, nil
	}

	// Validate against each framework
	for _, framework := range frameworks {
		if err := cv.validateFramework(ctx, framework, config, result); err != nil {
			return nil, fmt.Errorf("failed to validate framework %s: %w", framework, err)
		}
	}

	logrus.WithFields(logrus.Fields{
		"valid":        result.Valid,
		"errors":       len(result.Errors),
		"warnings":     len(result.Warnings),
		"suggestions":  len(result.Suggestions),
		"frameworks":   frameworks,
	}).Debug("Compliance validation completed")

	return result, nil
}

// determineComplianceFrameworks determines which compliance frameworks to validate
func (cv *ComplianceValidator) determineComplianceFrameworks(opts *ValidationOptions) []string {
	if len(opts.ComplianceFrameworks) > 0 {
		return opts.ComplianceFrameworks
	}

	// Default frameworks for enterprise mode
	if opts.Enterprise {
		return []string{"soc2"}
	}

	return []string{}
}

// validateFramework validates against a specific compliance framework
func (cv *ComplianceValidator) validateFramework(ctx context.Context, frameworkID string, config *config.HOSSConfiguration, result *ValidationResult) error {
	// Get compliance validation result
	complianceResult, err := cv.complianceRegistry.ValidateCompliance(ctx, frameworkID, config)
	if err != nil {
		return fmt.Errorf("failed to validate compliance: %w", err)
	}

	// Convert compliance violations to validation errors
	for _, violation := range complianceResult.Violations {
		err := cv.errorHandler.CreateError(
			violation.RuleID,
			violation.Path,
			violation.Message,
		)
		err.Severity = violation.Severity
		result.Errors = append(result.Errors, err)
		result.Valid = false

		// Add suggestion if remediation is available
		if violation.Remediation != "" {
			suggestion := errors.ValidationSuggestion{
				Type:    "compliance_remediation",
				Message: violation.Remediation,
				Action:  "remediate",
				Priority: cv.getPriorityFromSeverity(violation.Severity),
			}
			result.Suggestions = append(result.Suggestions, suggestion)
		}
	}

	// Add framework summary as warning if not fully compliant
	if complianceResult.Status != "compliant" {
		warning := cv.errorHandler.CreateWarning(
			fmt.Sprintf("compliance.%s_status", frameworkID),
			"compliance",
			complianceResult.Summary,
		)
		result.Warnings = append(result.Warnings, warning)
	}

	return nil
}

// getPriorityFromSeverity converts severity to priority
func (cv *ComplianceValidator) getPriorityFromSeverity(severity string) int {
	switch severity {
	case "critical":
		return 1
	case "high":
		return 2
	case "medium":
		return 3
	case "low":
		return 4
	default:
		return 5
	}
}