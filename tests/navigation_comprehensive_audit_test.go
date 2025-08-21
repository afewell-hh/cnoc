package tests

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// NavigationAuditResult captures comprehensive navigation validation results
type NavigationAuditResult struct {
	Route                string
	StatusCode          int
	ResponseTime        time.Duration
	ContainsSidebar     bool
	ContainsContent     bool
	SidebarFullyRendered bool
	ContentFullyRendered bool
	NavigationWorking   bool
	BrokenComponents    []string
	TemplateErrors      []string
	Evidence            string
}

// ComprehensiveNavigationAudit tests EVERY navigation component end-to-end
func TestComprehensiveNavigationAudit(t *testing.T) {
	// FORGE requirement: Comprehensive evidence-based validation
	t.Log("🔍 FORGE Navigation Audit: Comprehensive end-to-end validation")

	// Initialize real web handler with metrics
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")

	// Create real router with all routes registered
	router := mux.NewRouter()
	webHandler.RegisterRoutes(router)

	// Create test server
	server := httptest.NewServer(router)
	defer server.Close()

	// Define ALL navigation routes based on sidebar template analysis
	navigationRoutes := []string{
		"/",                           // Dashboard Overview
		"/fabrics",                   // Fabrics
		"/crds/vpcs",                // VPCs
		"/crds/externals",           // External Systems (POTENTIAL MISMATCH)
		"/crds/external-systems",    // External Systems (CORRECT)
		"/crds/external-attachments",// External Attachments
		"/crds/external-peerings",   // External Peerings
		"/crds/ipv4-namespaces",     // IPv4 Namespaces
		"/crds/vpc-attachments",     // VPC Attachments
		"/crds/vpc-peerings",        // VPC Peerings
		"/crds/connections",         // Connections
		"/crds/switches",            // Switches
		"/crds/servers",             // Servers
		"/crds/switch-groups",       // Switch Groups
		"/crds/vlan-namespaces",     // VLAN Namespaces
		"/crds",                     // All CRDs
		"/crds/metadata",            // CRD Metadata (POTENTIAL ISSUE)
		"/health",                   // Health Status
		"/metrics",                  // Metrics
	}

	results := make([]NavigationAuditResult, 0, len(navigationRoutes))
	brokenPages := make([]string, 0)
	evidence := strings.Builder{}

	evidence.WriteString("=== COMPREHENSIVE NAVIGATION AUDIT EVIDENCE ===\n")
	evidence.WriteString(fmt.Sprintf("Audit started: %s\n", time.Now().Format(time.RFC3339)))
	evidence.WriteString(fmt.Sprintf("Total routes tested: %d\n\n", len(navigationRoutes)))

	// Test each route comprehensively
	for _, route := range navigationRoutes {
		t.Run(fmt.Sprintf("Route_%s", strings.ReplaceAll(route, "/", "_")), func(t *testing.T) {
			result := auditSingleRoute(t, server.URL, route)
			results = append(results, result)

			// Log detailed findings
			evidence.WriteString(fmt.Sprintf("ROUTE: %s\n", route))
			evidence.WriteString(fmt.Sprintf("  Status: %d\n", result.StatusCode))
			evidence.WriteString(fmt.Sprintf("  Response Time: %v\n", result.ResponseTime))
			evidence.WriteString(fmt.Sprintf("  Sidebar Present: %t\n", result.ContainsSidebar))
			evidence.WriteString(fmt.Sprintf("  Content Present: %t\n", result.ContainsContent))
			evidence.WriteString(fmt.Sprintf("  Navigation Working: %t\n", result.NavigationWorking))

			if len(result.BrokenComponents) > 0 {
				evidence.WriteString(fmt.Sprintf("  BROKEN COMPONENTS: %v\n", result.BrokenComponents))
				brokenPages = append(brokenPages, route)
			}

			if len(result.TemplateErrors) > 0 {
				evidence.WriteString(fmt.Sprintf("  TEMPLATE ERRORS: %v\n", result.TemplateErrors))
			}

			evidence.WriteString(fmt.Sprintf("  Evidence: %s\n\n", result.Evidence))

			// Critical assertions - these should all pass for proper navigation
			assert.Equal(t, http.StatusOK, result.StatusCode, "Route %s should return 200", route)
			assert.True(t, result.ContainsSidebar, "Route %s should contain sidebar", route)
			assert.True(t, result.ContainsContent, "Route %s should contain content", route)
			assert.True(t, result.NavigationWorking, "Route %s navigation should work", route)
			assert.Empty(t, result.BrokenComponents, "Route %s should have no broken components", route)
			assert.Empty(t, result.TemplateErrors, "Route %s should have no template errors", route)
		})
	}

	// Generate comprehensive audit report
	generateAuditReport(t, results, brokenPages, evidence.String())

	// Critical system-level assertions
	workingRoutes := 0
	for _, result := range results {
		if result.StatusCode == http.StatusOK && result.ContainsSidebar && result.ContainsContent {
			workingRoutes++
		}
	}

	successRate := float64(workingRoutes) / float64(len(results)) * 100
	t.Logf("📊 Navigation Success Rate: %.2f%% (%d/%d routes working)", successRate, workingRoutes, len(results))

	// FORGE evidence requirement: System must achieve >95% navigation success rate
	assert.Greater(t, successRate, 95.0, "Navigation system must achieve >95%% success rate")
	assert.Empty(t, brokenPages, "No pages should be broken")
}

// auditSingleRoute performs comprehensive validation of a single route
func auditSingleRoute(t *testing.T, serverURL, route string) NavigationAuditResult {
	start := time.Now()

	// Make HTTP request
	fullURL := serverURL + route
	resp, err := http.Get(fullURL)
	if err != nil {
		return NavigationAuditResult{
			Route:            route,
			StatusCode:       0,
			ResponseTime:     time.Since(start),
			BrokenComponents: []string{fmt.Sprintf("HTTP error: %v", err)},
		}
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return NavigationAuditResult{
			Route:            route,
			StatusCode:       resp.StatusCode,
			ResponseTime:     time.Since(start),
			BrokenComponents: []string{fmt.Sprintf("Body read error: %v", err)},
		}
	}

	htmlContent := string(body)
	result := NavigationAuditResult{
		Route:        route,
		StatusCode:   resp.StatusCode,
		ResponseTime: time.Since(start),
	}

	// Comprehensive template validation
	result.ContainsSidebar = validateSidebarPresence(htmlContent)
	result.ContainsContent = validateContentPresence(htmlContent)
	result.SidebarFullyRendered = validateSidebarRendering(htmlContent)
	result.ContentFullyRendered = validateContentRendering(htmlContent)
	result.NavigationWorking = validateNavigationFunctionality(htmlContent)
	result.BrokenComponents = identifyBrokenComponents(htmlContent)
	result.TemplateErrors = identifyTemplateErrors(htmlContent)

	// Generate evidence string
	result.Evidence = generateRouteEvidence(route, resp.StatusCode, len(htmlContent), 
		result.ContainsSidebar, result.ContainsContent)

	return result
}

// validateSidebarPresence checks if sidebar is actually present and rendered
func validateSidebarPresence(html string) bool {
	// Must contain actual sidebar HTML structure, not just CSS class
	sidebarChecks := []string{
		`<nav class="sidebar"`,
		`<div class="sidebar-header">`,
		`<a href="/" class="sidebar-brand">`,
		`<ul class="sidebar-nav">`,
		`<i class="bi bi-cloud-lightning"></i>`,
		"CNOC",
	}

	for _, check := range sidebarChecks {
		if !strings.Contains(html, check) {
			return false
		}
	}
	return true
}

// validateContentPresence checks if main content area is rendered
func validateContentPresence(html string) bool {
	// Must contain actual content area structure
	contentChecks := []string{
		`<main class="main-content"`,
		`<div class="content-area">`,
		`<div class="top-bar">`,
	}

	for _, check := range contentChecks {
		if !strings.Contains(html, check) {
			return false
		}
	}
	return true
}

// validateSidebarRendering checks if sidebar navigation links are properly rendered
func validateSidebarRendering(html string) bool {
	// Check for actual navigation sections from template
	expectedSections := []string{
		"Dashboard",
		"Fabric Management", 
		"VPC API",
		"Wiring API",
		"Power User Tools",
		"System",
	}

	for _, section := range expectedSections {
		if !strings.Contains(html, section) {
			return false
		}
	}

	// Check for critical navigation links
	criticalLinks := []string{
		`href="/fabrics"`,
		`href="/crds/vpcs"`,
		`href="/crds/connections"`,
		`href="/crds"`,
	}

	for _, link := range criticalLinks {
		if !strings.Contains(html, link) {
			return false
		}
	}

	return true
}

// validateContentRendering checks if page content is actually rendered
func validateContentRendering(html string) bool {
	// Content should not be empty - must contain actual rendered content
	// Check for Bootstrap grid system usage
	contentIndicators := []string{
		"<div", // Basic HTML structure
		"class=", // CSS classes present
	}

	contentSize := 0
	for _, indicator := range contentIndicators {
		contentSize += strings.Count(html, indicator)
	}

	// If we have very few HTML elements, content probably didn't render
	return contentSize > 10
}

// validateNavigationFunctionality checks if navigation actually works
func validateNavigationFunctionality(html string) bool {
	// Check for JavaScript that enables navigation
	functionalityChecks := []string{
		"sidebar-toggle",
		"addEventListener",
		"bootstrap.bundle.min.js",
	}

	for _, check := range functionalityChecks {
		if !strings.Contains(html, check) {
			return false
		}
	}
	return true
}

// identifyBrokenComponents finds specific broken components
func identifyBrokenComponents(html string) []string {
	broken := make([]string, 0)

	// Check for template rendering errors
	if strings.Contains(html, "{{") && strings.Contains(html, "}}") {
		broken = append(broken, "Unrendered template variables found")
	}

	// Check for broken links (href="#" or empty href)
	if strings.Contains(html, `href="#"`) {
		broken = append(broken, "Placeholder links found (href='#')")
	}

	// Check for missing CSS/JS resources
	if !strings.Contains(html, "bootstrap") {
		broken = append(broken, "Bootstrap CSS/JS not loaded")
	}

	// Check for error messages in HTML
	errorIndicators := []string{
		"404 Not Found",
		"500 Internal Server Error",
		"Template not found",
		"Error:",
		"panic:",
	}

	for _, indicator := range errorIndicators {
		if strings.Contains(html, indicator) {
			broken = append(broken, fmt.Sprintf("Error found: %s", indicator))
		}
	}

	return broken
}

// identifyTemplateErrors finds template rendering issues
func identifyTemplateErrors(html string) []string {
	errors := make([]string, 0)

	// Look for common Go template errors
	templateErrors := []string{
		"template: no template",
		"template: ... is an incomplete",
		"executing template",
		"undefined variable",
	}

	for _, errPattern := range templateErrors {
		if strings.Contains(html, errPattern) {
			errors = append(errors, fmt.Sprintf("Template error: %s", errPattern))
		}
	}

	// Look for unrendered template variables
	if strings.Contains(html, "{{") {
		errors = append(errors, "Unrendered template variables detected")
	}

	return errors
}

// generateRouteEvidence creates evidence string for audit trail
func generateRouteEvidence(route string, statusCode, contentLength int, hasSidebar, hasContent bool) string {
	return fmt.Sprintf("Route %s returned %d status, %d bytes content, sidebar=%t, content=%t", 
		route, statusCode, contentLength, hasSidebar, hasContent)
}

// generateAuditReport creates comprehensive audit report
func generateAuditReport(t *testing.T, results []NavigationAuditResult, brokenPages []string, evidence string) {
	t.Log("📋 COMPREHENSIVE NAVIGATION AUDIT REPORT")
	t.Log("=" + strings.Repeat("=", 50))

	// Summary statistics
	totalRoutes := len(results)
	workingRoutes := 0
	brokenRoutes := 0
	averageResponseTime := time.Duration(0)

	for _, result := range results {
		averageResponseTime += result.ResponseTime
		if result.StatusCode == http.StatusOK && result.ContainsSidebar && result.ContainsContent {
			workingRoutes++
		} else {
			brokenRoutes++
		}
	}

	averageResponseTime = averageResponseTime / time.Duration(totalRoutes)

	t.Logf("📊 QUANTITATIVE METRICS:")
	t.Logf("  Total Routes Tested: %d", totalRoutes)
	t.Logf("  Working Routes: %d", workingRoutes)
	t.Logf("  Broken Routes: %d", brokenRoutes)
	t.Logf("  Success Rate: %.2f%%", float64(workingRoutes)/float64(totalRoutes)*100)
	t.Logf("  Average Response Time: %v", averageResponseTime)

	if len(brokenPages) > 0 {
		t.Logf("❌ BROKEN PAGES:")
		for _, page := range brokenPages {
			t.Logf("  - %s", page)
		}
	}

	// Detailed findings
	t.Logf("\n📋 DETAILED FINDINGS:")
	for _, result := range results {
		status := "✅ WORKING"
		if len(result.BrokenComponents) > 0 || result.StatusCode != http.StatusOK {
			status = "❌ BROKEN"
		}

		t.Logf("  %s %s (Status: %d, Time: %v)", status, result.Route, result.StatusCode, result.ResponseTime)
		
		if len(result.BrokenComponents) > 0 {
			for _, component := range result.BrokenComponents {
				t.Logf("    - BROKEN: %s", component)
			}
		}

		if len(result.TemplateErrors) > 0 {
			for _, templateErr := range result.TemplateErrors {
				t.Logf("    - TEMPLATE ERROR: %s", templateErr)
			}
		}
	}

	// Save full evidence to file for reference
	t.Logf("\n📄 AUDIT EVIDENCE SAVED")
	t.Logf("Full evidence trail available in test logs")

	// Print evidence summary (first 1000 chars)
	if len(evidence) > 1000 {
		t.Logf("Evidence summary: %s...", evidence[:1000])
	} else {
		t.Logf("Full evidence: %s", evidence)
	}
}

// TestNavigationRouteDiscrepancyDetection validates route/template mismatches
func TestNavigationRouteDiscrepancyDetection(t *testing.T) {
	t.Log("🔍 ROUTE DISCREPANCY DETECTION: Finding sidebar/handler mismatches")

	// Routes defined in sidebar template that should exist
	expectedRoutes := map[string]string{
		"/crds/externals": "Expected from sidebar template line 292",
		"/crds/metadata": "Expected from sidebar template line 390",
	}

	// Initialize web handler to get actual registered routes
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	webHandler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	t.Log("📋 TESTING EXPECTED ROUTES FROM SIDEBAR:")
	discrepancies := make([]string, 0)

	for route, source := range expectedRoutes {
		resp, err := http.Get(server.URL + route)
		if err != nil {
			discrepancies = append(discrepancies, fmt.Sprintf("Route %s failed: %v (%s)", route, err, source))
			continue
		}
		resp.Body.Close()

		t.Logf("  Route %s: Status %d", route, resp.StatusCode)

		if resp.StatusCode == http.StatusNotFound {
			discrepancies = append(discrepancies, fmt.Sprintf("Route %s returns 404 but exists in sidebar (%s)", route, source))
		}
	}

	if len(discrepancies) > 0 {
		t.Log("❌ ROUTE DISCREPANCIES FOUND:")
		for _, discrepancy := range discrepancies {
			t.Logf("  - %s", discrepancy)
		}
	}

	// Evidence requirement: Report all discrepancies
	assert.Empty(t, discrepancies, "No route discrepancies should exist between sidebar and handlers")
}