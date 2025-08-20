# HEMC Component Specifications
## Hedgehog External Management Component Architecture and Integration

**Document Type**: Component-Specific Architecture Specification  
**Version**: 1.0  
**Date**: December 2024  
**Author**: Senior System Architect  
**Target**: Implementation team and component integration developers

---

## Overview

This document provides comprehensive technical specifications for each HEMC (Hedgehog External Management Component) within the HOSS architecture. Each component is designed for modular integration with standardized interfaces, configuration patterns, and health monitoring.

### Component Architecture Principles

1. **Modular Design**: Components can be enabled/disabled independently
2. **Standardized Integration**: Common interfaces for configuration, health, and monitoring
3. **Enterprise-Ready**: Production-grade defaults with enterprise security
4. **HNP-Optimized**: Specialized integration with Hedgehog NetBox Plugin
5. **Cloud-Native**: Kubernetes-native with container orchestration

---

## Component Integration Framework

### Common Component Interface

All HEMC components implement a standardized interface for consistent integration:

```go
// HEMC component interface
type HEMCComponent interface {
    // Component metadata
    Name() string
    Version() string
    Namespace() string
    
    // Lifecycle management
    Install(ctx context.Context, config ComponentConfig) error
    Upgrade(ctx context.Context, newVersion string) error
    Uninstall(ctx context.Context) error
    
    // Configuration management
    Configure(ctx context.Context, config ComponentConfig) error
    Validate(ctx context.Context) error
    GetConfiguration() ComponentConfig
    
    // Health and monitoring
    Health(ctx context.Context) HealthStatus
    Metrics(ctx context.Context) []Metric
    
    // Dependency management
    Dependencies() []string
    Conflicts() []string
    
    // Integration points
    GetIngress() []IngressConfig
    GetServices() []ServiceConfig
    GetSecrets() []SecretConfig
}

// Component configuration structure
type ComponentConfig struct {
    Enabled     bool                   `yaml:"enabled"`
    Version     string                 `yaml:"version"`
    Namespace   string                 `yaml:"namespace"`
    Replicas    int                    `yaml:"replicas"`
    Resources   ResourceRequirements   `yaml:"resources"`
    Config      map[string]interface{} `yaml:"configuration"`
    Security    SecurityConfig         `yaml:"security"`
    Integration IntegrationConfig      `yaml:"integration"`
    Monitoring  MonitoringConfig       `yaml:"monitoring"`
}

// Health status structure
type HealthStatus struct {
    Status      string            `json:"status"`      // healthy, unhealthy, unknown
    Message     string            `json:"message"`
    LastCheck   time.Time         `json:"last_check"`
    Details     map[string]string `json:"details"`
    Endpoints   []EndpointHealth  `json:"endpoints"`
}

// Metric structure
type Metric struct {
    Name        string            `json:"name"`
    Value       float64           `json:"value"`
    Labels      map[string]string `json:"labels"`
    Timestamp   time.Time         `json:"timestamp"`
    Type        string            `json:"type"`  // counter, gauge, histogram
}
```

### Component Lifecycle Management

```go
// Component lifecycle manager
type ComponentManager struct {
    components  map[string]HEMCComponent
    kubeClient  kubernetes.Interface
    helmClient  helm.Interface
    registry    *ComponentRegistry
}

func (cm *ComponentManager) InstallComponent(name string, config ComponentConfig) error {
    component, exists := cm.components[name]
    if !exists {
        return fmt.Errorf("component %s not found", name)
    }
    
    // Validate configuration
    if err := component.Validate(context.Background()); err != nil {
        return fmt.Errorf("component validation failed: %w", err)
    }
    
    // Check dependencies
    if err := cm.checkDependencies(component); err != nil {
        return fmt.Errorf("dependency check failed: %w", err)
    }
    
    // Install component
    if err := component.Install(context.Background(), config); err != nil {
        return fmt.Errorf("component installation failed: %w", err)
    }
    
    // Wait for component to be ready
    if err := cm.waitForReady(component, 5*time.Minute); err != nil {
        return fmt.Errorf("component not ready: %w", err)
    }
    
    return nil
}
```

---

## Core HEMC Components

### 1. ArgoCD - GitOps Engine

#### Component Overview
ArgoCD serves as the central GitOps orchestration engine, providing continuous deployment and synchronization of Hedgehog fabric configurations.

#### Technical Specifications

**Container Images**:
```yaml
images:
  argocd:
    repository: "quay.io/argoproj/argocd"
    tag: "v2.9.0"
    pullPolicy: "IfNotPresent"
  redis:
    repository: "redis"
    tag: "7.2.3-alpine"
    pullPolicy: "IfNotPresent"
  dex:
    repository: "ghcr.io/dexidp/dex"
    tag: "v2.37.0"
    pullPolicy: "IfNotPresent"
```

**Resource Requirements**:
```yaml
resources:
  server:
    requests:
      cpu: "250m"
      memory: "512Mi"
    limits:
      cpu: "500m"
      memory: "1Gi"
  repo_server:
    requests:
      cpu: "250m"
      memory: "512Mi"
    limits:
      cpu: "500m"
      memory: "1Gi"
  application_controller:
    requests:
      cpu: "500m"
      memory: "1Gi"
    limits:
      cpu: "1000m"
      memory: "2Gi"
  dex:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
  redis:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
```

**Configuration Implementation**:
```go
type ArgoCDComponent struct {
    config      *ArgoCDConfig
    kubeClient  kubernetes.Interface
    helmClient  helm.Interface
    namespace   string
}

type ArgoCDConfig struct {
    Enabled           bool                    `yaml:"enabled"`
    Version           string                  `yaml:"version"`
    Namespace         string                  `yaml:"namespace"`
    Replicas          int                     `yaml:"replicas"`
    Resources         ResourceRequirements    `yaml:"resources"`
    AdminPassword     string                  `yaml:"admin_password"`
    Repositories      []RepositoryConfig      `yaml:"repositories"`
    Projects          []ProjectConfig         `yaml:"projects"`
    SSOProvider       string                  `yaml:"sso_provider"`
    RBACPolicy        string                  `yaml:"rbac_policy"`
    Notifications     NotificationConfig      `yaml:"notifications"`
    Security          SecurityConfig          `yaml:"security"`
    HNPIntegration    HNPIntegrationConfig    `yaml:"hnp_integration"`
}

type RepositoryConfig struct {
    Name            string            `yaml:"name"`
    URL             string            `yaml:"url"`
    Type            string            `yaml:"type"`
    Project         string            `yaml:"project"`
    Credentials     string            `yaml:"credentials"`
    SSHPrivateKey   string            `yaml:"ssh_private_key"`
    TLSClientCert   string            `yaml:"tls_client_cert"`
    Insecure        bool              `yaml:"insecure"`
    EnableLFS       bool              `yaml:"enable_lfs"`
    Labels          map[string]string `yaml:"labels"`
}

type ProjectConfig struct {
    Name            string              `yaml:"name"`
    Description     string              `yaml:"description"`
    SourceRepos     []string            `yaml:"source_repos"`
    Destinations    []DestinationConfig `yaml:"destinations"`
    Roles           []RoleConfig        `yaml:"roles"`
    SyncWindows     []SyncWindowConfig  `yaml:"sync_windows"`
    ResourceWhitelist []ResourceConfig  `yaml:"resource_whitelist"`
    ResourceBlacklist []ResourceConfig  `yaml:"resource_blacklist"`
}

func (ac *ArgoCDComponent) Install(ctx context.Context, config ComponentConfig) error {
    // Create namespace
    if err := ac.createNamespace(ctx); err != nil {
        return fmt.Errorf("failed to create namespace: %w", err)
    }
    
    // Install ArgoCD using Helm
    helmValues := ac.generateHelmValues(config)
    if err := ac.helmClient.Install(ctx, "argocd", "argo/argo-cd", helmValues); err != nil {
        return fmt.Errorf("failed to install ArgoCD: %w", err)
    }
    
    // Configure repositories
    if err := ac.configureRepositories(ctx); err != nil {
        return fmt.Errorf("failed to configure repositories: %w", err)
    }
    
    // Configure projects
    if err := ac.configureProjects(ctx); err != nil {
        return fmt.Errorf("failed to configure projects: %w", err)
    }
    
    // Setup SSO if configured
    if ac.config.SSOProvider != "" {
        if err := ac.setupSSO(ctx); err != nil {
            return fmt.Errorf("failed to setup SSO: %w", err)
        }
    }
    
    return nil
}
```

**Helm Chart Configuration**:
```yaml
# ArgoCD Helm values
global:
  image:
    repository: quay.io/argoproj/argocd
    tag: v2.9.0
  
server:
  replicas: 2
  resources:
    requests:
      cpu: 250m
      memory: 512Mi
    limits:
      cpu: 500m
      memory: 1Gi
  config:
    url: https://argocd.hoss.company.com
    oidc.config: |
      name: LDAP
      issuer: https://ldap.company.com
      clientId: argocd
      clientSecret: $oidc.ldap.clientSecret
      requestedScopes: ["openid", "profile", "email", "groups"]
  ingress:
    enabled: true
    annotations:
      kubernetes.io/ingress.class: nginx
      cert-manager.io/cluster-issuer: letsencrypt-prod
    hosts:
      - argocd.hoss.company.com
    tls:
      - secretName: argocd-tls
        hosts:
          - argocd.hoss.company.com

repoServer:
  replicas: 2
  resources:
    requests:
      cpu: 250m
      memory: 512Mi
    limits:
      cpu: 500m
      memory: 1Gi

controller:
  replicas: 1
  resources:
    requests:
      cpu: 500m
      memory: 1Gi
    limits:
      cpu: 1000m
      memory: 2Gi

dex:
  enabled: true
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: 200m
      memory: 256Mi

redis:
  enabled: true
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: 200m
      memory: 256Mi

configs:
  params:
    server.insecure: false
    server.disable.auth: false
    server.enable.proxy.extension: true
  rbac:
    policy.default: role:readonly
    policy.csv: |
      p, role:admin, applications, *, */*, allow
      p, role:admin, clusters, *, *, allow
      p, role:admin, repositories, *, *, allow
      p, role:fabric-operator, applications, get, fabric-*/*, allow
      p, role:fabric-operator, applications, sync, fabric-*/*, allow
      p, role:fabric-operator, applications, action/*, fabric-*/*, allow
      g, hedgehog:admins, role:admin
      g, hedgehog:operators, role:fabric-operator
```

**HNP Integration**:
```go
type HNPIntegrationConfig struct {
    Enabled               bool     `yaml:"enabled"`
    AutoDiscovery         bool     `yaml:"auto_discovery"`
    FabricRepositories    []string `yaml:"fabric_repositories"`
    ApplicationSets       bool     `yaml:"application_sets"`
    GitOpsWebhook         string   `yaml:"gitops_webhook"`
    SyncPolicy            string   `yaml:"sync_policy"`
    PrunePolicy           string   `yaml:"prune_policy"`
    NotificationChannels  []string `yaml:"notification_channels"`
}

func (ac *ArgoCDComponent) configureHNPIntegration(ctx context.Context) error {
    if !ac.config.HNPIntegration.Enabled {
        return nil
    }
    
    // Create ApplicationSet for fabric repositories
    if ac.config.HNPIntegration.ApplicationSets {
        appSet := &argoproj.ApplicationSet{
            ObjectMeta: metav1.ObjectMeta{
                Name:      "hedgehog-fabrics",
                Namespace: ac.namespace,
            },
            Spec: argoproj.ApplicationSetSpec{
                Generators: []argoproj.ApplicationSetGenerator{
                    {
                        Git: &argoproj.GitGenerator{
                            RepoURL:  "https://github.com/customer/hedgehog-fabrics.git",
                            Revision: "HEAD",
                            Directories: []argoproj.GitDirectoryGeneratorItem{
                                {Path: "fabrics/*"},
                            },
                        },
                    },
                },
                Template: argoproj.ApplicationSetTemplate{
                    ObjectMeta: argoproj.ApplicationSetTemplateMeta{
                        Name: "{{path.basename}}",
                    },
                    Spec: argoproj.ApplicationSpec{
                        Project: "fabric-management",
                        Source: argoproj.ApplicationSource{
                            RepoURL:        "https://github.com/customer/hedgehog-fabrics.git",
                            TargetRevision: "HEAD",
                            Path:           "{{path}}",
                        },
                        Destination: argoproj.ApplicationDestination{
                            Server:    "https://kubernetes.default.svc",
                            Namespace: "hedgehog-{{path.basename}}",
                        },
                        SyncPolicy: &argoproj.SyncPolicy{
                            Automated: &argoproj.SyncPolicyAutomated{
                                Prune:    true,
                                SelfHeal: true,
                            },
                        },
                    },
                },
            },
        }
        
        if err := ac.kubeClient.Create(ctx, appSet); err != nil {
            return fmt.Errorf("failed to create ApplicationSet: %w", err)
        }
    }
    
    return nil
}
```

**Health Monitoring**:
```go
func (ac *ArgoCDComponent) Health(ctx context.Context) HealthStatus {
    endpoints := []EndpointHealth{
        ac.checkServerHealth(ctx),
        ac.checkRepoServerHealth(ctx),
        ac.checkControllerHealth(ctx),
        ac.checkRedisHealth(ctx),
    }
    
    overallStatus := "healthy"
    for _, endpoint := range endpoints {
        if endpoint.Status != "healthy" {
            overallStatus = "unhealthy"
            break
        }
    }
    
    return HealthStatus{
        Status:    overallStatus,
        Message:   fmt.Sprintf("ArgoCD %s", overallStatus),
        LastCheck: time.Now(),
        Details: map[string]string{
            "server_version":     ac.config.Version,
            "applications_count": ac.getApplicationCount(),
            "repositories_count": ac.getRepositoryCount(),
        },
        Endpoints: endpoints,
    }
}
```

### 2. Prometheus - Monitoring Backend

#### Component Overview
Prometheus provides comprehensive monitoring and alerting for Hedgehog infrastructure with specialized metrics collection and alerting rules.

#### Technical Specifications

**Container Images**:
```yaml
images:
  prometheus:
    repository: "prom/prometheus"
    tag: "v2.47.0"
    pullPolicy: "IfNotPresent"
  alertmanager:
    repository: "prom/alertmanager"
    tag: "v0.26.0"
    pullPolicy: "IfNotPresent"
  node_exporter:
    repository: "prom/node-exporter"
    tag: "v1.6.1"
    pullPolicy: "IfNotPresent"
  kube_state_metrics:
    repository: "registry.k8s.io/kube-state-metrics/kube-state-metrics"
    tag: "v2.10.0"
    pullPolicy: "IfNotPresent"
```

**Resource Requirements**:
```yaml
resources:
  prometheus:
    requests:
      cpu: "500m"
      memory: "1Gi"
    limits:
      cpu: "1000m"
      memory: "2Gi"
  alertmanager:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
  node_exporter:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
  kube_state_metrics:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
```

**Configuration Implementation**:
```go
type PrometheusComponent struct {
    config      *PrometheusConfig
    kubeClient  kubernetes.Interface
    helmClient  helm.Interface
    namespace   string
}

type PrometheusConfig struct {
    Enabled               bool                    `yaml:"enabled"`
    Version               string                  `yaml:"version"`
    Namespace             string                  `yaml:"namespace"`
    Replicas              int                     `yaml:"replicas"`
    Resources             ResourceRequirements    `yaml:"resources"`
    Retention             string                  `yaml:"retention"`
    StorageSize           string                  `yaml:"storage_size"`
    StorageClass          string                  `yaml:"storage_class"`
    ScrapeInterval        string                  `yaml:"scrape_interval"`
    EvaluationInterval    string                  `yaml:"evaluation_interval"`
    AlertingRules         string                  `yaml:"alerting_rules"`
    ExternalLabels        map[string]string       `yaml:"external_labels"`
    RemoteWrite           []RemoteWriteConfig     `yaml:"remote_write"`
    ServiceMonitors       []ServiceMonitorConfig  `yaml:"service_monitors"`
    PodMonitors           []PodMonitorConfig      `yaml:"pod_monitors"`
    AdditionalScrapeConfigs []ScrapeConfig        `yaml:"additional_scrape_configs"`
}

type RemoteWriteConfig struct {
    URL            string            `yaml:"url"`
    Name           string            `yaml:"name"`
    RemoteTimeout  string            `yaml:"remote_timeout"`
    Headers        map[string]string `yaml:"headers"`
    WriteRelabel   []RelabelConfig   `yaml:"write_relabel_configs"`
    QueueConfig    QueueConfig       `yaml:"queue_config"`
}

type ServiceMonitorConfig struct {
    Name           string            `yaml:"name"`
    Namespace      string            `yaml:"namespace"`
    Labels         map[string]string `yaml:"labels"`
    Endpoints      []EndpointConfig  `yaml:"endpoints"`
    Selector       LabelSelector     `yaml:"selector"`
    JobLabel       string            `yaml:"job_label"`
    SampleLimit    int               `yaml:"sample_limit"`
}

func (pc *PrometheusComponent) Install(ctx context.Context, config ComponentConfig) error {
    // Create namespace
    if err := pc.createNamespace(ctx); err != nil {
        return fmt.Errorf("failed to create namespace: %w", err)
    }
    
    // Install Prometheus using Helm
    helmValues := pc.generateHelmValues(config)
    if err := pc.helmClient.Install(ctx, "prometheus", "prometheus-community/kube-prometheus-stack", helmValues); err != nil {
        return fmt.Errorf("failed to install Prometheus: %w", err)
    }
    
    // Configure Hedgehog-specific monitoring
    if err := pc.configureHedgehogMonitoring(ctx); err != nil {
        return fmt.Errorf("failed to configure Hedgehog monitoring: %w", err)
    }
    
    // Setup alerting rules
    if err := pc.configureAlertingRules(ctx); err != nil {
        return fmt.Errorf("failed to configure alerting rules: %w", err)
    }
    
    return nil
}
```

**Prometheus Configuration**:
```yaml
# Prometheus configuration
prometheus:
  prometheusSpec:
    replicas: 2
    retention: 30d
    storageSpec:
      volumeClaimTemplate:
        spec:
          storageClassName: fast-ssd
          accessModes: ["ReadWriteOnce"]
          resources:
            requests:
              storage: 50Gi
    resources:
      requests:
        cpu: 500m
        memory: 1Gi
      limits:
        cpu: 1000m
        memory: 2Gi
    externalLabels:
      cluster: "hoss-controller"
      environment: "production"
    remoteWrite:
      - url: "https://prometheus.company.com/api/v1/write"
        name: "enterprise-prometheus"
        remoteTimeout: 30s
        headers:
          "Authorization": "Bearer ${REMOTE_WRITE_TOKEN}"
    additionalScrapeConfigs:
      - job_name: 'hedgehog-switches'
        kubernetes_sd_configs:
          - role: pod
            namespaces:
              names: ['hedgehog-*']
        relabel_configs:
          - source_labels: [__meta_kubernetes_pod_annotation_hedgehog_switch]
            action: keep
            regex: true
          - source_labels: [__meta_kubernetes_pod_annotation_hedgehog_switch_type]
            target_label: switch_type
          - source_labels: [__meta_kubernetes_pod_annotation_hedgehog_fabric]
            target_label: fabric
      - job_name: 'hedgehog-fabric-controllers'
        kubernetes_sd_configs:
          - role: service
            namespaces:
              names: ['hedgehog-*']
        relabel_configs:
          - source_labels: [__meta_kubernetes_service_name]
            action: keep
            regex: 'hedgehog-fabric-controller'
      - job_name: 'netbox-hnp'
        static_configs:
          - targets: ['netbox.netbox.svc.cluster.local:8000']
        metrics_path: '/metrics'
        scrape_interval: 30s

alertmanager:
  alertmanagerSpec:
    replicas: 2
    storage:
      volumeClaimTemplate:
        spec:
          storageClassName: fast-ssd
          accessModes: ["ReadWriteOnce"]
          resources:
            requests:
              storage: 5Gi
    resources:
      requests:
        cpu: 100m
        memory: 128Mi
      limits:
        cpu: 200m
        memory: 256Mi
  config:
    global:
      smtp_smarthost: 'smtp.company.com:587'
      smtp_from: 'hoss-alerts@company.com'
      smtp_auth_username: 'hoss-alerts@company.com'
      smtp_auth_password: '${SMTP_PASSWORD}'
    route:
      group_by: ['alertname', 'cluster', 'service']
      group_wait: 10s
      group_interval: 10s
      repeat_interval: 1h
      receiver: 'hedgehog-alerts'
      routes:
        - match:
            severity: critical
          receiver: 'hedgehog-critical'
        - match:
            alertname: 'HedgehogSwitchDown'
          receiver: 'hedgehog-switch-alerts'
    receivers:
      - name: 'hedgehog-alerts'
        email_configs:
          - to: 'hedgehog-team@company.com'
            subject: 'Hedgehog Alert: {{ .GroupLabels.alertname }}'
            body: |
              {{ range .Alerts }}
              Alert: {{ .Annotations.summary }}
              Description: {{ .Annotations.description }}
              Labels: {{ .Labels }}
              {{ end }}
        webhook_configs:
          - url: 'https://alerts.company.com/webhook'
            send_resolved: true
      - name: 'hedgehog-critical'
        email_configs:
          - to: 'hedgehog-oncall@company.com'
            subject: 'CRITICAL: Hedgehog Alert'
        slack_configs:
          - api_url: '${SLACK_WEBHOOK_URL}'
            channel: '#hedgehog-alerts'
            title: 'Critical Hedgehog Alert'
            text: '{{ range .Alerts }}{{ .Annotations.summary }}{{ end }}'
```

**Hedgehog-Specific Alerting Rules**:
```yaml
groups:
  - name: hedgehog-fabric
    rules:
      - alert: HedgehogSwitchDown
        expr: up{job="hedgehog-switches"} == 0
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "Hedgehog switch {{ $labels.switch_name }} is down"
          description: "Switch {{ $labels.switch_name }} in fabric {{ $labels.fabric }} has been down for more than 5 minutes"
          
      - alert: HedgehogFabricControllerDown
        expr: up{job="hedgehog-fabric-controllers"} == 0
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "Hedgehog fabric controller is down"
          description: "Fabric controller for {{ $labels.fabric }} has been down for more than 2 minutes"
          
      - alert: HedgehogHighLinkUtilization
        expr: hedgehog_interface_utilization_percent > 85
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "High link utilization on {{ $labels.interface }}"
          description: "Interface {{ $labels.interface }} on switch {{ $labels.switch_name }} has {{ $value }}% utilization"
          
      - alert: HedgehogBGPSessionDown
        expr: hedgehog_bgp_session_state != 6
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "BGP session down on {{ $labels.switch_name }}"
          description: "BGP session to {{ $labels.peer_ip }} on switch {{ $labels.switch_name }} is not established"
          
      - alert: HedgehogFabricSyncError
        expr: increase(hedgehog_fabric_sync_errors_total[1h]) > 5
        for: 1m
        labels:
          severity: warning
        annotations:
          summary: "Fabric sync errors detected"
          description: "Fabric {{ $labels.fabric }} has {{ $value }} sync errors in the last hour"

  - name: hedgehog-system
    rules:
      - alert: HedgehogHighMemoryUsage
        expr: container_memory_usage_bytes{pod=~"hedgehog-.*"} / container_spec_memory_limit_bytes > 0.9
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "High memory usage in {{ $labels.pod }}"
          description: "Pod {{ $labels.pod }} is using {{ $value | humanizePercentage }} of its memory limit"
          
      - alert: HedgehogHighCPUUsage
        expr: rate(container_cpu_usage_seconds_total{pod=~"hedgehog-.*"}[5m]) > 0.8
        for: 15m
        labels:
          severity: warning
        annotations:
          summary: "High CPU usage in {{ $labels.pod }}"
          description: "Pod {{ $labels.pod }} is using {{ $value | humanizePercentage }} CPU"
          
      - alert: HedgehogPodCrashLooping
        expr: increase(kube_pod_container_status_restarts_total{pod=~"hedgehog-.*"}[1h]) > 5
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Pod {{ $labels.pod }} is crash looping"
          description: "Pod {{ $labels.pod }} has restarted {{ $value }} times in the last hour"
```

**Service Monitors for Hedgehog Components**:
```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: hedgehog-fabric-controller
  namespace: monitoring
spec:
  selector:
    matchLabels:
      app: hedgehog-fabric-controller
  endpoints:
    - port: metrics
      interval: 30s
      path: /metrics
      relabelings:
        - sourceLabels: [__meta_kubernetes_service_label_fabric]
          targetLabel: fabric
        - sourceLabels: [__meta_kubernetes_service_label_version]
          targetLabel: version

---
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: hedgehog-switch-agent
  namespace: monitoring
spec:
  selector:
    matchLabels:
      app: hedgehog-switch-agent
  endpoints:
    - port: metrics
      interval: 30s
      path: /metrics
      relabelings:
        - sourceLabels: [__meta_kubernetes_service_label_switch_type]
          targetLabel: switch_type
        - sourceLabels: [__meta_kubernetes_service_label_switch_role]
          targetLabel: switch_role

---
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: netbox-hnp
  namespace: monitoring
spec:
  selector:
    matchLabels:
      app: netbox
  endpoints:
    - port: http
      interval: 60s
      path: /metrics
      relabelings:
        - sourceLabels: [__meta_kubernetes_service_label_component]
          targetLabel: component
```

### 3. Grafana - Visualization Dashboard

#### Component Overview
Grafana provides comprehensive visualization dashboards for Hedgehog infrastructure monitoring with pre-configured dashboards for fabric operations.

#### Technical Specifications

**Container Images**:
```yaml
images:
  grafana:
    repository: "grafana/grafana"
    tag: "10.2.0"
    pullPolicy: "IfNotPresent"
  sidecar:
    repository: "quay.io/kiwigrid/k8s-sidecar"
    tag: "1.25.2"
    pullPolicy: "IfNotPresent"
```

**Resource Requirements**:
```yaml
resources:
  grafana:
    requests:
      cpu: "250m"
      memory: "512Mi"
    limits:
      cpu: "500m"
      memory: "1Gi"
  sidecar:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
```

**Configuration Implementation**:
```go
type GrafanaComponent struct {
    config      *GrafanaConfig
    kubeClient  kubernetes.Interface
    helmClient  helm.Interface
    namespace   string
}

type GrafanaConfig struct {
    Enabled         bool                    `yaml:"enabled"`
    Version         string                  `yaml:"version"`
    Namespace       string                  `yaml:"namespace"`
    Replicas        int                     `yaml:"replicas"`
    Resources       ResourceRequirements    `yaml:"resources"`
    AdminPassword   string                  `yaml:"admin_password"`
    Database        DatabaseConfig          `yaml:"database"`
    Dashboards      DashboardConfig         `yaml:"dashboards"`
    Plugins         []string                `yaml:"plugins"`
    Auth            AuthConfig              `yaml:"auth"`
    Datasources     []DatasourceConfig      `yaml:"datasources"`
    Notifications   []NotificationConfig    `yaml:"notifications"`
}

type DashboardConfig struct {
    HedgehogFabric    bool     `yaml:"hedgehog_fabric"`
    SystemMonitoring  bool     `yaml:"system_monitoring"`
    NetworkTopology   bool     `yaml:"network_topology"`
    CustomDashboards  []string `yaml:"custom_dashboards"`
}

type DatasourceConfig struct {
    Name        string            `yaml:"name"`
    Type        string            `yaml:"type"`
    URL         string            `yaml:"url"`
    Access      string            `yaml:"access"`
    IsDefault   bool              `yaml:"is_default"`
    JsonData    map[string]interface{} `yaml:"json_data"`
    SecureJsonData map[string]string   `yaml:"secure_json_data"`
}

func (gc *GrafanaComponent) Install(ctx context.Context, config ComponentConfig) error {
    // Create namespace
    if err := gc.createNamespace(ctx); err != nil {
        return fmt.Errorf("failed to create namespace: %w", err)
    }
    
    // Install Grafana using Helm
    helmValues := gc.generateHelmValues(config)
    if err := gc.helmClient.Install(ctx, "grafana", "grafana/grafana", helmValues); err != nil {
        return fmt.Errorf("failed to install Grafana: %w", err)
    }
    
    // Configure datasources
    if err := gc.configureDatasources(ctx); err != nil {
        return fmt.Errorf("failed to configure datasources: %w", err)
    }
    
    // Install Hedgehog dashboards
    if err := gc.installHedgehogDashboards(ctx); err != nil {
        return fmt.Errorf("failed to install Hedgehog dashboards: %w", err)
    }
    
    return nil
}
```

**Grafana Helm Configuration**:
```yaml
# Grafana configuration
grafana:
  replicas: 2
  resources:
    requests:
      cpu: 250m
      memory: 512Mi
    limits:
      cpu: 500m
      memory: 1Gi
  
  persistence:
    enabled: true
    storageClassName: fast-ssd
    size: 10Gi
    
  adminPassword: "${GRAFANA_ADMIN_PASSWORD}"
  
  grafana.ini:
    server:
      root_url: https://grafana.hoss.company.com
    auth:
      disable_login_form: false
    auth.ldap:
      enabled: true
      config_file: /etc/grafana/ldap.toml
    security:
      admin_user: admin
      cookie_secure: true
      cookie_samesite: strict
    users:
      allow_sign_up: false
      auto_assign_org: true
      auto_assign_org_role: Viewer
    database:
      type: postgres
      host: postgresql.grafana.svc.cluster.local:5432
      name: grafana
      user: grafana
      password: "${GRAFANA_DB_PASSWORD}"
      ssl_mode: require
      
  ldap:
    enabled: true
    config: |
      [[servers]]
      host = "ldap.company.com"
      port = 389
      use_ssl = false
      start_tls = true
      ssl_skip_verify = false
      bind_dn = "cn=grafana,ou=services,dc=company,dc=com"
      bind_password = "${LDAP_BIND_PASSWORD}"
      search_base_dns = ["dc=company,dc=com"]
      search_filter = "(&(objectClass=person)(uid=%s))"
      
      [[servers.attributes]]
      name = "givenName"
      surname = "sn"
      username = "uid"
      member_of = "memberOf"
      email = "mail"
      
      [[servers.group_mappings]]
      group_dn = "cn=grafana-admins,ou=groups,dc=company,dc=com"
      org_role = "Admin"
      
      [[servers.group_mappings]]
      group_dn = "cn=grafana-editors,ou=groups,dc=company,dc=com"
      org_role = "Editor"
      
      [[servers.group_mappings]]
      group_dn = "cn=grafana-viewers,ou=groups,dc=company,dc=com"
      org_role = "Viewer"
      
  plugins:
    - grafana-piechart-panel
    - grafana-worldmap-panel
    - grafana-clock-panel
    - grafana-simple-json-datasource
    - vonage-status-panel
    - grafana-polystat-panel
    
  datasources:
    datasources.yaml:
      apiVersion: 1
      datasources:
        - name: Prometheus
          type: prometheus
          url: http://prometheus.monitoring.svc.cluster.local:9090
          access: proxy
          isDefault: true
          jsonData:
            timeInterval: 30s
            queryTimeout: 60s
            httpMethod: POST
        - name: Loki
          type: loki
          url: http://loki.monitoring.svc.cluster.local:3100
          access: proxy
          jsonData:
            maxLines: 1000
        - name: Alertmanager
          type: alertmanager
          url: http://alertmanager.monitoring.svc.cluster.local:9093
          access: proxy
          jsonData:
            implementation: prometheus
            
  dashboardProviders:
    dashboardproviders.yaml:
      apiVersion: 1
      providers:
        - name: 'hedgehog-dashboards'
          orgId: 1
          folder: 'Hedgehog'
          type: file
          disableDeletion: false
          updateIntervalSeconds: 10
          allowUiUpdates: true
          options:
            path: /var/lib/grafana/dashboards/hedgehog
        - name: 'system-dashboards'
          orgId: 1
          folder: 'System'
          type: file
          disableDeletion: false
          updateIntervalSeconds: 10
          allowUiUpdates: true
          options:
            path: /var/lib/grafana/dashboards/system
            
  ingress:
    enabled: true
    annotations:
      kubernetes.io/ingress.class: nginx
      cert-manager.io/cluster-issuer: letsencrypt-prod
      nginx.ingress.kubernetes.io/ssl-redirect: "true"
    hosts:
      - grafana.hoss.company.com
    tls:
      - secretName: grafana-tls
        hosts:
          - grafana.hoss.company.com

sidecar:
  dashboards:
    enabled: true
    label: grafana_dashboard
    labelValue: "1"
    folder: /tmp/dashboards
    searchNamespace: ALL
    provider:
      foldersFromFilesStructure: true
  datasources:
    enabled: true
    label: grafana_datasource
    labelValue: "1"
    searchNamespace: ALL
```

**Hedgehog Fabric Overview Dashboard**:
```json
{
  "dashboard": {
    "id": null,
    "title": "Hedgehog Fabric Overview",
    "tags": ["hedgehog", "fabric", "overview"],
    "timezone": "browser",
    "panels": [
      {
        "id": 1,
        "title": "Fabric Status",
        "type": "stat",
        "targets": [
          {
            "expr": "count(hedgehog_fabric_active)",
            "legendFormat": "Active Fabrics"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "color": {
              "mode": "thresholds"
            },
            "thresholds": {
              "steps": [
                {"color": "green", "value": null}
              ]
            }
          }
        },
        "gridPos": {"h": 8, "w": 6, "x": 0, "y": 0}
      },
      {
        "id": 2,
        "title": "Switch Connectivity",
        "type": "graph",
        "targets": [
          {
            "expr": "hedgehog_switch_connected",
            "legendFormat": "{{switch_name}}"
          }
        ],
        "yAxes": [
          {
            "min": 0,
            "max": 1,
            "label": "Connected"
          }
        ],
        "gridPos": {"h": 8, "w": 12, "x": 6, "y": 0}
      },
      {
        "id": 3,
        "title": "BGP Session Status",
        "type": "table",
        "targets": [
          {
            "expr": "hedgehog_bgp_session_state",
            "format": "table",
            "instant": true
          }
        ],
        "transformations": [
          {
            "id": "organize",
            "options": {
              "excludeByName": {
                "__name__": true,
                "job": true,
                "instance": true
              },
              "renameByName": {
                "switch_name": "Switch",
                "peer_ip": "Peer IP",
                "peer_as": "Peer AS",
                "Value": "State"
              }
            }
          }
        ],
        "gridPos": {"h": 8, "w": 12, "x": 0, "y": 8}
      },
      {
        "id": 4,
        "title": "Interface Utilization",
        "type": "graph",
        "targets": [
          {
            "expr": "hedgehog_interface_utilization_percent",
            "legendFormat": "{{switch_name}}-{{interface}}"
          }
        ],
        "yAxes": [
          {
            "min": 0,
            "max": 100,
            "label": "Utilization (%)"
          }
        ],
        "thresholds": [
          {
            "value": 80,
            "colorMode": "critical",
            "op": "gt"
          }
        ],
        "gridPos": {"h": 8, "w": 12, "x": 12, "y": 8}
      },
      {
        "id": 5,
        "title": "Fabric Sync Status",
        "type": "singlestat",
        "targets": [
          {
            "expr": "hedgehog_fabric_sync_errors_total",
            "legendFormat": "{{fabric}}"
          }
        ],
        "valueName": "current",
        "colorBackground": true,
        "thresholds": "0,1",
        "colors": ["green", "yellow", "red"],
        "gridPos": {"h": 4, "w": 6, "x": 0, "y": 16}
      },
      {
        "id": 6,
        "title": "Network Topology",
        "type": "graph",
        "targets": [
          {
            "expr": "hedgehog_topology_connections",
            "legendFormat": "{{connection_type}}"
          }
        ],
        "gridPos": {"h": 8, "w": 18, "x": 6, "y": 16}
      }
    ],
    "time": {
      "from": "now-1h",
      "to": "now"
    },
    "refresh": "30s"
  }
}
```

### 4. NetBox with HNP - Network Source of Truth

#### Component Overview
NetBox serves as the authoritative source of truth for network infrastructure with the Hedgehog NetBox Plugin providing GitOps integration and fabric management capabilities.

#### Technical Specifications

**Container Images**:
```yaml
images:
  netbox:
    repository: "netboxcommunity/netbox"
    tag: "v3.6.0"
    pullPolicy: "IfNotPresent"
  nginx:
    repository: "nginx"
    tag: "1.25.3-alpine"
    pullPolicy: "IfNotPresent"
  postgresql:
    repository: "postgres"
    tag: "15.4-alpine"
    pullPolicy: "IfNotPresent"
  redis:
    repository: "redis"
    tag: "7.2.3-alpine"
    pullPolicy: "IfNotPresent"
```

**Resource Requirements**:
```yaml
resources:
  netbox:
    requests:
      cpu: "500m"
      memory: "1Gi"
    limits:
      cpu: "1000m"
      memory: "2Gi"
  nginx:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
  postgresql:
    requests:
      cpu: "500m"
      memory: "1Gi"
    limits:
      cpu: "1000m"
      memory: "2Gi"
  redis:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
```

**Configuration Implementation**:
```go
type NetBoxComponent struct {
    config      *NetBoxConfig
    kubeClient  kubernetes.Interface
    helmClient  helm.Interface
    namespace   string
}

type NetBoxConfig struct {
    Enabled         bool                    `yaml:"enabled"`
    Version         string                  `yaml:"version"`
    Namespace       string                  `yaml:"namespace"`
    Replicas        int                     `yaml:"replicas"`
    Resources       ResourceRequirements    `yaml:"resources"`
    AdminPassword   string                  `yaml:"admin_password"`
    SecretKey       string                  `yaml:"secret_key"`
    AllowedHosts    []string                `yaml:"allowed_hosts"`
    Debug           bool                    `yaml:"debug"`
    Database        DatabaseConfig          `yaml:"database"`
    Redis           RedisConfig             `yaml:"redis"`
    Plugins         []string                `yaml:"plugins"`
    PluginConfig    map[string]interface{}  `yaml:"plugin_config"`
    Media           MediaConfig             `yaml:"media"`
    Reports         ReportsConfig           `yaml:"reports"`
    Scripts         ScriptsConfig           `yaml:"scripts"`
}

type DatabaseConfig struct {
    Type          string `yaml:"type"`
    Host          string `yaml:"host"`
    Port          int    `yaml:"port"`
    Name          string `yaml:"name"`
    User          string `yaml:"user"`
    Password      string `yaml:"password"`
    Size          string `yaml:"size"`
    Replicas      int    `yaml:"replicas"`
    BackupEnabled bool   `yaml:"backup_enabled"`
}

type RedisConfig struct {
    Host         string `yaml:"host"`
    Port         int    `yaml:"port"`
    Password     string `yaml:"password"`
    Database     int    `yaml:"database"`
    Size         string `yaml:"size"`
    Replicas     int    `yaml:"replicas"`
    Sentinel     bool   `yaml:"sentinel"`
}

func (nc *NetBoxComponent) Install(ctx context.Context, config ComponentConfig) error {
    // Create namespace
    if err := nc.createNamespace(ctx); err != nil {
        return fmt.Errorf("failed to create namespace: %w", err)
    }
    
    // Install PostgreSQL
    if err := nc.installPostgreSQL(ctx); err != nil {
        return fmt.Errorf("failed to install PostgreSQL: %w", err)
    }
    
    // Install Redis
    if err := nc.installRedis(ctx); err != nil {
        return fmt.Errorf("failed to install Redis: %w", err)
    }
    
    // Install NetBox
    if err := nc.installNetBox(ctx); err != nil {
        return fmt.Errorf("failed to install NetBox: %w", err)
    }
    
    // Configure HNP plugin
    if err := nc.configureHNPPlugin(ctx); err != nil {
        return fmt.Errorf("failed to configure HNP plugin: %w", err)
    }
    
    return nil
}
```

**NetBox Helm Configuration**:
```yaml
# NetBox configuration
netbox:
  replicaCount: 2
  image:
    repository: netboxcommunity/netbox
    tag: v3.6.0
    pullPolicy: IfNotPresent
    
  resources:
    requests:
      cpu: 500m
      memory: 1Gi
    limits:
      cpu: 1000m
      memory: 2Gi
      
  persistence:
    enabled: true
    storageClass: fast-ssd
    size: 10Gi
    
  superuser:
    name: admin
    email: admin@company.com
    password: "${NETBOX_ADMIN_PASSWORD}"
    
  allowedHosts:
    - "*"
    
  secretKey: "${NETBOX_SECRET_KEY}"
  
  existingSecret: ""
  
  email:
    server: smtp.company.com
    port: 587
    username: netbox@company.com
    password: "${NETBOX_EMAIL_PASSWORD}"
    from: netbox@company.com
    use_ssl: false
    use_tls: true
    
  admins:
    - ["Admin", "admin@company.com"]
    
  logging:
    disable_existing_loggers: false
    handlers:
      console:
        class: logging.StreamHandler
    loggers:
      django:
        handlers: [console]
        level: INFO
      netbox:
        handlers: [console]
        level: INFO
        
  plugins:
    - netbox_hedgehog_plugin
    
  pluginsConfig:
    netbox_hedgehog_plugin:
      git_repositories:
        - name: "fabric-configs"
          url: "https://github.com/customer/fabric-configs.git"
          branch: "main"
          auth_type: "token"
          token: "${GIT_TOKEN}"
          path: "fabrics"
        - name: "device-configs"
          url: "https://github.com/customer/device-configs.git"
          branch: "main"
          auth_type: "ssh"
          ssh_key: "${GIT_SSH_KEY}"
          path: "devices"
      argocd_integration:
        enabled: true
        server: "https://argocd.hoss.company.com"
        token: "${ARGOCD_TOKEN}"
        project: "fabric-management"
        auto_sync: true
        sync_policy: "automated"
        prune: true
        self_heal: true
      monitoring_integration:
        prometheus_url: "http://prometheus.monitoring.svc.cluster.local:9090"
        grafana_url: "http://grafana.monitoring.svc.cluster.local:3000"
        metrics_enabled: true
        custom_metrics:
          - name: "fabric_device_count"
            query: "count(hedgehog_devices)"
          - name: "fabric_connection_count"
            query: "count(hedgehog_connections)"
      validation_rules:
        enforce_naming_convention: true
        require_documentation: true
        validate_ip_allocations: true
        check_cable_connections: true
      backup_config:
        enabled: true
        schedule: "0 2 * * *"
        retention_days: 30
        s3_bucket: "netbox-backups"
        s3_region: "us-west-2"
        
  extraConfig:
    - secret:
        secretName: netbox-extra-config
        
  postgresql:
    enabled: true
    auth:
      username: netbox
      password: "${POSTGRESQL_PASSWORD}"
      database: netbox
    primary:
      persistence:
        enabled: true
        storageClass: fast-ssd
        size: 20Gi
      resources:
        requests:
          cpu: 500m
          memory: 1Gi
        limits:
          cpu: 1000m
          memory: 2Gi
    readReplicas:
      replicaCount: 1
      persistence:
        enabled: true
        storageClass: fast-ssd
        size: 20Gi
      resources:
        requests:
          cpu: 250m
          memory: 512Mi
        limits:
          cpu: 500m
          memory: 1Gi
          
  redis:
    enabled: true
    auth:
      enabled: true
      password: "${REDIS_PASSWORD}"
    master:
      persistence:
        enabled: true
        storageClass: fast-ssd
        size: 2Gi
      resources:
        requests:
          cpu: 100m
          memory: 128Mi
        limits:
          cpu: 200m
          memory: 256Mi
    replica:
      replicaCount: 1
      persistence:
        enabled: true
        storageClass: fast-ssd
        size: 2Gi
      resources:
        requests:
          cpu: 100m
          memory: 128Mi
        limits:
          cpu: 200m
          memory: 256Mi
          
  ingress:
    enabled: true
    annotations:
      kubernetes.io/ingress.class: nginx
      cert-manager.io/cluster-issuer: letsencrypt-prod
      nginx.ingress.kubernetes.io/ssl-redirect: "true"
      nginx.ingress.kubernetes.io/proxy-body-size: "100m"
    hosts:
      - host: netbox.hoss.company.com
        paths:
          - path: /
            pathType: Prefix
    tls:
      - secretName: netbox-tls
        hosts:
          - netbox.hoss.company.com
```

**HNP Plugin Configuration**:
```python
# NetBox HNP plugin configuration
from netbox_hedgehog_plugin.config import HedgehogConfig

# Plugin configuration
PLUGINS_CONFIG = {
    'netbox_hedgehog_plugin': {
        'git_repositories': [
            {
                'name': 'fabric-configs',
                'url': 'https://github.com/customer/fabric-configs.git',
                'branch': 'main',
                'auth_type': 'token',
                'token': os.getenv('GIT_TOKEN'),
                'path': 'fabrics',
                'auto_sync': True,
                'sync_interval': 300,  # 5 minutes
                'webhooks': [
                    {
                        'url': 'https://argocd.hoss.company.com/api/v1/applications/sync',
                        'secret': os.getenv('ARGOCD_WEBHOOK_SECRET'),
                        'events': ['push', 'pull_request']
                    }
                ]
            }
        ],
        'argocd_integration': {
            'enabled': True,
            'server': 'https://argocd.hoss.company.com',
            'token': os.getenv('ARGOCD_TOKEN'),
            'project': 'fabric-management',
            'application_template': {
                'metadata': {
                    'labels': {
                        'managed-by': 'hedgehog-netbox-plugin'
                    }
                },
                'spec': {
                    'syncPolicy': {
                        'automated': {
                            'prune': True,
                            'selfHeal': True
                        }
                    }
                }
            }
        },
        'monitoring_integration': {
            'prometheus_url': 'http://prometheus.monitoring.svc.cluster.local:9090',
            'grafana_url': 'http://grafana.monitoring.svc.cluster.local:3000',
            'metrics_enabled': True,
            'custom_metrics': [
                {
                    'name': 'fabric_device_count',
                    'query': 'count(hedgehog_devices)',
                    'interval': 60
                },
                {
                    'name': 'fabric_connection_count',
                    'query': 'count(hedgehog_connections)',
                    'interval': 60
                }
            ]
        },
        'validation_rules': {
            'enforce_naming_convention': True,
            'naming_patterns': {
                'devices': r'^[a-z0-9-]+$',
                'interfaces': r'^[a-zA-Z0-9/]+$',
                'cables': r'^[a-z0-9-]+$'
            },
            'require_documentation': True,
            'validate_ip_allocations': True,
            'check_cable_connections': True,
            'custom_validators': [
                'netbox_hedgehog_plugin.validators.FabricTopologyValidator',
                'netbox_hedgehog_plugin.validators.BGPConfigValidator'
            ]
        },
        'backup_config': {
            'enabled': True,
            'schedule': '0 2 * * *',
            'retention_days': 30,
            's3_bucket': 'netbox-backups',
            's3_region': 'us-west-2',
            'encryption': True
        }
    }
}

# Custom field definitions
CUSTOM_FIELDS = {
    'hedgehog_fabric_id': {
        'type': 'text',
        'label': 'Hedgehog Fabric ID',
        'description': 'Unique identifier for Hedgehog fabric',
        'required': True,
        'validation_regex': r'^[a-z0-9-]+$'
    },
    'hedgehog_switch_role': {
        'type': 'select',
        'label': 'Hedgehog Switch Role',
        'description': 'Role of switch in Hedgehog fabric',
        'choices': [
            ('leaf', 'Leaf Switch'),
            ('spine', 'Spine Switch'),
            ('border', 'Border Switch')
        ],
        'required': True
    },
    'hedgehog_asn': {
        'type': 'integer',
        'label': 'Hedgehog ASN',
        'description': 'BGP AS Number for Hedgehog fabric',
        'required': True,
        'validation_minimum': 64512,
        'validation_maximum': 65535
    }
}
```

### 5. cert-manager - Certificate Management

#### Component Overview
cert-manager provides automated TLS certificate lifecycle management with support for both public and enterprise certificate authorities.

#### Technical Specifications

**Container Images**:
```yaml
images:
  controller:
    repository: "quay.io/jetstack/cert-manager-controller"
    tag: "v1.13.0"
    pullPolicy: "IfNotPresent"
  webhook:
    repository: "quay.io/jetstack/cert-manager-webhook"
    tag: "v1.13.0"
    pullPolicy: "IfNotPresent"
  cainjector:
    repository: "quay.io/jetstack/cert-manager-cainjector"
    tag: "v1.13.0"
    pullPolicy: "IfNotPresent"
  acmesolver:
    repository: "quay.io/jetstack/cert-manager-acmesolver"
    tag: "v1.13.0"
    pullPolicy: "IfNotPresent"
```

**Resource Requirements**:
```yaml
resources:
  controller:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
  webhook:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
  cainjector:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
```

**Configuration Implementation**:
```go
type CertManagerComponent struct {
    config      *CertManagerConfig
    kubeClient  kubernetes.Interface
    helmClient  helm.Interface
    namespace   string
}

type CertManagerConfig struct {
    Enabled         bool                    `yaml:"enabled"`
    Version         string                  `yaml:"version"`
    Namespace       string                  `yaml:"namespace"`
    Replicas        int                     `yaml:"replicas"`
    Resources       ResourceRequirements    `yaml:"resources"`
    ClusterIssuer   string                  `yaml:"cluster_issuer"`
    EnterpriseCA    bool                    `yaml:"enterprise_ca"`
    DNSProvider     string                  `yaml:"dns_provider"`
    Issuers         []IssuerConfig          `yaml:"issuers"`
    Certificates    []CertificateConfig     `yaml:"certificates"`
    Webhook         WebhookConfig           `yaml:"webhook"`
}

type IssuerConfig struct {
    Name            string                  `yaml:"name"`
    Type            string                  `yaml:"type"`
    Server          string                  `yaml:"server"`
    Email           string                  `yaml:"email"`
    DNSProvider     string                  `yaml:"dns_provider"`
    SecretName      string                  `yaml:"secret_name"`
    KeyAlgorithm    string                  `yaml:"key_algorithm"`
    KeySize         int                     `yaml:"key_size"`
    Solvers         []SolverConfig          `yaml:"solvers"`
}

type CertificateConfig struct {
    Name            string                  `yaml:"name"`
    SecretName      string                  `yaml:"secret_name"`
    IssuerRef       IssuerRefConfig         `yaml:"issuer_ref"`
    DNSNames        []string                `yaml:"dns_names"`
    IPAddresses     []string                `yaml:"ip_addresses"`
    URIs            []string                `yaml:"uris"`
    Duration        string                  `yaml:"duration"`
    RenewBefore     string                  `yaml:"renew_before"`
    Subject         SubjectConfig           `yaml:"subject"`
    KeyAlgorithm    string                  `yaml:"key_algorithm"`
    KeySize         int                     `yaml:"key_size"`
    KeyEncoding     string                  `yaml:"key_encoding"`
}

func (cmc *CertManagerComponent) Install(ctx context.Context, config ComponentConfig) error {
    // Install cert-manager CRDs
    if err := cmc.installCRDs(ctx); err != nil {
        return fmt.Errorf("failed to install CRDs: %w", err)
    }
    
    // Create namespace
    if err := cmc.createNamespace(ctx); err != nil {
        return fmt.Errorf("failed to create namespace: %w", err)
    }
    
    // Install cert-manager using Helm
    helmValues := cmc.generateHelmValues(config)
    if err := cmc.helmClient.Install(ctx, "cert-manager", "jetstack/cert-manager", helmValues); err != nil {
        return fmt.Errorf("failed to install cert-manager: %w", err)
    }
    
    // Create cluster issuers
    if err := cmc.createClusterIssuers(ctx); err != nil {
        return fmt.Errorf("failed to create cluster issuers: %w", err)
    }
    
    // Create certificates
    if err := cmc.createCertificates(ctx); err != nil {
        return fmt.Errorf("failed to create certificates: %w", err)
    }
    
    return nil
}
```

**cert-manager Helm Configuration**:
```yaml
# cert-manager configuration
cert-manager:
  installCRDs: true
  
  replicaCount: 2
  
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: 200m
      memory: 256Mi
      
  podDisruptionBudget:
    enabled: true
    minAvailable: 1
    
  securityContext:
    runAsNonRoot: true
    runAsUser: 1000
    runAsGroup: 1000
    fsGroup: 1000
    
  webhook:
    replicaCount: 2
    resources:
      requests:
        cpu: 100m
        memory: 128Mi
      limits:
        cpu: 200m
        memory: 256Mi
    securityContext:
      runAsNonRoot: true
      runAsUser: 1000
      runAsGroup: 1000
      fsGroup: 1000
      
  cainjector:
    replicaCount: 2
    resources:
      requests:
        cpu: 100m
        memory: 128Mi
      limits:
        cpu: 200m
        memory: 256Mi
    securityContext:
      runAsNonRoot: true
      runAsUser: 1000
      runAsGroup: 1000
      fsGroup: 1000
      
  prometheus:
    enabled: true
    servicemonitor:
      enabled: true
      namespace: monitoring
      labels:
        app: cert-manager
        
  global:
    logLevel: 2
    leaderElection:
      namespace: cert-manager
```

**Cluster Issuers Configuration**:
```yaml
# Let's Encrypt Production Issuer
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: admin@company.com
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
      - dns01:
          cloudflare:
            email: admin@company.com
            apiTokenSecretRef:
              name: cloudflare-api-token
              key: api-token
        selector:
          dnsZones:
            - "company.com"
            - "hoss.company.com"
      - http01:
          ingress:
            class: nginx
        selector:
          dnsNames:
            - "*.internal.company.com"

---
# Let's Encrypt Staging Issuer
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    email: admin@company.com
    privateKeySecretRef:
      name: letsencrypt-staging
    solvers:
      - dns01:
          cloudflare:
            email: admin@company.com
            apiTokenSecretRef:
              name: cloudflare-api-token
              key: api-token
      - http01:
          ingress:
            class: nginx

---
# Enterprise CA Issuer
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: enterprise-ca
spec:
  ca:
    secretName: enterprise-ca-key-pair

---
# Self-Signed Issuer (for bootstrapping)
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: selfsigned-issuer
spec:
  selfSigned: {}
```

**Certificate Configurations**:
```yaml
# Hedgehog TLS Certificate
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: hedgehog-tls
  namespace: cert-manager
spec:
  secretName: hedgehog-tls-secret
  issuerRef:
    name: letsencrypt-prod
    kind: ClusterIssuer
  dnsNames:
    - "*.hedgehog.company.com"
    - "hedgehog.company.com"
    - "*.hoss.company.com"
    - "hoss.company.com"
  duration: 2160h # 90 days
  renewBefore: 360h # 15 days
  subject:
    organizations:
      - "Company Inc"
    organizationalUnits:
      - "IT Department"
    countries:
      - "US"
    provinces:
      - "California"
    localities:
      - "San Francisco"
  keyAlgorithm: RSA
  keySize: 2048
  keyEncoding: PKCS1

---
# ArgoCD TLS Certificate
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: argocd-tls
  namespace: argocd
spec:
  secretName: argocd-tls-secret
  issuerRef:
    name: letsencrypt-prod
    kind: ClusterIssuer
  dnsNames:
    - "argocd.hoss.company.com"
  duration: 2160h # 90 days
  renewBefore: 360h # 15 days

---
# Grafana TLS Certificate
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: grafana-tls
  namespace: monitoring
spec:
  secretName: grafana-tls-secret
  issuerRef:
    name: letsencrypt-prod
    kind: ClusterIssuer
  dnsNames:
    - "grafana.hoss.company.com"
  duration: 2160h # 90 days
  renewBefore: 360h # 15 days

---
# NetBox TLS Certificate
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: netbox-tls
  namespace: netbox
spec:
  secretName: netbox-tls-secret
  issuerRef:
    name: letsencrypt-prod
    kind: ClusterIssuer
  dnsNames:
    - "netbox.hoss.company.com"
  duration: 2160h # 90 days
  renewBefore: 360h # 15 days
```

### 6. NGINX Ingress - External Access Controller

#### Component Overview
NGINX Ingress Controller provides secure external access and load balancing for all HEMC components with enterprise-grade security features.

#### Technical Specifications

**Container Images**:
```yaml
images:
  controller:
    repository: "registry.k8s.io/ingress-nginx/controller"
    tag: "v1.9.0"
    pullPolicy: "IfNotPresent"
  defaultbackend:
    repository: "registry.k8s.io/defaultbackend-amd64"
    tag: "1.5"
    pullPolicy: "IfNotPresent"
  kube_webhook_certgen:
    repository: "registry.k8s.io/ingress-nginx/kube-webhook-certgen"
    tag: "v20230407"
    pullPolicy: "IfNotPresent"
```

**Resource Requirements**:
```yaml
resources:
  controller:
    requests:
      cpu: "250m"
      memory: "256Mi"
    limits:
      cpu: "500m"
      memory: "512Mi"
  defaultbackend:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
```

**Configuration Implementation**:
```go
type NGINXIngressComponent struct {
    config      *NGINXIngressConfig
    kubeClient  kubernetes.Interface
    helmClient  helm.Interface
    namespace   string
}

type NGINXIngressConfig struct {
    Enabled         bool                    `yaml:"enabled"`
    Version         string                  `yaml:"version"`
    Namespace       string                  `yaml:"namespace"`
    Replicas        int                     `yaml:"replicas"`
    Resources       ResourceRequirements    `yaml:"resources"`
    ServiceType     string                  `yaml:"service_type"`
    SSLProtocols    string                  `yaml:"ssl_protocols"`
    SSLCiphers      string                  `yaml:"ssl_ciphers"`
    ForceSSLRedirect bool                   `yaml:"force_ssl_redirect"`
    UseHTTP2        bool                    `yaml:"use_http2"`
    ClientMaxBodySize string                `yaml:"client_max_body_size"`
    RateLimiting    RateLimitingConfig      `yaml:"rate_limiting"`
    Monitoring      MonitoringConfig        `yaml:"monitoring"`
    Security        SecurityConfig          `yaml:"security"`
}

type RateLimitingConfig struct {
    Enabled             bool   `yaml:"enabled"`
    RequestsPerMinute   int    `yaml:"requests_per_minute"`
    Burst               int    `yaml:"burst"`
    Zone                string `yaml:"zone"`
    Key                 string `yaml:"key"`
}

func (nic *NGINXIngressComponent) Install(ctx context.Context, config ComponentConfig) error {
    // Create namespace
    if err := nic.createNamespace(ctx); err != nil {
        return fmt.Errorf("failed to create namespace: %w", err)
    }
    
    // Install NGINX Ingress using Helm
    helmValues := nic.generateHelmValues(config)
    if err := nic.helmClient.Install(ctx, "nginx-ingress", "ingress-nginx/ingress-nginx", helmValues); err != nil {
        return fmt.Errorf("failed to install NGINX Ingress: %w", err)
    }
    
    // Configure ingress rules
    if err := nic.configureIngressRules(ctx); err != nil {
        return fmt.Errorf("failed to configure ingress rules: %w", err)
    }
    
    return nil
}
```

**NGINX Ingress Helm Configuration**:
```yaml
# NGINX Ingress configuration
nginx-ingress:
  controller:
    replicaCount: 2
    
    image:
      repository: registry.k8s.io/ingress-nginx/controller
      tag: v1.9.0
      pullPolicy: IfNotPresent
      
    resources:
      requests:
        cpu: 250m
        memory: 256Mi
      limits:
        cpu: 500m
        memory: 512Mi
        
    podDisruptionBudget:
      enabled: true
      minAvailable: 1
      
    service:
      type: LoadBalancer
      annotations:
        service.beta.kubernetes.io/aws-load-balancer-type: "nlb"
        service.beta.kubernetes.io/aws-load-balancer-cross-zone-load-balancing-enabled: "true"
        service.beta.kubernetes.io/aws-load-balancer-ssl-cert: "arn:aws:acm:us-west-2:123456789012:certificate/12345678-1234-1234-1234-123456789012"
        service.beta.kubernetes.io/aws-load-balancer-backend-protocol: "tcp"
        service.beta.kubernetes.io/aws-load-balancer-ssl-ports: "https"
        
    config:
      ssl-protocols: "TLSv1.2 TLSv1.3"
      ssl-ciphers: "ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305:DHE-RSA-AES128-GCM-SHA256:DHE-RSA-AES256-GCM-SHA384"
      force-ssl-redirect: "true"
      use-http2: "true"
      client-max-body-size: "100m"
      proxy-buffer-size: "16k"
      proxy-buffers-number: "8"
      rate-limit: "100"
      rate-limit-window: "1m"
      enable-real-ip: "true"
      use-forwarded-headers: "true"
      compute-full-forwarded-for: "true"
      use-proxy-protocol: "false"
      server-tokens: "false"
      hide-headers: "Server,X-Powered-By"
      add-headers: "nginx-ingress/custom-headers"
      
    customHeaders:
      X-Frame-Options: "DENY"
      X-Content-Type-Options: "nosniff"
      X-XSS-Protection: "1; mode=block"
      Strict-Transport-Security: "max-age=31536000; includeSubDomains"
      Content-Security-Policy: "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'"
      
    metrics:
      enabled: true
      serviceMonitor:
        enabled: true
        namespace: monitoring
        labels:
          app: nginx-ingress
          
    admissionWebhooks:
      enabled: true
      patch:
        enabled: true
        
    extraArgs:
      default-ssl-certificate: "nginx-ingress/hedgehog-tls-secret"
      
  defaultBackend:
    enabled: true
    replicaCount: 2
    
    image:
      repository: registry.k8s.io/defaultbackend-amd64
      tag: "1.5"
      pullPolicy: IfNotPresent
      
    resources:
      requests:
        cpu: 100m
        memory: 128Mi
      limits:
        cpu: 200m
        memory: 256Mi
```

**Ingress Rules Configuration**:
```yaml
# ArgoCD Ingress
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: argocd-ingress
  namespace: argocd
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/force-ssl-redirect: "true"
    nginx.ingress.kubernetes.io/backend-protocol: "GRPC"
    nginx.ingress.kubernetes.io/grpc-backend: "true"
    nginx.ingress.kubernetes.io/server-snippet: |
      grpc_read_timeout 300;
      grpc_send_timeout 300;
      client_body_timeout 60;
      client_header_timeout 60;
      client_max_body_size 100m;
spec:
  tls:
    - hosts:
        - argocd.hoss.company.com
      secretName: argocd-tls-secret
  rules:
    - host: argocd.hoss.company.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: argocd-server
                port:
                  number: 80

---
# Grafana Ingress
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: grafana-ingress
  namespace: monitoring
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/force-ssl-redirect: "true"
    nginx.ingress.kubernetes.io/proxy-body-size: "100m"
spec:
  tls:
    - hosts:
        - grafana.hoss.company.com
      secretName: grafana-tls-secret
  rules:
    - host: grafana.hoss.company.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: grafana
                port:
                  number: 3000

---
# NetBox Ingress
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: netbox-ingress
  namespace: netbox
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/force-ssl-redirect: "true"
    nginx.ingress.kubernetes.io/proxy-body-size: "100m"
    nginx.ingress.kubernetes.io/proxy-connect-timeout: "60"
    nginx.ingress.kubernetes.io/proxy-send-timeout: "60"
    nginx.ingress.kubernetes.io/proxy-read-timeout: "60"
spec:
  tls:
    - hosts:
        - netbox.hoss.company.com
      secretName: netbox-tls-secret
  rules:
    - host: netbox.hoss.company.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: netbox
                port:
                  number: 8000
```

### 7. Longhorn - Storage Management

#### Component Overview
Longhorn provides distributed persistent storage for all HEMC components with automated backup and disaster recovery capabilities.

#### Technical Specifications

**Container Images**:
```yaml
images:
  manager:
    repository: "longhornio/longhorn-manager"
    tag: "v1.5.0"
    pullPolicy: "IfNotPresent"
  engine:
    repository: "longhornio/longhorn-engine"
    tag: "v1.5.0"
    pullPolicy: "IfNotPresent"
  ui:
    repository: "longhornio/longhorn-ui"
    tag: "v1.5.0"
    pullPolicy: "IfNotPresent"
  instancemanager:
    repository: "longhornio/longhorn-instance-manager"
    tag: "v1.5.0"
    pullPolicy: "IfNotPresent"
  sharemanager:
    repository: "longhornio/longhorn-share-manager"
    tag: "v1.5.0"
    pullPolicy: "IfNotPresent"
```

**Resource Requirements**:
```yaml
resources:
  manager:
    requests:
      cpu: "250m"
      memory: "512Mi"
    limits:
      cpu: "500m"
      memory: "1Gi"
  engine:
    requests:
      cpu: "250m"
      memory: "512Mi"
    limits:
      cpu: "500m"
      memory: "1Gi"
  ui:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "200m"
      memory: "256Mi"
```

**Configuration Implementation**:
```go
type LonghornComponent struct {
    config      *LonghornConfig
    kubeClient  kubernetes.Interface
    helmClient  helm.Interface
    namespace   string
}

type LonghornConfig struct {
    Enabled           bool                    `yaml:"enabled"`
    Version           string                  `yaml:"version"`
    Namespace         string                  `yaml:"namespace"`
    Resources         ResourceRequirements    `yaml:"resources"`
    DefaultSettings   DefaultSettingsConfig   `yaml:"default_settings"`
    StorageClasses    []StorageClassConfig    `yaml:"storage_classes"`
    BackupSchedules   []BackupScheduleConfig  `yaml:"backup_schedules"`
    Monitoring        MonitoringConfig        `yaml:"monitoring"`
    UI                UIConfig                `yaml:"ui"`
}

type DefaultSettingsConfig struct {
    BackupTarget              string `yaml:"backup_target"`
    BackupTargetCredential    string `yaml:"backup_target_credential"`
    DefaultReplicaCount       int    `yaml:"default_replica_count"`
    StorageOverProvisioningPercentage int `yaml:"storage_over_provisioning_percentage"`
    StorageMinimalAvailablePercentage int `yaml:"storage_minimal_available_percentage"`
    GuaranteedEngineManagerCPU        int `yaml:"guaranteed_engine_manager_cpu"`
    GuaranteedReplicaManagerCPU       int `yaml:"guaranteed_replica_manager_cpu"`
    UpgradeChecker                    bool `yaml:"upgrade_checker"`
    DeletionPolicy                    string `yaml:"deletion_policy"`
}

type StorageClassConfig struct {
    Name               string            `yaml:"name"`
    Provisioner        string            `yaml:"provisioner"`
    ReclaimPolicy      string            `yaml:"reclaim_policy"`
    VolumeBindingMode  string            `yaml:"volume_binding_mode"`
    AllowVolumeExpansion bool            `yaml:"allow_volume_expansion"`
    Parameters         map[string]string `yaml:"parameters"`
}

type BackupScheduleConfig struct {
    Name        string            `yaml:"name"`
    Cron        string            `yaml:"cron"`
    Retain      int               `yaml:"retain"`
    Labels      map[string]string `yaml:"labels"`
}

func (lc *LonghornComponent) Install(ctx context.Context, config ComponentConfig) error {
    // Create namespace
    if err := lc.createNamespace(ctx); err != nil {
        return fmt.Errorf("failed to create namespace: %w", err)
    }
    
    // Install Longhorn using Helm
    helmValues := lc.generateHelmValues(config)
    if err := lc.helmClient.Install(ctx, "longhorn", "longhorn/longhorn", helmValues); err != nil {
        return fmt.Errorf("failed to install Longhorn: %w", err)
    }
    
    // Configure storage classes
    if err := lc.configureStorageClasses(ctx); err != nil {
        return fmt.Errorf("failed to configure storage classes: %w", err)
    }
    
    // Configure backup schedules
    if err := lc.configureBackupSchedules(ctx); err != nil {
        return fmt.Errorf("failed to configure backup schedules: %w", err)
    }
    
    return nil
}
```

**Longhorn Helm Configuration**:
```yaml
# Longhorn configuration
longhorn:
  image:
    longhorn:
      manager:
        repository: longhornio/longhorn-manager
        tag: v1.5.0
      engine:
        repository: longhornio/longhorn-engine
        tag: v1.5.0
      ui:
        repository: longhornio/longhorn-ui
        tag: v1.5.0
        
  service:
    ui:
      type: ClusterIP
      nodePort: null
      
  persistence:
    defaultClass: true
    defaultClassReplicaCount: 2
    reclaimPolicy: Retain
    
  resources:
    manager:
      requests:
        cpu: 250m
        memory: 512Mi
      limits:
        cpu: 500m
        memory: 1Gi
    ui:
      requests:
        cpu: 100m
        memory: 128Mi
      limits:
        cpu: 200m
        memory: 256Mi
        
  defaultSettings:
    backupTarget: "s3://hoss-backups@us-west-2/"
    backupTargetCredentialSecret: "backup-target-secret"
    defaultReplicaCount: 2
    guaranteedEngineManagerCPU: 12
    guaranteedReplicaManagerCPU: 12
    storageOverProvisioningPercentage: 200
    storageMinimalAvailablePercentage: 25
    upgradeChecker: false
    defaultLonghornStaticStorageClass: "longhorn"
    deletionPolicy: "retain"
    nodeDownPodDeletionPolicy: "delete-both-statefulset-and-deployment-pod"
    allowRecurringJobWhileVolumeDetached: false
    createDefaultDiskLabeledNodes: false
    defaultDataLocality: "disabled"
    replicaSoftAntiAffinity: false
    volumeAttachmentRecoveryPolicy: "wait"
    
  ingress:
    enabled: true
    annotations:
      kubernetes.io/ingress.class: nginx
      cert-manager.io/cluster-issuer: letsencrypt-prod
      nginx.ingress.kubernetes.io/ssl-redirect: "true"
      nginx.ingress.kubernetes.io/force-ssl-redirect: "true"
      nginx.ingress.kubernetes.io/auth-type: basic
      nginx.ingress.kubernetes.io/auth-secret: longhorn-basic-auth
      nginx.ingress.kubernetes.io/auth-realm: "Authentication Required"
    host: longhorn.hoss.company.com
    tls: true
    tlsSecret: longhorn-tls-secret
    
  metrics:
    serviceMonitor:
      enabled: true
      namespace: monitoring
      labels:
        app: longhorn
```

**Storage Classes Configuration**:
```yaml
# Default Longhorn Storage Class
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: longhorn
  annotations:
    storageclass.kubernetes.io/is-default-class: "true"
provisioner: driver.longhorn.io
allowVolumeExpansion: true
reclaimPolicy: Retain
volumeBindingMode: Immediate
parameters:
  numberOfReplicas: "2"
  staleReplicaTimeout: "2880"
  fromBackup: ""
  fsType: "ext4"
  dataLocality: "disabled"

---
# Fast SSD Storage Class
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: longhorn-fast
provisioner: driver.longhorn.io
allowVolumeExpansion: true
reclaimPolicy: Retain
volumeBindingMode: Immediate
parameters:
  numberOfReplicas: "2"
  staleReplicaTimeout: "2880"
  diskSelector: "ssd"
  nodeSelector: "storage-node"
  fsType: "ext4"
  dataLocality: "disabled"

---
# Single Replica Storage Class (for development)
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: longhorn-single
provisioner: driver.longhorn.io
allowVolumeExpansion: true
reclaimPolicy: Delete
volumeBindingMode: Immediate
parameters:
  numberOfReplicas: "1"
  staleReplicaTimeout: "2880"
  fromBackup: ""
  fsType: "ext4"
  dataLocality: "disabled"
```

---

This comprehensive HEMC component specification provides implementation teams with detailed technical requirements for each component, including configuration, deployment, and integration patterns necessary for successful HOSS system implementation.