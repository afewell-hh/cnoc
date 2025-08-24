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

// FORGE TDD: Template Content Diagnostic Test Suite
// This test clearly identifies which template content is being rendered for each route
// to diagnose template rendering mix-ups and fallback issues.

func TestTemplateDiagnostic(t *testing.T) {
	// Initialize web handler
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	if err != nil {
		t.Fatalf("Failed to create web handler: %v", err)
	}

	// Create router
	router := mux.NewRouter()
	webHandler.RegisterRoutes(router)

	// Define test routes with their expected unique content identifiers
	testCases := []struct {
		route             string
		expectedContent   []string // Content that MUST be present
		forbiddenContent  []string // Content that should NOT be present
		description       string
	}{
		{
			route: "/crds/vpcs",
			expectedContent: []string{
				"Virtual Private Clouds (VPCs)",
				"What are VPCs? (Virtual Private Clouds)",
				"VXLAN Network Identifier (VNI)",
				"VPC Fundamentals",
				"Inter-VPC Communication",
				"breadcrumb-item active\" aria-current=\"page\">VPCs</li>",
			},
			forbiddenContent: []string{
				"Fabric Management",
				"Network Connections",
				"Connection Fundamentals", 
				"Inter-switch links",
				"Switch Groups",
			},
			description: "VPC List Page should show VPC-specific content",
		},
		{
			route: "/crds/connections",
			expectedContent: []string{
				"What are Network Connections?",
				"Connection Fundamentals",
				"Inter-Switch Links",
				"Host to Switch Links",
				"External Network Links",
				"breadcrumb-item active\" aria-current=\"page\">Connections</li>",
			},
			forbiddenContent: []string{
				"Fabric Management", 
				"Virtual Private Clouds (VPCs)",
				"VPC Fundamentals",
				"VXLAN Network Identifier (VNI)",
				"Switch Groups",
			},
			description: "Connection List Page should show connection-specific content",
		},
		{
			route: "/fabrics",
			expectedContent: []string{
				"Fabric Management",
				"Add Fabric",
				"Git Repository",
				"Sync Status",
				"CRD Count",
			},
			forbiddenContent: []string{
				"Virtual Private Clouds (VPCs)",
				"What are VPCs?",
				"Network Connections",
				"Connection Fundamentals",
				"VXLAN Network Identifier",
			},
			description: "Fabric List Page should show fabric-specific content",
		},
		{
			route: "/crds/switches",
			expectedContent: []string{
				"Switch",
				"Network Switches",
			},
			forbiddenContent: []string{
				"Fabric Management",
				"Virtual Private Clouds (VPCs)",
				"Network Connections",
				"Connection Fundamentals",
			},
			description: "Switch List Page should show switch-specific content",
		},
		{
			route: "/crds/servers",
			expectedContent: []string{
				"Server",
			},
			forbiddenContent: []string{
				"Fabric Management",
				"Virtual Private Clouds (VPCs)", 
				"Network Connections",
				"Connection Fundamentals",
			},
			description: "Server List Page should show server-specific content",
		},
		{
			route: "/crds/vpc-attachments", 
			expectedContent: []string{
				"VPC Attachment",
				"Attachment",
			},
			forbiddenContent: []string{
				"Fabric Management",
				"Network Connections", 
				"Connection Fundamentals",
			},
			description: "VPC Attachment List Page should show VPC attachment-specific content",
		},
		{
			route: "/crds/vpc-peerings",
			expectedContent: []string{
				"VPC Peering",
				"Peering",
			},
			forbiddenContent: []string{
				"Fabric Management",
				"Network Connections",
				"Connection Fundamentals",
			},
			description: "VPC Peering List Page should show VPC peering-specific content",
		},
		{
			route: "/crds",
			expectedContent: []string{
				"CRD",
				"Custom Resource Definition",
			},
			forbiddenContent: []string{
				"Fabric Management",
			},
			description: "CRD List Page should show CRD-specific content",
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

			// Log template debugging information
			t.Logf("\n=== DIAGNOSTIC for %s ===", tc.route)
			t.Logf("Description: %s", tc.description)
			t.Logf("Response Status: %d", rr.Code)
			t.Logf("Content-Type: %s", rr.Header().Get("Content-Type"))
			t.Logf("Response Length: %d bytes", len(responseBody))

			// Check for required content
			var missingContent []string
			for _, expected := range tc.expectedContent {
				if !strings.Contains(responseBody, expected) {
					missingContent = append(missingContent, expected)
				}
			}

			// Check for forbidden content
			var foundForbiddenContent []string
			for _, forbidden := range tc.forbiddenContent {
				if strings.Contains(responseBody, forbidden) {
					foundForbiddenContent = append(foundForbiddenContent, forbidden)
				}
			}

			// Report expected content findings
			if len(missingContent) > 0 {
				t.Errorf("Route %s MISSING expected content:", tc.route)
				for _, missing := range missingContent {
					t.Errorf("  ❌ MISSING: '%s'", missing)
				}
			} else {
				t.Logf("✅ All expected content found for %s", tc.route)
			}

			// Report forbidden content findings  
			if len(foundForbiddenContent) > 0 {
				t.Errorf("Route %s contains FORBIDDEN content (template mix-up detected):", tc.route)
				for _, forbidden := range foundForbiddenContent {
					t.Errorf("  ❌ FORBIDDEN CONTENT FOUND: '%s'", forbidden)
					// Show context around the forbidden content
					if idx := strings.Index(responseBody, forbidden); idx >= 0 {
						start := max(0, idx-50)
						end := min(len(responseBody), idx+len(forbidden)+50)
						t.Errorf("     Context: ...%s...", responseBody[start:end])
					}
				}
			} else {
				t.Logf("✅ No forbidden content found for %s", tc.route)
			}

			// Additional diagnostic: Check for template identifiers
			t.Logf("\n--- Template Diagnostic Details ---")
			if strings.Contains(responseBody, `<title>`) {
				if idx := strings.Index(responseBody, `<title>`); idx >= 0 {
					end := strings.Index(responseBody[idx:], `</title>`) + idx
					if end > idx {
						title := responseBody[idx+7 : end]
						t.Logf("Page Title: '%s'", title)
					}
				}
			}

			// Check breadcrumb for navigation context
			if strings.Contains(responseBody, `breadcrumb-item active`) {
				if idx := strings.Index(responseBody, `breadcrumb-item active`); idx >= 0 {
					start := max(0, idx-100)
					end := min(len(responseBody), idx+200)
					breadcrumbContext := responseBody[start:end]
					t.Logf("Breadcrumb Context: %s", strings.ReplaceAll(breadcrumbContext, "\n", " "))
				}
			}

			// Check for specific header content
			headerPatterns := []string{
				"<h1",
				"<h2", 
				"<h3",
				"card-header",
			}
			for _, pattern := range headerPatterns {
				if idx := strings.Index(responseBody, pattern); idx >= 0 {
					end := strings.Index(responseBody[idx:], ">") + idx
					if end > idx {
						nextCloseTag := strings.Index(responseBody[end:], "</")
						if nextCloseTag > 0 {
							headerContent := responseBody[end+1 : end+nextCloseTag]
							if len(strings.TrimSpace(headerContent)) > 0 && len(headerContent) < 200 {
								t.Logf("Header (%s): '%s'", pattern, strings.TrimSpace(headerContent))
							}
						}
					}
				}
			}

			// Final assessment
			if len(missingContent) == 0 && len(foundForbiddenContent) == 0 {
				t.Logf("🎉 DIAGNOSTIC RESULT: Route %s is rendering the CORRECT template content", tc.route)
			} else {
				t.Errorf("💥 DIAGNOSTIC RESULT: Route %s has TEMPLATE RENDERING ISSUES", tc.route)
				if len(foundForbiddenContent) > 0 {
					t.Errorf("   This suggests template fallback or incorrect template selection")
				}
				if len(missingContent) > 0 {
					t.Errorf("   Expected template content is not being rendered")
				}
			}

			t.Logf("=== END DIAGNOSTIC for %s ===\n", tc.route)
		})
	}
}

// TestCrossContaminationDetection specifically looks for content from one page appearing on another
func TestCrossContaminationDetection(t *testing.T) {
	// Initialize web handler
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	if err != nil {
		t.Fatalf("Failed to create web handler: %v", err)
	}

	// Create router
	router := mux.NewRouter()
	webHandler.RegisterRoutes(router)

	// Define unique signatures for each template
	templateSignatures := map[string][]string{
		"vpc_template": {
			"Virtual Private Clouds (VPCs)",
			"What are VPCs?",
			"VXLAN Network Identifier (VNI)",
		},
		"connection_template": {
			"What are Network Connections?",
			"Connection Fundamentals", 
			"Inter-Switch Links",
		},
		"fabric_template": {
			"Fabric Management",
			"Add Fabric",
		},
	}

	routes := []string{
		"/crds/vpcs",
		"/crds/connections", 
		"/fabrics",
		"/crds/switches",
		"/crds/servers",
	}

	// Check each route for contamination from other templates
	for _, route := range routes {
		t.Run("contamination_check_"+strings.ReplaceAll(route, "/", "_"), func(t *testing.T) {
			req, _ := http.NewRequest("GET", route, nil)
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Skipf("Route %s returned non-200 status: %d", route, rr.Code)
				return
			}

			responseBody := rr.Body.String()
			
			t.Logf("\n=== CROSS-CONTAMINATION CHECK for %s ===", route)
			
			contamination := false
			for templateName, signatures := range templateSignatures {
				foundCount := 0
				for _, signature := range signatures {
					if strings.Contains(responseBody, signature) {
						foundCount++
					}
				}
				
				if foundCount > 0 {
					t.Logf("Template signature '%s': %d/%d signatures found", templateName, foundCount, len(signatures))
					if foundCount == len(signatures) {
						t.Logf("  ✅ Complete template match for '%s'", templateName)
					} else if foundCount > 0 {
						t.Logf("  ⚠️  Partial template match for '%s' - possible contamination", templateName)
						contamination = true
					}
				}
			}
			
			if contamination {
				t.Errorf("❌ Route %s shows signs of template cross-contamination", route)
			} else {
				t.Logf("✅ Route %s appears clean of cross-contamination", route)
			}
			
			t.Logf("=== END CONTAMINATION CHECK for %s ===\n", route)
		})
	}
}

