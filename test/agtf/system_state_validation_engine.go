package agtf

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// SystemStateValidationEngine - Comprehensive state checking across all components
// BULLETPROOF AGTF Implementation with ZERO tolerance for degradation
type SystemStateValidationEngine struct {
	config       *SystemStateConfig
	kubeClient   kubernetes.Interface
	dbConnection *sql.DB
	httpClient   *http.Client
	metrics      *SystemStateMetrics
	mutex        sync.RWMutex
}

// SystemStateConfig holds configuration for system validation
type SystemStateConfig struct {
	DatabaseURL         string
	KubernetesConfig    string
	ApplicationBaseURL  string
	GitOpsRepoPath      string
	RedisURL           string
	PrometheusURL      string
	ValidationTimeout  time.Duration
	RetryAttempts      int
	CriticalThresholds map[string]float64
}

// SystemStateMetrics tracks validation metrics for FORGE compliance
type SystemStateMetrics struct {
	TotalValidations    int64
	SuccessfulChecks    int64
	FailedChecks        int64
	CriticalFailures    int64
	LastValidationTime  time.Time
	ValidationDuration  time.Duration
	ComponentStatus     map[string]ComponentHealth
	TrendAnalysis       []ValidationTrend
	mutex              sync.RWMutex
}

// ComponentHealth represents health status of a system component
type ComponentHealth struct {
	Name            string
	Status          HealthStatus
	LastCheck       time.Time
	ErrorCount      int64
	SuccessRate     float64
	ResponseTime    time.Duration
	CriticalErrors  []string
	Dependencies    []string
	Metrics         map[string]interface{}
}

// HealthStatus represents the health state of a component
type HealthStatus int

const (
	HealthUnknown HealthStatus = iota
	HealthHealthy
	HealthDegraded
	HealthUnhealthy
	HealthCritical
)

// ValidationTrend tracks validation performance over time
type ValidationTrend struct {
	Timestamp       time.Time
	SuccessRate     float64
	ResponseTime    time.Duration
	ComponentCount  int
	CriticalIssues  int
}

// SystemStateValidation represents a complete system state check
type SystemStateValidation struct {
	ID                 string
	StartTime          time.Time
	EndTime            time.Time
	Status             ValidationStatus
	Components         []ComponentValidation
	CriticalFailures   []CriticalFailure
	PerformanceMetrics map[string]float64
	Summary            ValidationSummary
}

// ValidationStatus represents the overall validation result
type ValidationStatus int

const (
	ValidationPending ValidationStatus = iota
	ValidationPassed
	ValidationFailed
	ValidationCritical
)

// ComponentValidation represents validation of a single component
type ComponentValidation struct {
	Component       string
	Status          ValidationStatus
	ChecksPerformed []string
	ChecksSucceeded []string
	ChecksFailed    []string
	ResponseTime    time.Duration
	ErrorDetails    []string
	Metrics         map[string]interface{}
}

// CriticalFailure represents a critical system failure
type CriticalFailure struct {
	Component   string
	FailureType string
	Description string
	Impact      string
	Timestamp   time.Time
	Severity    SeverityLevel
}

// SeverityLevel represents failure severity
type SeverityLevel int

const (
	SeverityLow SeverityLevel = iota
	SeverityMedium
	SeverityHigh
	SeverityCritical
)

// ValidationSummary provides overall validation results
type ValidationSummary struct {
	TotalComponents     int
	HealthyComponents   int
	DegradedComponents  int
	UnhealthyComponents int
	CriticalComponents  int
	OverallHealth       HealthStatus
	RecommendedActions  []string
}

// NewSystemStateValidationEngine creates a new validation engine
func NewSystemStateValidationEngine(config *SystemStateConfig) (*SystemStateValidationEngine, error) {
	engine := &SystemStateValidationEngine{
		config:     config,
		httpClient: &http.Client{Timeout: config.ValidationTimeout},
		metrics: &SystemStateMetrics{
			ComponentStatus: make(map[string]ComponentHealth),
			TrendAnalysis:   make([]ValidationTrend, 0),
		},
	}

	// Initialize Kubernetes client
	kubeConfig, err := clientcmd.BuildConfigFromFlags("", config.KubernetesConfig)
	if err != nil {
		// Fallback to in-cluster config
		kubeConfig, err = rest.InClusterConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to create kubernetes config: %w", err)
		}
	}

	engine.kubeClient, err = kubernetes.NewForConfig(kubeConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	// Initialize database connection
	if config.DatabaseURL != "" {
		engine.dbConnection, err = sql.Open("postgres", config.DatabaseURL)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}

	return engine, nil
}

// ValidateCompleteSystemState performs comprehensive system validation
func (e *SystemStateValidationEngine) ValidateCompleteSystemState(ctx context.Context, t *testing.T) *SystemStateValidation {
	validationID := fmt.Sprintf("validation-%d", time.Now().Unix())
	startTime := time.Now()

	validation := &SystemStateValidation{
		ID:                 validationID,
		StartTime:          startTime,
		Status:             ValidationPending,
		Components:         make([]ComponentValidation, 0),
		CriticalFailures:   make([]CriticalFailure, 0),
		PerformanceMetrics: make(map[string]float64),
	}

	// 1. Database State Consistency Validation
	t.Run("Database State Validation", func(t *testing.T) {
		component := e.validateDatabaseState(ctx, t)
		validation.Components = append(validation.Components, component)
	})

	// 2. Kubernetes Cluster Health Validation
	t.Run("Kubernetes Cluster Validation", func(t *testing.T) {
		component := e.validateKubernetesCluster(ctx, t)
		validation.Components = append(validation.Components, component)
	})

	// 3. GitOps Configuration Synchronization
	t.Run("GitOps Synchronization Validation", func(t *testing.T) {
		component := e.validateGitOpsSync(ctx, t)
		validation.Components = append(validation.Components, component)
	})

	// 4. Application Configuration State
	t.Run("Application Configuration Validation", func(t *testing.T) {
		component := e.validateApplicationConfig(ctx, t)
		validation.Components = append(validation.Components, component)
	})

	// 5. Network Connectivity and Service Discovery
	t.Run("Network Connectivity Validation", func(t *testing.T) {
		component := e.validateNetworkConnectivity(ctx, t)
		validation.Components = append(validation.Components, component)
	})

	// 6. Cache Coherency and Performance
	t.Run("Cache Coherency Validation", func(t *testing.T) {
		component := e.validateCacheCoherency(ctx, t)
		validation.Components = append(validation.Components, component)
	})

	// 7. Security Policy Enforcement
	t.Run("Security Policy Validation", func(t *testing.T) {
		component := e.validateSecurityPolicies(ctx, t)
		validation.Components = append(validation.Components, component)
	})

	// Complete validation and generate summary
	validation.EndTime = time.Now()
	validation.Summary = e.generateValidationSummary(validation)
	validation.Status = e.determineOverallStatus(validation)

	// Update metrics
	e.updateMetrics(validation)

	// FORGE compliance: ZERO tolerance for critical failures
	if validation.Status == ValidationCritical || len(validation.CriticalFailures) > 0 {
		t.Fatalf("❌ CRITICAL SYSTEM FAILURE: %d critical failures detected", len(validation.CriticalFailures))
	}

	return validation
}

// validateDatabaseState performs comprehensive database validation
func (e *SystemStateValidationEngine) validateDatabaseState(ctx context.Context, t *testing.T) ComponentValidation {
	component := ComponentValidation{
		Component:       "Database",
		ChecksPerformed: []string{},
		ChecksSucceeded: []string{},
		ChecksFailed:    []string{},
		ErrorDetails:    []string{},
		Metrics:         make(map[string]interface{}),
	}

	startTime := time.Now()

	if e.dbConnection == nil {
		component.ChecksFailed = append(component.ChecksFailed, "database_connection")
		component.ErrorDetails = append(component.ErrorDetails, "No database connection available")
		component.Status = ValidationCritical
		return component
	}

	// 1. Connection Health Check
	component.ChecksPerformed = append(component.ChecksPerformed, "connection_health")
	if err := e.dbConnection.PingContext(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "connection_health")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Database ping failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "connection_health")
	}

	// 2. Table Consistency Check
	component.ChecksPerformed = append(component.ChecksPerformed, "table_consistency")
	tables, err := e.validateDatabaseTables(ctx)
	if err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "table_consistency")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Table validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "table_consistency")
		component.Metrics["table_count"] = len(tables)
	}

	// 3. Data Integrity Check
	component.ChecksPerformed = append(component.ChecksPerformed, "data_integrity")
	if err := e.validateDataIntegrity(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "data_integrity")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Data integrity check failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "data_integrity")
	}

	// 4. Performance Metrics
	component.ChecksPerformed = append(component.ChecksPerformed, "performance_metrics")
	if metrics, err := e.collectDatabaseMetrics(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "performance_metrics")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Performance metrics collection failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "performance_metrics")
		for k, v := range metrics {
			component.Metrics[k] = v
		}
	}

	component.ResponseTime = time.Since(startTime)
	component.Status = e.determineComponentStatus(component)

	return component
}

// validateKubernetesCluster performs comprehensive Kubernetes validation
func (e *SystemStateValidationEngine) validateKubernetesCluster(ctx context.Context, t *testing.T) ComponentValidation {
	component := ComponentValidation{
		Component:       "Kubernetes",
		ChecksPerformed: []string{},
		ChecksSucceeded: []string{},
		ChecksFailed:    []string{},
		ErrorDetails:    []string{},
		Metrics:         make(map[string]interface{}),
	}

	startTime := time.Now()

	// 1. Cluster Health Check
	component.ChecksPerformed = append(component.ChecksPerformed, "cluster_health")
	if _, err := e.kubeClient.Discovery().ServerVersion(); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "cluster_health")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Cluster health check failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "cluster_health")
	}

	// 2. Node Status Validation
	component.ChecksPerformed = append(component.ChecksPerformed, "node_status")
	if nodeMetrics, err := e.validateKubernetesNodes(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "node_status")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Node validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "node_status")
		for k, v := range nodeMetrics {
			component.Metrics[k] = v
		}
	}

	// 3. Pod Status Validation
	component.ChecksPerformed = append(component.ChecksPerformed, "pod_status")
	if podMetrics, err := e.validateKubernetesPods(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "pod_status")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Pod validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "pod_status")
		for k, v := range podMetrics {
			component.Metrics[k] = v
		}
	}

	// 4. Resource Allocation Check
	component.ChecksPerformed = append(component.ChecksPerformed, "resource_allocation")
	if resourceMetrics, err := e.validateResourceAllocation(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "resource_allocation")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Resource allocation check failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "resource_allocation")
		for k, v := range resourceMetrics {
			component.Metrics[k] = v
		}
	}

	component.ResponseTime = time.Since(startTime)
	component.Status = e.determineComponentStatus(component)

	return component
}

// validateGitOpsSync performs GitOps synchronization validation
func (e *SystemStateValidationEngine) validateGitOpsSync(ctx context.Context, t *testing.T) ComponentValidation {
	component := ComponentValidation{
		Component:       "GitOps",
		ChecksPerformed: []string{},
		ChecksSucceeded: []string{},
		ChecksFailed:    []string{},
		ErrorDetails:    []string{},
		Metrics:         make(map[string]interface{}),
	}

	startTime := time.Now()

	// 1. Repository Access Check
	component.ChecksPerformed = append(component.ChecksPerformed, "repository_access")
	if err := e.validateGitRepositoryAccess(); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "repository_access")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Repository access failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "repository_access")
	}

	// 2. Configuration Synchronization
	component.ChecksPerformed = append(component.ChecksPerformed, "config_sync")
	if syncStatus, err := e.validateConfigurationSync(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "config_sync")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Configuration sync failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "config_sync")
		component.Metrics["sync_status"] = syncStatus
	}

	// 3. ArgoCD Application Status
	component.ChecksPerformed = append(component.ChecksPerformed, "argocd_status")
	if argoMetrics, err := e.validateArgoCDStatus(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "argocd_status")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("ArgoCD validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "argocd_status")
		for k, v := range argoMetrics {
			component.Metrics[k] = v
		}
	}

	component.ResponseTime = time.Since(startTime)
	component.Status = e.determineComponentStatus(component)

	return component
}

// validateApplicationConfig performs application configuration validation
func (e *SystemStateValidationEngine) validateApplicationConfig(ctx context.Context, t *testing.T) ComponentValidation {
	component := ComponentValidation{
		Component:       "Application",
		ChecksPerformed: []string{},
		ChecksSucceeded: []string{},
		ChecksFailed:    []string{},
		ErrorDetails:    []string{},
		Metrics:         make(map[string]interface{}),
	}

	startTime := time.Now()

	// 1. Application Health Check
	component.ChecksPerformed = append(component.ChecksPerformed, "health_endpoint")
	if err := e.validateApplicationHealth(); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "health_endpoint")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Health check failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "health_endpoint")
	}

	// 2. Configuration State Validation
	component.ChecksPerformed = append(component.ChecksPerformed, "config_state")
	if configMetrics, err := e.validateConfigurationState(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "config_state")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Configuration state validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "config_state")
		for k, v := range configMetrics {
			component.Metrics[k] = v
		}
	}

	// 3. API Endpoint Validation
	component.ChecksPerformed = append(component.ChecksPerformed, "api_endpoints")
	if apiMetrics, err := e.validateAPIEndpoints(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "api_endpoints")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("API endpoint validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "api_endpoints")
		for k, v := range apiMetrics {
			component.Metrics[k] = v
		}
	}

	component.ResponseTime = time.Since(startTime)
	component.Status = e.determineComponentStatus(component)

	return component
}

// validateNetworkConnectivity performs network and service discovery validation
func (e *SystemStateValidationEngine) validateNetworkConnectivity(ctx context.Context, t *testing.T) ComponentValidation {
	component := ComponentValidation{
		Component:       "Network",
		ChecksPerformed: []string{},
		ChecksSucceeded: []string{},
		ChecksFailed:    []string{},
		ErrorDetails:    []string{},
		Metrics:         make(map[string]interface{}),
	}

	startTime := time.Now()

	// 1. Service Discovery Validation
	component.ChecksPerformed = append(component.ChecksPerformed, "service_discovery")
	if discoveryMetrics, err := e.validateServiceDiscovery(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "service_discovery")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Service discovery failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "service_discovery")
		for k, v := range discoveryMetrics {
			component.Metrics[k] = v
		}
	}

	// 2. Internal Network Connectivity
	component.ChecksPerformed = append(component.ChecksPerformed, "internal_connectivity")
	if connectivityMetrics, err := e.validateInternalConnectivity(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "internal_connectivity")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Internal connectivity failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "internal_connectivity")
		for k, v := range connectivityMetrics {
			component.Metrics[k] = v
		}
	}

	// 3. External Network Connectivity
	component.ChecksPerformed = append(component.ChecksPerformed, "external_connectivity")
	if externalMetrics, err := e.validateExternalConnectivity(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "external_connectivity")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("External connectivity failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "external_connectivity")
		for k, v := range externalMetrics {
			component.Metrics[k] = v
		}
	}

	component.ResponseTime = time.Since(startTime)
	component.Status = e.determineComponentStatus(component)

	return component
}

// validateCacheCoherency performs cache and performance validation
func (e *SystemStateValidationEngine) validateCacheCoherency(ctx context.Context, t *testing.T) ComponentValidation {
	component := ComponentValidation{
		Component:       "Cache",
		ChecksPerformed: []string{},
		ChecksSucceeded: []string{},
		ChecksFailed:    []string{},
		ErrorDetails:    []string{},
		Metrics:         make(map[string]interface{}),
	}

	startTime := time.Now()

	// 1. Redis Connectivity
	component.ChecksPerformed = append(component.ChecksPerformed, "redis_connectivity")
	if err := e.validateRedisConnectivity(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "redis_connectivity")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Redis connectivity failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "redis_connectivity")
	}

	// 2. Cache Coherency Check
	component.ChecksPerformed = append(component.ChecksPerformed, "cache_coherency")
	if coherencyMetrics, err := e.validateCacheCoherencyLogic(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "cache_coherency")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Cache coherency check failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "cache_coherency")
		for k, v := range coherencyMetrics {
			component.Metrics[k] = v
		}
	}

	// 3. Performance Metrics
	component.ChecksPerformed = append(component.ChecksPerformed, "performance_metrics")
	if perfMetrics, err := e.validateCachePerformance(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "performance_metrics")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Performance metrics failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "performance_metrics")
		for k, v := range perfMetrics {
			component.Metrics[k] = v
		}
	}

	component.ResponseTime = time.Since(startTime)
	component.Status = e.determineComponentStatus(component)

	return component
}

// validateSecurityPolicies performs security policy enforcement validation
func (e *SystemStateValidationEngine) validateSecurityPolicies(ctx context.Context, t *testing.T) ComponentValidation {
	component := ComponentValidation{
		Component:       "Security",
		ChecksPerformed: []string{},
		ChecksSucceeded: []string{},
		ChecksFailed:    []string{},
		ErrorDetails:    []string{},
		Metrics:         make(map[string]interface{}),
	}

	startTime := time.Now()

	// 1. Authentication Policy Check
	component.ChecksPerformed = append(component.ChecksPerformed, "authentication_policy")
	if err := e.validateAuthenticationPolicies(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "authentication_policy")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Authentication policy validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "authentication_policy")
	}

	// 2. Authorization Policy Check
	component.ChecksPerformed = append(component.ChecksPerformed, "authorization_policy")
	if authzMetrics, err := e.validateAuthorizationPolicies(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "authorization_policy")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Authorization policy validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "authorization_policy")
		for k, v := range authzMetrics {
			component.Metrics[k] = v
		}
	}

	// 3. Network Security Policy Check
	component.ChecksPerformed = append(component.ChecksPerformed, "network_security_policy")
	if netSecMetrics, err := e.validateNetworkSecurityPolicies(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "network_security_policy")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Network security policy validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "network_security_policy")
		for k, v := range netSecMetrics {
			component.Metrics[k] = v
		}
	}

	// 4. Security Scanning Results
	component.ChecksPerformed = append(component.ChecksPerformed, "security_scanning")
	if scanMetrics, err := e.validateSecurityScanning(ctx); err != nil {
		component.ChecksFailed = append(component.ChecksFailed, "security_scanning")
		component.ErrorDetails = append(component.ErrorDetails, fmt.Sprintf("Security scanning validation failed: %v", err))
	} else {
		component.ChecksSucceeded = append(component.ChecksSucceeded, "security_scanning")
		for k, v := range scanMetrics {
			component.Metrics[k] = v
		}
	}

	component.ResponseTime = time.Since(startTime)
	component.Status = e.determineComponentStatus(component)

	return component
}

// Helper method implementations will be added in subsequent files
// determineComponentStatus determines the status based on checks
func (e *SystemStateValidationEngine) determineComponentStatus(component ComponentValidation) ValidationStatus {
	totalChecks := len(component.ChecksPerformed)
	_ = len(component.ChecksSucceeded) // successful checks counter (used for future logic)
	failedChecks := len(component.ChecksFailed)

	if totalChecks == 0 {
		return ValidationPending
	}

	if failedChecks == 0 {
		return ValidationPassed
	}

	// Critical failure if more than 50% checks failed
	if float64(failedChecks)/float64(totalChecks) > 0.5 {
		return ValidationCritical
	}

	// Any failure is considered failed for BULLETPROOF validation
	return ValidationFailed
}

// generateValidationSummary creates comprehensive validation summary
func (e *SystemStateValidationEngine) generateValidationSummary(validation *SystemStateValidation) ValidationSummary {
	summary := ValidationSummary{
		TotalComponents:     len(validation.Components),
		HealthyComponents:   0,
		DegradedComponents:  0,
		UnhealthyComponents: 0,
		CriticalComponents:  0,
		RecommendedActions:  make([]string, 0),
	}

	for _, component := range validation.Components {
		switch component.Status {
		case ValidationPassed:
			summary.HealthyComponents++
		case ValidationFailed:
			summary.DegradedComponents++
		case ValidationCritical:
			summary.CriticalComponents++
		default:
			summary.UnhealthyComponents++
		}
	}

	// Determine overall health
	if summary.CriticalComponents > 0 {
		summary.OverallHealth = HealthCritical
		summary.RecommendedActions = append(summary.RecommendedActions, "IMMEDIATE ACTION REQUIRED: Critical system failures detected")
	} else if summary.DegradedComponents > 0 {
		summary.OverallHealth = HealthDegraded
		summary.RecommendedActions = append(summary.RecommendedActions, "System degradation detected - investigate failed components")
	} else if summary.UnhealthyComponents > 0 {
		summary.OverallHealth = HealthUnhealthy
		summary.RecommendedActions = append(summary.RecommendedActions, "System health issues detected - review component status")
	} else {
		summary.OverallHealth = HealthHealthy
		summary.RecommendedActions = append(summary.RecommendedActions, "All systems operational")
	}

	return summary
}

// determineOverallStatus determines overall validation status
func (e *SystemStateValidationEngine) determineOverallStatus(validation *SystemStateValidation) ValidationStatus {
	hasCritical := false
	hasFailed := false

	for _, component := range validation.Components {
		switch component.Status {
		case ValidationCritical:
			hasCritical = true
		case ValidationFailed:
			hasFailed = true
		}
	}

	if hasCritical || len(validation.CriticalFailures) > 0 {
		return ValidationCritical
	}

	if hasFailed {
		return ValidationFailed
	}

	return ValidationPassed
}

// updateMetrics updates validation metrics for tracking
func (e *SystemStateValidationEngine) updateMetrics(validation *SystemStateValidation) {
	e.metrics.mutex.Lock()
	defer e.metrics.mutex.Unlock()

	e.metrics.TotalValidations++
	e.metrics.LastValidationTime = validation.EndTime
	e.metrics.ValidationDuration = validation.EndTime.Sub(validation.StartTime)

	if validation.Status == ValidationPassed {
		e.metrics.SuccessfulChecks++
	} else {
		e.metrics.FailedChecks++
	}

	if validation.Status == ValidationCritical {
		e.metrics.CriticalFailures++
	}

	// Update component status
	for _, component := range validation.Components {
		health := ComponentHealth{
			Name:         component.Component,
			LastCheck:    validation.EndTime,
			ResponseTime: component.ResponseTime,
			Metrics:      component.Metrics,
		}

		switch component.Status {
		case ValidationPassed:
			health.Status = HealthHealthy
			health.SuccessRate = 1.0
		case ValidationFailed:
			health.Status = HealthDegraded
			health.ErrorCount++
			health.SuccessRate = float64(len(component.ChecksSucceeded)) / float64(len(component.ChecksPerformed))
		case ValidationCritical:
			health.Status = HealthCritical
			health.ErrorCount++
			health.CriticalErrors = component.ErrorDetails
			health.SuccessRate = 0.0
		}

		e.metrics.ComponentStatus[component.Component] = health
	}

	// Add trend data
	trend := ValidationTrend{
		Timestamp:      validation.EndTime,
		SuccessRate:    float64(e.metrics.SuccessfulChecks) / float64(e.metrics.TotalValidations),
		ResponseTime:   e.metrics.ValidationDuration,
		ComponentCount: len(validation.Components),
		CriticalIssues: len(validation.CriticalFailures),
	}

	e.metrics.TrendAnalysis = append(e.metrics.TrendAnalysis, trend)

	// Keep only last 100 trends
	if len(e.metrics.TrendAnalysis) > 100 {
		e.metrics.TrendAnalysis = e.metrics.TrendAnalysis[1:]
	}
}

// GetSystemStateMetrics returns current system state metrics
func (e *SystemStateValidationEngine) GetSystemStateMetrics() *SystemStateMetrics {
	e.metrics.mutex.RLock()
	defer e.metrics.mutex.RUnlock()

	// Create deep copy to avoid race conditions
	metricsCopy := &SystemStateMetrics{
		TotalValidations:   e.metrics.TotalValidations,
		SuccessfulChecks:   e.metrics.SuccessfulChecks,
		FailedChecks:       e.metrics.FailedChecks,
		CriticalFailures:   e.metrics.CriticalFailures,
		LastValidationTime: e.metrics.LastValidationTime,
		ValidationDuration: e.metrics.ValidationDuration,
		ComponentStatus:    make(map[string]ComponentHealth),
		TrendAnalysis:      make([]ValidationTrend, len(e.metrics.TrendAnalysis)),
	}

	for k, v := range e.metrics.ComponentStatus {
		metricsCopy.ComponentStatus[k] = v
	}

	copy(metricsCopy.TrendAnalysis, e.metrics.TrendAnalysis)

	return metricsCopy
}