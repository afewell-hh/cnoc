package web_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/stretchr/testify/require"
)

// ComprehensiveGUIAudit - AGTF Bulletproof Testing with Builder/Breaker methodology
// This test suite implements zero-tolerance policy for GUI failures
func TestComprehensiveGUIAudit(t *testing.T) {
	// AGTF Builder Phase: Set up comprehensive test infrastructure
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "🚨 CRITICAL: Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	// COMPREHENSIVE CRD PAGE TEST MATRIX
	crdTestMatrix := []struct{
		name              string
		path              string
		requiredElements  []string
		forbiddenElements []string
		expectedTitle     string
		minContentSize    int
		criticalFields    []string
		templateName      string
	}{
		{
			name: "VPC List Page",
			path: "/crds/vpcs", 
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				`<!DOCTYPE html>`,
				`</html>`,
				"VPC",
				"Virtual Private Cloud",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
				"navbar-expand-lg", // Old template fallback indicator
			},
			expectedTitle: "VPCs - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"VPCs", "Stats"},
			templateName: "vpc_list",
		},
		{
			name: "Connections List Page",
			path: "/crds/connections",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"Connection",
				"Layer",
			},
			forbiddenElements: []string{
				"template:",
				"executing", 
				"can't evaluate field",
			},
			expectedTitle: "Connections - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"Connections", "Stats"},
			templateName: "connection_list",
		},
		{
			name: "Switches List Page", 
			path: "/crds/switches",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"Switch",
				"Network",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
			},
			expectedTitle: "Switches - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"Switches", "Stats"},
			templateName: "switch_list",
		},
		{
			name: "Servers List Page",
			path: "/crds/servers", 
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"Server",
				"Host",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
			},
			expectedTitle: "Servers - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"Servers", "Stats"},
			templateName: "servers_list",
		},
		{
			name: "External Systems Page",
			path: "/crds/external-systems",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"External",
				"System",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
			},
			expectedTitle: "External Systems - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"ExternalSystems", "Stats"},
			templateName: "external_systems_list",
		},
		{
			name: "External Attachments Page",
			path: "/crds/external-attachments",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"Attachment", 
				"External",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
			},
			expectedTitle: "External Attachments - CNOC", 
			minContentSize: 8000,
			criticalFields: []string{"ExternalAttachments", "Stats"},
			templateName: "external_attachments_list",
		},
		{
			name: "External Peerings Page",
			path: "/crds/external-peerings",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"Peering",
				"BGP",
			},
			forbiddenElements: []string{
				"template:",
				"executing", 
				"can't evaluate field",
			},
			expectedTitle: "External Peerings - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"ExternalPeerings", "Stats"},
			templateName: "external_peerings_list",
		},
		{
			name: "IPv4 Namespaces Page",
			path: "/crds/ipv4-namespaces",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"IPv4",
				"Namespace",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
			},
			expectedTitle: "IPv4 Namespaces - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"IPv4Namespaces", "Stats"},
			templateName: "ipv4_namespaces_list",
		},
		{
			name: "VPC Attachments Page",
			path: "/crds/vpc-attachments",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"VPC",
				"Attachment",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
			},
			expectedTitle: "VPC Attachments - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"VPCAttachments", "Stats"},
			templateName: "vpc_attachments_list",
		},
		{
			name: "VPC Peerings Page",
			path: "/crds/vpc-peerings",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"VPC", 
				"Peering",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
			},
			expectedTitle: "VPC Peerings - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"VPCPeerings", "Stats"},
			templateName: "vpc_peerings_list",
		},
		{
			name: "Switch Groups Page",
			path: "/crds/switch-groups",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"Switch",
				"Group",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
				// Removed SwitchCount - it should be present in rendered content
			},
			expectedTitle: "Switch Groups - CNOC",
			minContentSize: 8000,
			criticalFields: []string{"SwitchGroups", "Stats"},
			templateName: "switch_groups_list",
		},
		{
			name: "VLAN Namespaces Page", 
			path: "/crds/vlan-namespaces",
			requiredElements: []string{
				`<nav class="sidebar"`,
				`<main class="main-content"`,
				"VLAN",
				"Namespace",
			},
			forbiddenElements: []string{
				"template:",
				"executing",
				"can't evaluate field",
				// Removed AllocatedCount - it should be present in rendered content
			},
			expectedTitle: "VLAN Namespaces - CNOC", 
			minContentSize: 8000,
			criticalFields: []string{"VLANNamespaces", "Stats"},
			templateName: "vlan_namespaces_list",
		},
	}
	
	// AGTF Breaker Phase: Execute comprehensive testing
	var totalFailures int
	var criticalFailures int
	var templateFailures int
	var structuralFailures int
	
	for _, test := range crdTestMatrix {
		t.Run("AGTF_AUDIT_"+test.name, func(t *testing.T) {
			// Make HTTP request
			resp, err := http.Get(server.URL + test.path)
			require.NoError(t, err, "🚨 HTTP request failed for %s", test.path)
			defer resp.Body.Close()
			
			// Read response
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err, "🚨 Failed to read response for %s", test.path)
			bodyStr := string(bodyBytes)
			
			// CRITICAL TEST 1: HTTP Status
			if resp.StatusCode != http.StatusOK {
				criticalFailures++
				totalFailures++
				t.Errorf("❌ CRITICAL: %s returned status %d", test.path, resp.StatusCode)
			}
			
			// CRITICAL TEST 2: Complete HTML Structure
			hasCompleteHTML := strings.HasPrefix(bodyStr, "<!DOCTYPE html>") && 
							 strings.HasSuffix(strings.TrimSpace(bodyStr), "</html>")
			if !hasCompleteHTML {
				structuralFailures++
				totalFailures++
				t.Errorf("❌ STRUCTURAL FAILURE: %s has incomplete HTML", test.path)
				t.Logf("Starts with: %s", bodyStr[:min(100, len(bodyStr))])
				t.Logf("Ends with: %s", bodyStr[max(0, len(bodyStr)-100):])
			}
			
			// CRITICAL TEST 3: Required Elements Present
			for _, element := range test.requiredElements {
				if !strings.Contains(bodyStr, element) {
					criticalFailures++
					totalFailures++
					t.Errorf("❌ CRITICAL: %s missing required element: %s", test.path, element)
				}
			}
			
			// CRITICAL TEST 4: Forbidden Elements Absent
			for _, element := range test.forbiddenElements {
				if strings.Contains(bodyStr, element) {
					templateFailures++
					totalFailures++
					t.Errorf("❌ TEMPLATE FAILURE: %s contains forbidden element: %s", test.path, element)
				}
			}
			
			// CRITICAL TEST 5: Content Size
			if len(bodyBytes) < test.minContentSize {
				structuralFailures++
				totalFailures++
				t.Errorf("❌ SIZE FAILURE: %s too small (%d bytes < %d)", 
					test.path, len(bodyBytes), test.minContentSize)
			}
			
			// CRITICAL TEST 6: Title Check
			if test.expectedTitle != "" {
				if !strings.Contains(bodyStr, test.expectedTitle) {
					totalFailures++
					t.Errorf("⚠️  TITLE MISSING: %s doesn't contain expected title: %s", 
						test.path, test.expectedTitle)
				}
			}
			
			// SUCCESS REPORTING
			if resp.StatusCode == http.StatusOK && hasCompleteHTML && len(bodyBytes) >= test.minContentSize {
				t.Logf("✅ BASIC STRUCTURE: %s passed basic tests", test.path)
			}
		})
	}
	
	// COMPREHENSIVE SYSTEM ASSESSMENT
	t.Run("AGTF_COMPREHENSIVE_ASSESSMENT", func(t *testing.T) {
		if totalFailures == 0 {
			t.Log("🏆 PERFECT SCORE: All CRD pages passed comprehensive audit")
		} else {
			t.Errorf("🚨 SYSTEM FAILURE SUMMARY:")
			t.Errorf("   Total Failures: %d", totalFailures)
			t.Errorf("   Critical Failures: %d", criticalFailures)
			t.Errorf("   Template Failures: %d", templateFailures)
			t.Errorf("   Structural Failures: %d", structuralFailures)
			t.Error("💀 GUI SYSTEM REQUIRES IMMEDIATE FIXES")
		}
	})
}

// TestTemplateFieldValidation - Specific tests for template field issues
func TestTemplateFieldValidation(t *testing.T) {
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	// Test specific templates that are failing
	problematicPages := []struct{
		path string
		expectedError string
		templateName string
	}{
		{
			path: "/crds/switch-groups",
			expectedError: "SwitchCount",
			templateName: "switch_groups_list",
		},
		{
			path: "/crds/vlan-namespaces", 
			expectedError: "AllocatedCount",
			templateName: "vlan_namespaces_list",
		},
	}
	
	for _, page := range problematicPages {
		t.Run("Field_Validation_"+page.templateName, func(t *testing.T) {
			resp, err := http.Get(server.URL + page.path)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(bodyBytes)
			
			// Check if the expected error field appears in content (should NOT)
			if strings.Contains(bodyStr, page.expectedError) && 
			   strings.Contains(bodyStr, "can't evaluate field") {
				t.Errorf("❌ TEMPLATE ERROR: %s still has field evaluation error for %s", 
					page.path, page.expectedError)
			}
			
			// Check if sidebar is present (should be)
			hasSidebar := strings.Contains(bodyStr, `<nav class="sidebar"`)
			hasMainContent := strings.Contains(bodyStr, `<main class="main-content"`)
			
			if !hasSidebar {
				t.Errorf("❌ MISSING SIDEBAR: %s doesn't have sidebar navigation", page.path)
			}
			if !hasMainContent {
				t.Errorf("❌ MISSING CONTENT: %s doesn't have main content area", page.path)
			}
			
			if hasSidebar && hasMainContent {
				t.Logf("✅ STRUCTURE OK: %s has proper page structure", page.path)
			}
		})
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}