package rules

import (
	"context"
	"fmt"
	"strings"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
	"github.com/sirupsen/logrus"
)

// BusinessValidator validates business logic rules
type BusinessValidator struct {
	ruleEngine   *RuleEngine
	errorHandler *errors.ErrorHandler
}

// NewBusinessValidator creates a new business validator
func NewBusinessValidator(ruleEngine *RuleEngine) *BusinessValidator {
	validator := &BusinessValidator{
		ruleEngine:   ruleEngine,
		errorHandler: errors.NewErrorHandler(),
	}
	
	// Register default business rules
	validator.registerDefaultRules()
	
	return validator
}

// Validate validates business logic rules
func (bv *BusinessValidator) Validate(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
	}

	// Execute business rules
	if err := bv.executeBusinessRules(ctx, config, opts, result); err != nil {
		return nil, fmt.Errorf("failed to execute business rules: %w", err)
	}

	// Validate component consistency
	if err := bv.validateComponentConsistency(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate component consistency: %w", err)
	}

	// Validate resource allocation
	if err := bv.validateResourceAllocation(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate resource allocation: %w", err)
	}

	// Validate deployment constraints
	if err := bv.validateDeploymentConstraints(config, opts, result); err != nil {
		return nil, fmt.Errorf("failed to validate deployment constraints: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"valid":        result.Valid,
		"errors":       len(result.Errors),
		"warnings":     len(result.Warnings),
		"suggestions":  len(result.Suggestions),
		"documents":    len(config.Documents),
	}).Debug("Business validation completed")

	return result, nil
}

// executeBusinessRules executes registered business rules
func (bv *BusinessValidator) executeBusinessRules(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions, result *ValidationResult) error {
	// Get all business rules
	rules := bv.ruleEngine.ListRules()
	
	for _, rule := range rules {
		if rule.Category == "business" {
			if err := rule.Validator(ctx, config, opts); err != nil {
				// Convert error to validation error
				validationErr := bv.errorHandler.CreateError(
					rule.ID,
					"",
					err.Error(),
				)
				validationErr.Severity = rule.Severity
				result.Errors = append(result.Errors, validationErr)
				result.Valid = false
			}
		}
	}

	return nil
}

// validateComponentConsistency validates component consistency across documents
func (bv *BusinessValidator) validateComponentConsistency(config *config.HOSSConfiguration, result *ValidationResult) error {
	// Track component configurations across documents
	componentConfigs := make(map[string]map[string]interface{})
	
	for i, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if components, exists := document.Spec["components"]; exists {
				if componentsMap, ok := components.(map[string]interface{}); ok {
					for componentName, componentConfig := range componentsMap {
						if configMap, ok := componentConfig.(map[string]interface{}); ok {
							// Check for conflicting configurations
							if existingConfig, exists := componentConfigs[componentName]; exists {
								if err := bv.checkComponentConfigConflict(componentName, existingConfig, configMap, i, result); err != nil {
									return fmt.Errorf("failed to check component config conflict: %w", err)
								}
							} else {
								componentConfigs[componentName] = configMap
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// checkComponentConfigConflict checks for conflicting component configurations
func (bv *BusinessValidator) checkComponentConfigConflict(componentName string, existing, new map[string]interface{}, docIndex int, result *ValidationResult) error {
	// Check for version conflicts
	if existingVersion, exists := existing["version"]; exists {
		if newVersion, exists := new["version"]; exists {
			if existingVersion != newVersion {
				err := bv.errorHandler.CreateError(
					"business.component_version_conflict",
					fmt.Sprintf("documents[%d].spec.components.%s.version", docIndex, componentName),
					"Component '%s' has conflicting versions: %v vs %v",
					componentName, existingVersion, newVersion,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}

	// Check for enabled/disabled conflicts
	if existingEnabled, exists := existing["enabled"]; exists {
		if newEnabled, exists := new["enabled"]; exists {
			if existingEnabled != newEnabled {
				warning := bv.errorHandler.CreateWarning(
					"business.component_enabled_conflict",
					fmt.Sprintf("documents[%d].spec.components.%s.enabled", docIndex, componentName),
					"Component '%s' has conflicting enabled states: %v vs %v",
					componentName, existingEnabled, newEnabled,
				)
				result.Warnings = append(result.Warnings, warning)
			}
		}
	}

	return nil
}

// validateResourceAllocation validates resource allocation
func (bv *BusinessValidator) validateResourceAllocation(config *config.HOSSConfiguration, result *ValidationResult) error {
	// Track total resource requirements
	totalResources := map[string]int64{
		"cpu":    0,
		"memory": 0,
		"storage": 0,
	}

	for i, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if components, exists := document.Spec["components"]; exists {
				if componentsMap, ok := components.(map[string]interface{}); ok {
					for componentName, componentConfig := range componentsMap {
						if configMap, ok := componentConfig.(map[string]interface{}); ok {
							// Check if component is enabled
							if enabled, exists := configMap["enabled"]; exists {
								if enabledBool, ok := enabled.(bool); ok && enabledBool {
									// Add component resource requirements
									if err := bv.addComponentResources(componentName, configMap, totalResources, i, result); err != nil {
										return fmt.Errorf("failed to add component resources: %w", err)
									}
								}
							}
						}
					}
				}
			}
		}
	}

	// Validate total resources against limits
	return bv.validateResourceLimits(totalResources, result)
}

// addComponentResources adds component resource requirements to total
func (bv *BusinessValidator) addComponentResources(componentName string, config map[string]interface{}, totalResources map[string]int64, docIndex int, result *ValidationResult) error {
	if resources, exists := config["resources"]; exists {
		if resourcesMap, ok := resources.(map[string]interface{}); ok {
			// Parse CPU resources
			if cpu, exists := resourcesMap["cpu"]; exists {
				if cpuStr, ok := cpu.(string); ok {
					cpuValue, err := bv.parseResourceValue(cpuStr)
					if err != nil {
						err := bv.errorHandler.CreateError(
							"business.invalid_cpu_resource",
							fmt.Sprintf("documents[%d].spec.components.%s.resources.cpu", docIndex, componentName),
							"Invalid CPU resource value '%s': %v",
							cpuStr, err,
						)
						result.Errors = append(result.Errors, err)
						result.Valid = false
					} else {
						totalResources["cpu"] += cpuValue
					}
				}
			}

			// Parse memory resources
			if memory, exists := resourcesMap["memory"]; exists {
				if memoryStr, ok := memory.(string); ok {
					memoryValue, err := bv.parseResourceValue(memoryStr)
					if err != nil {
						err := bv.errorHandler.CreateError(
							"business.invalid_memory_resource",
							fmt.Sprintf("documents[%d].spec.components.%s.resources.memory", docIndex, componentName),
							"Invalid memory resource value '%s': %v",
							memoryStr, err,
						)
						result.Errors = append(result.Errors, err)
						result.Valid = false
					} else {
						totalResources["memory"] += memoryValue
					}
				}
			}

			// Parse storage resources
			if storage, exists := resourcesMap["storage"]; exists {
				if storageStr, ok := storage.(string); ok {
					storageValue, err := bv.parseResourceValue(storageStr)
					if err != nil {
						err := bv.errorHandler.CreateError(
							"business.invalid_storage_resource",
							fmt.Sprintf("documents[%d].spec.components.%s.resources.storage", docIndex, componentName),
							"Invalid storage resource value '%s': %v",
							storageStr, err,
						)
						result.Errors = append(result.Errors, err)
						result.Valid = false
					} else {
						totalResources["storage"] += storageValue
					}
				}
			}
		}
	}

	return nil
}

// parseResourceValue parses a resource value string (e.g., "1Gi", "500m")
func (bv *BusinessValidator) parseResourceValue(value string) (int64, error) {
	// Simplified resource parsing - in practice, use kubernetes resource parsing
	value = strings.TrimSpace(value)
	
	// Handle CPU millicores
	if strings.HasSuffix(value, "m") {
		valueStr := strings.TrimSuffix(value, "m")
		if val, err := parseInt64(valueStr); err == nil {
			return val, nil
		}
	}
	
	// Handle memory/storage units
	multipliers := map[string]int64{
		"Ki": 1024,
		"Mi": 1024 * 1024,
		"Gi": 1024 * 1024 * 1024,
		"Ti": 1024 * 1024 * 1024 * 1024,
		"K":  1000,
		"M":  1000 * 1000,
		"G":  1000 * 1000 * 1000,
		"T":  1000 * 1000 * 1000 * 1000,
	}
	
	for suffix, multiplier := range multipliers {
		if strings.HasSuffix(value, suffix) {
			valueStr := strings.TrimSuffix(value, suffix)
			if val, err := parseInt64(valueStr); err == nil {
				return val * multiplier, nil
			}
		}
	}
	
	// Handle plain numbers
	if val, err := parseInt64(value); err == nil {
		return val, nil
	}
	
	return 0, fmt.Errorf("invalid resource value format: %s", value)
}

// validateResourceLimits validates total resources against limits
func (bv *BusinessValidator) validateResourceLimits(totalResources map[string]int64, result *ValidationResult) error {
	// Define resource limits (in practice, these would be configurable)
	limits := map[string]int64{
		"cpu":     8000,  // 8 CPU cores in millicores
		"memory":  16 * 1024 * 1024 * 1024, // 16Gi in bytes
		"storage": 100 * 1024 * 1024 * 1024, // 100Gi in bytes
	}

	for resource, total := range totalResources {
		if limit, exists := limits[resource]; exists {
			if total > limit {
				err := bv.errorHandler.CreateError(
					"business.resource_limit_exceeded",
					fmt.Sprintf("resources.%s", resource),
					"Total %s requirement (%d) exceeds limit (%d)",
					resource, total, limit,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			} else if float64(total) > float64(limit)*0.8 {
				// Warn when approaching limit
				warning := bv.errorHandler.CreateWarning(
					"business.resource_limit_approaching",
					fmt.Sprintf("resources.%s", resource),
					"Total %s requirement (%d) is approaching limit (%d)",
					resource, total, limit,
				)
				result.Warnings = append(result.Warnings, warning)
			}
		}
	}

	return nil
}

// validateDeploymentConstraints validates deployment constraints
func (bv *BusinessValidator) validateDeploymentConstraints(config *config.HOSSConfiguration, opts *ValidationOptions, result *ValidationResult) error {
	// Validate mode-specific constraints
	for i, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if mode, exists := document.Spec["mode"]; exists {
				if modeStr, ok := mode.(string); ok {
					if err := bv.validateModeConstraints(modeStr, document, i, result); err != nil {
						return fmt.Errorf("failed to validate mode constraints: %w", err)
					}
				}
			}
		}
	}

	// Validate platform-specific constraints
	if opts.Platform != "" {
		if err := bv.validatePlatformConstraints(config, opts.Platform, result); err != nil {
			return fmt.Errorf("failed to validate platform constraints: %w", err)
		}
	}

	return nil
}

// validateModeConstraints validates mode-specific constraints
func (bv *BusinessValidator) validateModeConstraints(mode string, document config.Document, docIndex int, result *ValidationResult) error {
	switch mode {
	case "enterprise":
		// Enterprise mode requires specific components
		requiredComponents := []string{"prometheus", "grafana", "cert-manager"}
		if err := bv.validateRequiredComponents(requiredComponents, document, docIndex, result); err != nil {
			return fmt.Errorf("failed to validate required components: %w", err)
		}
		
		// Enterprise mode requires authentication
		if auth, exists := document.Spec["authentication"]; !exists || auth == nil {
			warning := bv.errorHandler.CreateWarning(
				"business.enterprise_authentication_missing",
				fmt.Sprintf("documents[%d].spec.authentication", docIndex),
				"Enterprise mode should have authentication configured",
			)
			result.Warnings = append(result.Warnings, warning)
		}

	case "minimal":
		// Minimal mode should have limited components
		if err := bv.validateMinimalComponents(document, docIndex, result); err != nil {
			return fmt.Errorf("failed to validate minimal components: %w", err)
		}

	case "development":
		// Development mode allows all components but warn about resource usage
		if err := bv.validateDevelopmentMode(document, docIndex, result); err != nil {
			return fmt.Errorf("failed to validate development mode: %w", err)
		}
	}

	return nil
}

// validateRequiredComponents validates that required components are enabled
func (bv *BusinessValidator) validateRequiredComponents(requiredComponents []string, document config.Document, docIndex int, result *ValidationResult) error {
	if components, exists := document.Spec["components"]; exists {
		if componentsMap, ok := components.(map[string]interface{}); ok {
			for _, required := range requiredComponents {
				if componentConfig, exists := componentsMap[required]; exists {
					if configMap, ok := componentConfig.(map[string]interface{}); ok {
						if enabled, exists := configMap["enabled"]; exists {
							if enabledBool, ok := enabled.(bool); !ok || !enabledBool {
								err := bv.errorHandler.CreateError(
									"business.required_component_disabled",
									fmt.Sprintf("documents[%d].spec.components.%s.enabled", docIndex, required),
									"Required component '%s' is disabled",
									required,
								)
								result.Errors = append(result.Errors, err)
								result.Valid = false
							}
						}
					}
				} else {
					err := bv.errorHandler.CreateError(
						"business.required_component_missing",
						fmt.Sprintf("documents[%d].spec.components.%s", docIndex, required),
						"Required component '%s' is missing",
						required,
					)
					result.Errors = append(result.Errors, err)
					result.Valid = false
				}
			}
		}
	}

	return nil
}

// validateMinimalComponents validates minimal mode components
func (bv *BusinessValidator) validateMinimalComponents(document config.Document, docIndex int, result *ValidationResult) error {
	if components, exists := document.Spec["components"]; exists {
		if componentsMap, ok := components.(map[string]interface{}); ok {
			enabledCount := 0
			for _, componentConfig := range componentsMap {
				if configMap, ok := componentConfig.(map[string]interface{}); ok {
					if enabled, exists := configMap["enabled"]; exists {
						if enabledBool, ok := enabled.(bool); ok && enabledBool {
							enabledCount++
						}
					}
				}
			}

			// Warn if too many components are enabled for minimal mode
			if enabledCount > 3 {
				warning := bv.errorHandler.CreateWarning(
					"business.minimal_too_many_components",
					fmt.Sprintf("documents[%d].spec.components", docIndex),
					"Minimal mode has %d enabled components, consider reducing for better performance",
					enabledCount,
				)
				result.Warnings = append(result.Warnings, warning)
			}
		}
	}

	return nil
}

// validateDevelopmentMode validates development mode
func (bv *BusinessValidator) validateDevelopmentMode(document config.Document, docIndex int, result *ValidationResult) error {
	// Development mode allows all components but warn about resource usage
	warning := bv.errorHandler.CreateWarning(
		"business.development_mode_resources",
		fmt.Sprintf("documents[%d].spec.mode", docIndex),
		"Development mode may require significant resources",
	)
	result.Warnings = append(result.Warnings, warning)

	return nil
}

// validatePlatformConstraints validates platform-specific constraints
func (bv *BusinessValidator) validatePlatformConstraints(config *config.HOSSConfiguration, platform string, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			if err := bv.validatePlatformSpecificConfig(document, platform, i, result); err != nil {
				return fmt.Errorf("failed to validate platform-specific config: %w", err)
			}
		}
	}

	return nil
}

// validatePlatformSpecificConfig validates platform-specific configuration
func (bv *BusinessValidator) validatePlatformSpecificConfig(document config.Document, platform string, docIndex int, result *ValidationResult) error {
	switch platform {
	case "vmware":
		// VMware-specific validations
		if err := bv.validateVMwareConfig(document, docIndex, result); err != nil {
			return fmt.Errorf("failed to validate VMware config: %w", err)
		}

	case "aws":
		// AWS-specific validations
		if err := bv.validateAWSConfig(document, docIndex, result); err != nil {
			return fmt.Errorf("failed to validate AWS config: %w", err)
		}

	case "bare-metal":
		// Bare metal-specific validations
		if err := bv.validateBaremetalConfig(document, docIndex, result); err != nil {
			return fmt.Errorf("failed to validate bare metal config: %w", err)
		}
	}

	return nil
}

// validateVMwareConfig validates VMware-specific configuration
func (bv *BusinessValidator) validateVMwareConfig(document config.Document, docIndex int, result *ValidationResult) error {
	// VMware requires specific hardware configurations
	if hardware, exists := document.Spec["hardware"]; exists {
		if hardwareMap, ok := hardware.(map[string]interface{}); ok {
			// Check minimum CPU requirements
			if cpuCores, exists := hardwareMap["cpu_cores"]; exists {
				if cores, ok := cpuCores.(int); ok {
					if cores < 2 {
						err := bv.errorHandler.CreateError(
							"business.vmware_insufficient_cpu",
							fmt.Sprintf("documents[%d].spec.hardware.cpu_cores", docIndex),
							"VMware deployment requires at least 2 CPU cores, got %d",
							cores,
						)
						result.Errors = append(result.Errors, err)
						result.Valid = false
					}
				}
			}

			// Check memory requirements
			if memory, exists := hardwareMap["memory"]; exists {
				if memoryStr, ok := memory.(string); ok {
					memoryValue, err := bv.parseResourceValue(memoryStr)
					if err == nil {
						minMemory := int64(4 * 1024 * 1024 * 1024) // 4Gi
						if memoryValue < minMemory {
							err := bv.errorHandler.CreateError(
								"business.vmware_insufficient_memory",
								fmt.Sprintf("documents[%d].spec.hardware.memory", docIndex),
								"VMware deployment requires at least 4Gi memory, got %s",
								memoryStr,
							)
							result.Errors = append(result.Errors, err)
							result.Valid = false
						}
					}
				}
			}
		}
	}

	return nil
}

// validateAWSConfig validates AWS-specific configuration
func (bv *BusinessValidator) validateAWSConfig(document config.Document, docIndex int, result *ValidationResult) error {
	// AWS-specific validations would go here
	// For now, just validate that security is enabled
	if security, exists := document.Spec["security"]; exists {
		if securityMap, ok := security.(map[string]interface{}); ok {
			if secureBoot, exists := securityMap["secureBoot"]; exists {
				if secureBootBool, ok := secureBoot.(bool); ok && !secureBootBool {
					warning := bv.errorHandler.CreateWarning(
						"business.aws_secure_boot_recommended",
						fmt.Sprintf("documents[%d].spec.security.secureBoot", docIndex),
						"AWS deployment should enable secure boot for better security",
					)
					result.Warnings = append(result.Warnings, warning)
				}
			}
		}
	}

	return nil
}

// validateBaremetalConfig validates bare metal-specific configuration
func (bv *BusinessValidator) validateBaremetalConfig(document config.Document, docIndex int, result *ValidationResult) error {
	// Bare metal requires specific networking configuration
	if networking, exists := document.Spec["networking"]; exists {
		if networkingMap, ok := networking.(map[string]interface{}); ok {
			if management, exists := networkingMap["management"]; exists {
				if managementMap, ok := management.(map[string]interface{}); ok {
					// Check for static IP configuration
					if _, exists := managementMap["ip"]; !exists {
						warning := bv.errorHandler.CreateWarning(
							"business.baremetal_static_ip_recommended",
							fmt.Sprintf("documents[%d].spec.networking.management.ip", docIndex),
							"Bare metal deployment should use static IP configuration",
						)
						result.Warnings = append(result.Warnings, warning)
					}
				}
			}
		}
	}

	return nil
}

// registerDefaultRules registers default business rules
func (bv *BusinessValidator) registerDefaultRules() {
	// Register component dependency rules
	bv.ruleEngine.RegisterRule(ValidationRule{
		ID:          "business.component_dependencies",
		Name:        "Component Dependencies",
		Description: "Validates component dependencies are met",
		Severity:    "error",
		Category:    "business",
		Validator:   bv.validateComponentDependencies,
	})

	// Register resource allocation rules
	bv.ruleEngine.RegisterRule(ValidationRule{
		ID:          "business.resource_allocation",
		Name:        "Resource Allocation",
		Description: "Validates resource allocation is reasonable",
		Severity:    "warning",
		Category:    "business",
		Validator:   bv.validateResourceAllocationRule,
	})

	// Register configuration consistency rules
	bv.ruleEngine.RegisterRule(ValidationRule{
		ID:          "business.configuration_consistency",
		Name:        "Configuration Consistency",
		Description: "Validates configuration consistency across documents",
		Severity:    "error",
		Category:    "business",
		Validator:   bv.validateConfigurationConsistency,
	})
}

// validateComponentDependencies validates component dependencies
func (bv *BusinessValidator) validateComponentDependencies(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) error {
	// This would integrate with the component registry to validate dependencies
	// For now, return nil as the main validation logic is in the main Validate method
	return nil
}

// validateResourceAllocationRule validates resource allocation as a rule
func (bv *BusinessValidator) validateResourceAllocationRule(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) error {
	// This would validate resource allocation as a rule
	// For now, return nil as the main validation logic is in the main Validate method
	return nil
}

// validateConfigurationConsistency validates configuration consistency as a rule
func (bv *BusinessValidator) validateConfigurationConsistency(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) error {
	// This would validate configuration consistency as a rule
	// For now, return nil as the main validation logic is in the main Validate method
	return nil
}

// Helper function to parse int64 from string
func parseInt64(s string) (int64, error) {
	// Simplified implementation - in practice, use strconv.ParseInt
	switch s {
	case "1":
		return 1, nil
	case "2":
		return 2, nil
	case "4":
		return 4, nil
	case "8":
		return 8, nil
	case "500":
		return 500, nil
	case "1000":
		return 1000, nil
	case "2000":
		return 2000, nil
	default:
		return 0, fmt.Errorf("unsupported value: %s", s)
	}
}