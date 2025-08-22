package web

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD: Navigation Highlighting Validation
// Issue: VPCs nav link perpetually highlighted regardless of active page

func TestNavigationHighlighting_VPCLinkActive(t *testing.T) {
	// RED: This test should FAIL initially because VPCs link stays highlighted
	
	pages := []struct {
		name        string
		url         string
		shouldHighlightVPCs bool
	}{
		{"Dashboard", "http://localhost:8080/", false},
		{"VPCs", "http://localhost:8080/crds/vpcs", true},
		{"Connections", "http://localhost:8080/crds/connections", false},
		{"Servers", "http://localhost:8080/crds/servers", false},
		{"Switches", "http://localhost:8080/crds/switches", false},
		{"All CRDs", "http://localhost:8080/crds", false},
	}
	
	for _, page := range pages {
		t.Run(page.name+"_VPC_Navigation_State", func(t *testing.T) {
			resp, err := http.Get(page.url)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			require.Equal(t, http.StatusOK, resp.StatusCode,
				"Page %s should return 200 OK", page.url)
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// Look for VPCs navigation link with active class
			vpcNavPattern := regexp.MustCompile(`<a[^>]*href="/crds/vpcs"[^>]*class="[^"]*active[^"]*"`)
			vpcNavActive := vpcNavPattern.MatchString(bodyStr)
			
			if page.shouldHighlightVPCs {
				require.True(t, vpcNavActive,
					"Page %s: VPCs nav link should be highlighted (have 'active' class)", page.name)
			} else {
				require.False(t, vpcNavActive,
					"Page %s: VPCs nav link should NOT be highlighted (should not have 'active' class)", page.name)
			}
			
			t.Logf("✅ Page %s: VPCs link highlighting state correct", page.name)
		})
	}
}

func TestNavigationHighlighting_CorrectPageActive(t *testing.T) {
	// Each page should have its own nav link highlighted correctly
	
	pages := []struct {
		name           string
		url            string
		expectedActive string // The nav link that should be active
	}{
		{"Dashboard", "http://localhost:8080/", "Dashboard"},
		{"VPCs", "http://localhost:8080/crds/vpcs", "VPCs"},
		{"Connections", "http://localhost:8080/crds/connections", "Connections"},
		{"Servers", "http://localhost:8080/crds/servers", "Servers"},
		{"Switches", "http://localhost:8080/crds/switches", "Switches"},
		{"All CRDs", "http://localhost:8080/crds", "All CRDs"},
	}
	
	for _, page := range pages {
		t.Run(page.name+"_Correct_Active_State", func(t *testing.T) {
			resp, err := http.Get(page.url)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// Count total active navigation links
			activeNavPattern := regexp.MustCompile(`<a[^>]*class="[^"]*nav-link[^"]*active[^"]*"`)
			activeMatches := activeNavPattern.FindAllString(bodyStr, -1)
			
			// Should have exactly one active nav link
			require.Equal(t, 1, len(activeMatches),
				"Page %s should have exactly 1 active nav link, found %d", page.name, len(activeMatches))
			
			// The active link should contain the expected text
			activeLink := activeMatches[0]
			require.True(t, strings.Contains(bodyStr[strings.Index(bodyStr, activeLink):strings.Index(bodyStr, activeLink)+200], page.expectedActive),
				"Page %s: Active nav link should contain '%s'", page.name, page.expectedActive)
			
			t.Logf("✅ Page %s: Exactly one nav link active (%s)", page.name, page.expectedActive)
		})
	}
}

func TestNavigationHighlighting_NoDoubleHighlighting(t *testing.T) {
	// Ensure no page has multiple nav links highlighted simultaneously
	
	testPages := []string{
		"http://localhost:8080/",
		"http://localhost:8080/crds/vpcs",
		"http://localhost:8080/crds/connections",
		"http://localhost:8080/crds",
	}
	
	for _, pageURL := range testPages {
		t.Run("No_Double_Highlighting_"+pageURL, func(t *testing.T) {
			resp, err := http.Get(pageURL)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// Extract all nav-link elements with active class
			activeNavPattern := regexp.MustCompile(`<a[^>]*class="[^"]*nav-link[^"]*active[^"]*"[^>]*>[^<]*</a>`)
			activeLinks := activeNavPattern.FindAllString(bodyStr, -1)
			
			require.True(t, len(activeLinks) <= 1,
				"Page %s has %d active nav links (should be max 1): %v", 
				pageURL, len(activeLinks), activeLinks)
		})
	}
}