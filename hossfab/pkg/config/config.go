package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// GlobalConfig holds global configuration for the hossfab CLI
type GlobalConfig struct {
	ConfigDir  string
	WorkDir    string
	Registry   string
	Namespace  string
	Kubeconfig string
	Verbose    bool
	Debug      bool
	Quiet      bool
	DryRun     bool
}

var globalConfig *GlobalConfig

// SetGlobalConfig sets the global configuration
func SetGlobalConfig(config *GlobalConfig) {
	globalConfig = config
}

// GetGlobalConfig returns the global configuration
func GetGlobalConfig() *GlobalConfig {
	return globalConfig
}

// HOSSConfiguration represents the complete HOSS configuration
type HOSSConfiguration struct {
	Documents []Document `yaml:"documents"`
}

// Document represents a single YAML document in the configuration
type Document struct {
	APIVersion string                 `yaml:"apiVersion"`
	Kind       string                 `yaml:"kind"`
	Metadata   Metadata               `yaml:"metadata"`
	Spec       map[string]interface{} `yaml:"spec"`
}

// Metadata represents the metadata section of a document
type Metadata struct {
	Name        string            `yaml:"name"`
	Namespace   string            `yaml:"namespace"`
	Labels      map[string]string `yaml:"labels,omitempty"`
	Annotations map[string]string `yaml:"annotations,omitempty"`
}

// HOSSControlNodeSpec represents the control node configuration
type HOSSControlNodeSpec struct {
	Bootstrap   BootstrapConfig   `yaml:"bootstrap"`
	Networking  NetworkingConfig  `yaml:"networking"`
	Storage     StorageConfig     `yaml:"storage,omitempty"`
	Hardware    HardwareConfig    `yaml:"hardware,omitempty"`
	Security    SecurityConfig    `yaml:"security,omitempty"`
}

// BootstrapConfig represents bootstrap configuration
type BootstrapConfig struct {
	Disk     string `yaml:"disk"`
	Hostname string `yaml:"hostname,omitempty"`
	Timezone string `yaml:"timezone,omitempty"`
	Keyboard string `yaml:"keyboard,omitempty"`
	Locale   string `yaml:"locale,omitempty"`
}

// NetworkingConfig represents networking configuration
type NetworkingConfig struct {
	Management NetworkInterface `yaml:"management"`
	External   NetworkInterface `yaml:"external,omitempty"`
}

// NetworkInterface represents a network interface configuration
type NetworkInterface struct {
	Interface string   `yaml:"interface"`
	IP        string   `yaml:"ip,omitempty"`
	Netmask   string   `yaml:"netmask,omitempty"`
	Gateway   string   `yaml:"gateway,omitempty"`
	DNS       []string `yaml:"dns,omitempty"`
	VLAN      int      `yaml:"vlan,omitempty"`
}

// StorageConfig represents storage configuration
type StorageConfig struct {
	RootSize              string `yaml:"root_size,omitempty"`
	PersistentVolumeSize  string `yaml:"persistent_volume_size,omitempty"`
	StorageClass          string `yaml:"storage_class,omitempty"`
	BackupRetention       string `yaml:"backup_retention,omitempty"`
	Encryption            bool   `yaml:"encryption,omitempty"`
}

// HardwareConfig represents hardware configuration
type HardwareConfig struct {
	CPUCores int    `yaml:"cpu_cores,omitempty"`
	Memory   string `yaml:"memory,omitempty"`
	DiskType string `yaml:"disk_type,omitempty"`
}

// SecurityConfig represents security configuration
type SecurityConfig struct {
	SecureBoot  bool `yaml:"secure_boot,omitempty"`
	TPMRequired bool `yaml:"tpm_required,omitempty"`
	FIPSMode    bool `yaml:"fips_mode,omitempty"`
}

// HOSSConfigSpec represents the main HOSS configuration
type HOSSConfigSpec struct {
	Mode       string                        `yaml:"mode"`
	Version    string                        `yaml:"version"`
	Registry   string                        `yaml:"registry,omitempty"`
	Components map[string]ComponentConfig    `yaml:"components"`
}

// ComponentConfig represents a component configuration
type ComponentConfig struct {
	Enabled       bool                   `yaml:"enabled"`
	Version       string                 `yaml:"version,omitempty"`
	Namespace     string                 `yaml:"namespace,omitempty"`
	Replicas      int                    `yaml:"replicas,omitempty"`
	Resources     ResourceRequirements   `yaml:"resources,omitempty"`
	Configuration map[string]interface{} `yaml:"configuration,omitempty"`
}

// ResourceRequirements represents resource requirements
type ResourceRequirements struct {
	Requests ResourceSpec `yaml:"requests,omitempty"`
	Limits   ResourceSpec `yaml:"limits,omitempty"`
}

// ResourceSpec represents resource specifications
type ResourceSpec struct {
	CPU    string `yaml:"cpu,omitempty"`
	Memory string `yaml:"memory,omitempty"`
}

// HOSSEnterpriseConfigSpec represents enterprise configuration
type HOSSEnterpriseConfigSpec struct {
	Authentication AuthenticationConfig `yaml:"authentication,omitempty"`
	Networking     NetworkingConfig     `yaml:"networking,omitempty"`
	Security       SecurityConfig       `yaml:"security,omitempty"`
	Monitoring     MonitoringConfig     `yaml:"monitoring,omitempty"`
}

// AuthenticationConfig represents authentication configuration
type AuthenticationConfig struct {
	Provider string    `yaml:"provider,omitempty"`
	LDAP     LDAPConfig `yaml:"ldap,omitempty"`
	SAML     SAMLConfig `yaml:"saml,omitempty"`
	OIDC     OIDCConfig `yaml:"oidc,omitempty"`
	MFA      MFAConfig  `yaml:"mfa,omitempty"`
}

// LDAPConfig represents LDAP configuration
type LDAPConfig struct {
	Enabled        bool             `yaml:"enabled,omitempty"`
	Servers        []LDAPServer     `yaml:"servers,omitempty"`
	BindDN         string           `yaml:"bind_dn,omitempty"`
	BindPassword   string           `yaml:"bind_password,omitempty"`
	SearchBase     string           `yaml:"search_base,omitempty"`
	SearchFilter   string           `yaml:"search_filter,omitempty"`
	Attributes     LDAPAttributes   `yaml:"attributes,omitempty"`
	GroupMappings  []GroupMapping   `yaml:"group_mappings,omitempty"`
}

// LDAPServer represents an LDAP server
type LDAPServer struct {
	Host      string    `yaml:"host"`
	Port      int       `yaml:"port,omitempty"`
	UseTLS    bool      `yaml:"use_tls,omitempty"`
	TLSConfig TLSConfig `yaml:"tls_config,omitempty"`
}

// LDAPAttributes represents LDAP attributes
type LDAPAttributes struct {
	Username    string `yaml:"username,omitempty"`
	Email       string `yaml:"email,omitempty"`
	DisplayName string `yaml:"display_name,omitempty"`
	Groups      string `yaml:"groups,omitempty"`
}

// GroupMapping represents group mapping
type GroupMapping struct {
	LDAPGroup       string `yaml:"ldap_group"`
	KubernetesGroup string `yaml:"kubernetes_group"`
}

// SAMLConfig represents SAML configuration
type SAMLConfig struct {
	Enabled            bool                   `yaml:"enabled,omitempty"`
	IDP                SAMLIDPConfig          `yaml:"idp,omitempty"`
	SP                 SAMLSPConfig           `yaml:"sp,omitempty"`
	AttributeMappings  SAMLAttributeMappings  `yaml:"attribute_mappings,omitempty"`
}

// SAMLIDPConfig represents SAML IDP configuration
type SAMLIDPConfig struct {
	EntityID    string `yaml:"entity_id"`
	SSOURL      string `yaml:"sso_url"`
	SLOURL      string `yaml:"slo_url,omitempty"`
	Certificate string `yaml:"certificate"`
}

// SAMLSPConfig represents SAML SP configuration
type SAMLSPConfig struct {
	EntityID    string `yaml:"entity_id"`
	ACSURL      string `yaml:"acs_url"`
	SLSURL      string `yaml:"sls_url,omitempty"`
	Certificate string `yaml:"certificate,omitempty"`
	PrivateKey  string `yaml:"private_key,omitempty"`
}

// SAMLAttributeMappings represents SAML attribute mappings
type SAMLAttributeMappings struct {
	Username string `yaml:"username,omitempty"`
	Email    string `yaml:"email,omitempty"`
	Groups   string `yaml:"groups,omitempty"`
}

// OIDCConfig represents OIDC configuration
type OIDCConfig struct {
	Enabled       bool                `yaml:"enabled,omitempty"`
	IssuerURL     string              `yaml:"issuer_url"`
	ClientID      string              `yaml:"client_id"`
	ClientSecret  string              `yaml:"client_secret"`
	Scopes        []string            `yaml:"scopes,omitempty"`
	ClaimsMapping OIDCClaimsMapping   `yaml:"claims_mapping,omitempty"`
}

// OIDCClaimsMapping represents OIDC claims mapping
type OIDCClaimsMapping struct {
	Username string `yaml:"username,omitempty"`
	Email    string `yaml:"email,omitempty"`
	Groups   string `yaml:"groups,omitempty"`
}

// MFAConfig represents MFA configuration
type MFAConfig struct {
	Enabled   bool          `yaml:"enabled,omitempty"`
	Providers []MFAProvider `yaml:"providers,omitempty"`
}

// MFAProvider represents an MFA provider
type MFAProvider struct {
	Type   string `yaml:"type"`
	Issuer string `yaml:"issuer,omitempty"`
	RPID   string `yaml:"rp_id,omitempty"`
}

// MonitoringConfig represents monitoring configuration
type MonitoringConfig struct {
	ExternalPrometheus string              `yaml:"external_prometheus,omitempty"`
	ExternalLoki       string              `yaml:"external_loki,omitempty"`
	ExternalGrafana    string              `yaml:"external_grafana,omitempty"`
	Metrics            MetricsConfig       `yaml:"metrics,omitempty"`
	Alerting           AlertingConfig      `yaml:"alerting,omitempty"`
	HealthChecks       HealthChecksConfig  `yaml:"health_checks,omitempty"`
}

// MetricsConfig represents metrics configuration
type MetricsConfig struct {
	Retention          string `yaml:"retention,omitempty"`
	ScrapeInterval     string `yaml:"scrape_interval,omitempty"`
	EvaluationInterval string `yaml:"evaluation_interval,omitempty"`
}

// AlertingConfig represents alerting configuration
type AlertingConfig struct {
	Enabled      bool        `yaml:"enabled,omitempty"`
	WebhookURL   string      `yaml:"webhook_url,omitempty"`
	EmailSMTP    string      `yaml:"email_smtp,omitempty"`
	SlackWebhook string      `yaml:"slack_webhook,omitempty"`
	AlertRules   []AlertRule `yaml:"alert_rules,omitempty"`
}

// AlertRule represents an alert rule
type AlertRule struct {
	Name     string `yaml:"name"`
	Expr     string `yaml:"expr"`
	For      string `yaml:"for"`
	Severity string `yaml:"severity"`
}

// HealthChecksConfig represents health checks configuration
type HealthChecksConfig struct {
	Enabled   bool                    `yaml:"enabled,omitempty"`
	Interval  string                  `yaml:"interval,omitempty"`
	Timeout   string                  `yaml:"timeout,omitempty"`
	Endpoints []HealthCheckEndpoint   `yaml:"endpoints,omitempty"`
}

// HealthCheckEndpoint represents a health check endpoint
type HealthCheckEndpoint struct {
	Name           string `yaml:"name"`
	URL            string `yaml:"url"`
	ExpectedStatus int    `yaml:"expected_status"`
}

// TLSConfig represents TLS configuration
type TLSConfig struct {
	CACertPath string `yaml:"ca_cert_path,omitempty"`
	VerifyPeer bool   `yaml:"verify_peer,omitempty"`
}

// LoadConfiguration loads a HOSS configuration from a file
func LoadConfiguration(filename string) (*HOSSConfiguration, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read configuration file: %w", err)
	}

	var config HOSSConfiguration
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse configuration file: %w", err)
	}

	return &config, nil
}

// SaveConfiguration saves a HOSS configuration to a file
func SaveConfiguration(filename string, config *HOSSConfiguration) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal configuration: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write configuration file: %w", err)
	}

	return nil
}

// GetAPIVersion returns the API version for a given kind
func GetAPIVersion(kind string) string {
	switch kind {
	case "HOSSControlNode", "HOSSConfiguration", "HOSSEnterpriseConfig":
		return "hoss.hedgehog.com/v1beta1"
	default:
		return "hoss.hedgehog.com/v1beta1"
	}
}

// GetGroupVersionKind returns the GroupVersionKind for a given kind
func GetGroupVersionKind(kind string) schema.GroupVersionKind {
	return schema.GroupVersionKind{
		Group:   "hoss.hedgehog.com",
		Version: "v1beta1",
		Kind:    kind,
	}
}

// ConfigurationTemplate represents a configuration template
type ConfigurationTemplate struct {
	Name        string                 `yaml:"name"`
	Description string                 `yaml:"description"`
	Version     string                 `yaml:"version"`
	Defaults    map[string]interface{} `yaml:"defaults"`
}

// LoadTemplate loads a configuration template
func LoadTemplate(name string) (*ConfigurationTemplate, error) {
	// Get the template file path
	templatePath := filepath.Join(globalConfig.ConfigDir, "templates", name+".yaml")
	
	// Check if template exists
	if _, err := os.Stat(templatePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("template '%s' not found", name)
	}

	data, err := os.ReadFile(templatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file: %w", err)
	}

	var template ConfigurationTemplate
	if err := yaml.Unmarshal(data, &template); err != nil {
		return nil, fmt.Errorf("failed to parse template file: %w", err)
	}

	return &template, nil
}

// ApplyTemplate applies a template to generate a configuration
func ApplyTemplate(template *ConfigurationTemplate, overrides map[string]interface{}) (*HOSSConfiguration, error) {
	// TODO: Implement template application logic
	// This would merge template defaults with user overrides
	// and generate the multi-document YAML configuration
	
	return nil, fmt.Errorf("template application not yet implemented")
}

// ValidateConfiguration performs basic validation on a configuration
func ValidateConfiguration(config *HOSSConfiguration) error {
	if config == nil {
		return fmt.Errorf("configuration is nil")
	}

	if len(config.Documents) == 0 {
		return fmt.Errorf("configuration must contain at least one document")
	}

	for i, doc := range config.Documents {
		if doc.APIVersion == "" {
			return fmt.Errorf("document %d: apiVersion is required", i)
		}
		if doc.Kind == "" {
			return fmt.Errorf("document %d: kind is required", i)
		}
		if doc.Metadata.Name == "" {
			return fmt.Errorf("document %d: metadata.name is required", i)
		}
		if doc.Metadata.Namespace == "" {
			return fmt.Errorf("document %d: metadata.namespace is required", i)
		}
	}

	return nil
}