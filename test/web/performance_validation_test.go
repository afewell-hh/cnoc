package web_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE TDD RED PHASE: Performance Validation Testing
// Validates page load times, resource efficiency, and performance benchmarks
// This test suite ensures all pages meet performance requirements

// PerformanceBenchmark defines performance requirements
type PerformanceBenchmark struct {
	Page                string
	MaxLoadTime         time.Duration
	MinResponseSize     int
	MaxResponseSize     int
	MaxConcurrentUsers  int
	ExpectedThroughput  int // requests per second
}

// Performance benchmarks for all CNOC pages
var performanceBenchmarks = []PerformanceBenchmark{
	{
		Page:                "/",
		MaxLoadTime:         time.Millisecond * 200,
		MinResponseSize:     8000,
		MaxResponseSize:     50000,
		MaxConcurrentUsers:  10,
		ExpectedThroughput:  50,
	},
	{
		Page:                "/crds/vpcs",
		MaxLoadTime:         time.Millisecond * 200,
		MinResponseSize:     6000,
		MaxResponseSize:     40000,
		MaxConcurrentUsers:  10,
		ExpectedThroughput:  40,
	},
	{
		Page:                "/crds/servers",
		MaxLoadTime:         time.Millisecond * 200,
		MinResponseSize:     6000,
		MaxResponseSize:     40000,
		MaxConcurrentUsers:  10,
		ExpectedThroughput:  40,
	},
	{
		Page:                "/crds/connections",
		MaxLoadTime:         time.Millisecond * 200,
		MinResponseSize:     6000,
		MaxResponseSize:     40000,
		MaxConcurrentUsers:  10,
		ExpectedThroughput:  40,
	},
	{
		Page:                "/crds/switches",
		MaxLoadTime:         time.Millisecond * 200,
		MinResponseSize:     6000,
		MaxResponseSize:     40000,
		MaxConcurrentUsers:  10,
		ExpectedThroughput:  40,
	},
}

// TestPageLoadPerformance - FORGE RED PHASE
// Validates individual page load performance against benchmarks
func TestPageLoadPerformance(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	var performanceFailures int

	for _, benchmark := range performanceBenchmarks {
		t.Run(fmt.Sprintf("LoadTime_%s", strings.ReplaceAll(benchmark.Page, "/", "_")), func(t *testing.T) {
			// Measure load time
			startTime := time.Now()
			
			resp, err := http.Get(server.URL + benchmark.Page)
			require.NoError(t, err)
			defer resp.Body.Close()

			// Measure time to first byte
			loadTime := time.Since(startTime)

			// Read response to measure full download time
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			
			fullLoadTime := time.Since(startTime)

			// Validate HTTP status
			assert.Equal(t, http.StatusOK, resp.StatusCode, 
				"Page %s returned wrong status", benchmark.Page)

			// Validate load time performance
			if loadTime > benchmark.MaxLoadTime {
				performanceFailures++
				t.Errorf("❌ PERFORMANCE FAILURE: Page %s load time %v exceeds maximum %v",
					benchmark.Page, loadTime, benchmark.MaxLoadTime)
			}

			// Validate response size
			responseSize := len(body)
			if responseSize < benchmark.MinResponseSize {
				performanceFailures++
				t.Errorf("❌ PERFORMANCE FAILURE: Page %s response size %d below minimum %d",
					benchmark.Page, responseSize, benchmark.MinResponseSize)
			}

			if responseSize > benchmark.MaxResponseSize {
				performanceFailures++
				t.Errorf("❌ PERFORMANCE FAILURE: Page %s response size %d exceeds maximum %d",
					benchmark.Page, responseSize, benchmark.MaxResponseSize)
			}

			t.Logf("✓ Page %s: Load=%v, Full=%v, Size=%d bytes", 
				benchmark.Page, loadTime, fullLoadTime, responseSize)
		})
	}

	// Performance summary
	t.Run("Performance_Summary", func(t *testing.T) {
		if performanceFailures > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d performance failures detected", performanceFailures)
		} else {
			t.Log("✅ All page load performance tests passed")
		}
	})
}

// TestConcurrentLoadPerformance - FORGE RED PHASE
// Validates system performance under concurrent load
func TestConcurrentLoadPerformance(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test concurrent access to homepage
	benchmark := performanceBenchmarks[0] // Homepage benchmark
	concurrentUsers := benchmark.MaxConcurrentUsers

	t.Run("Concurrent_Load_Test", func(t *testing.T) {
		var wg sync.WaitGroup
		var mu sync.Mutex
		var totalRequests int
		var failedRequests int
		var totalResponseTime time.Duration

		startTime := time.Now()

		// Launch concurrent requests
		for i := 0; i < concurrentUsers; i++ {
			wg.Add(1)
			go func(userID int) {
				defer wg.Done()

				requestStart := time.Now()
				resp, err := http.Get(server.URL + benchmark.Page)
				requestTime := time.Since(requestStart)

				mu.Lock()
				totalRequests++
				totalResponseTime += requestTime

				if err != nil || resp.StatusCode != http.StatusOK {
					failedRequests++
					t.Logf("❌ User %d request failed: %v", userID, err)
				} else {
					resp.Body.Close()
				}
				mu.Unlock()
			}(i)
		}

		wg.Wait()
		totalTestTime := time.Since(startTime)

		// Calculate performance metrics
		avgResponseTime := totalResponseTime / time.Duration(totalRequests)
		throughput := float64(totalRequests) / totalTestTime.Seconds()
		failureRate := float64(failedRequests) / float64(totalRequests) * 100

		// Validate concurrent performance
		if failureRate > 5.0 { // Allow max 5% failure rate
			t.Errorf("❌ CONCURRENT PERFORMANCE FAILURE: %.1f%% failure rate exceeds 5%%", failureRate)
		}

		if throughput < float64(benchmark.ExpectedThroughput) {
			t.Errorf("❌ CONCURRENT PERFORMANCE FAILURE: Throughput %.1f req/s below expected %d req/s",
				throughput, benchmark.ExpectedThroughput)
		}

		if avgResponseTime > benchmark.MaxLoadTime*2 { // Allow 2x normal time under load
			t.Errorf("❌ CONCURRENT PERFORMANCE FAILURE: Avg response time %v exceeds %v under load",
				avgResponseTime, benchmark.MaxLoadTime*2)
		}

		t.Logf("✓ Concurrent test: %d users, %.1f req/s, avg %v, %.1f%% failures",
			concurrentUsers, throughput, avgResponseTime, failureRate)
	})
}

// TestMemoryUsageValidation - FORGE RED PHASE
// Validates memory usage patterns during page loads
func TestMemoryUsageValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test memory usage for multiple page loads
	testPages := []string{"/", "/crds/vpcs", "/crds/servers", "/crds/connections"}

	t.Run("Memory_Usage_Pattern", func(t *testing.T) {
		var responseSizes []int

		// Load each page multiple times to check for memory leaks
		for round := 0; round < 3; round++ {
			for _, page := range testPages {
				resp, err := http.Get(server.URL + page)
				require.NoError(t, err)

				body, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				resp.Body.Close()

				responseSizes = append(responseSizes, len(body))
			}
		}

		// Check for response size consistency (no significant growth)
		// This is a proxy for memory leak detection
		if len(responseSizes) >= 6 {
			firstRoundAvg := (responseSizes[0] + responseSizes[1] + responseSizes[2] + responseSizes[3]) / 4
			lastRoundAvg := (responseSizes[len(responseSizes)-4] + responseSizes[len(responseSizes)-3] + 
							responseSizes[len(responseSizes)-2] + responseSizes[len(responseSizes)-1]) / 4

			// Response sizes should not grow significantly (allow 10% variance)
			if lastRoundAvg > firstRoundAvg*11/10 {
				t.Errorf("❌ MEMORY USAGE WARNING: Response sizes growing from %d to %d bytes (possible memory leak)",
					firstRoundAvg, lastRoundAvg)
			}
		}

		t.Logf("✓ Memory usage pattern: %d page loads completed", len(responseSizes))
	})
}

// TestResourceOptimizationValidation - FORGE RED PHASE
// Validates resource optimization (CSS, JS, images)
func TestResourceOptimizationValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test homepage for resource optimization
	resp, err := http.Get(server.URL + "/")
	require.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(body)

	var resourceOptimizationIssues int

	t.Run("CSS_Optimization", func(t *testing.T) {
		// Check for inline CSS (should be minimized)
		inlineStyleCount := strings.Count(bodyStr, "<style")
		if inlineStyleCount > 2 {
			resourceOptimizationIssues++
			t.Errorf("❌ RESOURCE OPTIMIZATION: Too many inline styles (%d), should use external CSS", 
				inlineStyleCount)
		}

		// Check for CSS minification indicators
		hasMinifiedCSS := strings.Contains(bodyStr, ".min.css") || 
						  strings.Contains(bodyStr, "bootstrap.css")
		if !hasMinifiedCSS {
			t.Log("⚠️  RESOURCE OPTIMIZATION: No minified CSS detected")
		}
	})

	t.Run("JavaScript_Optimization", func(t *testing.T) {
		// Check for excessive inline JavaScript
		inlineScriptCount := strings.Count(bodyStr, "<script")
		if inlineScriptCount > 5 {
			resourceOptimizationIssues++
			t.Errorf("❌ RESOURCE OPTIMIZATION: Too many script blocks (%d), consider consolidation", 
				inlineScriptCount)
		}

		// Check for minified JavaScript
		hasMinifiedJS := strings.Contains(bodyStr, ".min.js") || 
						 strings.Contains(bodyStr, "bootstrap.js")
		if !hasMinifiedJS {
			t.Log("⚠️  RESOURCE OPTIMIZATION: No minified JavaScript detected")
		}
	})

	t.Run("Image_Optimization", func(t *testing.T) {
		// Check for image optimization
		imageCount := strings.Count(bodyStr, "<img")
		if imageCount > 10 {
			t.Logf("⚠️  RESOURCE OPTIMIZATION: High image count (%d), ensure images are optimized", 
				imageCount)
		}

		// Check for missing alt attributes (impacts performance and accessibility)
		imgNoAltCount := strings.Count(bodyStr, "<img") - strings.Count(bodyStr, "alt=")
		if imgNoAltCount > 0 {
			resourceOptimizationIssues++
			t.Errorf("❌ RESOURCE OPTIMIZATION: %d images missing alt attributes", imgNoAltCount)
		}
	})

	// Resource optimization summary
	t.Run("Resource_Optimization_Summary", func(t *testing.T) {
		if resourceOptimizationIssues > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d resource optimization issues detected", resourceOptimizationIssues)
		} else {
			t.Log("✅ All resource optimization checks passed")
		}
	})
}

// TestErrorHandlingPerformance - FORGE RED PHASE
// Validates performance of error handling and 404 pages
func TestErrorHandlingPerformance(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	errorPages := []struct {
		name string
		path string
		expectedStatus int
	}{
		{"404 Error", "/nonexistent-page", http.StatusNotFound},
		{"Invalid CRD", "/crds/invalid", http.StatusNotFound},
		{"Deep Invalid Path", "/crds/vpcs/nonexistent/deep", http.StatusNotFound},
	}

	var errorHandlingIssues int

	for _, errorPage := range errorPages {
		t.Run(fmt.Sprintf("ErrorPerformance_%s", errorPage.name), func(t *testing.T) {
			startTime := time.Now()
			
			resp, err := http.Get(server.URL + errorPage.path)
			require.NoError(t, err)
			defer resp.Body.Close()

			loadTime := time.Since(startTime)
			
			// Error pages should load quickly
			maxErrorPageLoadTime := time.Millisecond * 100
			if loadTime > maxErrorPageLoadTime {
				errorHandlingIssues++
				t.Errorf("❌ ERROR HANDLING PERFORMANCE: %s took %v, exceeds %v",
					errorPage.name, loadTime, maxErrorPageLoadTime)
			}

			// Validate expected status code
			assert.Equal(t, errorPage.expectedStatus, resp.StatusCode,
				"Error page %s returned wrong status", errorPage.name)

			// Error pages should still be substantial (proper error page, not just HTTP error)
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			if len(body) < 1000 {
				errorHandlingIssues++
				t.Errorf("❌ ERROR HANDLING: %s response too small (%d bytes), likely default HTTP error",
					errorPage.name, len(body))
			}

			t.Logf("✓ %s: %v load time, %d bytes", errorPage.name, loadTime, len(body))
		})
	}

	// Error handling summary
	t.Run("Error_Handling_Performance_Summary", func(t *testing.T) {
		if errorHandlingIssues > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d error handling performance issues detected", errorHandlingIssues)
		} else {
			t.Log("✅ All error handling performance tests passed")
		}
	})
}

// TestDatabaseQueryPerformance - FORGE RED PHASE
// Validates database query performance for data-heavy pages
func TestDatabaseQueryPerformance(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test data-heavy pages for query performance
	dataPages := []string{"/crds/vpcs", "/crds/servers", "/crds/connections", "/crds/switches"}

	var queryPerformanceIssues int

	for _, page := range dataPages {
		t.Run(fmt.Sprintf("QueryPerformance_%s", strings.ReplaceAll(page, "/", "_")), func(t *testing.T) {
			// Multiple requests to test query caching and performance consistency
			var loadTimes []time.Duration

			for i := 0; i < 3; i++ {
				startTime := time.Now()
				
				resp, err := http.Get(server.URL + page)
				require.NoError(t, err)
				
				_, err = io.ReadAll(resp.Body)
				require.NoError(t, err)
				resp.Body.Close()

				loadTime := time.Since(startTime)
				loadTimes = append(loadTimes, loadTime)
			}

			// Calculate average load time
			var totalTime time.Duration
			for _, lt := range loadTimes {
				totalTime += lt
			}
			avgLoadTime := totalTime / time.Duration(len(loadTimes))

			// Database queries should be consistent and fast
			maxQueryTime := time.Millisecond * 300
			if avgLoadTime > maxQueryTime {
				queryPerformanceIssues++
				t.Errorf("❌ QUERY PERFORMANCE: Page %s average load time %v exceeds %v",
					page, avgLoadTime, maxQueryTime)
			}

			// Check for performance consistency (max time shouldn't be much higher than average)
			maxTime := loadTimes[0]
			for _, lt := range loadTimes {
				if lt > maxTime {
					maxTime = lt
				}
			}

			if maxTime > avgLoadTime*2 {
				queryPerformanceIssues++
				t.Errorf("❌ QUERY PERFORMANCE: Page %s inconsistent load times (max %v vs avg %v)",
					page, maxTime, avgLoadTime)
			}

			t.Logf("✓ Page %s: avg %v, max %v", page, avgLoadTime, maxTime)
		})
	}

	// Query performance summary
	t.Run("Query_Performance_Summary", func(t *testing.T) {
		if queryPerformanceIssues > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d query performance issues detected", queryPerformanceIssues)
		} else {
			t.Log("✅ All database query performance tests passed")
		}
	})
}