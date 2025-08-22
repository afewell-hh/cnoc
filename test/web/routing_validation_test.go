package web

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD: Routing Configuration Validation
// Issue identified in audit checklist: /crds shows VPC content instead of CRD overview

func TestRoutingValidation_CRDOverview(t *testing.T) {
	// RED: This test should FAIL initially because /crds currently redirects to VPCs
	
	t.Run("CRDs_Overview_Route_Should_Show_CRD_List", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/crds")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode, 
			"CRDs overview endpoint should return 200 OK")
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should contain CRD overview content, not VPC-specific content
		require.Contains(t, bodyStr, "All CRDs", 
			"CRDs overview page should contain 'All CRDs' heading")
		
		// Should NOT contain VPC-specific elements in main content
		require.NotContains(t, bodyStr, "Create VPC", 
			"CRDs overview should NOT contain VPC-specific actions")
		
		// Check that main heading is correct (this indicates the right template is loading)
		require.Contains(t, bodyStr, "mdi-kubernetes", 
			"CRDs overview should contain kubernetes icon indicating correct template")
		
		// Should contain overview of all CRD types
		expectedCRDTypes := []string{
			"VPCs", "Connections", "Servers", "Switches", 
			"External Systems", "Switch Groups", "VLAN Namespaces",
		}
		
		for _, crdType := range expectedCRDTypes {
			require.Contains(t, bodyStr, crdType,
				"CRDs overview should reference %s", crdType)
		}
	})
	
	t.Run("External_Systems_Route_Should_Not_Redirect", func(t *testing.T) {
		// Issue: /crds/externals returns HTTP 301 redirect
		resp, err := http.Get("http://localhost:8080/crds/externals")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode,
			"External Systems endpoint should return 200 OK, not redirect (301)")
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		require.Contains(t, bodyStr, "External Systems",
			"External Systems page should contain proper heading")
	})
}

func TestRoutingValidation_NavigationConsistency(t *testing.T) {
	// Ensure proper navigation state for all routes
	
	routes := []struct {
		name     string
		url      string
		expected string
	}{
		{"Dashboard", "http://localhost:8080/", "Dashboard"},
		{"VPCs", "http://localhost:8080/crds/vpcs", "VPCs"},
		{"Connections", "http://localhost:8080/crds/connections", "Connections"},
		{"Servers", "http://localhost:8080/crds/servers", "Servers"},
		{"Switches", "http://localhost:8080/crds/switches", "Switches"},
		{"External Systems", "http://localhost:8080/crds/externals", "External Systems"},
		{"All CRDs", "http://localhost:8080/crds", "All CRDs"},
	}
	
	for _, route := range routes {
		t.Run(route.name+"_Navigation_Active_State", func(t *testing.T) {
			resp, err := http.Get(route.url)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			require.Equal(t, http.StatusOK, resp.StatusCode,
				"Route %s should return 200 OK", route.url)
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// Check for active navigation state
			activePattern := `class="nav-link active"`
			require.True(t, strings.Contains(bodyStr, activePattern),
				"Route %s should have active navigation element", route.url)
		})
	}
}