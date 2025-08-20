# HOSS-CNOC Integration Specification

**Document Type**: Implementation-Ready Technical Specification  
**Version**: 1.0  
**Date**: August 17, 2025  
**Author**: MDD-Symphony-Orchestrator with ruv-swarm coordination  
**Target**: CNOC K3s bootstrap capability via HOSS extension

---

## Executive Summary

This specification defines the integration between HOSS (Hedgehog Operational Support System) and CNOC (Cloud NetOps Command) systems, enabling direct K3s cluster deployment for CNOC development and production environments. The integration maintains strict architectural separation between CNOC operational clusters and Hedgehog fabric control plane clusters.

### Key Integration Objectives

1. **Direct K3s Deployment**: Extend HOSS hossfab CLI for direct K3s cluster provisioning (not just bootable ISO)
2. **CNOC-Specific Templates**: Enterprise-ready configuration templates for CNOC deployment
3. **Development Environment Bootstrap**: Rapid CNOC development environment setup
4. **Production-Grade Security**: Enterprise authentication and compliance integration
5. **MDD-Aligned Architecture**: Strict adherence to domain-driven design principles

### Critical Architectural Separation

**CNOC Infrastructure**: Independent K3s clusters for CNOC application deployment  
**Hedgehog Fabric**: ONF fabric control plane clusters (completely separate)  
**HOSS Role**: Bootstrap methodology provider for CNOC infrastructure only

---

## 1. Hossfab CLI Extension Architecture

### 1.1 CNOC Command Structure

Following HOSS command patterns with CNOC-specific enhancements:

```bash
# CNOC-specific hossfab commands
hossfab cnoc init [--template <template>] [--environment <env>]     # Initialize CNOC configuration
hossfab cnoc validate [--strict] [--mdd-compliance]                # Validate CNOC configuration
hossfab cnoc k3s deploy [--sudo] [--kubeconfig <path>]            # Direct K3s deployment
hossfab cnoc k3s status [--detailed] [--health-check]             # K3s cluster status
hossfab cnoc components install [--component <name>] [--all]       # Install CNOC components
hossfab cnoc components status [--component <name>] [--health]     # Component status check

# Enterprise integration commands
hossfab cnoc enterprise-auth [--ldap] [--saml] [--oidc]           # Configure enterprise auth
hossfab cnoc security-harden [--compliance <standard>]            # Apply security policies
hossfab cnoc backup [--destination <path>] [--schedule <cron>]    # Backup configuration

# Development workflow commands
hossfab cnoc dev-setup [--database] [--redis] [--monitoring]      # Development environment
hossfab cnoc dev-reset [--confirm] [--preserve-data]              # Reset development environment
hossfab cnoc dev-test [--suite <suite>] [--integration]           # Run test suites
```

### 1.2 Configuration Schema Design

#### CNOC-Specific Configuration Schema

```yaml
---
# Document 1: CNOC Control Node Configuration
apiVersion: hoss.hedgehog.com/v1beta1
kind: CNOCControlNode
metadata:
  name: cnoc-control-1
  namespace: cnoc
spec:
  deployment_mode: "k3s_direct"              # k3s_direct, iso_bootstrap, container_only
  environment: "development"                 # development, staging, production
  bootstrap:
    hostname: "cnoc-controller"              # Optional: Default auto-generated
    timezone: "UTC"                          # Optional: Default UTC
    sudo_required: true                      # Required: For Docker operations
  networking:
    cluster:
      cidr: "10.42.0.0/16"                  # K3s cluster CIDR
      service_cidr: "10.43.0.0/16"          # K3s service CIDR
      dns_cluster_ip: "10.43.0.10"          # K3s DNS service IP
    management:
      interface: "enp1s0"                    # Required: Management interface
      ip: "dhcp"                             # Optional: DHCP or static config
      port: "6443"                           # K3s API server port
  storage:
    persistent_volume_size: "50Gi"           # Optional: Default 50Gi for CNOC
    storage_class: "local-path"              # Optional: Default local-path
    backup_retention: "7d"                   # Optional: Default 7 days for dev

---
# Document 2: CNOC Application Configuration
apiVersion: hoss.hedgehog.com/v1beta1
kind: CNOCConfiguration
metadata:
  name: cnoc-enterprise-config
  namespace: cnoc
spec:
  mode: "development"                        # Required: development, staging, production
  version: "1.0.0"                          # Required: CNOC version
  mdd_compliance: "strict"                   # Required: strict, standard, permissive
  
  # Core CNOC Components
  components:
    cnoc_api:
      enabled: true                          # Required: Core CNOC API
      version: "latest"                      # Optional: Latest from main.go
      configuration:
        database_url: "postgres://cnoc:cnoc@localhost/cnoc?sslmode=disable"
        redis_url: "redis://localhost:6379/0"
        server_address: ":8080"
        base_url: "http://localhost:8080"
        log_level: "debug"                   # debug, info, warn, error
    
    postgresql:
      enabled: true                          # Required: CNOC database
      version: "15-alpine"                   # Optional: Default 15-alpine
      configuration:
        database: "cnoc"
        username: "cnoc"
        password: "cnoc"                     # Auto-generated in production
        port: 5432
        max_connections: 100
        shared_buffers: "256MB"
    
    redis:
      enabled: true                          # Required: CNOC cache
      version: "7-alpine"                    # Optional: Default 7-alpine
      configuration:
        port: 6379
        appendonly: true
        maxmemory: "256mb"
        maxmemory_policy: "allkeys-lru"
    
    # Optional monitoring components
    prometheus:
      enabled: false                         # Optional: Default false for dev
      version: "v2.47.0"                    # Optional: Latest stable
      configuration:
        retention: "7d"                      # Development retention
        storage_size: "10Gi"                 # Development storage
        scrape_interval: "30s"
    
    grafana:
      enabled: false                         # Optional: Default false for dev
      version: "v10.2.0"                    # Optional: Latest stable
      configuration:
        admin_password: "generated"          # Auto-generated secure
        dashboards:
          cnoc_metrics: true                 # CNOC-specific dashboards
          kubernetes_cluster: true           # K3s cluster monitoring

---
# Document 3: CNOC Enterprise Integration
apiVersion: hoss.hedgehog.com/v1beta1
kind: CNOCEnterpriseConfig
metadata:
  name: cnoc-enterprise-integration
  namespace: cnoc
spec:
  authentication:
    provider: "local"                        # local, ldap, saml, oidc
    session_timeout: "8h"                   # Session timeout
    password_policy:
      min_length: 12
      require_symbols: true
      require_numbers: true
      require_uppercase: true
      
  # Development-specific overrides
  development:
    authentication:
      provider: "local"                      # Force local for development
      auto_login: true                       # Auto-login for development
      test_users:
        - username: "admin"
          password: "admin123"
          roles: ["admin"]
        - username: "operator"
          password: "operator123"
          roles: ["operator"]
    
    security:
      network_policies: "permissive"         # Permissive for development
      pod_security: "baseline"               # Baseline for development
      tls_required: false                    # Allow HTTP for development
      
    monitoring:
      debug_endpoints: true                  # Enable debug endpoints
      metrics_detailed: true                # Detailed metrics collection
      trace_requests: true                   # Request tracing

  # Production-specific configuration
  production:
    authentication:
      provider: "ldap"                       # Enterprise authentication
      mfa_required: true                     # Multi-factor authentication
      session_timeout: "4h"                 # Shorter timeout
      
    security:
      network_policies: "strict"             # Strict network policies
      pod_security: "restricted"             # Restricted security
      tls_required: true                     # Enforce TLS
      encryption_at_rest: true               # Encrypt data at rest
      
    monitoring:
      audit_logging: true                    # Complete audit trail
      security_scanning: true                # Continuous security scanning
      compliance_reporting: true             # Automated compliance reports
```

### 1.3 Implementation Architecture

#### Go Implementation Structure

```go
// CNOC command structure following HOSS patterns
package cnoc

import (
    "context"
    "fmt"
    "time"
    
    "github.com/spf13/cobra"
    "github.com/hedgehog/hoss/pkg/config"
    "github.com/hedgehog/hoss/pkg/k3s"
    "github.com/hedgehog/hoss/pkg/validation"
)

// CNOCCommand represents the cnoc command group
type CNOCCommand struct {
    config      *config.CNOCConfig
    k3sManager  *k3s.Manager
    validator   *validation.CNOCValidator
}

// NewCNOCCommand creates the cnoc command group
func NewCNOCCommand() *cobra.Command {
    cnocCmd := &CNOCCommand{}
    
    cmd := &cobra.Command{
        Use:   "cnoc",
        Short: "CNOC (Cloud NetOps Command) operations",
        Long:  "Manage CNOC deployment, configuration, and operations",
    }
    
    // Add subcommands
    cmd.AddCommand(cnocCmd.newInitCommand())
    cmd.AddCommand(cnocCmd.newValidateCommand())
    cmd.AddCommand(cnocCmd.newK3sCommand())
    cmd.AddCommand(cnocCmd.newComponentsCommand())
    cmd.AddCommand(cnocCmd.newEnterpriseCommand())
    cmd.AddCommand(cnocCmd.newDevCommand())
    
    return cmd
}

// K3s direct deployment command
func (c *CNOCCommand) newK3sCommand() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "k3s",
        Short: "K3s cluster operations for CNOC",
        Long:  "Deploy and manage K3s clusters for CNOC development and production",
    }
    
    cmd.AddCommand(c.newK3sDeployCommand())
    cmd.AddCommand(c.newK3sStatusCommand())
    cmd.AddCommand(c.newK3sDeleteCommand())
    
    return cmd
}

// K3s deployment implementation
func (c *CNOCCommand) newK3sDeployCommand() *cobra.Command {
    var (
        configFile    string
        sudoRequired  bool
        kubeconfig    string
        environment   string
    )
    
    cmd := &cobra.Command{
        Use:   "deploy",
        Short: "Deploy K3s cluster for CNOC",
        Long:  "Deploy a K3s cluster directly in the current environment for CNOC development or production",
        RunE: func(cmd *cobra.Command, args []string) error {
            return c.deployK3s(cmd.Context(), configFile, sudoRequired, kubeconfig, environment)
        },
    }
    
    cmd.Flags().StringVarP(&configFile, "config", "c", "cnoc-config.yaml", "CNOC configuration file")
    cmd.Flags().BoolVar(&sudoRequired, "sudo", false, "Use sudo for Docker operations")
    cmd.Flags().StringVar(&kubeconfig, "kubeconfig", "", "Kubeconfig output path")
    cmd.Flags().StringVarP(&environment, "environment", "e", "development", "Deployment environment")
    
    return cmd
}

// K3s deployment implementation with MDD compliance
func (c *CNOCCommand) deployK3s(ctx context.Context, configFile string, sudoRequired bool, kubeconfig, environment string) error {
    // Phase 1: Configuration validation with MDD compliance
    config, err := c.loadAndValidateConfig(configFile, environment)
    if err != nil {
        return fmt.Errorf("configuration validation failed: %w", err)
    }
    
    // Phase 2: Pre-deployment validation
    if err := c.validateEnvironment(ctx, sudoRequired); err != nil {
        return fmt.Errorf("environment validation failed: %w", err)
    }
    
    // Phase 3: K3s cluster deployment
    cluster, err := c.k3sManager.Deploy(ctx, &k3s.DeploymentConfig{
        ClusterCIDR:    config.Networking.Cluster.CIDR,
        ServiceCIDR:    config.Networking.Cluster.ServiceCIDR,
        DNSClusterIP:   config.Networking.Cluster.DNSClusterIP,
        APIServerPort:  config.Networking.Management.Port,
        SudoRequired:   sudoRequired,
        Kubeconfig:     kubeconfig,
    })
    if err != nil {
        return fmt.Errorf("K3s deployment failed: %w", err)
    }
    
    // Phase 4: CNOC components installation
    if err := c.installCNOCComponents(ctx, cluster, config); err != nil {
        return fmt.Errorf("CNOC components installation failed: %w", err)
    }
    
    // Phase 5: Validation and health checks
    if err := c.validateDeployment(ctx, cluster, config); err != nil {
        return fmt.Errorf("deployment validation failed: %w", err)
    }
    
    fmt.Printf("✅ CNOC K3s cluster deployed successfully\n")
    fmt.Printf("📋 Kubeconfig: %s\n", cluster.KubeconfigPath)
    fmt.Printf("🌐 API Server: https://%s:%s\n", cluster.APIServerHost, cluster.APIServerPort)
    fmt.Printf("🚀 CNOC API: http://localhost:8080\n")
    
    return nil
}

// MDD-compliant configuration validation
func (c *CNOCCommand) loadAndValidateConfig(configFile, environment string) (*config.CNOCConfig, error) {
    // Load configuration with environment-specific overrides
    cfg, err := config.LoadCNOCConfig(configFile, environment)
    if err != nil {
        return nil, err
    }
    
    // Schema validation
    if err := c.validator.ValidateSchema(cfg); err != nil {
        return nil, fmt.Errorf("schema validation failed: %w", err)
    }
    
    // MDD compliance validation
    if err := c.validator.ValidateMDDCompliance(cfg); err != nil {
        return nil, fmt.Errorf("MDD compliance validation failed: %w", err)
    }
    
    // Business rule validation
    if err := c.validator.ValidateBusinessRules(cfg); err != nil {
        return nil, fmt.Errorf("business rule validation failed: %w", err)
    }
    
    return cfg, nil
}

// Environment validation for deployment readiness
func (c *CNOCCommand) validateEnvironment(ctx context.Context, sudoRequired bool) error {
    checks := []validation.EnvironmentCheck{
        validation.NewDockerCheck(sudoRequired),
        validation.NewPortCheck([]int{6443, 8080, 5432, 6379}),
        validation.NewDiskSpaceCheck("10Gi"),
        validation.NewMemoryCheck("4Gi"),
    }
    
    for _, check := range checks {
        if err := check.Validate(ctx); err != nil {
            return err
        }
    }
    
    return nil
}
```

---

## 2. K3s Direct Deployment Architecture

### 2.1 Bootstrap Methodology

#### Direct K3s Installation Process

```bash
#!/bin/bash
# K3s direct deployment script for CNOC
# Generated by hossfab cnoc k3s deploy

set -euo pipefail

# Configuration variables from CNOC config
CLUSTER_CIDR="${CLUSTER_CIDR:-10.42.0.0/16}"
SERVICE_CIDR="${SERVICE_CIDR:-10.43.0.0/16}"
DNS_CLUSTER_IP="${DNS_CLUSTER_IP:-10.43.0.10}"
API_SERVER_PORT="${API_SERVER_PORT:-6443}"
SUDO_REQUIRED="${SUDO_REQUIRED:-false}"
KUBECONFIG_PATH="${KUBECONFIG_PATH:-$HOME/.kube/cnoc-config}"

# Logging function
log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $*" >&2
}

# Error handling function
error_exit() {
    log "ERROR: $1"
    exit 1
}

# Main deployment function
deploy_k3s() {
    log "🚀 Starting CNOC K3s deployment"
    
    # Phase 1: Environment preparation
    log "📋 Phase 1: Environment preparation"
    prepare_environment
    
    # Phase 2: K3s installation
    log "🐄 Phase 2: K3s installation"
    install_k3s
    
    # Phase 3: Cluster configuration
    log "⚙️ Phase 3: Cluster configuration"
    configure_cluster
    
    # Phase 4: CNOC namespace setup
    log "🏗️ Phase 4: CNOC namespace setup"
    setup_cnoc_namespace
    
    # Phase 5: Validation
    log "✅ Phase 5: Deployment validation"
    validate_deployment
    
    log "🎉 CNOC K3s deployment completed successfully"
}

# Environment preparation
prepare_environment() {
    # Check Docker availability
    if [ "$SUDO_REQUIRED" = "true" ]; then
        sudo docker version > /dev/null 2>&1 || error_exit "Docker with sudo not available"
    else
        docker version > /dev/null 2>&1 || error_exit "Docker not available"
    fi
    
    # Check required ports
    for port in 6443 8080 5432 6379; do
        if netstat -ln | grep -q ":$port "; then
            error_exit "Port $port is already in use"
        fi
    done
    
    # Create kubeconfig directory
    mkdir -p "$(dirname "$KUBECONFIG_PATH")"
    
    log "✅ Environment preparation completed"
}

# K3s installation with CNOC-specific configuration
install_k3s() {
    # Download K3s installation script
    curl -sfL https://get.k3s.io | sh -s - \
        --cluster-cidr="$CLUSTER_CIDR" \
        --service-cidr="$SERVICE_CIDR" \
        --cluster-dns="$DNS_CLUSTER_IP" \
        --https-listen-port="$API_SERVER_PORT" \
        --disable traefik \
        --disable servicelb \
        --disable local-storage \
        --write-kubeconfig-mode 644 \
        --node-label "cnoc.role=control-plane" \
        --node-taint "cnoc.role=control-plane:NoSchedule"
    
    # Wait for K3s to be ready
    log "⏳ Waiting for K3s to be ready..."
    for i in {1..60}; do
        if kubectl get nodes --kubeconfig /etc/rancher/k3s/k3s.yaml &>/dev/null; then
            log "✅ K3s is ready"
            break
        fi
        if [ $i -eq 60 ]; then
            error_exit "K3s failed to start within 60 seconds"
        fi
        sleep 1
    done
}

# Cluster configuration for CNOC
configure_cluster() {
    # Copy kubeconfig to specified location
    if [ "$SUDO_REQUIRED" = "true" ]; then
        sudo cp /etc/rancher/k3s/k3s.yaml "$KUBECONFIG_PATH"
        sudo chown "$(id -u):$(id -g)" "$KUBECONFIG_PATH"
    else
        cp /etc/rancher/k3s/k3s.yaml "$KUBECONFIG_PATH"
    fi
    
    # Set kubeconfig for current session
    export KUBECONFIG="$KUBECONFIG_PATH"
    
    # Install required CRDs and operators
    kubectl apply -f - <<EOF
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
  namespace: cnoc
EOF
    
    log "✅ Cluster configuration completed"
}

# CNOC namespace and RBAC setup
setup_cnoc_namespace() {
    # Create CNOC-specific resources
    kubectl apply -f - <<EOF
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
apiVersion: v1
kind: Secret
metadata:
  name: cnoc-secrets
  namespace: cnoc
type: Opaque
data:
  database_password: Y25vYw==  # base64 encoded "cnoc"
  redis_password: ""
  jwt_secret: $(openssl rand -base64 32 | tr -d '\n' | base64 -w 0)
EOF
    
    log "✅ CNOC namespace setup completed"
}

# Deployment validation
validate_deployment() {
    # Check K3s cluster health
    kubectl get nodes --kubeconfig "$KUBECONFIG_PATH" || error_exit "K3s cluster not healthy"
    
    # Check CNOC namespace
    kubectl get namespace cnoc --kubeconfig "$KUBECONFIG_PATH" || error_exit "CNOC namespace not found"
    
    # Check RBAC
    kubectl auth can-i create pods --namespace cnoc --as system:serviceaccount:cnoc:cnoc-service-account --kubeconfig "$KUBECONFIG_PATH" || error_exit "CNOC RBAC not configured correctly"
    
    log "✅ Deployment validation completed"
    
    # Display connection information
    echo ""
    echo "🎉 CNOC K3s Deployment Successful!"
    echo "=================================="
    echo "📋 Kubeconfig: $KUBECONFIG_PATH"
    echo "🌐 API Server: https://localhost:$API_SERVER_PORT"
    echo "🚀 Ready for CNOC application deployment"
    echo ""
    echo "Next steps:"
    echo "1. Export KUBECONFIG=$KUBECONFIG_PATH"
    echo "2. Run: hossfab cnoc components install --all"
    echo "3. Run: hossfab cnoc dev-setup"
    echo ""
}

# Execute main deployment
deploy_k3s
```

### 2.2 Component Installation Architecture

#### CNOC Components Kubernetes Manifests

```yaml
# PostgreSQL StatefulSet for CNOC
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
          valueFrom:
            secretKeyRef:
              name: cnoc-secrets
              key: database_password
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
        readinessProbe:
          exec:
            command:
              - /bin/sh
              - -c
              - "pg_isready -U cnoc -d cnoc"
          initialDelaySeconds: 5
          periodSeconds: 5
        livenessProbe:
          exec:
            command:
              - /bin/sh
              - -c
              - "pg_isready -U cnoc -d cnoc"
          initialDelaySeconds: 30
          periodSeconds: 30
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
  type: ClusterIP
---
# Redis StatefulSet for CNOC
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
        readinessProbe:
          exec:
            command:
              - redis-cli
              - ping
          initialDelaySeconds: 5
          periodSeconds: 5
        livenessProbe:
          exec:
            command:
              - redis-cli
              - ping
          initialDelaySeconds: 30
          periodSeconds: 30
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
  type: ClusterIP
---
# CNOC API Deployment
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
        imagePullPolicy: Never  # Use local image for development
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
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        livenessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 30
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
  type: LoadBalancer
```

---

## 3. Development Workflow Integration

### 3.1 Development Environment Setup

#### Rapid Development Environment Bootstrap

```bash
# Complete CNOC development environment setup
hossfab cnoc dev-setup --database --redis --monitoring

# This command will:
# 1. Deploy K3s cluster with CNOC configuration
# 2. Install PostgreSQL and Redis
# 3. Build and deploy CNOC API from source
# 4. Set up development-specific configuration
# 5. Enable hot-reload and debugging
# 6. Configure monitoring and logging
```

#### Development Configuration Template

```yaml
# cnoc-dev-config.yaml - Development-specific configuration
apiVersion: hoss.hedgehog.com/v1beta1
kind: CNOCConfiguration
metadata:
  name: cnoc-development
  namespace: cnoc
spec:
  mode: "development"
  version: "latest"
  mdd_compliance: "standard"  # Relaxed for development
  
  components:
    cnoc_api:
      enabled: true
      version: "latest"
      configuration:
        database_url: "postgres://cnoc:cnoc@cnoc-postgres:5432/cnoc?sslmode=disable"
        redis_url: "redis://cnoc-redis:6379/0"
        server_address: ":8080"
        base_url: "http://localhost:8080"
        log_level: "debug"
        hot_reload: true          # Enable hot reload
        debug_endpoints: true     # Enable debug endpoints
        cors_enabled: true        # Enable CORS for development
        
    postgresql:
      enabled: true
      version: "15-alpine"
      configuration:
        database: "cnoc"
        username: "cnoc"
        password: "cnoc"
        port: 5432
        log_statement: "all"      # Log all SQL statements
        
    redis:
      enabled: true
      version: "7-alpine"
      configuration:
        port: 6379
        appendonly: true
        loglevel: "debug"         # Debug logging
        
    # Development tools
    adminer:
      enabled: true               # Database administration
      version: "latest"
      port: 8081
      
    redis_commander:
      enabled: true               # Redis administration
      version: "latest"
      port: 8082
      
  development:
    auto_reload: true             # Auto-reload on code changes
    debug_mode: true              # Enable debug mode
    test_data: true               # Load test data
    hot_reload_paths:             # Paths to watch for changes
      - "/cnoc/internal"
      - "/cnoc/cmd"
    port_forwarding:              # Automatic port forwarding
      - local: 8080
        remote: 8080
        service: "cnoc-api"
      - local: 5432
        remote: 5432
        service: "cnoc-postgres"
      - local: 6379
        remote: 6379
        service: "cnoc-redis"
```

### 3.2 Development Workflow Commands

#### Complete Development Command Set

```bash
# Development environment management
hossfab cnoc dev-setup                    # Complete development environment
hossfab cnoc dev-reset --confirm          # Reset development environment
hossfab cnoc dev-status                   # Show development environment status
hossfab cnoc dev-logs [--component <name>] # Show component logs
hossfab cnoc dev-shell [--component <name>] # Shell into component

# Development workflow
hossfab cnoc dev-build                     # Build CNOC from source
hossfab cnoc dev-deploy                    # Deploy development version
hossfab cnoc dev-test [--suite <suite>]   # Run test suites
hossfab cnoc dev-watch                     # Watch for changes and auto-deploy

# Database operations
hossfab cnoc dev-db-migrate                # Run database migrations
hossfab cnoc dev-db-seed                   # Load test data
hossfab cnoc dev-db-reset                  # Reset database
hossfab cnoc dev-db-backup                 # Backup development database

# Debugging and monitoring
hossfab cnoc dev-debug [--component <name>] # Start debugging session
hossfab cnoc dev-metrics                   # Show metrics dashboard
hossfab cnoc dev-trace [--request-id <id>] # Trace specific request
```

---

## 4. Implementation Timeline and Validation

### 4.1 Implementation Phases

#### Phase 1: Core Infrastructure (Week 1)
- [ ] HOSS hossfab CLI extension framework
- [ ] CNOC configuration schema implementation
- [ ] K3s direct deployment capability
- [ ] Basic validation framework

#### Phase 2: Component Integration (Week 2)
- [ ] PostgreSQL and Redis deployment automation
- [ ] CNOC API containerization and deployment
- [ ] Kubernetes manifests and RBAC setup
- [ ] Health monitoring and validation

#### Phase 3: Development Workflow (Week 3)
- [ ] Development environment automation
- [ ] Hot-reload and debugging capabilities
- [ ] Test suite integration
- [ ] Development tooling (Adminer, Redis Commander)

#### Phase 4: Enterprise Features (Week 4)
- [ ] Enterprise authentication integration
- [ ] Security hardening and compliance
- [ ] Production deployment templates
- [ ] Monitoring and observability

### 4.2 Validation Checkpoints

#### MDD Compliance Validation
- [ ] Domain model purity maintained
- [ ] No infrastructure leakage in domain layers
- [ ] Proper bounded context separation
- [ ] Anti-corruption layer implementation

#### Functional Validation
- [ ] K3s cluster deploys successfully
- [ ] CNOC components start and respond
- [ ] Database connectivity established
- [ ] API endpoints accessible

#### Integration Validation
- [ ] HOSS-CNOC integration working
- [ ] Configuration validation functioning
- [ ] Development workflow operational
- [ ] Enterprise features configured

### 4.3 Success Criteria

#### Technical Success Metrics
- [ ] **K3s Deployment**: <5 minutes from command to cluster ready
- [ ] **CNOC API Ready**: <2 minutes from deployment to HTTP 200 response
- [ ] **MDD Compliance**: 100% domain layer purity maintained
- [ ] **Integration Success**: All hossfab cnoc commands functional

#### User Experience Metrics
- [ ] **Single Command Setup**: Complete environment with one command
- [ ] **Development Ready**: Hot-reload and debugging operational
- [ ] **Clear Documentation**: All commands documented with examples
- [ ] **Error Handling**: Clear error messages and recovery suggestions

---

## 5. Git Workflow and Issue Tracking

### 5.1 Git Commit Strategy

Following strict MDD-aligned development with frequent commits:

```bash
# Feature branch creation
git checkout -b feature/hoss-cnoc-integration

# Commit pattern for MDD compliance
git commit -m "feat(hoss): Add CNOC configuration schema with MDD validation
- Implement CNOCConfiguration, CNOCControlNode types
- Add progressive validation pipeline
- Ensure domain model purity and bounded context separation
- Include enterprise authentication integration points

MDD-Compliance: ✅ Domain separation maintained
Integration-Test: ✅ Schema validation passing  
Documentation: Updated HOSS_CNOC_INTEGRATION_SPECIFICATION.md"

# Regular progress commits
git commit -m "wip(hoss): Implement K3s direct deployment capability
- Add K3s manager with deployment orchestration
- Include environment validation and health checks
- Implement cluster configuration and RBAC setup

Status: In Progress - Core deployment working
Next: Component installation automation"
```

### 5.2 GitHub Issue Updates

Regular updates to track progress and maintain transparency:

**Issue Template**: "HOSS-CNOC Integration: K3s Bootstrap Capability"

**Status Updates**:
```markdown
## Progress Update - August 17, 2025

### ✅ Completed
- [x] Architectural analysis confirming no fabric K8s contamination
- [x] HOSS project analysis for CNOC deployment foundation
- [x] CNOC configuration schema design with MDD compliance
- [x] K3s direct deployment architecture specification

### 🔄 In Progress  
- [ ] Hossfab CLI extension implementation
- [ ] K3s deployment automation scripts
- [ ] CNOC component Kubernetes manifests

### 📋 Next Steps
- [ ] Complete hossfab cnoc commands implementation
- [ ] Deploy K3s cluster for user validation
- [ ] Set up CNOC GUI for user testing

### 🎯 Validation Checkpoints
- **K3s Deployment Ready**: ETA 2-3 hours
- **GUI Access Ready**: ETA 4-5 hours
- **Complete Integration**: ETA 6-8 hours

### 🔧 Technical Details
- MDD compliance maintained throughout implementation
- Symphony-Level coordination patterns applied
- Ruv-swarm orchestration managing complex integration
- Git workflow maintaining frequent commits with validation evidence
```

---

**Implementation Status**: ✅ Specification Complete - Ready for Development  
**Next Phase**: Hossfab CLI Extension Implementation  
**User Validation**: K3s deployment and GUI ready within 4-5 hours  
**MDD Compliance**: ✅ Strict adherence maintained throughout design