package web

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE Test for Sidebar Navigation Badge Issues
// These tests define the DESIRED state for sidebar navigation badges
// CURRENT ISSUE: All sidebar navigation badges show "0" across all pages

func TestSidebarNavigationReal(t *testing.T) {

	t.Run("SidebarBadges_ShouldShowRealCounts", func(t *testing.T) {
		// Test that sidebar navigation badges show actual counts, not all zeros
		pages := []struct{
			url  string
			name string
		}{
			{"http://localhost:8080/", "Homepage"},
			{"http://localhost:8080/crds/vpcs", "VPCs"},
			{"http://localhost:8080/crds/connections", "Connections"},
			{"http://localhost:8080/crds/servers", "Servers"},
		}
		
		for _, page := range pages {
			t.Run(page.name+"_SidebarBadges", func(t *testing.T) {
				resp, err := http.Get(page.url)
				require.NoError(t, err)
				defer resp.Body.Close()
				
				// Read the full response body
				body, err := io.ReadAll(resp.Body)
				require.NoError(t, err, "Should read full response body")
				bodyStr := string(body)
				
				// CURRENT ISSUE: All badges show "0"
				// DESIRED STATE: At least some badges should show non-zero values or be hidden
				
				// Find all sidebar navigation badges
				badgeRe := regexp.MustCompile(`<span class="nav-badge">(\d+)</span>`)
				matches := badgeRe.FindAllStringSubmatch(bodyStr, -1)
				
				require.Greater(t, len(matches), 0, "Should find sidebar navigation badges")
				
				// Count how many badges show "0"
				zeroBadges := 0
				totalBadges := len(matches)
				
				for _, match := range matches {
					if match[1] == "0" {
						zeroBadges++
					}
				}
				
				// DESIRED STATE: Not ALL badges should show "0"
				// Either some should show real counts, or zero-count badges should be hidden
				require.Less(t, zeroBadges, totalBadges, 
					"Not all navigation badges should show '0' - either show real counts or hide empty badges")
				
				t.Logf("✓ %s: Found %d badges, %d showing zero", page.name, totalBadges, zeroBadges)
			})
		}
	})

	t.Run("FabricBadge_ShouldShowFabricCount", func(t *testing.T) {
		// Test specific fabric badge
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for fabric navigation badge specifically
		fabricBadgeRe := regexp.MustCompile(`href="/fabrics".*?<span class="nav-badge">(\d+)</span>`)
		matches := fabricBadgeRe.FindStringSubmatch(bodyStr)
		
		if len(matches) >= 2 {
			fabricCount := matches[1]
			// CURRENT ISSUE: Shows "0" even when fabrics should exist
			// DESIRED STATE: Should show actual fabric count or be hidden if zero
			require.NotEqual(t, "0", fabricCount, 
				"Fabric badge should not show '0' when system should have fabric data")
		}
	})

	t.Run("VPCBadge_ShouldShowVPCCount", func(t *testing.T) {
		// Test specific VPC badge
		resp, err := http.Get("http://localhost:8080/crds/vpcs")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for VPC navigation badge
		vpcBadgeRe := regexp.MustCompile(`href="/crds/vpcs".*?<span class="nav-badge">(\d+)</span>`)
		matches := vpcBadgeRe.FindStringSubmatch(bodyStr)
		
		if len(matches) >= 2 {
			vpcCount := matches[1]
			// Check if page has VPC data but badge shows 0
			if strings.Contains(bodyStr, "VPC") && strings.Contains(bodyStr, "Create VPC") {
				// DESIRED STATE: Should show sample/demo VPC count for demo purposes
				require.NotEqual(t, "0", vpcCount, 
					"VPC badge should show sample count when VPC page has demo content")
			}
		}
	})
}