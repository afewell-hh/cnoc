# CNOC CLI Utility (cnocfab)

The cnocfab CLI utility is the core interface for CNOC (Cloud NetOps Command) configuration management and ISO generation, inspired by ONF's hhfab utility with enterprise-focused enhancements.

## Overview

cnocfab provides comprehensive tools for:

- **Configuration Management**: Multi-document YAML support with progressive validation
- **CNOC Component Selection**: Modular component selection with automated dependency resolution
- **Enterprise Integration**: Built-in support for enterprise authentication and compliance
- **ISO Generation**: Bootable ISO creation with universal platform compatibility
- **Air-Gapped Deployment**: Complete offline operation capability
- **Validation Framework**: Comprehensive validation with clear error messages

## Quick Start

### Installation

```bash
# Install from source
git clone https://github.com/hedgehog/cnoc
cd cnoc/cmd/cnocfab
go install .

# Or download binary from releases
curl -L https://github.com/hedgehog/cnoc/releases/latest/download/cnocfab-linux-amd64 -o cnocfab
chmod +x cnocfab
sudo mv cnocfab /usr/local/bin/
```

### Initialize Configuration

```bash
# Initialize with enterprise template
cnocfab init --template enterprise

# Initialize with interactive wizard
cnocfab init --interactive

# Initialize with specific components
cnocfab init --components argocd,prometheus,grafana
```

### Build ISO

```bash
# Build standard ISO
hossfab build iso

# Build for air-gapped deployment
hossfab build iso --air-gapped --registry registry.company.com

# Build with specific output
hossfab build iso --output enterprise-v1.0.iso --verbose
```

## Core Commands

### Configuration Management

```bash
# Validate configuration
hossfab validate --strict --enterprise

# Edit configuration interactively
hossfab config edit --interactive

# Export configuration to different formats
hossfab config export --format json
```

### Component Management

```bash
# List available components
hossfab components list --available

# Get component information
hossfab components info argocd

# Add component to configuration
hossfab components add prometheus --version v2.47.0

# Remove component
hossfab components remove netbox
```

### Build Operations

```bash
# Generate bootable ISO
hossfab build iso --mode iso --air-gapped

# Test generated ISO
hossfab build test --platform all --suite full --parallel

# Validate build readiness
hossfab build validate --strict --platform vmware
```

### Enterprise Features

```bash
# Configure authentication
hossfab enterprise auth --provider ldap --interactive

# Configure security hardening
hossfab enterprise security --standard soc2 --strict

# Configure compliance
hossfab enterprise compliance --framework hipaa --validate --report

# Prepare air-gapped deployment
hossfab enterprise air-gap prepare --registry registry.company.com
```

## Architecture

### Project Structure

```
hossfab/
├── cmd/                    # Command implementations
│   ├── root.go            # Root command and global flags
│   ├── config/            # Configuration management commands
│   ├── components/        # Component management commands
│   ├── build/             # Build operation commands
│   └── enterprise/        # Enterprise feature commands
├── pkg/                   # Public packages
│   ├── config/            # Configuration processing
│   ├── components/        # Component management
│   ├── validation/        # Validation framework
│   ├── build/             # Build operations
│   └── enterprise/        # Enterprise features
├── internal/              # Internal packages
│   ├── registry/          # Component registry
│   ├── schema/            # Schema validation
│   └── utils/             # Utility functions
└── test/                  # Test suites
    ├── unit/              # Unit tests
    ├── integration/       # Integration tests
    └── fixtures/          # Test fixtures
```

### Configuration Schema

HOSS uses multi-document YAML configuration following Kubernetes-style API versioning:

```yaml
---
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

---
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
    grafana:
      enabled: true
      version: "v10.2.0"

---
# Document 3: Enterprise Configuration
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSEnterpriseConfig
metadata:
  name: enterprise-integration
  namespace: hoss
spec:
  authentication:
    provider: "ldap"
    ldap:
      url: "ldap://ldap.company.com"
      base_dn: "dc=company,dc=com"
  security:
    compliance_standard: "soc2"
    network_policies: "strict"
    encryption:
      at_rest: true
      in_transit: true
```

## HEMC Components

### Available Components

- **ArgoCD**: GitOps engine for continuous deployment
- **Prometheus**: Monitoring backend with metrics collection
- **Grafana**: Visualization dashboard for monitoring
- **NetBox**: Network source of truth with HNP integration
- **cert-manager**: Certificate management and lifecycle
- **NGINX Ingress**: External access controller
- **Longhorn**: Distributed persistent storage

### Component Dependencies

```yaml
dependencies:
  argocd:
    required: ["cert-manager", "nginx-ingress"]
    optional: ["prometheus", "grafana"]
  prometheus:
    required: ["storage"]
    optional: ["grafana", "cert-manager"]
  grafana:
    required: ["storage"]
    optional: ["prometheus", "cert-manager", "nginx-ingress"]
  netbox:
    required: ["storage", "cert-manager"]
    optional: ["nginx-ingress", "prometheus"]
```

## Validation Framework

### Progressive Validation Pipeline

1. **Schema Validation**: YAML syntax, structure, and data types
2. **Business Rule Validation**: Component compatibility and dependencies
3. **Deployment Validation**: Platform compatibility and resource requirements
4. **Enterprise Validation**: Security, compliance, and enterprise integration

### Validation Commands

```bash
# Basic validation
hossfab validate

# Strict validation with enterprise rules
hossfab validate --strict --enterprise

# Platform-specific validation
hossfab validate --platform vmware --strict

# Component-specific validation
hossfab components validate --config production.yaml
```

## Development

### Prerequisites

- Go 1.21 or later
- Docker (for registry and testing)
- Just (for build automation)

### Development Setup

```bash
# Clone repository
git clone https://github.com/hedgehog/hoss
cd hoss/cmd/hossfab

# Initialize development environment
just init

# Build development version
just build-dev

# Run tests
just test

# Run integration tests
just test-integration

# Development workflow
just dev
```

### Testing

```bash
# Unit tests
go test ./...

# Integration tests
go test -tags=integration ./test/integration/...

# Coverage report
just test-coverage

# Benchmark tests
just benchmark
```

### Build System

The project uses Just for build automation:

```bash
# Common commands
just build          # Build hossfab CLI
just test           # Run tests
just build-iso      # Generate bootable ISO
just clean          # Clean build artifacts
just dev            # Development workflow

# See all commands
just --list
```

## Enterprise Features

### Authentication Providers

- **LDAP/Active Directory**: Full integration with group mapping
- **SAML 2.0**: Enterprise SSO with attribute mapping
- **OpenID Connect**: Modern authentication with scopes
- **Multi-Factor Authentication**: TOTP and WebAuthn support

### Security and Compliance

- **SOC 2 Type II**: Complete compliance automation
- **HIPAA**: Healthcare compliance validation
- **PCI DSS**: Payment card industry compliance
- **ISO 27001**: Information security management

### Air-Gapped Deployment

```bash
# Prepare air-gapped bundle
hossfab enterprise air-gap prepare --registry registry.company.com

# Synchronize with offline registry
hossfab enterprise air-gap sync --bundle hoss-airgap.tar --target-registry offline.local

# Validate air-gapped bundle
hossfab enterprise air-gap validate --bundle hoss-airgap.tar
```

## Configuration Templates

### Enterprise Template

Production-ready configuration with:
- High availability components
- Security hardening
- Compliance automation
- Enterprise authentication

### Minimal Template

Lightweight configuration for:
- Development environments
- Testing and validation
- Resource-constrained deployments

### Development Template

Full-featured configuration with:
- All components enabled
- Debug settings
- Development tools

## Troubleshooting

### Common Issues

1. **Validation Errors**: Check configuration syntax and component dependencies
2. **Build Failures**: Verify component availability and network connectivity
3. **ISO Boot Issues**: Check platform compatibility and hardware requirements
4. **Enterprise Integration**: Validate authentication provider configuration

### Debug Commands

```bash
# Enable debug logging
hossfab --debug validate

# Verbose output
hossfab --verbose build iso

# Dry run mode
hossfab --dry-run components add prometheus

# Validate specific configuration
hossfab validate --config custom.yaml --strict
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run the test suite
6. Submit a pull request

## License

Apache License 2.0 - see [LICENSE](LICENSE) for details.

## Support

For support and questions:
- Documentation: https://docs.hedgehog.cloud/hoss
- Issues: https://github.com/hedgehog/hoss/issues
- Community: https://hedgehog.cloud/community