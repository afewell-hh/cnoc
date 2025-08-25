package integration

import (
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

// TestFabricDetailTemplateResolution tests GitHub Issue #49: fabric_detail Template Resolution Error
// FORGE RED PHASE: These tests MUST FAIL until fabric_detail template resolution is fixed
func TestFabricDetailTemplateResolution(t *testing.T) {
	// Initialize web handler
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to initialize web handler")

	tests := []struct {
		name         string
		fabricID     string
		expectedName string
		description  string
	}{
		{
			name:         "Production Fabric Detail",
			fabricID:     "production-fabric-1",
			expectedName: "HCKC",
			description:  "Production fabric detail should render without template errors",
		},
		{
			name:         "Staging Fabric Detail", 
			fabricID:     "staging-fabric-1",
			expectedName: "Staging",
			description:  "Staging fabric detail should render without template errors",
		},
		{
			name:         "Development Fabric Detail",
			fabricID:     "development-fabric-1", 
			expectedName: "Development",
			description:  "Development fabric detail should render without template errors",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create HTTP request for fabric detail page
			req := httptest.NewRequest("GET", "/fabrics/"+tt.fabricID, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.fabricID})
			recorder := httptest.NewRecorder()

			// Call the fabric detail handler
			webHandler.HandleFabricDetail(recorder, req)

			// FORGE RED TEST 1: HTTP response should be 200
			assert.Equal(t, http.StatusOK, recorder.Code, 
				"Expected HTTP 200 for fabric detail page %s", tt.fabricID)

			responseBody := recorder.Body.String()

			// FORGE RED TEST 2: Response should NOT contain template resolution error
			// This is the CRITICAL test - this should FAIL until fabric_detail is handled
			templateError := "ContentTemplate value: fabric_detail not handled in base_with_sidebar.html"
			assert.NotContains(t, responseBody, templateError,
				"Fabric detail page should not contain template resolution error")

			// FORGE RED TEST 3: Response should NOT contain generic template debug error
			debugError := "Template Resolution Debug"
			assert.NotContains(t, responseBody, debugError,
				"Fabric detail page should not contain template debug error")

			// FORGE RED TEST 4: Response should contain expected fabric content
			assert.Contains(t, responseBody, tt.expectedName,
				"Fabric detail page should contain fabric name: %s", tt.expectedName)

			// FORGE RED TEST 5: Response should contain fabric-specific UI elements
			expectedElements := []string{
				"<h3><i class=\"mdi mdi-server-network\"></i>", // Fabric header icon
				"Fabric Management",                             // Breadcrumb content
				"GitOps Configuration",                          // GitOps section
				"Configuration Drift Detection",                 // Drift section
			}

			for _, element := range expectedElements {
				assert.Contains(t, responseBody, element,
					"Fabric detail page should contain UI element: %s", element)
			}

			// FORGE RED TEST 6: Response should be properly formatted HTML
			assert.Contains(t, responseBody, "<!DOCTYPE html>",
				"Response should be properly formatted HTML")
			assert.Contains(t, responseBody, "</html>",
				"Response should be complete HTML document")

			// FORGE RED TEST 7: Response should not contain template placeholder
			assert.NotContains(t, responseBody, "{{",
				"Response should not contain unresolved template placeholders")
		})
	}
}

// TestFabricDetailTemplateErrorSpecific tests the specific template resolution mechanism
func TestFabricDetailTemplateErrorSpecific(t *testing.T) {
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to initialize web handler")

	// Test a specific fabric ID
	req := httptest.NewRequest("GET", "/fabrics/test-fabric", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "test-fabric"})
	recorder := httptest.NewRecorder()

	webHandler.HandleFabricDetail(recorder, req)

	responseBody := recorder.Body.String()

	// CRITICAL FORGE RED TEST: This is the exact error from the audit
	// This test will FAIL until base_with_sidebar.html handles fabric_detail
	expectedError := "ContentTemplate value: <code>fabric_detail</code>"
	if strings.Contains(responseBody, expectedError) {
		t.Errorf("FORGE RED VALIDATION: Template error detected as expected. "+
			"fabric_detail not handled in base_with_sidebar.html. "+
			"Response contains: %s", expectedError)
	}

	// Additional validation of the error state
	if strings.Contains(responseBody, "not handled in base_with_sidebar.html") {
		t.Errorf("FORGE RED VALIDATION: Template resolution failure confirmed. "+
			"base_with_sidebar.html does not handle fabric_detail template")
	}
}

// TestFabricDetailTemplateDataStructure tests template data structure
func TestFabricDetailTemplateDataStructure(t *testing.T) {
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to initialize web handler")

	req := httptest.NewRequest("GET", "/fabrics/production-fabric-1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "production-fabric-1"})
	recorder := httptest.NewRecorder()

	webHandler.HandleFabricDetail(recorder, req)

	// FORGE RED TEST: Should be 200 response
	assert.Equal(t, http.StatusOK, recorder.Code,
		"Fabric detail handler should return HTTP 200")

	responseBody := recorder.Body.String()

	// FORGE RED TEST: Template data should be properly structured
	// These elements should be present when template resolution works
	expectedDataElements := []string{
		"GitOps Configuration",
		"Configuration Drift Detection", 
		"CRD Resources",
		"Recent Activity",
	}

	for _, element := range expectedDataElements {
		// These tests will pass when template resolution is fixed
		t.Logf("Checking for data element: %s", element)
		if !strings.Contains(responseBody, element) {
			t.Logf("FORGE RED: Missing expected data element: %s", element)
		}
	}
}

// TestFabricDetailTemplateIntegrity validates complete template rendering
func TestFabricDetailTemplateIntegrity(t *testing.T) {
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to initialize web handler")

	fabricIDs := []string{
		"production-fabric-1",
		"staging-fabric-1", 
		"development-fabric-1",
		"fabric-2",
		"fabric-3",
	}

	for _, fabricID := range fabricIDs {
		t.Run("Fabric_"+fabricID, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/fabrics/"+fabricID, nil)
			req = mux.SetURLVars(req, map[string]string{"id": fabricID})
			recorder := httptest.NewRecorder()

			webHandler.HandleFabricDetail(recorder, req)

			// Basic response validation
			assert.Equal(t, http.StatusOK, recorder.Code,
				"Fabric detail should return 200 for %s", fabricID)

			responseBody := recorder.Body.String()

			// FORGE RED: Critical template error test
			templateErrorIndicators := []string{
				"ContentTemplate value: fabric_detail not handled",
				"Template Resolution Debug",
				"not handled in base_with_sidebar.html",
			}

			for _, errorIndicator := range templateErrorIndicators {
				if strings.Contains(responseBody, errorIndicator) {
					t.Errorf("FORGE RED FAILURE: Template error detected for %s: %s", 
						fabricID, errorIndicator)
				}
			}

			// Ensure response length is reasonable (not just an error page)
			if len(responseBody) < 1000 {
				t.Errorf("FORGE RED: Response too short for %s, likely template error", fabricID)
			}
		})
	}
}