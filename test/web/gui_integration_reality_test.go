package web_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/require"
)

// GUI Integration Reality Test - FORGE TDD Evidence-Based Validation
//
// PURPOSE: Catch REAL GUI routing and rendering issues that functional tests miss
// METHODOLOGY: Test actual user interaction flows and validate complete rendering chains
//
// CRITICAL ISSUES THIS TEST DETECTS:
// 1. Route → Template mapping errors (clicking /fabrics renders VPC template)
// 2. Badge count vs actual page content inconsistencies  
// 3. Template rendering errors and fallbacks
// 4. Navigation flow breakage
// 5. Content validation against expected data structures

// RouteTemplateMapping represents the expected route-to-template mapping
type RouteTemplateMapping struct {
	Route              string
	HandlerMethod      string  
	ExpectedTemplate   string
	ExpectedTitle      string
	ExpectedPageType   string   // "fabric", "crd", "dashboard"
	RequiredElements   []string // Must be present in rendered HTML
	ForbiddenElements  []string // Must NOT be present in rendered HTML
	BadgeField         string   // Field name that should have badge count
	ContentValidation  func(string, *testing.T) bool // Custom validation function
}

// BadgeCountDiscrepancy tracks inconsistencies between badges and actual page content
type BadgeCountDiscrepancy struct {
	Route           string
	BadgeCount      int
	ActualContent   int
	DiscrepancyType string // "over_reported", "under_reported", "not_found"
	Evidence        string // HTML evidence of the issue
}

// TemplateRenderingError tracks template selection and rendering issues  
type TemplateRenderingError struct {
	Route            string
	ExpectedTemplate string
	ActualTemplate   string  // Detected from HTML content analysis
	ErrorType        string  // "wrong_template", "rendering_error", "fallback_used"
	Evidence         string  // HTML evidence of the issue
}

func TestGUIIntegrationReality_RouteTemplateValidation(t *testing.T) {
	// FORGE TDD Setup - Create real server with full routing
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler for reality testing")

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Route Template Reality Mapping - Based on actual handler analysis
	routeValidations := []RouteTemplateMapping{
		{
			Route:            "/fabrics",
			HandlerMethod:    "HandleFabricList",
			ExpectedTemplate: "fabric_list",
			ExpectedTitle:    "Fabrics",
			ExpectedPageType: "fabric",
			RequiredElements: []string{
				`<h3><i class="mdi mdi-server-network"></i> Fabric Management</h3>`,
				`Add Fabric`,
				`Git Repository`,
				`Sync Status`,
				`Drift Status`,
			},
			ForbiddenElements: []string{
				`Virtual Private Cloud`,  // This should NOT appear on fabric page
				`VPC`,                   // VPC content indicates wrong template
				`<th>VPC ID</th>`,      // VPC table headers
				`vpc-attachments`,       // VPC-specific navigation
				`crds/vpcs`,            // VPC-specific links
			},
			BadgeField: "fabric_count",
			ContentValidation: func(body string, t *testing.T) bool {
				// Fabric page should have fabric-specific elements
				hasCorrectHeader := strings.Contains(body, "Fabric Management")
				hasAddButton := strings.Contains(body, "Add Fabric")
				hasNoVPCContent := !strings.Contains(body, "Virtual Private Cloud")
				
				if !hasCorrectHeader {
					t.Errorf("REALITY CHECK FAILED: /fabrics missing 'Fabric Management' header")
				}
				if !hasAddButton {
					t.Errorf("REALITY CHECK FAILED: /fabrics missing 'Add Fabric' button")
				}
				if !hasNoVPCContent {
					t.Errorf("REALITY CHECK FAILED: /fabrics contains VPC content (wrong template rendered)")
				}
				
				return hasCorrectHeader && hasAddButton && hasNoVPCContent
			},
		},
		{
			Route:            "/crds/vpcs",
			HandlerMethod:    "HandleVPCList", 
			ExpectedTemplate: "vpcs_list",
			ExpectedTitle:    "VPCs",
			ExpectedPageType: "crd",
			RequiredElements: []string{
				`Virtual Private Cloud`,
				`<li class="breadcrumb-item active" aria-current="page">VPCs</li>`,
				`CRD`,
				`VPC`,
			},
			ForbiddenElements: []string{
				`Fabric Management`,     // Should NOT appear on VPC page
				`Add Fabric`,           // Fabric-specific buttons
				`Git Repository`,       // Fabric-specific columns
				`Sync Status`,          // Fabric-specific status
			},
			BadgeField: "vpc_count",
			ContentValidation: func(body string, t *testing.T) bool {
				// VPC page should have VPC-specific elements
				hasVPCContent := strings.Contains(body, "Virtual Private Cloud")
				hasBreadcrumbs := strings.Contains(body, `<li class="breadcrumb-item active" aria-current="page">VPCs</li>`)
				hasNoFabricContent := !strings.Contains(body, "Fabric Management")
				
				if !hasVPCContent {
					t.Errorf("REALITY CHECK FAILED: /crds/vpcs missing VPC content")
				}
				if !hasBreadcrumbs {
					t.Errorf("REALITY CHECK FAILED: /crds/vpcs missing correct breadcrumbs")
				}
				if !hasNoFabricContent {
					t.Errorf("REALITY CHECK FAILED: /crds/vpcs contains Fabric content (wrong template rendered)")
				}
				
				return hasVPCContent && hasBreadcrumbs && hasNoFabricContent
			},
		},
		{
			Route:            "/crds/connections",
			HandlerMethod:    "HandleConnectionList",
			ExpectedTemplate: "connection_list", 
			ExpectedTitle:    "Connections",
			ExpectedPageType: "crd",
			RequiredElements: []string{
				`Connection`,
				`Layer`,
				`breadcrumb`,
			},
			ForbiddenElements: []string{
				`Fabric Management`,
				`Add Fabric`,
				`Virtual Private Cloud`,
			},
			BadgeField: "connection_count",
		},
		{
			Route:            "/crds/switches", 
			HandlerMethod:    "HandleSwitchList",
			ExpectedTemplate: "switch_list",
			ExpectedTitle:    "Switches",
			ExpectedPageType: "crd",
			RequiredElements: []string{
				`Switch`,
				`breadcrumb`,
			},
			ForbiddenElements: []string{
				`Fabric Management`,
				`Virtual Private Cloud`,
			},
			BadgeField: "switch_count",
		},
		{
			Route:            "/crds/external-systems",
			HandlerMethod:    "HandleExternalSystemList",
			ExpectedTemplate: "external_systems_list",
			ExpectedTitle:    "External Systems", 
			ExpectedPageType: "crd",
			RequiredElements: []string{
				`External System`,
				`breadcrumb`,
			},
			ForbiddenElements: []string{
				`Fabric Management`,
				`Virtual Private Cloud`,
			},
			BadgeField: "external_system_count",
		},
		{
			Route:            "/crds/external-attachments",
			HandlerMethod:    "HandleExternalAttachmentList",
			ExpectedTemplate: "external_attachments_list", 
			ExpectedTitle:    "External Attachments",
			ExpectedPageType: "crd",
			RequiredElements: []string{
				`External Attachment`,
				`breadcrumb`,
			},
			ForbiddenElements: []string{
				`Fabric Management`,
				`Virtual Private Cloud`,
			},
			BadgeField: "external_attachment_count",
		},
		{
			Route:            "/crds/external-peerings",
			HandlerMethod:    "HandleExternalPeeringList",
			ExpectedTemplate: "external_peerings_list",
			ExpectedTitle:    "External Peerings",
			ExpectedPageType: "crd", 
			RequiredElements: []string{
				`External Peering`,
				`breadcrumb`,
			},
			ForbiddenElements: []string{
				`Fabric Management`,
				`Virtual Private Cloud`,
			},
			BadgeField: "external_peering_count",
		},
		{
			Route:            "/crds/ipv4-namespaces",
			HandlerMethod:    "HandleIPv4NamespaceList",
			ExpectedTemplate: "ipv4_namespaces_list",
			ExpectedTitle:    "IPv4 Namespaces",
			ExpectedPageType: "crd",
			RequiredElements: []string{
				`IPv4 Namespace`,
				`breadcrumb`,
			},
			ForbiddenElements: []string{
				`Fabric Management`,
				`Virtual Private Cloud`,
			},
			BadgeField: "ipv4_namespace_count", 
		},
	}

	var templateErrors []TemplateRenderingError
	var badgeDiscrepancies []BadgeCountDiscrepancy
	var routeFailures []string

	t.Logf("🔍 REALITY CHECK: Testing %d critical route-template mappings", len(routeValidations))

	// Get API stats for badge comparison
	statsResp, err := http.Get(server.URL + "/api/v1/stats")
	require.NoError(t, err, "Failed to get stats API")
	
	statsBody, err := io.ReadAll(statsResp.Body)
	require.NoError(t, err, "Failed to read stats response")
	statsResp.Body.Close()
	
	var stats map[string]interface{}
	err = json.Unmarshal(statsBody, &stats)
	require.NoError(t, err, "Failed to parse stats JSON")

	for _, validation := range routeValidations {
		t.Run(fmt.Sprintf("RouteReality_%s", validation.Route), func(t *testing.T) {
			// Get the actual page
			resp, err := http.Get(server.URL + validation.Route)
			require.NoError(t, err, fmt.Sprintf("Failed to GET %s", validation.Route))
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err, fmt.Sprintf("Failed to read response body for %s", validation.Route))
			resp.Body.Close()
			
			bodyStr := string(body)
			
			// CRITICAL: Validate response is not an error page
			require.Equal(t, http.StatusOK, resp.StatusCode, 
				fmt.Sprintf("Route %s returned error status %d", validation.Route, resp.StatusCode))
			
			require.NotContains(t, bodyStr, "Template Error", 
				fmt.Sprintf("Route %s returned template error page", validation.Route))
			
			// CRITICAL: Validate correct template is rendered (not wrong template)
			templateError := validateCorrectTemplate(validation, bodyStr)
			if templateError != nil {
				templateErrors = append(templateErrors, *templateError)
				t.Errorf("WRONG TEMPLATE DETECTED: %s", templateError.Evidence)
			}
			
			// CRITICAL: Validate required elements are present
			for _, required := range validation.RequiredElements {
				require.Contains(t, bodyStr, required, 
					fmt.Sprintf("REQUIRED ELEMENT MISSING: %s not found in %s response", required, validation.Route))
			}
			
			// CRITICAL: Validate forbidden elements are NOT present  
			for _, forbidden := range validation.ForbiddenElements {
				require.NotContains(t, bodyStr, forbidden,
					fmt.Sprintf("FORBIDDEN ELEMENT FOUND: %s found in %s (wrong template rendered)", forbidden, validation.Route))
			}
			
			// CRITICAL: Custom validation
			if validation.ContentValidation != nil {
				isValid := validation.ContentValidation(bodyStr, t)
				require.True(t, isValid, fmt.Sprintf("Custom validation failed for %s", validation.Route))
			}
			
			// CRITICAL: Badge count consistency check
			if validation.BadgeField != "" {
				badgeDiscrepancy := validateBadgeConsistency(validation, bodyStr, stats, t)
				if badgeDiscrepancy != nil {
					badgeDiscrepancies = append(badgeDiscrepancies, *badgeDiscrepancy)
					t.Errorf("BADGE COUNT INCONSISTENCY: %s", badgeDiscrepancy.Evidence)
				}
			}
		})
	}

	// Generate comprehensive reality check report
	generateRealityCheckReport(t, templateErrors, badgeDiscrepancies, routeFailures)
}

func TestGUIIntegrationReality_NavigationFlowConsistency(t *testing.T) {
	// FORGE TDD Setup
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Navigation Flow Reality Tests - Test actual clicking through UI
	navigationFlows := []struct {
		name           string
		startRoute     string
		clickPattern   string
		expectedRoute  string
		expectedTitle  string
		shouldContain  []string
		shouldNotContain []string
	}{
		{
			name:           "Dashboard to Fabrics Navigation",
			startRoute:     "/",
			clickPattern:   "Fabrics",
			expectedRoute:  "/fabrics", 
			expectedTitle:  "Fabrics",
			shouldContain:  []string{"Fabric Management", "Add Fabric"},
			shouldNotContain: []string{"Virtual Private Cloud", "VPC"},
		},
		{
			name:           "Dashboard to VPCs Navigation", 
			startRoute:     "/",
			clickPattern:   "VPCs",
			expectedRoute:  "/crds/vpcs",
			expectedTitle:  "VPCs",
			shouldContain:  []string{"Virtual Private Cloud", "VPC"},
			shouldNotContain: []string{"Fabric Management", "Add Fabric"},
		},
		{
			name:           "Sidebar Navigation Consistency",
			startRoute:     "/crds/vpcs",
			clickPattern:   "Connections",
			expectedRoute:  "/crds/connections", 
			expectedTitle:  "Connections",
			shouldContain:  []string{"Connection", "Layer"},
			shouldNotContain: []string{"Virtual Private Cloud", "Fabric Management"},
		},
	}

	for _, flow := range navigationFlows {
		t.Run(flow.name, func(t *testing.T) {
			// Get start page
			startResp, err := http.Get(server.URL + flow.startRoute)
			require.NoError(t, err)
			
			startBody, err := io.ReadAll(startResp.Body)
			require.NoError(t, err)
			startResp.Body.Close()
			
			startBodyStr := string(startBody)
			
			// Validate navigation link exists on start page
			require.Contains(t, startBodyStr, flow.clickPattern, 
				fmt.Sprintf("Navigation link '%s' not found on %s", flow.clickPattern, flow.startRoute))
			
			// Extract the actual href for the navigation link
			linkHref := extractNavigationHref(startBodyStr, flow.clickPattern)
			require.NotEmpty(t, linkHref, 
				fmt.Sprintf("Could not extract href for navigation '%s'", flow.clickPattern))
			
			// Follow the navigation link
			targetResp, err := http.Get(server.URL + linkHref)
			require.NoError(t, err)
			
			targetBody, err := io.ReadAll(targetResp.Body)
			require.NoError(t, err)
			targetResp.Body.Close()
			
			targetBodyStr := string(targetBody)
			
			// Validate we reached the expected destination
			require.Equal(t, http.StatusOK, targetResp.StatusCode)
			
			// Validate expected content is present
			for _, expected := range flow.shouldContain {
				require.Contains(t, targetBodyStr, expected,
					fmt.Sprintf("Expected content '%s' not found after navigating to %s", expected, linkHref))
			}
			
			// Validate unexpected content is NOT present
			for _, unexpected := range flow.shouldNotContain {
				require.NotContains(t, targetBodyStr, unexpected,
					fmt.Sprintf("Unexpected content '%s' found after navigating to %s (wrong template?)", unexpected, linkHref))
			}
		})
	}
}

func TestGUIIntegrationReality_BadgeContentConsistency(t *testing.T) {
	// FORGE TDD Setup
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Badge Content Reality Checks - Detect hardcoded vs actual data mismatches
	badgeContentTests := []struct {
		route         string
		badgeName     string
		pageContent   string
		countSelector string  // How to count items on the page
		tolerance     int     // Acceptable difference
	}{
		{
			route:         "/crds/external-systems",
			badgeName:     "External Systems", 
			pageContent:   "external system",
			countSelector: `<tr.*?>.*?external.*?system.*?</tr>`,
			tolerance:     0,
		},
		{
			route:         "/crds/external-attachments",
			badgeName:     "External Attachments",
			pageContent:   "external attachment", 
			countSelector: `<tr.*?>.*?external.*?attachment.*?</tr>`,
			tolerance:     0,
		},
		{
			route:         "/crds/external-peerings",
			badgeName:     "External Peerings",
			pageContent:   "external peering",
			countSelector: `<tr.*?>.*?external.*?peering.*?</tr>`,
			tolerance:     0,
		},
		{
			route:         "/crds/ipv4-namespaces", 
			badgeName:     "IPv4 Namespaces",
			pageContent:   "ipv4 namespace",
			countSelector: `<tr.*?>.*?ipv4.*?namespace.*?</tr>`,
			tolerance:     0,
		},
	}

	// Get sidebar badge counts from dashboard
	dashResp, err := http.Get(server.URL + "/")
	require.NoError(t, err)
	
	dashBody, err := io.ReadAll(dashResp.Body)
	require.NoError(t, err)
	dashResp.Body.Close()
	
	dashBodyStr := string(dashBody)

	var badgeInconsistencies []string

	for _, test := range badgeContentTests {
		t.Run(fmt.Sprintf("BadgeConsistency_%s", test.route), func(t *testing.T) {
			// Extract badge count from dashboard
			badgeCount := extractBadgeCount(dashBodyStr, test.badgeName)
			
			// Get actual page content
			pageResp, err := http.Get(server.URL + test.route)
			require.NoError(t, err)
			
			pageBody, err := io.ReadAll(pageResp.Body)
			require.NoError(t, err)
			pageResp.Body.Close()
			
			pageBodyStr := string(pageBody)
			
			// Count actual items on the page
			actualCount := countPageItems(pageBodyStr, test.countSelector)
			
			// CRITICAL: Check for "No records found" vs positive badge count
			hasNoRecords := strings.Contains(pageBodyStr, "No records found") || 
			              strings.Contains(pageBodyStr, "no items found") ||
			              strings.Contains(pageBodyStr, "empty")
			
			if badgeCount > 0 && hasNoRecords {
				inconsistency := fmt.Sprintf("BADGE LIES: %s badge shows %d items but page shows 'No records found'", 
					test.badgeName, badgeCount)
				badgeInconsistencies = append(badgeInconsistencies, inconsistency)
				t.Errorf("REALITY CHECK FAILED: %s", inconsistency)
			}
			
			if badgeCount == 0 && !hasNoRecords && actualCount > 0 {
				inconsistency := fmt.Sprintf("BADGE UNDERREPORT: %s badge shows 0 but page has %d actual items", 
					test.badgeName, actualCount)
				badgeInconsistencies = append(badgeInconsistencies, inconsistency)
				t.Errorf("REALITY CHECK FAILED: %s", inconsistency)
			}
			
			// Check for reasonable consistency (within tolerance)
			difference := abs(badgeCount - actualCount)
			if difference > test.tolerance {
				inconsistency := fmt.Sprintf("BADGE MISMATCH: %s badge shows %d but page has %d items (difference: %d, tolerance: %d)",
					test.badgeName, badgeCount, actualCount, difference, test.tolerance)
				badgeInconsistencies = append(badgeInconsistencies, inconsistency)
				t.Errorf("REALITY CHECK FAILED: %s", inconsistency)
			}
			
			t.Logf("✅ BADGE REALITY: %s - Badge: %d, Actual: %d, Diff: %d", 
				test.badgeName, badgeCount, actualCount, difference)
		})
	}
	
	if len(badgeInconsistencies) > 0 {
		t.Errorf("BADGE INCONSISTENCY SUMMARY:\n%s", strings.Join(badgeInconsistencies, "\n"))
	}
}

// Helper Functions for Reality Validation

func validateCorrectTemplate(validation RouteTemplateMapping, bodyStr string) *TemplateRenderingError {
	// Analyze HTML content to detect which template was actually rendered
	var detectedTemplate string
	var errorType string
	var evidence string
	
	// Check for template-specific markers
	if strings.Contains(bodyStr, "Fabric Management") {
		detectedTemplate = "fabric_list"
	} else if strings.Contains(bodyStr, "Virtual Private Cloud") {
		detectedTemplate = "vpcs_list" 
	} else if strings.Contains(bodyStr, "Template Error") {
		detectedTemplate = "error_fallback"
		errorType = "rendering_error"
		evidence = "Page shows template error fallback"
	}
	
	// If we can't detect template, look for template system errors
	if detectedTemplate == "" && strings.Contains(bodyStr, "can't evaluate field") {
		detectedTemplate = "unknown_with_errors"
		errorType = "rendering_error" 
		evidence = "Page contains template evaluation errors"
	}
	
	if detectedTemplate != "" && detectedTemplate != validation.ExpectedTemplate {
		if errorType == "" {
			errorType = "wrong_template"
		}
		if evidence == "" {
			evidence = fmt.Sprintf("Route %s expected template '%s' but got '%s'", 
				validation.Route, validation.ExpectedTemplate, detectedTemplate)
		}
		
		return &TemplateRenderingError{
			Route:            validation.Route,
			ExpectedTemplate: validation.ExpectedTemplate,
			ActualTemplate:   detectedTemplate,
			ErrorType:        errorType,
			Evidence:         evidence,
		}
	}
	
	return nil
}

func validateBadgeConsistency(validation RouteTemplateMapping, bodyStr string, stats map[string]interface{}, t *testing.T) *BadgeCountDiscrepancy {
	// Extract badge count from stats
	var badgeCount int
	if statsValue, exists := stats[validation.BadgeField]; exists {
		if count, ok := statsValue.(float64); ok {
			badgeCount = int(count)
		}
	}
	
	// Count actual content on the page
	actualCount := countPageItems(bodyStr, `<tr.*?>.*?</tr>`) // Simple row count
	
	// Check for "no records" messages
	hasNoRecords := strings.Contains(bodyStr, "No records found") || 
	               strings.Contains(bodyStr, "no items found")
	
	var discrepancyType string
	var evidence string
	
	if badgeCount > 0 && hasNoRecords {
		discrepancyType = "over_reported"
		evidence = fmt.Sprintf("Badge shows %d items but page displays 'No records found'", badgeCount)
	} else if badgeCount == 0 && actualCount > 0 {
		discrepancyType = "under_reported" 
		evidence = fmt.Sprintf("Badge shows 0 items but page has %d visible items", actualCount)
	} else if abs(badgeCount-actualCount) > 2 {
		discrepancyType = "count_mismatch"
		evidence = fmt.Sprintf("Badge shows %d items but page has %d items", badgeCount, actualCount)
	}
	
	if discrepancyType != "" {
		return &BadgeCountDiscrepancy{
			Route:           validation.Route,
			BadgeCount:      badgeCount,
			ActualContent:   actualCount,
			DiscrepancyType: discrepancyType,
			Evidence:        evidence,
		}
	}
	
	return nil
}

func extractNavigationHref(bodyStr, linkText string) string {
	// Use regex to find href attribute for navigation link containing linkText
	pattern := fmt.Sprintf(`<a[^>]*href="([^"]*)"[^>]*>.*?%s.*?</a>`, regexp.QuoteMeta(linkText))
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(bodyStr)
	
	if len(matches) > 1 {
		return matches[1]
	}
	
	return ""
}

func extractBadgeCount(bodyStr, badgeName string) int {
	// Find badge count in sidebar or navigation
	pattern := fmt.Sprintf(`%s.*?<span[^>]*badge[^>]*>(\d+)</span>`, regexp.QuoteMeta(badgeName))
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(bodyStr)
	
	if len(matches) > 1 {
		count, _ := strconv.Atoi(matches[1])
		return count
	}
	
	return 0
}

func countPageItems(bodyStr, selector string) int {
	re := regexp.MustCompile(selector)
	matches := re.FindAllString(bodyStr, -1)
	return len(matches)
}

func generateRealityCheckReport(t *testing.T, templateErrors []TemplateRenderingError, badgeDiscrepancies []BadgeCountDiscrepancy, routeFailures []string) {
	t.Logf("\n%s", strings.Repeat("=", 80))
	t.Logf("GUI INTEGRATION REALITY CHECK REPORT")
	t.Logf("%s", strings.Repeat("=", 80))
	
	if len(templateErrors) > 0 {
		t.Logf("\n🔴 TEMPLATE RENDERING ERRORS DETECTED (%d):", len(templateErrors))
		for i, err := range templateErrors {
			t.Logf("%d. %s", i+1, err.Evidence)
		}
	} else {
		t.Logf("\n✅ TEMPLATE RENDERING: All routes render correct templates")
	}
	
	if len(badgeDiscrepancies) > 0 {
		t.Logf("\n🔴 BADGE COUNT INCONSISTENCIES DETECTED (%d):", len(badgeDiscrepancies))
		for i, disc := range badgeDiscrepancies {
			t.Logf("%d. %s", i+1, disc.Evidence)
		}
	} else {
		t.Logf("\n✅ BADGE CONSISTENCY: All badge counts match actual page content")
	}
	
	if len(routeFailures) > 0 {
		t.Logf("\n🔴 ROUTE FAILURES DETECTED (%d):", len(routeFailures))
		for i, failure := range routeFailures {
			t.Logf("%d. %s", i+1, failure)
		}
	} else {
		t.Logf("\n✅ ROUTE INTEGRITY: All routes respond correctly")
	}
	
	t.Logf("\n%s", strings.Repeat("=", 80))
	
	// Summary scoring
	totalChecks := len(templateErrors) + len(badgeDiscrepancies) + len(routeFailures)
	if totalChecks == 0 {
		t.Logf("🎉 REALITY CHECK PASSED: GUI behaves exactly as expected")
	} else {
		t.Logf("❌ REALITY CHECK FAILED: %d issues detected that affect user experience", totalChecks)
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}