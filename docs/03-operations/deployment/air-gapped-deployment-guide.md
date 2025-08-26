# Air-Gapped HOSS Deployment Guide

**Status**: Production Deployment Guide  
**Component**: CNOC HOSS Air-Gapped Infrastructure  
**Security Level**: Restricted Environment  
**Last Updated**: 2025-08-26  

## Overview

This guide provides comprehensive procedures for deploying HOSS (Hedgehog Operating System Stack) in air-gapped environments where systems have no external internet connectivity. This deployment model is essential for high-security environments, compliance requirements, and edge locations with limited connectivity.

## Air-Gapped Architecture

### Network Isolation Model

```
┌─────────────────────────────────────────────────────────┐
│                Air-Gapped Environment                   │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  ┌─────────────────┐    ┌─────────────────┐             │
│  │ Local Container │    │ HOSS Cluster    │             │
│  │    Registry     │    │   (K3s Nodes)   │             │
│  │   (Harbor)      │    │                 │             │
│  └─────────────────┘    └─────────────────┘             │
│                                                         │
│  ┌─────────────────────────────────────────────────────┐ │
│  │          Air-Gap Validation & Transfer              │ │
│  │  • Media Transfer (DVD/USB)                        │ │
│  │  • Network Diode                                   │ │
│  │  • Secure File Transfer                            │ │
│  └─────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
                              ▲
                              │ One-way transfer
                              │
┌─────────────────────────────────────────────────────────┐
│              Connected Environment                       │
├─────────────────────────────────────────────────────────┤
│  ┌─────────────────┐    ┌─────────────────┐             │
│  │ Build Pipeline  │    │ Component       │             │
│  │   (cnocfab)     │    │   Registry      │             │
│  │                 │    │ (Docker Hub)    │             │
│  └─────────────────┘    └─────────────────┘             │
└─────────────────────────────────────────────────────────┘
```

## Prerequisites

### Connected Environment (Bundle Creation)

#### Hardware Requirements
- **CPU**: 8+ cores
- **Memory**: 16GB+ RAM  
- **Storage**: 200GB+ free space
- **Network**: High-speed internet connectivity

#### Software Requirements
```bash
# Required tools
sudo apt update && sudo apt install -y \
  docker.io \
  git \
  curl \
  wget \
  jq \
  unzip \
  tar \
  pigz

# Install cnocfab CLI
cd /path/to/cnoc/hossfab
go build -o cnocfab ./cmd/cnocfab
sudo mv cnocfab /usr/local/bin/
```

### Air-Gapped Environment (Target)

#### Infrastructure Requirements
- **Container Registry**: Harbor or Docker Registry v2
- **Storage**: Shared storage for cluster (NFS/Longhorn)
- **Network**: Internal network with DNS resolution
- **Security**: Network segmentation and access controls

#### Node Requirements (Minimum)
- **Control Nodes**: 3 nodes, 8 cores, 16GB RAM, 100GB SSD each
- **Worker Nodes**: 3+ nodes, 16 cores, 32GB RAM, 200GB SSD each
- **Registry Node**: 1 node, 4 cores, 8GB RAM, 500GB storage

## Phase 1: Bundle Creation (Connected Environment)

### 1. Environment Preparation

```bash
# Set up build environment
export AIRGAP_PROJECT="hoss-enterprise"
export AIRGAP_VERSION="v1.0.0"
export BUILD_DATE=$(date +%Y%m%d)
export BUNDLE_DIR="/opt/airgap-bundles"

# Create working directories
sudo mkdir -p $BUNDLE_DIR/{images,charts,manifests,documentation}
sudo chown $USER:$USER $BUNDLE_DIR -R
```

### 2. Configuration Preparation

#### Create Air-Gapped Configuration
```yaml
# airgap-config.yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSConfiguration
metadata:
  name: airgap-enterprise-config
  namespace: hoss
spec:
  mode: "production"
  version: "1.0.0"
  deployment:
    type: "multi-node"
    ha_enabled: true
    air_gapped: true
  registry:
    url: "registry.airgap.local:5000"
    insecure: false  # Use TLS in production
    credentials_secret: "registry-credentials"
  components:
    argocd:
      enabled: true
      version: "v2.9.0"
      ha_mode: true
      image_registry: "registry.airgap.local:5000"
    prometheus:
      enabled: true
      version: "v2.47.0"
      retention: "30d"
      storage: "50Gi"
      image_registry: "registry.airgap.local:5000"
    grafana:
      enabled: true
      version: "v10.2.0"
      image_registry: "registry.airgap.local:5000"
    cert-manager:
      enabled: true
      version: "v1.13.0"
      image_registry: "registry.airgap.local:5000"
    longhorn:
      enabled: true
      version: "v1.5.0"
      replicas: 3
      image_registry: "registry.airgap.local:5000"
```

### 3. Bundle Creation Process

#### Generate Air-Gap Bundle
```bash
# Create comprehensive air-gap bundle
cnocfab enterprise air-gap prepare \
  --config airgap-config.yaml \
  --output $BUNDLE_DIR/hoss-airgap-$AIRGAP_VERSION-$BUILD_DATE.tar \
  --include-docs \
  --include-tools \
  --compression-level 9

# Verify bundle creation
ls -lah $BUNDLE_DIR/
```

#### Manual Image Collection (if needed)
```bash
# Create image list
cat > image-list.txt << EOF
# Core Kubernetes images
rancher/k3s:v1.28.5-k3s1
rancher/klipper-helm:v0.8.2-build20230815
rancher/local-path-provisioner:v0.0.24

# ArgoCD images
quay.io/argoproj/argocd:v2.9.0
quay.io/argoproj/redis:7.0.11-alpine
haproxy:2.6.14-alpine

# Prometheus images
prom/prometheus:v2.47.0
prom/node-exporter:v1.6.1
prom/alertmanager:v0.26.0

# Grafana images
grafana/grafana:10.2.0

# cert-manager images
quay.io/jetstack/cert-manager-controller:v1.13.0
quay.io/jetstack/cert-manager-webhook:v1.13.0
quay.io/jetstack/cert-manager-cainjector:v1.13.0

# Longhorn images
longhornio/longhorn-manager:v1.5.0
longhornio/longhorn-engine:v1.5.0
longhornio/longhorn-instance-manager:v1.5.0
longhornio/longhorn-ui:v1.5.0
EOF

# Pull and save images
mkdir -p $BUNDLE_DIR/images
while IFS= read -r image; do
  if [[ ! "$image" =~ ^#.* ]] && [[ -n "$image" ]]; then
    echo "Pulling $image"
    docker pull "$image"
    image_file=$(echo "$image" | tr '/' '_' | tr ':' '_')
    docker save "$image" | pigz > "$BUNDLE_DIR/images/${image_file}.tar.gz"
  fi
done < image-list.txt
```

#### Collect Helm Charts
```bash
# Add required Helm repositories
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo add grafana https://grafana.github.io/helm-charts
helm repo add jetstack https://charts.jetstack.io
helm repo add longhorn https://charts.longhorn.io
helm repo update

# Download charts
mkdir -p $BUNDLE_DIR/charts
helm fetch prometheus-community/kube-prometheus-stack --untar --untardir $BUNDLE_DIR/charts
helm fetch grafana/grafana --untar --untardir $BUNDLE_DIR/charts  
helm fetch jetstack/cert-manager --untar --untardir $BUNDLE_DIR/charts
helm fetch longhorn/longhorn --untar --untardir $BUNDLE_DIR/charts
```

#### Package Documentation
```bash
# Include offline documentation
mkdir -p $BUNDLE_DIR/documentation
cp -r /path/to/cnoc/docs $BUNDLE_DIR/documentation/
cp README.md $BUNDLE_DIR/documentation/
cp LICENSE $BUNDLE_DIR/documentation/

# Create deployment scripts
cat > $BUNDLE_DIR/deploy-airgap.sh << 'EOF'
#!/bin/bash
set -e

echo "Starting HOSS air-gapped deployment..."

# Load configuration
source ./airgap.env

# Setup local registry
echo "Setting up local container registry..."
docker run -d --name registry --restart=always \
  -p 5000:5000 \
  -v $PWD/registry:/var/lib/registry \
  registry:2

# Load images
echo "Loading container images..."
for image_file in images/*.tar.gz; do
  echo "Loading $image_file"
  pigz -d -c "$image_file" | docker load
done

# Tag and push images to local registry
echo "Pushing images to local registry..."
docker images --format "table {{.Repository}}:{{.Tag}}" | grep -v REPOSITORY | while read image; do
  if [[ "$image" != "<none>:<none>" ]]; then
    new_image="localhost:5000/$image"
    docker tag "$image" "$new_image"
    docker push "$new_image"
  fi
done

echo "Air-gap bundle deployment complete!"
EOF

chmod +x $BUNDLE_DIR/deploy-airgap.sh
```

### 4. Bundle Validation and Packaging

```bash
# Validate bundle contents
cnocfab enterprise air-gap validate \
  --bundle $BUNDLE_DIR/hoss-airgap-$AIRGAP_VERSION-$BUILD_DATE.tar

# Create final compressed bundle
cd $BUNDLE_DIR
tar -czf hoss-airgap-complete-$AIRGAP_VERSION-$BUILD_DATE.tar.gz \
  hoss-airgap-$AIRGAP_VERSION-$BUILD_DATE.tar \
  deploy-airgap.sh \
  documentation/

# Generate checksums
sha256sum hoss-airgap-complete-$AIRGAP_VERSION-$BUILD_DATE.tar.gz > checksums.sha256
sha512sum hoss-airgap-complete-$AIRGAP_VERSION-$BUILD_DATE.tar.gz > checksums.sha512
```

## Phase 2: Secure Transfer to Air-Gapped Environment

### Transfer Methods

#### Method 1: Physical Media Transfer
```bash
# Prepare removable media (USB/DVD)
# Ensure media is clean and scanned
sudo dd if=/dev/zero of=/dev/sdX bs=1M count=100  # Clear first 100MB
sudo mkfs.ext4 /dev/sdX1

# Copy bundle to media
sudo mkdir -p /mnt/transfer
sudo mount /dev/sdX1 /mnt/transfer
sudo cp $BUNDLE_DIR/hoss-airgap-complete-*.tar.gz /mnt/transfer/
sudo cp $BUNDLE_DIR/checksums.* /mnt/transfer/
sudo umount /mnt/transfer
```

#### Method 2: Network Diode Transfer
```bash
# For environments with one-way network connectivity
# Configure secure file transfer
rsync -av --checksum \
  $BUNDLE_DIR/hoss-airgap-complete-*.tar.gz \
  transfer-server:/incoming/

# Send transfer notification
curl -X POST transfer-api/v1/notify \
  -d '{"file":"hoss-airgap-complete-'$AIRGAP_VERSION'-'$BUILD_DATE'.tar.gz","checksum":"'$(cat checksums.sha256)'"}'
```

#### Method 3: Secure File Transfer
```bash
# For environments with restricted but monitored connectivity
scp -C hoss-airgap-complete-*.tar.gz admin@airgap-host:/tmp/
scp -C checksums.* admin@airgap-host:/tmp/
```

### Transfer Validation

```bash
# On air-gapped side, validate transfer integrity
cd /path/to/transferred/files
sha256sum -c checksums.sha256
sha512sum -c checksums.sha512

# Verify file permissions and ownership
ls -la hoss-airgap-complete-*.tar.gz
```

## Phase 3: Air-Gapped Environment Setup

### 1. Registry Infrastructure Deployment

#### Harbor Registry Setup (Recommended)
```bash
# Download Harbor installer (pre-transfer this)
# Extract Harbor
tar xvf harbor-offline-installer-v2.9.0.tgz

# Configure Harbor
cd harbor
cp harbor.yml.tmpl harbor.yml

# Edit harbor.yml
hostname: registry.airgap.local
http:
  port: 80
https:
  port: 443
  certificate: /data/cert/server.crt
  private_key: /data/cert/server.key
harbor_admin_password: SecurePassword123
database:
  password: SecureDBPassword123
  
# Install Harbor
sudo ./prepare
sudo ./install.sh --with-chartmuseum --with-trivy
```

#### Simple Docker Registry (Alternative)
```bash
# Create registry directories
sudo mkdir -p /opt/registry/{data,certs}

# Generate self-signed certificates (or use CA-signed)
openssl req -newkey rsa:4096 -nodes -sha256 \
  -keyout /opt/registry/certs/registry.key \
  -x509 -days 365 \
  -out /opt/registry/certs/registry.crt \
  -subj "/C=US/ST=State/L=City/O=Organization/CN=registry.airgap.local"

# Start registry
docker run -d \
  --restart=always \
  --name registry \
  -v /opt/registry/data:/var/lib/registry \
  -v /opt/registry/certs:/certs \
  -e REGISTRY_HTTP_ADDR=0.0.0.0:443 \
  -e REGISTRY_HTTP_TLS_CERTIFICATE=/certs/registry.crt \
  -e REGISTRY_HTTP_TLS_KEY=/certs/registry.key \
  -p 443:443 \
  registry:2
```

### 2. Bundle Extraction and Registry Population

```bash
# Extract air-gap bundle
cd /opt/hoss-deployment
tar -xzf hoss-airgap-complete-$AIRGAP_VERSION-$BUILD_DATE.tar.gz

# Set up environment
export REGISTRY_URL="registry.airgap.local"
export REGISTRY_PORT="443"
export REGISTRY_USER="admin"
export REGISTRY_PASS="SecurePassword123"

# Authenticate with registry
docker login $REGISTRY_URL:$REGISTRY_PORT -u $REGISTRY_USER -p $REGISTRY_PASS

# Synchronize bundle to local registry
cnocfab enterprise air-gap sync \
  --bundle hoss-airgap-$AIRGAP_VERSION-$BUILD_DATE.tar \
  --target-registry $REGISTRY_URL:$REGISTRY_PORT \
  --username $REGISTRY_USER \
  --password $REGISTRY_PASS

# Verify image synchronization
curl -u $REGISTRY_USER:$REGISTRY_PASS \
  https://$REGISTRY_URL:$REGISTRY_PORT/v2/_catalog | jq '.'
```

### 3. DNS and Network Configuration

```bash
# Configure local DNS resolution
sudo tee -a /etc/hosts << EOF
192.168.100.10  registry.airgap.local
192.168.100.20  argocd.airgap.local
192.168.100.21  grafana.airgap.local
192.168.100.22  prometheus.airgap.local
EOF

# Update all cluster nodes with registry certificate
sudo mkdir -p /etc/docker/certs.d/$REGISTRY_URL:$REGISTRY_PORT
sudo cp /opt/registry/certs/registry.crt /etc/docker/certs.d/$REGISTRY_URL:$REGISTRY_PORT/ca.crt

# Configure containerd for K3s
sudo mkdir -p /etc/rancher/k3s
sudo tee /etc/rancher/k3s/registries.yaml << EOF
mirrors:
  docker.io:
    endpoint:
      - "https://$REGISTRY_URL:$REGISTRY_PORT"
  quay.io:
    endpoint:
      - "https://$REGISTRY_URL:$REGISTRY_PORT"
configs:
  "$REGISTRY_URL:$REGISTRY_PORT":
    auth:
      username: $REGISTRY_USER
      password: $REGISTRY_PASS
    tls:
      cert_file: /etc/docker/certs.d/$REGISTRY_URL:$REGISTRY_PORT/ca.crt
      insecure_skip_verify: false
EOF
```

## Phase 4: HOSS Cluster Deployment

### 1. Air-Gapped ISO Creation

```bash
# Update configuration for air-gapped registry
cnocfab config set registry.url $REGISTRY_URL:$REGISTRY_PORT
cnocfab config set registry.username $REGISTRY_USER
cnocfab config set registry.password $REGISTRY_PASS
cnocfab config set deployment.air_gapped true

# Build air-gapped HOSS ISO
cnocfab build iso \
  --config airgap-config.yaml \
  --air-gapped \
  --registry $REGISTRY_URL:$REGISTRY_PORT \
  --output hoss-airgap-$AIRGAP_VERSION.iso \
  --verbose

# Validate air-gapped ISO
cnocfab build validate --iso hoss-airgap-$AIRGAP_VERSION.iso --air-gapped
```

### 2. Cluster Bootstrap

#### Control Plane Deployment
```bash
# Boot first control node with air-gapped ISO
# During installation, configure:
# - Registry URL: registry.airgap.local:443
# - Registry credentials: admin/SecurePassword123
# - Network configuration for air-gapped environment
# - SSL certificate validation settings

# After boot, verify K3s is using air-gapped registry
sudo kubectl get pods --all-namespaces -o yaml | grep image:
# All images should reference registry.airgap.local
```

#### Worker Node Addition
```bash
# Boot additional nodes with air-gapped ISO
# Join to cluster using token from control plane
# Verify all nodes can pull images from local registry

# Check cluster status
kubectl get nodes -o wide
kubectl get pods --all-namespaces

# Verify registry connectivity from all nodes
kubectl run registry-test --image=$REGISTRY_URL:$REGISTRY_PORT/busybox:latest \
  --rm -it --restart=Never -- wget -O- http://registry.airgap.local
```

### 3. Component Configuration

#### ArgoCD Air-Gapped Setup
```yaml
# argocd-airgap-config.yaml
apiVersion: argoproj.io/v1alpha1
kind: ArgoCD
metadata:
  name: argocd
  namespace: argocd
spec:
  server:
    host: argocd.airgap.local
    ingress:
      enabled: true
      tls: true
  dex:
    config: |
      connectors:
      - type: ldap
        name: Corporate LDAP
        config:
          host: ldap.airgap.local:389
  repo:
    env:
    - name: HELM_PLUGINS
      value: /custom-tools/helm-plugins
    - name: HELM_SECRETS_CURL_PATH
      value: /custom-tools/curl
    initContainers:
    - name: download-tools
      image: registry.airgap.local:443/alpine/git:latest
      command: [sh, -c]
      args:
      - echo "Custom tools initialization for air-gapped environment"
```

#### Monitoring Stack Air-Gapped Configuration
```yaml
# prometheus-airgap-values.yaml
prometheus:
  prometheusSpec:
    image:
      registry: registry.airgap.local:443
      repository: prom/prometheus
      tag: v2.47.0
    storageSpec:
      volumeClaimTemplate:
        spec:
          storageClassName: longhorn
          accessModes: ["ReadWriteOnce"]
          resources:
            requests:
              storage: 50Gi

grafana:
  image:
    registry: registry.airgap.local:443
    repository: grafana/grafana
    tag: 10.2.0
  sidecar:
    image:
      registry: registry.airgap.local:443
      repository: kiwigrid/k8s-sidecar
      tag: 1.24.4
```

## Phase 5: Validation and Testing

### 1. Connectivity Testing

```bash
# Test registry connectivity
curl -k https://registry.airgap.local:443/v2/_catalog

# Test DNS resolution
nslookup argocd.airgap.local
nslookup grafana.airgap.local

# Test service mesh connectivity
kubectl exec -it deployment/argocd-server -n argocd -- \
  curl -k https://registry.airgap.local:443/v2/_catalog
```

### 2. Component Health Verification

```bash
# Comprehensive health check
cnocfab health --comprehensive --air-gapped

# Check all components are using air-gapped registry
kubectl get pods --all-namespaces -o jsonpath='{range .items[*]}{.metadata.namespace}{"\t"}{.metadata.name}{"\t"}{.spec.containers[*].image}{"\n"}{end}' | sort

# Verify no external dependencies
netstat -an | grep :443
netstat -an | grep :80
# Should only show connections to internal air-gapped registry
```

### 3. Security Validation

```bash
# Network policy testing
kubectl run network-test --image=registry.airgap.local:443/busybox --rm -it -- \
  wget -O- --timeout=5 google.com
# Should fail (no external connectivity)

# Certificate validation
openssl s_client -connect registry.airgap.local:443 -servername registry.airgap.local

# Authentication testing
cnocfab enterprise auth --provider ldap --test
```

## Phase 6: Ongoing Operations

### 1. Update Procedures

#### Bundle Updates
```bash
# Create incremental update bundle (in connected environment)
cnocfab enterprise air-gap prepare \
  --config updated-airgap-config.yaml \
  --base-bundle hoss-airgap-v1.0.0.tar \
  --output hoss-airgap-update-v1.1.0.tar \
  --incremental

# Transfer and apply updates (in air-gapped environment)
cnocfab enterprise air-gap sync \
  --bundle hoss-airgap-update-v1.1.0.tar \
  --target-registry $REGISTRY_URL:$REGISTRY_PORT \
  --incremental
```

#### Component Updates
```bash
# Rolling updates using air-gapped images
kubectl set image deployment/argocd-server \
  argocd-server=registry.airgap.local:443/argoproj/argocd:v2.10.0 \
  -n argocd

# Verify update
kubectl rollout status deployment/argocd-server -n argocd
```

### 2. Backup and Recovery

```bash
# Air-gapped backup procedures
cnocfab admin backup --type full \
  --air-gapped \
  --output airgap-backup-$(date +%Y%m%d).tar.gz

# Include registry data in backups
docker run --rm -v registry_data:/data -v $PWD:/backup \
  registry.airgap.local:443/busybox \
  tar czf /backup/registry-backup-$(date +%Y%m%d).tar.gz -C /data .
```

### 3. Monitoring and Alerting

```yaml
# Air-gapped specific alerts
groups:
- name: airgap-alerts
  rules:
  - alert: RegistryDown
    expr: up{job="registry"} == 0
    for: 1m
    labels:
      severity: critical
    annotations:
      summary: "Air-gapped registry is down"
      description: "Local container registry is not responding"

  - alert: ExternalConnectivity
    expr: probe_success{job="external-probe"} == 1
    for: 1m
    labels:
      severity: warning
    annotations:
      summary: "Unexpected external connectivity detected"
      description: "Air-gapped environment has external network access"
```

## Troubleshooting Air-Gapped Issues

### Registry Connection Issues

```bash
# Check registry connectivity
curl -k https://registry.airgap.local:443/v2/_catalog

# Verify certificates
openssl s_client -connect registry.airgap.local:443

# Check containerd configuration
sudo cat /etc/rancher/k3s/registries.yaml
sudo systemctl restart k3s
```

### Image Pull Issues

```bash
# Debug image pull failures
kubectl describe pod <failing-pod>

# Check node registry configuration
kubectl exec -it <node-name> -- crictl pull registry.airgap.local:443/test-image

# Verify image exists in registry
curl -k https://registry.airgap.local:443/v2/<repository>/tags/list
```

### DNS Resolution Problems

```bash
# Test DNS resolution
kubectl exec -it deployment/coredns -n kube-system -- \
  nslookup registry.airgap.local

# Update DNS configuration if needed
kubectl edit configmap coredns -n kube-system
```

## Security Considerations

### Network Security
- Implement strict network policies
- Monitor for unexpected external connections
- Regular security scans of air-gapped components
- Certificate rotation procedures

### Access Control
- Multi-factor authentication for registry access
- Role-based access control (RBAC) for all components
- Regular audit of user permissions
- Secure credential management

### Compliance
- Document air-gap procedures for compliance audits
- Regular validation of air-gap integrity
- Incident response procedures for security breaches
- Change management for air-gapped updates

---

**Related Documentation**:
- [HOSS Architecture](/docs/02-architecture/hoss-bootable-iso-architecture.md)
- [CNOCFAB CLI Reference](/docs/01-specifications/api-contracts/cnocfab-cli-specification.md)
- [Security Procedures](/docs/03-operations/runbooks/hoss-security-procedures.md)
- [Troubleshooting Guide](/docs/03-operations/runbooks/hoss-troubleshooting-runbook.md)