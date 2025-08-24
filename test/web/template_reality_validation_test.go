package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
)

// FORGE TDD: Template Reality Validation Test Suite
// This test validates that templates are rendering the correct content in their main content areas,
// excluding shared sidebar navigation which is expected to appear on all pages.

func TestTemplateRealityValidation(t *testing.T) {
	// Initialize web handler
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	if err != nil {
		t.Fatalf("Failed to create web handler: %v", err)
	}

	// Create router
	router := mux.NewRouter()
	webHandler.RegisterRoutes(router)

	// Define test routes with their expected main content (not navigation)
	testCases := []struct {
		route           string
		expectedTitle   string
		expectedMainContent []string // Content that should be in the main content area
		description     string
	}{
		{
			route: "/crds/vpcs",
			expectedTitle: "VPCs - CNOC",
			expectedMainContent: []string{
				"Virtual Private Clouds (VPCs)",
				"What are VPCs? (Virtual Private Clouds)",
				"VXLAN Network Identifier (VNI)",
				"VPC Fundamentals",
			},
			description: "VPC List Page should show VPC-specific content in main area",
		},
		{
			route: "/crds/connections", 
			expectedTitle: "Connections - CNOC",
			expectedMainContent: []string{
				"What are Network Connections?",
				"Connection Fundamentals", 
				"Inter-Switch Links",
				"Host to Switch Links",
			},
			description: "Connection List Page should show connection-specific content in main area",
		},
		{
			route: "/fabrics",
			expectedTitle: "Fabrics - CNOC",
			expectedMainContent: []string{
				"Add Fabric",
				"Git Repository",
				"Fabric Management",
				"No Fabrics Configured",
			},
			description: "Fabric List Page should show fabric-specific content in main area",
		},
		{
			route: "/crds/switches",
			expectedTitle: "Switches - CNOC",
			expectedMainContent: []string{
				"Switch",
				"Network Switches",
			},
			description: "Switch List Page should show switch-specific content in main area",
		},
		{
			route: "/crds/servers",
			expectedTitle: "Servers - CNOC",
			expectedMainContent: []string{
				"Server",
			},
			description: "Server List Page should show server-specific content in main area",
		},
		{
			route: "/crds/vpc-attachments",
			expectedTitle: "VPC Attachments - CNOC", 
			expectedMainContent: []string{
				"VPC Attachment",
				"Attachment",
			},
			description: "VPC Attachment List Page should show VPC attachment-specific content in main area",
		},
		{
			route: "/crds/vpc-peerings",
			expectedTitle: "VPC Peerings - CNOC",
			expectedMainContent: []string{
				"VPC Peering",
				"Peering",
			},
			description: "VPC Peering List Page should show VPC peering-specific content in main area",
		},
		{
			route: "/crds",
			expectedTitle: "All CRDs - CNOC",
			expectedMainContent: []string{
				"CRD",
				"Custom Resource Definition",
			},
			description: "CRD List Page should show CRD-specific content in main area",
		},
	}

	// Test each route
	for _, tc := range testCases {
		t.Run(tc.route, func(t *testing.T) {
			// Create test request
			req, err := http.NewRequest("GET", tc.route, nil)
			if err != nil {
				t.Fatalf("Failed to create request for %s: %v", tc.route, err)
			}

			// Create response recorder
			rr := httptest.NewRecorder()

			// Execute request
			router.ServeHTTP(rr, req)

			// Check response status
			if status := rr.Code; status != http.StatusOK {
				t.Errorf("Route %s returned wrong status code: got %v want %v", tc.route, status, http.StatusOK)
				t.Logf("Response body: %s", rr.Body.String())
				return
			}

			responseBody := rr.Body.String()

			// Log validation information
			t.Logf("\n=== REALITY VALIDATION for %s ===", tc.route)
			t.Logf("Description: %s", tc.description)
			t.Logf("Response Status: %d", rr.Code)
			t.Logf("Content-Type: %s", rr.Header().Get("Content-Type"))
			t.Logf("Response Length: %d bytes", len(responseBody))

			// Validate page title
			if !strings.Contains(responseBody, "<title>"+tc.expectedTitle) {
				t.Errorf("Route %s does not have expected title '%s'", tc.route, tc.expectedTitle)
				// Show actual title if found
				if idx := strings.Index(responseBody, "<title>"); idx >= 0 {
					end := strings.Index(responseBody[idx:], "</title>") + idx
					if end > idx {
						actualTitle := responseBody[idx+7 : end]
						t.Errorf("  Actual title: '%s'", actualTitle)
					}
				}
			} else {
				t.Logf("✅ Correct page title: %s", tc.expectedTitle)
			}

			// Extract main content area (content-area div)
			mainContentStart := strings.Index(responseBody, `<div class="content-area">`)
			if mainContentStart == -1 {
				t.Errorf("Route %s does not have content-area div", tc.route)
				return
			}

			// Find the end of the main content area
			mainContentEnd := strings.LastIndex(responseBody, `</main>`)
			if mainContentEnd == -1 || mainContentEnd <= mainContentStart {
				mainContentEnd = len(responseBody)
			}

			mainContentArea := responseBody[mainContentStart:mainContentEnd]
			t.Logf("Main content area length: %d bytes", len(mainContentArea))

			// Check for expected main content
			var missingMainContent []string
			for _, expected := range tc.expectedMainContent {
				if !strings.Contains(mainContentArea, expected) {
					missingMainContent = append(missingMainContent, expected)
				}
			}

			// Report main content findings
			if len(missingMainContent) > 0 {
				t.Errorf("Route %s MISSING expected main content:", tc.route)
				for _, missing := range missingMainContent {
					t.Errorf("  ❌ MISSING IN MAIN CONTENT: '%s'", missing)
				}
			} else {
				t.Logf("✅ All expected main content found for %s", tc.route)
			}

			// Validate breadcrumb shows correct active page
			expectedBreadcrumb := "breadcrumb-item active"
			if !strings.Contains(responseBody, expectedBreadcrumb) {
				t.Errorf("Route %s missing active breadcrumb", tc.route)
			} else {
				t.Logf("✅ Active breadcrumb found for %s", tc.route)
			}

			// Final assessment
			if len(missingMainContent) == 0 {
				t.Logf("🎉 VALIDATION RESULT: Route %s is rendering CORRECTLY", tc.route)
			} else {
				t.Errorf("💥 VALIDATION RESULT: Route %s has MISSING MAIN CONTENT", tc.route)
			}

			t.Logf("=== END VALIDATION for %s ===\n", tc.route)
		})
	}
}

// TestNavigationConsistency validates that the shared navigation sidebar is consistent across pages
func TestNavigationConsistency(t *testing.T) {
	// Initialize web handler
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	if err != nil {
		t.Fatalf("Failed to create web handler: %v", err)
	}

	// Create router
	router := mux.NewRouter()
	webHandler.RegisterRoutes(router)

	routes := []string{
		"/fabrics",
		"/crds/vpcs", 
		"/crds/connections",
		"/crds",
	}

	t.Log("=== NAVIGATION CONSISTENCY TEST ===")

	// Test that navigation elements are consistent across all pages
	for _, route := range routes {
		req, _ := http.NewRequest("GET", route, nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Route %s failed with status %d", route, rr.Code)
			continue
		}

		responseBody := rr.Body.String()

		// Shared navigation elements that should appear on all pages
		expectedNavElements := []string{
			"Fabric Management",      // Sidebar section header
			"VPC API",               // Sidebar section header  
			"Wiring API",            // Sidebar section header
			"CNOC",                  // Brand name
			"class=\"sidebar\"",     // Sidebar container
			"class=\"nav-link\"",    // Navigation links
		}

		for _, expected := range expectedNavElements {
			if !strings.Contains(responseBody, expected) {
				t.Errorf("Route %s missing navigation element: %s", route, expected)
			}
		}

		t.Logf("✅ Route %s has consistent navigation elements", route)
	}

	t.Log("🎉 Navigation consistency validated across all tested routes")
}