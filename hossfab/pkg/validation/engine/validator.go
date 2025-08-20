package engine

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/registry"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/rules"
	"github.com/sirupsen/logrus"
)

// ValidationEngine is the main validation engine that orchestrates all validation
type ValidationEngine struct {
	schemaRegistry    *registry.SchemaRegistry
	componentRegistry *registry.ComponentRegistry
	complianceRegistry *registry.ComplianceRegistry
	ruleEngine        *rules.RuleEngine
	errorHandler      *errors.ErrorHandler
	metrics           *ValidationMetrics
	mu                sync.RWMutex
}


// ValidationLayer represents a validation layer
type ValidationLayer int

const (
	LayerSyntax ValidationLayer = iota
	LayerSchema
	LayerBusiness
	LayerComponent
	LayerDeployment
	LayerCompliance
	LayerSecurity
)

// String returns the string representation of a validation layer
func (l ValidationLayer) String() string {
	switch l {
	case LayerSyntax:
		return "syntax"
	case LayerSchema:
		return "schema"
	case LayerBusiness:
		return "business"
	case LayerComponent:
		return "component"
	case LayerDeployment:
		return "deployment"
	case LayerCompliance:
		return "compliance"
	case LayerSecurity:
		return "security"
	default:
		return "unknown"
	}
}

// ValidationMetrics tracks validation performance metrics
type ValidationMetrics struct {
	TotalValidations      int64         `json:"total_validations"`
	SuccessfulValidations int64         `json:"successful_validations"`
	FailedValidations     int64         `json:"failed_validations"`
	AverageLatency        time.Duration `json:"average_latency"`
	LayerMetrics          map[string]LayerMetrics `json:"layer_metrics"`
	mu                    sync.RWMutex
}

// LayerMetrics tracks metrics for individual validation layers
type LayerMetrics struct {
	ExecutionCount int64         `json:"execution_count"`
	ErrorCount     int64         `json:"error_count"`
	WarningCount   int64         `json:"warning_count"`
	AverageLatency time.Duration `json:"average_latency"`
}

// NewValidationEngine creates a new validation engine
func NewValidationEngine() (*ValidationEngine, error) {
	schemaRegistry, err := registry.NewSchemaRegistry()
	if err != nil {
		return nil, fmt.Errorf("failed to create schema registry: %w", err)
	}

	componentRegistry, err := registry.NewComponentRegistry()
	if err != nil {
		return nil, fmt.Errorf("failed to create component registry: %w", err)
	}

	complianceRegistry, err := registry.NewComplianceRegistry()
	if err != nil {
		return nil, fmt.Errorf("failed to create compliance registry: %w", err)
	}

	ruleEngine := rules.NewRuleEngine()
	errorHandler := errors.NewErrorHandler()

	return &ValidationEngine{
		schemaRegistry:     schemaRegistry,
		componentRegistry:  componentRegistry,
		complianceRegistry: complianceRegistry,
		ruleEngine:         ruleEngine,
		errorHandler:       errorHandler,
		metrics: &ValidationMetrics{
			LayerMetrics: make(map[string]LayerMetrics),
		},
	}, nil
}

// ValidateConfiguration validates a HOSS configuration using progressive validation
func (ve *ValidationEngine) ValidateConfiguration(ctx context.Context, config *config.HOSSConfiguration, opts *rules.ValidationOptions) (*rules.ValidationResult, error) {
	if config == nil {
		return nil, fmt.Errorf("configuration is nil")
	}

	if opts == nil {
		opts = &rules.ValidationOptions{
			MaxConcurrentValidations: 10,
			Timeout:                 30 * time.Second,
		}
	}

	ve.mu.Lock()
	ve.metrics.TotalValidations++
	ve.mu.Unlock()

	startTime := time.Now()
	result := &rules.ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
		Metadata: &rules.ValidationMetadata{
			StartTime:       startTime,
			TotalDocuments:  len(config.Documents),
			ValidatedLayers: []string{},
		},
	}

	// Set up timeout context
	ctxWithTimeout, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	// Define validation layers in order
	layers := []ValidationLayer{
		LayerSyntax,
		LayerSchema,
		LayerBusiness,
		LayerComponent,
		LayerDeployment,
	}

	// Add compliance and security layers if enterprise mode is enabled
	if opts.Enterprise {
		layers = append(layers, LayerCompliance, LayerSecurity)
	}

	// Execute progressive validation
	for _, layer := range layers {
		layerName := layer.String()
		
		// Skip disabled layers
		if ve.isLayerDisabled(layerName, opts) {
			continue
		}

		layerResult, err := ve.validateLayer(ctxWithTimeout, config, layer, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to validate layer %s: %w", layerName, err)
		}

		// Add layer to validated layers
		result.Metadata.ValidatedLayers = append(result.Metadata.ValidatedLayers, layerName)

		// Merge layer results
		result.Errors = append(result.Errors, layerResult.Errors...)
		result.Warnings = append(result.Warnings, layerResult.Warnings...)
		result.Suggestions = append(result.Suggestions, layerResult.Suggestions...)

		// Update layer metrics
		ve.updateLayerMetrics(layerName, layerResult)

		// Early exit on critical errors in strict mode
		if opts.Strict && len(layerResult.Errors) > 0 {
			for _, err := range layerResult.Errors {
				if err.Severity == "critical" || err.Severity == "error" {
					result.Valid = false
					break
				}
			}
			if !result.Valid {
				break
			}
		}
	}

	// Finalize result
	result.Metadata.EndTime = time.Now()
	result.Metadata.Duration = result.Metadata.EndTime.Sub(result.Metadata.StartTime)
	result.Metadata.ErrorCount = len(result.Errors)
	result.Metadata.WarningCount = len(result.Warnings)
	result.Metadata.SuggestionCount = len(result.Suggestions)

	// Determine overall validity
	if len(result.Errors) > 0 {
		result.Valid = false
	}

	// Update metrics
	ve.mu.Lock()
	if result.Valid {
		ve.metrics.SuccessfulValidations++
	} else {
		ve.metrics.FailedValidations++
	}
	ve.updateAverageLatency(result.Metadata.Duration)
	ve.mu.Unlock()

	// Generate suggestions based on errors
	if len(result.Errors) > 0 {
		suggestions := ve.errorHandler.GenerateSuggestions(result.Errors)
		result.Suggestions = append(result.Suggestions, suggestions...)
	}

	logrus.WithFields(logrus.Fields{
		"valid":        result.Valid,
		"errors":       len(result.Errors),
		"warnings":     len(result.Warnings),
		"suggestions":  len(result.Suggestions),
		"duration":     result.Metadata.Duration.String(),
		"layers":       result.Metadata.ValidatedLayers,
	}).Info("Configuration validation completed")

	return result, nil
}

// validateLayer validates a specific layer
func (ve *ValidationEngine) validateLayer(ctx context.Context, config *config.HOSSConfiguration, layer ValidationLayer, opts *rules.ValidationOptions) (*rules.ValidationResult, error) {
	layerStart := time.Now()
	result := &rules.ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
	}

	switch layer {
	case LayerSyntax:
		syntaxValidator := rules.NewSyntaxValidator()
		syntaxResult, err := syntaxValidator.Validate(ctx, config, opts)
		if err != nil {
			return nil, fmt.Errorf("syntax validation failed: %w", err)
		}
		result = syntaxResult

	case LayerSchema:
		schemaValidator := rules.NewSchemaValidator(ve.schemaRegistry)
		schemaResult, err := schemaValidator.Validate(ctx, config, opts)
		if err != nil {
			return nil, fmt.Errorf("schema validation failed: %w", err)
		}
		result = schemaResult

	case LayerBusiness:
		businessValidator := rules.NewBusinessValidator(ve.ruleEngine)
		businessResult, err := businessValidator.Validate(ctx, config, opts)
		if err != nil {
			return nil, fmt.Errorf("business validation failed: %w", err)
		}
		result = businessResult

	case LayerComponent:
		componentValidator := rules.NewComponentValidator(ve.componentRegistry)
		componentResult, err := componentValidator.Validate(ctx, config, opts)
		if err != nil {
			return nil, fmt.Errorf("component validation failed: %w", err)
		}
		result = componentResult

	case LayerDeployment:
		deploymentValidator := rules.NewDeploymentValidator()
		deploymentResult, err := deploymentValidator.Validate(ctx, config, opts)
		if err != nil {
			return nil, fmt.Errorf("deployment validation failed: %w", err)
		}
		result = deploymentResult

	case LayerCompliance:
		complianceValidator := rules.NewComplianceValidator(ve.complianceRegistry)
		complianceResult, err := complianceValidator.Validate(ctx, config, opts)
		if err != nil {
			return nil, fmt.Errorf("compliance validation failed: %w", err)
		}
		result = complianceResult

	case LayerSecurity:
		securityValidator := rules.NewSecurityValidator()
		securityResult, err := securityValidator.Validate(ctx, config, opts)
		if err != nil {
			return nil, fmt.Errorf("security validation failed: %w", err)
		}
		result = securityResult

	default:
		return nil, fmt.Errorf("unsupported validation layer: %s", layer.String())
	}

	layerDuration := time.Since(layerStart)
	logrus.WithFields(logrus.Fields{
		"layer":       layer.String(),
		"valid":       result.Valid,
		"errors":      len(result.Errors),
		"warnings":    len(result.Warnings),
		"duration":    layerDuration.String(),
	}).Debug("Layer validation completed")

	return result, nil
}

// isLayerDisabled checks if a layer is disabled in the options
func (ve *ValidationEngine) isLayerDisabled(layerName string, opts *rules.ValidationOptions) bool {
	// Check if layer is explicitly disabled
	for _, disabled := range opts.DisabledLayers {
		if disabled == layerName {
			return true
		}
	}

	// Check if only specific layers are enabled
	if len(opts.EnabledLayers) > 0 {
		for _, enabled := range opts.EnabledLayers {
			if enabled == layerName {
				return false
			}
		}
		return true
	}

	return false
}

// updateLayerMetrics updates metrics for a specific layer
func (ve *ValidationEngine) updateLayerMetrics(layerName string, result *rules.ValidationResult) {
	ve.mu.Lock()
	defer ve.mu.Unlock()

	metrics, exists := ve.metrics.LayerMetrics[layerName]
	if !exists {
		metrics = LayerMetrics{}
	}

	metrics.ExecutionCount++
	metrics.ErrorCount += int64(len(result.Errors))
	metrics.WarningCount += int64(len(result.Warnings))

	ve.metrics.LayerMetrics[layerName] = metrics
}

// updateAverageLatency updates the average latency metric
func (ve *ValidationEngine) updateAverageLatency(duration time.Duration) {
	if ve.metrics.TotalValidations == 0 {
		ve.metrics.AverageLatency = duration
		return
	}

	// Calculate moving average
	totalLatency := ve.metrics.AverageLatency * time.Duration(ve.metrics.TotalValidations-1)
	ve.metrics.AverageLatency = (totalLatency + duration) / time.Duration(ve.metrics.TotalValidations)
}

// GetMetrics returns the current validation metrics
func (ve *ValidationEngine) GetMetrics() *ValidationMetrics {
	ve.mu.RLock()
	defer ve.mu.RUnlock()

	// Create a copy to avoid race conditions
	metrics := &ValidationMetrics{
		TotalValidations:      ve.metrics.TotalValidations,
		SuccessfulValidations: ve.metrics.SuccessfulValidations,
		FailedValidations:     ve.metrics.FailedValidations,
		AverageLatency:        ve.metrics.AverageLatency,
		LayerMetrics:          make(map[string]LayerMetrics),
	}

	for k, v := range ve.metrics.LayerMetrics {
		metrics.LayerMetrics[k] = v
	}

	return metrics
}

// Reset resets the validation metrics
func (ve *ValidationEngine) Reset() {
	ve.mu.Lock()
	defer ve.mu.Unlock()

	ve.metrics.TotalValidations = 0
	ve.metrics.SuccessfulValidations = 0
	ve.metrics.FailedValidations = 0
	ve.metrics.AverageLatency = 0
	ve.metrics.LayerMetrics = make(map[string]LayerMetrics)
}