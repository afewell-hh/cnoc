package registry

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
)

// ComplianceRegistry manages compliance frameworks and rules
type ComplianceRegistry struct {
	frameworks map[string]*ComplianceFramework
	mu         sync.RWMutex
}

// ComplianceFramework represents a compliance framework
type ComplianceFramework struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Description string            `json:"description"`
	Rules       []ComplianceRule  `json:"rules"`
	Policies    []SecurityPolicy  `json:"policies"`
	Metadata    map[string]string `json:"metadata"`
}

// ComplianceRule represents a compliance rule
type ComplianceRule struct {
	ID          string                                                                    `json:"id"`
	Name        string                                                                    `json:"name"`
	Description string                                                                    `json:"description"`
	Severity    string                                                                    `json:"severity"`
	Category    string                                                                    `json:"category"`
	Validator   func(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation `json:"-"`
	Remediation string                                                                    `json:"remediation"`
	References  []string                                                                  `json:"references"`
}

// SecurityPolicy represents a security policy
type SecurityPolicy struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Rules       []string          `json:"rules"`
	Enforcement string            `json:"enforcement"`
	Metadata    map[string]string `json:"metadata"`
}

// RuleViolation represents a compliance rule violation
type RuleViolation struct {
	RuleID      string `json:"rule_id"`
	Severity    string `json:"severity"`
	Message     string `json:"message"`
	Path        string `json:"path"`
	Remediation string `json:"remediation"`
	Reference   string `json:"reference"`
}

// ComplianceValidationResult represents the result of compliance validation
type ComplianceValidationResult struct {
	Framework   string          `json:"framework"`
	Violations  []RuleViolation `json:"violations"`
	Score       float64         `json:"score"`
	Status      string          `json:"status"`
	Summary     string          `json:"summary"`
}

// NewComplianceRegistry creates a new compliance registry
func NewComplianceRegistry() (*ComplianceRegistry, error) {
	registry := &ComplianceRegistry{
		frameworks: make(map[string]*ComplianceFramework),
	}

	// Load default compliance frameworks
	if err := registry.loadDefaultFrameworks(); err != nil {
		return nil, fmt.Errorf("failed to load default compliance frameworks: %w", err)
	}

	return registry, nil
}

// RegisterFramework registers a compliance framework
func (cr *ComplianceRegistry) RegisterFramework(framework *ComplianceFramework) error {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	if framework.ID == "" {
		return fmt.Errorf("framework ID cannot be empty")
	}

	cr.frameworks[framework.ID] = framework
	return nil
}

// GetFramework retrieves a compliance framework by ID
func (cr *ComplianceRegistry) GetFramework(id string) (*ComplianceFramework, error) {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	framework, exists := cr.frameworks[id]
	if !exists {
		return nil, fmt.Errorf("compliance framework %s not found", id)
	}

	return framework, nil
}

// ListFrameworks returns all registered compliance frameworks
func (cr *ComplianceRegistry) ListFrameworks() []*ComplianceFramework {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	frameworks := make([]*ComplianceFramework, 0, len(cr.frameworks))
	for _, framework := range cr.frameworks {
		frameworks = append(frameworks, framework)
	}

	return frameworks
}

// ValidateCompliance validates configuration against a compliance framework
func (cr *ComplianceRegistry) ValidateCompliance(ctx context.Context, frameworkID string, config *config.HOSSConfiguration) (*ComplianceValidationResult, error) {
	framework, err := cr.GetFramework(frameworkID)
	if err != nil {
		return nil, fmt.Errorf("failed to get framework: %w", err)
	}

	result := &ComplianceValidationResult{
		Framework:  frameworkID,
		Violations: []RuleViolation{},
	}

	// Execute all rules in the framework
	for _, rule := range framework.Rules {
		violations := rule.Validator(ctx, config)
		result.Violations = append(result.Violations, violations...)
	}

	// Calculate compliance score
	result.Score = cr.calculateComplianceScore(framework, result.Violations)
	result.Status = cr.determineComplianceStatus(result.Score)
	result.Summary = cr.generateComplianceSummary(result)

	return result, nil
}

// calculateComplianceScore calculates the compliance score based on violations
func (cr *ComplianceRegistry) calculateComplianceScore(framework *ComplianceFramework, violations []RuleViolation) float64 {
	if len(framework.Rules) == 0 {
		return 100.0
	}

	// Weight violations by severity
	totalWeight := 0.0
	violationWeight := 0.0

	for _, rule := range framework.Rules {
		weight := cr.getSeverityWeight(rule.Severity)
		totalWeight += weight

		// Check if this rule has violations
		for _, violation := range violations {
			if violation.RuleID == rule.ID {
				violationWeight += weight
				break
			}
		}
	}

	if totalWeight == 0 {
		return 100.0
	}

	return ((totalWeight - violationWeight) / totalWeight) * 100.0
}

// getSeverityWeight returns the weight for a given severity
func (cr *ComplianceRegistry) getSeverityWeight(severity string) float64 {
	switch strings.ToLower(severity) {
	case "critical":
		return 10.0
	case "high":
		return 7.0
	case "medium":
		return 4.0
	case "low":
		return 1.0
	default:
		return 1.0
	}
}

// determineComplianceStatus determines the compliance status based on score
func (cr *ComplianceRegistry) determineComplianceStatus(score float64) string {
	switch {
	case score >= 95.0:
		return "compliant"
	case score >= 80.0:
		return "mostly_compliant"
	case score >= 60.0:
		return "partially_compliant"
	default:
		return "non_compliant"
	}
}

// generateComplianceSummary generates a summary of compliance results
func (cr *ComplianceRegistry) generateComplianceSummary(result *ComplianceValidationResult) string {
	violationCount := len(result.Violations)
	
	if violationCount == 0 {
		return fmt.Sprintf("Fully compliant with %s framework (%.1f%%)", result.Framework, result.Score)
	}

	criticalCount := 0
	highCount := 0
	mediumCount := 0
	lowCount := 0

	for _, violation := range result.Violations {
		switch strings.ToLower(violation.Severity) {
		case "critical":
			criticalCount++
		case "high":
			highCount++
		case "medium":
			mediumCount++
		case "low":
			lowCount++
		}
	}

	return fmt.Sprintf("Compliance score: %.1f%% - %d violations (Critical: %d, High: %d, Medium: %d, Low: %d)",
		result.Score, violationCount, criticalCount, highCount, mediumCount, lowCount)
}

// loadDefaultFrameworks loads default compliance frameworks
func (cr *ComplianceRegistry) loadDefaultFrameworks() error {
	// Load SOC2 framework
	soc2Framework := &ComplianceFramework{
		ID:          "soc2",
		Name:        "SOC 2",
		Version:     "2017",
		Description: "Service Organization Control 2 compliance framework",
		Rules:       cr.createSOC2Rules(),
		Policies:    cr.createSOC2Policies(),
		Metadata: map[string]string{
			"category": "audit",
			"region":   "global",
		},
	}

	if err := cr.RegisterFramework(soc2Framework); err != nil {
		return fmt.Errorf("failed to register SOC2 framework: %w", err)
	}

	// Load HIPAA framework
	hipaaFramework := &ComplianceFramework{
		ID:          "hipaa",
		Name:        "HIPAA",
		Version:     "2013",
		Description: "Health Insurance Portability and Accountability Act compliance framework",
		Rules:       cr.createHIPAARules(),
		Policies:    cr.createHIPAAPolicies(),
		Metadata: map[string]string{
			"category": "healthcare",
			"region":   "us",
		},
	}

	if err := cr.RegisterFramework(hipaaFramework); err != nil {
		return fmt.Errorf("failed to register HIPAA framework: %w", err)
	}

	// Load PCI DSS framework
	pciFramework := &ComplianceFramework{
		ID:          "pci",
		Name:        "PCI DSS",
		Version:     "4.0",
		Description: "Payment Card Industry Data Security Standard compliance framework",
		Rules:       cr.createPCIRules(),
		Policies:    cr.createPCIPolicies(),
		Metadata: map[string]string{
			"category": "payment",
			"region":   "global",
		},
	}

	if err := cr.RegisterFramework(pciFramework); err != nil {
		return fmt.Errorf("failed to register PCI framework: %w", err)
	}

	return nil
}

// createSOC2Rules creates SOC2 compliance rules
func (cr *ComplianceRegistry) createSOC2Rules() []ComplianceRule {
	return []ComplianceRule{
		{
			ID:          "soc2-cc6.1",
			Name:        "Encryption in Transit",
			Description: "Data in transit must be encrypted",
			Severity:    "high",
			Category:    "security",
			Validator:   cr.validateEncryptionInTransit,
			Remediation: "Enable TLS encryption for all network communications",
			References:  []string{"CC6.1", "TSC CC6.1"},
		},
		{
			ID:          "soc2-cc6.2",
			Name:        "Encryption at Rest",
			Description: "Data at rest must be encrypted",
			Severity:    "high",
			Category:    "security",
			Validator:   cr.validateEncryptionAtRest,
			Remediation: "Enable encryption for all persistent storage",
			References:  []string{"CC6.2", "TSC CC6.2"},
		},
		{
			ID:          "soc2-cc6.3",
			Name:        "Access Controls",
			Description: "Proper access controls must be implemented",
			Severity:    "critical",
			Category:    "access",
			Validator:   cr.validateAccessControls,
			Remediation: "Implement role-based access control (RBAC)",
			References:  []string{"CC6.3", "TSC CC6.3"},
		},
		{
			ID:          "soc2-cc7.1",
			Name:        "System Monitoring",
			Description: "System activities must be monitored and logged",
			Severity:    "medium",
			Category:    "monitoring",
			Validator:   cr.validateSystemMonitoring,
			Remediation: "Enable comprehensive logging and monitoring",
			References:  []string{"CC7.1", "TSC CC7.1"},
		},
	}
}

// createSOC2Policies creates SOC2 security policies
func (cr *ComplianceRegistry) createSOC2Policies() []SecurityPolicy {
	return []SecurityPolicy{
		{
			ID:          "soc2-security-policy",
			Name:        "SOC2 Security Policy",
			Description: "Security controls required for SOC2 compliance",
			Rules:       []string{"soc2-cc6.1", "soc2-cc6.2", "soc2-cc6.3"},
			Enforcement: "required",
			Metadata: map[string]string{
				"framework": "soc2",
				"category":  "security",
			},
		},
		{
			ID:          "soc2-monitoring-policy",
			Name:        "SOC2 Monitoring Policy",
			Description: "Monitoring controls required for SOC2 compliance",
			Rules:       []string{"soc2-cc7.1"},
			Enforcement: "required",
			Metadata: map[string]string{
				"framework": "soc2",
				"category":  "monitoring",
			},
		},
	}
}

// createHIPAARules creates HIPAA compliance rules
func (cr *ComplianceRegistry) createHIPAARules() []ComplianceRule {
	return []ComplianceRule{
		{
			ID:          "hipaa-164.312-a-1",
			Name:        "Access Control",
			Description: "Implement procedures for access control",
			Severity:    "critical",
			Category:    "access",
			Validator:   cr.validateHIPAAAccessControl,
			Remediation: "Implement unique user identification and access controls",
			References:  []string{"45 CFR 164.312(a)(1)"},
		},
		{
			ID:          "hipaa-164.312-a-2-iv",
			Name:        "Encryption and Decryption",
			Description: "Implement encryption and decryption of PHI",
			Severity:    "high",
			Category:    "encryption",
			Validator:   cr.validateHIPAAEncryption,
			Remediation: "Encrypt all PHI in transit and at rest",
			References:  []string{"45 CFR 164.312(a)(2)(iv)"},
		},
		{
			ID:          "hipaa-164.312-b",
			Name:        "Audit Controls",
			Description: "Implement audit controls for PHI access",
			Severity:    "medium",
			Category:    "audit",
			Validator:   cr.validateHIPAAAuditControls,
			Remediation: "Enable audit logging for all PHI access",
			References:  []string{"45 CFR 164.312(b)"},
		},
	}
}

// createHIPAAPolicies creates HIPAA security policies
func (cr *ComplianceRegistry) createHIPAAPolicies() []SecurityPolicy {
	return []SecurityPolicy{
		{
			ID:          "hipaa-security-policy",
			Name:        "HIPAA Security Policy",
			Description: "Security controls required for HIPAA compliance",
			Rules:       []string{"hipaa-164.312-a-1", "hipaa-164.312-a-2-iv", "hipaa-164.312-b"},
			Enforcement: "required",
			Metadata: map[string]string{
				"framework": "hipaa",
				"category":  "security",
			},
		},
	}
}

// createPCIRules creates PCI DSS compliance rules
func (cr *ComplianceRegistry) createPCIRules() []ComplianceRule {
	return []ComplianceRule{
		{
			ID:          "pci-req-2.2",
			Name:        "System Hardening",
			Description: "Develop configuration standards for system components",
			Severity:    "high",
			Category:    "hardening",
			Validator:   cr.validatePCISystemHardening,
			Remediation: "Implement system hardening configurations",
			References:  []string{"PCI DSS Requirement 2.2"},
		},
		{
			ID:          "pci-req-4.1",
			Name:        "Encryption in Transit",
			Description: "Use strong cryptography for cardholder data transmission",
			Severity:    "critical",
			Category:    "encryption",
			Validator:   cr.validatePCIEncryptionInTransit,
			Remediation: "Enable strong encryption for all cardholder data transmission",
			References:  []string{"PCI DSS Requirement 4.1"},
		},
		{
			ID:          "pci-req-8.2",
			Name:        "Authentication",
			Description: "Implement strong authentication for all users",
			Severity:    "high",
			Category:    "authentication",
			Validator:   cr.validatePCIAuthentication,
			Remediation: "Implement multi-factor authentication for all users",
			References:  []string{"PCI DSS Requirement 8.2"},
		},
	}
}

// createPCIPolicies creates PCI DSS security policies
func (cr *ComplianceRegistry) createPCIPolicies() []SecurityPolicy {
	return []SecurityPolicy{
		{
			ID:          "pci-security-policy",
			Name:        "PCI DSS Security Policy",
			Description: "Security controls required for PCI DSS compliance",
			Rules:       []string{"pci-req-2.2", "pci-req-4.1", "pci-req-8.2"},
			Enforcement: "required",
			Metadata: map[string]string{
				"framework": "pci",
				"category":  "security",
			},
		},
	}
}

// SOC2 Validation Functions

func (cr *ComplianceRegistry) validateEncryptionInTransit(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for TLS configuration in enterprise config
	for _, document := range config.Documents {
		if document.Kind == "HOSSEnterpriseConfig" {
			if found, path := cr.checkTLSConfiguration(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "soc2-cc6.1",
					Severity:    "high",
					Message:     "TLS encryption is not configured",
					Path:        path,
					Remediation: "Enable TLS encryption for all network communications",
					Reference:   "SOC2 CC6.1",
				})
			}
		}
	}

	return violations
}

func (cr *ComplianceRegistry) validateEncryptionAtRest(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for encryption at rest in storage configuration
	for _, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			if found, path := cr.checkStorageEncryption(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "soc2-cc6.2",
					Severity:    "high",
					Message:     "Storage encryption is not enabled",
					Path:        path,
					Remediation: "Enable encryption for all persistent storage",
					Reference:   "SOC2 CC6.2",
				})
			}
		}
	}

	return violations
}

func (cr *ComplianceRegistry) validateAccessControls(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for authentication configuration
	for _, document := range config.Documents {
		if document.Kind == "HOSSEnterpriseConfig" {
			if found, path := cr.checkAuthenticationConfiguration(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "soc2-cc6.3",
					Severity:    "critical",
					Message:     "Authentication is not configured",
					Path:        path,
					Remediation: "Implement role-based access control (RBAC)",
					Reference:   "SOC2 CC6.3",
				})
			}
		}
	}

	return violations
}

func (cr *ComplianceRegistry) validateSystemMonitoring(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for monitoring components
	for _, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if found, path := cr.checkMonitoringComponents(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "soc2-cc7.1",
					Severity:    "medium",
					Message:     "System monitoring is not configured",
					Path:        path,
					Remediation: "Enable comprehensive logging and monitoring",
					Reference:   "SOC2 CC7.1",
				})
			}
		}
	}

	return violations
}

// HIPAA Validation Functions

func (cr *ComplianceRegistry) validateHIPAAAccessControl(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for access control configuration
	for _, document := range config.Documents {
		if document.Kind == "HOSSEnterpriseConfig" {
			if found, path := cr.checkHIPAAAccessControl(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "hipaa-164.312-a-1",
					Severity:    "critical",
					Message:     "HIPAA access control is not configured",
					Path:        path,
					Remediation: "Implement unique user identification and access controls",
					Reference:   "45 CFR 164.312(a)(1)",
				})
			}
		}
	}

	return violations
}

func (cr *ComplianceRegistry) validateHIPAAEncryption(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for HIPAA encryption requirements
	for _, document := range config.Documents {
		if document.Kind == "HOSSEnterpriseConfig" {
			if found, path := cr.checkHIPAAEncryption(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "hipaa-164.312-a-2-iv",
					Severity:    "high",
					Message:     "HIPAA encryption is not configured",
					Path:        path,
					Remediation: "Encrypt all PHI in transit and at rest",
					Reference:   "45 CFR 164.312(a)(2)(iv)",
				})
			}
		}
	}

	return violations
}

func (cr *ComplianceRegistry) validateHIPAAAuditControls(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for audit controls
	for _, document := range config.Documents {
		if document.Kind == "HOSSEnterpriseConfig" {
			if found, path := cr.checkHIPAAAuditControls(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "hipaa-164.312-b",
					Severity:    "medium",
					Message:     "HIPAA audit controls are not configured",
					Path:        path,
					Remediation: "Enable audit logging for all PHI access",
					Reference:   "45 CFR 164.312(b)",
				})
			}
		}
	}

	return violations
}

// PCI DSS Validation Functions

func (cr *ComplianceRegistry) validatePCISystemHardening(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for system hardening configuration
	for _, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			if found, path := cr.checkPCISystemHardening(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "pci-req-2.2",
					Severity:    "high",
					Message:     "PCI system hardening is not configured",
					Path:        path,
					Remediation: "Implement system hardening configurations",
					Reference:   "PCI DSS Requirement 2.2",
				})
			}
		}
	}

	return violations
}

func (cr *ComplianceRegistry) validatePCIEncryptionInTransit(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for PCI encryption in transit
	for _, document := range config.Documents {
		if document.Kind == "HOSSEnterpriseConfig" {
			if found, path := cr.checkPCIEncryptionInTransit(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "pci-req-4.1",
					Severity:    "critical",
					Message:     "PCI encryption in transit is not configured",
					Path:        path,
					Remediation: "Enable strong encryption for all cardholder data transmission",
					Reference:   "PCI DSS Requirement 4.1",
				})
			}
		}
	}

	return violations
}

func (cr *ComplianceRegistry) validatePCIAuthentication(ctx context.Context, config *config.HOSSConfiguration) []RuleViolation {
	violations := []RuleViolation{}

	// Check for PCI authentication requirements
	for _, document := range config.Documents {
		if document.Kind == "HOSSEnterpriseConfig" {
			if found, path := cr.checkPCIAuthentication(document); !found {
				violations = append(violations, RuleViolation{
					RuleID:      "pci-req-8.2",
					Severity:    "high",
					Message:     "PCI authentication is not configured",
					Path:        path,
					Remediation: "Implement multi-factor authentication for all users",
					Reference:   "PCI DSS Requirement 8.2",
				})
			}
		}
	}

	return violations
}

// Helper functions for checking configuration elements

func (cr *ComplianceRegistry) checkTLSConfiguration(document config.Document) (bool, string) {
	// Check for TLS configuration in enterprise config
	if security, exists := document.Spec["security"]; exists {
		if securityMap, ok := security.(map[string]interface{}); ok {
			if tls, exists := securityMap["tls"]; exists {
				if tlsMap, ok := tls.(map[string]interface{}); ok {
					if enabled, exists := tlsMap["enabled"]; exists {
						if enabledBool, ok := enabled.(bool); ok && enabledBool {
							return true, ""
						}
					}
				}
			}
		}
	}
	return false, "spec.security.tls.enabled"
}

func (cr *ComplianceRegistry) checkStorageEncryption(document config.Document) (bool, string) {
	// Check for storage encryption in control node
	if storage, exists := document.Spec["storage"]; exists {
		if storageMap, ok := storage.(map[string]interface{}); ok {
			if encryption, exists := storageMap["encryption"]; exists {
				if encryptionBool, ok := encryption.(bool); ok && encryptionBool {
					return true, ""
				}
			}
		}
	}
	return false, "spec.storage.encryption"
}

func (cr *ComplianceRegistry) checkAuthenticationConfiguration(document config.Document) (bool, string) {
	// Check for authentication configuration
	if auth, exists := document.Spec["authentication"]; exists {
		if authMap, ok := auth.(map[string]interface{}); ok {
			if provider, exists := authMap["provider"]; exists {
				if providerStr, ok := provider.(string); ok && providerStr != "" {
					return true, ""
				}
			}
		}
	}
	return false, "spec.authentication.provider"
}

func (cr *ComplianceRegistry) checkMonitoringComponents(document config.Document) (bool, string) {
	// Check for monitoring components
	if components, exists := document.Spec["components"]; exists {
		if componentsMap, ok := components.(map[string]interface{}); ok {
			monitoringComponents := []string{"prometheus", "grafana", "loki"}
			for _, component := range monitoringComponents {
				if componentConfig, exists := componentsMap[component]; exists {
					if configMap, ok := componentConfig.(map[string]interface{}); ok {
						if enabled, exists := configMap["enabled"]; exists {
							if enabledBool, ok := enabled.(bool); ok && enabledBool {
								return true, ""
							}
						}
					}
				}
			}
		}
	}
	return false, "spec.components.monitoring"
}

func (cr *ComplianceRegistry) checkHIPAAAccessControl(document config.Document) (bool, string) {
	// Check for HIPAA-specific access control
	if auth, exists := document.Spec["authentication"]; exists {
		if authMap, ok := auth.(map[string]interface{}); ok {
			if mfa, exists := authMap["mfa"]; exists {
				if mfaMap, ok := mfa.(map[string]interface{}); ok {
					if enabled, exists := mfaMap["enabled"]; exists {
						if enabledBool, ok := enabled.(bool); ok && enabledBool {
							return true, ""
						}
					}
				}
			}
		}
	}
	return false, "spec.authentication.mfa.enabled"
}

func (cr *ComplianceRegistry) checkHIPAAEncryption(document config.Document) (bool, string) {
	// Check for HIPAA encryption requirements
	if security, exists := document.Spec["security"]; exists {
		if securityMap, ok := security.(map[string]interface{}); ok {
			if fips, exists := securityMap["fipsMode"]; exists {
				if fipsBool, ok := fips.(bool); ok && fipsBool {
					return true, ""
				}
			}
		}
	}
	return false, "spec.security.fipsMode"
}

func (cr *ComplianceRegistry) checkHIPAAAuditControls(document config.Document) (bool, string) {
	// Check for HIPAA audit controls
	if monitoring, exists := document.Spec["monitoring"]; exists {
		if monitoringMap, ok := monitoring.(map[string]interface{}); ok {
			if auditing, exists := monitoringMap["auditing"]; exists {
				if auditingMap, ok := auditing.(map[string]interface{}); ok {
					if enabled, exists := auditingMap["enabled"]; exists {
						if enabledBool, ok := enabled.(bool); ok && enabledBool {
							return true, ""
						}
					}
				}
			}
		}
	}
	return false, "spec.monitoring.auditing.enabled"
}

func (cr *ComplianceRegistry) checkPCISystemHardening(document config.Document) (bool, string) {
	// Check for PCI system hardening
	if security, exists := document.Spec["security"]; exists {
		if securityMap, ok := security.(map[string]interface{}); ok {
			if secureBoot, exists := securityMap["secureBoot"]; exists {
				if secureBootBool, ok := secureBoot.(bool); ok && secureBootBool {
					if tpm, exists := securityMap["tpmRequired"]; exists {
						if tpmBool, ok := tpm.(bool); ok && tpmBool {
							return true, ""
						}
					}
				}
			}
		}
	}
	return false, "spec.security.secureBoot"
}

func (cr *ComplianceRegistry) checkPCIEncryptionInTransit(document config.Document) (bool, string) {
	// Check for PCI encryption in transit
	if security, exists := document.Spec["security"]; exists {
		if securityMap, ok := security.(map[string]interface{}); ok {
			if tls, exists := securityMap["tls"]; exists {
				if tlsMap, ok := tls.(map[string]interface{}); ok {
					if version, exists := tlsMap["minVersion"]; exists {
						if versionStr, ok := version.(string); ok && versionStr >= "1.2" {
							return true, ""
						}
					}
				}
			}
		}
	}
	return false, "spec.security.tls.minVersion"
}

func (cr *ComplianceRegistry) checkPCIAuthentication(document config.Document) (bool, string) {
	// Check for PCI authentication requirements
	if auth, exists := document.Spec["authentication"]; exists {
		if authMap, ok := auth.(map[string]interface{}); ok {
			if mfa, exists := authMap["mfa"]; exists {
				if mfaMap, ok := mfa.(map[string]interface{}); ok {
					if enabled, exists := mfaMap["enabled"]; exists {
						if enabledBool, ok := enabled.(bool); ok && enabledBool {
							if providers, exists := mfaMap["providers"]; exists {
								if providersArray, ok := providers.([]interface{}); ok && len(providersArray) > 0 {
									return true, ""
								}
							}
						}
					}
				}
			}
		}
	}
	return false, "spec.authentication.mfa.providers"
}