# Configuration Schema Design
## HOSS Multi-Document YAML Schema and Validation Framework

**Document Type**: Configuration Schema Technical Specification  
**Version**: 1.0  
**Date**: December 2024  
**Author**: Senior System Architect  
**Target**: Implementation team and validation system developers

---

## Overview

This document defines the comprehensive configuration schema for HOSS (Hedgehog Operational Support System), following ONF-inspired multi-document YAML patterns with enterprise-focused validation and error handling. The schema enables flexible, validated configuration management with clear error reporting and progressive validation.

### Schema Design Principles

1. **Multi-Document YAML**: Logical separation of configuration concerns
2. **Progressive Validation**: Schema → Business Rules → Deployment validation
3. **Enterprise-First**: Built-in support for enterprise integration patterns
4. **Extensible Design**: Support for custom fields and validation rules
5. **Clear Error Reporting**: Comprehensive error messages with resolution guidance

---

## Schema Architecture

### API Versioning and Kind Structure

Following Kubernetes-style API versioning for forward compatibility:

```yaml
# API Version structure
apiVersion: hoss.hedgehog.com/v1beta1
kind: HOSSControlNode | HOSSConfiguration | HOSSEnterpriseConfig

# Version progression
v1alpha1 -> v1beta1 -> v1 -> v2
```

### Schema Registry Structure

```go
// Schema registry for version management
type SchemaRegistry struct {
    schemas map[string]map[string]*Schema
    loader  *SchemaLoader
}

type Schema struct {
    APIVersion  string                 `json:"apiVersion"`
    Kind        string                 `json:"kind"`
    Schema      *jsonschema.Schema     `json:"schema"`
    Metadata    SchemaMetadata         `json:"metadata"`
    Validation  ValidationRules        `json:"validation"`
}

type SchemaMetadata struct {
    Name        string            `json:"name"`
    Version     string            `json:"version"`
    Description string            `json:"description"`
    Tags        []string          `json:"tags"`
    Deprecated  bool              `json:"deprecated"`
    Migration   MigrationInfo     `json:"migration"`
}

type ValidationRules struct {
    Required        []string                    `json:"required"`
    Dependencies    map[string][]string         `json:"dependencies"`
    Conflicts       map[string][]string         `json:"conflicts"`
    CustomRules     []CustomValidationRule      `json:"custom_rules"`
    BusinessRules   []BusinessValidationRule    `json:"business_rules"`
}

// Schema loader implementation
func (sr *SchemaRegistry) LoadSchema(apiVersion, kind string) (*Schema, error) {
    versionSchemas, exists := sr.schemas[apiVersion]
    if !exists {
        return nil, fmt.Errorf("API version %s not supported", apiVersion)
    }
    
    schema, exists := versionSchemas[kind]
    if !exists {
        return nil, fmt.Errorf("kind %s not found in API version %s", kind, apiVersion)
    }
    
    return schema, nil
}
```

---

## Document 1: HOSS Control Node Schema

### Schema Definition

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "title": "HOSS Control Node Configuration",
  "description": "Configuration for HOSS control node bootstrap and system settings",
  "additionalProperties": false,
  "required": ["apiVersion", "kind", "metadata", "spec"],
  "properties": {
    "apiVersion": {
      "type": "string",
      "enum": ["hoss.hedgehog.com/v1beta1"],
      "description": "API version for HOSS configuration"
    },
    "kind": {
      "type": "string",
      "enum": ["HOSSControlNode"],
      "description": "Configuration kind"
    },
    "metadata": {
      "$ref": "#/definitions/metadata"
    },
    "spec": {
      "$ref": "#/definitions/controlNodeSpec"
    }
  },
  "definitions": {
    "metadata": {
      "type": "object",
      "required": ["name", "namespace"],
      "properties": {
        "name": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "minLength": 1,
          "maxLength": 63,
          "description": "Control node name"
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "minLength": 1,
          "maxLength": 63,
          "description": "Kubernetes namespace"
        },
        "labels": {
          "type": "object",
          "additionalProperties": {
            "type": "string"
          },
          "description": "Resource labels"
        }
      }
    },
    "controlNodeSpec": {
      "type": "object",
      "required": ["bootstrap", "networking"],
      "properties": {
        "bootstrap": {
          "$ref": "#/definitions/bootstrapConfig"
        },
        "networking": {
          "$ref": "#/definitions/networkingConfig"
        },
        "storage": {
          "$ref": "#/definitions/storageConfig"
        },
        "hardware": {
          "$ref": "#/definitions/hardwareConfig"
        },
        "security": {
          "$ref": "#/definitions/securityConfig"
        }
      }
    },
    "bootstrapConfig": {
      "type": "object",
      "required": ["disk"],
      "properties": {
        "disk": {
          "type": "string",
          "pattern": "^/dev/[a-zA-Z0-9]+$",
          "description": "Target installation disk device"
        },
        "hostname": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "minLength": 1,
          "maxLength": 63,
          "default": "hoss-controller",
          "description": "System hostname"
        },
        "timezone": {
          "type": "string",
          "default": "UTC",
          "description": "System timezone"
        },
        "keyboard": {
          "type": "string",
          "default": "us",
          "description": "Keyboard layout"
        },
        "locale": {
          "type": "string",
          "default": "en_US.UTF-8",
          "description": "System locale"
        }
      }
    },
    "networkingConfig": {
      "type": "object",
      "required": ["management"],
      "properties": {
        "management": {
          "$ref": "#/definitions/networkInterface"
        },
        "external": {
          "$ref": "#/definitions/networkInterface"
        }
      }
    },
    "networkInterface": {
      "type": "object",
      "required": ["interface"],
      "properties": {
        "interface": {
          "type": "string",
          "pattern": "^[a-zA-Z0-9]+$",
          "description": "Network interface name"
        },
        "ip": {
          "type": "string",
          "oneOf": [
            {
              "enum": ["dhcp"]
            },
            {
              "format": "ipv4"
            }
          ],
          "default": "dhcp",
          "description": "IP address or DHCP"
        },
        "netmask": {
          "type": "string",
          "format": "ipv4",
          "description": "Network mask (required for static IP)"
        },
        "gateway": {
          "type": "string",
          "format": "ipv4",
          "description": "Default gateway (required for static IP)"
        },
        "dns": {
          "type": "array",
          "items": {
            "type": "string",
            "format": "ipv4"
          },
          "minItems": 1,
          "maxItems": 3,
          "description": "DNS servers"
        },
        "vlan": {
          "type": "integer",
          "minimum": 1,
          "maximum": 4094,
          "description": "VLAN ID"
        }
      }
    },
    "storageConfig": {
      "type": "object",
      "properties": {
        "root_size": {
          "type": "string",
          "pattern": "^[0-9]+[KMGT]i?$",
          "default": "50Gi",
          "description": "Root filesystem size"
        },
        "persistent_volume_size": {
          "type": "string",
          "pattern": "^[0-9]+[KMGT]i?$",
          "default": "100Gi",
          "description": "Persistent volume size"
        },
        "storage_class": {
          "type": "string",
          "default": "local-path",
          "description": "Storage class"
        },
        "backup_retention": {
          "type": "string",
          "pattern": "^[0-9]+[dwmy]$",
          "default": "30d",
          "description": "Backup retention period"
        },
        "encryption": {
          "type": "boolean",
          "default": false,
          "description": "Enable disk encryption"
        }
      }
    },
    "hardwareConfig": {
      "type": "object",
      "properties": {
        "cpu_cores": {
          "type": "integer",
          "minimum": 2,
          "maximum": 128,
          "default": 4,
          "description": "Minimum CPU cores"
        },
        "memory": {
          "type": "string",
          "pattern": "^[0-9]+[KMGT]i?$",
          "default": "8Gi",
          "description": "Minimum memory"
        },
        "disk_type": {
          "type": "string",
          "enum": ["ssd", "nvme", "hdd"],
          "default": "ssd",
          "description": "Preferred disk type"
        }
      }
    },
    "securityConfig": {
      "type": "object",
      "properties": {
        "secure_boot": {
          "type": "boolean",
          "default": true,
          "description": "Enable secure boot"
        },
        "tpm_required": {
          "type": "boolean",
          "default": false,
          "description": "Require TPM"
        },
        "fips_mode": {
          "type": "boolean",
          "default": false,
          "description": "Enable FIPS mode"
        }
      }
    }
  }
}
```

### Validation Rules

```go
// Control node validation rules
type ControlNodeValidationRules struct {
    RequiredFields    []string                    `json:"required_fields"`
    NetworkValidation NetworkValidationRules      `json:"network_validation"`
    StorageValidation StorageValidationRules      `json:"storage_validation"`
    HardwareValidation HardwareValidationRules    `json:"hardware_validation"`
}

type NetworkValidationRules struct {
    ValidateStaticIP    bool     `json:"validate_static_ip"`
    RequiredDNS         bool     `json:"required_dns"`
    ValidVLANs          []int    `json:"valid_vlans"`
    InterfacePatterns   []string `json:"interface_patterns"`
}

type StorageValidationRules struct {
    MinimumRootSize     string   `json:"minimum_root_size"`
    MinimumPVSize       string   `json:"minimum_pv_size"`
    ValidDiskPaths      []string `json:"valid_disk_paths"`
    ValidStorageClasses []string `json:"valid_storage_classes"`
}

type HardwareValidationRules struct {
    MinimumCPUCores     int      `json:"minimum_cpu_cores"`
    MinimumMemory       string   `json:"minimum_memory"`
    ValidDiskTypes      []string `json:"valid_disk_types"`
}

// Validation implementation
func (cv *ControlNodeValidator) ValidateNetworking(config *ControlNodeConfig) error {
    // Validate management interface
    if config.Spec.Networking.Management.Interface == "" {
        return fmt.Errorf("management interface is required")
    }
    
    // Validate static IP configuration
    if config.Spec.Networking.Management.IP != "dhcp" {
        if config.Spec.Networking.Management.Netmask == "" {
            return fmt.Errorf("netmask is required for static IP configuration")
        }
        if config.Spec.Networking.Management.Gateway == "" {
            return fmt.Errorf("gateway is required for static IP configuration")
        }
    }
    
    // Validate VLAN configuration
    if config.Spec.Networking.Management.VLAN != 0 {
        if config.Spec.Networking.Management.VLAN < 1 || config.Spec.Networking.Management.VLAN > 4094 {
            return fmt.Errorf("invalid VLAN ID: must be between 1 and 4094")
        }
    }
    
    return nil
}

func (cv *ControlNodeValidator) ValidateStorage(config *ControlNodeConfig) error {
    // Validate disk path
    if !strings.HasPrefix(config.Spec.Bootstrap.Disk, "/dev/") {
        return fmt.Errorf("invalid disk path: must start with /dev/")
    }
    
    // Validate storage sizes
    if err := cv.validateStorageSize(config.Spec.Storage.RootSize, "50Gi"); err != nil {
        return fmt.Errorf("invalid root size: %w", err)
    }
    
    if err := cv.validateStorageSize(config.Spec.Storage.PersistentVolumeSize, "100Gi"); err != nil {
        return fmt.Errorf("invalid persistent volume size: %w", err)
    }
    
    return nil
}
```

---

## Document 2: HOSS Configuration Schema

### Schema Definition

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "title": "HOSS Configuration",
  "description": "Configuration for HOSS component selection and settings",
  "additionalProperties": false,
  "required": ["apiVersion", "kind", "metadata", "spec"],
  "properties": {
    "apiVersion": {
      "type": "string",
      "enum": ["hoss.hedgehog.com/v1beta1"]
    },
    "kind": {
      "type": "string",
      "enum": ["HOSSConfiguration"]
    },
    "metadata": {
      "$ref": "#/definitions/metadata"
    },
    "spec": {
      "$ref": "#/definitions/hossConfigSpec"
    }
  },
  "definitions": {
    "metadata": {
      "type": "object",
      "required": ["name", "namespace"],
      "properties": {
        "name": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "minLength": 1,
          "maxLength": 63
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "minLength": 1,
          "maxLength": 63
        },
        "labels": {
          "type": "object",
          "additionalProperties": {
            "type": "string"
          }
        }
      }
    },
    "hossConfigSpec": {
      "type": "object",
      "required": ["mode", "version", "components"],
      "properties": {
        "mode": {
          "type": "string",
          "enum": ["production", "development", "test"],
          "description": "Deployment mode"
        },
        "version": {
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+$",
          "description": "HOSS version"
        },
        "registry": {
          "type": "string",
          "format": "uri",
          "description": "Component registry URL"
        },
        "components": {
          "$ref": "#/definitions/componentsConfig"
        }
      }
    },
    "componentsConfig": {
      "type": "object",
      "properties": {
        "argocd": {
          "$ref": "#/definitions/argoCDConfig"
        },
        "prometheus": {
          "$ref": "#/definitions/prometheusConfig"
        },
        "grafana": {
          "$ref": "#/definitions/grafanaConfig"
        },
        "netbox": {
          "$ref": "#/definitions/netboxConfig"
        },
        "cert_manager": {
          "$ref": "#/definitions/certManagerConfig"
        },
        "nginx_ingress": {
          "$ref": "#/definitions/nginxIngressConfig"
        },
        "storage": {
          "$ref": "#/definitions/storageConfig"
        }
      }
    },
    "argoCDConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": true
        },
        "version": {
          "type": "string",
          "pattern": "^v[0-9]+\\.[0-9]+\\.[0-9]+$",
          "default": "v2.9.0"
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "default": "argocd"
        },
        "replicas": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 2
        },
        "resources": {
          "$ref": "#/definitions/resourceRequirements"
        },
        "configuration": {
          "$ref": "#/definitions/argoCDConfiguration"
        }
      }
    },
    "argoCDConfiguration": {
      "type": "object",
      "properties": {
        "admin_password": {
          "type": "string",
          "minLength": 8,
          "default": "generated"
        },
        "repositories": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/repositoryConfig"
          }
        },
        "projects": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/projectConfig"
          }
        },
        "sso_provider": {
          "type": "string",
          "enum": ["", "ldap", "saml", "oidc"],
          "default": ""
        },
        "rbac_policy": {
          "type": "string",
          "enum": ["default", "enterprise", "custom"],
          "default": "default"
        },
        "notifications": {
          "$ref": "#/definitions/notificationConfig"
        }
      }
    },
    "prometheusConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": true
        },
        "version": {
          "type": "string",
          "pattern": "^v[0-9]+\\.[0-9]+\\.[0-9]+$",
          "default": "v2.47.0"
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "default": "monitoring"
        },
        "replicas": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 2
        },
        "resources": {
          "$ref": "#/definitions/resourceRequirements"
        },
        "configuration": {
          "$ref": "#/definitions/prometheusConfiguration"
        }
      }
    },
    "prometheusConfiguration": {
      "type": "object",
      "properties": {
        "retention": {
          "type": "string",
          "pattern": "^[0-9]+[dwmy]$",
          "default": "30d"
        },
        "storage_size": {
          "type": "string",
          "pattern": "^[0-9]+[KMGT]i?$",
          "default": "50Gi"
        },
        "storage_class": {
          "type": "string",
          "default": "fast-ssd"
        },
        "scrape_interval": {
          "type": "string",
          "pattern": "^[0-9]+[smh]$",
          "default": "30s"
        },
        "evaluation_interval": {
          "type": "string",
          "pattern": "^[0-9]+[smh]$",
          "default": "30s"
        },
        "alerting_rules": {
          "type": "string",
          "enum": ["default", "hedgehog", "custom"],
          "default": "hedgehog"
        },
        "external_labels": {
          "type": "object",
          "additionalProperties": {
            "type": "string"
          }
        },
        "remote_write": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/remoteWriteConfig"
          }
        }
      }
    },
    "grafanaConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": true
        },
        "version": {
          "type": "string",
          "pattern": "^v[0-9]+\\.[0-9]+\\.[0-9]+$",
          "default": "v10.2.0"
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "default": "monitoring"
        },
        "replicas": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 2
        },
        "resources": {
          "$ref": "#/definitions/resourceRequirements"
        },
        "configuration": {
          "$ref": "#/definitions/grafanaConfiguration"
        }
      }
    },
    "grafanaConfiguration": {
      "type": "object",
      "properties": {
        "admin_password": {
          "type": "string",
          "minLength": 8,
          "default": "generated"
        },
        "database": {
          "$ref": "#/definitions/databaseConfig"
        },
        "dashboards": {
          "$ref": "#/definitions/dashboardConfig"
        },
        "plugins": {
          "type": "array",
          "items": {
            "type": "string"
          }
        },
        "auth": {
          "$ref": "#/definitions/authConfig"
        }
      }
    },
    "netboxConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "version": {
          "type": "string",
          "pattern": "^v[0-9]+\\.[0-9]+\\.[0-9]+$",
          "default": "v3.6.0"
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "default": "netbox"
        },
        "replicas": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 2
        },
        "resources": {
          "$ref": "#/definitions/resourceRequirements"
        },
        "configuration": {
          "$ref": "#/definitions/netboxConfiguration"
        }
      }
    },
    "netboxConfiguration": {
      "type": "object",
      "properties": {
        "admin_password": {
          "type": "string",
          "minLength": 8,
          "default": "generated"
        },
        "secret_key": {
          "type": "string",
          "minLength": 32,
          "default": "generated"
        },
        "allowed_hosts": {
          "type": "array",
          "items": {
            "type": "string"
          },
          "default": ["*"]
        },
        "debug": {
          "type": "boolean",
          "default": false
        },
        "database": {
          "$ref": "#/definitions/databaseConfig"
        },
        "redis": {
          "$ref": "#/definitions/redisConfig"
        },
        "plugins": {
          "type": "array",
          "items": {
            "type": "string"
          },
          "default": ["netbox-hedgehog-plugin"]
        },
        "plugin_config": {
          "type": "object",
          "additionalProperties": true
        }
      }
    },
    "certManagerConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": true
        },
        "version": {
          "type": "string",
          "pattern": "^v[0-9]+\\.[0-9]+\\.[0-9]+$",
          "default": "v1.13.0"
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "default": "cert-manager"
        },
        "replicas": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 2
        },
        "resources": {
          "$ref": "#/definitions/resourceRequirements"
        },
        "configuration": {
          "$ref": "#/definitions/certManagerConfiguration"
        }
      }
    },
    "certManagerConfiguration": {
      "type": "object",
      "properties": {
        "cluster_issuer": {
          "type": "string",
          "enum": ["letsencrypt", "enterprise-ca", "selfsigned"],
          "default": "letsencrypt"
        },
        "enterprise_ca": {
          "type": "boolean",
          "default": false
        },
        "dns_provider": {
          "type": "string",
          "enum": ["", "cloudflare", "route53", "azure", "gcp"],
          "default": ""
        },
        "issuers": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/issuerConfig"
          }
        }
      }
    },
    "nginxIngressConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": true
        },
        "version": {
          "type": "string",
          "pattern": "^v[0-9]+\\.[0-9]+\\.[0-9]+$",
          "default": "v1.9.0"
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "default": "nginx-ingress"
        },
        "replicas": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 2
        },
        "resources": {
          "$ref": "#/definitions/resourceRequirements"
        },
        "configuration": {
          "$ref": "#/definitions/nginxIngressConfiguration"
        }
      }
    },
    "nginxIngressConfiguration": {
      "type": "object",
      "properties": {
        "service_type": {
          "type": "string",
          "enum": ["LoadBalancer", "NodePort", "ClusterIP"],
          "default": "LoadBalancer"
        },
        "ssl_protocols": {
          "type": "string",
          "default": "TLSv1.2 TLSv1.3"
        },
        "ssl_ciphers": {
          "type": "string",
          "default": "ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256"
        },
        "force_ssl_redirect": {
          "type": "boolean",
          "default": true
        },
        "use_http2": {
          "type": "boolean",
          "default": true
        },
        "client_max_body_size": {
          "type": "string",
          "pattern": "^[0-9]+[kmg]?$",
          "default": "100m"
        },
        "rate_limiting": {
          "$ref": "#/definitions/rateLimitingConfig"
        }
      }
    },
    "storageConfig": {
      "type": "object",
      "properties": {
        "provider": {
          "type": "string",
          "enum": ["longhorn", "ceph", "local-path"],
          "default": "longhorn"
        },
        "version": {
          "type": "string",
          "pattern": "^v[0-9]+\\.[0-9]+\\.[0-9]+$",
          "default": "v1.5.0"
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "default": "longhorn-system"
        },
        "resources": {
          "$ref": "#/definitions/resourceRequirements"
        },
        "configuration": {
          "$ref": "#/definitions/storageConfiguration"
        }
      }
    },
    "storageConfiguration": {
      "type": "object",
      "properties": {
        "replica_count": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 2
        },
        "backup_target": {
          "type": "string",
          "format": "uri"
        },
        "backup_retention": {
          "type": "string",
          "pattern": "^[0-9]+[dwmy]$",
          "default": "30d"
        },
        "storage_classes": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/storageClassConfig"
          }
        },
        "backup_schedules": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/backupScheduleConfig"
          }
        }
      }
    },
    "resourceRequirements": {
      "type": "object",
      "properties": {
        "requests": {
          "$ref": "#/definitions/resourceSpec"
        },
        "limits": {
          "$ref": "#/definitions/resourceSpec"
        }
      }
    },
    "resourceSpec": {
      "type": "object",
      "properties": {
        "cpu": {
          "type": "string",
          "pattern": "^[0-9]+m?$"
        },
        "memory": {
          "type": "string",
          "pattern": "^[0-9]+[KMGT]i?$"
        }
      }
    },
    "repositoryConfig": {
      "type": "object",
      "required": ["name", "url"],
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "url": {
          "type": "string",
          "format": "uri"
        },
        "type": {
          "type": "string",
          "enum": ["git", "helm", "oci"],
          "default": "git"
        },
        "project": {
          "type": "string",
          "default": "default"
        },
        "credentials": {
          "type": "string"
        }
      }
    },
    "projectConfig": {
      "type": "object",
      "required": ["name"],
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "description": {
          "type": "string"
        },
        "source_repos": {
          "type": "array",
          "items": {
            "type": "string",
            "format": "uri"
          }
        },
        "destinations": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/destinationConfig"
          }
        }
      }
    },
    "destinationConfig": {
      "type": "object",
      "required": ["namespace", "server"],
      "properties": {
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$"
        },
        "server": {
          "type": "string",
          "format": "uri"
        }
      }
    },
    "notificationConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": true
        },
        "slack_webhook": {
          "type": "string",
          "format": "uri"
        },
        "email_smtp": {
          "type": "string"
        }
      }
    },
    "remoteWriteConfig": {
      "type": "object",
      "required": ["url", "name"],
      "properties": {
        "url": {
          "type": "string",
          "format": "uri"
        },
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "remote_timeout": {
          "type": "string",
          "pattern": "^[0-9]+[smh]$",
          "default": "30s"
        },
        "headers": {
          "type": "object",
          "additionalProperties": {
            "type": "string"
          }
        }
      }
    },
    "databaseConfig": {
      "type": "object",
      "properties": {
        "type": {
          "type": "string",
          "enum": ["postgresql", "mysql", "sqlite"],
          "default": "postgresql"
        },
        "host": {
          "type": "string"
        },
        "port": {
          "type": "integer",
          "minimum": 1,
          "maximum": 65535
        },
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "user": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "password": {
          "type": "string",
          "minLength": 8
        },
        "size": {
          "type": "string",
          "pattern": "^[0-9]+[KMGT]i?$",
          "default": "10Gi"
        },
        "replicas": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 1
        },
        "backup_enabled": {
          "type": "boolean",
          "default": true
        }
      }
    },
    "redisConfig": {
      "type": "object",
      "properties": {
        "host": {
          "type": "string"
        },
        "port": {
          "type": "integer",
          "minimum": 1,
          "maximum": 65535,
          "default": 6379
        },
        "password": {
          "type": "string",
          "minLength": 8
        },
        "database": {
          "type": "integer",
          "minimum": 0,
          "maximum": 15,
          "default": 0
        },
        "size": {
          "type": "string",
          "pattern": "^[0-9]+[KMGT]i?$",
          "default": "2Gi"
        },
        "replicas": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 1
        },
        "sentinel": {
          "type": "boolean",
          "default": false
        }
      }
    },
    "dashboardConfig": {
      "type": "object",
      "properties": {
        "hedgehog_fabric": {
          "type": "boolean",
          "default": true
        },
        "system_monitoring": {
          "type": "boolean",
          "default": true
        },
        "network_topology": {
          "type": "boolean",
          "default": true
        },
        "custom_dashboards": {
          "type": "array",
          "items": {
            "type": "string"
          }
        }
      }
    },
    "authConfig": {
      "type": "object",
      "properties": {
        "ldap_enabled": {
          "type": "boolean",
          "default": false
        },
        "oauth_enabled": {
          "type": "boolean",
          "default": false
        },
        "saml_enabled": {
          "type": "boolean",
          "default": false
        }
      }
    },
    "issuerConfig": {
      "type": "object",
      "required": ["name", "type"],
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "type": {
          "type": "string",
          "enum": ["acme", "ca", "selfsigned"]
        },
        "server": {
          "type": "string",
          "format": "uri"
        },
        "email": {
          "type": "string",
          "format": "email"
        },
        "dns_provider": {
          "type": "string",
          "enum": ["", "cloudflare", "route53", "azure", "gcp"]
        },
        "secret_name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        }
      }
    },
    "rateLimitingConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": true
        },
        "requests_per_minute": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10000,
          "default": 100
        },
        "burst": {
          "type": "integer",
          "minimum": 1,
          "maximum": 1000,
          "default": 200
        }
      }
    },
    "storageClassConfig": {
      "type": "object",
      "required": ["name"],
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "replica_count": {
          "type": "integer",
          "minimum": 1,
          "maximum": 10,
          "default": 2
        },
        "parameters": {
          "type": "object",
          "additionalProperties": {
            "type": "string"
          }
        }
      }
    },
    "backupScheduleConfig": {
      "type": "object",
      "required": ["name", "cron", "retain"],
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "cron": {
          "type": "string",
          "pattern": "^[0-9*,/-]+\\s+[0-9*,/-]+\\s+[0-9*,/-]+\\s+[0-9*,/-]+\\s+[0-9*,/-]+$"
        },
        "retain": {
          "type": "integer",
          "minimum": 1,
          "maximum": 365
        },
        "labels": {
          "type": "object",
          "additionalProperties": {
            "type": "string"
          }
        }
      }
    }
  }
}
```

### Component Dependency Validation

```go
// Component dependency validation
type ComponentDependencyValidator struct {
    dependencies map[string]ComponentDependency
}

type ComponentDependency struct {
    Name         string   `json:"name"`
    Required     []string `json:"required"`
    Optional     []string `json:"optional"`
    Conflicts    []string `json:"conflicts"`
    MinVersion   string   `json:"min_version"`
    MaxVersion   string   `json:"max_version"`
}

// Component dependency matrix
var ComponentDependencies = map[string]ComponentDependency{
    "argocd": {
        Name:       "argocd",
        Required:   []string{"cert_manager", "nginx_ingress"},
        Optional:   []string{"prometheus", "grafana"},
        Conflicts:  []string{},
        MinVersion: "v2.8.0",
        MaxVersion: "v2.10.0",
    },
    "prometheus": {
        Name:       "prometheus",
        Required:   []string{"storage"},
        Optional:   []string{"grafana", "cert_manager"},
        Conflicts:  []string{},
        MinVersion: "v2.45.0",
        MaxVersion: "v2.50.0",
    },
    "grafana": {
        Name:       "grafana",
        Required:   []string{"storage"},
        Optional:   []string{"prometheus", "cert_manager", "nginx_ingress"},
        Conflicts:  []string{},
        MinVersion: "v10.0.0",
        MaxVersion: "v11.0.0",
    },
    "netbox": {
        Name:       "netbox",
        Required:   []string{"storage", "cert_manager"},
        Optional:   []string{"nginx_ingress", "prometheus"},
        Conflicts:  []string{},
        MinVersion: "v3.5.0",
        MaxVersion: "v3.7.0",
    },
    "cert_manager": {
        Name:       "cert_manager",
        Required:   []string{},
        Optional:   []string{"nginx_ingress"},
        Conflicts:  []string{},
        MinVersion: "v1.12.0",
        MaxVersion: "v1.15.0",
    },
    "nginx_ingress": {
        Name:       "nginx_ingress",
        Required:   []string{},
        Optional:   []string{"cert_manager"},
        Conflicts:  []string{},
        MinVersion: "v1.8.0",
        MaxVersion: "v1.10.0",
    },
    "storage": {
        Name:       "storage",
        Required:   []string{},
        Optional:   []string{},
        Conflicts:  []string{},
        MinVersion: "v1.4.0",
        MaxVersion: "v1.6.0",
    },
}

func (cdv *ComponentDependencyValidator) ValidateDependencies(config *HOSSConfiguration) error {
    enabledComponents := cdv.getEnabledComponents(config)
    
    for _, component := range enabledComponents {
        dependency, exists := ComponentDependencies[component.Name]
        if !exists {
            return fmt.Errorf("unknown component: %s", component.Name)
        }
        
        // Check required dependencies
        for _, required := range dependency.Required {
            if !cdv.isComponentEnabled(enabledComponents, required) {
                return fmt.Errorf("component %s requires %s to be enabled", 
                    component.Name, required)
            }
        }
        
        // Check conflicts
        for _, conflict := range dependency.Conflicts {
            if cdv.isComponentEnabled(enabledComponents, conflict) {
                return fmt.Errorf("component %s conflicts with %s", 
                    component.Name, conflict)
            }
        }
        
        // Check version compatibility
        if err := cdv.validateVersion(component.Version, dependency.MinVersion, dependency.MaxVersion); err != nil {
            return fmt.Errorf("component %s version validation failed: %w", 
                component.Name, err)
        }
    }
    
    return nil
}
```

---

## Document 3: Enterprise Integration Schema

### Schema Definition

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "title": "HOSS Enterprise Configuration",
  "description": "Enterprise integration configuration for HOSS",
  "additionalProperties": false,
  "required": ["apiVersion", "kind", "metadata", "spec"],
  "properties": {
    "apiVersion": {
      "type": "string",
      "enum": ["hoss.hedgehog.com/v1beta1"]
    },
    "kind": {
      "type": "string",
      "enum": ["HOSSEnterpriseConfig"]
    },
    "metadata": {
      "$ref": "#/definitions/metadata"
    },
    "spec": {
      "$ref": "#/definitions/enterpriseConfigSpec"
    }
  },
  "definitions": {
    "metadata": {
      "type": "object",
      "required": ["name", "namespace"],
      "properties": {
        "name": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "minLength": 1,
          "maxLength": 63
        },
        "namespace": {
          "type": "string",
          "pattern": "^[a-z0-9]([a-z0-9-]*[a-z0-9])?$",
          "minLength": 1,
          "maxLength": 63
        },
        "labels": {
          "type": "object",
          "additionalProperties": {
            "type": "string"
          }
        }
      }
    },
    "enterpriseConfigSpec": {
      "type": "object",
      "properties": {
        "authentication": {
          "$ref": "#/definitions/authenticationConfig"
        },
        "networking": {
          "$ref": "#/definitions/networkingConfig"
        },
        "security": {
          "$ref": "#/definitions/securityConfig"
        },
        "monitoring": {
          "$ref": "#/definitions/monitoringConfig"
        }
      }
    },
    "authenticationConfig": {
      "type": "object",
      "properties": {
        "provider": {
          "type": "string",
          "enum": ["ldap", "saml", "oidc", "local"],
          "default": "local"
        },
        "ldap": {
          "$ref": "#/definitions/ldapConfig"
        },
        "saml": {
          "$ref": "#/definitions/samlConfig"
        },
        "oidc": {
          "$ref": "#/definitions/oidcConfig"
        },
        "mfa": {
          "$ref": "#/definitions/mfaConfig"
        }
      }
    },
    "ldapConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "servers": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/ldapServer"
          },
          "minItems": 1
        },
        "bind_dn": {
          "type": "string",
          "minLength": 1
        },
        "bind_password": {
          "type": "string",
          "minLength": 1
        },
        "search_base": {
          "type": "string",
          "minLength": 1
        },
        "search_filter": {
          "type": "string",
          "default": "(&(objectClass=person)(uid={username}))"
        },
        "attributes": {
          "$ref": "#/definitions/ldapAttributes"
        },
        "group_mappings": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/groupMapping"
          }
        }
      }
    },
    "ldapServer": {
      "type": "object",
      "required": ["host"],
      "properties": {
        "host": {
          "type": "string",
          "minLength": 1
        },
        "port": {
          "type": "integer",
          "minimum": 1,
          "maximum": 65535,
          "default": 389
        },
        "use_tls": {
          "type": "boolean",
          "default": false
        },
        "tls_config": {
          "$ref": "#/definitions/tlsConfig"
        }
      }
    },
    "ldapAttributes": {
      "type": "object",
      "properties": {
        "username": {
          "type": "string",
          "default": "uid"
        },
        "email": {
          "type": "string",
          "default": "mail"
        },
        "display_name": {
          "type": "string",
          "default": "displayName"
        },
        "groups": {
          "type": "string",
          "default": "memberOf"
        }
      }
    },
    "groupMapping": {
      "type": "object",
      "required": ["ldap_group", "kubernetes_group"],
      "properties": {
        "ldap_group": {
          "type": "string",
          "minLength": 1
        },
        "kubernetes_group": {
          "type": "string",
          "minLength": 1
        }
      }
    },
    "samlConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "idp": {
          "$ref": "#/definitions/samlIdpConfig"
        },
        "sp": {
          "$ref": "#/definitions/samlSpConfig"
        },
        "attribute_mappings": {
          "$ref": "#/definitions/samlAttributeMappings"
        }
      }
    },
    "samlIdpConfig": {
      "type": "object",
      "required": ["entity_id", "sso_url"],
      "properties": {
        "entity_id": {
          "type": "string",
          "format": "uri"
        },
        "sso_url": {
          "type": "string",
          "format": "uri"
        },
        "slo_url": {
          "type": "string",
          "format": "uri"
        },
        "certificate": {
          "type": "string",
          "minLength": 1
        }
      }
    },
    "samlSpConfig": {
      "type": "object",
      "required": ["entity_id", "acs_url"],
      "properties": {
        "entity_id": {
          "type": "string",
          "format": "uri"
        },
        "acs_url": {
          "type": "string",
          "format": "uri"
        },
        "sls_url": {
          "type": "string",
          "format": "uri"
        },
        "certificate": {
          "type": "string",
          "default": "generated"
        },
        "private_key": {
          "type": "string",
          "default": "generated"
        }
      }
    },
    "samlAttributeMappings": {
      "type": "object",
      "properties": {
        "username": {
          "type": "string",
          "default": "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name"
        },
        "email": {
          "type": "string",
          "default": "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"
        },
        "groups": {
          "type": "string",
          "default": "http://schemas.microsoft.com/ws/2008/06/identity/claims/groups"
        }
      }
    },
    "oidcConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "issuer_url": {
          "type": "string",
          "format": "uri"
        },
        "client_id": {
          "type": "string",
          "minLength": 1
        },
        "client_secret": {
          "type": "string",
          "minLength": 1
        },
        "scopes": {
          "type": "array",
          "items": {
            "type": "string"
          },
          "default": ["openid", "profile", "email"]
        },
        "claims_mapping": {
          "$ref": "#/definitions/oidcClaimsMapping"
        }
      }
    },
    "oidcClaimsMapping": {
      "type": "object",
      "properties": {
        "username": {
          "type": "string",
          "default": "preferred_username"
        },
        "email": {
          "type": "string",
          "default": "email"
        },
        "groups": {
          "type": "string",
          "default": "groups"
        }
      }
    },
    "mfaConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "providers": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/mfaProvider"
          }
        }
      }
    },
    "mfaProvider": {
      "type": "object",
      "required": ["type"],
      "properties": {
        "type": {
          "type": "string",
          "enum": ["totp", "webauthn", "sms"]
        },
        "issuer": {
          "type": "string",
          "default": "HOSS Controller"
        },
        "rp_id": {
          "type": "string"
        }
      }
    },
    "networkingConfig": {
      "type": "object",
      "properties": {
        "proxy": {
          "$ref": "#/definitions/proxyConfig"
        },
        "dns": {
          "$ref": "#/definitions/dnsConfig"
        },
        "ntp": {
          "$ref": "#/definitions/ntpConfig"
        },
        "firewall": {
          "$ref": "#/definitions/firewallConfig"
        }
      }
    },
    "proxyConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "http_proxy": {
          "type": "string",
          "format": "uri"
        },
        "https_proxy": {
          "type": "string",
          "format": "uri"
        },
        "no_proxy": {
          "type": "string"
        }
      }
    },
    "dnsConfig": {
      "type": "object",
      "properties": {
        "servers": {
          "type": "array",
          "items": {
            "type": "string",
            "format": "ipv4"
          }
        },
        "search_domains": {
          "type": "array",
          "items": {
            "type": "string"
          }
        }
      }
    },
    "ntpConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": true
        },
        "servers": {
          "type": "array",
          "items": {
            "type": "string"
          },
          "default": ["pool.ntp.org"]
        },
        "timezone": {
          "type": "string",
          "default": "UTC"
        }
      }
    },
    "firewallConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "default_policy": {
          "type": "string",
          "enum": ["accept", "drop", "reject"],
          "default": "drop"
        },
        "rules": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/firewallRule"
          }
        }
      }
    },
    "firewallRule": {
      "type": "object",
      "required": ["name", "port", "protocol", "action"],
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "port": {
          "type": "integer",
          "minimum": 1,
          "maximum": 65535
        },
        "protocol": {
          "type": "string",
          "enum": ["tcp", "udp", "icmp"]
        },
        "source": {
          "type": "string"
        },
        "destination": {
          "type": "string"
        },
        "action": {
          "type": "string",
          "enum": ["accept", "drop", "reject"]
        }
      }
    },
    "securityConfig": {
      "type": "object",
      "properties": {
        "compliance_standard": {
          "type": "string",
          "enum": ["none", "soc2", "hipaa", "pci", "iso27001"],
          "default": "none"
        },
        "network_policies": {
          "$ref": "#/definitions/networkPoliciesConfig"
        },
        "pod_security": {
          "$ref": "#/definitions/podSecurityConfig"
        },
        "encryption": {
          "$ref": "#/definitions/encryptionConfig"
        },
        "audit": {
          "$ref": "#/definitions/auditConfig"
        }
      }
    },
    "networkPoliciesConfig": {
      "type": "object",
      "properties": {
        "mode": {
          "type": "string",
          "enum": ["strict", "moderate", "permissive"],
          "default": "moderate"
        },
        "default_deny": {
          "type": "boolean",
          "default": true
        },
        "allowed_egress": {
          "type": "array",
          "items": {
            "type": "string"
          }
        },
        "denied_ingress": {
          "type": "array",
          "items": {
            "type": "string"
          }
        }
      }
    },
    "podSecurityConfig": {
      "type": "object",
      "properties": {
        "standard": {
          "type": "string",
          "enum": ["privileged", "baseline", "restricted"],
          "default": "baseline"
        },
        "run_as_non_root": {
          "type": "boolean",
          "default": true
        },
        "read_only_root_fs": {
          "type": "boolean",
          "default": false
        },
        "allow_privileged": {
          "type": "boolean",
          "default": false
        },
        "require_seccomp": {
          "type": "boolean",
          "default": true
        }
      }
    },
    "encryptionConfig": {
      "type": "object",
      "properties": {
        "at_rest": {
          "type": "boolean",
          "default": true
        },
        "in_transit": {
          "type": "boolean",
          "default": true
        },
        "key_management": {
          "type": "string",
          "enum": ["kubernetes", "vault", "external"],
          "default": "kubernetes"
        },
        "cipher_suites": {
          "type": "array",
          "items": {
            "type": "string"
          }
        }
      }
    },
    "auditConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "log_level": {
          "type": "string",
          "enum": ["None", "Metadata", "Request", "RequestResponse"],
          "default": "Request"
        },
        "retention": {
          "type": "string",
          "pattern": "^[0-9]+[dwmy]$",
          "default": "90d"
        },
        "backends": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/auditBackend"
          }
        }
      }
    },
    "auditBackend": {
      "type": "object",
      "required": ["type"],
      "properties": {
        "type": {
          "type": "string",
          "enum": ["log", "webhook", "syslog"]
        },
        "path": {
          "type": "string"
        },
        "url": {
          "type": "string",
          "format": "uri"
        }
      }
    },
    "monitoringConfig": {
      "type": "object",
      "properties": {
        "external_prometheus": {
          "type": "string",
          "format": "uri"
        },
        "external_loki": {
          "type": "string",
          "format": "uri"
        },
        "external_grafana": {
          "type": "string",
          "format": "uri"
        },
        "metrics": {
          "$ref": "#/definitions/metricsConfig"
        },
        "alerting": {
          "$ref": "#/definitions/alertingConfig"
        },
        "health_checks": {
          "$ref": "#/definitions/healthChecksConfig"
        }
      }
    },
    "metricsConfig": {
      "type": "object",
      "properties": {
        "retention": {
          "type": "string",
          "pattern": "^[0-9]+[dwmy]$",
          "default": "90d"
        },
        "scrape_interval": {
          "type": "string",
          "pattern": "^[0-9]+[smh]$",
          "default": "30s"
        },
        "evaluation_interval": {
          "type": "string",
          "pattern": "^[0-9]+[smh]$",
          "default": "30s"
        }
      }
    },
    "alertingConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "webhook_url": {
          "type": "string",
          "format": "uri"
        },
        "email_smtp": {
          "type": "string"
        },
        "slack_webhook": {
          "type": "string",
          "format": "uri"
        },
        "alert_rules": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/alertRule"
          }
        }
      }
    },
    "alertRule": {
      "type": "object",
      "required": ["name", "expr", "for", "severity"],
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "expr": {
          "type": "string",
          "minLength": 1
        },
        "for": {
          "type": "string",
          "pattern": "^[0-9]+[smh]$"
        },
        "severity": {
          "type": "string",
          "enum": ["info", "warning", "critical"]
        }
      }
    },
    "healthChecksConfig": {
      "type": "object",
      "properties": {
        "enabled": {
          "type": "boolean",
          "default": false
        },
        "interval": {
          "type": "string",
          "pattern": "^[0-9]+[smh]$",
          "default": "30s"
        },
        "timeout": {
          "type": "string",
          "pattern": "^[0-9]+[smh]$",
          "default": "10s"
        },
        "endpoints": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/healthCheckEndpoint"
          }
        }
      }
    },
    "healthCheckEndpoint": {
      "type": "object",
      "required": ["name", "url", "expected_status"],
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1,
          "maxLength": 63
        },
        "url": {
          "type": "string",
          "format": "uri"
        },
        "expected_status": {
          "type": "integer",
          "minimum": 100,
          "maximum": 599
        }
      }
    },
    "tlsConfig": {
      "type": "object",
      "properties": {
        "ca_cert_path": {
          "type": "string"
        },
        "verify_peer": {
          "type": "boolean",
          "default": true
        }
      }
    }
  }
}
```

### Enterprise Configuration Validation

```go
// Enterprise configuration validation
type EnterpriseConfigValidator struct {
    ldapValidator    *LDAPValidator
    samlValidator    *SAMLValidator
    oidcValidator    *OIDCValidator
    securityValidator *SecurityValidator
}

func (ecv *EnterpriseConfigValidator) ValidateAuthentication(config *HOSSEnterpriseConfig) error {
    auth := config.Spec.Authentication
    
    switch auth.Provider {
    case "ldap":
        if !auth.LDAP.Enabled {
            return fmt.Errorf("LDAP provider selected but LDAP is not enabled")
        }
        return ecv.ldapValidator.Validate(auth.LDAP)
        
    case "saml":
        if !auth.SAML.Enabled {
            return fmt.Errorf("SAML provider selected but SAML is not enabled")
        }
        return ecv.samlValidator.Validate(auth.SAML)
        
    case "oidc":
        if !auth.OIDC.Enabled {
            return fmt.Errorf("OIDC provider selected but OIDC is not enabled")
        }
        return ecv.oidcValidator.Validate(auth.OIDC)
        
    case "local":
        // No additional validation needed for local authentication
        return nil
        
    default:
        return fmt.Errorf("unsupported authentication provider: %s", auth.Provider)
    }
}

func (ecv *EnterpriseConfigValidator) ValidateCompliance(config *HOSSEnterpriseConfig) error {
    standard := config.Spec.Security.ComplianceStandard
    
    switch standard {
    case "soc2":
        return ecv.validateSOC2Compliance(config)
    case "hipaa":
        return ecv.validateHIPAACompliance(config)
    case "pci":
        return ecv.validatePCICompliance(config)
    case "iso27001":
        return ecv.validateISO27001Compliance(config)
    case "none":
        return nil
    default:
        return fmt.Errorf("unsupported compliance standard: %s", standard)
    }
}

func (ecv *EnterpriseConfigValidator) validateSOC2Compliance(config *HOSSEnterpriseConfig) error {
    // SOC 2 specific validation
    security := config.Spec.Security
    
    // CC6.1 - Logical Access Security
    if config.Spec.Authentication.Provider == "local" {
        return fmt.Errorf("SOC 2 compliance requires external authentication provider")
    }
    
    if !config.Spec.Authentication.MFA.Enabled {
        return fmt.Errorf("SOC 2 compliance requires multi-factor authentication")
    }
    
    // CC6.2 - System Access Monitoring
    if !security.Audit.Enabled {
        return fmt.Errorf("SOC 2 compliance requires audit logging")
    }
    
    // CC6.3 - System Change Management
    if security.NetworkPolicies.Mode != "strict" {
        return fmt.Errorf("SOC 2 compliance requires strict network policies")
    }
    
    // CC6.6 - Data Protection
    if !security.Encryption.AtRest || !security.Encryption.InTransit {
        return fmt.Errorf("SOC 2 compliance requires encryption at rest and in transit")
    }
    
    return nil
}
```

---

## Validation Framework Implementation

### Progressive Validation Pipeline

```go
// Complete validation pipeline implementation
type ValidationPipeline struct {
    schemaValidator     *SchemaValidator
    businessValidator   *BusinessValidator
    deploymentValidator *DeploymentValidator
    enterpriseValidator *EnterpriseValidator
    logger              *logrus.Logger
}

type ValidationConfig struct {
    StrictMode          bool              `yaml:"strict_mode"`
    EnterpriseMode      bool              `yaml:"enterprise_mode"`
    PlatformValidation  bool              `yaml:"platform_validation"`
    CustomRules         []string          `yaml:"custom_rules"`
    ValidationTimeout   time.Duration     `yaml:"validation_timeout"`
    ParallelValidation  bool              `yaml:"parallel_validation"`
}

type ValidationResult struct {
    Valid           bool                    `json:"valid"`
    Phase           string                  `json:"phase"`
    Errors          []ValidationError       `json:"errors"`
    Warnings        []ValidationWarning     `json:"warnings"`
    Summary         ValidationSummary       `json:"summary"`
    Recommendations []string                `json:"recommendations"`
    Duration        time.Duration           `json:"duration"`
}

type ValidationError struct {
    Code        string            `json:"code"`
    Message     string            `json:"message"`
    Field       string            `json:"field"`
    Value       interface{}       `json:"value"`
    Severity    string            `json:"severity"`
    Component   string            `json:"component"`
    Phase       string            `json:"phase"`
    Context     map[string]string `json:"context"`
    Resolution  string            `json:"resolution"`
}

type ValidationWarning struct {
    Code        string            `json:"code"`
    Message     string            `json:"message"`
    Field       string            `json:"field"`
    Value       interface{}       `json:"value"`
    Component   string            `json:"component"`
    Phase       string            `json:"phase"`
    Context     map[string]string `json:"context"`
    Suggestion  string            `json:"suggestion"`
}

type ValidationSummary struct {
    TotalChecks     int           `json:"total_checks"`
    PassedChecks    int           `json:"passed_checks"`
    FailedChecks    int           `json:"failed_checks"`
    WarningChecks   int           `json:"warning_checks"`
    SkippedChecks   int           `json:"skipped_checks"`
    ValidationTime  time.Duration `json:"validation_time"`
    ConfigVersion   string        `json:"config_version"`
    ValidatorVersion string       `json:"validator_version"`
}

func (vp *ValidationPipeline) ValidateConfiguration(
    ctx context.Context, 
    config *HOSSConfiguration, 
    validationConfig ValidationConfig,
) (*ValidationResult, error) {
    
    startTime := time.Now()
    result := &ValidationResult{
        Valid:           true,
        Phase:           "unknown",
        Errors:          []ValidationError{},
        Warnings:        []ValidationWarning{},
        Recommendations: []string{},
    }
    
    // Create context with timeout
    if validationConfig.ValidationTimeout > 0 {
        var cancel context.CancelFunc
        ctx, cancel = context.WithTimeout(ctx, validationConfig.ValidationTimeout)
        defer cancel()
    }
    
    // Phase 1: Schema Validation
    result.Phase = "schema"
    vp.logger.Info("Starting schema validation")
    
    if err := vp.validateSchema(ctx, config, result); err != nil {
        result.Valid = false
        vp.logger.Errorf("Schema validation failed: %v", err)
        return result, err
    }
    
    // Phase 2: Business Rule Validation
    result.Phase = "business"
    vp.logger.Info("Starting business rule validation")
    
    if err := vp.validateBusinessRules(ctx, config, result); err != nil {
        result.Valid = false
        vp.logger.Errorf("Business rule validation failed: %v", err)
        return result, err
    }
    
    // Phase 3: Enterprise Validation (if enabled)
    if validationConfig.EnterpriseMode {
        result.Phase = "enterprise"
        vp.logger.Info("Starting enterprise validation")
        
        if err := vp.validateEnterprise(ctx, config, result); err != nil {
            result.Valid = false
            vp.logger.Errorf("Enterprise validation failed: %v", err)
            return result, err
        }
    }
    
    // Phase 4: Deployment Validation (if strict mode)
    if validationConfig.StrictMode {
        result.Phase = "deployment"
        vp.logger.Info("Starting deployment validation")
        
        if err := vp.validateDeployment(ctx, config, result, validationConfig); err != nil {
            result.Valid = false
            vp.logger.Errorf("Deployment validation failed: %v", err)
            return result, err
        }
    }
    
    // Calculate summary
    result.Summary = ValidationSummary{
        TotalChecks:      len(result.Errors) + len(result.Warnings),
        PassedChecks:     0, // Calculated based on total - failed - warnings
        FailedChecks:     len(result.Errors),
        WarningChecks:    len(result.Warnings),
        ValidationTime:   time.Since(startTime),
        ConfigVersion:    config.Spec.Version,
        ValidatorVersion: "1.0.0",
    }
    result.Summary.PassedChecks = result.Summary.TotalChecks - result.Summary.FailedChecks - result.Summary.WarningChecks
    
    result.Duration = time.Since(startTime)
    result.Phase = "completed"
    
    // Final validity check
    if len(result.Errors) > 0 {
        result.Valid = false
    }
    
    vp.logger.Infof("Validation completed in %v: %d checks, %d passed, %d failed, %d warnings",
        result.Duration, result.Summary.TotalChecks, result.Summary.PassedChecks,
        result.Summary.FailedChecks, result.Summary.WarningChecks)
    
    return result, nil
}

func (vp *ValidationPipeline) validateSchema(
    ctx context.Context, 
    config *HOSSConfiguration, 
    result *ValidationResult,
) error {
    
    // Validate each document in the configuration
    for _, doc := range config.Documents {
        schema, err := vp.schemaValidator.LoadSchema(doc.APIVersion, doc.Kind)
        if err != nil {
            result.Errors = append(result.Errors, ValidationError{
                Code:      "SCHEMA_NOT_FOUND",
                Message:   fmt.Sprintf("Schema not found for %s/%s", doc.APIVersion, doc.Kind),
                Field:     "apiVersion",
                Value:     doc.APIVersion,
                Severity:  "error",
                Component: "schema",
                Phase:     "schema",
                Context:   map[string]string{"kind": doc.Kind},
                Resolution: "Ensure the API version and kind are supported",
            })
            continue
        }
        
        if err := vp.schemaValidator.ValidateDocument(doc, schema); err != nil {
            validationErr := vp.convertSchemaError(err, doc)
            result.Errors = append(result.Errors, validationErr)
        }
    }
    
    return nil
}

func (vp *ValidationPipeline) validateBusinessRules(
    ctx context.Context, 
    config *HOSSConfiguration, 
    result *ValidationResult,
) error {
    
    // Component dependency validation
    if err := vp.businessValidator.ValidateComponentDependencies(config); err != nil {
        result.Errors = append(result.Errors, ValidationError{
            Code:      "DEPENDENCY_FAILED",
            Message:   err.Error(),
            Field:     "components",
            Severity:  "error",
            Component: "business",
            Phase:     "business",
            Resolution: "Review component dependencies and enable required components",
        })
    }
    
    // Resource requirement validation
    if err := vp.businessValidator.ValidateResourceRequirements(config); err != nil {
        result.Warnings = append(result.Warnings, ValidationWarning{
            Code:      "RESOURCE_INSUFFICIENT",
            Message:   err.Error(),
            Field:     "resources",
            Component: "business",
            Phase:     "business",
            Suggestion: "Consider increasing resource allocation for optimal performance",
        })
    }
    
    // Configuration consistency validation
    if err := vp.businessValidator.ValidateConfigurationConsistency(config); err != nil {
        result.Errors = append(result.Errors, ValidationError{
            Code:      "CONFIG_INCONSISTENT",
            Message:   err.Error(),
            Field:     "configuration",
            Severity:  "error",
            Component: "business",
            Phase:     "business",
            Resolution: "Review configuration settings for consistency",
        })
    }
    
    return nil
}

func (vp *ValidationPipeline) FormatOutput(result *ValidationResult, format string) (string, error) {
    switch format {
    case "json":
        return vp.formatJSON(result)
    case "yaml":
        return vp.formatYAML(result)
    case "text":
        return vp.formatText(result)
    case "junit":
        return vp.formatJUnit(result)
    default:
        return "", fmt.Errorf("unsupported output format: %s", format)
    }
}

func (vp *ValidationPipeline) formatText(result *ValidationResult) (string, error) {
    var output strings.Builder
    
    // Header
    if result.Valid {
        output.WriteString("✅ Configuration validation PASSED\n")
    } else {
        output.WriteString("❌ Configuration validation FAILED\n")
    }
    
    // Summary
    output.WriteString(fmt.Sprintf("Summary: %d checks, %d passed, %d failed, %d warnings\n",
        result.Summary.TotalChecks, result.Summary.PassedChecks,
        result.Summary.FailedChecks, result.Summary.WarningChecks))
    
    output.WriteString(fmt.Sprintf("Duration: %v\n", result.Duration))
    output.WriteString(fmt.Sprintf("Phase: %s\n", result.Phase))
    
    // Errors
    if len(result.Errors) > 0 {
        output.WriteString("\nErrors:\n")
        for _, err := range result.Errors {
            output.WriteString(fmt.Sprintf("  [%s] %s.%s: %s\n",
                err.Code, err.Component, err.Field, err.Message))
            if err.Resolution != "" {
                output.WriteString(fmt.Sprintf("    Resolution: %s\n", err.Resolution))
            }
        }
    }
    
    // Warnings
    if len(result.Warnings) > 0 {
        output.WriteString("\nWarnings:\n")
        for _, warn := range result.Warnings {
            output.WriteString(fmt.Sprintf("  [%s] %s.%s: %s\n",
                warn.Code, warn.Component, warn.Field, warn.Message))
            if warn.Suggestion != "" {
                output.WriteString(fmt.Sprintf("    Suggestion: %s\n", warn.Suggestion))
            }
        }
    }
    
    // Recommendations
    if len(result.Recommendations) > 0 {
        output.WriteString("\nRecommendations:\n")
        for _, rec := range result.Recommendations {
            output.WriteString(fmt.Sprintf("  • %s\n", rec))
        }
    }
    
    return output.String(), nil
}
```

---

This comprehensive configuration schema design specification provides the implementation team with detailed technical requirements for HOSS configuration management, including multi-document YAML schemas, progressive validation frameworks, and enterprise integration patterns necessary for successful system implementation.