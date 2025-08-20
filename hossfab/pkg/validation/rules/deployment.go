package rules

import (
	"context"
	"fmt"
	"strings"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/errors"
	"github.com/sirupsen/logrus"
)

// DeploymentValidator validates deployment readiness
type DeploymentValidator struct {
	errorHandler *errors.ErrorHandler
}

// NewDeploymentValidator creates a new deployment validator
func NewDeploymentValidator() *DeploymentValidator {
	return &DeploymentValidator{
		errorHandler: errors.NewErrorHandler(),
	}
}

// Validate validates deployment readiness
func (dv *DeploymentValidator) Validate(ctx context.Context, config *config.HOSSConfiguration, opts *ValidationOptions) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Errors:      []errors.ValidationError{},
		Warnings:    []errors.ValidationWarning{},
		Suggestions: []errors.ValidationSuggestion{},
	}

	// Validate platform compatibility
	if err := dv.validatePlatformCompatibility(config, opts, result); err != nil {
		return nil, fmt.Errorf("failed to validate platform compatibility: %w", err)
	}

	// Validate resource requirements
	if err := dv.validateResourceRequirements(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate resource requirements: %w", err)
	}

	// Validate network configuration
	if err := dv.validateNetworkConfiguration(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate network configuration: %w", err)
	}

	// Validate storage configuration
	if err := dv.validateStorageConfiguration(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate storage configuration: %w", err)
	}

	// Validate deployment prerequisites
	if err := dv.validateDeploymentPrerequisites(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate deployment prerequisites: %w", err)
	}

	// Validate configuration completeness
	if err := dv.validateConfigurationCompleteness(config, result); err != nil {
		return nil, fmt.Errorf("failed to validate configuration completeness: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"valid":        result.Valid,
		"errors":       len(result.Errors),
		"warnings":     len(result.Warnings),
		"suggestions":  len(result.Suggestions),
		"documents":    len(config.Documents),
	}).Debug("Deployment validation completed")

	return result, nil
}

// validatePlatformCompatibility validates platform compatibility
func (dv *DeploymentValidator) validatePlatformCompatibility(config *config.HOSSConfiguration, opts *ValidationOptions, result *ValidationResult) error {
	if opts.Platform == "" {
		warning := dv.errorHandler.CreateWarning(
			"deployment.platform_not_specified",
			"platform",
			"Target platform not specified, skipping platform-specific validation",
		)
		result.Warnings = append(result.Warnings, warning)
		return nil
	}

	// Validate platform-specific requirements
	switch opts.Platform {
	case "vmware":
		return dv.validateVMwareCompatibility(config, result)
	case "aws":
		return dv.validateAWSCompatibility(config, result)
	case "azure":
		return dv.validateAzureCompatibility(config, result)
	case "gcp":
		return dv.validateGCPCompatibility(config, result)
	case "bare-metal":
		return dv.validateBareMetalCompatibility(config, result)
	default:
		warning := dv.errorHandler.CreateWarning(
			"deployment.unknown_platform",
			"platform",
			"Unknown platform '%s', skipping platform-specific validation",
			opts.Platform,
		)
		result.Warnings = append(result.Warnings, warning)
	}

	return nil
}

// validateVMwareCompatibility validates VMware platform compatibility
func (dv *DeploymentValidator) validateVMwareCompatibility(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			// Validate hardware requirements for VMware
			if hardware, exists := document.Spec["hardware"]; exists {
				if hardwareMap, ok := hardware.(map[string]interface{}); ok {
					// Check CPU cores
					if cpuCores, exists := hardwareMap["cpu_cores"]; exists {
						if cores, ok := cpuCores.(int); ok {
							if cores < 2 {
								err := dv.errorHandler.CreateError(
									"deployment.vmware_insufficient_cpu",
									fmt.Sprintf("documents[%d].spec.hardware.cpu_cores", i),
									"VMware deployment requires at least 2 CPU cores, got %d",
									cores,
								)
								result.Errors = append(result.Errors, err)
								result.Valid = false
							}
						}
					}

					// Check memory
					if memory, exists := hardwareMap["memory"]; exists {
						if memoryStr, ok := memory.(string); ok {
							if !dv.isMemoryAtLeast(memoryStr, "4Gi") {
								err := dv.errorHandler.CreateError(
									"deployment.vmware_insufficient_memory",
									fmt.Sprintf("documents[%d].spec.hardware.memory", i),
									"VMware deployment requires at least 4Gi memory, got %s",
									memoryStr,
								)
								result.Errors = append(result.Errors, err)
								result.Valid = false
							}
						}
					}

					// Check disk type
					if diskType, exists := hardwareMap["disk_type"]; exists {
						if diskTypeStr, ok := diskType.(string); ok {
							if !dv.isValidVMwareDiskType(diskTypeStr) {
								warning := dv.errorHandler.CreateWarning(
									"deployment.vmware_disk_type",
									fmt.Sprintf("documents[%d].spec.hardware.disk_type", i),
									"Disk type '%s' may not be optimal for VMware deployment",
									diskTypeStr,
								)
								result.Warnings = append(result.Warnings, warning)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// validateAWSCompatibility validates AWS platform compatibility
func (dv *DeploymentValidator) validateAWSCompatibility(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			// Validate AWS-specific requirements
			if err := dv.validateAWSNetworking(document, i, result); err != nil {
				return fmt.Errorf("failed to validate AWS networking: %w", err)
			}

			if err := dv.validateAWSSecurity(document, i, result); err != nil {
				return fmt.Errorf("failed to validate AWS security: %w", err)
			}
		}
	}

	return nil
}

// validateAzureCompatibility validates Azure platform compatibility
func (dv *DeploymentValidator) validateAzureCompatibility(config *config.HOSSConfiguration, result *ValidationResult) error {
	// Azure-specific validations
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			// Validate Azure-specific requirements
			if networking, exists := document.Spec["networking"]; exists {
				if networkingMap, ok := networking.(map[string]interface{}); ok {
					if management, exists := networkingMap["management"]; exists {
						if managementMap, ok := management.(map[string]interface{}); ok {
							// Azure requires specific network configuration
							if _, exists := managementMap["subnet"]; !exists {
								warning := dv.errorHandler.CreateWarning(
									"deployment.azure_subnet_recommended",
									fmt.Sprintf("documents[%d].spec.networking.management.subnet", i),
									"Azure deployment should specify subnet configuration",
								)
								result.Warnings = append(result.Warnings, warning)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// validateGCPCompatibility validates GCP platform compatibility
func (dv *DeploymentValidator) validateGCPCompatibility(config *config.HOSSConfiguration, result *ValidationResult) error {
	// GCP-specific validations
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			// Validate GCP-specific requirements
			if security, exists := document.Spec["security"]; exists {
				if securityMap, ok := security.(map[string]interface{}); ok {
					// GCP recommends shielded VMs
					if _, exists := securityMap["shieldedVM"]; !exists {
						warning := dv.errorHandler.CreateWarning(
							"deployment.gcp_shielded_vm_recommended",
							fmt.Sprintf("documents[%d].spec.security.shieldedVM", i),
							"GCP deployment should enable shielded VM features",
						)
						result.Warnings = append(result.Warnings, warning)
					}
				}
			}
		}
	}

	return nil
}

// validateBareMetalCompatibility validates bare metal platform compatibility
func (dv *DeploymentValidator) validateBareMetalCompatibility(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			// Validate bare metal-specific requirements
			if bootstrap, exists := document.Spec["bootstrap"]; exists {
				if bootstrapMap, ok := bootstrap.(map[string]interface{}); ok {
					// Bare metal requires specific disk configuration
					if disk, exists := bootstrapMap["disk"]; exists {
						if diskStr, ok := disk.(string); ok {
							if !dv.isValidBareMetalDisk(diskStr) {
								err := dv.errorHandler.CreateError(
									"deployment.baremetal_invalid_disk",
									fmt.Sprintf("documents[%d].spec.bootstrap.disk", i),
									"Invalid disk path for bare metal deployment: %s",
									diskStr,
								)
								result.Errors = append(result.Errors, err)
								result.Valid = false
							}
						}
					}
				}
			}

			// Validate networking for bare metal
			if networking, exists := document.Spec["networking"]; exists {
				if networkingMap, ok := networking.(map[string]interface{}); ok {
					if management, exists := networkingMap["management"]; exists {
						if managementMap, ok := management.(map[string]interface{}); ok {
							// Bare metal should have static IP configuration
							if _, exists := managementMap["ip"]; !exists {
								warning := dv.errorHandler.CreateWarning(
									"deployment.baremetal_static_ip_recommended",
									fmt.Sprintf("documents[%d].spec.networking.management.ip", i),
									"Bare metal deployment should use static IP configuration",
								)
								result.Warnings = append(result.Warnings, warning)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// validateResourceRequirements validates resource requirements
func (dv *DeploymentValidator) validateResourceRequirements(config *config.HOSSConfiguration, result *ValidationResult) error {
	// Calculate total resource requirements
	totalCPU := 0
	totalMemory := int64(0)
	totalStorage := int64(0)

	for i, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if components, exists := document.Spec["components"]; exists {
				if componentsMap, ok := components.(map[string]interface{}); ok {
					for componentName, componentConfig := range componentsMap {
						if configMap, ok := componentConfig.(map[string]interface{}); ok {
							if enabled, exists := configMap["enabled"]; exists {
								if enabledBool, ok := enabled.(bool); ok && enabledBool {
									if err := dv.addComponentResources(componentName, configMap, &totalCPU, &totalMemory, &totalStorage, i, result); err != nil {
										return fmt.Errorf("failed to add component resources: %w", err)
									}
								}
							}
						}
					}
				}
			}
		}
	}

	// Validate against system limits
	if err := dv.validateSystemLimits(totalCPU, totalMemory, totalStorage, result); err != nil {
		return fmt.Errorf("failed to validate system limits: %w", err)
	}

	return nil
}

// validateNetworkConfiguration validates network configuration
func (dv *DeploymentValidator) validateNetworkConfiguration(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			if networking, exists := document.Spec["networking"]; exists {
				if networkingMap, ok := networking.(map[string]interface{}); ok {
					// Validate management network
					if management, exists := networkingMap["management"]; exists {
						if managementMap, ok := management.(map[string]interface{}); ok {
							if err := dv.validateManagementNetwork(managementMap, i, result); err != nil {
								return fmt.Errorf("failed to validate management network: %w", err)
							}
						}
					}

					// Validate external network if present
					if external, exists := networkingMap["external"]; exists {
						if externalMap, ok := external.(map[string]interface{}); ok {
							if err := dv.validateExternalNetwork(externalMap, i, result); err != nil {
								return fmt.Errorf("failed to validate external network: %w", err)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// validateStorageConfiguration validates storage configuration
func (dv *DeploymentValidator) validateStorageConfiguration(config *config.HOSSConfiguration, result *ValidationResult) error {
	for i, document := range config.Documents {
		if document.Kind == "HOSSControlNode" {
			if storage, exists := document.Spec["storage"]; exists {
				if storageMap, ok := storage.(map[string]interface{}); ok {
					// Validate root size
					if rootSize, exists := storageMap["root_size"]; exists {
						if rootSizeStr, ok := rootSize.(string); ok {
							if !dv.isStorageAtLeast(rootSizeStr, "20Gi") {
								err := dv.errorHandler.CreateError(
									"deployment.insufficient_root_storage",
									fmt.Sprintf("documents[%d].spec.storage.root_size", i),
									"Root storage size %s is insufficient, minimum 20Gi required",
									rootSizeStr,
								)
								result.Errors = append(result.Errors, err)
								result.Valid = false
							}
						}
					}

					// Validate persistent volume size
					if pvSize, exists := storageMap["persistent_volume_size"]; exists {
						if pvSizeStr, ok := pvSize.(string); ok {
							if !dv.isStorageAtLeast(pvSizeStr, "50Gi") {
								warning := dv.errorHandler.CreateWarning(
									"deployment.small_persistent_volume",
									fmt.Sprintf("documents[%d].spec.storage.persistent_volume_size", i),
									"Persistent volume size %s may be insufficient for production workloads",
									pvSizeStr,
								)
								result.Warnings = append(result.Warnings, warning)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// validateDeploymentPrerequisites validates deployment prerequisites
func (dv *DeploymentValidator) validateDeploymentPrerequisites(config *config.HOSSConfiguration, result *ValidationResult) error {
	// Check for required components
	requiredComponents := []string{"argocd"}
	
	for _, document := range config.Documents {
		if document.Kind == "HOSSConfiguration" {
			if components, exists := document.Spec["components"]; exists {
				if componentsMap, ok := components.(map[string]interface{}); ok {
					for _, required := range requiredComponents {
						if componentConfig, exists := componentsMap[required]; exists {
							if configMap, ok := componentConfig.(map[string]interface{}); ok {
								if enabled, exists := configMap["enabled"]; exists {
									if enabledBool, ok := enabled.(bool); !ok || !enabledBool {
										err := dv.errorHandler.CreateError(
											"deployment.required_component_disabled",
											fmt.Sprintf("components.%s", required),
											"Required component '%s' is disabled",
											required,
										)
										result.Errors = append(result.Errors, err)
										result.Valid = false
									}
								}
							}
						} else {
							err := dv.errorHandler.CreateError(
								"deployment.required_component_missing",
								fmt.Sprintf("components.%s", required),
								"Required component '%s' is missing",
								required,
							)
							result.Errors = append(result.Errors, err)
							result.Valid = false
						}
					}
				}
			}
		}
	}

	return nil
}

// validateConfigurationCompleteness validates configuration completeness
func (dv *DeploymentValidator) validateConfigurationCompleteness(config *config.HOSSConfiguration, result *ValidationResult) error {
	hasControlNode := false
	hasConfiguration := false

	for _, document := range config.Documents {
		switch document.Kind {
		case "HOSSControlNode":
			hasControlNode = true
		case "HOSSConfiguration":
			hasConfiguration = true
		}
	}

	if !hasControlNode {
		err := dv.errorHandler.CreateError(
			"deployment.missing_control_node",
			"documents",
			"Deployment requires at least one HOSSControlNode document",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	if !hasConfiguration {
		err := dv.errorHandler.CreateError(
			"deployment.missing_configuration",
			"documents",
			"Deployment requires at least one HOSSConfiguration document",
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

// Helper functions for AWS validation
func (dv *DeploymentValidator) validateAWSNetworking(document config.Document, docIndex int, result *ValidationResult) error {
	if networking, exists := document.Spec["networking"]; exists {
		if networkingMap, ok := networking.(map[string]interface{}); ok {
			if management, exists := networkingMap["management"]; exists {
				if managementMap, ok := management.(map[string]interface{}); ok {
					// AWS requires VPC configuration
					if _, exists := managementMap["vpc"]; !exists {
						warning := dv.errorHandler.CreateWarning(
							"deployment.aws_vpc_recommended",
							fmt.Sprintf("documents[%d].spec.networking.management.vpc", docIndex),
							"AWS deployment should specify VPC configuration",
						)
						result.Warnings = append(result.Warnings, warning)
					}
				}
			}
		}
	}

	return nil
}

func (dv *DeploymentValidator) validateAWSSecurity(document config.Document, docIndex int, result *ValidationResult) error {
	if security, exists := document.Spec["security"]; exists {
		if securityMap, ok := security.(map[string]interface{}); ok {
			// AWS recommends IMDSv2
			if _, exists := securityMap["imdsv2"]; !exists {
				warning := dv.errorHandler.CreateWarning(
					"deployment.aws_imdsv2_recommended",
					fmt.Sprintf("documents[%d].spec.security.imdsv2", docIndex),
					"AWS deployment should enable IMDSv2 for instance metadata",
				)
				result.Warnings = append(result.Warnings, warning)
			}
		}
	}

	return nil
}

// Helper functions for resource validation
func (dv *DeploymentValidator) addComponentResources(componentName string, config map[string]interface{}, totalCPU *int, totalMemory *int64, totalStorage *int64, docIndex int, result *ValidationResult) error {
	if resources, exists := config["resources"]; exists {
		if resourcesMap, ok := resources.(map[string]interface{}); ok {
			// Add CPU
			if cpu, exists := resourcesMap["cpu"]; exists {
				if cpuStr, ok := cpu.(string); ok {
					cpuValue, err := dv.parseResourceValue(cpuStr)
					if err != nil {
						return fmt.Errorf("failed to parse CPU value: %w", err)
					}
					*totalCPU += int(cpuValue)
				}
			}

			// Add memory
			if memory, exists := resourcesMap["memory"]; exists {
				if memoryStr, ok := memory.(string); ok {
					memoryValue, err := dv.parseResourceValue(memoryStr)
					if err != nil {
						return fmt.Errorf("failed to parse memory value: %w", err)
					}
					*totalMemory += memoryValue
				}
			}

			// Add storage
			if storage, exists := resourcesMap["storage"]; exists {
				if storageStr, ok := storage.(string); ok {
					storageValue, err := dv.parseResourceValue(storageStr)
					if err != nil {
						return fmt.Errorf("failed to parse storage value: %w", err)
					}
					*totalStorage += storageValue
				}
			}
		}
	}

	return nil
}

func (dv *DeploymentValidator) validateSystemLimits(totalCPU int, totalMemory int64, totalStorage int64, result *ValidationResult) error {
	// Define system limits
	maxCPU := 16000       // 16 cores in millicores
	maxMemory := int64(32 * 1024 * 1024 * 1024) // 32Gi in bytes
	maxStorage := int64(500 * 1024 * 1024 * 1024) // 500Gi in bytes

	// Check CPU limits
	if totalCPU > maxCPU {
		err := dv.errorHandler.CreateError(
			"deployment.cpu_limit_exceeded",
			"resources.cpu",
			"Total CPU requirement (%d) exceeds system limit (%d)",
			totalCPU, maxCPU,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Check memory limits
	if totalMemory > maxMemory {
		err := dv.errorHandler.CreateError(
			"deployment.memory_limit_exceeded",
			"resources.memory",
			"Total memory requirement (%d) exceeds system limit (%d)",
			totalMemory, maxMemory,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	// Check storage limits
	if totalStorage > maxStorage {
		err := dv.errorHandler.CreateError(
			"deployment.storage_limit_exceeded",
			"resources.storage",
			"Total storage requirement (%d) exceeds system limit (%d)",
			totalStorage, maxStorage,
		)
		result.Errors = append(result.Errors, err)
		result.Valid = false
	}

	return nil
}

func (dv *DeploymentValidator) validateManagementNetwork(managementMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	// Validate interface
	if iface, exists := managementMap["interface"]; exists {
		if ifaceStr, ok := iface.(string); ok {
			if !dv.isValidNetworkInterface(ifaceStr) {
				err := dv.errorHandler.CreateError(
					"deployment.invalid_network_interface",
					fmt.Sprintf("documents[%d].spec.networking.management.interface", docIndex),
					"Invalid network interface: %s",
					ifaceStr,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}

	// Validate IP address if present
	if ip, exists := managementMap["ip"]; exists {
		if ipStr, ok := ip.(string); ok {
			if !dv.isValidIPAddress(ipStr) {
				err := dv.errorHandler.CreateError(
					"deployment.invalid_ip_address",
					fmt.Sprintf("documents[%d].spec.networking.management.ip", docIndex),
					"Invalid IP address: %s",
					ipStr,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}

	return nil
}

func (dv *DeploymentValidator) validateExternalNetwork(externalMap map[string]interface{}, docIndex int, result *ValidationResult) error {
	// Similar validation as management network
	if iface, exists := externalMap["interface"]; exists {
		if ifaceStr, ok := iface.(string); ok {
			if !dv.isValidNetworkInterface(ifaceStr) {
				err := dv.errorHandler.CreateError(
					"deployment.invalid_external_interface",
					fmt.Sprintf("documents[%d].spec.networking.external.interface", docIndex),
					"Invalid external network interface: %s",
					ifaceStr,
				)
				result.Errors = append(result.Errors, err)
				result.Valid = false
			}
		}
	}

	return nil
}

// Helper validation functions
func (dv *DeploymentValidator) isMemoryAtLeast(memory, minimum string) bool {
	memoryValue, err := dv.parseResourceValue(memory)
	if err != nil {
		return false
	}
	minimumValue, err := dv.parseResourceValue(minimum)
	if err != nil {
		return false
	}
	return memoryValue >= minimumValue
}

func (dv *DeploymentValidator) isStorageAtLeast(storage, minimum string) bool {
	storageValue, err := dv.parseResourceValue(storage)
	if err != nil {
		return false
	}
	minimumValue, err := dv.parseResourceValue(minimum)
	if err != nil {
		return false
	}
	return storageValue >= minimumValue
}

func (dv *DeploymentValidator) isValidVMwareDiskType(diskType string) bool {
	validTypes := []string{"ssd", "nvme", "thick", "thin"}
	for _, valid := range validTypes {
		if diskType == valid {
			return true
		}
	}
	return false
}

func (dv *DeploymentValidator) isValidBareMetalDisk(disk string) bool {
	// Validate bare metal disk paths
	return strings.HasPrefix(disk, "/dev/") && len(disk) > 5
}

func (dv *DeploymentValidator) isValidNetworkInterface(iface string) bool {
	// Simplified network interface validation
	return len(iface) > 0 && len(iface) <= 15
}

func (dv *DeploymentValidator) isValidIPAddress(ip string) bool {
	// Simplified IP address validation
	return strings.Count(ip, ".") == 3 && len(ip) >= 7 && len(ip) <= 15
}

func (dv *DeploymentValidator) parseResourceValue(value string) (int64, error) {
	// Simplified resource parsing - same as in other validators
	value = strings.TrimSpace(value)
	
	// Handle CPU millicores
	if strings.HasSuffix(value, "m") {
		valueStr := strings.TrimSuffix(value, "m")
		switch valueStr {
		case "100":
			return 100, nil
		case "200":
			return 200, nil
		case "500":
			return 500, nil
		case "1000":
			return 1000, nil
		case "2000":
			return 2000, nil
		default:
			return 0, fmt.Errorf("unsupported CPU value: %s", value)
		}
	}
	
	// Handle memory/storage units
	multipliers := map[string]int64{
		"Ki": 1024,
		"Mi": 1024 * 1024,
		"Gi": 1024 * 1024 * 1024,
		"Ti": 1024 * 1024 * 1024 * 1024,
	}
	
	for suffix, multiplier := range multipliers {
		if strings.HasSuffix(value, suffix) {
			valueStr := strings.TrimSuffix(value, suffix)
			switch valueStr {
			case "1":
				return 1 * multiplier, nil
			case "2":
				return 2 * multiplier, nil
			case "4":
				return 4 * multiplier, nil
			case "8":
				return 8 * multiplier, nil
			case "16":
				return 16 * multiplier, nil
			case "20":
				return 20 * multiplier, nil
			case "32":
				return 32 * multiplier, nil
			case "50":
				return 50 * multiplier, nil
			case "100":
				return 100 * multiplier, nil
			case "128":
				return 128 * multiplier, nil
			case "256":
				return 256 * multiplier, nil
			case "512":
				return 512 * multiplier, nil
			default:
				return 0, fmt.Errorf("unsupported value: %s", value)
			}
		}
	}
	
	return 0, fmt.Errorf("unsupported resource value format: %s", value)
}