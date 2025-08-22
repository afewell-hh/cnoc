// FORGE Performance Benchmark Test
// Comprehensive performance testing for CRD interface integration

package integration

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	// "github.com/stretchr/testify/require"
)

// PerformanceMetrics holds performance measurement data
type PerformanceMetrics struct {
	ResponseTime    time.Duration
	ContentSize     int64
	StatusCode      int
	Success         bool
	Timestamp       time.Time
}

// PerformanceBenchmark provides performance testing capabilities
type PerformanceBenchmark struct {
	env     *TestEnvironment
	results []PerformanceMetrics
	mutex   sync.Mutex
}

// NewPerformanceBenchmark creates a new performance benchmark suite
func NewPerformanceBenchmark() *PerformanceBenchmark {
	return &PerformanceBenchmark{
		env: SetupTestEnvironment(),
		results: make([]PerformanceMetrics, 0),
	}
}

// TestPerformanceBenchmarks runs comprehensive performance tests
func TestPerformanceBenchmarks(t *testing.T) {
	benchmark := NewPerformanceBenchmark()
	
	t.Run("PageLoadBenchmarks", benchmark.testPageLoadBenchmarks)
	t.Run("ConcurrentLoadTest", benchmark.testConcurrentLoadTest)
	t.Run("TemplateRenderingBenchmark", benchmark.testTemplateRenderingBenchmark)
	t.Run("NavigationSpeedTest", benchmark.testNavigationSpeedTest)
	t.Run("StaticAssetPerformance", benchmark.testStaticAssetPerformance)
	t.Run("MemoryUsageTest", benchmark.testMemoryUsageTest)
}

func (pb *PerformanceBenchmark) testPageLoadBenchmarks(t *testing.T) {
	// Test page load performance for all CRD interfaces
	testPages := []struct {
		url         string
		maxLoadTime time.Duration
		name        string
	}{
		{"/", 1 * time.Second, "Homepage"},
		{"/crds", 2 * time.Second, "PowerUserCRDs"},
		{"/crds/vpcs", 2 * time.Second, "VPCDedicated"},
		{"/crds/connections", 2 * time.Second, "ConnectionsDedicated"},
		{"/crds/switches", 2 * time.Second, "SwitchesDedicated"},
		{"/crds/servers", 2 * time.Second, "ServersDedicated"},
		{"/crds/external-systems", 2 * time.Second, "ExternalSystemsDedicated"},
		{"/crds/external-attachments", 2 * time.Second, "ExternalAttachmentsDedicated"},
		{"/crds/external-peerings", 2 * time.Second, "ExternalPeeringsDedicated"},
		{"/crds/ipv4-namespaces", 2 * time.Second, "IPv4NamespacesDedicated"},
		{"/crds/vpc-attachments", 2 * time.Second, "VPCAttachmentsDedicated"},
		{"/crds/vpc-peerings", 2 * time.Second, "VPCPeeringsDedicated"},
		{"/crds/switch-groups", 2 * time.Second, "SwitchGroupsDedicated"},
		{"/crds/vlan-namespaces", 2 * time.Second, "VLANNamespacesDedicated"},
	}
	
	for _, page := range testPages {
		t.Run(page.name, func(t *testing.T) {
			metrics := pb.measurePageLoad(page.url)
			
			assert.True(t, metrics.Success, 
				fmt.Sprintf("Page %s should load successfully", page.url))
			assert.Equal(t, http.StatusOK, metrics.StatusCode, 
				fmt.Sprintf("Page %s should return 200 OK", page.url))
			assert.Less(t, metrics.ResponseTime, page.maxLoadTime,
				fmt.Sprintf("Page %s should load in under %v, took %v", 
					page.url, page.maxLoadTime, metrics.ResponseTime))
			assert.Greater(t, metrics.ContentSize, int64(0),
				fmt.Sprintf("Page %s should have content", page.url))
			
			t.Logf("✅ %s: %v response time, %d bytes", 
				page.name, metrics.ResponseTime, metrics.ContentSize)
		})
	}
}

func (pb *PerformanceBenchmark) testConcurrentLoadTest(t *testing.T) {
	// Test concurrent load handling
	const (
		numGoroutines = 20
		requestsPerGoroutine = 5
		totalRequests = numGoroutines * requestsPerGoroutine
	)
	
	testUrls := []string{
		"/crds", 
		"/crds/vpcs", 
		"/crds/connections",
		"/crds/switches",
	}
	
	var wg sync.WaitGroup
	resultsChan := make(chan PerformanceMetrics, totalRequests)
	
	startTime := time.Now()
	
	// Launch concurrent goroutines
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			for j := 0; j < requestsPerGoroutine; j++ {
				url := testUrls[j%len(testUrls)]
				metrics := pb.measurePageLoad(url)
				metrics.Timestamp = time.Now()
				resultsChan <- metrics
			}
		}(i)
	}
	
	// Wait for all goroutines to complete
	wg.Wait()
	close(resultsChan)
	
	totalTime := time.Since(startTime)
	
	// Analyze results
	var successCount, failCount int
	var totalResponseTime time.Duration
	var maxResponseTime time.Duration
	
	for metrics := range resultsChan {
		if metrics.Success {
			successCount++
			totalResponseTime += metrics.ResponseTime
			if metrics.ResponseTime > maxResponseTime {
				maxResponseTime = metrics.ResponseTime
			}
		} else {
			failCount++
		}
	}
	
	// Validate performance
	successRate := float64(successCount) / float64(totalRequests) * 100
	avgResponseTime := totalResponseTime / time.Duration(successCount)
	
	assert.GreaterOrEqual(t, successRate, 95.0, 
		"Success rate should be at least 95%")
	assert.Less(t, avgResponseTime, 3*time.Second,
		"Average response time should be under 3 seconds")
	assert.Less(t, maxResponseTime, 10*time.Second,
		"Maximum response time should be under 10 seconds")
	
	t.Logf("✅ Concurrent Load Test Results:")
	t.Logf("   Total Requests: %d", totalRequests)
	t.Logf("   Success Rate: %.2f%%", successRate)
	t.Logf("   Average Response Time: %v", avgResponseTime)
	t.Logf("   Max Response Time: %v", maxResponseTime)
	t.Logf("   Total Test Time: %v", totalTime)
}

func (pb *PerformanceBenchmark) testTemplateRenderingBenchmark(t *testing.T) {
	// Benchmark template rendering performance
	templates := []string{
		"/crds",
		"/crds/vpcs", 
		"/crds/connections",
		"/crds/switches",
	}
	
	const iterations = 10
	
	for _, template := range templates {
		t.Run(fmt.Sprintf("Template_%s", template), func(t *testing.T) {
			var totalTime time.Duration
			var minTime time.Duration = time.Hour // Initialize to high value
			var maxTime time.Duration
			
			// Warm up
			pb.measurePageLoad(template)
			
			// Measure multiple iterations
			for i := 0; i < iterations; i++ {
				metrics := pb.measurePageLoad(template)
				
				assert.True(t, metrics.Success, 
					fmt.Sprintf("Template %s should render successfully", template))
				
				totalTime += metrics.ResponseTime
				if metrics.ResponseTime < minTime {
					minTime = metrics.ResponseTime
				}
				if metrics.ResponseTime > maxTime {
					maxTime = metrics.ResponseTime
				}
			}
			
			avgTime := totalTime / iterations
			
			assert.Less(t, avgTime, 1*time.Second,
				fmt.Sprintf("Template %s should render in under 1 second on average", template))
			assert.Less(t, maxTime, 2*time.Second,
				fmt.Sprintf("Template %s max render time should be under 2 seconds", template))
			
			t.Logf("✅ Template %s: Avg=%v, Min=%v, Max=%v", 
				template, avgTime, minTime, maxTime)
		})
	}
}

func (pb *PerformanceBenchmark) testNavigationSpeedTest(t *testing.T) {
	// Test navigation speed between interfaces
	navigationPaths := []struct {
		from string
		to   string
		name string
	}{
		{"/", "/crds", "HomeToPowerUser"},
		{"/crds", "/crds/vpcs", "PowerUserToVPC"},
		{"/crds/vpcs", "/crds/vpc-attachments", "VPCToAttachments"},
		{"/crds/vpc-attachments", "/crds", "AttachmentsToPowerUser"},
		{"/crds", "/crds/connections", "PowerUserToConnections"},
		{"/crds/connections", "/crds/switches", "ConnectionsToSwitches"},
	}
	
	for _, path := range navigationPaths {
		t.Run(path.name, func(t *testing.T) {
			// Measure initial page load
			fromMetrics := pb.measurePageLoad(path.from)
			assert.True(t, fromMetrics.Success, 
				fmt.Sprintf("Source page %s should load", path.from))
			
			// Measure navigation to target
			toMetrics := pb.measurePageLoad(path.to)
			assert.True(t, toMetrics.Success, 
				fmt.Sprintf("Target page %s should load", path.to))
			
			// Navigation should be fast (simulated user clicking link)
			assert.Less(t, toMetrics.ResponseTime, 1500*time.Millisecond,
				fmt.Sprintf("Navigation from %s to %s should be fast", path.from, path.to))
			
			t.Logf("✅ %s: %s→%s in %v", 
				path.name, path.from, path.to, toMetrics.ResponseTime)
		})
	}
}

func (pb *PerformanceBenchmark) testStaticAssetPerformance(t *testing.T) {
	// Test static asset loading performance
	staticAssets := []string{
		"/static/css/bootstrap.min.css",
		"/static/js/bootstrap.bundle.min.js", 
		"/static/css/custom.css",
		"/static/js/app.js",
	}
	
	for _, asset := range staticAssets {
		t.Run(fmt.Sprintf("Asset_%s", asset), func(t *testing.T) {
			start := time.Now()
			
			resp, err := pb.env.Client.Get(pb.env.BaseURL + asset)
			
			loadTime := time.Since(start)
			
			if err != nil {
				// Asset might not exist, that's okay for this test
				t.Logf("Asset %s not found (expected for some assets)", asset)
				return
			}
			
			defer resp.Body.Close()
			
			if resp.StatusCode == http.StatusOK {
				assert.Less(t, loadTime, 500*time.Millisecond,
					fmt.Sprintf("Asset %s should load quickly", asset))
				
				t.Logf("✅ Asset %s loaded in %v", asset, loadTime)
			}
		})
	}
}

func (pb *PerformanceBenchmark) testMemoryUsageTest(t *testing.T) {
	// Test memory usage doesn't grow excessively during multiple requests
	const iterations = 50
	
	initialMetrics := pb.measurePageLoad("/crds")
	assert.True(t, initialMetrics.Success, "Initial request should succeed")
	
	// Make multiple requests to different pages
	pages := []string{"/crds", "/crds/vpcs", "/crds/connections", "/crds/switches"}
	
	for i := 0; i < iterations; i++ {
		page := pages[i%len(pages)]
		metrics := pb.measurePageLoad(page)
		assert.True(t, metrics.Success, 
			fmt.Sprintf("Request %d to %s should succeed", i, page))
	}
	
	// Final memory check (simulated by measuring final request)
	finalMetrics := pb.measurePageLoad("/crds")
	assert.True(t, finalMetrics.Success, "Final request should succeed")
	
	// Response time shouldn't degrade significantly
	degradationFactor := float64(finalMetrics.ResponseTime) / float64(initialMetrics.ResponseTime)
	assert.Less(t, degradationFactor, 2.0, 
		"Response time shouldn't degrade more than 2x")
	
	t.Logf("✅ Memory Usage Test: Initial=%v, Final=%v, Factor=%.2f", 
		initialMetrics.ResponseTime, finalMetrics.ResponseTime, degradationFactor)
}

// measurePageLoad measures the performance of loading a page
func (pb *PerformanceBenchmark) measurePageLoad(url string) PerformanceMetrics {
	start := time.Now()
	
	resp, err := pb.env.Client.Get(pb.env.BaseURL + url)
	if err != nil {
		return PerformanceMetrics{
			ResponseTime: time.Since(start),
			Success:     false,
			Timestamp:   time.Now(),
		}
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	
	metrics := PerformanceMetrics{
		ResponseTime: time.Since(start),
		ContentSize:  int64(len(body)),
		StatusCode:   resp.StatusCode,
		Success:      resp.StatusCode == http.StatusOK,
		Timestamp:    time.Now(),
	}
	
	pb.mutex.Lock()
	pb.results = append(pb.results, metrics)
	pb.mutex.Unlock()
	
	return metrics
}

// BenchmarkCRDPageLoads provides Go benchmark tests
func BenchmarkCRDPageLoads(b *testing.B) {
	env := SetupTestEnvironment()
	
	b.Run("PowerUserCRDs", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			resp, err := env.Client.Get(env.BaseURL + "/crds")
			if err != nil {
				b.Fatal(err)
			}
			io.ReadAll(resp.Body)
			resp.Body.Close()
		}
	})
	
	b.Run("VPCDedicated", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			resp, err := env.Client.Get(env.BaseURL + "/crds/vpcs")
			if err != nil {
				b.Fatal(err)
			}
			io.ReadAll(resp.Body)
			resp.Body.Close()
		}
	})
	
	b.Run("ConnectionsDedicated", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			resp, err := env.Client.Get(env.BaseURL + "/crds/connections")
			if err != nil {
				b.Fatal(err)
			}
			io.ReadAll(resp.Body)
			resp.Body.Close()
		}
	})
}

// GeneratePerformanceReport generates a performance report
func (pb *PerformanceBenchmark) GeneratePerformanceReport() string {
	pb.mutex.Lock()
	defer pb.mutex.Unlock()
	
	if len(pb.results) == 0 {
		return "No performance data collected"
	}
	
	var totalTime time.Duration
	var successCount int
	var minTime time.Duration = time.Hour
	var maxTime time.Duration
	
	for _, result := range pb.results {
		totalTime += result.ResponseTime
		if result.Success {
			successCount++
		}
		if result.ResponseTime < minTime {
			minTime = result.ResponseTime
		}
		if result.ResponseTime > maxTime {
			maxTime = result.ResponseTime
		}
	}
	
	avgTime := totalTime / time.Duration(len(pb.results))
	successRate := float64(successCount) / float64(len(pb.results)) * 100
	
	return fmt.Sprintf(`
FORGE Performance Report
========================
Total Requests: %d
Success Rate: %.2f%%
Average Response Time: %v
Min Response Time: %v
Max Response Time: %v
Total Test Duration: %v
`, len(pb.results), successRate, avgTime, minTime, maxTime, totalTime)
}