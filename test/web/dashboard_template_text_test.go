package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
)

// TestDashboardFabricManagementText validates that the dashboard shows the correct
// "Manage fabric deployments and configurations." text instead of the wrong
// "Manage 2 fabric installations." text
func TestDashboardFabricManagementText(t *testing.T) {
	t.Log("🧪 FORGE RED Phase: Testing dashboard fabric management text")
	
	// Initialize test environment
	metricsCollector := monitoring.NewMetricsCollector()
	
	// Create web handler with proper template loading
	webHandler, err := web.NewWebHandler(metricsCollector)
	if err != nil {
		t.Fatalf("Failed to create web handler: %v", err)
	}
	
	// Create test request for dashboard
	req, err := http.NewRequestWithContext(context.Background(), "GET", "/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	
	// Create response recorder
	rr := httptest.NewRecorder()
	
	// Execute dashboard handler
	webHandler.HandleDashboard(rr, req)
	
	// Verify HTTP status
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Dashboard handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
	
	// Get response body
	responseBody := rr.Body.String()
	
	// CRITICAL TEST: Verify the CORRECT text is present
	expectedText := "Manage fabric deployments and configurations."
	if !strings.Contains(responseBody, expectedText) {
		t.Errorf("❌ FORGE RED: Dashboard response missing expected text: %q", expectedText)
		t.Logf("📄 Response body contains: %v", responseBody)
	}
	
	// CRITICAL TEST: Verify the WRONG text is NOT present
	wrongText := "Manage 2 fabric installations."
	if strings.Contains(responseBody, wrongText) {
		t.Errorf("❌ FORGE RED: Dashboard response contains incorrect text: %q", wrongText)
		t.Logf("📄 This text should not be in the response!")
	}
	
	// Additional validation: Check that fabric management card is present
	fabricCardTitle := "Fabric Management"
	if !strings.Contains(responseBody, fabricCardTitle) {
		t.Errorf("❌ Dashboard missing Fabric Management card title")
	}
	
	t.Log("✅ FORGE RED Phase: Dashboard template text validation complete")
}

// TestDashboardTemplateIntegrity validates that template loading is working correctly
func TestDashboardTemplateIntegrity(t *testing.T) {
	t.Log("🧪 FORGE Template Integrity Test")
	
	// Initialize test environment
	metricsCollector := monitoring.NewMetricsCollector()
	
	// Create web handler
	webHandler, err := web.NewWebHandler(metricsCollector)
	if err != nil {
		t.Fatalf("Failed to create web handler: %v", err)
	}
	
	// Create test request
	req, err := http.NewRequestWithContext(context.Background(), "GET", "/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	
	// Create response recorder
	rr := httptest.NewRecorder()
	
	// Execute dashboard handler
	webHandler.HandleDashboard(rr, req)
	
	// Verify basic template structure
	responseBody := rr.Body.String()
	
	// Check for essential dashboard elements
	essentialElements := []string{
		"CNOC Dashboard",
		"Cloud NetOps Command System",
		"Total Fabrics",
		"Total CRDs",
		"Fabric Management",
		"Manage Fabrics",
	}
	
	for _, element := range essentialElements {
		if !strings.Contains(responseBody, element) {
			t.Errorf("❌ Dashboard missing essential element: %q", element)
		}
	}
	
	t.Log("✅ Dashboard template integrity validated")
}