package web_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Performance Load Testing Framework
// Implements comprehensive performance validation under load
// ZERO tolerance for performance degradation

// PerformanceMetrics represents detailed performance measurements
type PerformanceMetrics struct {
	TotalRequests      int64         `json:"total_requests"`
	SuccessfulRequests int64         `json:"successful_requests"`
	FailedRequests     int64         `json:"failed_requests"`
	ResponseTimes      []time.Duration `json:"response_times"`
	MemoryUsage        MemoryStats   `json:"memory_usage"`
	ThroughputRPS      float64       `json:"throughput_rps"`
	ErrorRate          float64       `json:"error_rate"`
	PercentileP50      time.Duration `json:"percentile_p50"`
	PercentileP95      time.Duration `json:"percentile_p95"`
	PercentileP99      time.Duration `json:"percentile_p99"`
	MaxResponseTime    time.Duration `json:"max_response_time"`
	MinResponseTime    time.Duration `json:"min_response_time"`
	AvgResponseTime    time.Duration `json:"avg_response_time"`
	TestDuration       time.Duration `json:"test_duration"`
}

// MemoryStats represents memory usage statistics
type MemoryStats struct {
	AllocMB      float64 `json:"alloc_mb"`
	TotalAllocMB float64 `json:"total_alloc_mb"`
	SysMB        float64 `json:"sys_mb"`
	NumGC        uint32  `json:"num_gc"`
	GCCPUPercent float64 `json:"gc_cpu_percent"`
}

// LoadTestConfig represents load test configuration
type LoadTestConfig struct {
	ConcurrentUsers    int           `json:"concurrent_users"`
	RequestsPerUser    int           `json:"requests_per_user"`
	TestDuration       time.Duration `json:"test_duration"`
	RampUpDuration     time.Duration `json:"ramp_up_duration"`
	ThinkTime          time.Duration `json:"think_time"`
	TimeoutPerRequest  time.Duration `json:"timeout_per_request"`
}

// TestPerformanceLoadComprehensive - Master performance testing suite
func TestPerformanceLoadComprehensive(t *testing.T) {
	t.Run("Baseline Performance", testBaselinePerformance)
	t.Run("Load Testing", testLoadTesting)
	t.Run("Stress Testing", testStressTesting)
	t.Run("Spike Testing", testSpikeTesting)
	t.Run("Endurance Testing", testEnduranceTesting)
	t.Run("Memory Leak Detection", testMemoryLeakDetection)
	t.Run("Resource Utilization", testResourceUtilization)
	t.Run("Concurrent User Simulation", testConcurrentUserSimulation)
	t.Run("Database Performance", testDatabasePerformance)
	t.Run("Static Asset Performance", testStaticAssetPerformance)
}

// testBaselinePerformance - Establish performance baseline
func testBaselinePerformance(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	pages := []struct {
		name string
		path string
		maxResponseTime time.Duration
	}{
		{"VPC List", "/crds/vpcs", 500 * time.Millisecond},
		{"Connections List", "/crds/connections", 500 * time.Millisecond},
		{"Switches List", "/crds/switches", 500 * time.Millisecond},
		{"Servers List", "/crds/servers", 500 * time.Millisecond},
		{"Dashboard", "/", 300 * time.Millisecond},
	}
	
	for _, page := range pages {
		t.Run("Baseline "+page.name, func(t *testing.T) {
			// Warm up
			for i := 0; i < 5; i++ {
				resp, err := http.Get(server.URL + page.path)
				if err == nil {
					resp.Body.Close()
				}
			}
			
			// Measure baseline performance
			var responseTimes []time.Duration
			
			for i := 0; i < 10; i++ {
				start := time.Now()
				resp, err := http.Get(server.URL + page.path)
				require.NoError(t, err)
				
				bodyBytes, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				resp.Body.Close()
				
				responseTime := time.Since(start)
				responseTimes = append(responseTimes, responseTime)
				
				// Verify successful response
				assert.Equal(t, 200, resp.StatusCode, 
					"Baseline test failed for %s", page.path)
				
				// Verify content is reasonable size
				assert.True(t, len(bodyBytes) > 1000, 
					"Response too small for %s: %d bytes", page.path, len(bodyBytes))
			}
			
			// Calculate baseline metrics
			avgTime := calculateAverage(responseTimes)
			maxTime := calculateMax(responseTimes)
			p95Time := calculatePercentile(responseTimes, 95)
			
			// Performance assertions
			assert.True(t, avgTime < page.maxResponseTime, 
				"❌ BASELINE PERFORMANCE: Average response time %v exceeds %v for %s", 
				avgTime, page.maxResponseTime, page.name)
			
			assert.True(t, maxTime < page.maxResponseTime*2, 
				"❌ BASELINE PERFORMANCE: Max response time %v exceeds %v for %s", 
				maxTime, page.maxResponseTime*2, page.name)
			
			assert.True(t, p95Time < time.Duration(float64(page.maxResponseTime)*1.5), 
				"❌ BASELINE PERFORMANCE: P95 response time %v exceeds %v for %s", 
				p95Time, time.Duration(float64(page.maxResponseTime)*1.5), page.name)
			
			t.Logf("✅ Baseline %s: avg=%v, max=%v, p95=%v", 
				page.name, avgTime, maxTime, p95Time)
		})
	}
}

// testLoadTesting - Standard load testing with realistic user load
func testLoadTesting(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	configs := []LoadTestConfig{
		{
			ConcurrentUsers:   10,
			RequestsPerUser:   20,
			TestDuration:      30 * time.Second,
			RampUpDuration:    5 * time.Second,
			ThinkTime:         100 * time.Millisecond,
			TimeoutPerRequest: 5 * time.Second,
		},
		{
			ConcurrentUsers:   25,
			RequestsPerUser:   15,
			TestDuration:      45 * time.Second,
			RampUpDuration:    10 * time.Second,
			ThinkTime:         200 * time.Millisecond,
			TimeoutPerRequest: 5 * time.Second,
		},
		{
			ConcurrentUsers:   50,
			RequestsPerUser:   10,
			TestDuration:      60 * time.Second,
			RampUpDuration:    15 * time.Second,
			ThinkTime:         300 * time.Millisecond,
			TimeoutPerRequest: 5 * time.Second,
		},
	}
	
	for _, config := range configs {
		t.Run(fmt.Sprintf("Load Test %d users", config.ConcurrentUsers), func(t *testing.T) {
			metrics := executeLoadTest(t, server, config)
			
			// Performance requirements
			assert.True(t, metrics.ErrorRate < 1.0, 
				"❌ LOAD TEST FAILURE: Error rate %.2f%% exceeds 1%% threshold", metrics.ErrorRate)
			
			assert.True(t, metrics.AvgResponseTime < 2*time.Second, 
				"❌ LOAD TEST FAILURE: Average response time %v exceeds 2s threshold", 
				metrics.AvgResponseTime)
			
			assert.True(t, metrics.PercentileP95 < 5*time.Second, 
				"❌ LOAD TEST FAILURE: P95 response time %v exceeds 5s threshold", 
				metrics.PercentileP95)
			
			assert.True(t, metrics.ThroughputRPS > float64(config.ConcurrentUsers)*0.5, 
				"❌ LOAD TEST FAILURE: Throughput %.2f RPS too low for %d users", 
				metrics.ThroughputRPS, config.ConcurrentUsers)
			
			t.Logf("✅ Load Test %d users: %.2f%% success, %.2f RPS, avg=%v, p95=%v", 
				config.ConcurrentUsers, 100-metrics.ErrorRate, metrics.ThroughputRPS,
				metrics.AvgResponseTime, metrics.PercentileP95)
		})
	}
}

// testStressTesting - High load stress testing
func testStressTesting(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	stressConfig := LoadTestConfig{
		ConcurrentUsers:   100,
		RequestsPerUser:   50,
		TestDuration:      120 * time.Second,
		RampUpDuration:    30 * time.Second,
		ThinkTime:         50 * time.Millisecond,
		TimeoutPerRequest: 10 * time.Second,
	}
	
	t.Run("Stress Test 100 users", func(t *testing.T) {
		metrics := executeLoadTest(t, server, stressConfig)
		
		// Stress test requirements (more lenient)
		assert.True(t, metrics.ErrorRate < 5.0, 
			"❌ STRESS TEST FAILURE: Error rate %.2f%% exceeds 5%% threshold", metrics.ErrorRate)
		
		assert.True(t, metrics.AvgResponseTime < 10*time.Second, 
			"❌ STRESS TEST FAILURE: Average response time %v exceeds 10s threshold", 
			metrics.AvgResponseTime)
		
		assert.True(t, metrics.PercentileP95 < 30*time.Second, 
			"❌ STRESS TEST FAILURE: P95 response time %v exceeds 30s threshold", 
			metrics.PercentileP95)
		
		// System should not crash
		assert.True(t, metrics.SuccessfulRequests > 0, 
			"❌ STRESS TEST FAILURE: No successful requests - system may have crashed")
		
		t.Logf("✅ Stress Test: %.2f%% success, %.2f RPS, avg=%v, p95=%v, memory=%.2fMB", 
			100-metrics.ErrorRate, metrics.ThroughputRPS, metrics.AvgResponseTime, 
			metrics.PercentileP95, metrics.MemoryUsage.AllocMB)
	})
}

// testSpikeTesting - Sudden load spike testing
func testSpikeTesting(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	t.Run("Traffic Spike Test", func(t *testing.T) {
		// Normal load phase
		normalConfig := LoadTestConfig{
			ConcurrentUsers:   10,
			RequestsPerUser:   10,
			TestDuration:      15 * time.Second,
			RampUpDuration:    2 * time.Second,
			ThinkTime:         100 * time.Millisecond,
			TimeoutPerRequest: 5 * time.Second,
		}
		
		normalMetrics := executeLoadTest(t, server, normalConfig)
		
		// Spike phase - sudden increase
		spikeConfig := LoadTestConfig{
			ConcurrentUsers:   200,
			RequestsPerUser:   5,
			TestDuration:      30 * time.Second,
			RampUpDuration:    1 * time.Second, // Sudden spike
			ThinkTime:         50 * time.Millisecond,
			TimeoutPerRequest: 10 * time.Second,
		}
		
		spikeMetrics := executeLoadTest(t, server, spikeConfig)
		
		// Recovery phase
		recoveryConfig := LoadTestConfig{
			ConcurrentUsers:   10,
			RequestsPerUser:   10,
			TestDuration:      15 * time.Second,
			RampUpDuration:    2 * time.Second,
			ThinkTime:         100 * time.Millisecond,
			TimeoutPerRequest: 5 * time.Second,
		}
		
		recoveryMetrics := executeLoadTest(t, server, recoveryConfig)
		
		// Spike test assertions
		assert.True(t, spikeMetrics.ErrorRate < 25.0, 
			"❌ SPIKE TEST FAILURE: Error rate %.2f%% exceeds 25%% during spike", 
			spikeMetrics.ErrorRate)
		
		// System should recover after spike
		assert.True(t, recoveryMetrics.ErrorRate < normalMetrics.ErrorRate*2, 
			"❌ SPIKE RECOVERY FAILURE: Recovery error rate %.2f%% too high (normal: %.2f%%)", 
			recoveryMetrics.ErrorRate, normalMetrics.ErrorRate)
		
		t.Logf("✅ Spike Test: Normal=%.2f%%, Spike=%.2f%%, Recovery=%.2f%% error rates", 
			normalMetrics.ErrorRate, spikeMetrics.ErrorRate, recoveryMetrics.ErrorRate)
	})
}

// testEnduranceTesting - Long-duration endurance testing
func testEnduranceTesting(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping endurance test in short mode")
	}
	
	server := setupTestServer(t)
	defer server.Close()
	
	enduranceConfig := LoadTestConfig{
		ConcurrentUsers:   20,
		RequestsPerUser:   100,
		TestDuration:      5 * time.Minute,
		RampUpDuration:    30 * time.Second,
		ThinkTime:         250 * time.Millisecond,
		TimeoutPerRequest: 10 * time.Second,
	}
	
	t.Run("Endurance Test 5 minutes", func(t *testing.T) {
		initialMemory := getMemoryStats()
		
		metrics := executeLoadTest(t, server, enduranceConfig)
		
		finalMemory := getMemoryStats()
		
		// Endurance test requirements
		assert.True(t, metrics.ErrorRate < 2.0, 
			"❌ ENDURANCE TEST FAILURE: Error rate %.2f%% exceeds 2%% threshold", 
			metrics.ErrorRate)
		
		// Check for memory leaks
		memoryGrowth := finalMemory.AllocMB - initialMemory.AllocMB
		assert.True(t, memoryGrowth < 100.0, 
			"❌ MEMORY LEAK DETECTED: Memory grew by %.2fMB during endurance test", 
			memoryGrowth)
		
		// Performance should remain stable
		assert.True(t, metrics.AvgResponseTime < 3*time.Second, 
			"❌ ENDURANCE TEST FAILURE: Average response time %v exceeds 3s threshold", 
			metrics.AvgResponseTime)
		
		t.Logf("✅ Endurance Test: %.2f%% success, memory growth=%.2fMB, avg=%v", 
			100-metrics.ErrorRate, memoryGrowth, metrics.AvgResponseTime)
	})
}

// testMemoryLeakDetection - Memory leak detection
func testMemoryLeakDetection(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	t.Run("Memory Leak Detection", func(t *testing.T) {
		// Baseline memory measurement
		runtime.GC()
		time.Sleep(100 * time.Millisecond)
		initialMemory := getMemoryStats()
		
		// Execute multiple rounds of requests
		for round := 1; round <= 5; round++ {
			config := LoadTestConfig{
				ConcurrentUsers:   10,
				RequestsPerUser:   20,
				TestDuration:      30 * time.Second,
				RampUpDuration:    2 * time.Second,
				ThinkTime:         50 * time.Millisecond,
				TimeoutPerRequest: 5 * time.Second,
			}
			
			executeLoadTest(t, server, config)
			
			// Force garbage collection
			runtime.GC()
			time.Sleep(100 * time.Millisecond)
			
			currentMemory := getMemoryStats()
			memoryGrowth := currentMemory.AllocMB - initialMemory.AllocMB
			
			t.Logf("Round %d: Memory=%.2fMB, Growth=%.2fMB, GC=%d", 
				round, currentMemory.AllocMB, memoryGrowth, currentMemory.NumGC)
			
			// Memory should not grow excessively
			if round >= 3 { // Allow some initial growth
				assert.True(t, memoryGrowth < 50.0, 
					"❌ POTENTIAL MEMORY LEAK: Memory grew by %.2fMB after round %d", 
					memoryGrowth, round)
			}
		}
		
		// Final check
		runtime.GC()
		time.Sleep(100 * time.Millisecond)
		finalMemory := getMemoryStats()
		totalGrowth := finalMemory.AllocMB - initialMemory.AllocMB
		
		assert.True(t, totalGrowth < 100.0, 
			"❌ MEMORY LEAK DETECTED: Total memory growth %.2fMB exceeds 100MB threshold", 
			totalGrowth)
		
		t.Logf("✅ Memory Leak Test: Total growth=%.2fMB, Final memory=%.2fMB", 
			totalGrowth, finalMemory.AllocMB)
	})
}

// testResourceUtilization - Resource utilization monitoring
func testResourceUtilization(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	t.Run("Resource Utilization", func(t *testing.T) {
		config := LoadTestConfig{
			ConcurrentUsers:   50,
			RequestsPerUser:   20,
			TestDuration:      60 * time.Second,
			RampUpDuration:    10 * time.Second,
			ThinkTime:         100 * time.Millisecond,
			TimeoutPerRequest: 5 * time.Second,
		}
		
		// Monitor resources during test
		var maxMemory float64
		var goroutineCount int
		
		done := make(chan bool)
		go func() {
			ticker := time.NewTicker(5 * time.Second)
			defer ticker.Stop()
			
			for {
				select {
				case <-done:
					return
				case <-ticker.C:
					memory := getMemoryStats()
					if memory.AllocMB > maxMemory {
						maxMemory = memory.AllocMB
					}
					
					goroutineCount = runtime.NumGoroutine()
					
					t.Logf("Resource Monitor: Memory=%.2fMB, Goroutines=%d, GC=%d", 
						memory.AllocMB, goroutineCount, memory.NumGC)
				}
			}
		}()
		
		metrics := executeLoadTest(t, server, config)
		close(done)
		
		// Resource utilization assertions
		assert.True(t, maxMemory < 500.0, 
			"❌ RESOURCE UTILIZATION: Peak memory %.2fMB exceeds 500MB threshold", maxMemory)
		
		assert.True(t, goroutineCount < 1000, 
			"❌ RESOURCE UTILIZATION: Goroutine count %d exceeds 1000 threshold", goroutineCount)
		
		assert.True(t, metrics.MemoryUsage.GCCPUPercent < 30.0, 
			"❌ RESOURCE UTILIZATION: GC CPU usage %.2f%% exceeds 30%% threshold", 
			metrics.MemoryUsage.GCCPUPercent)
		
		t.Logf("✅ Resource Utilization: Peak memory=%.2fMB, Goroutines=%d, GC CPU=%.2f%%", 
			maxMemory, goroutineCount, metrics.MemoryUsage.GCCPUPercent)
	})
}

// testConcurrentUserSimulation - Realistic user behavior simulation
func testConcurrentUserSimulation(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	t.Run("Realistic User Simulation", func(t *testing.T) {
		userJourneys := [][]string{
			{"/", "/crds/vpcs", "/crds/vpc-attachments", "/crds/vpc-peerings"},
			{"/", "/crds/connections", "/crds/switches", "/crds/servers"},
			{"/", "/crds/switches", "/crds/switch-groups", "/crds/vlan-namespaces"},
			{"/", "/crds/external-systems", "/crds/external-attachments", "/crds/external-peerings"},
		}
		
		concurrentUsers := 25
		testDuration := 60 * time.Second
		
		var wg sync.WaitGroup
		var totalRequests int64
		var successfulRequests int64
		var responseTimes []time.Duration
		var responseTimesMutex sync.Mutex
		
		start := time.Now()
		
		for i := 0; i < concurrentUsers; i++ {
			wg.Add(1)
			go func(userID int) {
				defer wg.Done()
				
				journey := userJourneys[userID%len(userJourneys)]
				client := &http.Client{Timeout: 10 * time.Second}
				
				endTime := start.Add(testDuration)
				
				for time.Now().Before(endTime) {
					for _, page := range journey {
						atomic.AddInt64(&totalRequests, 1)
						
						reqStart := time.Now()
						resp, err := client.Get(server.URL + page)
						duration := time.Since(reqStart)
						
						if err == nil && resp.StatusCode == 200 {
							atomic.AddInt64(&successfulRequests, 1)
							resp.Body.Close()
						} else if resp != nil {
							resp.Body.Close()
						}
						
						responseTimesMutex.Lock()
						responseTimes = append(responseTimes, duration)
						responseTimesMutex.Unlock()
						
						// Think time between pages
						time.Sleep(time.Duration(200+userID*10) * time.Millisecond)
						
						if time.Now().After(endTime) {
							break
						}
					}
					
					// Think time between journey iterations
					time.Sleep(time.Duration(1000+userID*50) * time.Millisecond)
				}
			}(i)
		}
		
		wg.Wait()
		actualDuration := time.Since(start)
		
		// Calculate metrics
		total := atomic.LoadInt64(&totalRequests)
		successful := atomic.LoadInt64(&successfulRequests)
		errorRate := float64(total-successful) / float64(total) * 100
		throughput := float64(successful) / actualDuration.Seconds()
		
		responseTimesMutex.Lock()
		avgResponseTime := calculateAverage(responseTimes)
		p95ResponseTime := calculatePercentile(responseTimes, 95)
		responseTimesMutex.Unlock()
		
		// User simulation assertions
		assert.True(t, errorRate < 5.0, 
			"❌ USER SIMULATION FAILURE: Error rate %.2f%% exceeds 5%% threshold", errorRate)
		
		assert.True(t, avgResponseTime < 3*time.Second, 
			"❌ USER SIMULATION FAILURE: Average response time %v exceeds 3s threshold", 
			avgResponseTime)
		
		assert.True(t, throughput > float64(concurrentUsers)*0.3, 
			"❌ USER SIMULATION FAILURE: Throughput %.2f RPS too low for %d users", 
			throughput, concurrentUsers)
		
		t.Logf("✅ User Simulation: %d users, %.2f%% success, %.2f RPS, avg=%v, p95=%v", 
			concurrentUsers, 100-errorRate, throughput, avgResponseTime, p95ResponseTime)
	})
}

// testDatabasePerformance - Database performance under load
func testDatabasePerformance(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	t.Run("Database Performance", func(t *testing.T) {
		// Test pages that likely hit database
		dbPages := []string{
			"/crds/vpcs",
			"/crds/connections",
			"/crds/switches",
			"/crds/servers",
		}
		
		config := LoadTestConfig{
			ConcurrentUsers:   30,
			RequestsPerUser:   25,
			TestDuration:      45 * time.Second,
			RampUpDuration:    5 * time.Second,
			ThinkTime:         100 * time.Millisecond,
			TimeoutPerRequest: 5 * time.Second,
		}
		
		var allResponseTimes []time.Duration
		var totalErrors int64
		var totalRequests int64
		
		var wg sync.WaitGroup
		start := time.Now()
		
		for i := 0; i < config.ConcurrentUsers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				
				client := &http.Client{Timeout: config.TimeoutPerRequest}
				endTime := start.Add(config.TestDuration)
				
				for j := 0; j < config.RequestsPerUser && time.Now().Before(endTime); j++ {
					page := dbPages[j%len(dbPages)]
					
					atomic.AddInt64(&totalRequests, 1)
					reqStart := time.Now()
					
					resp, err := client.Get(server.URL + page)
					duration := time.Since(reqStart)
					
					if err != nil || resp.StatusCode != 200 {
						atomic.AddInt64(&totalErrors, 1)
					}
					
					if resp != nil {
						resp.Body.Close()
					}
					
					allResponseTimes = append(allResponseTimes, duration)
					time.Sleep(config.ThinkTime)
				}
			}()
		}
		
		wg.Wait()
		
		total := atomic.LoadInt64(&totalRequests)
		errors := atomic.LoadInt64(&totalErrors)
		errorRate := float64(errors) / float64(total) * 100
		
		avgResponseTime := calculateAverage(allResponseTimes)
		p95ResponseTime := calculatePercentile(allResponseTimes, 95)
		
		// Database performance assertions
		assert.True(t, errorRate < 3.0, 
			"❌ DATABASE PERFORMANCE: Error rate %.2f%% exceeds 3%% threshold", errorRate)
		
		assert.True(t, avgResponseTime < 2*time.Second, 
			"❌ DATABASE PERFORMANCE: Average response time %v exceeds 2s threshold", 
			avgResponseTime)
		
		assert.True(t, p95ResponseTime < 5*time.Second, 
			"❌ DATABASE PERFORMANCE: P95 response time %v exceeds 5s threshold", 
			p95ResponseTime)
		
		t.Logf("✅ Database Performance: %.2f%% success, avg=%v, p95=%v", 
			100-errorRate, avgResponseTime, p95ResponseTime)
	})
}

// testStaticAssetPerformance - Static asset loading performance
func testStaticAssetPerformance(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	t.Run("Static Asset Performance", func(t *testing.T) {
		// Get a page and extract static asset references
		resp, err := http.Get(server.URL + "/crds/vpcs")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		bodyBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		html := string(bodyBytes)
		
		// Extract CSS and JS references
		var assets []string
		
		// Find CSS links
		if strings.Contains(html, "bootstrap@5.3.0") {
			assets = append(assets, "https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css")
		}
		
		// Find JS scripts
		if strings.Contains(html, "bootstrap.bundle.min.js") {
			assets = append(assets, "https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js")
		}
		
		// Test asset loading performance
		for _, asset := range assets {
			t.Run("Asset "+asset, func(t *testing.T) {
				client := &http.Client{Timeout: 10 * time.Second}
				
				var loadTimes []time.Duration
				for i := 0; i < 5; i++ {
					start := time.Now()
					resp, err := client.Get(asset)
					loadTime := time.Since(start)
					
					if err == nil {
						resp.Body.Close()
						loadTimes = append(loadTimes, loadTime)
					} else {
						t.Logf("⚠️  Asset load failed: %s (%v)", asset, err)
						return
					}
				}
				
				if len(loadTimes) > 0 {
					avgLoadTime := calculateAverage(loadTimes)
					assert.True(t, avgLoadTime < 2*time.Second, 
						"❌ STATIC ASSET PERFORMANCE: Asset load time %v exceeds 2s threshold for %s", 
						avgLoadTime, asset)
					
					t.Logf("✅ Asset performance %s: avg=%v", asset, avgLoadTime)
				}
			})
		}
	})
}

// executeLoadTest performs a load test with the given configuration
func executeLoadTest(t *testing.T, server *httptest.Server, config LoadTestConfig) PerformanceMetrics {
	ctx, cancel := context.WithTimeout(context.Background(), config.TestDuration+config.RampUpDuration+10*time.Second)
	defer cancel()
	
	var totalRequests int64
	var successfulRequests int64
	var responseTimes []time.Duration
	var responseTimesMutex sync.Mutex
	
	var wg sync.WaitGroup
	start := time.Now()
	
	// Ramp up users gradually
	userStartInterval := config.RampUpDuration / time.Duration(config.ConcurrentUsers)
	
	for i := 0; i < config.ConcurrentUsers; i++ {
		wg.Add(1)
		
		go func(userID int) {
			defer wg.Done()
			
			// Wait for ramp-up
			time.Sleep(time.Duration(userID) * userStartInterval)
			
			client := &http.Client{Timeout: config.TimeoutPerRequest}
			endTime := start.Add(config.TestDuration + config.RampUpDuration)
			
			pages := []string{"/crds/vpcs", "/crds/connections", "/crds/switches", "/crds/servers"}
			
			for j := 0; j < config.RequestsPerUser && time.Now().Before(endTime); j++ {
				select {
				case <-ctx.Done():
					return
				default:
				}
				
				page := pages[j%len(pages)]
				atomic.AddInt64(&totalRequests, 1)
				
				reqStart := time.Now()
				resp, err := client.Get(server.URL + page)
				duration := time.Since(reqStart)
				
				responseTimesMutex.Lock()
				responseTimes = append(responseTimes, duration)
				responseTimesMutex.Unlock()
				
				if err == nil && resp != nil && resp.StatusCode == 200 {
					atomic.AddInt64(&successfulRequests, 1)
					resp.Body.Close()
				} else if resp != nil {
					resp.Body.Close()
				}
				
				time.Sleep(config.ThinkTime)
			}
		}(i)
	}
	
	wg.Wait()
	
	finalMemory := getMemoryStats()
	actualDuration := time.Since(start)
	
	total := atomic.LoadInt64(&totalRequests)
	successful := atomic.LoadInt64(&successfulRequests)
	failed := total - successful
	
	errorRate := 0.0
	if total > 0 {
		errorRate = float64(failed) / float64(total) * 100
	}
	
	throughput := float64(successful) / actualDuration.Seconds()
	
	responseTimesMutex.Lock()
	defer responseTimesMutex.Unlock()
	
	return PerformanceMetrics{
		TotalRequests:      total,
		SuccessfulRequests: successful,
		FailedRequests:     failed,
		ResponseTimes:      responseTimes,
		MemoryUsage:        finalMemory,
		ThroughputRPS:      throughput,
		ErrorRate:          errorRate,
		PercentileP50:      calculatePercentile(responseTimes, 50),
		PercentileP95:      calculatePercentile(responseTimes, 95),
		PercentileP99:      calculatePercentile(responseTimes, 99),
		MaxResponseTime:    calculateMax(responseTimes),
		MinResponseTime:    calculateMin(responseTimes),
		AvgResponseTime:    calculateAverage(responseTimes),
		TestDuration:       actualDuration,
	}
}

// Helper functions for performance calculations

func getMemoryStats() MemoryStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	return MemoryStats{
		AllocMB:      float64(m.Alloc) / 1024 / 1024,
		TotalAllocMB: float64(m.TotalAlloc) / 1024 / 1024,
		SysMB:        float64(m.Sys) / 1024 / 1024,
		NumGC:        m.NumGC,
		GCCPUPercent: m.GCCPUFraction * 100,
	}
}

func calculateAverage(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	
	var total time.Duration
	for _, d := range durations {
		total += d
	}
	
	return total / time.Duration(len(durations))
}

func calculatePercentile(durations []time.Duration, percentile float64) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	
	sorted := make([]time.Duration, len(durations))
	copy(sorted, durations)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] < sorted[j]
	})
	
	index := int(float64(len(sorted)) * percentile / 100.0)
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	
	return sorted[index]
}

func calculateMax(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	
	max := durations[0]
	for _, d := range durations[1:] {
		if d > max {
			max = d
		}
	}
	
	return max
}

func calculateMin(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	
	min := durations[0]
	for _, d := range durations[1:] {
		if d < min {
			min = d
		}
	}
	
	return min
}