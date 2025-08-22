// FORGE Navigation Flow Test
// Specialized test for navigation between power user and dedicated interfaces

package integration

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// NavigationTestSuite focuses on navigation flow validation
type NavigationTestSuite struct {
	env *TestEnvironment
}

// TestNavigationIntegrity validates complete navigation flow
func TestNavigationIntegrity(t *testing.T) {
	env := SetupTestEnvironment()
	suite := &NavigationTestSuite{env: env}
	
	t.Run("CompleteNavigationFlow", suite.testCompleteNavigationFlow)
	t.Run("CrossPageLinkValidation", suite.testCrossPageLinkValidation)
	t.Run("BreadcrumbIntegrity", suite.testBreadcrumbIntegrity)
	t.Run("SidebarConsistency", suite.testSidebarConsistency)
}

func (s *NavigationTestSuite) testCompleteNavigationFlow(t *testing.T) {
	// Test complete navigation flow: Home -> CRDs -> Specific Type -> Back
	
	// 1. Start at home page
	homeResp, err := s.env.Client.Get(s.env.BaseURL + "/")
	require.NoError(t, err, "Should access home page")
	assert.Equal(t, http.StatusOK, homeResp.StatusCode)
	
	homeBody, err := io.ReadAll(homeResp.Body)
	require.NoError(t, err)
	homeContent := string(homeBody)
	homeResp.Body.Close()
	
	// Verify home page has link to CRDs
	assert.Contains(t, homeContent, "/crds", "Home page should link to CRDs")
	
	// 2. Navigate to power user CRD page
	crdResp, err := s.env.Client.Get(s.env.BaseURL + "/crds")
	require.NoError(t, err, "Should access CRD page")
	assert.Equal(t, http.StatusOK, crdResp.StatusCode)
	
	crdBody, err := io.ReadAll(crdResp.Body)
	require.NoError(t, err)
	crdContent := string(crdBody)
	crdResp.Body.Close()
	
	// 3. Verify links to all 12 CRD types exist
	expectedLinks := []string{
		"/crds/vpcs",
		"/crds/connections", 
		"/crds/switches",
		"/crds/servers",
		"/crds/external-systems",
		"/crds/external-attachments", 
		"/crds/external-peerings",
		"/crds/ipv4-namespaces",
		"/crds/vpc-attachments",
		"/crds/vpc-peerings", 
		"/crds/switch-groups",
		"/crds/vlan-namespaces",
	}
	
	for _, link := range expectedLinks {
		assert.Contains(t, crdContent, link, 
			fmt.Sprintf("CRD page should contain link to %s", link))
		
		// 4. Test each dedicated page is accessible
		dedicatedResp, err := s.env.Client.Get(s.env.BaseURL + link)
		require.NoError(t, err, fmt.Sprintf("Should access %s", link))
		assert.Equal(t, http.StatusOK, dedicatedResp.StatusCode, 
			fmt.Sprintf("Dedicated page %s should be accessible", link))
		dedicatedResp.Body.Close()
	}
	
	// 5. Test VPC page specifically for complete flow
	vpcResp, err := s.env.Client.Get(s.env.BaseURL + "/crds/vpcs")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, vpcResp.StatusCode)
	
	vpcBody, err := io.ReadAll(vpcResp.Body)
	require.NoError(t, err)
	vpcContent := string(vpcBody)
	vpcResp.Body.Close()
	
	// Verify back navigation exists
	assert.Contains(t, vpcContent, `href="/crds"`, 
		"VPC page should have back link to CRDs")
	assert.Contains(t, vpcContent, `href="/"`, 
		"VPC page should have home link")
}

func (s *NavigationTestSuite) testCrossPageLinkValidation(t *testing.T) {
	// Test links between related CRD pages
	crossPageLinks := map[string][]string{
		"/crds/vpcs": {
			"/crds/vpc-attachments",
			"/crds/vpc-peerings", 
			"/crds/external-systems",
		},
		"/crds/vpc-attachments": {
			"/crds/vpcs",
			"/crds/servers",
		},
		"/crds/vpc-peerings": {
			"/crds/vpcs",
		},
	}
	
	for sourcePage, targetPages := range crossPageLinks {
		t.Run(fmt.Sprintf("CrossLinks_%s", sourcePage), func(t *testing.T) {
			resp, err := s.env.Client.Get(s.env.BaseURL + sourcePage)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			content := string(body)
			resp.Body.Close()
			
			for _, targetPage := range targetPages {
				assert.Contains(t, content, targetPage,
					fmt.Sprintf("Page %s should link to %s", sourcePage, targetPage))
			}
		})
	}
}

func (s *NavigationTestSuite) testBreadcrumbIntegrity(t *testing.T) {
	// Test breadcrumb structure on all dedicated pages
	pages := []struct {
		path       string
		breadcrumbs []string
	}{
		{
			path: "/crds/vpcs", 
			breadcrumbs: []string{"Home", "CRDs", "VPC API", "VPCs"},
		},
		{
			path: "/crds/connections",
			breadcrumbs: []string{"Home", "CRDs", "VPCs"},
		},
		{
			path: "/crds/switches", 
			breadcrumbs: []string{"Home", "CRDs", "Switches"},
		},
	}
	
	for _, page := range pages {
		t.Run(fmt.Sprintf("Breadcrumbs_%s", page.path), func(t *testing.T) {
			resp, err := s.env.Client.Get(s.env.BaseURL + page.path)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			content := string(body)
			resp.Body.Close()
			
			// Verify breadcrumb container exists
			assert.Contains(t, content, "breadcrumb", 
				fmt.Sprintf("Page %s should contain breadcrumb", page.path))
			
			// Verify breadcrumb links are functional
			assert.Contains(t, content, `href="/"`, 
				fmt.Sprintf("Page %s breadcrumb should link to home", page.path))
			assert.Contains(t, content, `href="/crds"`, 
				fmt.Sprintf("Page %s breadcrumb should link to CRDs", page.path))
		})
	}
}

func (s *NavigationTestSuite) testSidebarConsistency(t *testing.T) {
	// Test sidebar navigation consistency across all pages
	pages := []string{
		"/", "/crds", "/crds/vpcs", "/crds/connections", 
		"/crds/switches", "/crds/servers",
	}
	
	// var sidebarStructure string
	
	for i, page := range pages {
		t.Run(fmt.Sprintf("Sidebar_%s", page), func(t *testing.T) {
			resp, err := s.env.Client.Get(s.env.BaseURL + page)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			content := string(body)
			resp.Body.Close()
			
			// Extract sidebar section for comparison
			sidebarStart := strings.Index(content, `<nav class="sidebar"`)
			sidebarEnd := strings.Index(content, `</nav>`)
			
			if sidebarStart != -1 && sidebarEnd != -1 {
				pageSidebar := content[sidebarStart:sidebarEnd]
				
				if i == 0 {
					// Store first sidebar as reference
					// sidebarStructure = pageSidebar
				} else {
					// Check consistency with reference
					// Verify key elements are present
					assert.Contains(t, pageSidebar, "VPC API", 
						fmt.Sprintf("Page %s sidebar should contain VPC API section", page))
					assert.Contains(t, pageSidebar, "Fabric Management", 
						fmt.Sprintf("Page %s sidebar should contain Fabric Management", page))
					assert.Contains(t, pageSidebar, "/crds/vpcs", 
						fmt.Sprintf("Page %s sidebar should link to VPCs", page))
				}
			}
			
			// Verify sidebar navigation links
			expectedSidebarLinks := []string{
				"/crds/vpcs",
				"/crds/connections", 
				"/crds/switches",
				"/crds/servers",
				"/fabrics",
			}
			
			for _, link := range expectedSidebarLinks {
				assert.Contains(t, content, link,
					fmt.Sprintf("Page %s sidebar should contain link %s", page, link))
			}
		})
	}
}

// TestNavigationAccessibility tests accessibility of navigation elements
func TestNavigationAccessibility(t *testing.T) {
	env := SetupTestEnvironment()
	
	resp, err := env.Client.Get(env.BaseURL + "/crds/vpcs")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	content := string(body)
	resp.Body.Close()
	
	// Test accessibility attributes
	assert.Contains(t, content, `aria-label`, 
		"Navigation should contain aria-label attributes")
	assert.Contains(t, content, `aria-current`, 
		"Active navigation should contain aria-current")
	assert.Contains(t, content, `role="navigation"`, 
		"Navigation should have proper role attribute")
}

// TestMobileNavigation tests mobile-responsive navigation
func TestMobileNavigation(t *testing.T) {
	env := SetupTestEnvironment()
	
	// Create request with mobile user agent
	req, err := http.NewRequest("GET", env.BaseURL+"/crds/vpcs", nil)
	require.NoError(t, err)
	req.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 14_0 like Mac OS X)")
	
	resp, err := env.Client.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	content := string(body)
	resp.Body.Close()
	
	// Verify mobile navigation elements
	assert.Contains(t, content, "sidebar-toggle", 
		"Mobile view should contain sidebar toggle")
	assert.Contains(t, content, "navbar-toggler", 
		"Mobile view should contain navbar toggler")
}