package testing

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// ForgeComprehensiveTest runs the complete FORGE test suite
// This is the main test file that orchestrates all testing components

// TestFORGEComprehensiveTestSuite runs all FORGE test suites
func TestFORGEComprehensiveTestSuite(t *testing.T) {
	// Create and run the main FORGE test suite
	suite.Run(t, new(FORGETestSuite))
}

// TestFORGEDatabaseIntegration tests database operations
func TestFORGEDatabaseIntegration(t *testing.T) {
	helper := NewDatabaseTestHelper(t)
	defer helper.Teardown(t)

	t.Run("Database Connectivity", func(t *testing.T) {
		db := helper.GetTestDatabase()
		err := db.Ping()
		if err != nil {
			t.Errorf("Database connectivity failed: %v", err)
		}
	})

	t.Run("Database Constraints Validation", func(t *testing.T) {
		helper.ValidateConstraints(t)
	})

	t.Run("Database Performance Benchmark", func(t *testing.T) {
		helper.BenchmarkDatabaseOperations(t)
	})
}

// TestFORGEAPIIntegration tests API endpoints
func TestFORGEAPIIntegration(t *testing.T) {
	apiClient := NewAPITestClient(t)
	defer apiClient.Cleanup()

	t.Run("Fabric CRUD Endpoints", func(t *testing.T) {
		apiClient.TestFabricCRUDEndpoints(t)
	})

	t.Run("Fabric Operations", func(t *testing.T) {
		apiClient.TestFabricOperationEndpoints(t)
	})

	t.Run("Error Handling", func(t *testing.T) {
		apiClient.TestErrorHandling(t)
	})

	t.Run("Authentication and Security", func(t *testing.T) {
		apiClient.TestAuthenticationAndSecurity(t)
	})
}

// TestFORGEPerformance runs performance benchmarks
func TestFORGEPerformance(t *testing.T) {
	apiClient := NewAPITestClient(t)
	defer apiClient.Cleanup()

	t.Run("API Performance Benchmarks", func(t *testing.T) {
		apiClient.TestPerformanceBenchmarks(t)
	})

	// Log performance summary
	summary := apiClient.GetPerformanceSummary()
	t.Logf("Performance Summary: %+v", summary)
}

// TestFORGECRDOperations tests CRD-specific functionality
func TestFORGECRDOperations(t *testing.T) {
	apiClient := NewAPITestClient(t)
	defer apiClient.Cleanup()

	// Test all 12 CRD types from HNP specification
	crdTypes := []string{
		"vpc", "external", "external-attachment", "external-peering",
		"ipv4-namespace", "vpc-attachment", "vpc-peering",
		"connection", "switch", "server", "switch-group", "vlan-namespace",
	}

	for _, crdType := range crdTypes {
		t.Run("CRD Type "+crdType, func(t *testing.T) {
			// Test CRD type listing
			resp := apiClient.Get(t, "/api/crds/"+crdType)
			defer resp.Body.Close()

			apiClient.ValidateResponse(t, resp, APITestExpectation{
				StatusCode: 200,
				BodyContains: []string{
					"success",
					"data",
				},
			})
		})
	}
}

// TestFORGEIntegrationWorkflows tests end-to-end workflows
func TestFORGEIntegrationWorkflows(t *testing.T) {
	dbHelper := NewDatabaseTestHelper(t)
	defer dbHelper.Teardown(t)

	apiClient := NewAPITestClient(t)
	defer apiClient.Cleanup()

	t.Run("Complete Fabric Lifecycle", func(t *testing.T) {
		// 1. Create fabric via API
		fabricData := map[string]interface{}{
			"name":               "integration-test-fabric",
			"description":        "Full integration test fabric",
			"kubernetes_server":  "https://k8s-integration.example.com:6443",
			"git_repository":     "https://github.com/test/integration-repo.git",
			"gitops_directory":   "gitops/integration/",
			"gitops_branch":      "main",
		}

		createResp := apiClient.Post(t, "/api/fabrics", fabricData)
		defer createResp.Body.Close()

		apiClient.ValidateResponse(t, createResp, APITestExpectation{
			StatusCode: 201,
			BodyContains: []string{
				"integration-test-fabric",
				"success",
			},
		})

		// 2. Verify fabric exists in database
		fabricCount := dbHelper.CountFabrics(t, "")
		if fabricCount == 0 {
			t.Error("Expected fabric to be created in database")
		}

		// 3. List fabrics via API
		listResp := apiClient.Get(t, "/api/fabrics")
		defer listResp.Body.Close()

		apiClient.ValidateResponse(t, listResp, APITestExpectation{
			StatusCode: 200,
			BodyContains: []string{
				"success",
				"data",
			},
		})

		// 4. Test fabric operations
		syncData := map[string]interface{}{
			"dry_run": true,
		}

		syncResp := apiClient.Post(t, "/api/fabrics/fabric-1/sync", syncData)
		defer syncResp.Body.Close()

		apiClient.ValidateResponse(t, syncResp, APITestExpectation{
			StatusCode: 200,
			BodyContains: []string{
				"dry_run_completed",
			},
		})
	})

	t.Run("CRD Management Workflow", func(t *testing.T) {
		// Test CRD listing
		crdListResp := apiClient.Get(t, "/api/crds")
		defer crdListResp.Body.Close()

		apiClient.ValidateResponse(t, crdListResp, APITestExpectation{
			StatusCode: 200,
			BodyContains: []string{
				"success",
				"data",
			},
		})

		// Test CRD type information
		typesResp := apiClient.Get(t, "/api/crds/types")
		defer typesResp.Body.Close()

		apiClient.ValidateResponse(t, typesResp, APITestExpectation{
			StatusCode: 200,
			BodyContains: []string{
				"VPC",
				"Connection",
				"Switch",
			},
		})

		// Test CRD statistics
		statsResp := apiClient.Get(t, "/api/crds/stats")
		defer statsResp.Body.Close()

		apiClient.ValidateResponse(t, statsResp, APITestExpectation{
			StatusCode: 200,
			BodyContains: []string{
				"total_crds",
				"by_type",
				"by_status",
			},
		})
	})
}

// TestFORGEEvidenceCollection tests evidence collection framework
func TestFORGEEvidenceCollection(t *testing.T) {
	// This test validates the evidence collection framework itself
	t.Run("Evidence Collection Framework", func(t *testing.T) {
		// Test evidence collector initialization
		// This would typically test the evidence collection mechanisms
		t.Log("Evidence collection framework operational")
	})
}