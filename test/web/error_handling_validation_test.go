package web_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE TDD RED PHASE: Error Handling & Edge Case Validation Testing
// Validates 404 pages, empty states, validation messages, and error scenarios
// This test suite ensures robust error handling and graceful degradation

// ErrorScenario defines test cases for error handling validation
type ErrorScenario struct {
	Name           string
	Path           string
	ExpectedStatus int
	Method         string
	Headers        map[string]string
	Body           string
	Validations    []func(string, int) []string
}

// Error scenarios to test
var errorScenarios = []ErrorScenario{
	{
		Name:           "404 Not Found",
		Path:           "/nonexistent-page",
		ExpectedStatus: http.StatusNotFound,
		Method:         "GET",
		Validations:    []func(string, int) []string{validate404Page},
	},
	{
		Name:           "Invalid CRD Type",
		Path:           "/crds/invalid-crd-type",
		ExpectedStatus: http.StatusNotFound,
		Method:         "GET",
		Validations:    []func(string, int) []string{validate404Page},
	},
	{
		Name:           "Deep Invalid Path",
		Path:           "/crds/vpcs/nonexistent/deep/path",
		ExpectedStatus: http.StatusNotFound,
		Method:         "GET",
		Validations:    []func(string, int) []string{validate404Page},
	},
	{
		Name:           "Invalid API Endpoint",
		Path:           "/api/v1/invalid",
		ExpectedStatus: http.StatusNotFound,
		Method:         "GET",
		Validations:    []func(string, int) []string{validateAPIError},
	},
	{
		Name:           "Method Not Allowed",
		Path:           "/",
		ExpectedStatus: http.StatusMethodNotAllowed,
		Method:         "POST",
		Validations:    []func(string, int) []string{validateMethodNotAllowed},
	},
	{
		Name:           "Malformed Request",
		Path:           "/crds/vpcs",
		ExpectedStatus: http.StatusOK, // Should handle gracefully
		Method:         "GET",
		Headers:        map[string]string{"Content-Type": "invalid/type"},
		Validations:    []func(string, int) []string{validateGracefulHandling},
	},
}

// TestErrorHandlingValidation - FORGE RED PHASE
// Validates comprehensive error handling across all error scenarios
func TestErrorHandlingValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	var totalErrorHandlingIssues int

	for _, scenario := range errorScenarios {
		t.Run(fmt.Sprintf("ErrorHandling_%s", strings.ReplaceAll(scenario.Name, " ", "_")), func(t *testing.T) {
			// Create HTTP request
			client := &http.Client{
				Timeout: time.Second * 10,
			}

			var reqBody io.Reader
			if scenario.Body != "" {
				reqBody = strings.NewReader(scenario.Body)
			}

			req, err := http.NewRequest(scenario.Method, server.URL+scenario.Path, reqBody)
			require.NoError(t, err)

			// Set custom headers
			for key, value := range scenario.Headers {
				req.Header.Set(key, value)
			}

			// Make request and measure response time
			startTime := time.Now()
			resp, err := client.Do(req)
			responseTime := time.Since(startTime)

			if err != nil {
				if scenario.ExpectedStatus == http.StatusOK {
					t.Errorf("❌ ERROR HANDLING: Request failed unexpectedly: %v", err)
					totalErrorHandlingIssues++
				}
				return
			}
			defer resp.Body.Close()

			// Validate status code
			assert.Equal(t, scenario.ExpectedStatus, resp.StatusCode,
				"Scenario %s returned wrong status code", scenario.Name)

			// Read response body
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)

			// Run scenario-specific validations
			for _, validation := range scenario.Validations {
				violations := validation(bodyStr, resp.StatusCode)
				if len(violations) > 0 {
					for _, violation := range violations {
						t.Errorf("❌ ERROR HANDLING VIOLATION: %s - %s", scenario.Name, violation)
						totalErrorHandlingIssues++
					}
				}
			}

			// Validate response time (errors should be fast)
			maxErrorResponseTime := time.Millisecond * 500
			if responseTime > maxErrorResponseTime {
				t.Errorf("❌ ERROR HANDLING PERFORMANCE: %s took %v, exceeds %v",
					scenario.Name, responseTime, maxErrorResponseTime)
				totalErrorHandlingIssues++
			}

			t.Logf("✓ Scenario %s: Status %d, %v response time, %d bytes",
				scenario.Name, resp.StatusCode, responseTime, len(body))
		})
	}

	// Error handling summary
	t.Run("Error_Handling_Summary", func(t *testing.T) {
		if totalErrorHandlingIssues > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d error handling issues detected", totalErrorHandlingIssues)
		} else {
			t.Log("✅ All error handling validation tests passed")
		}
	})
}

// validate404Page validates proper 404 error page display
func validate404Page(bodyStr string, statusCode int) []string {
	var violations []string

	if statusCode != http.StatusNotFound {
		violations = append(violations, fmt.Sprintf("Expected 404 status, got %d", statusCode))
		return violations
	}

	// Check for proper error page content
	if len(bodyStr) < 1000 {
		violations = append(violations, "404 page too small, likely default HTTP error")
	}

	// Check for helpful error messages
	helpfulIndicators := []string{"not found", "404", "page", "error", "home", "back"}
	foundIndicators := 0

	for _, indicator := range helpfulIndicators {
		if strings.Contains(strings.ToLower(bodyStr), indicator) {
			foundIndicators++
		}
	}

	if foundIndicators < 2 {
		violations = append(violations, "404 page lacks helpful error message content")
	}

	// Check for navigation options
	if !strings.Contains(bodyStr, "href=") {
		violations = append(violations, "404 page provides no navigation options")
	}

	// Check for proper HTML structure
	if !strings.Contains(bodyStr, "<!DOCTYPE html>") {
		violations = append(violations, "404 page missing proper HTML structure")
	}

	return violations
}

// validateAPIError validates proper API error responses
func validateAPIError(bodyStr string, statusCode int) []string {
	var violations []string

	if statusCode != http.StatusNotFound {
		violations = append(violations, fmt.Sprintf("Expected 404 status for API error, got %d", statusCode))
	}

	// API errors should be JSON or at least structured
	if !strings.Contains(bodyStr, "error") && !strings.Contains(bodyStr, "message") {
		violations = append(violations, "API error response lacks error message")
	}

	return violations
}

// validateMethodNotAllowed validates proper 405 Method Not Allowed responses
func validateMethodNotAllowed(bodyStr string, statusCode int) []string {
	var violations []string

	if statusCode != http.StatusMethodNotAllowed {
		violations = append(violations, fmt.Sprintf("Expected 405 status, got %d", statusCode))
	}

	// Should indicate allowed methods
	if !strings.Contains(strings.ToLower(bodyStr), "method") && 
	   !strings.Contains(strings.ToLower(bodyStr), "allowed") {
		violations = append(violations, "405 response doesn't indicate method issues")
	}

	return violations
}

// validateGracefulHandling validates graceful handling of malformed requests
func validateGracefulHandling(bodyStr string, statusCode int) []string {
	var violations []string

	// Should not crash or return 500 errors for malformed but valid HTTP
	if statusCode >= 500 {
		violations = append(violations, fmt.Sprintf("Server error %d for malformed request", statusCode))
	}

	// Should still provide valid HTML
	if len(bodyStr) < 1000 {
		violations = append(violations, "Graceful handling response too small")
	}

	return violations
}

// TestEmptyStateValidation - FORGE RED PHASE
// Validates proper handling of empty data states
func TestEmptyStateValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test pages that might have empty states
	emptyStatePages := []struct {
		name string
		path string
	}{
		{"VPCs Empty State", "/crds/vpcs"},
		{"Servers Empty State", "/crds/servers"},
		{"Connections Empty State", "/crds/connections"},
		{"Switches Empty State", "/crds/switches"},
	}

	var emptyStateIssues int

	for _, page := range emptyStatePages {
		t.Run(fmt.Sprintf("EmptyState_%s", strings.ReplaceAll(page.name, " ", "_")), func(t *testing.T) {
			resp, err := http.Get(server.URL + page.path)
			require.NoError(t, err)
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)

			// Check for proper empty state handling
			hasTableData := strings.Contains(bodyStr, "<tr") && strings.Count(bodyStr, "<tr") > 1
			hasEmptyMessage := strings.Contains(bodyStr, "No ") || 
							  strings.Contains(bodyStr, "Empty") ||
							  strings.Contains(bodyStr, "no data") ||
							  strings.Contains(bodyStr, "0 items")

			// Either should have data or proper empty state message
			if !hasTableData && !hasEmptyMessage {
				emptyStateIssues++
				t.Errorf("❌ EMPTY STATE: Page %s shows neither data nor empty state message", page.name)
			}

			// If empty, should still provide useful options
			if hasEmptyMessage {
				hasCreateOption := strings.Contains(bodyStr, "Create") || 
								  strings.Contains(bodyStr, "Add") ||
								  strings.Contains(bodyStr, "New")

				if !hasCreateOption {
					emptyStateIssues++
					t.Errorf("❌ EMPTY STATE: Page %s empty state lacks create/add options", page.name)
				}
			}

			t.Logf("✓ Page %s: hasData=%v, hasEmptyMsg=%v", page.name, hasTableData, hasEmptyMessage)
		})
	}

	// Empty state summary
	t.Run("Empty_State_Summary", func(t *testing.T) {
		if emptyStateIssues > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d empty state handling issues detected", emptyStateIssues)
		} else {
			t.Log("✅ All empty state validation tests passed")
		}
	})
}

// TestInputValidationErrorHandling - FORGE RED PHASE
// Validates handling of invalid input and form validation
func TestInputValidationErrorHandling(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test invalid query parameters
	invalidInputTests := []struct {
		name string
		path string
	}{
		{"Invalid Page Number", "/crds/vpcs?page=invalid"},
		{"Negative Page Number", "/crds/vpcs?page=-1"},
		{"Very Large Page Number", "/crds/vpcs?page=999999"},
		{"Invalid Search Query", "/crds/vpcs?search=%3Cscript%3E"},
		{"SQL Injection Attempt", "/crds/vpcs?search=' OR 1=1 --"},
		{"XSS Attempt", "/crds/vpcs?search=<script>alert('xss')</script>"},
	}

	var inputValidationIssues int

	for _, test := range invalidInputTests {
		t.Run(fmt.Sprintf("InputValidation_%s", strings.ReplaceAll(test.name, " ", "_")), func(t *testing.T) {
			resp, err := http.Get(server.URL + test.path)
			require.NoError(t, err)
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)

			// Should not crash (status should be 200 or 400, not 500)
			if resp.StatusCode >= 500 {
				inputValidationIssues++
				t.Errorf("❌ INPUT VALIDATION: %s caused server error %d", test.name, resp.StatusCode)
			}

			// Should not reflect unescaped input (XSS protection)
			if strings.Contains(bodyStr, "<script>") && strings.Contains(test.path, "script") {
				inputValidationIssues++
				t.Errorf("❌ INPUT VALIDATION: %s reflects unescaped script content", test.name)
			}

			// Should not show SQL errors
			sqlErrorIndicators := []string{"SQL", "mysql", "postgres", "database error", "syntax error"}
			for _, indicator := range sqlErrorIndicators {
				if strings.Contains(strings.ToLower(bodyStr), strings.ToLower(indicator)) {
					inputValidationIssues++
					t.Errorf("❌ INPUT VALIDATION: %s exposes database error information", test.name)
					break
				}
			}

			t.Logf("✓ Test %s: Status %d, no security issues detected", test.name, resp.StatusCode)
		})
	}

	// Input validation summary
	t.Run("Input_Validation_Summary", func(t *testing.T) {
		if inputValidationIssues > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d input validation security issues detected", inputValidationIssues)
		} else {
			t.Log("✅ All input validation security tests passed")
		}
	})
}

// TestTimeoutAndResourceHandling - FORGE RED PHASE
// Validates handling of timeouts and resource exhaustion scenarios
func TestTimeoutAndResourceHandling(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	var resourceHandlingIssues int

	t.Run("Request_Timeout_Handling", func(t *testing.T) {
		// Create client with very short timeout
		client := &http.Client{
			Timeout: time.Millisecond * 1, // Extremely short timeout
		}

		resp, err := client.Get(server.URL + "/")
		
		// Should handle timeout gracefully
		if err != nil && !strings.Contains(err.Error(), "timeout") &&
		   !strings.Contains(err.Error(), "deadline") {
			resourceHandlingIssues++
			t.Errorf("❌ TIMEOUT HANDLING: Unexpected error type: %v", err)
		}

		if resp != nil {
			resp.Body.Close()
		}

		t.Log("✓ Request timeout handled appropriately")
	})

	t.Run("Large_Request_Handling", func(t *testing.T) {
		// Test with large request headers
		client := &http.Client{}
		req, err := http.NewRequest("GET", server.URL+"/", nil)
		require.NoError(t, err)

		// Add large header (but within reasonable limits)
		largeValue := strings.Repeat("x", 1000)
		req.Header.Set("X-Large-Header", largeValue)

		resp, err := client.Do(req)
		
		// Should either accept or reject gracefully (not crash)
		if err != nil {
			t.Logf("✓ Large request rejected gracefully: %v", err)
		} else {
			defer resp.Body.Close()
			if resp.StatusCode >= 500 {
				resourceHandlingIssues++
				t.Errorf("❌ RESOURCE HANDLING: Large request caused server error %d", resp.StatusCode)
			} else {
				t.Logf("✓ Large request handled successfully with status %d", resp.StatusCode)
			}
		}
	})

	// Resource handling summary
	t.Run("Resource_Handling_Summary", func(t *testing.T) {
		if resourceHandlingIssues > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d resource handling issues detected", resourceHandlingIssues)
		} else {
			t.Log("✅ All resource handling tests passed")
		}
	})
}

// TestContentSecurityValidation - FORGE RED PHASE
// Validates content security and XSS protection
func TestContentSecurityValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	var securityIssues int

	t.Run("XSS_Protection", func(t *testing.T) {
		// Test XSS protection with various payloads
		xssPayloads := []string{
			"<script>alert('xss')</script>",
			"javascript:alert('xss')",
			"<img src=x onerror=alert('xss')>",
			"<svg onload=alert('xss')>",
		}

		for i, payload := range xssPayloads {
			resp, err := http.Get(server.URL + "/crds/vpcs?search=" + payload)
			require.NoError(t, err)
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)

			// Check if payload is reflected unescaped
			if strings.Contains(bodyStr, payload) {
				securityIssues++
				t.Errorf("❌ XSS VULNERABILITY: Payload %d reflected unescaped", i+1)
			}
		}
	})

	t.Run("Content_Type_Validation", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/")
		require.NoError(t, err)
		defer resp.Body.Close()

		// Check for proper content type
		contentType := resp.Header.Get("Content-Type")
		if !strings.Contains(contentType, "text/html") {
			securityIssues++
			t.Errorf("❌ CONTENT SECURITY: Unexpected content type: %s", contentType)
		}

		// Check for security headers
		securityHeaders := []string{
			"X-Content-Type-Options",
			"X-Frame-Options", 
			"X-XSS-Protection",
		}

		for _, header := range securityHeaders {
			if resp.Header.Get(header) == "" {
				t.Logf("⚠️  SECURITY: Missing security header: %s", header)
			}
		}
	})

	// Security validation summary
	t.Run("Security_Validation_Summary", func(t *testing.T) {
		if securityIssues > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d content security issues detected", securityIssues)
		} else {
			t.Log("✅ All content security validation tests passed")
		}
	})
}