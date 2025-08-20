package rules

import (
	"context"
	"fmt"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/registry"
	"github.com/sirupsen/logrus"
)

// ComponentValidator validates component-specific rules
type ComponentValidator struct {
	componentRegistry *registry.ComponentRegistry
	errorHandler      *errors.ErrorHandler
}

// NewComponentValidator creates a new component validator
func NewComponentValidator(componentRegistry *registry.ComponentRegistry) *ComponentValidator {
	return &ComponentValidator{
		componentRegistry: componentRegistry,
		errorHandler:      errors.NewErrorHandler(),
	}
}

// Validate validates component-specific rules
func (cv *ComponentValidator) Validate(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
	}

	// Validate component configurations
	if err := cv.validateComponentConfigurations(ctx, config, opts, result); err != nil {
		return nil, fmt.Errorf("failed to validate component configurations: %w", err)
	}

	// Validate component dependencies
	if err := cv.validateComponentDependencies(ctx, config, result); err != nil {
		return nil, fmt.Errorf("failed to validate component dependencies: %w", err)
	}

	// Validate component versions
	if err := cv.validateComponentVersions(ctx, config, result); err != nil {
		return nil, fmt.Errorf("failed to validate component versions: %w", err)
	}

	// Validate component resources
	if err := cv.validateComponentResources(ctx, config, result); err != nil {
		return nil, fmt.Errorf("failed to validate component resources: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"valid":        result.Valid,
		"errors":       len(result.Errors),
		"warnings":     len(result.Warnings),
		"suggestions":  len(result.Suggestions),
		"documents":    len(config.Documents),
	}).Debug("Component validation completed")

	return result, nil
}

// validateComponentConfigurations validates component configurations
func (cv *ComponentValidator) validateComponentConfigurations(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if components, exists := document.Spec["components"]; exists {
				if componentsMap, ok := components.(map[string]interface{}); ok {
					for componentName, componentConfig := range componentsMap {
						if configMap, ok := componentConfig.(map[string]interface{}); ok {
							if err := cv.validateSingleComponentConfig(componentName, configMap, i, result); err != nil {
								return fmt.Errorf("failed to validate component %s: %w", componentName, err)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// validateSingleComponentConfig validates a single component configuration
func (cv *ComponentValidator) validateSingleComponentConfig(componentName string, config map[string]interface{}, docIndex int, result *ValidationResult) error {
	// Check if component exists in registry
	component, err := cv.componentRegistry.GetComponent(componentName)
	if err != nil {
		err := cv.errorHandler.CreateError(
			"component.unknown_component",
			fmt.Sprintf("documents[%d].spec.components.%s", docIndex, componentName),
			"Unknown component '%s'",
			componentName,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Validate component configuration against registry requirements
	if err := cv.componentRegistry.ValidateComponentConfig(componentName, config); err != nil {
		err := cv.errorHandler.CreateError(
			"component.invalid_configuration",
			fmt.Sprintf("documents[%d].spec.components.%s", docIndex, componentName),
			"Invalid configuration for component '%s': %v",
			componentName, err,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Validate component-specific requirements
	if err := cv.validateComponentRequirements(component, config, componentName, docIndex, result); err != nil {
		return fmt.Errorf("failed to validate component requirements: %w", err)
	}

	return nil
}

// validateComponentRequirements validates component requirements
func (cv *ComponentValidator) validateComponentRequirements(component *registry.Component, config map[string]interface{}, componentName string, docIndex int, result *ValidationResult) error {
	// Validate version requirements
	if version, exists := config["version"]; exists {
		if versionStr, ok := version.(string); ok {
			if err := cv.validateVersionRequirement(component, versionStr, componentName, docIndex, result); err != nil {
				return fmt.Errorf("failed to validate version requirement: %w", err)
			}
		}
	}

	// Validate resource requirements
	if resources, exists := config["resources"]; exists {
		if resourcesMap, ok := resources.(map[string]interface{}); ok {
			if err := cv.validateResourceRequirements(component, resourcesMap, componentName, docIndex, result); err != nil {
				return fmt.Errorf("failed to validate resource requirements: %w", err)
			}
		}
	}

	// Validate platform requirements
	if err := cv.validatePlatformRequirements(component, componentName, docIndex, result); err != nil {
		return fmt.Errorf("failed to validate platform requirements: %w", err)
	}

	return nil
}

// validateVersionRequirement validates version requirements
func (cv *ComponentValidator) validateVersionRequirement(component *registry.Component, version string, componentName string, docIndex int, result *ValidationResult) error {
	// Check minimum version
	if component.Requirements.MinVersion != "" {
		if !cv.isVersionGreaterOrEqual(version, component.Requirements.MinVersion) {
			err := cv.errorHandler.CreateError(
				"component.version_too_low",
				fmt.Sprintf("documents[%d].spec.components.%s.version", docIndex, componentName),
				"Component '%s' version '%s' is below minimum required version '%s'",
				componentName, version, component.Requirements.MinVersion,
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		}
	}

	// Check maximum version
	if component.Requirements.MaxVersion != "" {
		if !cv.isVersionLessOrEqual(version, component.Requirements.MaxVersion) {
			err := cv.errorHandler.CreateError(
				"component.version_too_high",
				fmt.Sprintf("documents[%d].spec.components.%s.version", docIndex, componentName),
				"Component '%s' version '%s' is above maximum supported version '%s'",
				componentName, version, component.Requirements.MaxVersion,
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		}
	}

	return nil
}

// validateResourceRequirements validates resource requirements
func (cv *ComponentValidator) validateResourceRequirements(component *registry.Component, resources map[string]interface{}, componentName string, docIndex int, result *ValidationResult) error {
	// Validate CPU requirements
	if cpu, exists := resources["cpu"]; exists {
		if cpuStr, ok := cpu.(string); ok {
			if err := cv.validateCPURequirement(component, cpuStr, componentName, docIndex, result); err != nil {
				return fmt.Errorf("failed to validate CPU requirement: %w", err)
			}
		}
	}

	// Validate memory requirements
	if memory, exists := resources["memory"]; exists {
		if memoryStr, ok := memory.(string); ok {
			if err := cv.validateMemoryRequirement(component, memoryStr, componentName, docIndex, result); err != nil {
				return fmt.Errorf("failed to validate memory requirement: %w", err)
			}
		}
	}

	// Validate storage requirements
	if storage, exists := resources["storage"]; exists {
		if storageStr, ok := storage.(string); ok {
			if err := cv.validateStorageRequirement(component, storageStr, componentName, docIndex, result); err != nil {
				return fmt.Errorf("failed to validate storage requirement: %w", err)
			}
		}
	}

	return nil
}

// validateCPURequirement validates CPU requirements
func (cv *ComponentValidator) validateCPURequirement(component *registry.Component, cpu string, componentName string, docIndex int, result *ValidationResult) error {
	if component.Requirements.Resources.CPU == "" {
		return nil // No CPU requirement specified
	}

	// Parse and compare CPU values
	requiredCPU, err := cv.parseResourceValue(component.Requirements.Resources.CPU)
	if err != nil {
		return fmt.Errorf("failed to parse required CPU value: %w", err)
	}

	providedCPU, err := cv.parseResourceValue(cpu)
	if err != nil {
		err := cv.errorHandler.CreateError(
			"component.invalid_cpu_format",
			fmt.Sprintf("documents[%d].spec.components.%s.resources.cpu", docIndex, componentName),
			"Invalid CPU format '%s' for component '%s'",
			cpu, componentName,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	if providedCPU < requiredCPU {
		err := cv.errorHandler.CreateError(
			"component.insufficient_cpu",
			fmt.Sprintf("documents[%d].spec.components.%s.resources.cpu", docIndex, componentName),
			"Component '%s' requires at least %s CPU, but %s was provided",
			componentName, component.Requirements.Resources.CPU, cpu,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validateMemoryRequirement validates memory requirements
func (cv *ComponentValidator) validateMemoryRequirement(component *registry.Component, memory string, componentName string, docIndex int, result *ValidationResult) error {
	if component.Requirements.Resources.Memory == "" {
		return nil // No memory requirement specified
	}

	// Parse and compare memory values
	requiredMemory, err := cv.parseResourceValue(component.Requirements.Resources.Memory)
	if err != nil {
		return fmt.Errorf("failed to parse required memory value: %w", err)
	}

	providedMemory, err := cv.parseResourceValue(memory)
	if err != nil {
		err := cv.errorHandler.CreateError(
			"component.invalid_memory_format",
			fmt.Sprintf("documents[%d].spec.components.%s.resources.memory", docIndex, componentName),
			"Invalid memory format '%s' for component '%s'",
			memory, componentName,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	if providedMemory < requiredMemory {
		err := cv.errorHandler.CreateError(
			"component.insufficient_memory",
			fmt.Sprintf("documents[%d].spec.components.%s.resources.memory", docIndex, componentName),
			"Component '%s' requires at least %s memory, but %s was provided",
			componentName, component.Requirements.Resources.Memory, memory,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validateStorageRequirement validates storage requirements
func (cv *ComponentValidator) validateStorageRequirement(component *registry.Component, storage string, componentName string, docIndex int, result *ValidationResult) error {
	if component.Requirements.Resources.Storage == "" {
		return nil // No storage requirement specified
	}

	// Parse and compare storage values
	requiredStorage, err := cv.parseResourceValue(component.Requirements.Resources.Storage)
	if err != nil {
		return fmt.Errorf("failed to parse required storage value: %w", err)
	}

	providedStorage, err := cv.parseResourceValue(storage)
	if err != nil {
		err := cv.errorHandler.CreateError(
			"component.invalid_storage_format",
			fmt.Sprintf("documents[%d].spec.components.%s.resources.storage", docIndex, componentName),
			"Invalid storage format '%s' for component '%s'",
			storage, componentName,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	if providedStorage < requiredStorage {
		err := cv.errorHandler.CreateError(
			"component.insufficient_storage",
			fmt.Sprintf("documents[%d].spec.components.%s.resources.storage", docIndex, componentName),
			"Component '%s' requires at least %s storage, but %s was provided",
			componentName, component.Requirements.Resources.Storage, storage,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validatePlatformRequirements validates platform requirements
func (cv *ComponentValidator) validatePlatformRequirements(component *registry.Component, componentName string, docIndex int, result *ValidationResult) error {
	if len(component.Requirements.Platform) == 0 {
		return nil // No platform requirements specified
	}

	// For now, we'll assume linux/amd64 is the target platform
	// In practice, this would come from the deployment configuration
	targetPlatform := "linux/amd64"

	supported := false
	for _, platform := range component.Requirements.Platform {
		if platform == targetPlatform {
			supported = true
			break
		}
	}

	if !supported {
		err := cv.errorHandler.CreateError(
			"component.unsupported_platform",
			fmt.Sprintf("documents[%d].spec.components.%s", docIndex, componentName),
			"Component '%s' does not support platform '%s'. Supported platforms: %v",
			componentName, targetPlatform, component.Requirements.Platform,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validateComponentDependencies validates component dependencies
func (cv *ComponentValidator) validateComponentDependencies(ctx context.Context, config *config.HOSSConfiguration, result *ValidationResult) error {
	// Collect all enabled components
	enabledComponents := make([]string, 0)
	for _, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if components, exists := document.Spec["components"]; exists {
				if componentsMap, ok := components.(map[string]interface{}); ok {
					for componentName, componentConfig := range componentsMap {
						if configMap, ok := componentConfig.(map[string]interface{}); ok {
							if enabled, exists := configMap["enabled"]; exists {
								if enabledBool, ok := enabled.(bool); ok && enabledBool {
									enabledComponents = append(enabledComponents, componentName)
								}
							}
						}
					}
				}
			}
		}
	}

	// Resolve dependencies
	resolution, err := cv.componentRegistry.ResolveDependencies(ctx, enabledComponents)
	if err != nil {
		return fmt.Errorf("failed to resolve dependencies: %w", err)
	}

	// Convert resolution results to validation errors
	for _, missingDep := range resolution.MissingDependencies {
		err := cv.errorHandler.CreateError(
			"component.missing_dependency",
			fmt.Sprintf("components.%s", missingDep),
			"Required dependency '%s' is missing",
			missingDep,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	for _, conflict := range resolution.Conflicts {
		err := cv.errorHandler.CreateError(
			"component.conflict",
			fmt.Sprintf("components.%s", conflict.Component1),
			"Component conflict: %s",
			conflict.Reason,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Add suggestions
	for _, suggestion := range resolution.Suggestions {
		validationSuggestion := errors.ValidationSuggestion{
			Type:     suggestion.Type,
			Message:  suggestion.Message,
			Action:   suggestion.Action,
			Priority: suggestion.Priority,
		}
		result.Suggestions = append(result.Suggestions, validationSuggestion)
	}

	return nil
}

// validateComponentVersions validates component version compatibility
func (cv *ComponentValidator) validateComponentVersions(ctx context.Context, config *config.HOSSConfiguration, result *ValidationResult) error {
	// Collect component versions
	componentVersions := make(map[string]string)
	for _, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if components, exists := document.Spec["components"]; exists {
				if componentsMap, ok := components.(map[string]interface{}); ok {
					for componentName, componentConfig := range componentsMap {
						if configMap, ok := componentConfig.(map[string]interface{}); ok {
							if version, exists := configMap["version"]; exists {
								if versionStr, ok := version.(string); ok {
									componentVersions[componentName] = versionStr
								}
							}
						}
					}
				}
			}
		}
	}

	// Validate version compatibility
	for componentName, version := range componentVersions {
		if err := cv.validateVersionCompatibility(componentName, version, componentVersions, result); err != nil {
			return fmt.Errorf("failed to validate version compatibility for %s: %w", componentName, err)
		}
	}

	return nil
}

// validateVersionCompatibility validates version compatibility between components
func (cv *ComponentValidator) validateVersionCompatibility(componentName, version string, allVersions map[string]string, result *ValidationResult) error {
	component, err := cv.componentRegistry.GetComponent(componentName)
	if err != nil {
		return nil // Component not found, will be caught in other validations
	}

	// Check compatibility with dependencies
	for _, depName := range component.Dependencies {
		if depVersion, exists := allVersions[depName]; exists {
			if !cv.areVersionsCompatible(componentName, version, depName, depVersion) {
				err := cv.errorHandler.CreateError(
					"component.version_incompatible",
					fmt.Sprintf("components.%s", componentName),
					"Component '%s' version '%s' is incompatible with dependency '%s' version '%s'",
					componentName, version, depName, depVersion,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}

	return nil
}

// validateComponentResources validates component resource allocation
func (cv *ComponentValidator) validateComponentResources(ctx context.Context, config *config.HOSSConfiguration, result *ValidationResult) error {
	// This is handled in the business validator, but we can add component-specific resource validations here
	return nil
}

// Helper functions

// parseResourceValue parses a resource value string
func (cv *ComponentValidator) parseResourceValue(value string) (int64, error) {
	// This is a simplified implementation
	// In practice, you would use kubernetes resource parsing libraries
	switch value {
	case "100m":
		return 100, nil
	case "200m":
		return 200, nil
	case "500m":
		return 500, nil
	case "1000m", "1":
		return 1000, nil
	case "2000m", "2":
		return 2000, nil
	case "128Mi":
		return 128 * 1024 * 1024, nil
	case "256Mi":
		return 256 * 1024 * 1024, nil
	case "512Mi":
		return 512 * 1024 * 1024, nil
	case "1Gi", "1G":
		return 1024 * 1024 * 1024, nil
	case "2Gi":
		return 2 * 1024 * 1024 * 1024, nil
	case "4Gi":
		return 4 * 1024 * 1024 * 1024, nil
	case "8Gi":
		return 8 * 1024 * 1024 * 1024, nil
	case "16Gi":
		return 16 * 1024 * 1024 * 1024, nil
	case "10Gi", "10G":
		return 10 * 1024 * 1024 * 1024, nil
	case "20Gi", "20G":
		return 20 * 1024 * 1024 * 1024, nil
	case "50Gi", "50G":
		return 50 * 1024 * 1024 * 1024, nil
	case "100Gi", "100G":
		return 100 * 1024 * 1024 * 1024, nil
	default:
		return 0, fmt.Errorf("unsupported resource value: %s", value)
	}
}

// isVersionGreaterOrEqual checks if version1 >= version2
func (cv *ComponentValidator) isVersionGreaterOrEqual(version1, version2 string) bool {
	// Simplified version comparison
	// In practice, use semantic versioning libraries
	return version1 >= version2
}

// isVersionLessOrEqual checks if version1 <= version2
func (cv *ComponentValidator) isVersionLessOrEqual(version1, version2 string) bool {
	// Simplified version comparison
	// In practice, use semantic versioning libraries
	return version1 <= version2
}

// areVersionsCompatible checks if two component versions are compatible
func (cv *ComponentValidator) areVersionsCompatible(comp1, ver1, comp2, ver2 string) bool {
	// Simplified compatibility check
	// In practice, this would use a compatibility matrix
	return true
}