package rules

import (
	"context"
	"fmt"
	"strings"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/registry"
	"github.com/sirupsen/logrus"
)

// SchemaValidator validates configuration against JSON schemas
type SchemaValidator struct {
	schemaRegistry *registry.SchemaRegistry
	errorHandler   *errors.ErrorHandler
}

// NewSchemaValidator creates a new schema validator
func NewSchemaValidator(schemaRegistry *registry.SchemaRegistry) *SchemaValidator {
	return &SchemaValidator{
		schemaRegistry: schemaRegistry,
		errorHandler:   errors.NewErrorHandler(),
	}
}

// Validate validates configuration against schemas
func (sv *SchemaValidator) Validate(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
	}

	// Validate each document
	for i, document := range config.Documents {
		docResult, err := sv.validateDocument(ctx, document, i, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to validate document %d: %w", i, err)
		}

		// Merge results
		result.Errors = append(result.Errors, docResult.Errors...)
		result.Warnings = append(result.Warnings, docResult.Warnings...)
		result.Suggestions = append(result.Suggestions, docResult.Suggestions...)

		if !docResult.Valid {
			result.Valid = false
		}
	}

	logrus.WithFields(logrus.Fields{
		"valid":        result.Valid,
		"errors":       len(result.Errors),
		"warnings":     len(result.Warnings),
		"suggestions":  len(result.Suggestions),
		"documents":    len(config.Documents),
	}).Debug("Schema validation completed")

	return result, nil
}

// validateDocument validates a single document
func (sv *SchemaValidator) validateDocument(ctx context.Context, document config.Document, index int, opts *ValidationOptions) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
	}

	// Determine schema ID based on document kind
	schemaID := sv.getSchemaID(document.Kind)
	if schemaID == "" {
		err := sv.errorHandler.CreateError(
			"schema.unknown_kind",
			fmt.Sprintf("documents[%d].kind", index),
			"Unknown document kind '%s'",
			document.Kind,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return result, nil
	}

	// Convert document to interface{} for validation
	docData, err := sv.convertDocumentToInterface(document)
	if err != nil {
		err := sv.errorHandler.CreateError(
			"schema.document_conversion",
			fmt.Sprintf("documents[%d]", index),
			"Failed to convert document for validation: %s",
			err.Error(),
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return result, nil
	}

	// Validate against schema
	validationErrors := sv.schemaRegistry.ValidateWithCustomErrors(ctx, schemaID, docData)
	
	// Convert validation errors to our format
	for _, validationError := range validationErrors {
		err := sv.errorHandler.CreateError(
			validationError.Type,
			fmt.Sprintf("documents[%d].%s", index, validationError.Path),
			validationError.Message,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Additional schema-specific validations
	sv.performAdditionalValidations(document, index, result)

	return result, nil
}

// getSchemaID returns the schema ID for a document kind
func (sv *SchemaValidator) getSchemaID(kind string) string {
	schemaMap := map[string]string{
		"HOSSConfiguration":     "https://hoss.hedgehog.com/schemas/v1beta1/hoss-configuration.json",
		"HOSSControlNode":       "https://hoss.hedgehog.com/schemas/v1beta1/hoss-control-node.json",
		"HOSSEnterpriseConfig":  "https://hoss.hedgehog.com/schemas/v1beta1/hoss-enterprise-config.json",
		"HEMCComponent":         "https://hoss.hedgehog.com/schemas/v1beta1/hemc-component.json",
		"HOSSBuildConfig":       "https://hoss.hedgehog.com/schemas/v1beta1/hoss-build-config.json",
	}

	return schemaMap[kind]
}

// convertDocumentToInterface converts a document to interface{} for validation
func (sv *SchemaValidator) convertDocumentToInterface(document config.Document) (interface{}, error) {
	// Convert document to map structure
	result := map[string]interface{}{
		"apiVersion": document.APIVersion,
		"kind":       document.Kind,
		"metadata": map[string]interface{}{
			"name":      document.Metadata.Name,
			"namespace": document.Metadata.Namespace,
		},
		"spec": document.Spec,
	}

	// Add labels if present
	if document.Metadata.Labels != nil && len(document.Metadata.Labels) > 0 {
		result["metadata"].(map[string]interface{})["labels"] = document.Metadata.Labels
	}

	// Add annotations if present
	if document.Metadata.Annotations != nil && len(document.Metadata.Annotations) > 0 {
		result["metadata"].(map[string]interface{})["annotations"] = document.Metadata.Annotations
	}

	return result, nil
}

// performAdditionalValidations performs additional schema-specific validations
func (sv *SchemaValidator) performAdditionalValidations(document config.Document, index int, result *ValidationResult) {
	// Validate API version
	if !sv.isValidAPIVersion(document.APIVersion) {
		err := sv.errorHandler.CreateError(
			"schema.invalid_api_version",
			fmt.Sprintf("documents[%d].apiVersion", index),
			"Invalid API version '%s'",
			document.APIVersion,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Validate metadata
	sv.validateMetadata(document.Metadata, index, result)

	// Perform kind-specific validations
	switch document.Kind {
	case "HOSSConfiguration":
		sv.validateHOSSConfiguration(document, index, result)
	case "HOSSControlNode":
		sv.validateHOSSControlNode(document, index, result)
	case "HOSSEnterpriseConfig":
		sv.validateHOSSEnterpriseConfig(document, index, result)
	}
}

// isValidAPIVersion checks if an API version is valid
func (sv *SchemaValidator) isValidAPIVersion(apiVersion string) bool {
	validVersions := []string{
		"hoss.hedgehog.com/v1beta1",
		"hoss.hedgehog.com/v1alpha1",
	}

	for _, version := range validVersions {
		if apiVersion == version {
			return true
		}
	}

	return false
}

// validateMetadata validates document metadata
func (sv *SchemaValidator) validateMetadata(metadata config.Metadata, index int, result *ValidationResult) {
	// Validate name
	if metadata.Name == "" {
		err := sv.errorHandler.CreateError(
			"schema.required_field_missing",
			fmt.Sprintf("documents[%d].metadata.name", index),
			"Required field 'name' is missing",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	} else if !sv.isValidKubernetesName(metadata.Name) {
		err := sv.errorHandler.CreateError(
			"schema.invalid_kubernetes_name",
			fmt.Sprintf("documents[%d].metadata.name", index),
			"Invalid Kubernetes name '%s'",
			metadata.Name,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Validate namespace
	if metadata.Namespace == "" {
		err := sv.errorHandler.CreateError(
			"schema.required_field_missing",
			fmt.Sprintf("documents[%d].metadata.namespace", index),
			"Required field 'namespace' is missing",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	} else if !sv.isValidKubernetesName(metadata.Namespace) {
		err := sv.errorHandler.CreateError(
			"schema.invalid_kubernetes_name",
			fmt.Sprintf("documents[%d].metadata.namespace", index),
			"Invalid Kubernetes namespace '%s'",
			metadata.Namespace,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Validate labels
	if metadata.Labels != nil {
		for key, value := range metadata.Labels {
			if !sv.isValidKubernetesLabel(key, value) {
				err := sv.errorHandler.CreateError(
					"schema.invalid_kubernetes_label",
					fmt.Sprintf("documents[%d].metadata.labels.%s", index, key),
					"Invalid Kubernetes label '%s=%s'",
					key, value,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}
}

// validateHOSSConfiguration validates HOSS configuration specific fields
func (sv *SchemaValidator) validateHOSSConfiguration(document config.Document, index int, result *ValidationResult) {
	spec, ok := document.Spec["spec"].(map[string]interface{})
	if !ok {
		return
	}

	// Validate mode
	if mode, exists := spec["mode"].(string); exists {
		validModes := []string{"enterprise", "minimal", "development"}
		if !sv.isValidMode(mode, validModes) {
			err := sv.errorHandler.CreateError(
				"schema.invalid_mode",
				fmt.Sprintf("documents[%d].spec.mode", index),
				"Invalid mode '%s'. Valid modes are: %s",
				mode, strings.Join(validModes, ", "),
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		}
	}

	// Validate version
	if version, exists := spec["version"].(string); exists {
		if !sv.isValidVersion(version) {
			err := sv.errorHandler.CreateError(
				"schema.invalid_version",
				fmt.Sprintf("documents[%d].spec.version", index),
				"Invalid version format '%s'",
				version,
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		}
	}

	// Validate components
	if components, exists := spec["components"].(map[string]interface{}); exists {
		sv.validateComponents(components, index, result)
	}
}

// validateHOSSControlNode validates HOSS control node specific fields
func (sv *SchemaValidator) validateHOSSControlNode(document config.Document, index int, result *ValidationResult) {
	spec, ok := document.Spec["spec"].(map[string]interface{})
	if !ok {
		return
	}

	// Validate bootstrap configuration
	if bootstrap, exists := spec["bootstrap"].(map[string]interface{}); exists {
		sv.validateBootstrapConfig(bootstrap, index, result)
	}

	// Validate networking configuration
	if networking, exists := spec["networking"].(map[string]interface{}); exists {
		sv.validateNetworkingConfig(networking, index, result)
	}
}

// validateHOSSEnterpriseConfig validates HOSS enterprise configuration specific fields
func (sv *SchemaValidator) validateHOSSEnterpriseConfig(document config.Document, index int, result *ValidationResult) {
	spec, ok := document.Spec["spec"].(map[string]interface{})
	if !ok {
		return
	}

	// Validate authentication configuration
	if auth, exists := spec["authentication"].(map[string]interface{}); exists {
		sv.validateAuthenticationConfig(auth, index, result)
	}

	// Validate security configuration
	if security, exists := spec["security"].(map[string]interface{}); exists {
		sv.validateSecurityConfig(security, index, result)
	}
}

// validateComponents validates component configurations
func (sv *SchemaValidator) validateComponents(components map[string]interface{}, index int, result *ValidationResult) {
	for componentName, componentConfig := range components {
		if config, ok := componentConfig.(map[string]interface{}); ok {
			// Validate enabled field
			if enabled, exists := config["enabled"]; exists {
				if _, ok := enabled.(bool); !ok {
					err := sv.errorHandler.CreateError(
						"schema.invalid_type",
						fmt.Sprintf("documents[%d].spec.components.%s.enabled", index, componentName),
						"Field 'enabled' must be a boolean",
					)
					result.Errors = append(result.Errors, err)
					result.Valid = false
				}
			}

			// Validate version field
			if version, exists := config["version"]; exists {
				if versionStr, ok := version.(string); ok {
					if !sv.isValidVersion(versionStr) {
						err := sv.errorHandler.CreateError(
							"schema.invalid_version",
							fmt.Sprintf("documents[%d].spec.components.%s.version", index, componentName),
							"Invalid version format '%s'",
							versionStr,
						)
						result.Errors = append(result.Errors, err)
						result.Valid = false
					}
				} else {
					err := sv.errorHandler.CreateError(
						"schema.invalid_type",
						fmt.Sprintf("documents[%d].spec.components.%s.version", index, componentName),
						"Field 'version' must be a string",
					)
					result.Errors = append(result.Errors, err)
					result.Valid = false
				}
			}
		}
	}
}

// validateBootstrapConfig validates bootstrap configuration
func (sv *SchemaValidator) validateBootstrapConfig(bootstrap map[string]interface{}, index int, result *ValidationResult) {
	// Validate disk field
	if disk, exists := bootstrap["disk"]; exists {
		if diskStr, ok := disk.(string); ok {
			if !sv.isValidDiskPath(diskStr) {
				err := sv.errorHandler.CreateError(
					"schema.invalid_disk_path",
					fmt.Sprintf("documents[%d].spec.bootstrap.disk", index),
					"Invalid disk path '%s'",
					diskStr,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}

	// Validate hostname field
	if hostname, exists := bootstrap["hostname"]; exists {
		if hostnameStr, ok := hostname.(string); ok {
			if !sv.isValidHostname(hostnameStr) {
				err := sv.errorHandler.CreateError(
					"schema.invalid_hostname",
					fmt.Sprintf("documents[%d].spec.bootstrap.hostname", index),
					"Invalid hostname '%s'",
					hostnameStr,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}
}

// validateNetworkingConfig validates networking configuration
func (sv *SchemaValidator) validateNetworkingConfig(networking map[string]interface{}, index int, result *ValidationResult) {
	// Validate management interface
	if management, exists := networking["management"].(map[string]interface{}); exists {
		if iface, exists := management["interface"]; exists {
			if ifaceStr, ok := iface.(string); ok {
				if !sv.isValidNetworkInterface(ifaceStr) {
					err := sv.errorHandler.CreateError(
						"schema.invalid_network_interface",
						fmt.Sprintf("documents[%d].spec.networking.management.interface", index),
						"Invalid network interface '%s'",
						ifaceStr,
					)
					result.Errors = append(result.Errors, err)
					result.Valid = false
				}
			}
		}

		// Validate IP address
		if ip, exists := management["ip"]; exists {
			if ipStr, ok := ip.(string); ok {
				if !sv.isValidIPAddress(ipStr) {
					err := sv.errorHandler.CreateError(
						"schema.invalid_ip_address",
						fmt.Sprintf("documents[%d].spec.networking.management.ip", index),
						"Invalid IP address '%s'",
						ipStr,
					)
					result.Errors = append(result.Errors, err)
					result.Valid = false
				}
			}
		}
	}
}

// validateAuthenticationConfig validates authentication configuration
func (sv *SchemaValidator) validateAuthenticationConfig(auth map[string]interface{}, index int, result *ValidationResult) {
	// Validate provider
	if provider, exists := auth["provider"]; exists {
		if providerStr, ok := provider.(string); ok {
			validProviders := []string{"ldap", "saml", "oidc"}
			if !sv.isValidMode(providerStr, validProviders) {
				err := sv.errorHandler.CreateError(
					"schema.invalid_auth_provider",
					fmt.Sprintf("documents[%d].spec.authentication.provider", index),
					"Invalid authentication provider '%s'. Valid providers are: %s",
					providerStr, strings.Join(validProviders, ", "),
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}
}

// validateSecurityConfig validates security configuration
func (sv *SchemaValidator) validateSecurityConfig(security map[string]interface{}, index int, result *ValidationResult) {
	// Validate boolean fields
	boolFields := []string{"secureBoot", "tpmRequired", "fipsMode"}
	for _, field := range boolFields {
		if value, exists := security[field]; exists {
			if _, ok := value.(bool); !ok {
				err := sv.errorHandler.CreateError(
					"schema.invalid_type",
					fmt.Sprintf("documents[%d].spec.security.%s", index, field),
					"Field '%s' must be a boolean",
					field,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}
}

// Helper validation functions
func (sv *SchemaValidator) isValidKubernetesName(name string) bool {
	if len(name) == 0 || len(name) > 253 {
		return false
	}
	// Simplified validation - in practice, use kubernetes validation
	return strings.ToLower(name) == name && !strings.Contains(name, " ")
}

func (sv *SchemaValidator) isValidKubernetesLabel(key, value string) bool {
	// Simplified validation - in practice, use kubernetes validation
	return len(key) <= 63 && len(value) <= 63
}

func (sv *SchemaValidator) isValidMode(mode string, validModes []string) bool {
	for _, validMode := range validModes {
		if mode == validMode {
			return true
		}
	}
	return false
}

func (sv *SchemaValidator) isValidVersion(version string) bool {
	// Simplified version validation - in practice, use semantic versioning
	return len(version) > 0 && (strings.HasPrefix(version, "v") || strings.Contains(version, "."))
}

func (sv *SchemaValidator) isValidDiskPath(path string) bool {
	// Simplified disk path validation
	return strings.HasPrefix(path, "/dev/") || strings.HasPrefix(path, "/")
}

func (sv *SchemaValidator) isValidHostname(hostname string) bool {
	// Simplified hostname validation
	return len(hostname) > 0 && len(hostname) <= 253 && !strings.Contains(hostname, " ")
}

func (sv *SchemaValidator) isValidNetworkInterface(iface string) bool {
	// Simplified network interface validation
	return len(iface) > 0 && len(iface) <= 15
}

func (sv *SchemaValidator) isValidIPAddress(ip string) bool {
	// Simplified IP address validation
	return strings.Count(ip, ".") == 3 && len(ip) >= 7 && len(ip) <= 15
}