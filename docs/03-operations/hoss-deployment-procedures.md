# HOSS Deployment Procedures

**Status**: Production Operational Procedures  
**Component**: CNOC HOSS Infrastructure  
**Last Updated**: 2025-08-26  

## Overview

This document provides comprehensive operational procedures for deploying and managing HOSS (Hedgehog Operating System Stack) bootable ISO infrastructure. These procedures cover everything from initial ISO creation to production deployment and ongoing operations.

## Prerequisites

### System Requirements

#### Development/Build Environment
- **OS**: Ubuntu 20.04+ or Debian 11+
- **CPU**: 8+ cores
- **Memory**: 16GB+ RAM
- **Storage**: 100GB+ free space
- **Tools**: Docker, Go 1.24+, git, just

#### Target Deployment Environment
- **Hardware**: x86-64 compatible systems
- **Boot**: UEFI/BIOS compatibility
- **Network**: Ethernet connectivity (1Gbps+ recommended)
- **Storage**: 50GB+ available disk space per node

### Software Dependencies

```bash
# Required tools installation
sudo apt update && sudo apt install -y \
  docker.io \
  git \
  curl \
  wget \
  jq \
  unzip

# Install Go 1.24+
wget https://go.dev/dl/go1.24.linux-amd64.tar.gz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.24.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Install just (build automation)
curl --proto '=https' --tlsv1.2 -sSf https://just.systems/install.sh | bash -s -- --to /usr/local/bin
```

## ISO Creation Procedures

### 1. Environment Setup

```bash
# Clone CNOC repository
git clone https://github.com/hedgehog/cnoc
cd cnoc

# Initialize development environment
cd hossfab
just init

# Verify environment
just verify-env
```

### 2. Configuration Preparation

#### Basic Configuration Template
```bash
# Initialize with enterprise template
./cnocfab init --template enterprise

# Interactive configuration wizard
./cnocfab init --interactive

# Custom component selection
./cnocfab init --components argocd,prometheus,grafana,netbox
```

#### Configuration File Structure
```yaml
# hoss-config.yaml - Main configuration file
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSConfiguration
metadata:
  name: production-config
  namespace: hoss
spec:
  mode: "production"
  version: "1.0.0"
  deployment:
    type: "multi-node"  # single-node, multi-node, edge
    ha_enabled: true
  components:
    argocd:
      enabled: true
      version: "v2.9.0"
      ha_mode: true
    prometheus:
      enabled: true
      version: "v2.47.0"
      retention: "30d"
      storage: "50Gi"
    grafana:
      enabled: true
      version: "v10.2.0"
      admin_password: "secure-password"
    cert-manager:
      enabled: true
      version: "v1.13.0"
      cluster_issuer: "letsencrypt-prod"
```

### 3. Validation Process

```bash
# Basic configuration validation
./cnocfab validate

# Strict validation with enterprise rules
./cnocfab validate --strict --enterprise

# Platform-specific validation
./cnocfab validate --platform vmware --strict

# Component dependency validation
./cnocfab components validate --config hoss-config.yaml
```

### 4. ISO Build Process

#### Standard Build
```bash
# Build standard ISO
just build-iso

# Or using cnocfab directly
./cnocfab build iso --config hoss-config.yaml --output hoss-enterprise-v1.0.iso
```

#### Air-Gapped Build
```bash
# Prepare air-gapped bundle
./cnocfab enterprise air-gap prepare --registry registry.company.com

# Build air-gapped ISO
./cnocfab build iso --air-gapped --registry registry.company.com --output hoss-airgap-v1.0.iso
```

#### Advanced Build Options
```bash
# Verbose build with debug information
./cnocfab build iso --verbose --debug --log-file build.log

# Custom kernel and initrd
./cnocfab build iso --kernel custom-kernel --initrd custom-initrd

# Include additional packages
./cnocfab build iso --extra-packages "htop,vim,curl" --config hoss-config.yaml
```

### 5. Build Validation

```bash
# Validate ISO integrity
./cnocfab build validate --iso hoss-enterprise-v1.0.iso

# Test ISO boot (using QEMU)
just test-iso --iso hoss-enterprise-v1.0.iso

# Platform compatibility test
./cnocfab build test --platform all --iso hoss-enterprise-v1.0.iso
```

## Deployment Procedures

### 1. Pre-Deployment Checklist

- [ ] Hardware compatibility verified
- [ ] Network configuration documented
- [ ] Storage requirements met
- [ ] Security requirements reviewed
- [ ] Backup and recovery plan prepared
- [ ] Change management approval obtained

### 2. Single Node Deployment

#### Boot Process
```bash
# 1. Boot from HOSS ISO
#    - Insert USB/DVD with HOSS ISO
#    - Boot from removable media
#    - Select "HOSS Installation" from boot menu

# 2. Initial Configuration
#    Interactive installer will prompt for:
#    - Network configuration (DHCP/Static)
#    - Disk selection and partitioning
#    - Administrator credentials
#    - Component selection confirmation
```

#### Post-Boot Configuration
```bash
# Wait for system to complete initialization (5-10 minutes)
# SSH access will be available on port 22

# Verify cluster status
sudo kubectl get nodes
sudo kubectl get pods --all-namespaces

# Check HOSS components
sudo cnocfab status --all

# Access ArgoCD UI (if enabled)
kubectl port-forward svc/argocd-server -n argocd 8080:443 &
# Access at https://localhost:8080
```

### 3. Multi-Node Deployment

#### Control Plane Setup (First Node)
```bash
# Boot first control node with HOSS ISO
# During installation, select "Control Plane" mode
# Note the join token and API server endpoint displayed after installation

# Example output:
# Control Plane Join Command:
# sudo k3s server --server https://192.168.1.100:6443 --token K10abcd1234::server:abc123def456

# Worker Node Join Command:
# sudo k3s agent --server https://192.168.1.100:6443 --token K10abcd1234::agent:xyz789uvw012
```

#### Additional Control Nodes
```bash
# Boot additional nodes with HOSS ISO
# Select "Join Cluster" -> "Control Plane Node"
# Enter join command from first node

# Verify cluster status
sudo kubectl get nodes
# Should show multiple master nodes
```

#### Worker Node Addition
```bash
# Boot worker nodes with HOSS ISO
# Select "Join Cluster" -> "Worker Node"
# Enter worker join command

# Verify all nodes joined
sudo kubectl get nodes -o wide
```

### 4. Edge Deployment

#### Edge Node Configuration
```yaml
# edge-config.yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSConfiguration
metadata:
  name: edge-config
spec:
  mode: "edge"
  deployment:
    type: "single-node"
    edge_mode: true
    parent_cluster: "https://central-cluster.company.com:6443"
  components:
    argocd:
      enabled: true
      sync_mode: "pull"
      parent_url: "https://central-argocd.company.com"
```

#### Edge Deployment Process
```bash
# Build edge-specific ISO
./cnocfab build iso --config edge-config.yaml --output hoss-edge-v1.0.iso

# Deploy to edge location
# Boot from edge ISO
# Configuration will auto-sync from central cluster
```

## Air-Gapped Deployment

### 1. Preparation Phase

#### Bundle Creation
```bash
# Create air-gapped bundle on connected system
./cnocfab enterprise air-gap prepare \
  --registry registry.company.com \
  --output hoss-airgap-bundle.tar \
  --config hoss-config.yaml

# Verify bundle contents
./cnocfab enterprise air-gap validate --bundle hoss-airgap-bundle.tar
```

#### Transport to Air-Gapped Environment
```bash
# Secure transport of bundle to air-gapped environment
# - Physical media transfer
# - Secure file transfer
# - Network diode transfer

# Verify bundle integrity after transport
sha256sum hoss-airgap-bundle.tar
```

### 2. Air-Gapped Registry Setup

```bash
# Setup local container registry
docker run -d \
  --name hoss-registry \
  --restart=always \
  -p 5000:5000 \
  -v /opt/registry:/var/lib/registry \
  registry:2

# Synchronize bundle to local registry
./cnocfab enterprise air-gap sync \
  --bundle hoss-airgap-bundle.tar \
  --target-registry localhost:5000

# Verify images in local registry
curl http://localhost:5000/v2/_catalog
```

### 3. Air-Gapped Deployment

```bash
# Update configuration for air-gapped registry
./cnocfab config set registry.url localhost:5000
./cnocfab config set registry.insecure true

# Build air-gapped ISO
./cnocfab build iso --air-gapped --registry localhost:5000

# Deploy using standard procedures with air-gapped ISO
```

## Post-Deployment Configuration

### 1. Initial System Verification

```bash
# System health check
./cnocfab health --comprehensive

# Component status verification
kubectl get pods --all-namespaces
kubectl get services --all-namespaces
kubectl get ingress --all-namespaces

# Storage verification
kubectl get pv,pvc --all-namespaces
kubectl get storageclass
```

### 2. Security Configuration

#### Certificate Management
```bash
# Verify cert-manager installation
kubectl get pods -n cert-manager

# Create cluster issuer for production certificates
kubectl apply -f - <<EOF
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
    - http01:
        ingress:
          class: nginx
EOF
```

#### RBAC Configuration
```bash
# Create admin user
kubectl create serviceaccount hoss-admin -n kube-system

# Bind cluster admin role
kubectl create clusterrolebinding hoss-admin-binding \
  --clusterrole=cluster-admin \
  --serviceaccount=kube-system:hoss-admin

# Generate kubeconfig for admin user
./cnocfab admin generate-kubeconfig --user hoss-admin --output admin.kubeconfig
```

### 3. Monitoring Setup

#### Prometheus Configuration
```bash
# Verify Prometheus installation
kubectl get pods -n monitoring

# Access Prometheus UI
kubectl port-forward svc/prometheus-server -n monitoring 9090:80 &

# Verify metrics collection
curl http://localhost:9090/api/v1/targets
```

#### Grafana Configuration
```bash
# Get Grafana admin password
kubectl get secret grafana-admin-secret -n monitoring -o jsonpath='{.data.password}' | base64 -d

# Access Grafana UI
kubectl port-forward svc/grafana -n monitoring 3000:80 &

# Import HOSS dashboards
./cnocfab monitoring import-dashboards --grafana-url http://localhost:3000
```

### 4. GitOps Configuration

#### ArgoCD Setup
```bash
# Get ArgoCD admin password
kubectl get secret argocd-initial-admin-secret -n argocd -o jsonpath='{.data.password}' | base64 -d

# Access ArgoCD UI
kubectl port-forward svc/argocd-server -n argocd 8080:443 &

# Configure Git repository
argocd repo add https://github.com/company/hoss-apps \
  --username git-user \
  --password git-token

# Create application
argocd app create hoss-apps \
  --repo https://github.com/company/hoss-apps \
  --path apps/ \
  --dest-server https://kubernetes.default.svc \
  --dest-namespace default \
  --sync-policy automated
```

## Operational Procedures

### 1. Regular Maintenance

#### System Updates
```bash
# Update HOSS components
./cnocfab update --all --backup

# Update Kubernetes
./cnocfab k8s update --version v1.28.5 --rolling

# Update certificates
./cnocfab certificates renew --all
```

#### Backup Operations
```bash
# Backup cluster configuration
./cnocfab backup config --output hoss-config-backup-$(date +%Y%m%d).tar.gz

# Backup etcd
./cnocfab backup etcd --output etcd-backup-$(date +%Y%m%d).tar.gz

# Backup persistent volumes
./cnocfab backup volumes --all --output pv-backup-$(date +%Y%m%d).tar.gz
```

### 2. Troubleshooting Procedures

#### Common Issues and Solutions

**Issue**: Nodes not joining cluster
```bash
# Check join token validity
sudo k3s token list

# Regenerate token if expired
sudo k3s token create --ttl 24h

# Check network connectivity
ping <control-plane-ip>
telnet <control-plane-ip> 6443
```

**Issue**: Component not starting
```bash
# Check pod status
kubectl describe pod <pod-name> -n <namespace>

# Check logs
kubectl logs <pod-name> -n <namespace> --previous

# Check resource constraints
kubectl top nodes
kubectl top pods --all-namespaces
```

**Issue**: Storage issues
```bash
# Check storage classes
kubectl get storageclass

# Check PV/PVC status
kubectl get pv,pvc --all-namespaces

# Check storage provider logs
kubectl logs -n longhorn-system deployment/longhorn-driver-deployer
```

### 3. Scaling Operations

#### Adding Nodes
```bash
# Generate join token for new nodes
sudo k3s token create --print-join-command

# Add worker nodes
# Boot new nodes with HOSS ISO
# Use join command during installation

# Verify new nodes
kubectl get nodes
```

#### Removing Nodes
```bash
# Drain node before removal
kubectl drain <node-name> --ignore-daemonsets --delete-local-data

# Remove from cluster
kubectl delete node <node-name>

# Clean up node (on the node itself)
sudo systemctl stop k3s
sudo k3s-uninstall.sh  # or k3s-agent-uninstall.sh for agents
```

### 4. Security Procedures

#### Certificate Rotation
```bash
# Rotate service certificates
./cnocfab certificates rotate --services

# Rotate cluster certificates
./cnocfab certificates rotate --cluster --restart-services

# Verify certificate validity
./cnocfab certificates verify --all
```

#### Security Audit
```bash
# Run security scan
./cnocfab security scan --comprehensive --output security-audit.json

# Check for CVEs
./cnocfab security cve-scan --severity high

# Verify network policies
kubectl get networkpolicies --all-namespaces
```

## Enterprise Integration

### 1. Active Directory Integration

```yaml
# enterprise-auth.yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSEnterpriseConfig
metadata:
  name: enterprise-auth
spec:
  authentication:
    provider: "ldap"
    ldap:
      url: "ldap://dc.company.com:389"
      base_dn: "dc=company,dc=com"
      bind_dn: "cn=hoss,ou=service,dc=company,dc=com"
      bind_password_secret: "ldap-bind-secret"
      user_search:
        base_dn: "ou=users,dc=company,dc=com"
        filter: "(objectClass=person)"
        username_attribute: "sAMAccountName"
      group_search:
        base_dn: "ou=groups,dc=company,dc=com"
        filter: "(objectClass=group)"
```

### 2. Compliance Configuration

```bash
# Configure SOC2 compliance
./cnocfab enterprise compliance --framework soc2 --enable

# Configure HIPAA compliance
./cnocfab enterprise compliance --framework hipaa --enable --strict

# Generate compliance report
./cnocfab enterprise compliance report --framework all --output compliance-report.pdf
```

## Disaster Recovery

### 1. Backup Strategy

```bash
# Full cluster backup
./cnocfab backup full --output full-backup-$(date +%Y%m%d).tar.gz

# Incremental backup
./cnocfab backup incremental --base full-backup-20250826.tar.gz --output incremental-$(date +%Y%m%d).tar.gz

# Offsite backup sync
./cnocfab backup sync --destination s3://company-hoss-backups/
```

### 2. Recovery Procedures

#### Complete Cluster Recovery
```bash
# 1. Prepare new hardware with HOSS ISO
# 2. Boot and complete basic installation
# 3. Restore from backup

# Restore cluster configuration
./cnocfab restore config --backup hoss-config-backup-20250826.tar.gz

# Restore etcd data
./cnocfab restore etcd --backup etcd-backup-20250826.tar.gz

# Restore applications via GitOps
kubectl apply -f argocd-apps/
```

#### Partial Recovery
```bash
# Restore specific namespace
./cnocfab restore namespace --namespace monitoring --backup full-backup-20250826.tar.gz

# Restore specific application
argocd app sync <app-name> --prune --force
```

---

**Related Documentation**:
- [HOSS Architecture](/docs/02-architecture/hoss-bootable-iso-architecture.md)
- [CNOC CLI Reference](/docs/01-specifications/api-contracts/cnocfab-cli.md)
- [Troubleshooting Guide](/docs/03-operations/runbooks/hoss-troubleshooting.md)
- [Security Procedures](/docs/03-operations/runbooks/hoss-security-procedures.md)