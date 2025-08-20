package testing

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hedgehog/cnoc/internal/api/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE API Test Utilities
// Comprehensive testing framework for REST API endpoints following FORGE methodology

// APITestClient provides utilities for API endpoint testing
type APITestClient struct {
	server        *httptest.Server
	client        *http.Client
	baseURL       string
	defaultHeaders map[string]string
	metrics       []APICallMetric
}

// APICallMetric tracks performance metrics for API calls
type APICallMetric struct {
	Method       string        `json:"method"`
	Endpoint     string        `json:"endpoint"`
	StatusCode   int           `json:"status_code"`
	ResponseTime time.Duration `json:"response_time"`
	RequestSize  int           `json:"request_size_bytes"`
	ResponseSize int           `json:"response_size_bytes"`
	Timestamp    time.Time     `json:"timestamp"`
	Success      bool          `json:"success"`
	Error        string        `json:"error,omitempty"`
}

// APITestRequest represents a test API request
type APITestRequest struct {
	Method   string
	Path     string
	Headers  map[string]string
	Body     interface{}
	Timeout  time.Duration
}

// APITestExpectation represents expected API response
type APITestExpectation struct {
	StatusCode      int
	Headers         map[string]string
	BodyContains    []string
	BodyNotContains []string
	JSONPath        map[string]interface{}
	MinResponseTime time.Duration
	MaxResponseTime time.Duration
	MinResponseSize int
	MaxResponseSize int
}

// NewAPITestClient creates a new API test client
func NewAPITestClient(t *testing.T) *APITestClient {
	// Create test router
	router := rest.NewFabricRouter()
	server := httptest.NewServer(router)
	
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	
	return &APITestClient{
		server:  server,
		client:  client,
		baseURL: server.URL,
		defaultHeaders: map[string]string{
			"Content-Type": "application/json",
			"Accept":       "application/json",
		},
		metrics: make([]APICallMetric, 0),
	}
}

// SetDefaultHeader sets a default header for all requests
func (c *APITestClient) SetDefaultHeader(key, value string) {
	c.defaultHeaders[key] = value
}

// SetAuthToken sets the authorization token for requests
func (c *APITestClient) SetAuthToken(token string) {
	c.SetDefaultHeader("Authorization", "Bearer "+token)
}

// Request executes an API request and records metrics
func (c *APITestClient) Request(t *testing.T, req APITestRequest) *http.Response {
	startTime := time.Now()
	
	// Prepare request body
	var bodyReader io.Reader
	var requestSize int
	
	if req.Body != nil {
		bodyBytes, err := json.Marshal(req.Body)
		require.NoError(t, err, "Failed to marshal request body")
		bodyReader = bytes.NewBuffer(bodyBytes)
		requestSize = len(bodyBytes)
	}
	
	// Create HTTP request
	httpReq, err := http.NewRequest(req.Method, c.baseURL+req.Path, bodyReader)
	require.NoError(t, err, "Failed to create HTTP request")
	
	// Set headers
	for key, value := range c.defaultHeaders {
		httpReq.Header.Set(key, value)
	}
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}
	
	// Set timeout if specified
	if req.Timeout > 0 {
		client := &http.Client{Timeout: req.Timeout}
		resp, err := client.Do(httpReq)
		responseTime := time.Since(startTime)
		c.recordMetric(req, resp, responseTime, requestSize, err)
		require.NoError(t, err, "HTTP request failed")
		return resp
	}
	
	// Execute request
	resp, err := c.client.Do(httpReq)
	responseTime := time.Since(startTime)
	c.recordMetric(req, resp, responseTime, requestSize, err)
	require.NoError(t, err, "HTTP request failed")
	
	return resp
}

// Get executes a GET request
func (c *APITestClient) Get(t *testing.T, path string) *http.Response {
	return c.Request(t, APITestRequest{
		Method: "GET",
		Path:   path,
	})
}

// Post executes a POST request
func (c *APITestClient) Post(t *testing.T, path string, body interface{}) *http.Response {
	return c.Request(t, APITestRequest{
		Method: "POST",
		Path:   path,
		Body:   body,
	})
}

// Put executes a PUT request
func (c *APITestClient) Put(t *testing.T, path string, body interface{}) *http.Response {
	return c.Request(t, APITestRequest{
		Method: "PUT",
		Path:   path,
		Body:   body,
	})
}

// Delete executes a DELETE request
func (c *APITestClient) Delete(t *testing.T, path string) *http.Response {
	return c.Request(t, APITestRequest{
		Method: "DELETE",
		Path:   path,
	})
}

// ValidateResponse validates API response against expectations
func (c *APITestClient) ValidateResponse(t *testing.T, resp *http.Response, expectation APITestExpectation) {
	// Read response body
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "Failed to read response body")
	resp.Body.Close()
	
	bodyString := string(bodyBytes)
	responseSize := len(bodyBytes)
	
	// Find corresponding metric for response time validation
	var responseTime time.Duration
	if len(c.metrics) > 0 {
		responseTime = c.metrics[len(c.metrics)-1].ResponseTime
	}
	
	// Validate status code
	if expectation.StatusCode != 0 {
		assert.Equal(t, expectation.StatusCode, resp.StatusCode,
			"Status code mismatch. Response body: %s", bodyString)
	}
	
	// Validate headers
	for expectedKey, expectedValue := range expectation.Headers {
		actualValue := resp.Header.Get(expectedKey)
		assert.Equal(t, expectedValue, actualValue,
			"Header %s mismatch", expectedKey)
	}
	
	// Validate body contains expected content
	for _, expectedContent := range expectation.BodyContains {
		assert.Contains(t, bodyString, expectedContent,
			"Response body should contain: %s", expectedContent)
	}
	
	// Validate body does not contain unexpected content
	for _, unexpectedContent := range expectation.BodyNotContains {
		assert.NotContains(t, bodyString, unexpectedContent,
			"Response body should not contain: %s", unexpectedContent)
	}
	
	// Validate JSON path expectations
	if len(expectation.JSONPath) > 0 {
		var jsonResponse map[string]interface{}
		err := json.Unmarshal(bodyBytes, &jsonResponse)
		assert.NoError(t, err, "Response should be valid JSON")
		
		for path, expectedValue := range expectation.JSONPath {
			actualValue := getJSONPath(jsonResponse, path)
			assert.Equal(t, expectedValue, actualValue,
				"JSON path %s mismatch", path)
		}
	}
	
	// Validate response time
	if expectation.MinResponseTime > 0 {
		assert.GreaterOrEqual(t, responseTime, expectation.MinResponseTime,
			"Response time should be at least %v", expectation.MinResponseTime)
	}
	if expectation.MaxResponseTime > 0 {
		assert.LessOrEqual(t, responseTime, expectation.MaxResponseTime,
			"Response time should be at most %v", expectation.MaxResponseTime)
	}
	
	// Validate response size
	if expectation.MinResponseSize > 0 {
		assert.GreaterOrEqual(t, responseSize, expectation.MinResponseSize,
			"Response size should be at least %d bytes", expectation.MinResponseSize)
	}
	if expectation.MaxResponseSize > 0 {
		assert.LessOrEqual(t, responseSize, expectation.MaxResponseSize,
			"Response size should be at most %d bytes", expectation.MaxResponseSize)
	}
}

// TestFabricCRUDEndpoints tests all fabric CRUD endpoints
func (c *APITestClient) TestFabricCRUDEndpoints(t *testing.T) {
	// Test CREATE Fabric
	t.Run("Create Fabric", func(t *testing.T) {
		testFabric := map[string]interface{}{
			"name":               "api-test-fabric",
			"description":        "Test fabric for API validation",
			"kubernetes_server":  "https://k8s-api-test.example.com:6443",
			"git_repository":     "https://github.com/test/gitops-repo.git",
			"gitops_directory":   "gitops/api-test/",
			"gitops_branch":      "main",
		}
		
		resp := c.Post(t, "/api/fabrics", testFabric)
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusCreated,
			Headers: map[string]string{
				"Content-Type": "application/json",
			},
			BodyContains: []string{
				"api-test-fabric",
				"success",
				"true",
			},
		})
	})
	
	// Test GET Fabric List
	t.Run("List Fabrics", func(t *testing.T) {
		resp := c.Get(t, "/api/fabrics")
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusOK,
			Headers: map[string]string{
				"Content-Type": "application/json",
			},
			BodyContains: []string{
				"success",
				"data",
			},
			MaxResponseTime: 500 * time.Millisecond,
		})
	})
	
	// Test GET Fabric by ID
	t.Run("Get Fabric by ID", func(t *testing.T) {
		resp := c.Get(t, "/api/fabrics/fabric-1")
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusOK,
			Headers: map[string]string{
				"Content-Type": "application/json",
			},
			JSONPath: map[string]interface{}{
				"success": true,
			},
		})
	})
	
	// Test UPDATE Fabric
	t.Run("Update Fabric", func(t *testing.T) {
		updateData := map[string]interface{}{
			"description": "Updated fabric description",
			"status":      "maintenance",
		}
		
		resp := c.Put(t, "/api/fabrics/fabric-1", updateData)
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusOK,
			BodyContains: []string{
				"Updated fabric description",
				"maintenance",
			},
		})
	})
	
	// Test DELETE Fabric
	t.Run("Delete Fabric", func(t *testing.T) {
		resp := c.Delete(t, "/api/fabrics/fabric-1")
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusNoContent,
		})
	})
}

// TestFabricOperationEndpoints tests fabric operation endpoints
func (c *APITestClient) TestFabricOperationEndpoints(t *testing.T) {
	// Test Sync Fabric
	t.Run("Sync Fabric", func(t *testing.T) {
		syncRequest := map[string]interface{}{
			"dry_run": true,
			"force":   false,
		}
		
		resp := c.Post(t, "/api/fabrics/fabric-1/sync", syncRequest)
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusOK,
			BodyContains: []string{
				"dry_run_completed",
				"changes",
			},
		})
	})
	
	// Test Test Fabric Connection
	t.Run("Test Fabric Connection", func(t *testing.T) {
		testRequest := map[string]interface{}{
			"test_kubernetes":     true,
			"test_git_repository": true,
			"timeout_seconds":     30,
		}
		
		resp := c.Post(t, "/api/fabrics/fabric-1/test", testRequest)
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusOK,
			BodyContains: []string{
				"kubernetes_test",
				"git_repository_test",
				"success",
			},
		})
	})
}

// TestErrorHandling tests API error handling scenarios
func (c *APITestClient) TestErrorHandling(t *testing.T) {
	errorTestCases := []struct {
		name         string
		request      APITestRequest
		expectation  APITestExpectation
	}{
		{
			name: "Invalid JSON Body",
			request: APITestRequest{
				Method: "POST",
				Path:   "/api/fabrics",
				Headers: map[string]string{
					"Content-Type": "application/json",
				},
			},
			expectation: APITestExpectation{
				StatusCode: http.StatusBadRequest,
				BodyContains: []string{"Invalid JSON", "error"},
			},
		},
		{
			name: "Missing Required Fields",
			request: APITestRequest{
				Method: "POST",
				Path:   "/api/fabrics",
				Body: map[string]interface{}{
					"description": "Fabric without required name",
				},
			},
			expectation: APITestExpectation{
				StatusCode: http.StatusBadRequest,
				BodyContains: []string{"validation error", "name is required"},
			},
		},
		{
			name: "Non-existent Resource",
			request: APITestRequest{
				Method: "GET",
				Path:   "/api/fabrics/nonexistent-fabric-id",
			},
			expectation: APITestExpectation{
				StatusCode: http.StatusNotFound,
				BodyContains: []string{"not found", "error"},
			},
		},
		{
			name: "Invalid Content Type",
			request: APITestRequest{
				Method: "POST",
				Path:   "/api/fabrics",
				Headers: map[string]string{
					"Content-Type": "text/plain",
				},
				Body: "invalid content type",
			},
			expectation: APITestExpectation{
				StatusCode: http.StatusUnsupportedMediaType,
				BodyContains: []string{"Content-Type must be application/json"},
			},
		},
	}
	
	for _, tc := range errorTestCases {
		t.Run(tc.name, func(t *testing.T) {
			// For invalid JSON test, we need to send raw string
			if tc.name == "Invalid JSON Body" {
				resp, err := c.client.Post(
					c.baseURL+tc.request.Path,
					"application/json",
					strings.NewReader(`{"invalid": json}`),
				)
				require.NoError(t, err)
				c.ValidateResponse(t, resp, tc.expectation)
			} else {
				resp := c.Request(t, tc.request)
				c.ValidateResponse(t, resp, tc.expectation)
			}
		})
	}
}

// TestAuthenticationAndSecurity tests authentication and security features
func (c *APITestClient) TestAuthenticationAndSecurity(t *testing.T) {
	// Test unauthorized access
	t.Run("Unauthorized Access", func(t *testing.T) {
		resp := c.Get(t, "/api/auth/fabrics")
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusUnauthorized,
			BodyContains: []string{
				"Missing authorization header",
				"error",
			},
		})
	})
	
	// Test invalid token
	t.Run("Invalid Token", func(t *testing.T) {
		c.SetAuthToken("invalid-token")
		resp := c.Get(t, "/api/auth/fabrics")
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusUnauthorized,
			BodyContains: []string{
				"Invalid or expired token",
				"error",
			},
		})
		
		// Reset auth token
		delete(c.defaultHeaders, "Authorization")
	})
	
	// Test valid token
	t.Run("Valid Token", func(t *testing.T) {
		c.SetAuthToken("valid-test-token-forge")
		resp := c.Get(t, "/api/auth/fabrics")
		
		c.ValidateResponse(t, resp, APITestExpectation{
			StatusCode: http.StatusOK,
			BodyContains: []string{
				"success",
				"data",
			},
		})
		
		// Reset auth token
		delete(c.defaultHeaders, "Authorization")
	})
}

// TestPerformanceBenchmarks runs performance benchmarks on API endpoints
func (c *APITestClient) TestPerformanceBenchmarks(t *testing.T) {
	performanceTests := []struct {
		name        string
		method      string
		path        string
		iterations  int
		maxTime     time.Duration
		body        interface{}
	}{
		{
			name:       "GET Fabrics Performance",
			method:     "GET",
			path:       "/api/fabrics",
			iterations: 50,
			maxTime:    200 * time.Millisecond,
		},
		{
			name:       "GET Fabric by ID Performance",
			method:     "GET",
			path:       "/api/fabrics/fabric-1",
			iterations: 100,
			maxTime:    100 * time.Millisecond,
		},
		{
			name:       "POST Fabric Performance",
			method:     "POST",
			path:       "/api/fabrics",
			iterations: 20,
			maxTime:    500 * time.Millisecond,
			body: map[string]interface{}{
				"name":              "perf-test-fabric",
				"description":       "Performance test fabric",
				"kubernetes_server": "https://k8s-perf.example.com:6443",
				"git_repository":    "https://github.com/test/perf-repo.git",
				"gitops_directory":  "gitops/perf-test/",
			},
		},
	}
	
	for _, perfTest := range performanceTests {
		t.Run(perfTest.name, func(t *testing.T) {
			times := make([]time.Duration, perfTest.iterations)
			
			for i := 0; i < perfTest.iterations; i++ {
				start := time.Now()
				
				var resp *http.Response
				switch perfTest.method {
				case "GET":
					resp = c.Get(t, perfTest.path)
				case "POST":
					body := perfTest.body
					if body != nil {
						// Make unique names for POST requests
						if bodyMap, ok := body.(map[string]interface{}); ok {
							bodyMap["name"] = fmt.Sprintf("perf-test-fabric-%d", i)
						}
					}
					resp = c.Post(t, perfTest.path, body)
				}
				
				duration := time.Since(start)
				times[i] = duration
				resp.Body.Close()
				
				// Validate response time
				if duration > perfTest.maxTime {
					t.Errorf("Performance violation iteration %d: %v > %v",
						i+1, duration, perfTest.maxTime)
				}
			}
			
			// Calculate statistics
			var totalTime time.Duration
			var minTime, maxTime time.Duration = times[0], times[0]
			
			for _, t := range times {
				totalTime += t
				if t < minTime {
					minTime = t
				}
				if t > maxTime {
					maxTime = t
				}
			}
			
			avgTime := totalTime / time.Duration(len(times))
			
			t.Logf("Performance Results for %s:", perfTest.name)
			t.Logf("  Iterations: %d", perfTest.iterations)
			t.Logf("  Average Time: %v", avgTime)
			t.Logf("  Min Time: %v", minTime)
			t.Logf("  Max Time: %v", maxTime)
			t.Logf("  Total Time: %v", totalTime)
		})
	}
}

// GetMetrics returns collected API call metrics
func (c *APITestClient) GetMetrics() []APICallMetric {
	return c.metrics
}

// GetPerformanceSummary returns a summary of performance metrics
func (c *APITestClient) GetPerformanceSummary() map[string]interface{} {
	if len(c.metrics) == 0 {
		return map[string]interface{}{
			"total_calls": 0,
		}
	}
	
	var totalResponseTime time.Duration
	var successfulCalls, failedCalls int
	var minResponseTime, maxResponseTime time.Duration
	
	minResponseTime = c.metrics[0].ResponseTime
	maxResponseTime = c.metrics[0].ResponseTime
	
	for _, metric := range c.metrics {
		totalResponseTime += metric.ResponseTime
		
		if metric.Success {
			successfulCalls++
		} else {
			failedCalls++
		}
		
		if metric.ResponseTime < minResponseTime {
			minResponseTime = metric.ResponseTime
		}
		if metric.ResponseTime > maxResponseTime {
			maxResponseTime = metric.ResponseTime
		}
	}
	
	avgResponseTime := totalResponseTime / time.Duration(len(c.metrics))
	successRate := float64(successfulCalls) / float64(len(c.metrics)) * 100
	
	return map[string]interface{}{
		"total_calls":        len(c.metrics),
		"successful_calls":   successfulCalls,
		"failed_calls":       failedCalls,
		"success_rate":       fmt.Sprintf("%.1f%%", successRate),
		"avg_response_time":  avgResponseTime,
		"min_response_time":  minResponseTime,
		"max_response_time":  maxResponseTime,
		"total_response_time": totalResponseTime,
	}
}

// Cleanup shuts down the test server
func (c *APITestClient) Cleanup() {
	if c.server != nil {
		c.server.Close()
	}
}

// recordMetric records performance metrics for an API call
func (c *APITestClient) recordMetric(req APITestRequest, resp *http.Response, responseTime time.Duration, requestSize int, err error) {
	var responseSize int
	var statusCode int
	var success bool
	var errorMsg string
	
	if err != nil {
		errorMsg = err.Error()
		success = false
	} else {
		statusCode = resp.StatusCode
		success = statusCode >= 200 && statusCode < 400
		
		if resp.Body != nil {
			bodyBytes, _ := io.ReadAll(resp.Body)
			responseSize = len(bodyBytes)
			resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}
	}
	
	metric := APICallMetric{
		Method:       req.Method,
		Endpoint:     req.Path,
		StatusCode:   statusCode,
		ResponseTime: responseTime,
		RequestSize:  requestSize,
		ResponseSize: responseSize,
		Timestamp:    time.Now(),
		Success:      success,
		Error:        errorMsg,
	}
	
	c.metrics = append(c.metrics, metric)
}

// getJSONPath extracts a value from JSON using simple dot notation
func getJSONPath(data map[string]interface{}, path string) interface{} {
	parts := strings.Split(path, ".")
	current := data
	
	for i, part := range parts {
		if i == len(parts)-1 {
			return current[part]
		}
		
		if next, ok := current[part].(map[string]interface{}); ok {
			current = next
		} else {
			return nil
		}
	}
	
	return nil
}