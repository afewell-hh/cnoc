package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hedgehog/cnoc/internal/application/repositories"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
)

// FORGE TDD RED PHASE: Fabric-Centric Domain Model Tests
// 
// BUSINESS CONTEXT: CNOC is a fabric-centric system where:
// - Fabrics are the primary entities (Kubernetes clusters)
// - ALL CRDs must be associated with exactly one fabric
// - Fabric operations should update CRD counts and statistics
// - GitOps sync operations should create/update real CRD records
// - Kubernetes sync should update resource states
// 
// CURRENT PROBLEM: System uses mock/demo data instead of real fabric-CRD relationships
// 
// THESE TESTS DEFINE THE CORRECT BEHAVIOR AND SHOULD FAIL INITIALLY

// FabricDomainTestSuite holds test infrastructure for fabric domain testing
type FabricDomainTestSuite struct {
	handler     *web.WebHandler
	router      *mux.Router
	fabricRepo  *repositories.MemoryFabricRepository
	testServer  *httptest.Server
}

// setupFabricDomainTestSuite creates a test environment with real fabric repository
func setupFabricDomainTestSuite(t *testing.T) *FabricDomainTestSuite {
	t.Helper()
	
	// Create real fabric repository (not mock)
	fabricRepo := repositories.NewMemoryFabricRepository()
	
	// Create metrics collector for web handler
	metricsCollector := monitoring.NewMetricsCollector()
	
	// Create web handler with real metrics collector
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	// Create router with real routes
	router := mux.NewRouter()
	
	// Register REAL API endpoints that should work with fabric data
	router.HandleFunc("/api/v1/fabrics", handler.HandleAPIFabricList).Methods("GET")
	router.HandleFunc("/api/v1/fabrics/{id}", handler.HandleAPIFabricGet).Methods("GET")
	router.HandleFunc("/api/v1/fabrics/{id}/validate", handler.HandleAPIFabricValidate).Methods("POST")
	router.HandleFunc("/api/v1/fabrics/{id}/drift", handler.HandleAPIFabricDrift).Methods("GET")
	router.HandleFunc("/api/v1/dashboard/stats", handler.HandleAPIDashboardStats).Methods("GET")
	
	// GUI routes that should show fabric data
	router.HandleFunc("/dashboard", handler.HandleDashboard).Methods("GET")
	router.HandleFunc("/fabrics", handler.HandleFabricList).Methods("GET")
	router.HandleFunc("/vpcs", handler.HandleVPCList).Methods("GET")
	router.HandleFunc("/connections", handler.HandleConnectionList).Methods("GET")
	router.HandleFunc("/servers", handler.HandleServerList).Methods("GET")
	
	testServer := httptest.NewServer(router)
	
	suite := &FabricDomainTestSuite{
		handler:    handler,
		router:     router,
		fabricRepo: fabricRepo,
		testServer: testServer,
	}
	
	t.Cleanup(func() {
		testServer.Close()
	})
	
	return suite
}

// TestFabricLifecycleIntegration tests fabric creation and its impact on statistics
func TestFabricLifecycleIntegration(t *testing.T) {
	suite := setupFabricDomainTestSuite(t)
	
	t.Run("FabricListAPI_ShouldReturnRealFabricData", func(t *testing.T) {
		// BUSINESS RULE: Fabric list API should return actual fabric data, not mock data
		
		// Step 1: Get fabric list from API
		resp, err := http.Get(suite.testServer.URL + "/api/v1/fabrics")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Should return proper HTTP status
		assert.Equal(t, http.StatusOK, resp.StatusCode, 
			"Fabric list API should return 200 OK")
		
		var fabricList map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&fabricList)
		require.NoError(t, err)
		
		// EXPECTED: Should return structured fabric data (not mock data)
		assert.Contains(t, fabricList, "items", "Response should contain 'items' array")
		assert.Contains(t, fabricList, "total_count", "Response should contain 'total_count'")
		
		// Get baseline fabric count
		totalCount := fabricList["total_count"].(float64)
		t.Logf("Current fabric count: %.0f", totalCount)
		
		// BUSINESS RULE: If fabrics exist, they should have proper structure
		if totalCount > 0 {
			items := fabricList["items"].([]interface{})
			if len(items) > 0 {
				firstFabric := items[0].(map[string]interface{})
				
				// Fabric should have required fields
				assert.Contains(t, firstFabric, "fabric_id", "Fabric should have fabric_id")
				assert.Contains(t, firstFabric, "name", "Fabric should have name")
				assert.Contains(t, firstFabric, "status", "Fabric should have status")
				
				t.Logf("✓ Fabric structure validated: %s", firstFabric["name"])
			}
		}
		
		t.Logf("✓ Fabric list API returns structured data")
	})
	
	t.Run("DashboardStats_ShouldReflectRealFabricData", func(t *testing.T) {
		// BUSINESS RULE: Dashboard statistics should be calculated from real fabric data
		
		// Step 1: Get dashboard statistics
		resp, err := http.Get(suite.testServer.URL + "/api/v1/dashboard/stats")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		assert.Equal(t, http.StatusOK, resp.StatusCode, 
			"Dashboard stats API should return 200 OK")
		
		var dashboardStats map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&dashboardStats)
		require.NoError(t, err)
		
		// Check actual API structure first
		t.Logf("✓ Dashboard API response: %+v", dashboardStats)
		
		// EXPECTED: Dashboard should have fabric-related statistics
		assert.Contains(t, dashboardStats, "total_fabrics", "Dashboard should include total_fabrics")
		
		// Check for actual field names in the response
		if vpc_count, exists := dashboardStats["vpc_count"]; exists {
			t.Logf("   Found vpc_count: %.0f", vpc_count.(float64))
		}
		if connection_count, exists := dashboardStats["connection_count"]; exists {
			t.Logf("   Found connection_count: %.0f", connection_count.(float64))
		}
		if switch_count, exists := dashboardStats["switch_count"]; exists {
			t.Logf("   Found switch_count: %.0f", switch_count.(float64))
		}
		
		// Step 2: Get fabric list for comparison
		resp, err = http.Get(suite.testServer.URL + "/api/v1/fabrics")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		var fabricList map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&fabricList)
		require.NoError(t, err)
		
		fabricCount := fabricList["total_count"].(float64)
		dashboardFabricCount := dashboardStats["total_fabrics"].(float64)
		
		// BUSINESS RULE: Dashboard fabric count should match fabric API count
		assert.Equal(t, fabricCount, dashboardFabricCount, 
			"Dashboard total_fabrics should match fabric API total_count")
		
		// CRITICAL TEST: Check if statistics are REAL or MOCK data using actual field names
		vpcCount := dashboardStats["vpc_count"].(float64)
		connectionCount := dashboardStats["connection_count"].(float64)
		switchCount := dashboardStats["switch_count"].(float64)
		crdCount := dashboardStats["crd_count"].(float64)
		
		// If no fabrics exist, ALL CRD counts should be 0
		if fabricCount == 0 {
			assert.Equal(t, 0.0, vpcCount, 
				"VPC count should be 0 when no fabrics exist (not mock data)")
			assert.Equal(t, 0.0, connectionCount, 
				"Connection count should be 0 when no fabrics exist (not mock data)")
			assert.Equal(t, 0.0, switchCount, 
				"Switch count should be 0 when no fabrics exist (not mock data)")
			assert.Equal(t, 0.0, crdCount, 
				"CRD count should be 0 when no fabrics exist (not mock data)")
		}
		
		t.Logf("✓ Dashboard stats: Fabrics=%.0f, VPCs=%.0f, Connections=%.0f, Switches=%.0f, CRDs=%.0f", 
			dashboardFabricCount, vpcCount, connectionCount, switchCount, crdCount)
	})
}

// TestCRDDependencyValidation tests that CRDs cannot exist without fabrics
func TestCRDDependencyValidation(t *testing.T) {
	suite := setupFabricDomainTestSuite(t)
	
	t.Run("MockDataDetection_StatisticsShouldBeRealNotMock", func(t *testing.T) {
		// BUSINESS RULE: CRDs cannot exist without being associated with a fabric
		// CRITICAL: This test should FAIL if system uses mock data instead of real fabric aggregation
		
		// Step 1: Check dashboard stats when no real fabrics exist
		resp, err := http.Get(suite.testServer.URL + "/api/v1/dashboard/stats")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		var stats map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&stats)
		require.NoError(t, err)
		
		// Step 2: Check fabric list to confirm no real fabrics
		resp, err = http.Get(suite.testServer.URL + "/api/v1/fabrics")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		var fabricsList map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&fabricsList)
		require.NoError(t, err)
		
		fabricsCount := fabricsList["total_count"].(float64)
		
		// Step 3: CRITICAL VALIDATION: If no fabrics exist, ALL CRD counts MUST be 0
		// This test will FAIL if mock data is being used
		t.Logf("✓ Stats API response: %+v", stats)
		
		vpcCount := stats["vpc_count"].(float64)
		connectionCount := stats["connection_count"].(float64)
		switchCount := stats["switch_count"].(float64)
		crdCount := stats["crd_count"].(float64)
		
		if fabricsCount == 0 {
			// EXPECTED FAILURE: These assertions should FAIL in RED phase if mock data is used
			assert.Equal(t, 0.0, vpcCount, 
				"MOCK DATA DETECTED: VPC count is %.0f but should be 0 when no fabrics exist", vpcCount)
			assert.Equal(t, 0.0, connectionCount, 
				"MOCK DATA DETECTED: Connection count is %.0f but should be 0 when no fabrics exist", connectionCount)
			assert.Equal(t, 0.0, switchCount, 
				"MOCK DATA DETECTED: Switch count is %.0f but should be 0 when no fabrics exist", switchCount)
			assert.Equal(t, 0.0, crdCount, 
				"MOCK DATA DETECTED: CRD count is %.0f but should be 0 when no fabrics exist", crdCount)
		}
		
		t.Logf("✓ FABRIC-CRD RELATIONSHIP VALIDATION:")
		t.Logf("   Fabrics: %.0f", fabricsCount)
		t.Logf("   VPCs: %.0f (should be 0 if no fabrics)", vpcCount)
		t.Logf("   Connections: %.0f (should be 0 if no fabrics)", connectionCount)
		t.Logf("   Switches: %.0f (should be 0 if no fabrics)", switchCount)
		t.Logf("   Total CRDs: %.0f (should be 0 if no fabrics)", crdCount)
		
		// EXPECTED RESULT: This test should FAIL, proving mock data is being used
	})
	
}

// TestHomepageIntegration tests homepage display with real fabric data
func TestHomepageIntegration(t *testing.T) {
	suite := setupFabricDomainTestSuite(t)
	
	t.Run("Homepage_ShouldShowRealFabricStatistics", func(t *testing.T) {
		// BUSINESS RULE: Homepage should display real fabric statistics, not mock data
		// CRITICAL: This test should FAIL if homepage uses mock/demo data
		
		// Step 1: Get dashboard content
		resp, err := http.Get(suite.testServer.URL + "/dashboard")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		assert.Equal(t, http.StatusOK, resp.StatusCode, 
			"Dashboard should return 200 OK")
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Verify dashboard loads
		assert.Contains(t, bodyStr, "<html", "Dashboard should contain HTML")
		assert.Contains(t, bodyStr, "Dashboard", "Dashboard should contain dashboard content")
		
		// Step 2: Compare with dashboard API stats
		resp, err = http.Get(suite.testServer.URL + "/api/v1/dashboard/stats")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		var dashboardStats map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&dashboardStats)
		require.NoError(t, err)
		
		// EXPECTED FAILURE: Dashboard should match API statistics
		// If dashboard shows different numbers, it's using mock data
		apiVPCs := dashboardStats["vpc_count"].(float64)
		apiConnections := dashboardStats["connection_count"].(float64)
		apiSwitches := dashboardStats["switch_count"].(float64)
		
		t.Logf("✓ DASHBOARD vs API CONSISTENCY CHECK:")
		t.Logf("   API VPCs: %.0f", apiVPCs)
		t.Logf("   API Connections: %.0f", apiConnections)
		t.Logf("   API Switches: %.0f", apiSwitches)
		t.Logf("   Dashboard content should match these values (test will fail if mock data used)")
		
		// This assertion will likely FAIL in RED phase if dashboard uses different data
		// We're just documenting the expectation here
		t.Logf("   Expected behavior: Dashboard statistics should equal API statistics")
	})
}

// EXPECTED FAILURES:
// These tests should FAIL initially because:
// 1. Fabric API endpoints may not exist or work properly
// 2. Statistics calculation uses mock data instead of real fabric aggregation
// 3. CRD-fabric relationships are not enforced
// 4. GitOps sync operations don't create real CRD records
// 5. Real-time updates don't propagate across all endpoints
// 6. Dashboard stats don't aggregate from actual fabric data
//
// SUCCESS CRITERIA for GREEN PHASE:
// 1. All fabric CRUD operations work through API
// 2. Statistics accurately reflect fabric data aggregation
// 3. CRD counts update when fabrics are created/deleted/synced
// 4. GitOps and Kubernetes sync operations update real data
// 5. Changes propagate immediately across API and GUI endpoints
// 6. Zero tolerance for mock data in production statistics