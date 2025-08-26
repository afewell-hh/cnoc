# HOSS (Hedgehog Operating System Stack) Bootable ISO Architecture

**Status**: Production Infrastructure Architecture  
**Component**: CNOC Deployment System  
**Last Updated**: 2025-08-26  

## Overview

HOSS (Hedgehog Operating System Stack) is the enterprise-grade bootable ISO deployment system for CNOC (Cloud NetOps Command). It provides a complete infrastructure stack that can be deployed from a single bootable ISO image, supporting both online and air-gapped deployment scenarios.

## Architecture Components

### Core System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    HOSS Bootable ISO                        │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │
│  │   cnocfab CLI   │  │  Infrastructure │  │   GitOps     │ │
│  │   Orchestrator  │  │   Components    │  │   Engine     │ │
│  └─────────────────┘  └─────────────────┘  └──────────────┘ │
│                                                             │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │              Kubernetes (K3s) Foundation               │ │
│  └─────────────────────────────────────────────────────────┘ │
│                                                             │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │                Linux Boot Environment                   │ │
│  │           (Ubuntu/Debian Base + Customizations)        │ │
│  └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### Component Stack

#### 1. Boot Environment Layer
- **Base OS**: Ubuntu/Debian with enterprise hardening
- **Boot Process**: UEFI/BIOS compatible boot loader
- **Hardware Detection**: Automatic hardware discovery and configuration
- **Network Configuration**: DHCP and static IP configuration support

#### 2. Container Orchestration Layer
- **Kubernetes Distribution**: K3s (lightweight Kubernetes)
- **Container Runtime**: containerd with OCI compliance
- **Networking**: Flannel CNI with network policy support
- **Storage**: Local storage with Longhorn distributed storage option

#### 3. Infrastructure Components Layer
- **ArgoCD**: GitOps continuous deployment engine
- **Prometheus**: Monitoring and metrics collection
- **Grafana**: Visualization and dashboards
- **cert-manager**: Certificate lifecycle management
- **NGINX Ingress**: External access and load balancing

#### 4. Management Layer
- **cnocfab CLI**: Primary management interface
- **Configuration Management**: Multi-document YAML configuration
- **Component Registry**: Modular component selection and management
- **Validation Framework**: Progressive validation pipeline

## Deployment Models

### 1. Single Node Deployment
```
┌─────────────────────────────────────────┐
│            HOSS Control Node            │
├─────────────────────────────────────────┤
│  • K3s Server + Agent                   │
│  • All infrastructure components        │
│  • Local storage                        │
│  • Development/Testing use case         │
└─────────────────────────────────────────┘
```

### 2. Multi-Node Cluster Deployment
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  Control Node 1 │    │  Control Node 2 │    │  Control Node 3 │
│  (K3s Server)   │    │  (K3s Server)   │    │  (K3s Server)   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
           │                      │                      │
           └──────────────────────┼──────────────────────┘
                                  │
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Worker Node   │    │   Worker Node   │    │   Worker Node   │
│   (K3s Agent)   │    │   (K3s Agent)   │    │   (K3s Agent)   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 3. Edge Deployment
```
┌─────────────────────────┐         ┌─────────────────────────┐
│     Central Cluster     │◄────────┤      Edge Location      │
│   (Management Hub)      │  GitOps │   (HOSS Single Node)    │
│                         │  Sync   │                         │
└─────────────────────────┘         └─────────────────────────┘
```

## Configuration Architecture

### Multi-Document YAML Structure

HOSS uses Kubernetes-style API versioning with multi-document YAML configuration:

```yaml
# Document 1: Control Node Configuration
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSControlNode
metadata:
  name: hoss-control-1
  namespace: hoss
spec:
  bootstrap:
    disk: "/dev/sda"
    hostname: "hoss-controller"
  networking:
    management:
      interface: "enp1s0"
      ip: "dhcp"

# Document 2: Component Configuration  
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSConfiguration
metadata:
  name: enterprise-config
  namespace: hoss
spec:
  mode: "production"
  version: "1.0.0"
  components:
    argocd:
      enabled: true
      version: "v2.9.0"
    prometheus:
      enabled: true
      version: "v2.47.0"

# Document 3: Enterprise Configuration
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSEnterpriseConfig
metadata:
  name: enterprise-integration
  namespace: hoss
spec:
  authentication:
    provider: "ldap"
  security:
    compliance_standard: "soc2"
    encryption:
      at_rest: true
      in_transit: true
```

## Component Dependencies

### Dependency Graph
```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│cert-manager │────▶│nginx-ingress│────▶│   ArgoCD    │
└─────────────┘     └─────────────┘     └─────────────┘
                                               │
┌─────────────┐     ┌─────────────┐           │
│  Longhorn   │────▶│ Prometheus  │◄──────────┘
└─────────────┘     └─────────────┘
                            │
                    ┌─────────────┐
                    │   Grafana   │
                    └─────────────┘
```

### Component Matrix
| Component | Required | Optional | Incompatible |
|-----------|----------|----------|--------------|
| ArgoCD | cert-manager, nginx-ingress | prometheus, grafana | - |
| Prometheus | storage | grafana, cert-manager | - |
| Grafana | storage | prometheus, nginx-ingress | - |
| NetBox | storage, cert-manager | nginx-ingress, prometheus | - |

## Security Architecture

### Network Security
- **Pod-to-Pod**: Network policies enforce micro-segmentation
- **External Access**: NGINX Ingress with TLS termination
- **Certificate Management**: Automated certificate lifecycle with cert-manager
- **Encryption**: TLS 1.3 for all communications

### Identity and Access Management
- **RBAC**: Kubernetes role-based access control
- **Service Accounts**: Dedicated service accounts per component
- **Enterprise Integration**: LDAP/AD, SAML 2.0, OpenID Connect
- **Multi-Factor Authentication**: TOTP and WebAuthn support

### Compliance Frameworks
- **SOC 2 Type II**: Complete compliance automation
- **HIPAA**: Healthcare compliance validation  
- **PCI DSS**: Payment card industry compliance
- **ISO 27001**: Information security management

## Air-Gapped Deployment Architecture

### Bundle Structure
```
┌─────────────────────────────────────────┐
│            Air-Gapped Bundle            │
├─────────────────────────────────────────┤
│  • Container Images (compressed)        │
│  • Helm Charts                          │
│  • Configuration Templates              │
│  • Offline Documentation               │
│  • Certificate Authority Bundle         │
│  • Component Dependencies              │
└─────────────────────────────────────────┘
```

### Synchronization Process
1. **Bundle Preparation**: Extract all required artifacts
2. **Registry Synchronization**: Push images to air-gapped registry
3. **Configuration Adaptation**: Update image references
4. **Validation**: Verify bundle completeness and integrity

## Performance and Scaling

### Resource Requirements

#### Minimum Requirements (Single Node)
- **CPU**: 4 cores
- **Memory**: 8GB RAM
- **Storage**: 50GB SSD
- **Network**: 1Gbps Ethernet

#### Production Requirements (Multi-Node)
- **Control Nodes**: 8 cores, 16GB RAM, 100GB SSD each
- **Worker Nodes**: 16 cores, 32GB RAM, 200GB SSD each
- **Network**: 10Gbps Ethernet, redundant connections

### Scaling Patterns
- **Horizontal**: Add worker nodes for increased capacity
- **Vertical**: Increase resources on existing nodes
- **Edge**: Deploy single-node instances at edge locations
- **Multi-Cluster**: Federation for geographic distribution

## Disaster Recovery

### Backup Strategy
- **Configuration**: Git-based configuration management
- **State**: etcd backups with encryption
- **Persistent Data**: Volume snapshots
- **Certificates**: Automated certificate backup and rotation

### Recovery Procedures
1. **Infrastructure Recovery**: Redeploy from ISO with configuration
2. **State Recovery**: Restore etcd from encrypted backups
3. **Data Recovery**: Restore volumes from snapshots
4. **Application Recovery**: GitOps automatic redeployment

## Integration Points

### External System Integration
- **Container Registries**: Harbor, Docker Hub, AWS ECR, Azure ACR
- **Git Repositories**: GitHub, GitLab, Bitbucket, Azure DevOps
- **Identity Providers**: Active Directory, LDAP, SAML, OIDC
- **Monitoring Systems**: External Prometheus, DataDog, New Relic

### API Endpoints
- **Management API**: REST API for configuration management
- **Metrics API**: Prometheus-compatible metrics endpoint
- **Health API**: Kubernetes health and readiness checks
- **GitOps API**: ArgoCD API for deployment management

## Validation and Testing

### Progressive Validation Pipeline
1. **Schema Validation**: YAML syntax, structure, and data types
2. **Business Rule Validation**: Component compatibility and dependencies
3. **Deployment Validation**: Platform compatibility and resource requirements
4. **Enterprise Validation**: Security, compliance, and enterprise integration

### Testing Framework
- **Unit Tests**: Component configuration validation
- **Integration Tests**: Multi-component interaction testing
- **End-to-End Tests**: Complete deployment validation
- **Performance Tests**: Resource utilization and scaling tests

## Operational Considerations

### Maintenance Windows
- **Component Updates**: Rolling updates with zero downtime
- **Security Patches**: Automated patching with validation
- **Configuration Changes**: GitOps-driven configuration updates
- **Backup Operations**: Automated backup with retention policies

### Monitoring and Alerting
- **Infrastructure Monitoring**: Node and cluster health
- **Application Monitoring**: Component performance and availability
- **Security Monitoring**: Compliance and security event tracking
- **Business Monitoring**: Custom metrics and dashboards

---

**Related Documentation**:
- [HOSS Deployment Procedures](/docs/03-operations/deployment/hoss-infrastructure/)
- [CNOC CLI Reference](/docs/01-specifications/api-contracts/cnocfab-cli.md)
- [Enterprise Integration Guide](/docs/03-operations/runbooks/enterprise-integration.md)
- [Air-Gapped Deployment Guide](/docs/03-operations/deployment/air-gapped-deployment.md)