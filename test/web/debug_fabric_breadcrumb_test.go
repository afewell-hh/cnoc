package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
)

// Debug test to check if breadcrumb is being rendered anywhere in fabric response
func TestDebugFabricBreadcrumb(t *testing.T) {
	// Initialize web handler
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	if err != nil {
		t.Fatalf("Failed to create web handler: %v", err)
	}

	// Create router
	router := mux.NewRouter()
	webHandler.RegisterRoutes(router)

	// Test fabric route specifically
	req, err := http.NewRequest("GET", "/fabrics", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Fatalf("Fabrics route returned wrong status: got %v want %v", status, http.StatusOK)
	}

	responseBody := rr.Body.String()
	
	t.Logf("=== DEBUG FABRIC BREADCRUMB ===")

	// Check if breadcrumb elements exist anywhere in response
	breadcrumbElements := []string{
		"breadcrumb-item active",
		"aria-current=\"page\"",
		"Fabrics</li>",
		"class=\"breadcrumb\"",
		"breadcrumb",
	}

	for _, element := range breadcrumbElements {
		if strings.Contains(responseBody, element) {
			t.Logf("✅ Found breadcrumb element: '%s'", element)
		} else {
			t.Logf("❌ NOT FOUND breadcrumb element: '%s'", element)
		}
	}

	// Extract breadcrumb area specifically
	breadcrumbStart := strings.Index(responseBody, `aria-label="breadcrumb"`)
	if breadcrumbStart >= 0 {
		breadcrumbEnd := strings.Index(responseBody[breadcrumbStart:], `</nav>`) + breadcrumbStart
		if breadcrumbEnd > breadcrumbStart {
			breadcrumbArea := responseBody[breadcrumbStart:breadcrumbEnd+6]
			t.Logf("Breadcrumb area found:\n%s", breadcrumbArea)
		}
	} else {
		t.Logf("❌ No breadcrumb navigation area found")
	}

	t.Logf("=== END DEBUG FABRIC BREADCRUMB ===")
}