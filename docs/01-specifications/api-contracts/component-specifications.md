# HOSS Component Specifications

**Status**: Production Component Specifications  
**Component**: CNOC HOSS Infrastructure Components  
**Version**: 1.0.0  
**Last Updated**: 2025-08-26  

## Overview

This document provides comprehensive specifications for all HOSS (Hedgehog Operating System Stack) components, including their configurations, dependencies, resource requirements, and integration patterns. Each component is designed to work seamlessly within the HOSS ecosystem while maintaining enterprise-grade reliability and security.

## Component Architecture

### Component Categories

```
HOSS Components
├── Core Infrastructure
│   ├── Kubernetes (K3s)
│   ├── Container Runtime (containerd)
│   └── Networking (Flannel CNI)
├── GitOps & CI/CD
│   ├── ArgoCD
│   └── Git Repository Integration
├── Monitoring & Observability
│   ├── Prometheus
│   ├── Grafana
│   └── AlertManager
├── Storage
│   ├── Local Storage Provisioner
│   └── Longhorn (Optional)
├── Security & Certificates
│   ├── cert-manager
│   └── RBAC Configuration
├── Networking & Ingress
│   ├── NGINX Ingress Controller
│   └── Network Policies
└── Enterprise Integration
    ├── NetBox (Optional)
    └── Authentication Providers
```

## Core Infrastructure Components

### Kubernetes (K3s)

**Description**: Lightweight Kubernetes distribution optimized for production workloads.

**Specification**
```yaml
component: k3s
version: "v1.28.5-k3s1"
category: core-infrastructure
required: true
```

**Configuration**
```yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: ComponentConfig
metadata:
  name: k3s
spec:
  version: "v1.28.5-k3s1"
  config:
    server_args:
      - --disable=traefik  # Use NGINX Ingress instead
      - --disable=servicelb  # Use MetalLB if needed
      - --cluster-cidr=10.42.0.0/16
      - --service-cidr=10.43.0.0/16
      - --cluster-dns=10.43.0.10
    agent_args:
      - --node-label=hoss.hedgehog.com/node-type=worker
    registries:
      mirrors:
        docker.io:
          endpoint:
            - "https://registry.company.com"
```

**Resource Requirements**
- **Control Plane**: 2 CPU, 4GB RAM, 20GB storage (minimum)
- **Worker Nodes**: 4 CPU, 8GB RAM, 50GB storage (minimum)

**Dependencies**: None (base component)

### Container Runtime (containerd)

**Description**: OCI-compliant container runtime integrated with K3s.

**Specification**
```yaml
component: containerd
version: "1.7.8"
category: core-infrastructure
required: true
embedded_in: k3s
```

**Configuration**
```toml
# /etc/rancher/k3s/config.toml
version = 2
[plugins]
  [plugins."io.containerd.grpc.v1.cri"]
    sandbox_image = "registry.company.com/pause:3.6"
    [plugins."io.containerd.grpc.v1.cri".registry]
      [plugins."io.containerd.grpc.v1.cri".registry.mirrors]
        [plugins."io.containerd.grpc.v1.cri".registry.mirrors."docker.io"]
          endpoint = ["https://registry.company.com"]
```

## GitOps & CI/CD Components

### ArgoCD

**Description**: GitOps continuous delivery tool for Kubernetes applications.

**Specification**
```yaml
component: argocd
version: "v2.9.0"
category: gitops
required: false
default_enabled: true
```

**Configuration**
```yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: ComponentConfig
metadata:
  name: argocd
spec:
  version: "v2.9.0"
  namespace: argocd
  ha_enabled: true
  config:
    server:
      host: argocd.company.com
      insecure: false
      grpc_web: true
      config:
        url: https://argocd.company.com
        dex.config: |
          connectors:
          - type: ldap
            name: Corporate LDAP
            config:
              host: ldap.company.com:389
              bindDN: cn=hoss,ou=service,dc=company,dc=com
              bindPW: $ldap_password
              usernamePrompt: Corporate Username
              userSearch:
                baseDN: ou=users,dc=company,dc=com
                filter: "(objectClass=person)"
                username: sAMAccountName
                idAttr: sAMAccountName
                emailAttr: mail
                nameAttr: displayName
              groupSearch:
                baseDN: ou=groups,dc=company,dc=com
                filter: "(objectClass=group)"
                userAttr: DN
                groupAttr: member
                nameAttr: name
    controller:
      replicas: 3
      resources:
        limits:
          cpu: "2"
          memory: "4Gi"
        requests:
          cpu: "1"
          memory: "2Gi"
    repoServer:
      replicas: 3
      resources:
        limits:
          cpu: "1"
          memory: "2Gi"
        requests:
          cpu: "500m"
          memory: "1Gi"
```

**Resource Requirements**
- **Server**: 1 CPU, 2GB RAM per replica
- **Controller**: 2 CPU, 4GB RAM per replica  
- **Repo Server**: 1 CPU, 2GB RAM per replica
- **Storage**: 10GB persistent storage

**Dependencies**
- cert-manager (for TLS certificates)
- nginx-ingress (for external access)

**Health Checks**
```yaml
health_checks:
  - name: server_health
    endpoint: /healthz
    port: 8080
    interval: 30s
  - name: metrics
    endpoint: /metrics
    port: 8083
    interval: 60s
```

## Monitoring & Observability Components

### Prometheus

**Description**: Monitoring system and time series database for metrics collection.

**Specification**
```yaml
component: prometheus
version: "v2.47.0"
category: monitoring
required: false
default_enabled: true
```

**Configuration**
```yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: ComponentConfig
metadata:
  name: prometheus
spec:
  version: "v2.47.0"
  namespace: monitoring
  config:
    server:
      retention: "30d"
      storage: "50Gi"
      replicas: 2
      resources:
        limits:
          cpu: "4"
          memory: "8Gi"
        requests:
          cpu: "2"
          memory: "4Gi"
    global:
      scrape_interval: 30s
      evaluation_interval: 30s
      external_labels:
        cluster: hoss-production
        region: us-west-2
    scrape_configs:
      - job_name: kubernetes-apiservers
        kubernetes_sd_configs:
          - role: endpoints
        scheme: https
        tls_config:
          ca_file: /var/run/secrets/kubernetes.io/serviceaccount/ca.crt
        bearer_token_file: /var/run/secrets/kubernetes.io/serviceaccount/token
        relabel_configs:
          - source_labels: [__meta_kubernetes_namespace, __meta_kubernetes_service_name, __meta_kubernetes_endpoint_port_name]
            action: keep
            regex: default;kubernetes;https
      - job_name: kubernetes-nodes
        kubernetes_sd_configs:
          - role: node
        scheme: https
        tls_config:
          ca_file: /var/run/secrets/kubernetes.io/serviceaccount/ca.crt
        bearer_token_file: /var/run/secrets/kubernetes.io/serviceaccount/token
        relabel_configs:
          - action: labelmap
            regex: __meta_kubernetes_node_label_(.+)
```

**Resource Requirements**
- **Server**: 2-4 CPU, 4-8GB RAM per replica
- **Storage**: 50GB+ persistent storage (scales with retention)
- **Network**: High IOPS storage recommended

**Dependencies**
- Storage class for persistent volumes
- RBAC permissions for Kubernetes API access

**Alerting Rules**
```yaml
groups:
  - name: hoss-infrastructure
    rules:
      - alert: NodeDown
        expr: up{job="kubernetes-nodes"} == 0
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "Node {{ $labels.instance }} is down"
          description: "Node {{ $labels.instance }} has been down for more than 5 minutes."
      
      - alert: PodCrashLooping
        expr: rate(kube_pod_container_status_restarts_total[5m]) > 0
        for: 1m
        labels:
          severity: warning
        annotations:
          summary: "Pod {{ $labels.namespace }}/{{ $labels.pod }} is crash looping"
          description: "Pod {{ $labels.namespace }}/{{ $labels.pod }} has been restarting frequently."
```

### Grafana

**Description**: Visualization and analytics platform for monitoring data.

**Specification**
```yaml
component: grafana
version: "10.2.0"
category: monitoring
required: false
default_enabled: true
```

**Configuration**
```yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: ComponentConfig
metadata:
  name: grafana
spec:
  version: "10.2.0"
  namespace: monitoring
  config:
    admin:
      user: admin
      password_secret: grafana-admin-secret
    server:
      host: grafana.company.com
      root_url: https://grafana.company.com
    auth:
      ldap:
        enabled: true
        config_file: /etc/grafana/ldap.toml
    database:
      type: postgres
      host: postgresql.monitoring:5432
      name: grafana
      user: grafana
      password_secret: grafana-db-secret
    datasources:
      - name: Prometheus
        type: prometheus
        url: http://prometheus-server:80
        access: proxy
        isDefault: true
    dashboards:
      - name: kubernetes-cluster
        folder: HOSS
        json: |
          # Kubernetes Cluster Overview Dashboard JSON
      - name: application-performance
        folder: HOSS
        json: |
          # Application Performance Dashboard JSON
```

**Resource Requirements**
- **Server**: 1 CPU, 2GB RAM
- **Database**: 1 CPU, 1GB RAM, 10GB storage
- **Storage**: 5GB for dashboards and configuration

**Dependencies**
- Prometheus (data source)
- PostgreSQL (database, optional)
- cert-manager (for TLS certificates)

## Storage Components

### Longhorn

**Description**: Cloud-native distributed block storage for Kubernetes.

**Specification**
```yaml
component: longhorn
version: "v1.5.0"
category: storage
required: false
default_enabled: false
```

**Configuration**
```yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: ComponentConfig
metadata:
  name: longhorn
spec:
  version: "v1.5.0"
  namespace: longhorn-system
  config:
    defaultSettings:
      backupTarget: s3://backup-bucket@us-west-2/
      backupTargetCredentialSecret: longhorn-backup-secret
      defaultDataPath: /var/lib/longhorn/
      replicaSoftAntiAffinity: true
      storageOverProvisioningPercentage: 200
      storageMinimalAvailablePercentage: 25
      upgradeChecker: false  # Disable for air-gapped
    storageClasses:
      - name: longhorn
        isDefault: true
        reclaimPolicy: Delete
        allowVolumeExpansion: true
        parameters:
          numberOfReplicas: "3"
          staleReplicaTimeout: "2880"
          fromBackup: ""
      - name: longhorn-retain
        isDefault: false
        reclaimPolicy: Retain
        allowVolumeExpansion: true
        parameters:
          numberOfReplicas: "3"
```

**Resource Requirements**
- **Manager**: 500m CPU, 512MB RAM per node
- **Engine**: Variable based on volume size
- **Storage**: 3+ nodes with available block devices

**Dependencies**
- open-iscsi package on all nodes
- Minimum 3 nodes for replication

## Security & Certificate Components

### cert-manager

**Description**: X.509 certificate management for Kubernetes.

**Specification**
```yaml
component: cert-manager
version: "v1.13.0"
category: security
required: false
default_enabled: true
```

**Configuration**
```yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: ComponentConfig
metadata:
  name: cert-manager
spec:
  version: "v1.13.0"
  namespace: cert-manager
  config:
    webhook:
      enabled: true
      resources:
        limits:
          cpu: "100m"
          memory: "128Mi"
        requests:
          cpu: "10m"
          memory: "32Mi"
    cainjector:
      enabled: true
      resources:
        limits:
          cpu: "100m"
          memory: "128Mi"
        requests:
          cpu: "10m"
          memory: "32Mi"
    clusterIssuers:
      - name: letsencrypt-prod
        spec:
          acme:
            server: https://acme-v02.api.letsencrypt.org/directory
            email: admin@company.com
            privateKeySecretRef:
              name: letsencrypt-prod
            solvers:
              - http01:
                  ingress:
                    class: nginx
      - name: corporate-ca
        spec:
          ca:
            secretName: corporate-ca-secret
```

**Resource Requirements**
- **Controller**: 100m CPU, 128MB RAM
- **Webhook**: 100m CPU, 128MB RAM  
- **CA Injector**: 100m CPU, 128MB RAM

**Dependencies**
- RBAC permissions for certificate management
- DNS provider integration (for DNS-01 challenges)

## Networking Components

### NGINX Ingress Controller

**Description**: Kubernetes ingress controller using NGINX.

**Specification**
```yaml
component: nginx-ingress
version: "v1.9.0"
category: networking
required: false
default_enabled: true
```

**Configuration**
```yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: ComponentConfig
metadata:
  name: nginx-ingress
spec:
  version: "v1.9.0"
  namespace: ingress-nginx
  config:
    controller:
      service:
        type: LoadBalancer  # or NodePort for on-premises
        externalIPs:
          - 192.168.1.100
        loadBalancerSourceRanges:
          - 10.0.0.0/8
          - 172.16.0.0/12
          - 192.168.0.0/16
      config:
        ssl-protocols: "TLSv1.2 TLSv1.3"
        ssl-ciphers: "ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256"
        use-gzip: "true"
        gzip-types: "text/plain text/css application/json application/javascript text/xml application/xml"
        server-name-hash-bucket-size: "128"
      resources:
        limits:
          cpu: "2"
          memory: "2Gi"
        requests:
          cpu: "1"
          memory: "1Gi"
      metrics:
        enabled: true
        serviceMonitor:
          enabled: true
```

**Resource Requirements**
- **Controller**: 1-2 CPU, 1-2GB RAM
- **Default Backend**: 50m CPU, 64MB RAM

**Dependencies**
- cert-manager (for automatic TLS certificates)
- MetalLB or external load balancer (for LoadBalancer service type)

## Enterprise Integration Components

### NetBox Integration (Optional)

**Description**: Network source of truth integration for CNOC.

**Specification**
```yaml
component: netbox
version: "v3.6.0"
category: enterprise
required: false
default_enabled: false
```

**Configuration**
```yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: ComponentConfig
metadata:
  name: netbox
spec:
  version: "v3.6.0"
  namespace: netbox
  config:
    web:
      replicas: 2
      resources:
        limits:
          cpu: "2"
          memory: "4Gi"
        requests:
          cpu: "1"
          memory: "2Gi"
    worker:
      replicas: 3
      resources:
        limits:
          cpu: "1"
          memory: "2Gi"
        requests:
          cpu: "500m"
          memory: "1Gi"
    database:
      type: postgresql
      host: postgresql.netbox:5432
      name: netbox
      user: netbox
      password_secret: netbox-db-secret
    redis:
      host: redis.netbox:6379
      database: 0
      password_secret: redis-password-secret
    plugins:
      - netbox-hnp  # Hedgehog NetBox Plugin
```

**Resource Requirements**
- **Web**: 1-2 CPU, 2-4GB RAM per replica
- **Worker**: 500m-1 CPU, 1-2GB RAM per replica
- **Database**: 2 CPU, 4GB RAM, 50GB+ storage
- **Redis**: 500m CPU, 1GB RAM

**Dependencies**
- PostgreSQL database
- Redis cache
- Persistent storage for media files

## Component Dependencies Matrix

| Component | Required Dependencies | Optional Dependencies | Incompatible With |
|-----------|----------------------|----------------------|-------------------|
| k3s | None | cert-manager, nginx-ingress | traefik (disabled) |
| argocd | cert-manager, nginx-ingress | prometheus, grafana | None |
| prometheus | storage-class | grafana, alertmanager | None |
| grafana | prometheus | cert-manager, nginx-ingress | None |
| cert-manager | None | nginx-ingress | None |
| nginx-ingress | None | cert-manager, metallb | traefik |
| longhorn | open-iscsi | None | local-path (conflicts) |
| netbox | postgresql, redis | nginx-ingress, cert-manager | None |

## Configuration Validation Rules

### Component Compatibility
```yaml
validation_rules:
  - name: argocd_dependencies
    condition: components.argocd.enabled == true
    requirements:
      - components.cert-manager.enabled == true
      - components.nginx-ingress.enabled == true
    message: "ArgoCD requires cert-manager and nginx-ingress"
  
  - name: grafana_datasource
    condition: components.grafana.enabled == true
    requirements:
      - components.prometheus.enabled == true
    message: "Grafana requires Prometheus as data source"
  
  - name: storage_conflict
    condition: components.longhorn.enabled == true
    conflicts:
      - storage.default_class == "local-path"
    message: "Longhorn conflicts with local-path as default storage"
```

### Resource Validation
```yaml
resource_validation:
  minimum_requirements:
    cpu_cores: 4
    memory_gb: 8
    storage_gb: 50
  
  recommended_requirements:
    cpu_cores: 16
    memory_gb: 32
    storage_gb: 200
  
  per_component_scaling:
    argocd:
      cpu_per_replica: 1
      memory_per_replica: "2Gi"
    prometheus:
      storage_per_day: "1Gi"
      memory_multiplier: 2  # 2x of storage size
```

## Component Lifecycle Management

### Installation Order
1. **Core Infrastructure**: k3s, containerd, CNI
2. **Security**: cert-manager, RBAC
3. **Networking**: nginx-ingress, network-policies  
4. **Storage**: longhorn (if enabled)
5. **Monitoring**: prometheus, grafana
6. **GitOps**: argocd
7. **Enterprise**: netbox (if enabled)

### Upgrade Procedures
```yaml
upgrade_strategy:
  rolling_update:
    - argocd
    - prometheus
    - grafana
    - nginx-ingress
  
  blue_green:
    - netbox
  
  maintenance_window:
    - k3s
    - cert-manager
    - longhorn
```

### Health Monitoring
```yaml
health_endpoints:
  argocd:
    - path: /healthz
      port: 8080
      expected_code: 200
  
  prometheus:
    - path: /-/healthy
      port: 9090
      expected_code: 200
  
  grafana:
    - path: /api/health
      port: 3000
      expected_response: '{"database": "ok"}'
```

---

**Related Documentation**:
- [HOSS Architecture](/docs/02-architecture/hoss-bootable-iso-architecture.md)
- [Deployment Procedures](/docs/03-operations/hoss-deployment-procedures.md)
- [CNOCFAB CLI Reference](/docs/01-specifications/api-contracts/cnocfab-cli-specification.md)
- [Configuration Examples](/docs/01-specifications/examples/hoss-configurations.md)