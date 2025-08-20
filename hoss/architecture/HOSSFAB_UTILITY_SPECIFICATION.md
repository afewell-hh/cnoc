# Hossfab CLI Utility Specification
## HOSS Configuration Management and ISO Generation Utility

**Document Type**: Detailed Technical Specification  
**Version**: 1.0  
**Date**: December 2024  
**Author**: Senior System Architect  
**Target**: Development team implementation guide

---

## Overview

The hossfab CLI utility is the core interface for HOSS configuration management and ISO generation, inspired by ONF's hhfab utility with enterprise-focused enhancements. This specification provides comprehensive technical details for implementation.

### Key Design Principles

1. **ONF-Inspired Interface**: Familiar command patterns for existing Hedgehog users
2. **Progressive Disclosure**: Simple defaults with advanced options available
3. **Enterprise Integration**: Built-in support for enterprise authentication and compliance
4. **Validation-First**: Comprehensive validation with clear error messages
5. **Air-Gapped Support**: Complete offline operation capability

---

## Command Structure Specification

### Core Commands

#### hossfab init
Initialize new HOSS configuration with template selection and component choice.

```bash
hossfab init [FLAGS] [OPTIONS]

FLAGS:
  --dev                     # Development mode with all components enabled
  --interactive, -i         # Interactive configuration wizard
  --help, -h               # Show help information

OPTIONS:
  --template <template>     # Use configuration template (enterprise, minimal, development)
  --components <list>       # Comma-separated list of components to enable
  --config <file>          # Output configuration file (default: hoss.yaml)
  --registry <registry>    # Custom registry for component artifacts
  --version <version>      # HOSS version to initialize (default: latest)

EXAMPLES:
  hossfab init --dev                                    # Development configuration
  hossfab init --template enterprise --interactive     # Enterprise template with wizard
  hossfab init --components argocd,prometheus,grafana  # Specific components only
  hossfab init --config production.yaml --registry registry.company.com
```

**Implementation Details**:
```go
type InitCommand struct {
    Template     string   `flag:"template" short:"t" default:"enterprise"`
    Components   []string `flag:"components" short:"c"`
    Config       string   `flag:"config" default:"hoss.yaml"`
    Registry     string   `flag:"registry" short:"r"`
    Version      string   `flag:"version" short:"v" default:"latest"`
    Dev          bool     `flag:"dev" short:"d"`
    Interactive  bool     `flag:"interactive" short:"i"`
}

func (cmd *InitCommand) Execute(ctx context.Context) error {
    // 1. Load template configuration
    template, err := cmd.loadTemplate()
    if err != nil {
        return fmt.Errorf("failed to load template: %w", err)
    }
    
    // 2. Apply component selection
    if len(cmd.Components) > 0 {
        template.Components = cmd.filterComponents(template.Components)
    }
    
    // 3. Run interactive wizard if requested
    if cmd.Interactive {
        template, err = cmd.runInteractiveWizard(template)
        if err != nil {
            return fmt.Errorf("interactive wizard failed: %w", err)
        }
    }
    
    // 4. Generate configuration files
    return cmd.generateConfiguration(template)
}
```

#### hossfab validate
Validate HOSS configuration with comprehensive error reporting.

```bash
hossfab validate [FLAGS] [OPTIONS]

FLAGS:
  --strict                 # Strict validation including deployment tests
  --enterprise            # Enterprise-specific validation rules
  --quiet, -q             # Suppress non-error output
  --help, -h              # Show help information

OPTIONS:
  --config <file>         # Configuration file to validate (default: hoss.yaml)
  --schema <file>         # Custom schema file for validation
  --output <format>       # Output format (text, json, yaml) (default: text)
  --platform <platform>   # Platform-specific validation (qemu, vmware, aws, etc.)

EXAMPLES:
  hossfab validate                                      # Basic validation
  hossfab validate --strict --enterprise               # Full enterprise validation
  hossfab validate --config production.yaml --output json
  hossfab validate --platform vmware --strict
```

**Validation Pipeline Implementation**:
```go
type ValidateCommand struct {
    Config      string `flag:"config" short:"c" default:"hoss.yaml"`
    Schema      string `flag:"schema" short:"s"`
    Output      string `flag:"output" short:"o" default:"text"`
    Platform    string `flag:"platform" short:"p"`
    Strict      bool   `flag:"strict"`
    Enterprise  bool   `flag:"enterprise"`
    Quiet       bool   `flag:"quiet" short:"q"`
}

type ValidationResult struct {
    Phase       string                 `json:"phase"`
    Status      string                 `json:"status"`
    Errors      []ValidationError      `json:"errors,omitempty"`
    Warnings    []ValidationWarning    `json:"warnings,omitempty"`
    Duration    time.Duration          `json:"duration"`
    Details     map[string]interface{} `json:"details,omitempty"`
}

func (cmd *ValidateCommand) Execute(ctx context.Context) error {
    validator := &ValidationPipeline{
        SchemaValidator:     NewSchemaValidator(cmd.Schema),
        BusinessValidator:   NewBusinessValidator(cmd.Enterprise),
        DeploymentValidator: NewDeploymentValidator(cmd.Platform),
        OutputFormatter:     NewOutputFormatter(cmd.Output),
    }
    
    config, err := LoadConfiguration(cmd.Config)
    if err != nil {
        return fmt.Errorf("failed to load configuration: %w", err)
    }
    
    results, err := validator.Validate(ctx, config, cmd.Strict)
    if err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }
    
    return validator.OutputFormatter.Format(results)
}
```

#### hossfab build
Generate bootable ISO with selected components and configuration.

```bash
hossfab build [FLAGS] [OPTIONS]

FLAGS:
  --air-gapped            # Build for air-gapped deployment
  --force                 # Force rebuild without validation
  --verbose, -v           # Verbose build output
  --help, -h              # Show help information

OPTIONS:
  --config <file>         # Configuration file (default: hoss.yaml)
  --output <file>         # Output ISO file (default: hoss-<version>.iso)
  --mode <mode>           # Build mode (iso, vm, container) (default: iso)
  --platform <platform>   # Target platform (x86_64, aarch64) (default: x86_64)
  --registry <registry>   # Component registry URL
  --cache-dir <dir>       # Build cache directory (default: .hoss/cache)
  --work-dir <dir>        # Working directory (default: .hoss/work)

EXAMPLES:
  hossfab build                                         # Standard ISO build
  hossfab build --air-gapped --registry registry.company.com
  hossfab build --output enterprise-v1.0.iso --verbose
  hossfab build --mode vm --platform aarch64
```

**Build Pipeline Implementation**:
```go
type BuildCommand struct {
    Config      string `flag:"config" short:"c" default:"hoss.yaml"`
    Output      string `flag:"output" short:"o"`
    Mode        string `flag:"mode" short:"m" default:"iso"`
    Platform    string `flag:"platform" short:"p" default:"x86_64"`
    Registry    string `flag:"registry" short:"r"`
    CacheDir    string `flag:"cache-dir" default:".hoss/cache"`
    WorkDir     string `flag:"work-dir" default:".hoss/work"`
    AirGapped   bool   `flag:"air-gapped"`
    Force       bool   `flag:"force"`
    Verbose     bool   `flag:"verbose" short:"v"`
}

type BuildPipeline struct {
    ConfigProcessor    *ConfigProcessor
    ComponentResolver  *ComponentResolver
    ArtifactManager    *ArtifactManager
    ISOGenerator       *ISOGenerator
    Validator          *ValidationPipeline
}

func (cmd *BuildCommand) Execute(ctx context.Context) error {
    pipeline := &BuildPipeline{
        ConfigProcessor:   NewConfigProcessor(cmd.Config),
        ComponentResolver: NewComponentResolver(cmd.Registry),
        ArtifactManager:   NewArtifactManager(cmd.CacheDir, cmd.WorkDir),
        ISOGenerator:      NewISOGenerator(cmd.Platform),
        Validator:         NewValidationPipeline(),
    }
    
    // 1. Process configuration
    config, err := pipeline.ConfigProcessor.Process(ctx)
    if err != nil {
        return fmt.Errorf("configuration processing failed: %w", err)
    }
    
    // 2. Validate configuration (unless forced)
    if !cmd.Force {
        if err := pipeline.Validator.Validate(ctx, config, false); err != nil {
            return fmt.Errorf("validation failed: %w", err)
        }
    }
    
    // 3. Resolve components and dependencies
    components, err := pipeline.ComponentResolver.Resolve(ctx, config.Components)
    if err != nil {
        return fmt.Errorf("component resolution failed: %w", err)
    }
    
    // 4. Download and prepare artifacts
    artifacts, err := pipeline.ArtifactManager.PrepareArtifacts(ctx, components, cmd.AirGapped)
    if err != nil {
        return fmt.Errorf("artifact preparation failed: %w", err)
    }
    
    // 5. Generate ISO
    outputFile := cmd.Output
    if outputFile == "" {
        outputFile = fmt.Sprintf("hoss-%s.iso", config.Version)
    }
    
    return pipeline.ISOGenerator.Generate(ctx, config, artifacts, outputFile)
}
```

#### hossfab test
Test generated ISO across multiple platforms and scenarios.

```bash
hossfab test [FLAGS] [OPTIONS]

FLAGS:
  --verbose, -v           # Verbose test output
  --fail-fast             # Stop on first test failure
  --parallel              # Run tests in parallel
  --help, -h              # Show help information

OPTIONS:
  --iso <file>            # ISO file to test (default: latest generated)
  --platform <platform>   # Platform to test (qemu, vmware, aws, all) (default: qemu)
  --suite <suite>         # Test suite (smoke, full, security) (default: smoke)
  --timeout <duration>    # Test timeout (default: 30m)
  --output <format>       # Output format (text, json, junit) (default: text)
  --config <file>         # Configuration file for test parameters

EXAMPLES:
  hossfab test                                          # Basic smoke tests
  hossfab test --platform all --suite full --parallel
  hossfab test --iso enterprise-v1.0.iso --suite security
  hossfab test --timeout 60m --output junit --config test-config.yaml
```

**Testing Framework Implementation**:
```go
type TestCommand struct {
    ISO        string `flag:"iso" short:"i"`
    Platform   string `flag:"platform" short:"p" default:"qemu"`
    Suite      string `flag:"suite" short:"s" default:"smoke"`
    Timeout    string `flag:"timeout" short:"t" default:"30m"`
    Output     string `flag:"output" short:"o" default:"text"`
    Config     string `flag:"config" short:"c"`
    Verbose    bool   `flag:"verbose" short:"v"`
    FailFast   bool   `flag:"fail-fast"`
    Parallel   bool   `flag:"parallel"`
}

type TestSuite struct {
    Name      string      `yaml:"name"`
    Platforms []string    `yaml:"platforms"`
    Tests     []TestCase  `yaml:"tests"`
    Timeout   string      `yaml:"timeout"`
    Setup     []string    `yaml:"setup"`
    Teardown  []string    `yaml:"teardown"`
}

type TestCase struct {
    Name        string            `yaml:"name"`
    Description string            `yaml:"description"`
    Type        string            `yaml:"type"`  // boot, install, component, security
    Command     string            `yaml:"command"`
    Expected    map[string]string `yaml:"expected"`
    Timeout     string            `yaml:"timeout"`
    Retry       int               `yaml:"retry"`
}

func (cmd *TestCommand) Execute(ctx context.Context) error {
    // Load test configuration
    testConfig, err := cmd.loadTestConfig()
    if err != nil {
        return fmt.Errorf("failed to load test config: %w", err)
    }
    
    // Initialize test runner
    runner := &TestRunner{
        ISO:       cmd.ISO,
        Platform:  cmd.Platform,
        Timeout:   cmd.parseTimeout(),
        Verbose:   cmd.Verbose,
        FailFast:  cmd.FailFast,
        Parallel:  cmd.Parallel,
    }
    
    // Run test suite
    results, err := runner.RunSuite(ctx, testConfig.GetSuite(cmd.Suite))
    if err != nil {
        return fmt.Errorf("test execution failed: %w", err)
    }
    
    // Format and output results
    formatter := NewResultFormatter(cmd.Output)
    return formatter.Format(results)
}
```

### Advanced Commands

#### hossfab components
Manage HEMC components with detailed information and operations.

```bash
hossfab components <subcommand> [FLAGS] [OPTIONS]

SUBCOMMANDS:
  list                    # List available components
  info                    # Show component information
  add                     # Add component to configuration
  remove                  # Remove component from configuration
  update                  # Update component versions
  validate                # Validate component configuration

EXAMPLES:
  hossfab components list --available                   # List all available components
  hossfab components info argocd                        # Show ArgoCD component details
  hossfab components add prometheus --version v2.47.0   # Add specific version
  hossfab components remove netbox                      # Remove NetBox component
  hossfab components update --all                       # Update all components
  hossfab components validate --config production.yaml  # Validate component config
```

#### hossfab enterprise-config
Configure enterprise-specific settings and integrations.

```bash
hossfab enterprise-config <subcommand> [FLAGS] [OPTIONS]

SUBCOMMANDS:
  auth                    # Configure authentication providers
  security                # Configure security settings
  compliance              # Configure compliance standards
  networking              # Configure enterprise networking
  monitoring              # Configure external monitoring

EXAMPLES:
  hossfab enterprise-config auth --provider ldap --interactive
  hossfab enterprise-config security --standard soc2 --strict
  hossfab enterprise-config compliance --validate --report
  hossfab enterprise-config networking --proxy http://proxy.company.com:8080
```

#### hossfab air-gap
Manage air-gapped deployment preparation and synchronization.

```bash
hossfab air-gap <subcommand> [FLAGS] [OPTIONS]

SUBCOMMANDS:
  prepare                 # Prepare air-gapped deployment bundle
  sync                    # Synchronize with online registry
  validate                # Validate air-gapped bundle
  export                  # Export component artifacts
  import                  # Import component artifacts

EXAMPLES:
  hossfab air-gap prepare --registry registry.company.com --output hoss-airgap.tar
  hossfab air-gap sync --bundle hoss-airgap.tar --target-registry offline-registry.local
  hossfab air-gap validate --bundle hoss-airgap.tar --config production.yaml
```

---

## Configuration Management System

### Multi-Document YAML Architecture

Following ONF patterns with enterprise enhancements:

```yaml
# Document 1: HOSS Control Node Configuration
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSControlNode
metadata:
  name: hoss-control-1
  namespace: hoss
  labels:
    deployment.mode: production
    platform.type: vmware
spec:
  # Bootstrap configuration
  bootstrap:
    disk: "/dev/sda"                    # Required: Target installation disk
    hostname: "hoss-controller"         # Optional: Default auto-generated
    timezone: "UTC"                     # Optional: Default UTC
    keyboard: "us"                      # Optional: Default us
    locale: "en_US.UTF-8"              # Optional: Default en_US.UTF-8
  
  # Network configuration
  networking:
    management:
      interface: "enp1s0"               # Required: Management interface
      ip: "dhcp"                        # Optional: DHCP or static config
      netmask: "255.255.255.0"          # Required if static IP
      gateway: "192.168.1.1"            # Required if static IP
      dns: ["8.8.8.8", "8.8.4.4"]      # Optional: DNS servers
      vlan: 100                         # Optional: VLAN tagging
    external:
      interface: "enp2s0"               # Optional: External access interface
      ip: "dhcp"                        # Optional: External IP configuration
      vlan: 200                         # Optional: External VLAN
    
  # Storage configuration
  storage:
    root_size: "50Gi"                   # Optional: Root filesystem size
    persistent_volume_size: "100Gi"     # Optional: Default 100Gi
    storage_class: "local-path"         # Optional: Default local-path
    backup_retention: "30d"             # Optional: Default 30 days
    encryption: true                    # Optional: Enable encryption
  
  # Hardware configuration
  hardware:
    cpu_cores: 4                        # Optional: Minimum CPU cores
    memory: "8Gi"                       # Optional: Minimum memory
    disk_type: "ssd"                    # Optional: Preferred disk type
    
  # Security configuration
  security:
    secure_boot: true                   # Optional: Enable secure boot
    tpm_required: false                 # Optional: Require TPM
    fips_mode: false                    # Optional: Enable FIPS mode

---
# Document 2: HEMC Component Configuration
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSConfiguration
metadata:
  name: enterprise-config
  namespace: hoss
  labels:
    config.type: enterprise
    compliance.standard: soc2
spec:
  # Global configuration
  mode: "production"                    # Required: production, development, test
  version: "1.0.0"                      # Required: HOSS version
  registry: "registry.company.com"      # Optional: Component registry
  
  # Component selection and configuration
  components:
    # GitOps Engine - ArgoCD
    argocd:
      enabled: true                     # Optional: Default true
      version: "v2.9.0"                 # Optional: Latest stable
      namespace: "argocd"               # Optional: Default argocd
      replicas: 2                       # Optional: Default 2 for HA
      resources:
        requests:
          cpu: "250m"                   # Optional: CPU request
          memory: "512Mi"               # Optional: Memory request
        limits:
          cpu: "500m"                   # Optional: CPU limit
          memory: "1Gi"                 # Optional: Memory limit
      configuration:
        admin_password: "generated"     # Optional: Auto-generated secure
        repositories: []                # Optional: Configured post-deployment
        projects: []                    # Optional: ArgoCD projects
        sso_provider: "ldap"            # Optional: Enterprise SSO
        rbac_policy: "enterprise"       # Optional: Enterprise RBAC
        notifications:
          enabled: true                 # Optional: Enable notifications
          slack_webhook: ""             # Optional: Slack webhook URL
        security:
          tls_enabled: true             # Optional: Enable TLS
          certificate_issuer: "letsencrypt" # Optional: Certificate issuer
    
    # Monitoring Stack - Prometheus
    prometheus:
      enabled: true                     # Optional: Default true
      version: "v2.47.0"                # Optional: Latest stable
      namespace: "monitoring"           # Optional: Default monitoring
      replicas: 2                       # Optional: Default 2 for HA
      resources:
        requests:
          cpu: "500m"                   # Optional: CPU request
          memory: "1Gi"                 # Optional: Memory request
        limits:
          cpu: "1000m"                  # Optional: CPU limit
          memory: "2Gi"                 # Optional: Memory limit
      configuration:
        retention: "30d"                # Optional: Default 30 days
        storage_size: "50Gi"            # Optional: Default 50Gi
        storage_class: "fast-ssd"       # Optional: Storage class
        scrape_interval: "30s"          # Optional: Default 30s
        evaluation_interval: "30s"      # Optional: Default 30s
        alerting_rules: "hedgehog"      # Optional: Hedgehog-specific rules
        external_labels:
          cluster: "hoss-controller"    # Optional: External labels
          environment: "production"     # Optional: Environment label
        remote_write: []                # Optional: Remote write config
        
    # Visualization - Grafana
    grafana:
      enabled: true                     # Optional: Default true
      version: "v10.2.0"                # Optional: Latest stable
      namespace: "monitoring"           # Optional: Default monitoring
      replicas: 2                       # Optional: Default 2 for HA
      resources:
        requests:
          cpu: "250m"                   # Optional: CPU request
          memory: "512Mi"               # Optional: Memory request
        limits:
          cpu: "500m"                   # Optional: CPU limit
          memory: "1Gi"                 # Optional: Memory limit
      configuration:
        admin_password: "generated"     # Optional: Auto-generated secure
        database:
          type: "postgres"              # Optional: Database type
          host: "postgresql.monitoring" # Optional: Database host
          size: "10Gi"                  # Optional: Database size
        dashboards:
          hedgehog_fabric: true         # Optional: Default true
          system_monitoring: true       # Optional: Default true
          network_topology: true        # Optional: Default true
          custom_dashboards: []         # Optional: Custom dashboards
        plugins:
          - "grafana-piechart-panel"    # Optional: Additional plugins
          - "grafana-worldmap-panel"    # Optional: Additional plugins
        auth:
          ldap_enabled: true            # Optional: LDAP authentication
          oauth_enabled: false          # Optional: OAuth authentication
          
    # Network Source of Truth - NetBox
    netbox:
      enabled: false                    # Optional: Default false (customer existing)
      version: "v3.6.0"                 # Optional: Latest stable
      namespace: "netbox"               # Optional: Default netbox
      replicas: 2                       # Optional: Default 2 for HA
      resources:
        requests:
          cpu: "500m"                   # Optional: CPU request
          memory: "1Gi"                 # Optional: Memory request
        limits:
          cpu: "1000m"                  # Optional: CPU limit
          memory: "2Gi"                 # Optional: Memory limit
      configuration:
        admin_password: "generated"     # Optional: Auto-generated secure
        secret_key: "generated"         # Optional: Auto-generated
        allowed_hosts: ["*"]            # Optional: Allowed hosts
        debug: false                    # Optional: Debug mode
        database:
          type: "postgresql"            # Optional: Default postgresql
          host: "postgresql.netbox"     # Optional: Database host
          size: "20Gi"                  # Optional: Default 20Gi
          backup_enabled: true          # Optional: Enable backups
        redis:
          size: "2Gi"                   # Optional: Default 2Gi
          replicas: 2                   # Optional: Redis replicas
        plugins:
          - "netbox-hedgehog-plugin"    # Required: HNP integration
        plugin_config:
          netbox_hedgehog_plugin:
            git_repositories: []        # Optional: Git repositories
            argocd_integration:
              enabled: true             # Optional: ArgoCD integration
              server: ""                # Optional: ArgoCD server URL
            monitoring_integration:
              prometheus_url: ""        # Optional: Prometheus URL
              grafana_url: ""           # Optional: Grafana URL
              
    # Certificate Management - cert-manager
    cert_manager:
      enabled: true                     # Optional: Default true
      version: "v1.13.0"                # Optional: Latest stable
      namespace: "cert-manager"         # Optional: Default cert-manager
      replicas: 2                       # Optional: Default 2 for HA
      resources:
        requests:
          cpu: "100m"                   # Optional: CPU request
          memory: "128Mi"               # Optional: Memory request
        limits:
          cpu: "200m"                   # Optional: CPU limit
          memory: "256Mi"               # Optional: Memory limit
      configuration:
        cluster_issuer: "letsencrypt"   # Optional: Default cluster issuer
        enterprise_ca: false            # Optional: Enterprise CA integration
        dns_provider: "cloudflare"      # Optional: DNS-01 challenge provider
        issuers:
          - name: "letsencrypt-prod"    # Optional: Production issuer
            type: "acme"
            server: "https://acme-v02.api.letsencrypt.org/directory"
            email: "admin@company.com"
            dns_provider: "cloudflare"
          - name: "enterprise-ca"       # Optional: Enterprise CA issuer
            type: "ca"
            secret_name: "enterprise-ca-key-pair"
            
    # Ingress Controller - NGINX
    nginx_ingress:
      enabled: true                     # Optional: Default true
      version: "v1.9.0"                 # Optional: Latest stable
      namespace: "nginx-ingress"        # Optional: Default nginx-ingress
      replicas: 2                       # Optional: Default 2 for HA
      resources:
        requests:
          cpu: "250m"                   # Optional: CPU request
          memory: "256Mi"               # Optional: Memory request
        limits:
          cpu: "500m"                   # Optional: CPU limit
          memory: "512Mi"               # Optional: Memory limit
      configuration:
        service_type: "LoadBalancer"    # Optional: Service type
        ssl_protocols: "TLSv1.2 TLSv1.3" # Optional: SSL protocols
        ssl_ciphers: "ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256"
        force_ssl_redirect: true        # Optional: Force SSL redirect
        use_http2: true                 # Optional: Enable HTTP/2
        client_max_body_size: "100m"    # Optional: Max body size
        rate_limiting:
          enabled: true                 # Optional: Enable rate limiting
          requests_per_minute: 100      # Optional: Requests per minute
          burst: 200                    # Optional: Burst limit
        
    # Storage Management - Longhorn
    storage:
      provider: "longhorn"              # Optional: Default longhorn
      version: "v1.5.0"                 # Optional: Latest stable
      namespace: "longhorn-system"      # Optional: Default longhorn-system
      resources:
        requests:
          cpu: "250m"                   # Optional: CPU request
          memory: "512Mi"               # Optional: Memory request
        limits:
          cpu: "500m"                   # Optional: CPU limit
          memory: "1Gi"                 # Optional: Memory limit
      configuration:
        replica_count: 2                # Optional: Default 2
        backup_target: "s3://hoss-backups@us-west-2/" # Optional: Cloud backup
        backup_retention: "30d"         # Optional: Default 30 days
        storage_classes:
          - name: "longhorn"            # Optional: Default storage class
            replica_count: 2
            parameters:
              fsType: "ext4"
              numberOfReplicas: "2"
          - name: "longhorn-fast"       # Optional: Fast storage class
            replica_count: 2
            parameters:
              fsType: "ext4"
              numberOfReplicas: "2"
              diskSelector: "ssd"
        backup_schedules:
          - name: "daily-backup"        # Optional: Daily backup schedule
            cron: "0 2 * * *"
            retain: 30
          - name: "weekly-backup"       # Optional: Weekly backup schedule
            cron: "0 3 * * 0"
            retain: 12

---
# Document 3: Enterprise Integration Configuration
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSEnterpriseConfig
metadata:
  name: enterprise-integration
  namespace: hoss
  labels:
    config.type: enterprise
    compliance.framework: soc2
spec:
  # Authentication configuration
  authentication:
    provider: "ldap"                    # Optional: ldap, saml, oidc
    
    # LDAP configuration
    ldap:
      enabled: true                     # Optional: Enable LDAP
      servers:
        - host: "ldap.company.com"      # Required if LDAP
          port: 389                     # Optional: Default 389
          use_tls: true                 # Optional: Use TLS
          tls_config:
            ca_cert_path: "/etc/ssl/certs/company-ca.pem"
            verify_peer: true           # Optional: Verify peer
      bind_dn: "cn=hoss-service,ou=services,dc=company,dc=com" # Required if LDAP
      bind_password: "secure-password" # Required if LDAP
      search_base: "dc=company,dc=com" # Required if LDAP
      search_filter: "(&(objectClass=person)(uid={username}))" # Optional: Search filter
      attributes:
        username: "uid"                 # Optional: Username attribute
        email: "mail"                   # Optional: Email attribute
        display_name: "displayName"     # Optional: Display name attribute
        groups: "memberOf"              # Optional: Groups attribute
      group_mappings:
        - ldap_group: "cn=hoss-admins,ou=groups,dc=company,dc=com"
          kubernetes_group: "system:masters"
        - ldap_group: "cn=hoss-operators,ou=groups,dc=company,dc=com"
          kubernetes_group: "hoss:operators"
        - ldap_group: "cn=hoss-viewers,ou=groups,dc=company,dc=com"
          kubernetes_group: "hoss:viewers"
          
    # SAML configuration
    saml:
      enabled: false                    # Optional: Enable SAML
      idp:
        entity_id: "https://idp.company.com/saml/metadata" # Required if SAML
        sso_url: "https://idp.company.com/saml/sso"        # Required if SAML
        slo_url: "https://idp.company.com/saml/slo"        # Optional: Single logout
        certificate: |                  # Required if SAML
          -----BEGIN CERTIFICATE-----
          MIIDXTCCAkWgAwIBAgIJAKoK/OvfOUHNMA0GCSqGSIb3DQEBCwUAMEUxCzAJBgNV
          ...
          -----END CERTIFICATE-----
      sp:
        entity_id: "https://hoss.company.com/saml/metadata" # Required if SAML
        acs_url: "https://hoss.company.com/saml/acs"        # Required if SAML
        sls_url: "https://hoss.company.com/saml/sls"        # Optional: Single logout
        certificate: "generated"       # Optional: Auto-generated
        private_key: "generated"        # Optional: Auto-generated
      attribute_mappings:
        username: "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name"
        email: "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"
        groups: "http://schemas.microsoft.com/ws/2008/06/identity/claims/groups"
        
    # Multi-factor authentication
    mfa:
      enabled: false                    # Optional: Enable MFA
      providers:
        - type: "totp"                  # Optional: TOTP provider
          issuer: "HOSS Controller"     # Optional: TOTP issuer
        - type: "webauthn"              # Optional: WebAuthn provider
          rp_id: "hoss.company.com"     # Optional: Relying party ID
          
  # Networking configuration
  networking:
    # Proxy configuration
    proxy:
      enabled: true                     # Optional: Enable proxy
      http_proxy: "http://proxy.company.com:8080"   # Optional: HTTP proxy
      https_proxy: "http://proxy.company.com:8080"  # Optional: HTTPS proxy
      no_proxy: "localhost,127.0.0.1,.company.com" # Optional: Proxy bypass
      
    # DNS configuration
    dns:
      servers: ["10.0.0.1", "10.0.0.2"] # Optional: Custom DNS servers
      search_domains: ["company.com", "internal.company.com"] # Optional: Search domains
      
    # NTP configuration
    ntp:
      enabled: true                     # Optional: Enable NTP
      servers:                          # Optional: NTP servers
        - "time.company.com"
        - "time1.company.com"
        - "time2.company.com"
      timezone: "America/New_York"      # Optional: Timezone
      
    # Firewall configuration
    firewall:
      enabled: true                     # Optional: Enable firewall
      default_policy: "drop"            # Optional: Default policy
      rules:
        - name: "allow-ssh"             # Optional: Firewall rules
          port: 22
          protocol: "tcp"
          source: "10.0.0.0/8"
          action: "accept"
        - name: "allow-kubernetes-api"
          port: 6443
          protocol: "tcp"
          source: "10.0.0.0/8"
          action: "accept"
          
  # Security configuration
  security:
    # Compliance framework
    compliance_standard: "soc2"         # Optional: soc2, hipaa, pci
    
    # Network policies
    network_policies:
      mode: "strict"                    # Optional: strict, moderate, permissive
      default_deny: true                # Optional: Default deny all
      allowed_egress:                   # Optional: Allowed egress
        - "dns"
        - "ntp"
        - "proxy.company.com"
      denied_ingress: []                # Optional: Denied ingress
      
    # Pod security
    pod_security:
      standard: "restricted"            # Optional: restricted, baseline, privileged
      run_as_non_root: true             # Optional: Run as non-root
      read_only_root_fs: true           # Optional: Read-only root filesystem
      allow_privileged: false           # Optional: Allow privileged containers
      require_seccomp: true             # Optional: Require seccomp
      
    # Encryption configuration
    encryption:
      at_rest: true                     # Optional: Default true
      in_transit: true                  # Optional: Default true
      key_management: "kubernetes"      # Optional: kubernetes, vault, external
      cipher_suites:                    # Optional: Cipher suites
        - "TLS_AES_128_GCM_SHA256"
        - "TLS_AES_256_GCM_SHA384"
        - "TLS_CHACHA20_POLY1305_SHA256"
        
    # Audit logging
    audit:
      enabled: true                     # Optional: Enable audit logging
      log_level: "Request"              # Optional: Audit log level
      retention: "90d"                  # Optional: Audit log retention
      backends:
        - type: "log"                   # Optional: Log backend
          path: "/var/log/audit.log"
        - type: "webhook"               # Optional: Webhook backend
          url: "https://siem.company.com/webhook"
          
  # Monitoring configuration
  monitoring:
    # External monitoring integration
    external_prometheus: "https://prometheus.company.com" # Optional: External Prometheus
    external_loki: "https://loki.company.com"             # Optional: External Loki
    external_grafana: "https://grafana.company.com"       # Optional: External Grafana
    
    # Metrics configuration
    metrics:
      retention: "90d"                  # Optional: Default 90 days
      scrape_interval: "30s"            # Optional: Scrape interval
      evaluation_interval: "30s"        # Optional: Evaluation interval
      
    # Alerting configuration
    alerting:
      enabled: true                     # Optional: Enable alerting
      webhook_url: "https://alerts.company.com/webhook"    # Optional: Alert webhook
      email_smtp: "smtp.company.com"                       # Optional: SMTP server
      slack_webhook: "https://hooks.slack.com/services/..." # Optional: Slack webhook
      alert_rules:
        - name: "high-cpu-usage"        # Optional: Alert rules
          expr: "cpu_usage > 80"
          for: "5m"
          severity: "warning"
        - name: "pod-crash-looping"
          expr: "increase(pod_restart_count[1h]) > 5"
          for: "1m"
          severity: "critical"
          
    # Health checks
    health_checks:
      enabled: true                     # Optional: Enable health checks
      interval: "30s"                   # Optional: Health check interval
      timeout: "10s"                    # Optional: Health check timeout
      endpoints:
        - name: "kubernetes-api"        # Optional: Health check endpoints
          url: "https://localhost:6443/healthz"
          expected_status: 200
        - name: "argocd"
          url: "https://argocd.hoss.company.com/healthz"
          expected_status: 200
```

### Configuration Templates

**Enterprise Template**:
```yaml
# Enterprise production template
metadata:
  name: "enterprise"
  description: "Production-ready enterprise configuration"
  version: "1.0.0"
  
defaults:
  mode: "production"
  components:
    argocd:
      enabled: true
      replicas: 2
      resources:
        requests: { cpu: "250m", memory: "512Mi" }
        limits: { cpu: "500m", memory: "1Gi" }
    prometheus:
      enabled: true
      replicas: 2
      retention: "30d"
      storage_size: "50Gi"
    grafana:
      enabled: true
      replicas: 2
      dashboards:
        hedgehog_fabric: true
        system_monitoring: true
    cert_manager:
      enabled: true
      cluster_issuer: "letsencrypt"
    nginx_ingress:
      enabled: true
      replicas: 2
      ssl_protocols: "TLSv1.2 TLSv1.3"
    storage:
      provider: "longhorn"
      replica_count: 2
      backup_target: "s3://hoss-backups"
      
  enterprise:
    authentication:
      provider: "ldap"
    security:
      compliance_standard: "soc2"
      network_policies:
        mode: "strict"
      pod_security:
        standard: "restricted"
      encryption:
        at_rest: true
        in_transit: true
```

**Minimal Template**:
```yaml
# Minimal configuration template
metadata:
  name: "minimal"
  description: "Minimal configuration for testing and development"
  version: "1.0.0"
  
defaults:
  mode: "development"
  components:
    argocd:
      enabled: true
      replicas: 1
    prometheus:
      enabled: true
      replicas: 1
      retention: "7d"
      storage_size: "10Gi"
    grafana:
      enabled: true
      replicas: 1
    cert_manager:
      enabled: true
    nginx_ingress:
      enabled: true
      replicas: 1
    storage:
      provider: "longhorn"
      replica_count: 1
      
  enterprise:
    authentication:
      provider: "local"
    security:
      compliance_standard: "none"
      network_policies:
        mode: "permissive"
      pod_security:
        standard: "baseline"
```

**Development Template**:
```yaml
# Development configuration template
metadata:
  name: "development"
  description: "Development configuration with all components"
  version: "1.0.0"
  
defaults:
  mode: "development"
  components:
    argocd:
      enabled: true
      replicas: 1
      configuration:
        admin_password: "admin123"
    prometheus:
      enabled: true
      replicas: 1
      retention: "7d"
      storage_size: "10Gi"
    grafana:
      enabled: true
      replicas: 1
      configuration:
        admin_password: "admin123"
    netbox:
      enabled: true
      replicas: 1
      configuration:
        admin_password: "admin123"
    cert_manager:
      enabled: true
    nginx_ingress:
      enabled: true
      replicas: 1
    storage:
      provider: "longhorn"
      replica_count: 1
      
  enterprise:
    authentication:
      provider: "local"
    security:
      compliance_standard: "none"
      network_policies:
        mode: "permissive"
      pod_security:
        standard: "baseline"
```

---

## Validation Framework

### Progressive Validation Pipeline

The validation system implements three phases of progressive validation:

#### Phase 1: Schema Validation
Validates YAML syntax, structure, and data types.

```go
type SchemaValidator struct {
    schemaLoader *SchemaLoader
    validator    *jsonschema.Validator
}

func (sv *SchemaValidator) Validate(config *HOSSConfig) error {
    // Load appropriate schema
    schema, err := sv.schemaLoader.LoadSchema(config.APIVersion, config.Kind)
    if err != nil {
        return fmt.Errorf("failed to load schema: %w", err)
    }
    
    // Convert config to JSON for validation
    configJSON, err := json.Marshal(config)
    if err != nil {
        return fmt.Errorf("failed to marshal config: %w", err)
    }
    
    // Validate against schema
    result := sv.validator.Validate(schema, configJSON)
    if !result.Valid() {
        return fmt.Errorf("schema validation failed: %v", result.Errors)
    }
    
    return nil
}
```

#### Phase 2: Business Rule Validation
Validates component compatibility, dependency resolution, and business logic.

```go
type BusinessValidator struct {
    componentRegistry *ComponentRegistry
    dependencyGraph   *DependencyGraph
    resourceCalculator *ResourceCalculator
}

func (bv *BusinessValidator) Validate(config *HOSSConfig) error {
    // Validate component compatibility
    if err := bv.validateComponentCompatibility(config); err != nil {
        return fmt.Errorf("component compatibility validation failed: %w", err)
    }
    
    // Validate dependency resolution
    if err := bv.validateDependencies(config); err != nil {
        return fmt.Errorf("dependency validation failed: %w", err)
    }
    
    // Validate resource requirements
    if err := bv.validateResourceRequirements(config); err != nil {
        return fmt.Errorf("resource validation failed: %w", err)
    }
    
    // Validate enterprise configuration
    if err := bv.validateEnterpriseConfig(config); err != nil {
        return fmt.Errorf("enterprise configuration validation failed: %w", err)
    }
    
    return nil
}

func (bv *BusinessValidator) validateComponentCompatibility(config *HOSSConfig) error {
    enabledComponents := bv.getEnabledComponents(config)
    
    for _, component := range enabledComponents {
        // Check version compatibility
        if !bv.componentRegistry.IsVersionSupported(component.Name, component.Version) {
            return fmt.Errorf("component %s version %s is not supported", 
                component.Name, component.Version)
        }
        
        // Check component conflicts
        conflicts := bv.componentRegistry.GetConflicts(component.Name)
        for _, conflict := range conflicts {
            if bv.isComponentEnabled(enabledComponents, conflict) {
                return fmt.Errorf("component %s conflicts with %s", 
                    component.Name, conflict)
            }
        }
    }
    
    return nil
}
```

#### Phase 3: Deployment Validation
Validates deployment feasibility and platform compatibility.

```go
type DeploymentValidator struct {
    platformTester *PlatformTester
    resourceChecker *ResourceChecker
    networkValidator *NetworkValidator
}

func (dv *DeploymentValidator) Validate(config *HOSSConfig) error {
    // Platform compatibility validation
    if err := dv.validatePlatformCompatibility(config); err != nil {
        return fmt.Errorf("platform compatibility validation failed: %w", err)
    }
    
    // Resource availability validation
    if err := dv.validateResourceAvailability(config); err != nil {
        return fmt.Errorf("resource availability validation failed: %w", err)
    }
    
    // Network configuration validation
    if err := dv.validateNetworkConfiguration(config); err != nil {
        return fmt.Errorf("network configuration validation failed: %w", err)
    }
    
    return nil
}
```

### Error Handling and User Feedback

```go
type ValidationError struct {
    Phase     string            `json:"phase"`
    Component string            `json:"component"`
    Field     string            `json:"field"`
    Message   string            `json:"message"`
    Severity  string            `json:"severity"`
    Code      string            `json:"code"`
    Context   map[string]string `json:"context"`
}

type ValidationResult struct {
    Valid    bool               `json:"valid"`
    Errors   []ValidationError  `json:"errors"`
    Warnings []ValidationError  `json:"warnings"`
    Summary  ValidationSummary  `json:"summary"`
}

type ValidationSummary struct {
    TotalChecks    int    `json:"total_checks"`
    PassedChecks   int    `json:"passed_checks"`
    FailedChecks   int    `json:"failed_checks"`
    WarningChecks  int    `json:"warning_checks"`
    ValidationTime string `json:"validation_time"`
}

func (vr *ValidationResult) FormatUserFriendly() string {
    var output strings.Builder
    
    if vr.Valid {
        output.WriteString("✅ Configuration validation PASSED\n")
    } else {
        output.WriteString("❌ Configuration validation FAILED\n")
    }
    
    output.WriteString(fmt.Sprintf("Summary: %d checks, %d passed, %d failed, %d warnings\n",
        vr.Summary.TotalChecks, vr.Summary.PassedChecks, 
        vr.Summary.FailedChecks, vr.Summary.WarningChecks))
    
    if len(vr.Errors) > 0 {
        output.WriteString("\nErrors:\n")
        for _, err := range vr.Errors {
            output.WriteString(fmt.Sprintf("  [%s] %s.%s: %s\n",
                err.Phase, err.Component, err.Field, err.Message))
        }
    }
    
    if len(vr.Warnings) > 0 {
        output.WriteString("\nWarnings:\n")
        for _, warn := range vr.Warnings {
            output.WriteString(fmt.Sprintf("  [%s] %s.%s: %s\n",
                warn.Phase, warn.Component, warn.Field, warn.Message))
        }
    }
    
    return output.String()
}
```

---

## Implementation Requirements

### Technical Stack

**Core Language**: Go 1.21+
- **CLI Framework**: Cobra for command-line interface
- **Configuration**: Viper for configuration management
- **YAML Processing**: go-yaml for YAML parsing
- **JSON Schema**: jsonschema for validation
- **OCI**: containerd/oci for artifact management

**Dependencies**:
```go
module github.com/hedgehog/hoss/cmd/hossfab

go 1.21

require (
    github.com/spf13/cobra v1.8.0
    github.com/spf13/viper v1.17.0
    gopkg.in/yaml.v3 v3.0.1
    github.com/santhosh-tekuri/jsonschema/v5 v5.3.1
    github.com/containerd/containerd v1.7.8
    github.com/opencontainers/image-spec v1.1.0-rc5
    github.com/distribution/distribution/v3 v3.0.0-beta.1
    k8s.io/client-go v0.28.4
    k8s.io/api v0.28.4
    k8s.io/apimachinery v0.28.4
)
```

### Build and Packaging

**Build System**: Just-based automation
```justfile
# Build hossfab CLI
build:
    go build -o bin/hossfab cmd/hossfab/main.go

# Test hossfab CLI
test:
    go test -v ./...

# Install hossfab CLI
install:
    go install cmd/hossfab/main.go

# Package hossfab for distribution
package:
    goreleaser build --snapshot --clean
```

### Testing Strategy

**Unit Tests**: Component-level testing
**Integration Tests**: End-to-end workflow testing
**Platform Tests**: Multi-platform compatibility testing
**Performance Tests**: Load and stress testing

---

This comprehensive specification provides the implementation team with detailed technical requirements for the hossfab CLI utility, covering command structure, configuration management, validation framework, and implementation details necessary for successful development.