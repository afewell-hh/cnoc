package web

import (
	"io"
	"net/http"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD Test for Bootstrap 4/5 Consistency Issue on Servers Page
// CURRENT ISSUE: Server type badges use Bootstrap 4 classes instead of Bootstrap 5

func TestBootstrapConsistencyServerPage(t *testing.T) {

	t.Run("ServerPage_ShouldUseBootstrap5BadgeClasses", func(t *testing.T) {
		// Test that Servers page uses Bootstrap 5 badge classes consistently
		resp, err := http.Get("http://localhost:8080/crds/servers")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err, "Should read full response body")
		bodyStr := string(body)
		
		// Look for Bootstrap 4 badge classes (should NOT exist)
		bootstrap4BadgeRe := regexp.MustCompile(`<span class="badge badge-(primary|secondary|success|danger|warning|info|light|dark)"`)
		bootstrap4Matches := bootstrap4BadgeRe.FindAllString(bodyStr, -1)
		
		// Look for Bootstrap 5 badge classes (should exist)
		bootstrap5BadgeRe := regexp.MustCompile(`<span class="badge bg-(primary|secondary|success|danger|warning|info|light|dark)"`)
		bootstrap5Matches := bootstrap5BadgeRe.FindAllString(bodyStr, -1)
		
		// DESIRED STATE: Should NOT have Bootstrap 4 badge classes
		require.Equal(t, 0, len(bootstrap4Matches),
			"Should not use Bootstrap 4 badge classes (badge-*) on servers page. Found: %v", bootstrap4Matches)
		
		// DESIRED STATE: Should have Bootstrap 5 badge classes
		require.Greater(t, len(bootstrap5Matches), 0,
			"Should use Bootstrap 5 badge classes (bg-*) on servers page")
		
		t.Logf("✓ Found %d Bootstrap 5 badges, %d Bootstrap 4 badges (should be 0)", 
			len(bootstrap5Matches), len(bootstrap4Matches))
	})

	t.Run("ServerTypeBadges_ShouldUseBootstrap5Classes", func(t *testing.T) {
		// Test specifically that server type badges use Bootstrap 5 classes
		resp, err := http.Get("http://localhost:8080/crds/servers")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for server type badges specifically (these were the problem)
		serverTypeBadgeRe := regexp.MustCompile(`<span class="badge (badge-|bg-)(primary|secondary|success|info)"[^>]*>.*?(compute|storage|network|control).*?</span>`)
		typeMatches := serverTypeBadgeRe.FindAllStringSubmatch(bodyStr, -1)
		
		for _, match := range typeMatches {
			badgeClass := match[1] // Should be "bg-" not "badge-"
			serverType := match[3] // The server type (compute, storage, etc.)
			
			// DESIRED STATE: Server type badges should use "bg-" prefix (Bootstrap 5)
			require.Equal(t, "bg-", badgeClass, 
				"Server type '%s' should use Bootstrap 5 class 'bg-*' not 'badge-*'", serverType)
		}
		
		if len(typeMatches) > 0 {
			t.Logf("✓ Validated %d server type badges for Bootstrap 5 consistency", len(typeMatches))
		}
	})

	t.Run("OtherBadges_ShouldMaintainBootstrap5Consistency", func(t *testing.T) {
		// Test that other badges on servers page are also Bootstrap 5 consistent
		resp, err := http.Get("http://localhost:8080/crds/servers")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for all badge usage patterns
		allBadgeRe := regexp.MustCompile(`<span class="badge ([^"]+)"`)
		allMatches := allBadgeRe.FindAllStringSubmatch(bodyStr, -1)
		
		bootstrap4Count := 0
		bootstrap5Count := 0
		
		for _, match := range allMatches {
			badgeClasses := match[1]
			
			if regexp.MustCompile(`badge-(primary|secondary|success|danger|warning|info|light|dark)`).MatchString(badgeClasses) {
				bootstrap4Count++
				t.Logf("❌ Found Bootstrap 4 badge: %s", badgeClasses)
			} else if regexp.MustCompile(`bg-(primary|secondary|success|danger|warning|info|light|dark)`).MatchString(badgeClasses) {
				bootstrap5Count++
			}
		}
		
		// DESIRED STATE: Should have only Bootstrap 5 badges, no Bootstrap 4
		require.Equal(t, 0, bootstrap4Count, 
			"Should not have any Bootstrap 4 badge classes on servers page")
		require.Greater(t, bootstrap5Count, 0, 
			"Should have Bootstrap 5 badge classes on servers page")
		
		t.Logf("✓ Badge consistency: %d Bootstrap 5, %d Bootstrap 4 (should be 0)", 
			bootstrap5Count, bootstrap4Count)
	})
}

func TestBootstrapConsistencyAcrossPages(t *testing.T) {

	t.Run("AllPages_ShouldUseConsistentBootstrap5", func(t *testing.T) {
		// Test that all CRD pages use Bootstrap 5 consistently
		pages := []struct {
			url   string
			name  string
		}{
			{"/crds/servers", "Servers"},
			{"/crds/vpcs", "VPCs"},
			{"/crds/connections", "Connections"},
			{"/crds/switch-groups", "Switch Groups"},
		}
		
		totalBootstrap4 := 0
		totalBootstrap5 := 0
		
		for _, page := range pages {
			resp, err := http.Get("http://localhost:8080" + page.url)
			require.NoError(t, err, "Should access %s page", page.name)
			defer resp.Body.Close()
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// Count Bootstrap classes on this page
			bootstrap4Count := len(regexp.MustCompile(`badge-(primary|secondary|success|danger|warning|info)`).FindAllString(bodyStr, -1))
			bootstrap5Count := len(regexp.MustCompile(`bg-(primary|secondary|success|danger|warning|info)`).FindAllString(bodyStr, -1))
			
			totalBootstrap4 += bootstrap4Count
			totalBootstrap5 += bootstrap5Count
			
			t.Logf("%s page: %d Bootstrap 5, %d Bootstrap 4", page.name, bootstrap5Count, bootstrap4Count)
		}
		
		// DESIRED STATE: No Bootstrap 4 classes across all pages
		require.Equal(t, 0, totalBootstrap4, 
			"Should not have Bootstrap 4 badge classes across any CRD pages")
		require.Greater(t, totalBootstrap5, 0, 
			"Should have Bootstrap 5 badge classes across CRD pages")
		
		t.Logf("✓ Overall consistency: %d Bootstrap 5, %d Bootstrap 4 (should be 0) across all pages", 
			totalBootstrap5, totalBootstrap4)
	})
}