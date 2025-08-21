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
)

// NavigationTestServer creates a real test server for navigation testing
type NavigationTestServer struct {
	Server     *httptest.Server
	WebHandler *web.WebHandler
	Router     *mux.Router
}

// NewNavigationTestServer creates a complete test server with real web handlers
func NewNavigationTestServer() (*NavigationTestServer, error) {
	// Initialize real metrics collector
	metricsCollector := monitoring.NewMetricsCollector()
	
	// Create real web handler
	webHandler, err := web.NewWebHandler(metricsCollector)
	if err != nil {
		return nil, fmt.Errorf("failed to create web handler: %w", err)
	}
	
	// Create router and register all routes
	router := mux.NewRouter()
	webHandler.RegisterRoutes(router)
	
	// Create test server
	server := httptest.NewServer(router)
	
	return &NavigationTestServer{
		Server:     server,
		WebHandler: webHandler,
		Router:     router,
	}, nil
}

// Close shuts down the test server
func (nts *NavigationTestServer) Close() {
	nts.Server.Close()
}

// TestRoute makes a request to a specific route and returns detailed results
func (nts *NavigationTestServer) TestRoute(route string) (*RouteTestResult, error) {
	start := time.Now()
	
	fullURL := nts.Server.URL + route
	resp, err := http.Get(fullURL)
	if err != nil {
		return &RouteTestResult{
			Route:     route,
			Error:     err,
			Duration:  time.Since(start),
		}, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &RouteTestResult{
			Route:      route,
			StatusCode: resp.StatusCode,
			Error:      err,
			Duration:   time.Since(start),
		}, err
	}
	
	htmlContent := string(body)
	
	return &RouteTestResult{
		Route:       route,
		StatusCode:  resp.StatusCode,
		Body:        htmlContent,
		BodyLength:  len(body),
		Duration:    time.Since(start),
		Headers:     resp.Header,
	}, nil
}

// RouteTestResult holds comprehensive test results for a single route
type RouteTestResult struct {
	Route       string
	StatusCode  int
	Body        string
	BodyLength  int
	Duration    time.Duration
	Headers     http.Header
	Error       error
}

// HasSidebar checks if the response contains a properly rendered sidebar
func (r *RouteTestResult) HasSidebar() bool {
	if r.Body == "" {
		return false
	}
	
	// Check for actual sidebar HTML structure
	requiredElements := []string{
		`<nav class="sidebar"`,
		`<div class="sidebar-header">`,
		`<ul class="sidebar-nav">`,
		`<i class="bi bi-cloud-lightning"></i>`,
		"CNOC",
	}
	
	for _, element := range requiredElements {
		if !strings.Contains(r.Body, element) {
			return false
		}
	}
	
	return true
}

// HasContent checks if the response contains properly rendered main content
func (r *RouteTestResult) HasContent() bool {
	if r.Body == "" {
		return false
	}
	
	// Check for main content structure
	requiredElements := []string{
		`<main class="main-content"`,
		`<div class="content-area">`,
		`<div class="top-bar">`,
	}
	
	for _, element := range requiredElements {
		if !strings.Contains(r.Body, element) {
			return false
		}
	}
	
	return true
}

// HasNavigationSections validates that all expected navigation sections are present
func (r *RouteTestResult) HasNavigationSections() bool {
	if r.Body == "" {
		return false
	}
	
	expectedSections := []string{
		"Dashboard",
		"Fabric Management",
		"VPC API", 
		"Wiring API",
		"Power User Tools",
		"System",
	}
	
	for _, section := range expectedSections {
		if !strings.Contains(r.Body, section) {
			return false
		}
	}
	
	return true
}

// HasCriticalNavLinks validates that navigation links are present and properly formatted
func (r *RouteTestResult) HasCriticalNavLinks() bool {
	if r.Body == "" {
		return false
	}
	
	criticalLinks := []string{
		`href="/"`,                           // Dashboard
		`href="/fabrics"`,                   // Fabrics
		`href="/crds/vpcs"`,                // VPCs
		`href="/crds/connections"`,         // Connections
		`href="/crds/switches"`,            // Switches
		`href="/crds"`,                     // All CRDs
		`href="/health"`,                   // Health
	}
	
	for _, link := range criticalLinks {
		if !strings.Contains(r.Body, link) {
			return false
		}
	}
	
	return true
}

// GetBrokenComponents identifies specific broken components in the response
func (r *RouteTestResult) GetBrokenComponents() []string {
	broken := make([]string, 0)
	
	if r.Body == "" {
		broken = append(broken, "Empty response body")
		return broken
	}
	
	// Check for unrendered template variables
	if strings.Contains(r.Body, "{{") && strings.Contains(r.Body, "}}") {
		broken = append(broken, "Unrendered template variables")
	}
	
	// Check for placeholder links
	if strings.Contains(r.Body, `href="#"`) {
		broken = append(broken, "Placeholder links (href='#')")
	}
	
	// Check for missing Bootstrap
	if !strings.Contains(r.Body, "bootstrap") {
		broken = append(broken, "Bootstrap CSS/JS missing")
	}
	
	// Check for error messages
	errorIndicators := []string{
		"404 Not Found",
		"500 Internal Server Error", 
		"Template not found",
		"Error:",
		"panic:",
	}
	
	for _, indicator := range errorIndicators {
		if strings.Contains(r.Body, indicator) {
			broken = append(broken, fmt.Sprintf("Error: %s", indicator))
		}
	}
	
	return broken
}

// GetTemplateErrors identifies template rendering errors
func (r *RouteTestResult) GetTemplateErrors() []string {
	errors := make([]string, 0)
	
	if r.Body == "" {
		return errors
	}
	
	templateErrors := []string{
		"template: no template",
		"template: ... is an incomplete", 
		"executing template",
		"undefined variable",
	}
	
	for _, errPattern := range templateErrors {
		if strings.Contains(r.Body, errPattern) {
			errors = append(errors, errPattern)
		}
	}
	
	return errors
}

// IsFullyFunctional returns true if the route is fully functional
func (r *RouteTestResult) IsFullyFunctional() bool {
	return r.StatusCode == http.StatusOK &&
		r.HasSidebar() &&
		r.HasContent() &&
		r.HasNavigationSections() &&
		r.HasCriticalNavLinks() &&
		len(r.GetBrokenComponents()) == 0 &&
		len(r.GetTemplateErrors()) == 0
}

// GenerateEvidenceReport creates a detailed evidence report
func (r *RouteTestResult) GenerateEvidenceReport() string {
	report := strings.Builder{}
	
	report.WriteString(fmt.Sprintf("=== ROUTE EVIDENCE REPORT: %s ===\n", r.Route))
	report.WriteString(fmt.Sprintf("Status Code: %d\n", r.StatusCode))
	report.WriteString(fmt.Sprintf("Response Time: %v\n", r.Duration))
	report.WriteString(fmt.Sprintf("Body Length: %d bytes\n", r.BodyLength))
	
	report.WriteString("\nCOMPONENT VALIDATION:\n")
	report.WriteString(fmt.Sprintf("  Has Sidebar: %t\n", r.HasSidebar()))
	report.WriteString(fmt.Sprintf("  Has Content: %t\n", r.HasContent()))
	report.WriteString(fmt.Sprintf("  Has Navigation Sections: %t\n", r.HasNavigationSections()))
	report.WriteString(fmt.Sprintf("  Has Critical Links: %t\n", r.HasCriticalNavLinks()))
	
	brokenComponents := r.GetBrokenComponents()
	if len(brokenComponents) > 0 {
		report.WriteString("\nBROKEN COMPONENTS:\n")
		for _, component := range brokenComponents {
			report.WriteString(fmt.Sprintf("  - %s\n", component))
		}
	}
	
	templateErrors := r.GetTemplateErrors()
	if len(templateErrors) > 0 {
		report.WriteString("\nTEMPLATE ERRORS:\n")
		for _, templateErr := range templateErrors {
			report.WriteString(fmt.Sprintf("  - %s\n", templateErr))
		}
	}
	
	report.WriteString(fmt.Sprintf("\nFULLY FUNCTIONAL: %t\n", r.IsFullyFunctional()))
	
	return report.String()
}

// NavigationRouteRegistry defines all routes that should be testable
var NavigationRouteRegistry = map[string]string{
	"/":                           "Dashboard Overview",
	"/dashboard":                  "Dashboard (alternate route)",
	"/fabrics":                   "Fabric Management",
	"/crds/vpcs":                 "VPC Management", 
	"/crds/connections":          "Connection Management",
	"/crds/switches":             "Switch Management",
	"/crds/servers":              "Server Management",
	"/crds/external-systems":     "External System Management",
	"/crds/external-attachments": "External Attachment Management",
	"/crds/external-peerings":    "External Peering Management",
	"/crds/ipv4-namespaces":      "IPv4 Namespace Management",
	"/crds/vpc-attachments":      "VPC Attachment Management",
	"/crds/vpc-peerings":         "VPC Peering Management",
	"/crds/switch-groups":        "Switch Group Management",
	"/crds/vlan-namespaces":      "VLAN Namespace Management",
	"/crds":                      "All CRDs Overview",
	"/drift":                     "Drift Detection",
	"/configurations":            "Configuration Management",
	"/health":                    "Health Check",
	"/healthz":                   "Health Check (K8s format)",
	"/metrics":                   "Prometheus Metrics",
}

// KnownProblematicRoutes are routes that are referenced in sidebar but may not exist
var KnownProblematicRoutes = map[string]string{
	"/crds/externals":  "Referenced in sidebar line 292 but handler uses /crds/external-systems",
	"/crds/metadata":   "Referenced in sidebar line 390 but no corresponding handler found",
	"/profile":         "Referenced in dropdown menu but no handler registered",
	"/settings":        "Referenced in dropdown menu but no handler registered",
	"/logout":          "Referenced in dropdown menu but no handler registered",
}

// TestRouteComprehensively performs a complete test of a single route
func TestRouteComprehensively(t *testing.T, server *NavigationTestServer, route string, description string) *RouteTestResult {
	t.Logf("🔍 Testing %s (%s)", route, description)
	
	result, err := server.TestRoute(route)
	if err != nil {
		t.Errorf("Failed to test route %s: %v", route, err)
		return result
	}
	
	// Log key findings
	t.Logf("  Status: %d", result.StatusCode)
	t.Logf("  Response Time: %v", result.Duration)
	t.Logf("  Body Size: %d bytes", result.BodyLength)
	t.Logf("  Has Sidebar: %t", result.HasSidebar())
	t.Logf("  Has Content: %t", result.HasContent())
	t.Logf("  Fully Functional: %t", result.IsFullyFunctional())
	
	brokenComponents := result.GetBrokenComponents()
	if len(brokenComponents) > 0 {
		t.Logf("  ❌ Broken Components: %v", brokenComponents)
	}
	
	templateErrors := result.GetTemplateErrors()
	if len(templateErrors) > 0 {
		t.Logf("  ❌ Template Errors: %v", templateErrors)
	}
	
	return result
}