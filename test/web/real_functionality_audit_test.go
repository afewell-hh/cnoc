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

// TestRealSystemFunctionality - COLLEGE LEVEL validation that actually tests what the user experiences
func TestRealSystemFunctionality(t *testing.T) {
	// FORGE Red Phase: Define what the user should actually experience
	
	crdPages := []struct{
		name string
		path string
		mustHaveSidebar bool
		mustHaveContent bool
		expectedContentKeywords []string
	}{
		{"VPC List", "/crds/vpcs", true, true, []string{"VPC", "Virtual Private Cloud"}},
		{"Connections List", "/crds/connections", true, true, []string{"Connection", "Layer"}},
		{"Switches List", "/crds/switches", true, true, []string{"Switch", "Network"}},
		{"Servers List", "/crds/servers", true, true, []string{"Server", "Host"}},
		{"External Systems", "/crds/external-systems", true, true, []string{"External", "System"}},
		{"External Attachments", "/crds/external-attachments", true, true, []string{"Attachment", "External"}},
		{"External Peerings", "/crds/external-peerings", true, true, []string{"Peering", "BGP"}},
		{"IPv4 Namespaces", "/crds/ipv4-namespaces", true, true, []string{"IPv4", "Namespace"}},
		{"VPC Attachments", "/crds/vpc-attachments", true, true, []string{"VPC", "Attachment"}},
		{"VPC Peerings", "/crds/vpc-peerings", true, true, []string{"VPC", "Peering"}},
		{"Switch Groups", "/crds/switch-groups", true, true, []string{"Switch", "Group"}},
		{"VLAN Namespaces", "/crds/vlan-namespaces", true, true, []string{"VLAN", "Namespace"}},
	}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	failureCount := 0
	
	for _, page := range crdPages {
		t.Run("Full functionality test: "+page.name, func(t *testing.T) {
			// Make actual HTTP request
			resp, err := http.Get(server.URL + page.path)
			require.NoError(t, err, "Failed to make HTTP request to %s", page.path)
			defer resp.Body.Close()
			
			// Validate HTTP response
			assert.Equal(t, http.StatusOK, resp.StatusCode, 
				"Page %s returned wrong status code", page.path)
			
			// Read full response
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err, "Failed to read response body")
			bodyStr := string(bodyBytes)
			
			// CRITICAL TEST: Must have both sidebar AND content
			hasSidebar := strings.Contains(bodyStr, `<nav class="sidebar"`) && 
						 strings.Contains(bodyStr, `</nav>`)
			hasMainContent := strings.Contains(bodyStr, `<main class="main-content"`) && 
							 strings.Contains(bodyStr, `</main>`)
			
			if page.mustHaveSidebar {
				if !hasSidebar {
					failureCount++
					t.Errorf("❌ CRITICAL FAILURE: Page %s missing sidebar navigation", page.path)
				} else {
					t.Logf("✅ Page %s has sidebar", page.path)
				}
			}
			
			if page.mustHaveContent {
				if !hasMainContent {
					failureCount++
					t.Errorf("❌ CRITICAL FAILURE: Page %s missing main content area", page.path)
				} else {
					t.Logf("✅ Page %s has main content", page.path)
				}
			}
			
			// Check for complete page structure
			isCompleteHTML := strings.HasPrefix(bodyStr, "<!DOCTYPE html>") &&
							 strings.HasSuffix(strings.TrimSpace(bodyStr), "</html>")
			
			if !isCompleteHTML {
				failureCount++
				t.Errorf("❌ CRITICAL FAILURE: Page %s has incomplete HTML structure", page.path)
				t.Logf("Page starts with: %s", bodyStr[:min(200, len(bodyStr))])
				t.Logf("Page ends with: %s", bodyStr[max(0, len(bodyStr)-200):])
			}
			
			// Check response size - pages should be substantial
			if len(bodyBytes) < 5000 {
				t.Errorf("⚠️  WARNING: Page %s seems too small (%d bytes) - may be broken", 
					page.path, len(bodyBytes))
			}
			
			// Check for template execution errors
			if strings.Contains(bodyStr, "template:") && strings.Contains(bodyStr, "executing") {
				failureCount++
				t.Errorf("❌ CRITICAL FAILURE: Page %s has template execution error", page.path)
			}
		})
	}
	
	// Overall system assessment
	t.Run("System Assessment", func(t *testing.T) {
		if failureCount > 0 {
			t.Errorf("❌ SYSTEM FAILURE: %d critical issues found across CRD pages", failureCount)
			t.Error("The sidebar navigation system is NOT working properly")
		} else {
			t.Log("✅ All CRD pages have proper sidebar and content rendering")
		}
	})
}

// TestTemplateExecutionDetailed - Tests to catch template execution failures
func TestTemplateExecutionDetailed(t *testing.T) {
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	testPages := []string{
		"/crds/vpcs",
		"/crds/connections", 
		"/crds/switches",
		"/crds/servers",
	}
	
	for _, path := range testPages {
		t.Run("Template execution for "+path, func(t *testing.T) {
			resp, err := http.Get(server.URL + path)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(bodyBytes)
			
			// Check for signs that template fell back to direct rendering
			// (which means sidebar template failed)
			if strings.Contains(bodyStr, `navbar-expand-lg`) && !strings.Contains(bodyStr, `<nav class="sidebar"`) {
				t.Errorf("❌ Page %s fell back to old navbar template - sidebar template failed", path)
			}
			
			// Check for incomplete rendering (truncated pages)
			if !strings.Contains(bodyStr, "</html>") {
				t.Errorf("❌ Page %s has truncated/incomplete HTML", path)
			}
			
			// Look for template error indicators in logs
			if strings.Contains(bodyStr, "can't evaluate field") {
				t.Errorf("❌ Page %s has template field evaluation errors", path)
			}
		})
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}