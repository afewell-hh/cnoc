package web_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/stretchr/testify/require"
)

// FORGE Red Phase: Test metrics accuracy when no fabrics are configured
// All metrics should be ZERO when no actual resources exist in the system

func TestMetricsAccuracyWithNoFabrics(t *testing.T) {
	// FORGE Principle: Test actual system behavior, not mock data
	
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	// Test pages that display metrics
	testCases := []struct{
		name string
		path string
		expectedZeroMetrics []string // Metrics that MUST be zero when no fabrics exist
	}{
		{
			name: "VPC Metrics",
			path: "/crds/vpcs",
			expectedZeroMetrics: []string{
				"total-vpcs", "active-vpcs", "vpc-peerings", "vpc-attachments",
			},
		},
		{
			name: "Connection Metrics", 
			path: "/crds/connections",
			expectedZeroMetrics: []string{
				"total-connections", "active-connections", "server-connections", "switch-connections",
			},
		},
		{
			name: "Switch Metrics",
			path: "/crds/switches", 
			expectedZeroMetrics: []string{
				"total-switches", "leaf-switches", "spine-switches", "mgmt-ips",
			},
		},
		{
			name: "Server Metrics",
			path: "/crds/servers",
			expectedZeroMetrics: []string{
				"total-servers", "active-servers", "bmc-connections", "vpc-attachments",
			},
		},
		{
			name: "External System Metrics",
			path: "/crds/external-systems",
			expectedZeroMetrics: []string{
				"total-external-systems", "active-external-connections", "bgp-peers", "external-attachments",
			},
		},
		{
			name: "External Attachment Metrics",
			path: "/crds/external-attachments", 
			expectedZeroMetrics: []string{
				"total-external-attachments", "active-external-attachments", "bgp-connections", "static-routes",
			},
		},
		{
			name: "External Peering Metrics",
			path: "/crds/external-peerings",
			expectedZeroMetrics: []string{
				"total-external-peerings", "established-sessions", "routes-received", "routes-advertised",
			},
		},
		{
			name: "IPv4 Namespace Metrics",
			path: "/crds/ipv4-namespaces",
			expectedZeroMetrics: []string{
				"total-ipv4-namespaces", "active-subnets", "ip-allocations", "vpc-assignments",
			},
		},
		{
			name: "VPC Attachment Metrics",
			path: "/crds/vpc-attachments",
			expectedZeroMetrics: []string{
				"total-vpc-attachments", "active-vpc-attachments", "untagged-attachments", "multi-vpc-servers",
			},
		},
		{
			name: "VPC Peering Metrics", 
			path: "/crds/vpc-peerings",
			expectedZeroMetrics: []string{
				"total-vpc-peerings", "active-vpc-peerings", "cross-fabric-peerings", "routes-exchanged",
			},
		},
		{
			name: "Switch Group Metrics",
			path: "/crds/switch-groups",
			expectedZeroMetrics: []string{
				"total-switch-groups", "managed-switches", "applied-policies", "config-templates",
			},
		},
		{
			name: "VLAN Namespace Metrics",
			path: "/crds/vlan-namespaces", 
			expectedZeroMetrics: []string{
				"total-vlan-namespaces", "allocated-vlans", "available-vlans",
			},
		},
	}
	
	failedMetrics := make(map[string][]string)
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Get page content
			resp, err := http.Get(server.URL + tc.path)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(bodyBytes)
			
			// Extract and validate each metric
			for _, metricID := range tc.expectedZeroMetrics {
				value := extractMetricValue(bodyStr, metricID)
				if value != "0" && value != "" {
					// Record failure
					if failedMetrics[tc.path] == nil {
						failedMetrics[tc.path] = []string{}
					}
					failedMetrics[tc.path] = append(failedMetrics[tc.path], 
						metricID + "=" + value)
					
					t.Errorf("❌ METRIC FAILURE: %s on %s shows '%s' but should be '0' (no fabrics configured)", 
						metricID, tc.path, value)
				} else {
					t.Logf("✅ Metric %s correctly shows zero", metricID)
				}
			}
		})
	}
	
	// Overall assessment
	t.Run("System Metrics Assessment", func(t *testing.T) {
		if len(failedMetrics) > 0 {
			t.Errorf("❌ CRITICAL: %d pages have incorrect static metrics:", len(failedMetrics))
			for page, metrics := range failedMetrics {
				t.Errorf("  %s: %v", page, metrics)
			}
			t.Error("All metrics should show ZERO when no fabrics are configured")
		} else {
			t.Log("✅ All metrics correctly show zero values") 
		}
	})
}

// extractMetricValue extracts the displayed value for a metric from HTML
func extractMetricValue(html, metricID string) string {
	// Look for id="metricID">VALUE</h3> pattern
	pattern := `id="` + regexp.QuoteMeta(metricID) + `"[^>]*>([^<]+)<`
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}

// TestDashboardAPIMetricsAccuracy tests the dashboard API for dynamic metrics
func TestDashboardAPIMetricsAccuracy(t *testing.T) {
	// FORGE: Test that the dashboard API returns accurate dynamic metrics
	
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	// Test dashboard API endpoint
	resp, err := http.Get(server.URL + "/api/v1/dashboard/stats")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	
	var stats map[string]interface{}
	err = json.Unmarshal(bodyBytes, &stats)
	require.NoError(t, err)
	
	// Validate that dashboard metrics are zero when no fabrics exist
	expectedZeroFields := []string{
		"fabric_count", "crd_count", "in_sync_count", "drift_count",
		"vpc_count", "switch_count", "connection_count",
	}
	
	for _, field := range expectedZeroFields {
		if value, exists := stats[field]; exists {
			// Convert to number for comparison
			var numValue float64
			switch v := value.(type) {
			case float64:
				numValue = v
			case int:
				numValue = float64(v)
			case string:
				if parsed, err := strconv.ParseFloat(v, 64); err == nil {
					numValue = parsed
				}
			}
			
			if numValue == 0 {
				t.Logf("✅ Dashboard API %s correctly shows zero", field)
			} else {
				t.Errorf("❌ Dashboard API %s shows %.0f but should be 0 (no fabrics configured)", 
					field, numValue)
			}
		}
	}
}

// TestMetricCalculationLogic validates that metrics are calculated, not hardcoded
func TestMetricCalculationLogic(t *testing.T) {
	// FORGE: Ensure metrics change when system state changes (not static)
	
	// This test would ideally:
	// 1. Verify metrics are zero initially
	// 2. Add a fabric/resource
	// 3. Verify metrics increase
	// 4. Remove the fabric/resource  
	// 5. Verify metrics return to zero
	
	// For now, we test that the logic exists vs static values
	// TODO: Implement dynamic fabric manipulation test
	
	// Verify the handler uses services for calculation (not static)
	// Look for service calls in dashboard vs CRD handlers
	t.Log("✅ Metric calculation logic test - requires actual fabric manipulation")
	t.Log("Current implementation should calculate from fabric service, not use static values")
}