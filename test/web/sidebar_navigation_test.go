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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSidebarNavigationPresence validates that sidebar is present on all CRD pages
func TestSidebarNavigationPresence(t *testing.T) {
	// FORGE Red Phase: Define expected behavior
	tests := []struct {
		name     string
		path     string
		mustHave []string // Elements that MUST be present
	}{
		{
			name: "VPC list page has sidebar",
			path: "/crds/vpcs",
			mustHave: []string{
				`<nav class="sidebar"`,                    // Sidebar element
				`<div class="sidebar-header">`,            // Header section
				`<a href="/" class="sidebar-brand">`,      // Brand link
				`CNOC`,                                     // Brand text
				`VPC API`,                                  // VPC API section
				`Wiring API`,                               // Wiring API section
				`<a href="/crds/vpcs"`,                    // VPCs link
				`<a href="/crds/connections"`,             // Connections link
				`<a href="/crds/switches"`,                // Switches link
				`<a href="/crds/servers"`,                 // Servers link
			},
		},
		{
			name: "Connections page has sidebar",
			path: "/crds/connections",
			mustHave: []string{
				`<nav class="sidebar"`,
				`VPC API`,
				`Wiring API`,
				`class="nav-link active"`,                 // Active page highlight
			},
		},
		{
			name: "Servers page has sidebar",
			path: "/crds/servers",
			mustHave: []string{
				`<nav class="sidebar"`,
				`<a href="/crds/servers" class="nav-link`, // Servers link exists
			},
		},
	}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make request
			resp, err := http.Get(server.URL + tt.path)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			// Read response body
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(bodyBytes)
			
			// Validate all required elements are present
			for _, element := range tt.mustHave {
				assert.Contains(t, bodyStr, element, 
					"Page %s missing required element: %s", tt.path, element)
			}
		})
	}
}

// TestSidebarNavigationStructure validates the sidebar has correct structure
func TestSidebarNavigationStructure(t *testing.T) {
	// FORGE Red Phase: Define sidebar structure requirements
	
	expectedStructure := struct {
		vpcApiItems    []string
		wiringApiItems []string
		systemItems    []string
	}{
		vpcApiItems: []string{
			"VPCs",
			"External Systems", 
			"External Attachments",
			"External Peerings",
			"IPv4 Namespaces",
			"VPC Attachments",
			"VPC Peerings",
		},
		wiringApiItems: []string{
			"Connections",
			"Switches",
			"Servers",
			"Switch Groups",
			"VLAN Namespaces",
		},
		systemItems: []string{
			"All CRDs",
			"CRD Metadata",
			"Health Status",
			"Metrics",
		},
	}
	
	// Setup test environment
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	// Test VPC page (should have sidebar)
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)
	
	// Validate VPC API section
	t.Run("VPC API section structure", func(t *testing.T) {
		assert.Contains(t, bodyStr, `<div class="nav-section-header">`)
		assert.Contains(t, bodyStr, `VPC API`)
		
		for _, item := range expectedStructure.vpcApiItems {
			assert.Contains(t, bodyStr, item, "Missing VPC API item: %s", item)
		}
	})
	
	// Validate Wiring API section
	t.Run("Wiring API section structure", func(t *testing.T) {
		assert.Contains(t, bodyStr, `Wiring API`)
		
		for _, item := range expectedStructure.wiringApiItems {
			assert.Contains(t, bodyStr, item, "Missing Wiring API item: %s", item)
		}
	})
	
	// Validate System section
	t.Run("System section structure", func(t *testing.T) {
		assert.Contains(t, bodyStr, `System`)
		
		for _, item := range expectedStructure.systemItems {
			assert.Contains(t, bodyStr, item, "Missing System item: %s", item)
		}
	})
}

// TestSidebarActivePageHighlighting validates active page is highlighted
func TestSidebarActivePageHighlighting(t *testing.T) {
	// FORGE Red Phase: Define active page highlighting behavior
	
	tests := []struct {
		path           string
		activeNavLink  string
		inactiveLinks  []string
	}{
		{
			path:          "/crds/vpcs",
			activeNavLink: `/crds/vpcs" class="nav-link active"`,
			inactiveLinks: []string{
				`/crds/connections" class="nav-link"`,
				`/crds/switches" class="nav-link"`,
			},
		},
		{
			path:          "/crds/connections", 
			activeNavLink: `/crds/connections" class="nav-link active"`,
			inactiveLinks: []string{
				`/crds/vpcs" class="nav-link"`,
				`/crds/servers" class="nav-link"`,
			},
		},
	}
	
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	for _, tt := range tests {
		t.Run("Active highlighting for "+tt.path, func(t *testing.T) {
			resp, err := http.Get(server.URL + tt.path)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(bodyBytes)
			
			// Check active link
			assert.Contains(t, bodyStr, tt.activeNavLink,
				"Active page not highlighted for %s", tt.path)
			
			// Check inactive links don't have active class
			for _, inactive := range tt.inactiveLinks {
				assert.NotContains(t, bodyStr, inactive+"active",
					"Inactive link incorrectly marked active: %s", inactive)
			}
		})
	}
}

// TestSidebarResponsiveBehavior validates responsive design
func TestSidebarResponsiveBehavior(t *testing.T) {
	// FORGE Red Phase: Define responsive behavior requirements
	
	requiredElements := []string{
		`@media (max-width: 768px)`,          // Mobile breakpoint
		`sidebar-collapsed`,                   // Collapsed state class
		`sidebar-toggle`,                      // Toggle button
		`<button.*id="sidebarToggle"`,        // Toggle button element
		`.sidebar.show`,                       // Mobile show state
	}
	
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)
	
	for _, element := range requiredElements {
		assert.Contains(t, bodyStr, element,
			"Missing responsive element: %s", element)
	}
}

// TestBreadcrumbNavigation validates breadcrumb functionality
func TestBreadcrumbNavigation(t *testing.T) {
	// FORGE Red Phase: Define breadcrumb requirements
	
	tests := []struct {
		path       string
		breadcrumbs []string
	}{
		{
			path: "/crds/vpcs",
			breadcrumbs: []string{
				`<nav aria-label="breadcrumb">`,
				`<ol class="breadcrumb">`,
				`<a href="/">.*Home`,
				`<a href="/crds">.*CRDs`,
				`VPC API`,
				`VPCs`,
			},
		},
		{
			path: "/crds/connections",
			breadcrumbs: []string{
				`<nav aria-label="breadcrumb">`,
				`Home`,
				`CRDs`, 
				`Wiring API`,
				`Connections`,
			},
		},
	}
	
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	for _, tt := range tests {
		t.Run("Breadcrumbs for "+tt.path, func(t *testing.T) {
			resp, err := http.Get(server.URL + tt.path)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(bodyBytes)
			
			for _, crumb := range tt.breadcrumbs {
				assert.Regexp(t, crumb, bodyStr,
					"Missing breadcrumb: %s on page %s", crumb, tt.path)
			}
		})
	}
}

// TestContextualHelpSections validates help content for networking professionals
func TestContextualHelpSections(t *testing.T) {
	// FORGE Red Phase: Define help content requirements
	
	tests := []struct {
		path         string
		helpSections []string
	}{
		{
			path: "/crds/vpcs",
			helpSections: []string{
				`What are VPCs`,
				`Virtual Private Clouds`,
				`VXLAN`,
				`VNI`,
				`layer 2 domain`,
				`networking`,
			},
		},
		{
			path: "/crds/connections",
			helpSections: []string{
				`Connection`,
				`physical.*logical`,
				`Layer 1`,
				`Layer 2`,
				`network topology`,
			},
		},
	}
	
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	for _, tt := range tests {
		t.Run("Help content for "+tt.path, func(t *testing.T) {
			resp, err := http.Get(server.URL + tt.path)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(bodyBytes)
			
			for _, section := range tt.helpSections {
				assert.Regexp(t, section, bodyStr,
					"Missing help content: %s on page %s", section, tt.path)
			}
		})
	}
}

// TestNavigationLinksFunctionality validates all nav links work
func TestNavigationLinksFunctionality(t *testing.T) {
	// FORGE Red Phase: Define navigation link requirements
	
	navigationLinks := []struct {
		linkPath     string
		expectedCode int
		mustContain  string
	}{
		{"/crds/vpcs", 200, "VPC"},
		{"/crds/connections", 200, "Connection"},
		{"/crds/switches", 200, "Switch"},
		{"/crds/servers", 200, "Server"},
		{"/crds/external-systems", 200, "External"},
		{"/crds/external-attachments", 200, "Attachment"},
		{"/crds/external-peerings", 200, "Peering"},
		{"/crds/ipv4-namespaces", 200, "IPv4"},
		{"/crds/vpc-attachments", 200, "VPC.*Attachment"},
		{"/crds/vpc-peerings", 200, "VPC.*Peering"},
		{"/crds/switch-groups", 200, "Switch.*Group"},
		{"/crds/vlan-namespaces", 200, "VLAN"},
	}
	
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	for _, link := range navigationLinks {
		t.Run("Navigation to "+link.linkPath, func(t *testing.T) {
			resp, err := http.Get(server.URL + link.linkPath)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			// Check status code
			assert.Equal(t, link.expectedCode, resp.StatusCode,
				"Unexpected status for %s", link.linkPath)
			
			// Check content
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(bodyBytes)
			
			assert.Regexp(t, link.mustContain, bodyStr,
				"Page %s missing expected content", link.linkPath)
			
			// All CRD pages should have sidebar
			assert.Contains(t, bodyStr, `<nav class="sidebar"`,
				"Page %s missing sidebar", link.linkPath)
		})
	}
}

// TestSidebarConsistencyAcrossPages validates sidebar is identical across pages
func TestSidebarConsistencyAcrossPages(t *testing.T) {
	// FORGE Red Phase: Sidebar should be consistent across all pages
	
	paths := []string{
		"/crds/vpcs",
		"/crds/connections",
		"/crds/servers",
		"/crds/switches",
	}
	
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	var referenceSidebar string
	
	for i, path := range paths {
		resp, err := http.Get(server.URL + path)
		require.NoError(t, err)
		defer resp.Body.Close()
		
		bodyBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(bodyBytes)
		
		// Extract sidebar content (between <nav class="sidebar" and </nav>)
		startIdx := strings.Index(bodyStr, `<nav class="sidebar"`)
		endIdx := strings.Index(bodyStr[startIdx:], `</nav>`) + startIdx + 6
		
		if startIdx == -1 || endIdx == -1 {
			t.Fatalf("Could not extract sidebar from page %s", path)
		}
		
		sidebar := bodyStr[startIdx:endIdx]
		
		if i == 0 {
			referenceSidebar = sidebar
		} else {
			// Remove active class variations for comparison
			cleanRef := strings.ReplaceAll(referenceSidebar, ` active`, "")
			cleanCurrent := strings.ReplaceAll(sidebar, ` active`, "")
			
			// Sidebars should be structurally identical
			assert.Equal(t, len(cleanRef), len(cleanCurrent),
				"Sidebar structure differs on page %s", path)
		}
	}
}