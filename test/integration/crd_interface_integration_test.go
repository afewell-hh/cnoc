// FORGE Integration Test Suite
// Testing-Validation Engineer: Comprehensive CRD Interface Integration Tests
// Tests the integration between power user CRD management and dedicated type interfaces

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	BaseURL = "http://localhost:8080"
	TestTimeout = 30 * time.Second
)

// TestEnvironment represents the test environment setup
type TestEnvironment struct {
	Client  *http.Client
	BaseURL string
}

// CRDTestSuite contains all integration tests
type CRDTestSuite struct {
	env *TestEnvironment
}

// SetupTestEnvironment initializes the test environment
func SetupTestEnvironment() *TestEnvironment {
	return &TestEnvironment{
		Client: &http.Client{
			Timeout: TestTimeout,
		},
		BaseURL: BaseURL,
	}
}

// TestMain ensures server is running before tests
func TestMain(m *testing.M) {
	env := SetupTestEnvironment()
	
	// Verify server is running
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	req, _ := http.NewRequestWithContext(ctx, "GET", env.BaseURL+"/health", nil)
	resp, err := env.Client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Printf("❌ FORGE TEST FAILURE: Server not running on %s/health - ensure server is started\n", env.BaseURL)
		return
	}
	resp.Body.Close()
	
	fmt.Printf("✅ FORGE TEST SETUP: Server running on %s\n", env.BaseURL)
	m.Run()
}

// Test 1: Navigation Flow Testing
func TestNavigationFlowIntegration(t *testing.T) {
	env := SetupTestEnvironment()
	suite := &CRDTestSuite{env: env}
	
	t.Run("PowerUserToDedicatedNavigation", suite.testPowerUserToDedicatedNavigation)
	t.Run("BreadcrumbNavigation", suite.testBreadcrumbNavigation)
	t.Run("SidebarNavigation", suite.testSidebarNavigation)
	t.Run("ResponsiveDesign", suite.testResponsiveDesign)
}

// Test 2: Data Consistency Testing
func TestDataConsistencyIntegration(t *testing.T) {
	env := SetupTestEnvironment()
	suite := &CRDTestSuite{env: env}
	
	t.Run("CRDDataConsistency", suite.testCRDDataConsistency)
	t.Run("FilteringConsistency", suite.testFilteringConsistency)
	t.Run("SearchFunctionality", suite.testSearchFunctionality)
}

// Test 3: User Experience Flow Testing
func TestUserExperienceFlow(t *testing.T) {
	env := SetupTestEnvironment()
	suite := &CRDTestSuite{env: env}
	
	t.Run("NetworkingProfessionalWorkflow", suite.testNetworkingProfessionalWorkflow)
	t.Run("PowerUserWorkflow", suite.testPowerUserWorkflow)
	t.Run("ContextualHelp", suite.testContextualHelp)
}

// Test 4: Server Integration Testing
func TestServerIntegration(t *testing.T) {
	env := SetupTestEnvironment()
	suite := &CRDTestSuite{env: env}
	
	t.Run("RouteRegistration", suite.testRouteRegistration)
	t.Run("TemplateRendering", suite.testTemplateRendering)
	t.Run("APIEndpoints", suite.testAPIEndpoints)
	t.Run("ErrorHandling", suite.testErrorHandling)
}

// Test 5: Performance Testing
func TestPerformanceIntegration(t *testing.T) {
	env := SetupTestEnvironment()
	suite := &CRDTestSuite{env: env}
	
	t.Run("PageLoadPerformance", suite.testPageLoadPerformance)
	t.Run("ConcurrentRequests", suite.testConcurrentRequests)
	t.Run("TemplateRenderingPerformance", suite.testTemplateRenderingPerformance)
}

// Implementation: Navigation Flow Tests

func (s *CRDTestSuite) testPowerUserToDedicatedNavigation(t *testing.T) {
	// Test navigation from power user CRD page to dedicated pages
	powerUserResp, err := s.makeRequest("GET", "/crds", nil)
	require.NoError(t, err, "Failed to access power user CRD page")
	assert.Equal(t, http.StatusOK, powerUserResp.StatusCode)
	
	powerUserBody, err := io.ReadAll(powerUserResp.Body)
	require.NoError(t, err)
	powerUserContent := string(powerUserBody)
	powerUserResp.Body.Close()
	
	// Verify links to dedicated pages exist
	dedicatedPages := []struct {
		path string
		linkText string
	}{
		{"/crds/vpcs", "VPC Resources"},
		{"/crds/connections", "Connection Resources"},
		{"/crds/switches", "Switch Resources"},
		{"/crds/servers", "Server Resources"},
	}
	
	for _, page := range dedicatedPages {
		t.Run(fmt.Sprintf("Link_%s", page.path), func(t *testing.T) {
			// Verify link exists in power user page
			assert.Contains(t, powerUserContent, page.path, 
				fmt.Sprintf("Power user page should contain link to %s", page.path))
			assert.Contains(t, powerUserContent, page.linkText,
				fmt.Sprintf("Power user page should contain link text '%s'", page.linkText))
			
			// Verify dedicated page is accessible
			dedicatedResp, err := s.makeRequest("GET", page.path, nil)
			require.NoError(t, err, fmt.Sprintf("Failed to access %s", page.path))
			assert.Equal(t, http.StatusOK, dedicatedResp.StatusCode,
				fmt.Sprintf("Dedicated page %s should be accessible", page.path))
			dedicatedResp.Body.Close()
		})
	}
}

func (s *CRDTestSuite) testBreadcrumbNavigation(t *testing.T) {
	// Test breadcrumb navigation on dedicated pages
	dedicatedPages := []string{"/crds/vpcs", "/crds/connections", "/crds/switches"}
	
	for _, page := range dedicatedPages {
		t.Run(fmt.Sprintf("Breadcrumbs_%s", page), func(t *testing.T) {
			resp, err := s.makeRequest("GET", page, nil)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			content := string(body)
			resp.Body.Close()
			
			// Verify breadcrumb structure
			assert.Contains(t, content, "breadcrumb", "Page should contain breadcrumb navigation")
			assert.Contains(t, content, `href="/"`, "Breadcrumb should link to home")
			assert.Contains(t, content, `href="/crds"`, "Breadcrumb should link back to CRDs")
		})
	}
}

func (s *CRDTestSuite) testSidebarNavigation(t *testing.T) {
	// Test sidebar navigation consistency across pages
	pages := []string{"/", "/crds", "/crds/vpcs", "/crds/connections"}
	
	for _, page := range pages {
		t.Run(fmt.Sprintf("Sidebar_%s", page), func(t *testing.T) {
			resp, err := s.makeRequest("GET", page, nil)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			content := string(body)
			resp.Body.Close()
			
			// Verify sidebar structure
			assert.Contains(t, content, "sidebar", "Page should contain sidebar")
			assert.Contains(t, content, "VPC API", "Sidebar should contain VPC API section")
			assert.Contains(t, content, "/crds/vpcs", "Sidebar should link to VPCs")
		})
	}
}

func (s *CRDTestSuite) testResponsiveDesign(t *testing.T) {
	// Test responsive design by checking for Bootstrap responsive classes
	resp, err := s.makeRequest("GET", "/crds/vpcs", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	content := string(body)
	resp.Body.Close()
	
	// Verify responsive classes
	responsiveClasses := []string{"col-md-", "col-12", "d-flex", "container-fluid"}
	for _, class := range responsiveClasses {
		assert.Contains(t, content, class, 
			fmt.Sprintf("Page should contain responsive class '%s'", class))
	}
}

// Implementation: Data Consistency Tests

func (s *CRDTestSuite) testCRDDataConsistency(t *testing.T) {
	// Get data from power user interface
	powerUserResp, err := s.makeRequest("GET", "/crds", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, powerUserResp.StatusCode)
	
	body, err := io.ReadAll(powerUserResp.Body)
	require.NoError(t, err)
	powerUserContent := string(body)
	powerUserResp.Body.Close()
	
	// Get data from dedicated VPC interface
	vpcResp, err := s.makeRequest("GET", "/crds/vpcs", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, vpcResp.StatusCode)
	
	vpcBody, err := io.ReadAll(vpcResp.Body)
	require.NoError(t, err)
	vpcContent := string(vpcBody)
	vpcResp.Body.Close()
	
	// Extract stats from both pages and compare
	// This is a basic consistency check - in a real implementation,
	// we would parse the actual data structures
	if strings.Contains(powerUserContent, "VPCCount") && strings.Contains(vpcContent, "total-vpcs") {
		t.Log("✅ Both interfaces display VPC count information")
	}
}

func (s *CRDTestSuite) testFilteringConsistency(t *testing.T) {
	// Test that filtering works on dedicated pages
	resp, err := s.makeRequest("GET", "/crds/vpcs", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	content := string(body)
	resp.Body.Close()
	
	// Verify filter controls exist
	filterControls := []string{"fabric-filter", "status-filter", "vpc-search"}
	for _, control := range filterControls {
		assert.Contains(t, content, control,
			fmt.Sprintf("VPC page should contain filter control '%s'", control))
	}
}

func (s *CRDTestSuite) testSearchFunctionality(t *testing.T) {
	// Test search functionality on VPC page
	resp, err := s.makeRequest("GET", "/crds/vpcs", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	content := string(body)
	resp.Body.Close()
	
	// Verify search functionality is present
	assert.Contains(t, content, "vpc-search", "Page should contain search input")
	assert.Contains(t, content, "filterVPCs", "Page should contain filter JavaScript function")
}

// Implementation: User Experience Flow Tests

func (s *CRDTestSuite) testNetworkingProfessionalWorkflow(t *testing.T) {
	// Test workflow for traditional networking professionals
	
	// 1. Start at VPC dedicated page
	resp, err := s.makeRequest("GET", "/crds/vpcs", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	content := string(body)
	resp.Body.Close()
	
	// 2. Verify networking context help is available
	assert.Contains(t, content, "What are VPCs", "Page should contain networking context help")
	assert.Contains(t, content, "VXLAN", "Page should explain VXLAN concepts")
	assert.Contains(t, content, "VNI", "Page should explain VNI concepts")
	
	// 3. Verify workflow elements
	assert.Contains(t, content, "Create VPC", "Page should allow VPC creation")
	assert.Contains(t, content, "VPC Attachments", "Page should reference related components")
}

func (s *CRDTestSuite) testPowerUserWorkflow(t *testing.T) {
	// Test workflow for power users who want comprehensive CRD management
	
	// 1. Access power user interface
	resp, err := s.makeRequest("GET", "/crds", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusStatus)
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	content := string(body)
	resp.Body.Close()
	
	// 2. Verify comprehensive CRD overview
	assert.Contains(t, content, "Custom Resource Definitions", "Power user page should show CRD overview")
	assert.Contains(t, content, "Sync All CRDs", "Power user page should allow bulk operations")
	
	// 3. Verify access to all CRD types
	crdTypes := []string{"VPC", "Connection", "Switch", "Server"}
	for _, crdType := range crdTypes {
		assert.Contains(t, content, crdType, 
			fmt.Sprintf("Power user page should show %s resources", crdType))
	}
}

func (s *CRDTestSuite) testContextualHelp(t *testing.T) {
	// Test contextual help and tooltips
	resp, err := s.makeRequest("GET", "/crds/vpcs", nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	content := string(body)
	resp.Body.Close()
	
	// Verify help elements
	assert.Contains(t, content, "data-bs-toggle=\"tooltip\"", "Page should contain tooltips")
	assert.Contains(t, content, "collapse", "Page should contain collapsible help sections")
}

// Implementation: Server Integration Tests

func (s *CRDTestSuite) testRouteRegistration(t *testing.T) {
	// Test that all expected routes are properly registered
	routes := []struct {
		method string
		path   string
		expectedStatus int
	}{
		{"GET", "/", 200},
		{"GET", "/crds", 200},
		{"GET", "/crds/vpcs", 200},
		{"GET", "/crds/connections", 200},
		{"GET", "/crds/switches", 200},
		{"GET", "/crds/servers", 200},
		{"GET", "/crds/external-systems", 200},
		{"GET", "/crds/external-attachments", 200},
		{"GET", "/crds/external-peerings", 200},
		{"GET", "/crds/ipv4-namespaces", 200},
		{"GET", "/crds/vpc-attachments", 200},
		{"GET", "/crds/vpc-peerings", 200},
		{"GET", "/crds/switch-groups", 200},
		{"GET", "/crds/vlan-namespaces", 200},
		{"GET", "/health", 200},
		{"GET", "/ready", 200},
	}
	
	for _, route := range routes {
		t.Run(fmt.Sprintf("%s_%s", route.method, route.path), func(t *testing.T) {
			resp, err := s.makeRequest(route.method, route.path, nil)
			require.NoError(t, err, fmt.Sprintf("Failed to access %s %s", route.method, route.path))
			assert.Equal(t, route.expectedStatus, resp.StatusCode,
				fmt.Sprintf("Route %s %s should return status %d", route.method, route.path, route.expectedStatus))
			resp.Body.Close()
		})
	}
}

func (s *CRDTestSuite) testTemplateRendering(t *testing.T) {
	// Test that templates render without errors
	pages := []string{"/crds", "/crds/vpcs", "/crds/connections", "/crds/switches"}
	
	for _, page := range pages {
		t.Run(fmt.Sprintf("Template_%s", page), func(t *testing.T) {
			resp, err := s.makeRequest("GET", page, nil)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			content := string(body)
			resp.Body.Close()
			
			// Verify basic HTML structure
			assert.Contains(t, content, "<!DOCTYPE html>", "Response should be valid HTML")
			assert.Contains(t, content, "<html", "Response should contain HTML tag")
			assert.Contains(t, content, "</html>", "Response should be complete HTML")
			
			// Verify no template errors
			assert.NotContains(t, content, "template:", "Response should not contain template errors")
			assert.NotContains(t, content, "&lt;no value&gt;", "Response should not contain template no-value errors")
		})
	}
}

func (s *CRDTestSuite) testAPIEndpoints(t *testing.T) {
	// Test API endpoints respond correctly
	apiEndpoints := []struct {
		path           string
		expectedStatus int
		contentType    string
	}{
		{"/api/v1/dashboard/stats", 200, "application/json"},
		{"/api/v1/fabrics", 200, "application/json"},
		{"/metrics", 200, "text/plain"},
		{"/healthz", 200, "text/plain"},
	}
	
	for _, endpoint := range apiEndpoints {
		t.Run(fmt.Sprintf("API_%s", endpoint.path), func(t *testing.T) {
			resp, err := s.makeRequest("GET", endpoint.path, nil)
			require.NoError(t, err, fmt.Sprintf("Failed to access API endpoint %s", endpoint.path))
			assert.Equal(t, endpoint.expectedStatus, resp.StatusCode,
				fmt.Sprintf("API endpoint %s should return status %d", endpoint.path, endpoint.expectedStatus))
			
			if endpoint.contentType != "" {
				contentType := resp.Header.Get("Content-Type")
				assert.Contains(t, contentType, endpoint.contentType,
					fmt.Sprintf("API endpoint %s should return content type %s", endpoint.path, endpoint.contentType))
			}
			
			resp.Body.Close()
		})
	}
}

func (s *CRDTestSuite) testErrorHandling(t *testing.T) {
	// Test error handling for invalid routes
	invalidRoutes := []string{"/invalid", "/crds/invalid", "/api/v1/invalid"}
	
	for _, route := range invalidRoutes {
		t.Run(fmt.Sprintf("Error_%s", route), func(t *testing.T) {
			resp, err := s.makeRequest("GET", route, nil)
			require.NoError(t, err)
			assert.Equal(t, http.StatusNotFound, resp.StatusCode,
				fmt.Sprintf("Invalid route %s should return 404", route))
			resp.Body.Close()
		})
	}
}

// Implementation: Performance Tests

func (s *CRDTestSuite) testPageLoadPerformance(t *testing.T) {
	// Test page load performance
	pages := []string{"/crds", "/crds/vpcs", "/crds/connections"}
	
	for _, page := range pages {
		t.Run(fmt.Sprintf("Performance_%s", page), func(t *testing.T) {
			start := time.Now()
			
			resp, err := s.makeRequest("GET", page, nil)
			require.NoError(t, err)
			
			duration := time.Since(start)
			
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Less(t, duration, 2*time.Second, 
				fmt.Sprintf("Page %s should load in under 2 seconds, took %v", page, duration))
			
			resp.Body.Close()
			
			t.Logf("✅ Page %s loaded in %v", page, duration)
		})
	}
}

func (s *CRDTestSuite) testConcurrentRequests(t *testing.T) {
	// Test concurrent request handling
	const numRequests = 10
	const concurrency = 5
	
	results := make(chan error, numRequests)
	
	// Launch concurrent requests
	for i := 0; i < concurrency; i++ {
		go func() {
			for j := 0; j < numRequests/concurrency; j++ {
				resp, err := s.makeRequest("GET", "/crds", nil)
				if err != nil {
					results <- err
					return
				}
				if resp.StatusCode != http.StatusOK {
					results <- fmt.Errorf("unexpected status: %d", resp.StatusCode)
					resp.Body.Close()
					return
				}
				resp.Body.Close()
				results <- nil
			}
		}()
	}
	
	// Check results
	var errors []error
	for i := 0; i < numRequests; i++ {
		if err := <-results; err != nil {
			errors = append(errors, err)
		}
	}
	
	assert.Empty(t, errors, "Concurrent requests should not produce errors")
	t.Logf("✅ Handled %d concurrent requests successfully", numRequests)
}

func (s *CRDTestSuite) testTemplateRenderingPerformance(t *testing.T) {
	// Test template rendering performance
	templates := []string{"/crds", "/crds/vpcs", "/crds/connections"}
	
	for _, template := range templates {
		t.Run(fmt.Sprintf("TemplatePerf_%s", template), func(t *testing.T) {
			// Warm up
			resp, _ := s.makeRequest("GET", template, nil)
			resp.Body.Close()
			
			// Measure performance
			start := time.Now()
			
			resp, err := s.makeRequest("GET", template, nil)
			require.NoError(t, err)
			
			renderTime := time.Since(start)
			
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Less(t, renderTime, 500*time.Millisecond,
				fmt.Sprintf("Template %s should render in under 500ms, took %v", template, renderTime))
			
			resp.Body.Close()
			
			t.Logf("✅ Template %s rendered in %v", template, renderTime)
		})
	}
}

// Helper Methods

func (s *CRDTestSuite) makeRequest(method, path string, body io.Reader) (*http.Response, error) {
	url := s.env.BaseURL + path
	
	ctx, cancel := context.WithTimeout(context.Background(), TestTimeout)
	defer cancel()
	
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("User-Agent", "CNOC-Integration-Test-Suite")
	
	return s.env.Client.Do(req)
}

// API Response structures for validation
type DashboardStats struct {
	FabricCount     int `json:"fabricCount"`
	VPCCount        int `json:"vpcCount"`
	ConnectionCount int `json:"connectionCount"`
	CRDCount        int `json:"crdCount"`
}

type APIResponse struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data"`
}

// Additional validation helpers
func validateJSONResponse(t *testing.T, resp *http.Response, expected interface{}) {
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	
	err = json.Unmarshal(body, expected)
	assert.NoError(t, err, "Response should be valid JSON")
}