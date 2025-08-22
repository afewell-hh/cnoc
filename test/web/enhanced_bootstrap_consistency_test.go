package web

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE Test for Bootstrap 4/5 Class Consistency Issues
// These tests define the DESIRED state for consistent Bootstrap 5 usage
// CURRENT ISSUE: Mixing Bootstrap 4 and Bootstrap 5 classes causing styling inconsistencies

func TestBootstrapConsistency(t *testing.T) {

	pages := []struct{
		url  string
		name string
	}{
		{"http://localhost:8080/", "Homepage"},
		{"http://localhost:8080/crds/vpcs", "VPCs"},
		{"http://localhost:8080/crds/connections", "Connections"},
		{"http://localhost:8080/crds/servers", "Servers"},
	}

	// Bootstrap 4 classes that should be replaced with Bootstrap 5 equivalents
	bootstrap4Classes := map[string]string{
		"badge-primary":   "bg-primary",
		"badge-secondary": "bg-secondary", 
		"badge-success":   "bg-success",
		"badge-danger":    "bg-danger",
		"badge-warning":   "bg-warning",
		"badge-info":      "bg-info",
		"badge-light":     "bg-light",
		"badge-dark":      "bg-dark",
		"text-left":       "text-start",
		"text-right":      "text-end",
		"float-left":      "float-start",
		"float-right":     "float-end",
		"ml-":             "ms-",
		"mr-":             "me-",
		"pl-":             "ps-",
		"pr-":             "pe-",
	}

	for _, page := range pages {
		t.Run(page.name+"_Bootstrap5Consistency", func(t *testing.T) {
			resp, err := http.Get(page.url)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			totalBootstrap4Issues := 0
			issueDetails := []string{}
			
			// Check for Bootstrap 4 classes that should be Bootstrap 5
			for oldClass, newClass := range bootstrap4Classes {
				// Count occurrences of old class
				oldClassCount := strings.Count(bodyStr, oldClass)
				if oldClassCount > 0 {
					totalBootstrap4Issues += oldClassCount
					issueDetails = append(issueDetails, 
						"Found "+oldClass+" (should be "+newClass+") x"+string(rune(oldClassCount+'0')))
				}
			}
			
			// DESIRED STATE: Should use Bootstrap 5 classes exclusively
			require.Equal(t, 0, totalBootstrap4Issues, 
				"Should not find Bootstrap 4 classes on %s page. Issues found: %v", page.name, issueDetails)
			
			t.Logf("✓ %s: Bootstrap 5 consistency validated (%d issues found)", page.name, totalBootstrap4Issues)
		})
	}

	t.Run("BadgeClasses_ShouldUseBootstrap5", func(t *testing.T) {
		// Specific test for badge class consistency across all pages
		for _, page := range pages {
			resp, err := http.Get(page.url)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// Find all badge classes
			badgeRe := regexp.MustCompile(`class="[^"]*badge[^"]*"`)
			badgeMatches := badgeRe.FindAllString(bodyStr, -1)
			
			bootstrap4BadgeCount := 0
			for _, badge := range badgeMatches {
				// Check if this badge uses Bootstrap 4 style
				if strings.Contains(badge, "badge-primary") || 
				   strings.Contains(badge, "badge-secondary") ||
				   strings.Contains(badge, "badge-success") ||
				   strings.Contains(badge, "badge-danger") ||
				   strings.Contains(badge, "badge-warning") ||
				   strings.Contains(badge, "badge-info") {
					bootstrap4BadgeCount++
				}
			}
			
			// DESIRED STATE: All badges should use Bootstrap 5 classes
			require.Equal(t, 0, bootstrap4BadgeCount, 
				"All badges on %s should use Bootstrap 5 classes (bg-* instead of badge-*)", page.url)
		}
	})

	t.Run("NavigationBadges_ShouldHaveConsistentStyling", func(t *testing.T) {
		// Test that sidebar navigation badges use consistent styling
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Find all navigation badge classes
		navBadgeRe := regexp.MustCompile(`<span class="nav-badge[^"]*"`)
		navBadgeMatches := navBadgeRe.FindAllString(bodyStr, -1)
		
		if len(navBadgeMatches) > 0 {
			// All navigation badges should have consistent class structure
			consistentNavBadges := true
			for _, badge := range navBadgeMatches {
				// Check for consistent nav-badge class (should be the same across all)
				if !strings.Contains(badge, `class="nav-badge"`) {
					consistentNavBadges = false
					break
				}
			}
			
			// DESIRED STATE: All navigation badges should have consistent classes
			require.True(t, consistentNavBadges, 
				"All navigation badges should have consistent class structure")
		}
		
		t.Logf("✓ Found %d navigation badges with consistent styling", len(navBadgeMatches))
	})
}