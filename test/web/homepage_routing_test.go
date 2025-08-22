package web

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE Test for Issue #1, #2, #3: Homepage Routing Problems
// These tests define the DESIRED state for the homepage routing
// They MUST FAIL until the homepage properly shows dashboard content instead of VPC content

func TestHomepageRoutingReal(t *testing.T) {
	// This test validates that the homepage "/" route serves proper dashboard content
	
	t.Run("HomepageTitle_ShouldShowDashboard", func(t *testing.T) {
		// TODO: Replace with actual router when available
		// req, err := http.NewRequest("GET", "/", nil)
		// require.NoError(t, err)
		// rr := httptest.NewRecorder()
		// handler := GetActualWebServerHandler() 
		// handler.ServeHTTP(rr, req)
		
		// For now, test against live server
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode, "Homepage should return 200 OK")
		
		// Read response body
		body := make([]byte, 4096)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: Homepage title should be "Dashboard - CNOC" or "Home - CNOC"
		// CURRENT ISSUE: Shows "VPCs - CNOC"
		require.True(t, 
			strings.Contains(bodyStr, "<title>Dashboard - CNOC</title>") || 
			strings.Contains(bodyStr, "<title>Home - CNOC</title>"),
			"Homepage title should be 'Dashboard - CNOC' or 'Home - CNOC', not 'VPCs - CNOC'")
		
		t.Logf("✓ Homepage title validation: Expected 'Dashboard - CNOC', checking against live site")
	})
	
	t.Run("HomepageContent_ShouldShowDashboardNotVPCs", func(t *testing.T) {
		// Test that homepage shows dashboard content, not VPC content
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Read response body
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: Homepage should show dashboard overview
		require.Contains(t, bodyStr, "Dashboard", "Homepage should contain 'Dashboard' content")
		require.Contains(t, bodyStr, "Overview", "Homepage should contain 'Overview' content")
		
		// CURRENT ISSUE: Homepage shows VPC-specific content
		require.NotContains(t, bodyStr, "Virtual Private Clouds (VPCs)", 
			"Homepage should NOT show VPC-specific heading")
		require.NotContains(t, bodyStr, "Create VPC", 
			"Homepage should NOT show VPC creation button")
		require.NotContains(t, bodyStr, "Manage virtual network segments", 
			"Homepage should NOT show VPC-specific description")
		
		t.Logf("✓ Homepage content validation: Should show dashboard, not VPC content")
	})
	
	t.Run("HomepageDifferentFromVPCsPage", func(t *testing.T) {
		// Test that homepage and VPCs page serve different content
		
		// Get homepage
		respHome, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer respHome.Body.Close()
		
		bodyHome := make([]byte, 32768) // Increase buffer size to capture more content
		nHome, _ := respHome.Body.Read(bodyHome)
		bodyHomeStr := string(bodyHome[:nHome])
		
		// Get VPCs page
		respVPCs, err := http.Get("http://localhost:8080/crds/vpcs")
		require.NoError(t, err)
		defer respVPCs.Body.Close()
		
		bodyVPCs := make([]byte, 32768) // Increase buffer size to match
		nVPCs, _ := respVPCs.Body.Read(bodyVPCs)
		bodyVPCsStr := string(bodyVPCs[:nVPCs])
		
		// DESIRED STATE: Pages should serve different content
		// CURRENT ISSUE: They serve nearly identical content
		require.NotEqual(t, bodyHomeStr, bodyVPCsStr, 
			"Homepage and VPCs page should serve different content")
		
		// Homepage should have dashboard-specific elements
		require.Contains(t, bodyHomeStr, "CNOC Dashboard", 
			"Homepage should contain dashboard-specific content")
		
		// VPCs page should have VPC-specific elements
		require.Contains(t, bodyVPCsStr, "Virtual Private Clouds", 
			"VPCs page should contain VPC-specific content")
		
		t.Logf("✓ Page differentiation: Homepage and VPCs page should serve different content")
	})
	
	t.Run("HomepageNavigationActive", func(t *testing.T) {
		// Test that homepage shows correct navigation state
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: Homepage navigation should show Overview/Dashboard as active
		// Check for active navigation on dashboard/overview
		require.Contains(t, bodyStr, `href="/" class="nav-link active"`, 
			"Homepage should show dashboard/overview navigation as active")
		
		// VPCs navigation should NOT be active on homepage
		require.NotContains(t, bodyStr, `href="/crds/vpcs" class="nav-link active"`, 
			"VPCs navigation should NOT be active on homepage")
		
		t.Logf("✓ Navigation state: Homepage should show correct active navigation")
	})
}

// TestVPCsPageRoutingReal validates VPCs page serves correct content
func TestVPCsPageRoutingReal(t *testing.T) {
	
	t.Run("VPCsPageTitle_ShouldShowVPCs", func(t *testing.T) {
		// Test VPCs page has correct title
		resp, err := http.Get("http://localhost:8080/crds/vpcs")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 4096)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: VPCs page should have VPCs title
		require.Contains(t, bodyStr, "<title>VPCs - CNOC</title>", 
			"VPCs page should have correct title")
		
		t.Logf("✓ VPCs page title validation: Correct")
	})
	
	t.Run("VPCsPageContent_ShouldShowVPCContent", func(t *testing.T) {
		// Test VPCs page shows VPC-specific content
		resp, err := http.Get("http://localhost:8080/crds/vpcs")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: VPCs page should show VPC content
		require.Contains(t, bodyStr, "Virtual Private Clouds (VPCs)", 
			"VPCs page should show VPC heading")
		require.Contains(t, bodyStr, "Create VPC", 
			"VPCs page should show VPC creation button")
		require.Contains(t, bodyStr, "Manage virtual network segments", 
			"VPCs page should show VPC description")
		
		t.Logf("✓ VPCs page content validation: Shows correct VPC content")
	})
	
	t.Run("VPCsPageNavigation_ShouldShowVPCsActive", func(t *testing.T) {
		// Test VPCs page shows VPCs navigation as active
		resp, err := http.Get("http://localhost:8080/crds/vpcs")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: VPCs navigation should be active
		require.Contains(t, bodyStr, `href="/crds/vpcs" class="nav-link active"`, 
			"VPCs page should show VPCs navigation as active")
		
		// Homepage navigation should NOT be active
		require.NotContains(t, bodyStr, `href="/" class="nav-link active"`, 
			"Homepage navigation should NOT be active on VPCs page")
		
		t.Logf("✓ VPCs page navigation: Shows correct active state")
	})
}