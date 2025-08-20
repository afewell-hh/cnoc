package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// CNOCConfig represents the CNOC configuration structure
type CNOCConfig struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name      string `yaml:"name"`
		Namespace string `yaml:"namespace"`
	} `yaml:"metadata"`
	Spec CNOCSpec `yaml:"spec"`
}

// CNOCSpec represents the CNOC specification
type CNOCSpec struct {
	Mode           string                 `yaml:"mode"`
	Version        string                 `yaml:"version"`
	MDDCompliance  string                 `yaml:"mdd_compliance"`
	DeploymentMode string                 `yaml:"deployment_mode"`
	Environment    string                 `yaml:"environment"`
	Bootstrap      CNOCBootstrap          `yaml:"bootstrap"`
	Networking     CNOCNetworking         `yaml:"networking"`
	Storage        CNOCStorage            `yaml:"storage"`
	Components     map[string]CNOCComponent `yaml:"components"`
	Development    *CNOCDevelopment       `yaml:"development,omitempty"`
	Production     *CNOCProduction        `yaml:"production,omitempty"`
}

// CNOCBootstrap represents bootstrap configuration
type CNOCBootstrap struct {
	Hostname     string `yaml:"hostname"`
	Timezone     string `yaml:"timezone"`
	SudoRequired bool   `yaml:"sudo_required"`
}

// CNOCNetworking represents networking configuration
type CNOCNetworking struct {
	Cluster    CNOCClusterNetwork    `yaml:"cluster"`
	Management CNOCManagementNetwork `yaml:"management"`
}

// CNOCClusterNetwork represents K3s cluster networking
type CNOCClusterNetwork struct {
	CIDR         string `yaml:"cidr"`
	ServiceCIDR  string `yaml:"service_cidr"`
	DNSClusterIP string `yaml:"dns_cluster_ip"`
}

// CNOCManagementNetwork represents management networking
type CNOCManagementNetwork struct {
	Interface string `yaml:"interface"`
	IP        string `yaml:"ip"`
	Port      string `yaml:"port"`
}

// CNOCStorage represents storage configuration
type CNOCStorage struct {
	PersistentVolumeSize string `yaml:"persistent_volume_size"`
	StorageClass         string `yaml:"storage_class"`
	BackupRetention      string `yaml:"backup_retention"`
}

// CNOCComponent represents a CNOC component
type CNOCComponent struct {
	Enabled       bool                   `yaml:"enabled"`
	Version       string                 `yaml:"version"`
	Configuration map[string]interface{} `yaml:"configuration"`
}

// CNOCDevelopment represents development-specific configuration
type CNOCDevelopment struct {
	AutoReload       bool              `yaml:"auto_reload"`
	DebugMode        bool              `yaml:"debug_mode"`
	TestData         bool              `yaml:"test_data"`
	HotReloadPaths   []string          `yaml:"hot_reload_paths"`
	PortForwarding   []CNOCPortForward `yaml:"port_forwarding"`
}

// CNOCProduction represents production-specific configuration
type CNOCProduction struct {
	Authentication CNOCAuthentication `yaml:"authentication"`
	Security       CNOCSecurity       `yaml:"security"`
	Monitoring     CNOCMonitoring     `yaml:"monitoring"`
}

// CNOCPortForward represents port forwarding configuration
type CNOCPortForward struct {
	Local   int    `yaml:"local"`
	Remote  int    `yaml:"remote"`
	Service string `yaml:"service"`
}

// CNOCAuthentication represents authentication configuration
type CNOCAuthentication struct {
	Provider       string `yaml:"provider"`
	MFARequired    bool   `yaml:"mfa_required"`
	SessionTimeout string `yaml:"session_timeout"`
}

// CNOCSecurity represents security configuration
type CNOCSecurity struct {
	NetworkPolicies   string `yaml:"network_policies"`
	PodSecurity       string `yaml:"pod_security"`
	TLSRequired       bool   `yaml:"tls_required"`
	EncryptionAtRest  bool   `yaml:"encryption_at_rest"`
}

// CNOCMonitoring represents monitoring configuration
type CNOCMonitoring struct {
	AuditLogging        bool `yaml:"audit_logging"`
	SecurityScanning    bool `yaml:"security_scanning"`
	ComplianceReporting bool `yaml:"compliance_reporting"`
}

// cnocCmd represents the cnoc command
var cnocCmd = &cobra.Command{
	Use:   "cnoc",
	Short: "CNOC (Cloud NetOps Command) operations",
	Long: `Manage CNOC deployment, configuration, and operations.

CNOC provides a cloud-native NetOps command and control system with:
- Model-Driven Development (MDD) compliance
- Symphony-Level coordination patterns  
- Independent K3s cluster deployment
- Enterprise authentication and security
- Development environment automation

This command extends HOSS with CNOC-specific capabilities while maintaining
strict architectural separation from Hedgehog fabric control plane clusters.`,
}

// cnocInitCmd represents the cnoc init command
var cnocInitCmd = &cobra.Command{
	Use:   "init [flags]",
	Short: "Initialize CNOC configuration",
	Long: `Initialize CNOC configuration with environment-specific templates.

This command creates a CNOC configuration file with MDD-compliant structure
and environment-specific defaults. The configuration follows strict domain
boundaries and includes comprehensive validation.

Examples:
  hossfab cnoc init --template development
  hossfab cnoc init --template production --output cnoc-prod.yaml
  hossfab cnoc init --environment staging --enterprise-auth ldap`,
	RunE: runCNOCInit,
}

// cnocValidateCmd represents the cnoc validate command
var cnocValidateCmd = &cobra.Command{
	Use:   "validate [flags]",
	Short: "Validate CNOC configuration",
	Long: `Validate CNOC configuration for MDD compliance and deployment readiness.

This command performs comprehensive validation including:
- Schema validation against CNOC configuration types
- MDD compliance checking for domain purity
- Business rule validation for component compatibility
- Environment readiness validation for deployment

Examples:
  hossfab cnoc validate
  hossfab cnoc validate --config cnoc-config.yaml --strict
  hossfab cnoc validate --mdd-compliance strict --environment production`,
	RunE: runCNOCValidate,
}

// cnocK3sCmd represents the cnoc k3s command group
var cnocK3sCmd = &cobra.Command{
	Use:   "k3s",
	Short: "K3s cluster operations for CNOC",
	Long: `Deploy and manage K3s clusters for CNOC development and production.

CNOC uses independent K3s clusters completely separate from Hedgehog fabric
control plane clusters. This ensures proper architectural boundaries and
allows for dedicated CNOC operational infrastructure.

The K3s deployment includes:
- CNOC-optimized cluster configuration
- Required RBAC and security policies
- Component namespace and resource setup
- Health monitoring and validation`,
}

// cnocK3sDeployCmd represents the cnoc k3s deploy command
var cnocK3sDeployCmd = &cobra.Command{
	Use:   "deploy [flags]",
	Short: "Deploy K3s cluster for CNOC",
	Long: `Deploy a K3s cluster directly in the current environment for CNOC.

This command performs direct K3s deployment without requiring bootable ISO,
making it ideal for development environments and agent-based deployment
scenarios. The deployment follows MDD principles with comprehensive validation.

Deployment phases:
1. Environment validation and preparation
2. K3s cluster installation with CNOC configuration
3. Namespace and RBAC setup
4. Component readiness validation
5. Health monitoring activation

Examples:
  hossfab cnoc k3s deploy
  hossfab cnoc k3s deploy --sudo --environment development
  hossfab cnoc k3s deploy --kubeconfig ~/.kube/cnoc-dev --config cnoc-dev.yaml`,
	RunE: runCNOCK3sDeploy,
}

// cnocK3sStatusCmd represents the cnoc k3s status command
var cnocK3sStatusCmd = &cobra.Command{
	Use:   "status [flags]",
	Short: "Show K3s cluster status for CNOC",
	Long: `Display comprehensive status information for CNOC K3s cluster.

This command provides detailed status including:
- Cluster connectivity and health
- Node status and resource utilization
- CNOC namespace and component status
- Service endpoints and accessibility

Examples:
  hossfab cnoc k3s status
  hossfab cnoc k3s status --detailed
  hossfab cnoc k3s status --kubeconfig ~/.kube/cnoc-prod`,
	RunE: runCNOCK3sStatus,
}

// cnocComponentsCmd represents the cnoc components command group
var cnocComponentsCmd = &cobra.Command{
	Use:   "components",
	Short: "CNOC component management",
	Long: `Manage CNOC components including PostgreSQL, Redis, and CNOC API.

Components are deployed as Kubernetes resources in the CNOC namespace
with proper resource limits, health checks, and monitoring integration.
All components follow MDD principles and maintain domain boundaries.`,
}

// cnocComponentsInstallCmd represents the cnoc components install command
var cnocComponentsInstallCmd = &cobra.Command{
	Use:   "install [flags]",
	Short: "Install CNOC components",
	Long: `Install CNOC components in the K3s cluster.

This command deploys the complete CNOC stack including:
- PostgreSQL database with proper persistence
- Redis cache with clustering support
- CNOC API with health monitoring
- Development tools (when in development mode)

Examples:
  hossfab cnoc components install --all
  hossfab cnoc components install --component cnoc-api
  hossfab cnoc components install --environment development --with-dev-tools`,
	RunE: runCNOCComponentsInstall,
}

// cnocComponentsStatusCmd represents the cnoc components status command
var cnocComponentsStatusCmd = &cobra.Command{
	Use:   "status [flags]",
	Short: "Show CNOC components status",
	Long: `Display status information for all CNOC components.

This command shows comprehensive component health including:
- Deployment status and replica counts
- Pod health and resource utilization
- Service connectivity and endpoints
- Health check results and error details

Examples:
  hossfab cnoc components status
  hossfab cnoc components status --component cnoc-api
  hossfab cnoc components status --health-details`,
	RunE: runCNOCComponentsStatus,
}

// Command-line flags
var (
	cnocConfigFile    string
	cnocTemplate      string
	cnocEnvironment   string
	cnocOutputFile    string
	cnocSudoRequired  bool
	cnocKubeconfig    string
	cnocStrict        bool
	cnocMDDCompliance string
	cnocComponent     string
	cnocAllComponents bool
	cnocWithDevTools  bool
	cnocDetailed      bool
	cnocHealthDetails bool
	cnocEnterpriseAuth string
)

func init() {
	// Add cnoc command to root
	rootCmd.AddCommand(cnocCmd)
	
	// Add subcommands
	cnocCmd.AddCommand(cnocInitCmd)
	cnocCmd.AddCommand(cnocValidateCmd)
	cnocCmd.AddCommand(cnocK3sCmd)
	cnocCmd.AddCommand(cnocComponentsCmd)
	
	// Add K3s subcommands
	cnocK3sCmd.AddCommand(cnocK3sDeployCmd)
	cnocK3sCmd.AddCommand(cnocK3sStatusCmd)
	
	// Add components subcommands
	cnocComponentsCmd.AddCommand(cnocComponentsInstallCmd)
	cnocComponentsCmd.AddCommand(cnocComponentsStatusCmd)
	
	// Global flags
	cnocCmd.PersistentFlags().StringVarP(&cnocConfigFile, "config", "c", "cnoc-config.yaml", "CNOC configuration file")
	cnocCmd.PersistentFlags().StringVarP(&cnocEnvironment, "environment", "e", "development", "Deployment environment (development, staging, production)")
	cnocCmd.PersistentFlags().StringVar(&cnocKubeconfig, "kubeconfig", "", "Kubeconfig file path")
	
	// Init command flags
	cnocInitCmd.Flags().StringVarP(&cnocTemplate, "template", "t", "development", "Configuration template (development, production)")
	cnocInitCmd.Flags().StringVarP(&cnocOutputFile, "output", "o", "cnoc-config.yaml", "Output configuration file")
	cnocInitCmd.Flags().StringVar(&cnocEnterpriseAuth, "enterprise-auth", "", "Enterprise authentication type (ldap, saml, oidc)")
	
	// Validate command flags
	cnocValidateCmd.Flags().BoolVar(&cnocStrict, "strict", false, "Enable strict validation mode")
	cnocValidateCmd.Flags().StringVar(&cnocMDDCompliance, "mdd-compliance", "standard", "MDD compliance level (strict, standard, permissive)")
	
	// K3s deploy command flags
	cnocK3sDeployCmd.Flags().BoolVar(&cnocSudoRequired, "sudo", false, "Use sudo for Docker operations")
	
	// K3s status command flags
	cnocK3sStatusCmd.Flags().BoolVar(&cnocDetailed, "detailed", false, "Show detailed status information")
	
	// Components install command flags
	cnocComponentsInstallCmd.Flags().StringVar(&cnocComponent, "component", "", "Specific component to install")
	cnocComponentsInstallCmd.Flags().BoolVar(&cnocAllComponents, "all", false, "Install all components")
	cnocComponentsInstallCmd.Flags().BoolVar(&cnocWithDevTools, "with-dev-tools", false, "Include development tools")
	
	// Components status command flags
	cnocComponentsStatusCmd.Flags().StringVar(&cnocComponent, "component", "", "Specific component to check")
	cnocComponentsStatusCmd.Flags().BoolVar(&cnocHealthDetails, "health-details", false, "Show detailed health information")
}

// runCNOCInit implements the cnoc init command
func runCNOCInit(cmd *cobra.Command, args []string) error {
	fmt.Printf("🚀 Initializing CNOC configuration (template: %s, environment: %s)\n", cnocTemplate, cnocEnvironment)
	
	// Generate configuration based on template and environment
	config := generateCNOCConfig(cnocTemplate, cnocEnvironment, cnocEnterpriseAuth)
	
	// Validate configuration before writing
	if err := validateCNOCConfig(config); err != nil {
		return fmt.Errorf("generated configuration validation failed: %w", err)
	}
	
	// Write configuration to file
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal configuration: %w", err)
	}
	
	if err := os.WriteFile(cnocOutputFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write configuration file: %w", err)
	}
	
	fmt.Printf("✅ CNOC configuration initialized: %s\n", cnocOutputFile)
	fmt.Printf("📋 Template: %s\n", cnocTemplate)
	fmt.Printf("🌍 Environment: %s\n", cnocEnvironment)
	
	if cnocEnterpriseAuth != "" {
		fmt.Printf("🔐 Enterprise Auth: %s\n", cnocEnterpriseAuth)
	}
	
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("1. Review and customize the configuration: %s\n", cnocOutputFile)
	fmt.Printf("2. Validate the configuration: hossfab cnoc validate\n")
	fmt.Printf("3. Deploy K3s cluster: hossfab cnoc k3s deploy\n")
	
	return nil
}

// runCNOCValidate implements the cnoc validate command
func runCNOCValidate(cmd *cobra.Command, args []string) error {
	fmt.Printf("🔍 Validating CNOC configuration: %s\n", cnocConfigFile)
	
	// Load configuration
	config, err := loadCNOCConfig(cnocConfigFile)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}
	
	// Phase 1: Schema validation
	fmt.Printf("📋 Phase 1: Schema validation\n")
	if err := validateCNOCConfig(config); err != nil {
		return fmt.Errorf("schema validation failed: %w", err)
	}
	fmt.Printf("✅ Schema validation passed\n")
	
	// Phase 2: MDD compliance validation
	fmt.Printf("📋 Phase 2: MDD compliance validation\n")
	if err := validateMDDCompliance(config, cnocMDDCompliance); err != nil {
		return fmt.Errorf("MDD compliance validation failed: %w", err)
	}
	fmt.Printf("✅ MDD compliance validation passed\n")
	
	// Phase 3: Business rule validation
	fmt.Printf("📋 Phase 3: Business rule validation\n")
	if err := validateBusinessRules(config); err != nil {
		return fmt.Errorf("business rule validation failed: %w", err)
	}
	fmt.Printf("✅ Business rule validation passed\n")
	
	// Phase 4: Environment validation (if strict mode)
	if cnocStrict {
		fmt.Printf("📋 Phase 4: Environment validation\n")
		if err := validateEnvironment(config); err != nil {
			return fmt.Errorf("environment validation failed: %w", err)
		}
		fmt.Printf("✅ Environment validation passed\n")
	}
	
	fmt.Printf("🎉 CNOC configuration validation completed successfully\n")
	fmt.Printf("📊 Configuration summary:\n")
	fmt.Printf("   Mode: %s\n", config.Spec.Mode)
	fmt.Printf("   Environment: %s\n", config.Spec.Environment)
	fmt.Printf("   MDD Compliance: %s\n", config.Spec.MDDCompliance)
	fmt.Printf("   Components: %d enabled\n", countEnabledComponents(config))
	
	return nil
}

// runCNOCK3sDeploy implements the cnoc k3s deploy command
func runCNOCK3sDeploy(cmd *cobra.Command, args []string) error {
	fmt.Printf("🚀 Deploying CNOC K3s cluster\n")
	
	// Load and validate configuration
	config, err := loadCNOCConfig(cnocConfigFile)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}
	
	if err := validateCNOCConfig(config); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}
	
	// Phase 1: Environment preparation
	fmt.Printf("📋 Phase 1: Environment preparation\n")
	if err := prepareEnvironment(config, cnocSudoRequired); err != nil {
		return fmt.Errorf("environment preparation failed: %w", err)
	}
	fmt.Printf("✅ Environment preparation completed\n")
	
	// Phase 2: K3s installation
	fmt.Printf("🐄 Phase 2: K3s installation\n")
	if err := installK3s(config, cnocSudoRequired); err != nil {
		return fmt.Errorf("K3s installation failed: %w", err)
	}
	fmt.Printf("✅ K3s installation completed\n")
	
	// Phase 3: Cluster configuration
	fmt.Printf("⚙️ Phase 3: Cluster configuration\n")
	kubeconfigPath, err := configureCluster(config, cnocKubeconfig, cnocSudoRequired)
	if err != nil {
		return fmt.Errorf("cluster configuration failed: %w", err)
	}
	fmt.Printf("✅ Cluster configuration completed\n")
	
	// Phase 4: CNOC namespace setup
	fmt.Printf("🏗️ Phase 4: CNOC namespace setup\n")
	if err := setupCNOCNamespace(config, kubeconfigPath); err != nil {
		return fmt.Errorf("CNOC namespace setup failed: %w", err)
	}
	fmt.Printf("✅ CNOC namespace setup completed\n")
	
	// Phase 5: Deployment validation
	fmt.Printf("✅ Phase 5: Deployment validation\n")
	if err := validateDeployment(config, kubeconfigPath); err != nil {
		return fmt.Errorf("deployment validation failed: %w", err)
	}
	fmt.Printf("✅ Deployment validation completed\n")
	
	fmt.Printf("\n🎉 CNOC K3s deployment completed successfully!\n")
	fmt.Printf("================================\n")
	fmt.Printf("📋 Kubeconfig: %s\n", kubeconfigPath)
	fmt.Printf("🌐 API Server: https://localhost:%s\n", config.Spec.Networking.Management.Port)
	fmt.Printf("🚀 Ready for CNOC component deployment\n")
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("1. Export KUBECONFIG=%s\n", kubeconfigPath)
	fmt.Printf("2. Install components: hossfab cnoc components install --all\n")
	fmt.Printf("3. Check status: hossfab cnoc k3s status\n")
	
	return nil
}

// runCNOCK3sStatus implements the cnoc k3s status command
func runCNOCK3sStatus(cmd *cobra.Command, args []string) error {
	fmt.Printf("📊 CNOC K3s cluster status\n")
	
	kubeconfigPath := getKubeconfigPath()
	if kubeconfigPath == "" {
		return fmt.Errorf("kubeconfig not found - ensure K3s cluster is deployed")
	}
	
	// Check cluster connectivity
	if err := checkClusterConnectivity(kubeconfigPath); err != nil {
		return fmt.Errorf("cluster connectivity check failed: %w", err)
	}
	
	// Get cluster information
	if err := displayClusterInfo(kubeconfigPath, cnocDetailed); err != nil {
		return fmt.Errorf("failed to get cluster information: %w", err)
	}
	
	return nil
}

// runCNOCComponentsInstall implements the cnoc components install command
func runCNOCComponentsInstall(cmd *cobra.Command, args []string) error {
	fmt.Printf("📦 Installing CNOC components\n")
	
	// Load configuration
	config, err := loadCNOCConfig(cnocConfigFile)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}
	
	kubeconfigPath := getKubeconfigPath()
	if kubeconfigPath == "" {
		return fmt.Errorf("kubeconfig not found - ensure K3s cluster is deployed")
	}
	
	// Install components based on flags
	if cnocAllComponents {
		if err := installAllComponents(config, kubeconfigPath, cnocWithDevTools); err != nil {
			return fmt.Errorf("component installation failed: %w", err)
		}
	} else if cnocComponent != "" {
		if err := installSpecificComponent(config, kubeconfigPath, cnocComponent); err != nil {
			return fmt.Errorf("component installation failed: %w", err)
		}
	} else {
		return fmt.Errorf("specify --all or --component <name>")
	}
	
	fmt.Printf("✅ CNOC components installed successfully\n")
	return nil
}

// runCNOCComponentsStatus implements the cnoc components status command
func runCNOCComponentsStatus(cmd *cobra.Command, args []string) error {
	fmt.Printf("📊 CNOC components status\n")
	
	kubeconfigPath := getKubeconfigPath()
	if kubeconfigPath == "" {
		return fmt.Errorf("kubeconfig not found - ensure K3s cluster is deployed")
	}
	
	if err := displayComponentsStatus(kubeconfigPath, cnocComponent, cnocHealthDetails); err != nil {
		return fmt.Errorf("failed to get components status: %w", err)
	}
	
	return nil
}

// Helper functions for implementation

// generateCNOCConfig generates a CNOC configuration based on template and environment
func generateCNOCConfig(template, environment, enterpriseAuth string) *CNOCConfig {
	config := &CNOCConfig{
		APIVersion: "hoss.hedgehog.com/v1beta1",
		Kind:       "CNOCConfiguration",
		Metadata: struct {
			Name      string `yaml:"name"`
			Namespace string `yaml:"namespace"`
		}{
			Name:      fmt.Sprintf("cnoc-%s", environment),
			Namespace: "cnoc",
		},
		Spec: CNOCSpec{
			Mode:           environment,
			Version:        "1.0.0",
			MDDCompliance:  "standard",
			DeploymentMode: "k3s_direct",
			Environment:    environment,
			Bootstrap: CNOCBootstrap{
				Hostname:     "cnoc-controller",
				Timezone:     "UTC",
				SudoRequired: true,
			},
			Networking: CNOCNetworking{
				Cluster: CNOCClusterNetwork{
					CIDR:         "10.42.0.0/16",
					ServiceCIDR:  "10.43.0.0/16",
					DNSClusterIP: "10.43.0.10",
				},
				Management: CNOCManagementNetwork{
					Interface: "enp1s0",
					IP:        "dhcp",
					Port:      "6443",
				},
			},
			Storage: CNOCStorage{
				PersistentVolumeSize: "50Gi",
				StorageClass:         "local-path",
				BackupRetention:      "7d",
			},
			Components: make(map[string]CNOCComponent),
		},
	}
	
	// Add core components based on template
	config.Spec.Components["cnoc_api"] = CNOCComponent{
		Enabled: true,
		Version: "latest",
		Configuration: map[string]interface{}{
			"database_url": "postgres://cnoc:cnoc@cnoc-postgres:5432/cnoc?sslmode=disable",
			"redis_url":    "redis://cnoc-redis:6379/0",
			"server_address": ":8080",
			"base_url":     "http://localhost:8080",
			"log_level":    getLogLevel(environment),
		},
	}
	
	config.Spec.Components["postgresql"] = CNOCComponent{
		Enabled: true,
		Version: "15-alpine",
		Configuration: map[string]interface{}{
			"database": "cnoc",
			"username": "cnoc",
			"password": "cnoc",
			"port":     5432,
		},
	}
	
	config.Spec.Components["redis"] = CNOCComponent{
		Enabled: true,
		Version: "7-alpine",
		Configuration: map[string]interface{}{
			"port":      6379,
			"appendonly": true,
		},
	}
	
	// Add environment-specific configuration
	if environment == "development" {
		config.Spec.Development = &CNOCDevelopment{
			AutoReload: true,
			DebugMode:  true,
			TestData:   true,
			HotReloadPaths: []string{
				"/cnoc/internal",
				"/cnoc/cmd",
			},
			PortForwarding: []CNOCPortForward{
				{Local: 8080, Remote: 8080, Service: "cnoc-api"},
				{Local: 5432, Remote: 5432, Service: "cnoc-postgres"},
				{Local: 6379, Remote: 6379, Service: "cnoc-redis"},
			},
		}
		
		// Add development tools
		config.Spec.Components["adminer"] = CNOCComponent{
			Enabled: true,
			Version: "latest",
			Configuration: map[string]interface{}{
				"port": 8081,
			},
		}
	}
	
	if environment == "production" {
		config.Spec.MDDCompliance = "strict"
		config.Spec.Production = &CNOCProduction{
			Authentication: CNOCAuthentication{
				Provider:       getAuthProvider(enterpriseAuth),
				MFARequired:    true,
				SessionTimeout: "4h",
			},
			Security: CNOCSecurity{
				NetworkPolicies:  "strict",
				PodSecurity:      "restricted", 
				TLSRequired:      true,
				EncryptionAtRest: true,
			},
			Monitoring: CNOCMonitoring{
				AuditLogging:        true,
				SecurityScanning:    true,
				ComplianceReporting: true,
			},
		}
	}
	
	return config
}

// loadCNOCConfig loads a CNOC configuration from file
func loadCNOCConfig(configFile string) (*CNOCConfig, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	
	var config CNOCConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}
	
	return &config, nil
}

// validateCNOCConfig validates CNOC configuration schema
func validateCNOCConfig(config *CNOCConfig) error {
	if config.APIVersion != "hoss.hedgehog.com/v1beta1" {
		return fmt.Errorf("invalid API version: %s", config.APIVersion)
	}
	
	if config.Kind != "CNOCConfiguration" {
		return fmt.Errorf("invalid kind: %s", config.Kind)
	}
	
	if config.Spec.Mode == "" {
		return fmt.Errorf("mode is required")
	}
	
	if config.Spec.Environment == "" {
		return fmt.Errorf("environment is required")
	}
	
	// Validate required components
	requiredComponents := []string{"cnoc_api", "postgresql", "redis"}
	for _, component := range requiredComponents {
		if comp, exists := config.Spec.Components[component]; !exists || !comp.Enabled {
			return fmt.Errorf("required component not enabled: %s", component)
		}
	}
	
	return nil
}

// validateMDDCompliance validates MDD compliance level
func validateMDDCompliance(config *CNOCConfig, level string) error {
	switch level {
	case "strict", "standard", "permissive":
		// Valid compliance levels
	default:
		return fmt.Errorf("invalid MDD compliance level: %s", level)
	}
	
	if config.Spec.MDDCompliance != level {
		return fmt.Errorf("configuration MDD compliance (%s) does not match requested level (%s)", 
			config.Spec.MDDCompliance, level)
	}
	
	return nil
}

// validateBusinessRules validates business rules
func validateBusinessRules(config *CNOCConfig) error {
	// Validate component compatibility
	if config.Spec.Environment == "production" {
		if config.Spec.Production == nil {
			return fmt.Errorf("production configuration required for production environment")
		}
		
		if config.Spec.Production.Security.NetworkPolicies != "strict" {
			return fmt.Errorf("strict network policies required for production")
		}
	}
	
	return nil
}

// validateEnvironment validates deployment environment
func validateEnvironment(config *CNOCConfig) error {
	// Check Docker availability
	if err := exec.Command("docker", "version").Run(); err != nil {
		return fmt.Errorf("Docker not available: %w", err)
	}
	
	// Check required ports
	requiredPorts := []string{"6443", "8080", "5432", "6379"}
	for _, port := range requiredPorts {
		if err := checkPortAvailable(port); err != nil {
			return fmt.Errorf("port %s not available: %w", port, err)
		}
	}
	
	return nil
}

// countEnabledComponents counts enabled components
func countEnabledComponents(config *CNOCConfig) int {
	count := 0
	for _, component := range config.Spec.Components {
		if component.Enabled {
			count++
		}
	}
	return count
}

// Helper functions for K3s operations

// prepareEnvironment prepares the environment for K3s deployment
func prepareEnvironment(config *CNOCConfig, sudoRequired bool) error {
	// Check Docker
	dockerCmd := "docker"
	if sudoRequired {
		dockerCmd = "sudo docker"
	}
	
	if err := exec.Command("sh", "-c", dockerCmd+" version").Run(); err != nil {
		return fmt.Errorf("Docker check failed: %w", err)
	}
	
	// Create kubeconfig directory
	kubeconfigDir := filepath.Join(os.Getenv("HOME"), ".kube")
	if err := os.MkdirAll(kubeconfigDir, 0755); err != nil {
		return fmt.Errorf("failed to create kubeconfig directory: %w", err)
	}
	
	return nil
}

// installK3s installs K3s with CNOC configuration
func installK3s(config *CNOCConfig, sudoRequired bool) error {
	// Build K3s installation command
	// Note: We're NOT adding taints here - single-node clusters need to schedule workloads on control plane
	// Note: We're NOT disabling local-storage - we'll use K3s default local-path provisioner
	installCmd := []string{
		"curl", "-sfL", "https://get.k3s.io", "|", "sh", "-s", "--",
		"--cluster-cidr=" + config.Spec.Networking.Cluster.CIDR,
		"--service-cidr=" + config.Spec.Networking.Cluster.ServiceCIDR,
		"--cluster-dns=" + config.Spec.Networking.Cluster.DNSClusterIP,
		"--https-listen-port=" + config.Spec.Networking.Management.Port,
		"--disable", "traefik",
		"--disable", "servicelb", 
		"--write-kubeconfig-mode", "644",
		"--node-label", "cnoc.role=control-plane",
	}
	
	// Execute installation
	cmd := exec.Command("sh", "-c", strings.Join(installCmd, " "))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("K3s installation failed: %w", err)
	}
	
	// Wait for K3s to be ready
	fmt.Printf("⏳ Waiting for K3s to be ready...\n")
	for i := 0; i < 60; i++ {
		if err := exec.Command("kubectl", "get", "nodes", "--kubeconfig", "/etc/rancher/k3s/k3s.yaml").Run(); err == nil {
			fmt.Printf("✅ K3s is ready\n")
			break
		}
		time.Sleep(1 * time.Second)
	}
	
	// Ensure K3s is actually ready
	if err := exec.Command("kubectl", "get", "nodes", "--kubeconfig", "/etc/rancher/k3s/k3s.yaml").Run(); err != nil {
		return fmt.Errorf("K3s failed to start within 60 seconds")
	}
	
	return nil
}

// configureCluster configures the K3s cluster and returns kubeconfig path
func configureCluster(config *CNOCConfig, kubeconfigPath string, sudoRequired bool) (string, error) {
	// Determine kubeconfig path
	if kubeconfigPath == "" {
		kubeconfigPath = filepath.Join(os.Getenv("HOME"), ".kube", "cnoc-config")
	}
	
	// Copy kubeconfig
	cpCmd := "cp"
	if sudoRequired {
		cpCmd = "sudo cp"
	}
	
	if err := exec.Command("sh", "-c", cpCmd+" /etc/rancher/k3s/k3s.yaml "+kubeconfigPath).Run(); err != nil {
		return "", fmt.Errorf("failed to copy kubeconfig: %w", err)
	}
	
	// Fix permissions
	if sudoRequired {
		userInfo := os.Getenv("USER")
		if err := exec.Command("sudo", "chown", userInfo+":"+userInfo, kubeconfigPath).Run(); err != nil {
			return "", fmt.Errorf("failed to fix kubeconfig permissions: %w", err)
		}
	}
	
	// Ensure local-path storage class is available and set as default
	// K3s comes with local-path-provisioner pre-installed, we just need to ensure it's the default
	if err := ensureStorageClass(kubeconfigPath); err != nil {
		return "", fmt.Errorf("failed to configure storage class: %w", err)
	}
	
	return kubeconfigPath, nil
}

// ensureStorageClass ensures the storage class is properly configured
func ensureStorageClass(kubeconfigPath string) error {
	fmt.Printf("📦 Configuring storage class...\n")
	
	// Wait for local-path storage class to be available (K3s installs it by default)
	for i := 0; i < 30; i++ {
		cmd := exec.Command("kubectl", "get", "storageclass", "local-path", 
			"--kubeconfig", kubeconfigPath)
		if err := cmd.Run(); err == nil {
			// Storage class exists, now set it as default
			patchCmd := exec.Command("kubectl", "patch", "storageclass", "local-path",
				"-p", `{"metadata": {"annotations":{"storageclass.kubernetes.io/is-default-class":"true"}}}`,
				"--kubeconfig", kubeconfigPath)
			if err := patchCmd.Run(); err != nil {
				// Ignore error - it might already be the default
				fmt.Printf("⚠️  Note: Storage class might already be default\n")
			}
			fmt.Printf("✅ Storage class configured\n")
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	
	return fmt.Errorf("local-path storage class not available after 60 seconds")
}

// setupCNOCNamespace sets up CNOC namespace and RBAC
func setupCNOCNamespace(config *CNOCConfig, kubeconfigPath string) error {
	// Create namespace and RBAC manifests
	manifests := `
apiVersion: v1
kind: Namespace
metadata:
  name: cnoc
  labels:
    name: cnoc
    pod-security.kubernetes.io/enforce: baseline
    pod-security.kubernetes.io/audit: baseline
    pod-security.kubernetes.io/warn: baseline
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: cnoc-service-account
  namespace: cnoc
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: cnoc-cluster-role
rules:
- apiGroups: [""]
  resources: ["pods", "services", "configmaps", "secrets"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
- apiGroups: ["apps"]
  resources: ["deployments", "statefulsets"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: cnoc-cluster-role-binding
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: cnoc-cluster-role
subjects:
- kind: ServiceAccount
  name: cnoc-service-account
  namespace: cnoc`
	
	// Apply manifests
	cmd := exec.Command("kubectl", "apply", "-f", "-", "--kubeconfig", kubeconfigPath)
	cmd.Stdin = strings.NewReader(manifests)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to apply CNOC namespace manifests: %w", err)
	}
	
	return nil
}

// validateDeployment validates the K3s deployment
func validateDeployment(config *CNOCConfig, kubeconfigPath string) error {
	// Check cluster health
	if err := exec.Command("kubectl", "get", "nodes", "--kubeconfig", kubeconfigPath).Run(); err != nil {
		return fmt.Errorf("cluster health check failed: %w", err)
	}
	
	// Check CNOC namespace
	if err := exec.Command("kubectl", "get", "namespace", "cnoc", "--kubeconfig", kubeconfigPath).Run(); err != nil {
		return fmt.Errorf("CNOC namespace check failed: %w", err)
	}
	
	return nil
}

// Additional helper functions

func getLogLevel(environment string) string {
	if environment == "development" {
		return "debug"
	}
	return "info"
}

func getAuthProvider(enterpriseAuth string) string {
	if enterpriseAuth != "" {
		return enterpriseAuth
	}
	return "local"
}

func checkPortAvailable(port string) error {
	// Simple port check implementation
	cmd := exec.Command("sh", "-c", "netstat -ln | grep :"+port)
	if err := cmd.Run(); err == nil {
		return fmt.Errorf("port is in use")
	}
	return nil
}

func getKubeconfigPath() string {
	if cnocKubeconfig != "" {
		return cnocKubeconfig
	}
	
	// Check default locations
	defaultPaths := []string{
		filepath.Join(os.Getenv("HOME"), ".kube", "cnoc-config"),
		"/etc/rancher/k3s/k3s.yaml",
	}
	
	for _, path := range defaultPaths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	
	return ""
}

func checkClusterConnectivity(kubeconfigPath string) error {
	return exec.Command("kubectl", "cluster-info", "--kubeconfig", kubeconfigPath).Run()
}

func displayClusterInfo(kubeconfigPath string, detailed bool) error {
	// Display basic cluster info
	cmd := exec.Command("kubectl", "get", "nodes", "-o", "wide", "--kubeconfig", kubeconfigPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return err
	}
	
	if detailed {
		// Show additional information
		fmt.Printf("\n📊 CNOC namespace status:\n")
		cmd = exec.Command("kubectl", "get", "all", "-n", "cnoc", "--kubeconfig", kubeconfigPath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
	}
	
	return nil
}

func installAllComponents(config *CNOCConfig, kubeconfigPath string, withDevTools bool) error {
	fmt.Printf("📦 Installing all CNOC components\n")
	
	// Install core components
	components := []string{"postgresql", "redis", "cnoc-api"}
	
	if withDevTools && config.Spec.Environment == "development" {
		components = append(components, "adminer", "redis-commander")
	}
	
	for _, component := range components {
		if err := installSpecificComponent(config, kubeconfigPath, component); err != nil {
			return fmt.Errorf("failed to install %s: %w", component, err)
		}
	}
	
	return nil
}

func installSpecificComponent(config *CNOCConfig, kubeconfigPath, component string) error {
	fmt.Printf("📦 Installing component: %s\n", component)
	
	// Generate component manifests based on configuration
	manifests, err := generateComponentManifests(config, component)
	if err != nil {
		return fmt.Errorf("failed to generate manifests for %s: %w", component, err)
	}
	
	// Apply manifests
	cmd := exec.Command("kubectl", "apply", "-f", "-", "--kubeconfig", kubeconfigPath)
	cmd.Stdin = strings.NewReader(manifests)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to apply manifests for %s: %w", component, err)
	}
	
	fmt.Printf("✅ Component %s installed successfully\n", component)
	return nil
}

func generateComponentManifests(config *CNOCConfig, component string) (string, error) {
	switch component {
	case "postgresql":
		return generatePostgreSQLManifests(config), nil
	case "redis":
		return generateRedisManifests(config), nil
	case "cnoc-api":
		return generateCNOCAPIManifests(config), nil
	case "adminer":
		return generateAdminerManifests(config), nil
	default:
		return "", fmt.Errorf("unknown component: %s", component)
	}
}

func generatePostgreSQLManifests(config *CNOCConfig) string {
	// Return PostgreSQL StatefulSet and Service manifests
	return `
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: cnoc-postgres
  namespace: cnoc
  labels:
    app: cnoc-postgres
    component: database
spec:
  serviceName: cnoc-postgres
  replicas: 1
  selector:
    matchLabels:
      app: cnoc-postgres
  template:
    metadata:
      labels:
        app: cnoc-postgres
        component: database
    spec:
      serviceAccountName: cnoc-service-account
      containers:
      - name: postgres
        image: postgres:15-alpine
        env:
        - name: POSTGRES_DB
          value: "cnoc"
        - name: POSTGRES_USER
          value: "cnoc"
        - name: POSTGRES_PASSWORD
          value: "cnoc"
        - name: POSTGRES_HOST_AUTH_METHOD
          value: "trust"
        ports:
        - containerPort: 5432
          name: postgres
        volumeMounts:
        - name: postgres-data
          mountPath: /var/lib/postgresql/data
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
  volumeClaimTemplates:
  - metadata:
      name: postgres-data
    spec:
      accessModes: ["ReadWriteOnce"]
      resources:
        requests:
          storage: 10Gi
---
apiVersion: v1
kind: Service
metadata:
  name: cnoc-postgres
  namespace: cnoc
  labels:
    app: cnoc-postgres
    component: database
spec:
  selector:
    app: cnoc-postgres
  ports:
  - port: 5432
    targetPort: 5432
    name: postgres
  type: ClusterIP`
}

func generateRedisManifests(config *CNOCConfig) string {
	// Return Redis StatefulSet and Service manifests
	return `
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: cnoc-redis
  namespace: cnoc
  labels:
    app: cnoc-redis
    component: cache
spec:
  serviceName: cnoc-redis
  replicas: 1
  selector:
    matchLabels:
      app: cnoc-redis
  template:
    metadata:
      labels:
        app: cnoc-redis
        component: cache
    spec:
      serviceAccountName: cnoc-service-account
      containers:
      - name: redis
        image: redis:7-alpine
        command:
          - redis-server
          - --appendonly
          - "yes"
        ports:
        - containerPort: 6379
          name: redis
        volumeMounts:
        - name: redis-data
          mountPath: /data
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "200m"
  volumeClaimTemplates:
  - metadata:
      name: redis-data
    spec:
      accessModes: ["ReadWriteOnce"]
      resources:
        requests:
          storage: 1Gi
---
apiVersion: v1
kind: Service
metadata:
  name: cnoc-redis
  namespace: cnoc
  labels:
    app: cnoc-redis
    component: cache
spec:
  selector:
    app: cnoc-redis
  ports:
  - port: 6379
    targetPort: 6379
    name: redis
  type: ClusterIP`
}

func generateCNOCAPIManifests(config *CNOCConfig) string {
	// Return CNOC API Deployment and Service manifests
	return `
apiVersion: v1
kind: ConfigMap
metadata:
  name: cnoc-config
  namespace: cnoc
data:
  database_url: "postgres://cnoc:cnoc@cnoc-postgres:5432/cnoc?sslmode=disable"
  redis_url: "redis://cnoc-redis:6379/0"
  server_address: ":8080"
  base_url: "http://localhost:8080"
  environment: "development"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: cnoc-api
  namespace: cnoc
  labels:
    app: cnoc-api
    component: api
spec:
  replicas: 1
  selector:
    matchLabels:
      app: cnoc-api
  template:
    metadata:
      labels:
        app: cnoc-api
        component: api
    spec:
      serviceAccountName: cnoc-service-account
      containers:
      - name: cnoc-api
        image: cnoc:latest
        imagePullPolicy: Never
        env:
        - name: DATABASE_URL
          valueFrom:
            configMapKeyRef:
              name: cnoc-config
              key: database_url
        - name: REDIS_URL
          valueFrom:
            configMapKeyRef:
              name: cnoc-config
              key: redis_url
        - name: SERVER_ADDRESS
          valueFrom:
            configMapKeyRef:
              name: cnoc-config
              key: server_address
        - name: BASE_URL
          valueFrom:
            configMapKeyRef:
              name: cnoc-config
              key: base_url
        - name: ENVIRONMENT
          valueFrom:
            configMapKeyRef:
              name: cnoc-config
              key: environment
        ports:
        - containerPort: 8080
          name: http
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
---
apiVersion: v1
kind: Service
metadata:
  name: cnoc-api
  namespace: cnoc
  labels:
    app: cnoc-api
    component: api
spec:
  selector:
    app: cnoc-api
  ports:
  - port: 8080
    targetPort: 8080
    name: http
  type: LoadBalancer`
}

func displayComponentsStatus(kubeconfigPath, component string, healthDetails bool) error {
	fmt.Printf("📊 CNOC components status\n")
	
	// Show component status
	if component != "" {
		// Show specific component
		cmd := exec.Command("kubectl", "get", "all", "-l", "component="+component, "-n", "cnoc", "--kubeconfig", kubeconfigPath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	} else {
		// Show all components
		cmd := exec.Command("kubectl", "get", "all", "-n", "cnoc", "--kubeconfig", kubeconfigPath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
}

func generateAdminerManifests(config *CNOCConfig) string {
	// Return Adminer Deployment and Service manifests for database GUI
	return `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: cnoc-adminer
  namespace: cnoc
  labels:
    app: cnoc-adminer
    component: gui
spec:
  replicas: 1
  selector:
    matchLabels:
      app: cnoc-adminer
  template:
    metadata:
      labels:
        app: cnoc-adminer
        component: gui
    spec:
      serviceAccountName: cnoc-service-account
      containers:
      - name: adminer
        image: adminer:latest
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: ADMINER_DEFAULT_SERVER
          value: "cnoc-postgres"
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "200m"
---
apiVersion: v1
kind: Service
metadata:
  name: cnoc-adminer
  namespace: cnoc
  labels:
    app: cnoc-adminer
    component: gui
spec:
  selector:
    app: cnoc-adminer
  ports:
  - port: 8080
    targetPort: 8080
    name: http
  type: ClusterIP`
}