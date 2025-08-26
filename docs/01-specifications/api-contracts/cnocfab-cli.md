# CNOCFAB CLI Specification

**Status**: Production API Contract  
**Component**: CNOC Management Interface  
**Version**: 1.0.0  
**Last Updated**: 2025-08-26  

## Overview

The `cnocfab` CLI is the primary management interface for CNOC (Cloud NetOps Command) configuration management and HOSS (Hedgehog Operating System Stack) ISO generation. It provides comprehensive tools for configuration management, component selection, validation, and enterprise integration.

## Command Structure

```
cnocfab [global-options] <command> [command-options] [arguments]
```

### Global Options

| Option | Short | Description | Default |
|--------|-------|-------------|---------|
| `--config` | `-c` | Configuration file path | `./hoss-config.yaml` |
| `--verbose` | `-v` | Verbose output | `false` |
| `--debug` | `-d` | Debug logging | `false` |
| `--dry-run` | | Simulate operations without changes | `false` |
| `--output` | `-o` | Output format (json, yaml, table) | `table` |
| `--log-file` | | Log file path | `/var/log/cnocfab.log` |

## Command Categories

### 1. Initialization Commands

#### `cnocfab init`
Initialize HOSS configuration with templates and interactive setup.

**Synopsis**
```bash
cnocfab init [options]
```

**Options**
| Option | Description | Values | Default |
|--------|-------------|--------|---------|
| `--template` | Configuration template | `minimal`, `enterprise`, `development` | `minimal` |
| `--interactive` | Interactive configuration wizard | - | `false` |
| `--components` | Comma-separated component list | See Components section | `argocd` |
| `--output-file` | Output configuration file | File path | `hoss-config.yaml` |

**Examples**
```bash
# Initialize with enterprise template
cnocfab init --template enterprise

# Interactive configuration wizard
cnocfab init --interactive

# Initialize with specific components
cnocfab init --components argocd,prometheus,grafana --output-file prod-config.yaml
```

**Output**
- Creates configuration file with specified template
- Displays component dependency information
- Shows next steps for configuration customization

### 2. Configuration Management

#### `cnocfab config`
Manage HOSS configuration files and settings.

**Subcommands**

##### `cnocfab config edit`
Edit configuration interactively or with external editor.

```bash
cnocfab config edit [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--interactive` | Use built-in interactive editor | `false` |
| `--editor` | External editor command | `$EDITOR` |
| `--section` | Edit specific configuration section | `all` |

##### `cnocfab config export`
Export configuration to different formats.

```bash
cnocfab config export [options]
```

**Options**
| Option | Description | Values | Default |
|--------|-------------|--------|---------|
| `--format` | Output format | `json`, `yaml`, `terraform` | `yaml` |
| `--output` | Output file path | File path | `stdout` |

##### `cnocfab config validate`
Validate configuration file syntax and rules.

```bash
cnocfab config validate [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--strict` | Enable strict validation | `false` |
| `--schema` | Validate against specific schema | `v1beta1` |

### 3. Component Management

#### `cnocfab components`
Manage HOSS components and dependencies.

**Subcommands**

##### `cnocfab components list`
List available and enabled components.

```bash
cnocfab components list [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--available` | Show all available components | `false` |
| `--enabled` | Show only enabled components | `false` |
| `--format` | Output format (table, json, yaml) | `table` |

##### `cnocfab components info`
Get detailed information about a component.

```bash
cnocfab components info <component-name>
```

**Arguments**
- `component-name`: Name of the component (required)

##### `cnocfab components add`
Add component to configuration.

```bash
cnocfab components add <component-name> [options]
```

**Arguments**
- `component-name`: Name of the component to add (required)

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--version` | Component version | `latest` |
| `--enable-ha` | Enable high availability mode | `false` |
| `--custom-config` | Custom configuration file | - |

##### `cnocfab components remove`
Remove component from configuration.

```bash
cnocfab components remove <component-name>
```

**Arguments**
- `component-name`: Name of the component to remove (required)

### 4. Validation Commands

#### `cnocfab validate`
Comprehensive configuration and system validation.

**Synopsis**
```bash
cnocfab validate [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--strict` | Enable strict validation rules | `false` |
| `--enterprise` | Enable enterprise validation rules | `false` |
| `--platform` | Validate for specific platform | `generic` |
| `--fix` | Automatically fix common issues | `false` |

**Validation Levels**
1. **Schema Validation**: YAML syntax, structure, and data types
2. **Business Rule Validation**: Component compatibility and dependencies  
3. **Deployment Validation**: Platform compatibility and resource requirements
4. **Enterprise Validation**: Security, compliance, and enterprise integration

### 5. Build Commands

#### `cnocfab build`
Build operations for ISO creation and testing.

**Subcommands**

##### `cnocfab build iso`
Generate bootable HOSS ISO image.

```bash
cnocfab build iso [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--output` | Output ISO file path | `hoss-$(version).iso` |
| `--air-gapped` | Build air-gapped ISO | `false` |
| `--registry` | Container registry URL | `docker.io` |
| `--compression` | Compression level (1-9) | `6` |
| `--extra-packages` | Additional packages to include | - |

##### `cnocfab build test`
Test generated ISO image.

```bash
cnocfab build test [options]
```

**Options**
| Option | Description | Values | Default |
|--------|-------------|--------|---------|
| `--platform` | Test platform | `qemu`, `vmware`, `all` | `qemu` |
| `--suite` | Test suite | `basic`, `full`, `smoke` | `basic` |
| `--parallel` | Run tests in parallel | - | `false` |

##### `cnocfab build validate`
Validate build readiness and ISO integrity.

```bash
cnocfab build validate [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--iso` | ISO file to validate | Latest built ISO |
| `--checksum` | Verify checksum | `false` |

### 6. Enterprise Commands

#### `cnocfab enterprise`
Enterprise features and integrations.

**Subcommands**

##### `cnocfab enterprise auth`
Configure enterprise authentication.

```bash
cnocfab enterprise auth [options]
```

**Options**
| Option | Description | Values | Default |
|--------|-------------|--------|---------|
| `--provider` | Authentication provider | `ldap`, `saml`, `oidc` | - |
| `--interactive` | Interactive configuration | - | `false` |
| `--test` | Test authentication setup | - | `false` |

##### `cnocfab enterprise security`
Configure security and hardening.

```bash
cnocfab enterprise security [options]
```

**Options**
| Option | Description | Values | Default |
|--------|-------------|--------|---------|
| `--standard` | Security standard | `soc2`, `hipaa`, `pci` | - |
| `--strict` | Enable strict mode | - | `false` |
| `--scan` | Security vulnerability scan | - | `false` |

##### `cnocfab enterprise compliance`
Configure compliance frameworks.

```bash
cnocfab enterprise compliance [options]
```

**Options**
| Option | Description | Values | Default |
|--------|-------------|--------|---------|
| `--framework` | Compliance framework | `soc2`, `hipaa`, `pci`, `iso27001` | - |
| `--validate` | Validate compliance | - | `false` |
| `--report` | Generate compliance report | - | `false` |

##### `cnocfab enterprise air-gap`
Manage air-gapped deployment bundles.

**Sub-subcommands**

###### `cnocfab enterprise air-gap prepare`
Prepare air-gapped deployment bundle.

```bash
cnocfab enterprise air-gap prepare [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--registry` | Source container registry | `docker.io` |
| `--output` | Output bundle file | `hoss-airgap.tar` |
| `--include-docs` | Include offline documentation | `true` |

###### `cnocfab enterprise air-gap sync`
Synchronize bundle with air-gapped registry.

```bash
cnocfab enterprise air-gap sync [options]
```

**Options**
| Option | Description | Required |
|--------|-------------|----------|
| `--bundle` | Air-gapped bundle file | Yes |
| `--target-registry` | Target registry URL | Yes |
| `--insecure` | Allow insecure registry | `false` |

### 7. Status and Health Commands

#### `cnocfab status`
Display system and component status.

```bash
cnocfab status [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--all` | Show all components | `false` |
| `--health` | Include health checks | `true` |
| `--metrics` | Include performance metrics | `false` |

#### `cnocfab health`
Comprehensive health checks.

```bash
cnocfab health [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--comprehensive` | Full system health check | `false` |
| `--component` | Check specific component | `all` |
| `--fix` | Attempt to fix issues | `false` |

### 8. Administrative Commands

#### `cnocfab admin`
Administrative operations and utilities.

**Subcommands**

##### `cnocfab admin generate-kubeconfig`
Generate kubeconfig for users.

```bash
cnocfab admin generate-kubeconfig [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--user` | Username for kubeconfig | - |
| `--output` | Output kubeconfig file | `kubeconfig` |
| `--namespace` | Default namespace | `default` |

##### `cnocfab admin backup`
Backup system configuration and data.

```bash
cnocfab admin backup [options]
```

**Options**
| Option | Description | Values | Default |
|--------|-------------|--------|---------|
| `--type` | Backup type | `config`, `etcd`, `volumes`, `full` | `config` |
| `--output` | Output backup file | - | Auto-generated |

##### `cnocfab admin restore`
Restore system from backup.

```bash
cnocfab admin restore [options]
```

**Options**
| Option | Description | Default |
|--------|-------------|---------|
| `--backup` | Backup file to restore | - |
| `--namespace` | Restore specific namespace | `all` |
| `--dry-run` | Simulate restore operation | `false` |

## Configuration Schema

### API Version and Kind Structure

```yaml
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSConfiguration
metadata:
  name: string
  namespace: string
  labels:
    key: value
  annotations:
    key: value
spec:
  mode: string           # production, development, edge
  version: string        # Configuration version
  deployment:
    type: string         # single-node, multi-node, edge
    ha_enabled: boolean  # High availability mode
  components:
    component_name:
      enabled: boolean
      version: string
      config: object     # Component-specific configuration
```

### Component Configuration Schema

#### ArgoCD
```yaml
components:
  argocd:
    enabled: boolean
    version: string
    ha_mode: boolean
    admin_password_secret: string
    repositories:
      - name: string
        url: string
        credentials_secret: string
    applications:
      - name: string
        repo: string
        path: string
        namespace: string
```

#### Prometheus
```yaml
components:
  prometheus:
    enabled: boolean
    version: string
    retention: string        # e.g., "30d"
    storage: string         # e.g., "50Gi"
    scrape_configs:
      - job_name: string
        targets: [string]
    alerting_rules:
      - group: string
        rules: [object]
```

#### Grafana
```yaml
components:
  grafana:
    enabled: boolean
    version: string
    admin_password: string
    datasources:
      - name: string
        type: string
        url: string
    dashboards:
      - name: string
        json: object
```

## Exit Codes

| Code | Description |
|------|-------------|
| 0 | Success |
| 1 | General error |
| 2 | Configuration error |
| 3 | Validation failure |
| 4 | Build failure |
| 5 | Network/connectivity error |
| 6 | Permission denied |
| 7 | Resource not found |
| 8 | Dependency error |
| 9 | Enterprise license error |
| 10 | Air-gap operation error |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `CNOCFAB_CONFIG` | Default configuration file | `./hoss-config.yaml` |
| `CNOCFAB_LOG_LEVEL` | Logging level | `info` |
| `CNOCFAB_CACHE_DIR` | Cache directory | `~/.cache/cnocfab` |
| `CNOCFAB_REGISTRY` | Default container registry | `docker.io` |
| `CNOCFAB_ENTERPRISE_LICENSE` | Enterprise license key | - |

## Error Handling

### Error Message Format
```
ERROR: [Component] Description
  Detail: Additional context
  Suggestion: Recommended action
  Reference: Documentation link
```

### Common Error Scenarios

#### Configuration Errors
```bash
# Missing required field
ERROR: [Config] Missing required field 'spec.components'
  Detail: Configuration file must specify at least one component
  Suggestion: Run 'cnocfab init' to generate a valid configuration
  Reference: docs/configuration-schema.md

# Invalid component version
ERROR: [Components] Invalid version 'v2.0.0' for component 'argocd'
  Detail: Available versions: v2.8.0, v2.9.0, v2.10.0
  Suggestion: Use 'cnocfab components info argocd' to see available versions
  Reference: docs/component-versions.md
```

#### Validation Errors
```bash
# Dependency conflict
ERROR: [Validation] Component dependency conflict
  Detail: Component 'grafana' requires 'prometheus' but it is disabled
  Suggestion: Enable prometheus or disable grafana
  Reference: docs/component-dependencies.md
```

## API Integration

### REST API Endpoints
The cnocfab CLI can optionally expose REST API endpoints for programmatic access.

#### Configuration Endpoints
```
GET    /api/v1/config                 # Get current configuration
PUT    /api/v1/config                 # Update configuration
POST   /api/v1/config/validate        # Validate configuration
GET    /api/v1/config/schema          # Get configuration schema
```

#### Component Endpoints
```
GET    /api/v1/components             # List available components
GET    /api/v1/components/{name}      # Get component details
POST   /api/v1/components/{name}/add  # Add component
DELETE /api/v1/components/{name}      # Remove component
```

#### Build Endpoints
```
POST   /api/v1/build/iso             # Build ISO image
GET    /api/v1/build/status          # Get build status
POST   /api/v1/build/validate        # Validate build
```

### Webhook Integration
Support for webhooks to integrate with CI/CD pipelines and external systems.

```yaml
webhooks:
  build_complete:
    url: https://ci.company.com/webhook/hoss-build
    method: POST
    headers:
      Authorization: "Bearer ${CI_TOKEN}"
  validation_failed:
    url: https://alerts.company.com/webhook/hoss-validation
    method: POST
```

## Extensions and Plugins

### Plugin System
The cnocfab CLI supports a plugin system for extending functionality.

#### Plugin Structure
```
plugins/
├── plugin.yaml          # Plugin metadata
├── commands/            # Command definitions
├── templates/           # Configuration templates
└── scripts/            # Execution scripts
```

#### Plugin Metadata
```yaml
# plugin.yaml
apiVersion: cnocfab.hedgehog.com/v1
kind: Plugin
metadata:
  name: custom-monitoring
  version: 1.0.0
  description: Custom monitoring stack integration
spec:
  commands:
    - name: monitoring
      description: Manage custom monitoring components
  dependencies:
    - prometheus
    - grafana
```

---

**Related Documentation**:
- [HOSS Architecture](/docs/02-architecture/hoss-bootable-iso-architecture.md)
- [Deployment Procedures](/docs/03-operations/hoss-deployment-procedures.md)
- [Configuration Examples](/docs/01-specifications/examples/hoss-configurations.md)
- [Component Reference](/docs/01-specifications/api-contracts/component-specifications.md)