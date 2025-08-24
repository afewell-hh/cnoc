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

// Debug test to examine exactly what content is being rendered for VPCs route
func TestDebugVPCContent(t *testing.T) {
	// Initialize web handler
	metricsCollector := monitoring.NewMetricsCollector()
	webHandler, err := web.NewWebHandler(metricsCollector)
	if err != nil {
		t.Fatalf("Failed to create web handler: %v", err)
	}

	// Create router
	router := mux.NewRouter()
	webHandler.RegisterRoutes(router)

	// Test VPCs route specifically
	req, err := http.NewRequest("GET", "/crds/vpcs", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Fatalf("VPCs route returned wrong status: got %v want %v", status, http.StatusOK)
	}

	responseBody := rr.Body.String()
	
	t.Logf("=== DEBUG VPC CONTENT ===")
	t.Logf("Response Status: %d", rr.Code)
	t.Logf("Content-Type: %s", rr.Header().Get("Content-Type"))
	t.Logf("Response Length: %d bytes", len(responseBody))

	// Check if expected content exists anywhere in the response
	expectedTexts := []string{
		"Virtual Private Clouds (VPCs)",
		"What are VPCs? (Virtual Private Clouds)",
		"VXLAN Network Identifier (VNI)",
		"VPC Fundamentals",
	}

	for _, expected := range expectedTexts {
		if strings.Contains(responseBody, expected) {
			t.Logf("✅ Found in full response: '%s'", expected)
		} else {
			t.Logf("❌ NOT FOUND in full response: '%s'", expected)
		}
	}

	// Extract main content area 
	mainContentStart := strings.Index(responseBody, `<div class="content-area">`)
	if mainContentStart == -1 {
		t.Fatalf("No content-area div found")
	}

	mainContentEnd := strings.LastIndex(responseBody, `</main>`)
	if mainContentEnd == -1 || mainContentEnd <= mainContentStart {
		mainContentEnd = len(responseBody)
	}

	mainContentArea := responseBody[mainContentStart:mainContentEnd]
	t.Logf("Main content area length: %d bytes", len(mainContentArea))

	// Check if expected content exists in main content area
	for _, expected := range expectedTexts {
		if strings.Contains(mainContentArea, expected) {
			t.Logf("✅ Found in main content: '%s'", expected)
		} else {
			t.Logf("❌ NOT FOUND in main content: '%s'", expected)
		}
	}

	// Show a snippet of the main content area for debugging
	snippetLength := min(1000, len(mainContentArea))
	t.Logf("First %d chars of main content:\n%s", snippetLength, mainContentArea[:snippetLength])

	// Check the page title
	if idx := strings.Index(responseBody, "<title>"); idx >= 0 {
		end := strings.Index(responseBody[idx:], "</title>") + idx
		if end > idx {
			title := responseBody[idx+7 : end]
			t.Logf("Page Title: '%s'", title)
		}
	}

	t.Logf("=== END DEBUG VPC CONTENT ===")
}