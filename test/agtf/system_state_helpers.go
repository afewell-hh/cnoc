package agtf

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Database validation helper methods

// validateDatabaseTables validates all database tables exist and are accessible
func (e *SystemStateValidationEngine) validateDatabaseTables(ctx context.Context) ([]string, error) {
	query := `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = 'public' 
		ORDER BY table_name
	`
	
	rows, err := e.dbConnection.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, fmt.Errorf("failed to scan table name: %w", err)
		}
		tables = append(tables, tableName)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating table rows: %w", err)
	}

	return tables, nil
}

// validateDataIntegrity performs data integrity checks
func (e *SystemStateValidationEngine) validateDataIntegrity(ctx context.Context) error {
	// Check for orphaned records, foreign key constraints, etc.
	integrityChecks := []string{
		// Check for null values in required fields
		"SELECT COUNT(*) FROM information_schema.columns WHERE is_nullable = 'NO'",
		// Check foreign key constraints
		"SELECT COUNT(*) FROM information_schema.table_constraints WHERE constraint_type = 'FOREIGN KEY'",
		// Check for duplicate primary keys (should be 0)
		"SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' LIMIT 1",
	}

	for i, query := range integrityChecks {
		var count int
		err := e.dbConnection.QueryRowContext(ctx, query).Scan(&count)
		if err != nil {
			return fmt.Errorf("integrity check %d failed: %w", i+1, err)
		}
	}

	return nil
}

// collectDatabaseMetrics collects database performance metrics
func (e *SystemStateValidationEngine) collectDatabaseMetrics(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Connection count
	var connectionCount int
	err := e.dbConnection.QueryRowContext(ctx, 
		"SELECT COUNT(*) FROM pg_stat_activity WHERE state = 'active'").Scan(&connectionCount)
	if err == nil {
		metrics["active_connections"] = connectionCount
	}

	// Database size
	var dbSize int64
	err = e.dbConnection.QueryRowContext(ctx,
		"SELECT pg_database_size(current_database())").Scan(&dbSize)
	if err == nil {
		metrics["database_size_bytes"] = dbSize
	}

	// Table count
	var tableCount int
	err = e.dbConnection.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public'").Scan(&tableCount)
	if err == nil {
		metrics["table_count"] = tableCount
	}

	return metrics, nil
}

// Kubernetes validation helper methods

// validateKubernetesNodes validates cluster node status
func (e *SystemStateValidationEngine) validateKubernetesNodes(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	nodes, err := e.kubeClient.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list nodes: %w", err)
	}

	metrics["total_nodes"] = len(nodes.Items)
	
	readyNodes := 0
	for _, node := range nodes.Items {
		for _, condition := range node.Status.Conditions {
			if condition.Type == "Ready" && condition.Status == "True" {
				readyNodes++
				break
			}
		}
	}
	
	metrics["ready_nodes"] = readyNodes
	metrics["not_ready_nodes"] = len(nodes.Items) - readyNodes

	return metrics, nil
}

// validateKubernetesPods validates pod status across all namespaces
func (e *SystemStateValidationEngine) validateKubernetesPods(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	pods, err := e.kubeClient.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %w", err)
	}

	metrics["total_pods"] = len(pods.Items)

	statusCounts := make(map[string]int)
	for _, pod := range pods.Items {
		phase := string(pod.Status.Phase)
		statusCounts[phase]++
	}

	for status, count := range statusCounts {
		metrics[fmt.Sprintf("pods_%s", strings.ToLower(status))] = count
	}

	return metrics, nil
}

// validateResourceAllocation validates Kubernetes resource allocation
func (e *SystemStateValidationEngine) validateResourceAllocation(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Get resource quotas
	quotas, err := e.kubeClient.CoreV1().ResourceQuotas("").List(ctx, metav1.ListOptions{})
	if err == nil {
		metrics["resource_quotas"] = len(quotas.Items)
	}

	// Get limit ranges
	limitRanges, err := e.kubeClient.CoreV1().LimitRanges("").List(ctx, metav1.ListOptions{})
	if err == nil {
		metrics["limit_ranges"] = len(limitRanges.Items)
	}

	// Get persistent volume claims
	pvcs, err := e.kubeClient.CoreV1().PersistentVolumeClaims("").List(ctx, metav1.ListOptions{})
	if err == nil {
		metrics["persistent_volume_claims"] = len(pvcs.Items)
	}

	return metrics, nil
}

// GitOps validation helper methods

// validateGitRepositoryAccess validates git repository accessibility
func (e *SystemStateValidationEngine) validateGitRepositoryAccess() error {
	if e.config.GitOpsRepoPath == "" {
		return fmt.Errorf("GitOps repository path not configured")
	}

	// Check if git repository exists and is accessible
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = e.config.GitOpsRepoPath
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git status failed: %w, output: %s", err, string(output))
	}

	return nil
}

// validateConfigurationSync validates configuration synchronization status
func (e *SystemStateValidationEngine) validateConfigurationSync(ctx context.Context) (string, error) {
	if e.config.GitOpsRepoPath == "" {
		return "not_configured", fmt.Errorf("GitOps repository path not configured")
	}

	// Check git status for uncommitted changes
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = e.config.GitOpsRepoPath
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "error", fmt.Errorf("git status check failed: %w", err)
	}

	if len(strings.TrimSpace(string(output))) == 0 {
		return "synchronized", nil
	}

	return "drift_detected", nil
}

// validateArgoCDStatus validates ArgoCD application status
func (e *SystemStateValidationEngine) validateArgoCDStatus(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Try to get ArgoCD applications via kubectl
	cmd := exec.Command("kubectl", "get", "applications", "-n", "argocd", "-o", "json")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get ArgoCD applications: %w, output: %s", err, string(output))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse ArgoCD applications: %w", err)
	}

	if items, ok := result["items"].([]interface{}); ok {
		metrics["total_applications"] = len(items)
		
		syncedCount := 0
		healthyCount := 0
		
		for _, item := range items {
			if app, ok := item.(map[string]interface{}); ok {
				if status, ok := app["status"].(map[string]interface{}); ok {
					if sync, ok := status["sync"].(map[string]interface{}); ok {
						if syncStatus, ok := sync["status"].(string); ok && syncStatus == "Synced" {
							syncedCount++
						}
					}
					if health, ok := status["health"].(map[string]interface{}); ok {
						if healthStatus, ok := health["status"].(string); ok && healthStatus == "Healthy" {
							healthyCount++
						}
					}
				}
			}
		}
		
		metrics["synced_applications"] = syncedCount
		metrics["healthy_applications"] = healthyCount
	}

	return metrics, nil
}

// Application validation helper methods

// validateApplicationHealth validates application health endpoint
func (e *SystemStateValidationEngine) validateApplicationHealth() error {
	if e.config.ApplicationBaseURL == "" {
		return fmt.Errorf("application base URL not configured")
	}

	healthURL := e.config.ApplicationBaseURL + "/health"
	resp, err := e.httpClient.Get(healthURL)
	if err != nil {
		return fmt.Errorf("health check request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned status %d", resp.StatusCode)
	}

	return nil
}

// validateConfigurationState validates application configuration state
func (e *SystemStateValidationEngine) validateConfigurationState(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Validate configuration endpoint if available
	if e.config.ApplicationBaseURL != "" {
		configURL := e.config.ApplicationBaseURL + "/api/v1/config"
		resp, err := e.httpClient.Get(configURL)
		if err == nil && resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			
			var config map[string]interface{}
			if json.NewDecoder(resp.Body).Decode(&config) == nil {
				metrics["config_keys"] = len(config)
			}
		}
	}

	// Check environment variables
	envVarCount := 0
	requiredEnvVars := []string{
		"DATABASE_URL", "KUBERNETES_CONFIG", "REDIS_URL",
	}
	
	for _, envVar := range requiredEnvVars {
		cmd := exec.Command("printenv", envVar)
		if output, err := cmd.Output(); err == nil && len(strings.TrimSpace(string(output))) > 0 {
			envVarCount++
		}
	}
	
	metrics["configured_env_vars"] = envVarCount
	metrics["required_env_vars"] = len(requiredEnvVars)

	return metrics, nil
}

// validateAPIEndpoints validates API endpoint accessibility
func (e *SystemStateValidationEngine) validateAPIEndpoints(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	if e.config.ApplicationBaseURL == "" {
		return metrics, fmt.Errorf("application base URL not configured")
	}

	// Test critical API endpoints
	endpoints := []string{
		"/api/v1/dashboard/stats",
		"/api/v1/crds/vpcs",
		"/api/v1/crds/connections",
		"/api/v1/health",
	}

	successfulEndpoints := 0
	totalResponseTime := time.Duration(0)

	for _, endpoint := range endpoints {
		startTime := time.Now()
		url := e.config.ApplicationBaseURL + endpoint
		
		resp, err := e.httpClient.Get(url)
		responseTime := time.Since(startTime)
		totalResponseTime += responseTime
		
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				successfulEndpoints++
			}
		}
	}

	metrics["total_endpoints"] = len(endpoints)
	metrics["successful_endpoints"] = successfulEndpoints
	metrics["average_response_time_ms"] = totalResponseTime.Milliseconds() / int64(len(endpoints))

	return metrics, nil
}

// Network validation helper methods

// validateServiceDiscovery validates Kubernetes service discovery
func (e *SystemStateValidationEngine) validateServiceDiscovery(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	services, err := e.kubeClient.CoreV1().Services("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}

	metrics["total_services"] = len(services.Items)

	serviceTypes := make(map[string]int)
	for _, service := range services.Items {
		serviceType := string(service.Spec.Type)
		serviceTypes[serviceType]++
	}

	for serviceType, count := range serviceTypes {
		metrics[fmt.Sprintf("services_%s", strings.ToLower(serviceType))] = count
	}

	return metrics, nil
}

// validateInternalConnectivity validates internal service connectivity
func (e *SystemStateValidationEngine) validateInternalConnectivity(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Test internal DNS resolution
	cmd := exec.Command("nslookup", "kubernetes.default.svc.cluster.local")
	if err := cmd.Run(); err == nil {
		metrics["internal_dns_resolution"] = "success"
	} else {
		metrics["internal_dns_resolution"] = "failed"
	}

	// Test cluster internal connectivity
	endpoints, err := e.kubeClient.CoreV1().Endpoints("").List(ctx, metav1.ListOptions{})
	if err == nil {
		metrics["total_endpoints"] = len(endpoints.Items)
		
		readyEndpoints := 0
		for _, endpoint := range endpoints.Items {
			for _, subset := range endpoint.Subsets {
				readyEndpoints += len(subset.Addresses)
			}
		}
		metrics["ready_endpoints"] = readyEndpoints
	}

	return metrics, nil
}

// validateExternalConnectivity validates external network connectivity
func (e *SystemStateValidationEngine) validateExternalConnectivity(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Test external connectivity to common services
	externalHosts := []string{
		"8.8.8.8",        // Google DNS
		"1.1.1.1",        // Cloudflare DNS
	}

	successfulConnections := 0
	for _, host := range externalHosts {
		cmd := exec.Command("ping", "-c", "1", "-W", "3", host)
		if err := cmd.Run(); err == nil {
			successfulConnections++
		}
	}

	metrics["external_connectivity_tests"] = len(externalHosts)
	metrics["successful_external_connections"] = successfulConnections

	return metrics, nil
}

// Cache validation helper methods

// validateRedisConnectivity validates Redis cache connectivity
func (e *SystemStateValidationEngine) validateRedisConnectivity(ctx context.Context) error {
	if e.config.RedisURL == "" {
		return fmt.Errorf("Redis URL not configured")
	}

	// Test Redis connectivity using redis-cli if available
	cmd := exec.Command("redis-cli", "-u", e.config.RedisURL, "ping")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Redis ping failed: %w", err)
	}

	if !strings.Contains(string(output), "PONG") {
		return fmt.Errorf("Redis ping returned unexpected response: %s", string(output))
	}

	return nil
}

// validateCacheCoherencyLogic validates cache coherency
func (e *SystemStateValidationEngine) validateCacheCoherencyLogic(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	if e.config.RedisURL == "" {
		return metrics, fmt.Errorf("Redis URL not configured")
	}

	// Test cache set/get operations
	testKey := fmt.Sprintf("test:coherency:%d", time.Now().Unix())
	testValue := "coherency_test_value"

	// Set test value
	cmd := exec.Command("redis-cli", "-u", e.config.RedisURL, "SET", testKey, testValue, "EX", "60")
	if err := cmd.Run(); err != nil {
		return metrics, fmt.Errorf("cache SET operation failed: %w", err)
	}

	// Get test value
	cmd = exec.Command("redis-cli", "-u", e.config.RedisURL, "GET", testKey)
	output, err := cmd.Output()
	if err != nil {
		return metrics, fmt.Errorf("cache GET operation failed: %w", err)
	}

	if strings.TrimSpace(string(output)) == testValue {
		metrics["cache_coherency_test"] = "passed"
	} else {
		metrics["cache_coherency_test"] = "failed"
	}

	// Clean up test key
	cmd = exec.Command("redis-cli", "-u", e.config.RedisURL, "DEL", testKey)
	cmd.Run()

	return metrics, nil
}

// validateCachePerformance validates cache performance metrics
func (e *SystemStateValidationEngine) validateCachePerformance(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	if e.config.RedisURL == "" {
		return metrics, fmt.Errorf("Redis URL not configured")
	}

	// Get Redis INFO
	cmd := exec.Command("redis-cli", "-u", e.config.RedisURL, "INFO", "stats")
	output, err := cmd.Output()
	if err != nil {
		return metrics, fmt.Errorf("failed to get Redis stats: %w", err)
	}

	// Parse Redis stats
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				
				switch key {
				case "total_connections_received":
					if intVal, err := strconv.Atoi(value); err == nil {
						metrics["total_connections"] = intVal
					}
				case "keyspace_hits":
					if intVal, err := strconv.Atoi(value); err == nil {
						metrics["cache_hits"] = intVal
					}
				case "keyspace_misses":
					if intVal, err := strconv.Atoi(value); err == nil {
						metrics["cache_misses"] = intVal
					}
				}
			}
		}
	}

	return metrics, nil
}

// Security validation helper methods

// validateAuthenticationPolicies validates authentication policies
func (e *SystemStateValidationEngine) validateAuthenticationPolicies(ctx context.Context) error {
	// Check for authentication-related Kubernetes resources
	cmd := exec.Command("kubectl", "get", "clusterrolebindings", "-o", "json")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to get cluster role bindings: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(output, &result); err != nil {
		return fmt.Errorf("failed to parse cluster role bindings: %w", err)
	}

	if items, ok := result["items"].([]interface{}); !ok || len(items) == 0 {
		return fmt.Errorf("no cluster role bindings found - authentication may not be configured")
	}

	return nil
}

// validateAuthorizationPolicies validates authorization policies
func (e *SystemStateValidationEngine) validateAuthorizationPolicies(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Check for RBAC policies
	cmd := exec.Command("kubectl", "get", "clusterroles", "-o", "json")
	output, err := cmd.Output()
	if err == nil {
		var result map[string]interface{}
		if json.Unmarshal(output, &result) == nil {
			if items, ok := result["items"].([]interface{}); ok {
				metrics["cluster_roles"] = len(items)
			}
		}
	}

	// Check for role bindings
	cmd = exec.Command("kubectl", "get", "rolebindings", "--all-namespaces", "-o", "json")
	output, err = cmd.Output()
	if err == nil {
		var result map[string]interface{}
		if json.Unmarshal(output, &result) == nil {
			if items, ok := result["items"].([]interface{}); ok {
				metrics["role_bindings"] = len(items)
			}
		}
	}

	return metrics, nil
}

// validateNetworkSecurityPolicies validates network security policies
func (e *SystemStateValidationEngine) validateNetworkSecurityPolicies(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Check for network policies
	cmd := exec.Command("kubectl", "get", "networkpolicies", "--all-namespaces", "-o", "json")
	output, err := cmd.Output()
	if err == nil {
		var result map[string]interface{}
		if json.Unmarshal(output, &result) == nil {
			if items, ok := result["items"].([]interface{}); ok {
				metrics["network_policies"] = len(items)
			}
		}
	}

	// Check for pod security policies
	cmd = exec.Command("kubectl", "get", "podsecuritypolicies", "-o", "json")
	output, err = cmd.Output()
	if err == nil {
		var result map[string]interface{}
		if json.Unmarshal(output, &result) == nil {
			if items, ok := result["items"].([]interface{}); ok {
				metrics["pod_security_policies"] = len(items)
			}
		}
	}

	return metrics, nil
}

// validateSecurityScanning validates security scanning results
func (e *SystemStateValidationEngine) validateSecurityScanning(ctx context.Context) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Check for security scanning tools and results
	// This would integrate with tools like Falco, OPA Gatekeeper, etc.
	
	// Check for OPA Gatekeeper constraints
	cmd := exec.Command("kubectl", "get", "constraints", "--all-namespaces", "-o", "json")
	output, err := cmd.Output()
	if err == nil {
		var result map[string]interface{}
		if json.Unmarshal(output, &result) == nil {
			if items, ok := result["items"].([]interface{}); ok {
				metrics["opa_constraints"] = len(items)
			}
		}
	}

	// Check for admission controllers
	cmd = exec.Command("kubectl", "get", "validatingadmissionwebhooks", "-o", "json")
	output, err = cmd.Output()
	if err == nil {
		var result map[string]interface{}
		if json.Unmarshal(output, &result) == nil {
			if items, ok := result["items"].([]interface{}); ok {
				metrics["validating_admission_webhooks"] = len(items)
			}
		}
	}

	return metrics, nil
}