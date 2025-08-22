package web

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE Test for Issue #8: Bootstrap 5 Class Consistency
// These tests define the DESIRED state for consistent Bootstrap 5 usage
// They MUST FAIL until deprecated Bootstrap 4 classes are replaced

func TestBootstrapClassConsistencyReal(t *testing.T) {
	
	t.Run("ServersPage_ShouldUseBootstrap5BadgeClasses", func(t *testing.T) {
		// Test for Issue #8: Servers page uses deprecated badge-primary
		resp, err := http.Get("http://localhost:8080/crds/servers")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 16384)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// CURRENT ISSUE: Uses deprecated Bootstrap 4 "badge-primary"
		// DESIRED STATE: Should use Bootstrap 5 "bg-primary"
		
		// Should NOT use deprecated Bootstrap 4 badge classes
		require.NotContains(t, bodyStr, "badge-primary", 
			"Should not use deprecated Bootstrap 4 'badge-primary' class")
		require.NotContains(t, bodyStr, "badge-secondary", 
			"Should not use deprecated Bootstrap 4 'badge-secondary' class")
		require.NotContains(t, bodyStr, "badge-success", 
			"Should not use deprecated Bootstrap 4 'badge-success' class")
		require.NotContains(t, bodyStr, "badge-danger", 
			"Should not use deprecated Bootstrap 4 'badge-danger' class")
		require.NotContains(t, bodyStr, "badge-warning", 
			"Should not use deprecated Bootstrap 4 'badge-warning' class")
		require.NotContains(t, bodyStr, "badge-info", 
			"Should not use deprecated Bootstrap 4 'badge-info' class")
		require.NotContains(t, bodyStr, "badge-light", 
			"Should not use deprecated Bootstrap 4 'badge-light' class")
		require.NotContains(t, bodyStr, "badge-dark", 
			"Should not use deprecated Bootstrap 4 'badge-dark' class")
		
		// Should use Bootstrap 5 badge classes if badges exist
		if strings.Contains(bodyStr, "badge") {
			// Should use modern Bootstrap 5 classes
			modernBadgeFound := strings.Contains(bodyStr, "bg-primary") ||
								strings.Contains(bodyStr, "bg-secondary") ||
								strings.Contains(bodyStr, "bg-success") ||
								strings.Contains(bodyStr, "bg-danger") ||
								strings.Contains(bodyStr, "bg-warning") ||
								strings.Contains(bodyStr, "bg-info")
			
			require.True(t, modernBadgeFound, 
				"Should use Bootstrap 5 'bg-*' classes for badges")
		}
		
		t.Logf("✓ Servers page Bootstrap 5 consistency: No deprecated badge classes")
	})
	
	t.Run("AllPages_ShouldUseConsistentBadgeClasses", func(t *testing.T) {
		// Test all pages for Bootstrap consistency
		pages := []struct{
			url string
			name string
		}{
			{"http://localhost:8080/crds/vpcs", "VPCs"},
			{"http://localhost:8080/crds/connections", "Connections"},
			{"http://localhost:8080/crds/servers", "Servers"},
			{"http://localhost:8080/crds/switch-groups", "Switch Groups"},
			{"http://localhost:8080/crds/external-systems", "External Systems"},
		}
		
		for _, page := range pages {
			t.Run(page.name+"_BootstrapConsistency", func(t *testing.T) {
				resp, err := http.Get(page.url)
				require.NoError(t, err)
				defer resp.Body.Close()
				
				body := make([]byte, 16384)
				n, _ := resp.Body.Read(body)
				bodyStr := string(body[:n])
				
				// Check for deprecated Bootstrap 4 classes that should be updated
				deprecatedClasses := []string{
					"badge-primary", "badge-secondary", "badge-success", 
					"badge-danger", "badge-warning", "badge-info",
					"btn-outline-primary", // Should be consistent usage
				}
				
				for _, deprecatedClass := range deprecatedClasses {
					if strings.Contains(bodyStr, deprecatedClass) {
						// Allow btn-outline-* as these are still valid in Bootstrap 5
						if strings.HasPrefix(deprecatedClass, "btn-outline-") {
							continue
						}
						
						require.Fail(t, "Deprecated Bootstrap class found",
							"Page %s contains deprecated class '%s' - should use Bootstrap 5 equivalent",
							page.name, deprecatedClass)
					}
				}
				
				t.Logf("✓ %s page Bootstrap consistency validated", page.name)
			})
		}
	})
	
	t.Run("ButtonClasses_ShouldBeConsistent", func(t *testing.T) {
		// Test that button classes are used consistently across pages
		pages := []string{
			"http://localhost:8080/crds/vpcs",
			"http://localhost:8080/crds/connections", 
			"http://localhost:8080/crds/servers",
		}
		
		buttonClassUsage := make(map[string][]string)
		
		for _, pageUrl := range pages {
			resp, err := http.Get(pageUrl)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			body := make([]byte, 16384)
			n, _ := resp.Body.Read(body)
			bodyStr := string(body[:n])
			
			// Track button class usage
			if strings.Contains(bodyStr, "btn-primary") {
				buttonClassUsage["btn-primary"] = append(buttonClassUsage["btn-primary"], pageUrl)
			}
			if strings.Contains(bodyStr, "btn-info") {
				buttonClassUsage["btn-info"] = append(buttonClassUsage["btn-info"], pageUrl)
			}
		}
		
		// DESIRED STATE: Primary action buttons should use consistent classes
		// All "Create" buttons should use the same button class
		
		// If multiple pages use primary buttons, they should be consistent
		if len(buttonClassUsage["btn-primary"]) > 0 && len(buttonClassUsage["btn-info"]) > 0 {
			t.Logf("Button class usage - btn-primary: %v, btn-info: %v", 
				buttonClassUsage["btn-primary"], buttonClassUsage["btn-info"])
			
			// This is informational - we want consistency but need to decide on standard
			t.Logf("⚠️  Button classes vary across pages - should standardize primary action buttons")
		}
		
		t.Logf("✓ Button class consistency analysis completed")
	})
	
	t.Run("StatusBadges_ShouldUseConsistentColors", func(t *testing.T) {
		// Test that status badges use consistent color coding
		resp, err := http.Get("http://localhost:8080/crds/servers")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 16384)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: Status badges should follow consistent color scheme
		// Green (success) = Active/Healthy
		// Yellow (warning) = Pending/Degraded  
		// Red (danger) = Error/Failed
		// Blue (info) = Info/Unknown
		
		// If status badges exist, they should use semantic colors
		if strings.Contains(bodyStr, "badge") {
			// Status text should match badge colors semantically
			if strings.Contains(bodyStr, ">active<") || strings.Contains(bodyStr, ">healthy<") {
				require.True(t, strings.Contains(bodyStr, "bg-success"),
					"Active/Healthy status should use 'bg-success' (green) badge")
			}
			
			if strings.Contains(bodyStr, ">error<") || strings.Contains(bodyStr, ">failed<") {
				require.True(t, strings.Contains(bodyStr, "bg-danger"),
					"Error/Failed status should use 'bg-danger' (red) badge")
			}
			
			if strings.Contains(bodyStr, ">pending<") || strings.Contains(bodyStr, ">degraded<") {
				require.True(t, strings.Contains(bodyStr, "bg-warning"),
					"Pending/Degraded status should use 'bg-warning' (yellow) badge")
			}
		}
		
		t.Logf("✓ Status badge color consistency validated")
	})
}