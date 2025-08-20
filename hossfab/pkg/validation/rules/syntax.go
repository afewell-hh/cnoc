package rules

import (
	"context"
	"fmt"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

// SyntaxValidator validates YAML syntax and structure
type SyntaxValidator struct {
	errorHandler *errors.ErrorHandler
}

// NewSyntaxValidator creates a new syntax validator
func NewSyntaxValidator() *SyntaxValidator {
	return &SyntaxValidator{
		errorHandler: errors.NewErrorHandler(),
	}
}

// Validate validates YAML syntax and basic structure
func (sv *SyntaxValidator) Validate(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
	}

	// Validate basic structure
	if err := sv.validateBasicStructure(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate basic structure: %w", err)
	}

	// Validate each document
	for i, document := range config.Documents {
		if err := sv.validateDocument(document, i, result); err != nil {
			return nil, fmt.Errorf("failed to validate document %d: %w", i, err)
		}
	}

	// Validate cross-document references
	if err := sv.validateCrossReferences(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate cross-references: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"valid":        result.Valid,
		"errors":       len(result.Errors),
		"warnings":     len(result.Warnings),
		"suggestions":  len(result.Suggestions),
		"documents":    len(config.Documents),
	}).Debug("Syntax validation completed")

	return result, nil
}

// validateBasicStructure validates the basic structure of the configuration
func (sv *SyntaxValidator) validateBasicStructure(config *config.HOSSConfiguration, result *ValidationResult) error {
	if config == nil {
		err := sv.errorHandler.CreateError(
			"syntax.null_configuration",
			"",
			"Configuration is null",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	if len(config.Documents) == 0 {
		err := sv.errorHandler.CreateError(
			"syntax.empty_configuration",
			"documents",
			"Configuration must contain at least one document",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	return nil
}

// validateDocument validates a single document
func (sv *SyntaxValidator) validateDocument(document config.Document, index int, result *ValidationResult) error {
	// Validate required fields
	if document.APIVersion == "" {
		err := sv.errorHandler.CreateError(
			"syntax.missing_api_version",
			fmt.Sprintf("documents[%d].apiVersion", index),
			"Required field 'apiVersion' is missing",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	if document.Kind == "" {
		err := sv.errorHandler.CreateError(
			"syntax.missing_kind",
			fmt.Sprintf("documents[%d].kind", index),
			"Required field 'kind' is missing",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Validate metadata
	if err := sv.validateMetadata(document.Metadata, index, result); err != nil {
		return fmt.Errorf("failed to validate metadata: %w", err)
	}

	// Validate spec
	if err := sv.validateSpec(document.Spec, document.Kind, index, result); err != nil {
		return fmt.Errorf("failed to validate spec: %w", err)
	}

	// Validate document structure
	if err := sv.validateDocumentStructure(document, index, result); err != nil {
		return fmt.Errorf("failed to validate document structure: %w", err)
	}

	return nil
}

// validateMetadata validates document metadata
func (sv *SyntaxValidator) validateMetadata(metadata config.Metadata, index int, result *ValidationResult) error {
	if metadata.Name == "" {
		err := sv.errorHandler.CreateError(
			"syntax.missing_metadata_name",
			fmt.Sprintf("documents[%d].metadata.name", index),
			"Required field 'metadata.name' is missing",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	if metadata.Namespace == "" {
		err := sv.errorHandler.CreateError(
			"syntax.missing_metadata_namespace",
			fmt.Sprintf("documents[%d].metadata.namespace", index),
			"Required field 'metadata.namespace' is missing",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Validate name format
	if metadata.Name != "" && !sv.isValidName(metadata.Name) {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_name_format",
			fmt.Sprintf("documents[%d].metadata.name", index),
			"Invalid name format '%s'. Names must be lowercase alphanumeric with hyphens",
			metadata.Name,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Validate namespace format
	if metadata.Namespace != "" && !sv.isValidName(metadata.Namespace) {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_namespace_format",
			fmt.Sprintf("documents[%d].metadata.namespace", index),
			"Invalid namespace format '%s'. Namespaces must be lowercase alphanumeric with hyphens",
			metadata.Namespace,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validateSpec validates document spec
func (sv *SyntaxValidator) validateSpec(spec map[string]interface{}, kind string, index int, result *ValidationResult) error {
	if spec == nil {
		err := sv.errorHandler.CreateError(
			"syntax.missing_spec",
			fmt.Sprintf("documents[%d].spec", index),
			"Required field 'spec' is missing",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	if len(spec) == 0 {
		warning := sv.errorHandler.CreateWarning(
			"syntax.empty_spec",
			fmt.Sprintf("documents[%d].spec", index),
			"Document spec is empty",
		)
		result.Warnings = append(result.Warnings, warning)
	}

	// Validate spec structure based on kind
	switch kind {
	case "HOSSConfiguration":
		return sv.validateHOSSConfigurationSpec(spec, index, result)
	case "HOSSControlNode":
		return sv.validateHOSSControlNodeSpec(spec, index, result)
	case "HOSSEnterpriseConfig":
		return sv.validateHOSSEnterpriseConfigSpec(spec, index, result)
	}

	return nil
}

// validateHOSSConfigurationSpec validates HOSS configuration spec
func (sv *SyntaxValidator) validateHOSSConfigurationSpec(spec map[string]interface{}, index int, result *ValidationResult) error {
	// Check required fields
	requiredFields := []string{"mode", "version"}
	for _, field := range requiredFields {
		if _, exists := spec[field]; !exists {
			err := sv.errorHandler.CreateError(
				"syntax.missing_required_field",
				fmt.Sprintf("documents[%d].spec.%s", index, field),
				"Required field '%s' is missing from HOSSConfiguration spec",
				field,
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		}
	}

	// Validate components structure
	if components, exists := spec["components"]; exists {
		if componentsMap, ok := components.(map[string]interface{}); ok {
			for componentName, componentConfig := range componentsMap {
				if err := sv.validateComponentConfig(componentConfig, componentName, index, result); err != nil {
					return fmt.Errorf("failed to validate component %s: %w", componentName, err)
				}
			}
		} else {
			err := sv.errorHandler.CreateError(
				"syntax.invalid_components_structure",
				fmt.Sprintf("documents[%d].spec.components", index),
				"Components must be a map of component configurations",
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		}
	}

	return nil
}

// validateHOSSControlNodeSpec validates HOSS control node spec
func (sv *SyntaxValidator) validateHOSSControlNodeSpec(spec map[string]interface{}, index int, result *ValidationResult) error {
	// Check required fields
	requiredFields := []string{"bootstrap", "networking"}
	for _, field := range requiredFields {
		if _, exists := spec[field]; !exists {
			err := sv.errorHandler.CreateError(
				"syntax.missing_required_field",
				fmt.Sprintf("documents[%d].spec.%s", index, field),
				"Required field '%s' is missing from HOSSControlNode spec",
				field,
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		}
	}

	// Validate bootstrap structure
	if bootstrap, exists := spec["bootstrap"]; exists {
		if err := sv.validateBootstrapStructure(bootstrap, index, result); err != nil {
			return fmt.Errorf("failed to validate bootstrap structure: %w", err)
		}
	}

	// Validate networking structure
	if networking, exists := spec["networking"]; exists {
		if err := sv.validateNetworkingStructure(networking, index, result); err != nil {
			return fmt.Errorf("failed to validate networking structure: %w", err)
		}
	}

	return nil
}

// validateHOSSEnterpriseConfigSpec validates HOSS enterprise config spec
func (sv *SyntaxValidator) validateHOSSEnterpriseConfigSpec(spec map[string]interface{}, index int, result *ValidationResult) error {
	// Enterprise config has no required fields, but validate structure if present
	if auth, exists := spec["authentication"]; exists {
		if err := sv.validateAuthenticationStructure(auth, index, result); err != nil {
			return fmt.Errorf("failed to validate authentication structure: %w", err)
		}
	}

	if security, exists := spec["security"]; exists {
		if err := sv.validateSecurityStructure(security, index, result); err != nil {
			return fmt.Errorf("failed to validate security structure: %w", err)
		}
	}

	return nil
}

// validateComponentConfig validates component configuration structure
func (sv *SyntaxValidator) validateComponentConfig(config interface{}, componentName string, index int, result *ValidationResult) error {
	configMap, ok := config.(map[string]interface{})
	if !ok {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_component_structure",
			fmt.Sprintf("documents[%d].spec.components.%s", index, componentName),
			"Component configuration must be a map",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Check required fields
	if _, exists := configMap["enabled"]; !exists {
		err := sv.errorHandler.CreateError(
			"syntax.missing_component_enabled",
			fmt.Sprintf("documents[%d].spec.components.%s.enabled", index, componentName),
			"Required field 'enabled' is missing from component configuration",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validateBootstrapStructure validates bootstrap structure
func (sv *SyntaxValidator) validateBootstrapStructure(bootstrap interface{}, index int, result *ValidationResult) error {
	bootstrapMap, ok := bootstrap.(map[string]interface{})
	if !ok {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_bootstrap_structure",
			fmt.Sprintf("documents[%d].spec.bootstrap", index),
			"Bootstrap configuration must be a map",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Check required fields
	if _, exists := bootstrapMap["disk"]; !exists {
		err := sv.errorHandler.CreateError(
			"syntax.missing_bootstrap_disk",
			fmt.Sprintf("documents[%d].spec.bootstrap.disk", index),
			"Required field 'disk' is missing from bootstrap configuration",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validateNetworkingStructure validates networking structure
func (sv *SyntaxValidator) validateNetworkingStructure(networking interface{}, index int, result *ValidationResult) error {
	networkingMap, ok := networking.(map[string]interface{})
	if !ok {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_networking_structure",
			fmt.Sprintf("documents[%d].spec.networking", index),
			"Networking configuration must be a map",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Check required fields
	if _, exists := networkingMap["management"]; !exists {
		err := sv.errorHandler.CreateError(
			"syntax.missing_networking_management",
			fmt.Sprintf("documents[%d].spec.networking.management", index),
			"Required field 'management' is missing from networking configuration",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validateAuthenticationStructure validates authentication structure
func (sv *SyntaxValidator) validateAuthenticationStructure(auth interface{}, index int, result *ValidationResult) error {
	authMap, ok := auth.(map[string]interface{})
	if !ok {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_authentication_structure",
			fmt.Sprintf("documents[%d].spec.authentication", index),
			"Authentication configuration must be a map",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Validate provider-specific structures
	if provider, exists := authMap["provider"]; exists {
		if providerStr, ok := provider.(string); ok {
			switch providerStr {
			case "ldap":
				if ldap, exists := authMap["ldap"]; exists {
					if err := sv.validateLDAPStructure(ldap, index, result); err != nil {
						return fmt.Errorf("failed to validate LDAP structure: %w", err)
					}
				}
			case "saml":
				if saml, exists := authMap["saml"]; exists {
					if err := sv.validateSAMLStructure(saml, index, result); err != nil {
						return fmt.Errorf("failed to validate SAML structure: %w", err)
					}
				}
			case "oidc":
				if oidc, exists := authMap["oidc"]; exists {
					if err := sv.validateOIDCStructure(oidc, index, result); err != nil {
						return fmt.Errorf("failed to validate OIDC structure: %w", err)
					}
				}
			}
		}
	}

	return nil
}

// validateSecurityStructure validates security structure
func (sv *SyntaxValidator) validateSecurityStructure(security interface{}, index int, result *ValidationResult) error {
	securityMap, ok := security.(map[string]interface{})
	if !ok {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_security_structure",
			fmt.Sprintf("documents[%d].spec.security", index),
			"Security configuration must be a map",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Validate boolean fields
	boolFields := []string{"secureBoot", "tpmRequired", "fipsMode"}
	for _, field := range boolFields {
		if value, exists := securityMap[field]; exists {
			if _, ok := value.(bool); !ok {
				err := sv.errorHandler.CreateError(
					"syntax.invalid_security_boolean",
					fmt.Sprintf("documents[%d].spec.security.%s", index, field),
					"Security field '%s' must be a boolean",
					field,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}

	return nil
}

// validateLDAPStructure validates LDAP structure
func (sv *SyntaxValidator) validateLDAPStructure(ldap interface{}, index int, result *ValidationResult) error {
	ldapMap, ok := ldap.(map[string]interface{})
	if !ok {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_ldap_structure",
			fmt.Sprintf("documents[%d].spec.authentication.ldap", index),
			"LDAP configuration must be a map",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Validate servers array
	if servers, exists := ldapMap["servers"]; exists {
		if serversArray, ok := servers.([]interface{}); ok {
			for i, server := range serversArray {
				if err := sv.validateLDAPServerStructure(server, index, i, result); err != nil {
					return fmt.Errorf("failed to validate LDAP server %d: %w", i, err)
				}
			}
		} else {
			err := sv.errorHandler.CreateError(
				"syntax.invalid_ldap_servers",
				fmt.Sprintf("documents[%d].spec.authentication.ldap.servers", index),
				"LDAP servers must be an array",
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		}
	}

	return nil
}

// validateSAMLStructure validates SAML structure
func (sv *SyntaxValidator) validateSAMLStructure(saml interface{}, index int, result *ValidationResult) error {
	samlMap, ok := saml.(map[string]interface{})
	if !ok {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_saml_structure",
			fmt.Sprintf("documents[%d].spec.authentication.saml", index),
			"SAML configuration must be a map",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Validate IDP structure
	if idp, exists := samlMap["idp"]; exists {
		if idpMap, ok := idp.(map[string]interface{}); ok {
			requiredFields := []string{"entityID", "ssoURL", "certificate"}
			for _, field := range requiredFields {
				if _, exists := idpMap[field]; !exists {
					err := sv.errorHandler.CreateError(
						"syntax.missing_saml_idp_field",
						fmt.Sprintf("documents[%d].spec.authentication.saml.idp.%s", index, field),
						"Required SAML IDP field '%s' is missing",
						field,
					)
					result.Errors = append(result.Errors, err)
					result.Valid = false
				}
			}
		}
	}

	return nil
}

// validateOIDCStructure validates OIDC structure
func (sv *SyntaxValidator) validateOIDCStructure(oidc interface{}, index int, result *ValidationResult) error {
	oidcMap, ok := oidc.(map[string]interface{})
	if !ok {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_oidc_structure",
			fmt.Sprintf("documents[%d].spec.authentication.oidc", index),
			"OIDC configuration must be a map",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Validate required fields
	requiredFields := []string{"issuerURL", "clientID", "clientSecret"}
	for _, field := range requiredFields {
		if _, exists := oidcMap[field]; !exists {
			err := sv.errorHandler.CreateError(
				"syntax.missing_oidc_field",
				fmt.Sprintf("documents[%d].spec.authentication.oidc.%s", index, field),
				"Required OIDC field '%s' is missing",
				field,
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		}
	}

	return nil
}

// validateLDAPServerStructure validates LDAP server structure
func (sv *SyntaxValidator) validateLDAPServerStructure(server interface{}, docIndex, serverIndex int, result *ValidationResult) error {
	serverMap, ok := server.(map[string]interface{})
	if !ok {
		err := sv.errorHandler.CreateError(
			"syntax.invalid_ldap_server_structure",
			fmt.Sprintf("documents[%d].spec.authentication.ldap.servers[%d]", docIndex, serverIndex),
			"LDAP server must be a map",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
		return nil
	}

	// Validate required fields
	if _, exists := serverMap["host"]; !exists {
		err := sv.errorHandler.CreateError(
			"syntax.missing_ldap_server_host",
			fmt.Sprintf("documents[%d].spec.authentication.ldap.servers[%d].host", docIndex, serverIndex),
			"Required LDAP server field 'host' is missing",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validateDocumentStructure validates overall document structure
func (sv *SyntaxValidator) validateDocumentStructure(document config.Document, index int, result *ValidationResult) error {
	// Check for unexpected fields at the top level
	expectedFields := []string{"apiVersion", "kind", "metadata", "spec"}
	
	// Convert document to map for validation
	docMap := make(map[string]interface{})
	docMap["apiVersion"] = document.APIVersion
	docMap["kind"] = document.Kind
	docMap["metadata"] = document.Metadata
	docMap["spec"] = document.Spec

	// Check for unknown fields (simplified - in practice, this would be more sophisticated)
	for field := range docMap {
		found := false
		for _, expected := range expectedFields {
			if field == expected {
				found = true
				break
			}
		}
		if !found {
			warning := sv.errorHandler.CreateWarning(
				"syntax.unexpected_field",
				fmt.Sprintf("documents[%d].%s", index, field),
				"Unexpected field '%s' found in document",
				field,
			)
			result.Warnings = append(result.Warnings, warning)
		}
	}

	return nil
}

// validateCrossReferences validates cross-document references
func (sv *SyntaxValidator) validateCrossReferences(config *config.HOSSConfiguration, result *ValidationResult) error {
	// Check for duplicate names within the same namespace
	names := make(map[string]map[string]int) // namespace -> name -> document index
	
	for i, document := range config.Documents {
		namespace := document.Metadata.Namespace
		name := document.Metadata.Name
		
		if names[namespace] == nil {
			names[namespace] = make(map[string]int)
		}
		
		if existingIndex, exists := names[namespace][name]; exists {
			err := sv.errorHandler.CreateError(
				"syntax.duplicate_name",
				fmt.Sprintf("documents[%d].metadata.name", i),
				"Duplicate name '%s' found in namespace '%s' (also in document %d)",
				name, namespace, existingIndex,
			)
			result.Errors = append(result.Errors, err)
			result.Valid = false
		} else {
			names[namespace][name] = i
		}
	}

	return nil
}

// Helper validation functions
func (sv *SyntaxValidator) isValidName(name string) bool {
	if len(name) == 0 || len(name) > 63 {
		return false
	}
	
	// Check if name is lowercase and contains only alphanumeric characters and hyphens
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-') {
			return false
		}
	}
	
	// Cannot start or end with hyphen
	return name[0] != '-' && name[len(name)-1] != '-'
}

// validateYAMLSyntax validates YAML syntax (helper function)
func (sv *SyntaxValidator) validateYAMLSyntax(data []byte) error {
	var temp interface{}
	return yaml.Unmarshal(data, &temp)
}