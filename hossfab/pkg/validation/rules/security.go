package rules

import (
	"context"
	"fmt"
	"strings"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
	"github.com/sirupsen/logrus"
)

// SecurityValidator validates security requirements
type SecurityValidator struct {
	errorHandler *errors.ErrorHandler
}

// NewSecurityValidator creates a new security validator
func NewSecurityValidator() *SecurityValidator {
	return &SecurityValidator{
		errorHandler: errors.NewErrorHandler(),
	}
}

// Validate validates security requirements
func (sv *SecurityValidator) Validate(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
	}

	// Validate general security requirements
	if err := sv.validateGeneralSecurity(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate general security: %w", err)
	}

	// Validate authentication security
	if err := sv.validateAuthenticationSecurity(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate authentication security: %w", err)
	}

	// Validate network security
	if err := sv.validateNetworkSecurity(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate network security: %w", err)
	}

	// Validate storage security
	if err := sv.validateStorageSecurity(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate storage security: %w", err)
	}

	// Validate component security
	if err := sv.validateComponentSecurity(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate component security: %w", err)
	}

	// Validate enterprise security if requested
	if opts.Enterprise {
		if err := sv.validateEnterpriseSecurity(config, result); err != nil {
			return nil, fmt.Errorf("failed to validate enterprise security: %w", err)
		}
	}

	logrus.WithFields(logrus.Fields{
		"valid":        result.Valid,
		"errors":       len(result.Errors),
		"warnings":     len(result.Warnings),
		"suggestions":  len(result.Suggestions),
		"enterprise":   opts.Enterprise,
	}).Debug("Security validation completed")

	return result, nil
}

// validateGeneralSecurity validates general security requirements
func (sv *SecurityValidator) validateGeneralSecurity(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			if err := sv.validateControlNodeSecurity(document, i, result); err != nil {
				return fmt.Errorf("failed to validate control node security: %w", err)
			}
		}
	}

	return nil
}

// validateControlNodeSecurity validates control node security
func (sv *SecurityValidator) validateControlNodeSecurity(document config.Document, docIndex int, result *ValidationResult) error {
	if security, exists := document.Spec["security"]; exists {
		if securityMap, ok := security.(map[string]interface{}); ok {
			// Validate secure boot
			if secureBoot, exists := securityMap["secureBoot"]; exists {
				if secureBootBool, ok := secureBoot.(bool); ok {
					if !secureBootBool {
						warning := sv.errorHandler.CreateWarning(
							"security.secure_boot_disabled",
							fmt.Sprintf("documents[%d].spec.security.secureBoot", docIndex),
							"Secure boot is disabled, which may reduce security",
						)
						result.Warnings = append(result.Warnings, warning)
					}
				}
			} else {
				warning := sv.errorHandler.CreateWarning(
					"security.secure_boot_not_configured",
					fmt.Sprintf("documents[%d].spec.security.secureBoot", docIndex),
					"Secure boot is not configured",
				)
				result.Warnings = append(result.Warnings, warning)
			}

			// Validate TPM requirement
			if tpmRequired, exists := securityMap["tpmRequired"]; exists {
				if tpmBool, ok := tpmRequired.(bool); ok {
					if !tpmBool {
						warning := sv.errorHandler.CreateWarning(
							"security.tpm_not_required",
							fmt.Sprintf("documents[%d].spec.security.tpmRequired", docIndex),
							"TPM is not required, which may reduce security",
						)
						result.Warnings = append(result.Warnings, warning)
					}
				}
			}

			// Validate FIPS mode
			if fipsMode, exists := securityMap["fipsMode"]; exists {
				if fipsBool, ok := fipsMode.(bool); ok {
					if !fipsBool {
						warning := sv.errorHandler.CreateWarning(
							"security.fips_mode_disabled",
							fmt.Sprintf("documents[%d].spec.security.fipsMode", docIndex),
							"FIPS mode is disabled, which may not meet compliance requirements",
						)
						result.Warnings = append(result.Warnings, warning)
					}
				}
			}
		}
	} else {
		warning := sv.errorHandler.CreateWarning(
			"security.no_security_configuration",
			fmt.Sprintf("documents[%d].spec.security", docIndex),
			"No security configuration found",
		)
		result.Warnings = append(result.Warnings, warning)
	}

	return nil
}

// validateAuthenticationSecurity validates authentication security
func (sv *SecurityValidator) validateAuthenticationSecurity(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSEnterpriseConfig" {
			if err := sv.validateEnterpriseAuthSecurity(document, i, result); err != nil {
				return fmt.Errorf("failed to validate enterprise auth security: %w", err)
			}
		}
	}

	return nil
}

// validateEnterpriseAuthSecurity validates enterprise authentication security
func (sv *SecurityValidator) validateEnterpriseAuthSecurity(document config.Document, docIndex int, result *ValidationResult) error {
	if auth, exists := document.Spec["authentication"]; exists {
		if authMap, ok := auth.(map[string]interface{}); ok {
			// Validate authentication provider
			if provider, exists := authMap["provider"]; exists {
				if providerStr, ok := provider.(string); ok {
					if err := sv.validateAuthProvider(providerStr, authMap, docIndex, result); err != nil {
						return fmt.Errorf("failed to validate auth provider: %w", err)
					}
				}
			}

			// Validate MFA configuration
			if mfa, exists := authMap["mfa"]; exists {
				if mfaMap, ok := mfa.(map[string]interface{}); ok {
					if err := sv.validateMFAConfiguration(mfaMap, docIndex, result); err != nil {
						return fmt.Errorf("failed to validate MFA configuration: %w", err)
					}
				}
			} else {
				warning := sv.errorHandler.CreateWarning(
					"security.mfa_not_configured",
					fmt.Sprintf("documents[%d].spec.authentication.mfa", docIndex),
					"Multi-factor authentication is not configured",
				)
				result.Warnings = append(result.Warnings, warning)
			}
		}
	}

	return nil
}

// validateAuthProvider validates authentication provider security
func (sv *SecurityValidator) validateAuthProvider(provider string, authMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	switch provider {
	case "ldap":
		return sv.validateLDAPSecurity(authMap, docIndex, result)
	case "saml":
		return sv.validateSAMLSecurity(authMap, docIndex, result)
	case "oidc":
		return sv.validateOIDCSecurity(authMap, docIndex, result)
	default:
		warning := sv.errorHandler.CreateWarning(
			"security.unknown_auth_provider",
			fmt.Sprintf("documents[%d].spec.authentication.provider", docIndex),
			"Unknown authentication provider '%s'",
			provider,
		)
		result.Warnings = append(result.Warnings, warning)
	}

	return nil
}

// validateLDAPSecurity validates LDAP security configuration
func (sv *SecurityValidator) validateLDAPSecurity(authMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	if ldap, exists := authMap["ldap"]; exists {
		if ldapMap, ok := ldap.(map[string]interface{}); ok {
			// Validate LDAP servers
			if servers, exists := ldapMap["servers"]; exists {
				if serversArray, ok := servers.([]interface{}); ok {
					for i, server := range serversArray {
						if serverMap, ok := server.(map[string]interface{}); ok {
							if err := sv.validateLDAPServerSecurity(serverMap, docIndex, i, result); err != nil {
								return fmt.Errorf("failed to validate LDAP server %d security: %w", i, err)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// validateLDAPServerSecurity validates LDAP server security
func (sv *SecurityValidator) validateLDAPServerSecurity(serverMap map[string]interface{}, docIndex, serverIndex int, result *ValidationResult) error {
	// Validate TLS usage
	if useTLS, exists := serverMap["use_tls"]; exists {
		if useTLSBool, ok := useTLS.(bool); ok {
			if !useTLSBool {
				err := sv.errorHandler.CreateError(
					"security.ldap_no_tls",
					fmt.Sprintf("documents[%d].spec.authentication.ldap.servers[%d].use_tls", docIndex, serverIndex),
					"LDAP server is not using TLS encryption",
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	} else {
		err := sv.errorHandler.CreateError(
			"security.ldap_tls_not_configured",
			fmt.Sprintf("documents[%d].spec.authentication.ldap.servers[%d].use_tls", docIndex, serverIndex),
			"LDAP server TLS configuration is missing",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Validate TLS configuration
	if tlsConfig, exists := serverMap["tls_config"]; exists {
		if tlsConfigMap, ok := tlsConfig.(map[string]interface{}); ok {
			if verifyPeer, exists := tlsConfigMap["verify_peer"]; exists {
				if verifyPeerBool, ok := verifyPeer.(bool); ok {
					if !verifyPeerBool {
						warning := sv.errorHandler.CreateWarning(
							"security.ldap_no_peer_verification",
							fmt.Sprintf("documents[%d].spec.authentication.ldap.servers[%d].tls_config.verify_peer", docIndex, serverIndex),
							"LDAP server is not verifying peer certificates",
						)
						result.Warnings = append(result.Warnings, warning)
					}
				}
			}
		}
	}

	return nil
}

// validateSAMLSecurity validates SAML security configuration
func (sv *SecurityValidator) validateSAMLSecurity(authMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	if saml, exists := authMap["saml"]; exists {
		if samlMap, ok := saml.(map[string]interface{}); ok {
			// Validate IDP configuration
			if idp, exists := samlMap["idp"]; exists {
				if idpMap, ok := idp.(map[string]interface{}); ok {
					// Validate certificate
					if certificate, exists := idpMap["certificate"]; exists {
						if certStr, ok := certificate.(string); ok {
							if err := sv.validateCertificate(certStr, docIndex, "saml.idp.certificate", result); err != nil {
								return fmt.Errorf("failed to validate SAML IDP certificate: %w", err)
							}
						}
					}

					// Validate SSO URL
					if ssoURL, exists := idpMap["sso_url"]; exists {
						if ssoURLStr, ok := ssoURL.(string); ok {
							if !strings.HasPrefix(ssoURLStr, "https://") {
								err := sv.errorHandler.CreateError(
									"security.saml_insecure_sso_url",
									fmt.Sprintf("documents[%d].spec.authentication.saml.idp.sso_url", docIndex),
									"SAML SSO URL should use HTTPS",
								)
								result.Errors = append(result.Errors, err)
								result.Valid = false
							}
						}
					}
				}
			}

			// Validate SP configuration
			if sp, exists := samlMap["sp"]; exists {
				if spMap, ok := sp.(map[string]interface{}); ok {
					// Validate SP certificate and private key
					if certificate, exists := spMap["certificate"]; exists {
						if certStr, ok := certificate.(string); ok {
							if err := sv.validateCertificate(certStr, docIndex, "saml.sp.certificate", result); err != nil {
								return fmt.Errorf("failed to validate SAML SP certificate: %w", err)
							}
						}
					}

					if privateKey, exists := spMap["private_key"]; exists {
						if keyStr, ok := privateKey.(string); ok {
							if err := sv.validatePrivateKey(keyStr, docIndex, "saml.sp.private_key", result); err != nil {
								return fmt.Errorf("failed to validate SAML SP private key: %w", err)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// validateOIDCSecurity validates OIDC security configuration
func (sv *SecurityValidator) validateOIDCSecurity(authMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	if oidc, exists := authMap["oidc"]; exists {
		if oidcMap, ok := oidc.(map[string]interface{}); ok {
			// Validate issuer URL
			if issuerURL, exists := oidcMap["issuer_url"]; exists {
				if issuerURLStr, ok := issuerURL.(string); ok {
					if !strings.HasPrefix(issuerURLStr, "https://") {
						err := sv.errorHandler.CreateError(
							"security.oidc_insecure_issuer_url",
							fmt.Sprintf("documents[%d].spec.authentication.oidc.issuer_url", docIndex),
							"OIDC issuer URL should use HTTPS",
						)
						result.Errors = append(result.Errors, err)
						result.Valid = false
					}
				}
			}

			// Validate client secret
			if clientSecret, exists := oidcMap["client_secret"]; exists {
				if secretStr, ok := clientSecret.(string); ok {
					if err := sv.validateClientSecret(secretStr, docIndex, result); err != nil {
						return fmt.Errorf("failed to validate OIDC client secret: %w", err)
					}
				}
			}
		}
	}

	return nil
}

// validateMFAConfiguration validates MFA configuration
func (sv *SecurityValidator) validateMFAConfiguration(mfaMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	// Validate MFA is enabled
	if enabled, exists := mfaMap["enabled"]; exists {
		if enabledBool, ok := enabled.(bool); ok {
			if !enabledBool {
				warning := sv.errorHandler.CreateWarning(
					"security.mfa_disabled",
					fmt.Sprintf("documents[%d].spec.authentication.mfa.enabled", docIndex),
					"Multi-factor authentication is disabled",
				)
				result.Warnings = append(result.Warnings, warning)
			}
		}
	}

	// Validate MFA providers
	if providers, exists := mfaMap["providers"]; exists {
		if providersArray, ok := providers.([]interface{}); ok {
			if len(providersArray) == 0 {
				warning := sv.errorHandler.CreateWarning(
					"security.no_mfa_providers",
					fmt.Sprintf("documents[%d].spec.authentication.mfa.providers", docIndex),
					"No MFA providers configured",
				)
				result.Warnings = append(result.Warnings, warning)
			} else {
				for i, provider := range providersArray {
					if providerMap, ok := provider.(map[string]interface{}); ok {
						if err := sv.validateMFAProvider(providerMap, docIndex, i, result); err != nil {
							return fmt.Errorf("failed to validate MFA provider %d: %w", i, err)
						}
					}
				}
			}
		}
	}

	return nil
}

// validateMFAProvider validates MFA provider
func (sv *SecurityValidator) validateMFAProvider(providerMap map[string]interface{}, docIndex, providerIndex int, result *ValidationResult) error {
	// Validate provider type
	if providerType, exists := providerMap["type"]; exists {
		if typeStr, ok := providerType.(string); ok {
			validTypes := []string{"totp", "webauthn", "sms", "email"}
			if !sv.isValidMFAType(typeStr, validTypes) {
				err := sv.errorHandler.CreateError(
					"security.invalid_mfa_type",
					fmt.Sprintf("documents[%d].spec.authentication.mfa.providers[%d].type", docIndex, providerIndex),
					"Invalid MFA provider type '%s'",
					typeStr,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}

	return nil
}

// validateNetworkSecurity validates network security
func (sv *SecurityValidator) validateNetworkSecurity(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			if networking, exists := document.Spec["networking"]; exists {
				if networkingMap, ok := networking.(map[string]interface{}); ok {
					if err := sv.validateNetworkingSecurityConfig(networkingMap, i, result); err != nil {
						return fmt.Errorf("failed to validate networking security config: %w", err)
					}
				}
			}
		}
	}

	return nil
}

// validateNetworkingSecurityConfig validates networking security configuration
func (sv *SecurityValidator) validateNetworkingSecurityConfig(networkingMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	// Validate firewall configuration
	if firewall, exists := networkingMap["firewall"]; exists {
		if firewallMap, ok := firewall.(map[string]interface{}); ok {
			if enabled, exists := firewallMap["enabled"]; exists {
				if enabledBool, ok := enabled.(bool); ok {
					if !enabledBool {
						warning := sv.errorHandler.CreateWarning(
							"security.firewall_disabled",
							fmt.Sprintf("documents[%d].spec.networking.firewall.enabled", docIndex),
							"Firewall is disabled",
						)
						result.Warnings = append(result.Warnings, warning)
					}
				}
			}
		}
	} else {
		warning := sv.errorHandler.CreateWarning(
			"security.no_firewall_configuration",
			fmt.Sprintf("documents[%d].spec.networking.firewall", docIndex),
			"No firewall configuration found",
		)
		result.Warnings = append(result.Warnings, warning)
	}

	return nil
}

// validateStorageSecurity validates storage security
func (sv *SecurityValidator) validateStorageSecurity(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			if storage, exists := document.Spec["storage"]; exists {
				if storageMap, ok := storage.(map[string]interface{}); ok {
					if err := sv.validateStorageSecurityConfig(storageMap, i, result); err != nil {
						return fmt.Errorf("failed to validate storage security config: %w", err)
					}
				}
			}
		}
	}

	return nil
}

// validateStorageSecurityConfig validates storage security configuration
func (sv *SecurityValidator) validateStorageSecurityConfig(storageMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	// Validate encryption
	if encryption, exists := storageMap["encryption"]; exists {
		if encryptionBool, ok := encryption.(bool); ok {
			if !encryptionBool {
				err := sv.errorHandler.CreateError(
					"security.storage_encryption_disabled",
					fmt.Sprintf("documents[%d].spec.storage.encryption", docIndex),
					"Storage encryption is disabled",
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	} else {
		err := sv.errorHandler.CreateError(
			"security.no_storage_encryption",
			fmt.Sprintf("documents[%d].spec.storage.encryption", docIndex),
			"Storage encryption is not configured",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// validateComponentSecurity validates component security
func (sv *SecurityValidator) validateComponentSecurity(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if components, exists := document.Spec["components"]; exists {
				if componentsMap, ok := components.(map[string]interface{}); ok {
					for componentName, componentConfig := range componentsMap {
						if configMap, ok := componentConfig.(map[string]interface{}); ok {
							if err := sv.validateComponentSecurityConfig(componentName, configMap, i, result); err != nil {
								return fmt.Errorf("failed to validate component %s security: %w", componentName, err)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// validateComponentSecurityConfig validates component security configuration
func (sv *SecurityValidator) validateComponentSecurityConfig(componentName string, configMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	// Check if component is enabled
	if enabled, exists := configMap["enabled"]; exists {
		if enabledBool, ok := enabled.(bool); ok && enabledBool {
			// Validate security context if present
			if securityContext, exists := configMap["security_context"]; exists {
				if securityContextMap, ok := securityContext.(map[string]interface{}); ok {
					if err := sv.validateSecurityContext(componentName, securityContextMap, docIndex, result); err != nil {
						return fmt.Errorf("failed to validate security context: %w", err)
					}
				}
			}
		}
	}

	return nil
}

// validateSecurityContext validates security context
func (sv *SecurityValidator) validateSecurityContext(componentName string, securityContextMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	// Validate run as non-root
	if runAsUser, exists := securityContextMap["run_as_user"]; exists {
		if userID, ok := runAsUser.(int); ok {
			if userID == 0 {
				warning := sv.errorHandler.CreateWarning(
					"security.component_running_as_root",
					fmt.Sprintf("documents[%d].spec.components.%s.security_context.run_as_user", docIndex, componentName),
					"Component '%s' is running as root user",
					componentName,
				)
				result.Warnings = append(result.Warnings, warning)
			}
		}
	}

	// Validate read-only root filesystem
	if readOnlyRootFS, exists := securityContextMap["read_only_root_fs"]; exists {
		if readOnlyBool, ok := readOnlyRootFS.(bool); ok {
			if !readOnlyBool {
				warning := sv.errorHandler.CreateWarning(
					"security.component_writable_root_fs",
					fmt.Sprintf("documents[%d].spec.components.%s.security_context.read_only_root_fs", docIndex, componentName),
					"Component '%s' has writable root filesystem",
					componentName,
				)
				result.Warnings = append(result.Warnings, warning)
			}
		}
	}

	// Validate privilege escalation
	if allowPrivilegeEscalation, exists := securityContextMap["allow_privilege_escalation"]; exists {
		if escalationBool, ok := allowPrivilegeEscalation.(bool); ok {
			if escalationBool {
				warning := sv.errorHandler.CreateWarning(
					"security.component_privilege_escalation",
					fmt.Sprintf("documents[%d].spec.components.%s.security_context.allow_privilege_escalation", docIndex, componentName),
					"Component '%s' allows privilege escalation",
					componentName,
				)
				result.Warnings = append(result.Warnings, warning)
			}
		}
	}

	return nil
}

// validateEnterpriseSecurity validates enterprise security requirements
func (sv *SecurityValidator) validateEnterpriseSecurity(config *config.HOSSConfiguration, result *ValidationResult) error {
	// Validate enterprise-specific security requirements
	hasAuthentication := false
	hasEncryption := false
	hasMonitoring := false

	for _, document := range config.Documents {
		if document.Kind == "HOSSEnterpriseConfig" {
			if auth, exists := document.Spec["authentication"]; exists && auth != nil {
				hasAuthentication = true
			}

			if security, exists := document.Spec["security"]; exists {
				if securityMap, ok := security.(map[string]interface{}); ok {
					if encryption, exists := securityMap["encryption"]; exists {
						if encryptionBool, ok := encryption.(bool); ok && encryptionBool {
							hasEncryption = true
						}
					}
				}
			}

			if monitoring, exists := document.Spec["monitoring"]; exists && monitoring != nil {
				hasMonitoring = true
			}
		}
	}

	// Check enterprise requirements
	if !hasAuthentication {
		err := sv.errorHandler.CreateError(
			"security.enterprise_no_authentication",
			"authentication",
			"Enterprise deployment requires authentication configuration",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	if !hasEncryption {
		err := sv.errorHandler.CreateError(
			"security.enterprise_no_encryption",
			"encryption",
			"Enterprise deployment requires encryption configuration",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	if !hasMonitoring {
		warning := sv.errorHandler.CreateWarning(
			"security.enterprise_no_monitoring",
			"monitoring",
			"Enterprise deployment should have monitoring configuration",
		)
		result.Warnings = append(result.Warnings, warning)
	}

	return nil
}

// Helper validation functions

func (sv *SecurityValidator) validateCertificate(certificate string, docIndex int, path string, result *ValidationResult) error {
	// Simplified certificate validation
	if !strings.Contains(certificate, "BEGIN CERTIFICATE") {
		err := sv.errorHandler.CreateError(
			"security.invalid_certificate",
			fmt.Sprintf("documents[%d].spec.authentication.%s", docIndex, path),
			"Invalid certificate format",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

func (sv *SecurityValidator) validatePrivateKey(privateKey string, docIndex int, path string, result *ValidationResult) error {
	// Simplified private key validation
	if !strings.Contains(privateKey, "BEGIN PRIVATE KEY") && !strings.Contains(privateKey, "BEGIN RSA PRIVATE KEY") {
		err := sv.errorHandler.CreateError(
			"security.invalid_private_key",
			fmt.Sprintf("documents[%d].spec.authentication.%s", docIndex, path),
			"Invalid private key format",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

func (sv *SecurityValidator) validateClientSecret(clientSecret string, docIndex int, result *ValidationResult) error {
	// Validate client secret strength
	if len(clientSecret) < 32 {
		warning := sv.errorHandler.CreateWarning(
			"security.weak_client_secret",
			fmt.Sprintf("documents[%d].spec.authentication.oidc.client_secret", docIndex),
			"Client secret may be too weak (less than 32 characters)",
		)
		result.Warnings = append(result.Warnings, warning)
	}

	return nil
}

func (sv *SecurityValidator) isValidMFAType(mfaType string, validTypes []string) bool {
	for _, validType := range validTypes {
		if mfaType == validType {
			return true
		}
	}
	return false
}