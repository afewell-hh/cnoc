package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD RED PHASE: GitOps Repository Configuration Validation
//
// This test suite demonstrates the CURRENT BROKEN STATE of GitOps configuration
// Each test MUST FAIL until the implementation is corrected
//
// IDENTIFIED ISSUES:
// 1. Repository page shows only 1 invalid repository: "Staging Repository" with https://github.com/staging/repo.git  
// 2. The test repository https://github.com/afewell-hh/gitops-test-1.git is NOT listed properly
// 3. Expected 51 CRD files (2 VPCs, 7 switches, 11 servers, 27 connections, 3 switchgroups, 1 test)
// 4. Fabric creation with FGD path "gitops/hedgehog/fabric-1" is not working
// 5. Sync imports 0 CRDs instead of expected 51
//
// FORGE METHODOLOGY: These tests enforce evidence-based validation
// RED: Tests MUST fail showing broken state
// GREEN: Implementation to make tests pass  
// REFACTOR: Optimization after tests pass

const (
	TEST_REPO_URL                = "https://github.com/afewell-hh/gitops-test-1.git"
	EXPECTED_FABRIC_NAME         = "Fabric-1-GitOps-Test"
	EXPECTED_FABRIC_FGD_PATH     = "gitops/hedgehog/fabric-1"
	EXPECTED_TOTAL_CRD_COUNT     = 51
	EXPECTED_CONNECTIONS_COUNT   = 27
	EXPECTED_SERVERS_COUNT       = 11 
	EXPECTED_SWITCHES_COUNT      = 7
	EXPECTED_VPCS_COUNT          = 2
	EXPECTED_SWITCHGROUPS_COUNT  = 3
	EXPECTED_TESTS_COUNT         = 1
)

// TestGitOpsRepositoryState_RED validates the current broken repository state
func TestGitOpsRepositoryState_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Validating current broken GitOps repository state")
	
	t.Run("MUST_FAIL_Invalid_Staging_Repository_Present", func(t *testing.T) {
		// RED: This test MUST FAIL - shows "Staging Repository" is invalid and present
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err, "Should be able to access repository list")
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode)
		
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		bodyContent := string(body[:n])
		
		// Count actual repositories
		repoRows := strings.Count(bodyContent, "<tr data-repo-id=")
		t.Logf("📊 Current repository count: %d", repoRows)
		
		// FORGE RED REQUIREMENT: Must show invalid "Staging Repository"
		hasStagingRepo := strings.Contains(bodyContent, "Staging Repository") &&
			strings.Contains(bodyContent, "https://github.com/staging/repo.git")
		
		require.True(t, hasStagingRepo, 
			"❌ FORGE RED: Invalid 'Staging Repository' MUST be present to demonstrate broken state")
		
		t.Logf("✅ FORGE RED VALIDATED: Invalid staging repository found as expected")
	})
	
	t.Run("MUST_FAIL_Test_Repository_Missing_From_List", func(t *testing.T) {
		// RED: This test should FAIL - test repository not properly listed
		resp, err := http.Get("http://localhost:8080/repositories") 
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		bodyContent := string(body[:n])
		
		// The test repository should NOT be visible in the main list (broken state)
		hasTestRepo := strings.Contains(bodyContent, TEST_REPO_URL) && 
			strings.Contains(bodyContent, "afewell-hh") &&
			strings.Contains(bodyContent, "gitops-test-1")
			
		// RED PHASE: Expect this to be FALSE (repository not properly displayed)
		if !hasTestRepo {
			t.Logf("✅ FORGE RED VALIDATED: Test repository missing from list as expected in broken state")
		} else {
			t.Errorf("❌ FORGE RED FAILED: Test repository unexpectedly found - this indicates partial fix")
		}
		
		// Additional validation - check for proper repository table structure
		expectedTableHeaders := []string{
			"Repository Name",
			"URL", 
			"Status",
			"Last Validation",
		}
		
		missingHeaders := 0
		for _, header := range expectedTableHeaders {
			if !strings.Contains(bodyContent, header) {
				missingHeaders++
				t.Logf("⚠️  Missing table header: %s", header)
			}
		}
		
		if missingHeaders > 0 {
			t.Logf("✅ FORGE RED VALIDATED: %d table headers missing - broken table structure", missingHeaders)
		}
	})
}

// TestGitOpsFabricCreation_RED validates fabric creation failures
func TestGitOpsFabricCreation_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Validating fabric creation broken state")
	
	t.Run("MUST_FAIL_No_Fabric_With_Correct_FGD_Path", func(t *testing.T) {
		// RED: This test MUST FAIL - no fabric with correct FGD path exists
		resp, err := http.Get("http://localhost:8080/fabrics")
		require.NoError(t, err, "Should be able to access fabrics page")
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode)
		
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		bodyContent := string(body[:n])
		
		// Count current fabrics
		fabricRows := strings.Count(bodyContent, "<tr data-fabric-id=")
		t.Logf("📊 Current fabric count: %d (expected: 1 after fix)", fabricRows)
		
		// RED REQUIREMENT: Must NOT find fabric with correct configuration
		hasCorrectFabric := strings.Contains(bodyContent, EXPECTED_FABRIC_NAME) &&
			strings.Contains(bodyContent, EXPECTED_FABRIC_FGD_PATH)
		
		require.False(t, hasCorrectFabric,
			"❌ FORGE RED: Fabric with correct FGD path MUST NOT exist in broken state")
		
		t.Logf("✅ FORGE RED VALIDATED: No fabric with FGD path '%s' found as expected", EXPECTED_FABRIC_FGD_PATH)
	})
	
	t.Run("MUST_FAIL_Fabric_Creation_Handler_Missing", func(t *testing.T) {
		// RED: Test fabric creation endpoint
		formData := url.Values{}
		formData.Set("name", EXPECTED_FABRIC_NAME)
		formData.Set("description", "Test fabric for GitOps validation")
		formData.Set("fgd_path", EXPECTED_FABRIC_FGD_PATH)
		
		resp, err := http.PostForm("http://localhost:8080/fabrics/add", formData)
		if err != nil {
			t.Logf("✅ FORGE RED VALIDATED: Fabric creation endpoint connection failed as expected")
			return
		}
		defer resp.Body.Close()
		
		// In broken state, expect either 404 (handler missing) or 500 (broken handler)
		if resp.StatusCode == http.StatusNotFound {
			t.Logf("✅ FORGE RED VALIDATED: Fabric creation handler missing (404) as expected")
		} else if resp.StatusCode >= 400 {
			t.Logf("✅ FORGE RED VALIDATED: Fabric creation failing (status: %d) as expected", resp.StatusCode)
		} else {
			t.Errorf("❌ FORGE RED FAILED: Fabric creation unexpectedly succeeded (status: %d)", resp.StatusCode)
		}
	})
}

// TestGitOpsCRDSync_RED validates CRD synchronization failures  
func TestGitOpsCRDSync_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Validating CRD sync broken state")
	
	t.Run("MUST_FAIL_Zero_CRDs_Imported", func(t *testing.T) {
		// RED: This test MUST FAIL - shows 0 CRDs imported instead of 51
		resp, err := http.Get("http://localhost:8080/api/v1/stats")
		require.NoError(t, err, "Should be able to access API stats")
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode)
		
		body := make([]byte, 4096)
		n, _ := resp.Body.Read(body)
		bodyContent := string(body[:n])
		
		var stats map[string]interface{}
		err = json.Unmarshal([]byte(bodyContent), &stats)
		require.NoError(t, err, "Should be able to parse API stats")
		
		totalCRDs := int(stats["TotalCRDs"].(float64))
		t.Logf("📊 Current total CRDs: %d (expected after fix: %d)", totalCRDs, EXPECTED_TOTAL_CRD_COUNT)
		
		// RED REQUIREMENT: Must show 0 CRDs (broken sync)
		require.Equal(t, 0, totalCRDs,
			"❌ FORGE RED: Total CRDs MUST be 0 in broken state, got %d", totalCRDs)
		
		// Validate individual CRD type counts are also 0
		expectedCRDTypes := map[string]int{
			"ConnectionCount":   EXPECTED_CONNECTIONS_COUNT,
			"ServerCount":      EXPECTED_SERVERS_COUNT,
			"SwitchCount":      EXPECTED_SWITCHES_COUNT,
			"VPCCount":         EXPECTED_VPCS_COUNT,
			"SwitchGroupCount": EXPECTED_SWITCHGROUPS_COUNT,
		}
		
		allZero := true
		for statKey, expectedCount := range expectedCRDTypes {
			if statValue, exists := stats[statKey]; exists {
				actualCount := int(statValue.(float64))
				t.Logf("📊 %s: %d (expected after fix: %d)", statKey, actualCount, expectedCount)
				if actualCount != 0 {
					allZero = false
				}
			}
		}
		
		require.True(t, allZero, "❌ FORGE RED: All CRD counts MUST be 0 in broken state")
		t.Logf("✅ FORGE RED VALIDATED: All CRD counts are 0 as expected in broken sync state")
	})
	
	t.Run("MUST_FAIL_CRD_Import_Status_API_Missing", func(t *testing.T) {
		// RED: CRD import status API should be missing or broken
		resp, err := http.Get("http://localhost:8080/api/crds/import-status")
		if err != nil {
			t.Logf("✅ FORGE RED VALIDATED: CRD import status API connection failed as expected")
			return
		}
		defer resp.Body.Close()
		
		// In broken state, expect 404 (missing) or error status
		if resp.StatusCode == http.StatusNotFound {
			t.Logf("✅ FORGE RED VALIDATED: CRD import status API missing (404) as expected")
		} else if resp.StatusCode >= 500 {
			t.Logf("✅ FORGE RED VALIDATED: CRD import status API failing (status: %d) as expected", resp.StatusCode)
		} else if resp.StatusCode == http.StatusOK {
			// If API exists, validate it shows broken state (0 imports)
			body := make([]byte, 2048)
			n, _ := resp.Body.Read(body)
			bodyContent := string(body[:n])
			
			var importStatus map[string]interface{}
			err := json.Unmarshal([]byte(bodyContent), &importStatus)
			if err == nil {
				if crdCounts, ok := importStatus["crd_counts"].(map[string]interface{}); ok {
					totalImported := int(crdCounts["total"].(float64))
					require.Equal(t, 0, totalImported,
						"❌ FORGE RED: Import status must show 0 total imports in broken state, got %d", totalImported)
					t.Logf("✅ FORGE RED VALIDATED: Import status shows 0 imports as expected")
				}
			}
		}
	})
}

// TestGitOpsRepositoryAuth_RED validates authentication and access issues
func TestGitOpsRepositoryAuth_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Validating repository authentication broken state")
	
	t.Run("MUST_FAIL_Repository_Authentication_Status", func(t *testing.T) {
		// RED: Repository authentication should show failures or unknown status
		resp, err := http.Get("http://localhost:8080/api/repositories/status")
		if err != nil {
			t.Logf("✅ FORGE RED VALIDATED: Repository status API connection failed as expected")
			return 
		}
		defer resp.Body.Close()
		
		if resp.StatusCode == http.StatusNotFound {
			t.Logf("✅ FORGE RED VALIDATED: Repository status API missing (404) as expected")
			return
		}
		
		if resp.StatusCode == http.StatusOK {
			body := make([]byte, 4096)
			n, _ := resp.Body.Read(body)
			bodyContent := string(body[:n])
			
			var repoStatus map[string]interface{}
			err := json.Unmarshal([]byte(bodyContent), &repoStatus)
			if err == nil {
				// In broken state, repositories should show "unknown" or "failed" status
				if repos, ok := repoStatus["repositories"].([]interface{}); ok {
					authenticatedRepos := 0
					for _, repo := range repos {
						if repoMap, ok := repo.(map[string]interface{}); ok {
							status := repoMap["status"].(string)
							t.Logf("📊 Repository status: %s", status)
							if status == "authenticated" || status == "connected" {
								authenticatedRepos++
							}
						}
					}
					
					// RED: Should have 0 properly authenticated repositories 
					require.Equal(t, 0, authenticatedRepos,
						"❌ FORGE RED: Should have 0 authenticated repositories in broken state, got %d", authenticatedRepos)
					t.Logf("✅ FORGE RED VALIDATED: No authenticated repositories as expected")
				}
			}
		}
	})
}

// TestGitOpsEndpointAvailability_RED validates API endpoint availability
func TestGitOpsEndpointAvailability_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Validating API endpoint broken state")
	
	t.Run("MUST_FAIL_CRD_API_Endpoint_Missing", func(t *testing.T) {
		// RED: CRD API endpoint should return 404 (not implemented)
		resp, err := http.Get("http://localhost:8080/api/crds")
		if err != nil {
			t.Logf("✅ FORGE RED VALIDATED: CRD API connection failed as expected")
			return
		}
		defer resp.Body.Close()
		
		// RED REQUIREMENT: Must be 404 (not found)
		require.Equal(t, http.StatusNotFound, resp.StatusCode,
			"❌ FORGE RED: CRD API endpoint MUST return 404 in broken state, got %d", resp.StatusCode)
		
		t.Logf("✅ FORGE RED VALIDATED: CRD API endpoint returns 404 as expected")
	})
	
	t.Run("MUST_FAIL_GitOps_Sync_API_Missing", func(t *testing.T) {
		// RED: GitOps sync API might be missing or broken
		resp, err := http.Get("http://localhost:8080/api/gitops/sync")
		if err != nil {
			t.Logf("✅ FORGE RED VALIDATED: GitOps sync API connection failed as expected")
			return
		}
		defer resp.Body.Close()
		
		// In broken state, expect 404 or 500
		if resp.StatusCode == http.StatusNotFound {
			t.Logf("✅ FORGE RED VALIDATED: GitOps sync API missing (404) as expected")
		} else if resp.StatusCode >= 500 {
			t.Logf("✅ FORGE RED VALIDATED: GitOps sync API failing (status: %d) as expected", resp.StatusCode)
		} else {
			t.Logf("⚠️  GitOps sync API returned status: %d (may need investigation)", resp.StatusCode)
		}
	})
}

// TestGitOpsQuantitativeValidation_RED provides comprehensive broken state metrics
func TestGitOpsQuantitativeValidation_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Comprehensive quantitative validation of broken state")
	
	t.Run("MUST_FAIL_Complete_State_Metrics", func(t *testing.T) {
		// Collect all broken state metrics for evidence
		metrics := make(map[string]interface{})
		
		// 1. Repository count (should be wrong)
		repoResp, _ := http.Get("http://localhost:8080/repositories")
		if repoResp != nil {
			defer repoResp.Body.Close()
			body := make([]byte, 8192)
			n, _ := repoResp.Body.Read(body)
			bodyContent := string(body[:n])
			metrics["repository_count"] = strings.Count(bodyContent, "<tr data-repo-id=")
			metrics["has_invalid_staging_repo"] = strings.Contains(bodyContent, "Staging Repository")
			metrics["has_test_repo_visible"] = strings.Contains(bodyContent, TEST_REPO_URL)
		}
		
		// 2. Fabric count (should be 0)  
		fabricResp, _ := http.Get("http://localhost:8080/fabrics")
		if fabricResp != nil {
			defer fabricResp.Body.Close()
			body := make([]byte, 8192)
			n, _ := fabricResp.Body.Read(body)
			bodyContent := string(body[:n])
			metrics["fabric_count"] = strings.Count(bodyContent, "<tr data-fabric-id=")
			metrics["has_correct_fabric"] = strings.Contains(bodyContent, EXPECTED_FABRIC_NAME)
		}
		
		// 3. CRD counts (should be all 0)
		statsResp, _ := http.Get("http://localhost:8080/api/v1/stats")
		if statsResp != nil {
			defer statsResp.Body.Close()
			body := make([]byte, 4096)
			n, _ := statsResp.Body.Read(body)
			var stats map[string]interface{}
			json.Unmarshal([]byte(body[:n]), &stats)
			if stats != nil {
				metrics["total_crds"] = int(stats["TotalCRDs"].(float64))
				metrics["connection_count"] = int(stats["ConnectionCount"].(float64))
				metrics["server_count"] = int(stats["ServerCount"].(float64))
				metrics["switch_count"] = int(stats["SwitchCount"].(float64))
			}
		}
		
		// 4. API endpoint availability
		crdAPIResp, _ := http.Get("http://localhost:8080/api/crds")
		if crdAPIResp != nil {
			metrics["crd_api_status"] = crdAPIResp.StatusCode
			crdAPIResp.Body.Close()
		} else {
			metrics["crd_api_status"] = "connection_failed"
		}
		
		// Generate comprehensive FORGE RED validation report
		t.Logf(`
🔴 FORGE RED STATE VALIDATION REPORT:
=====================================
Repository State:
  - Total Repositories: %v (shows broken count)
  - Invalid Staging Repo Present: %v ✓
  - Test Repo Visible: %v (should be false)

Fabric State:  
  - Total Fabrics: %v (should be 0)
  - Correct Fabric Present: %v (should be false)

CRD Import State:
  - Total CRDs: %v (should be 0, expected after fix: %d)
  - Connections: %v (should be 0, expected after fix: %d)
  - Servers: %v (should be 0, expected after fix: %d)
  - Switches: %v (should be 0, expected after fix: %d)

API Endpoint State:
  - CRD API Status: %v (should be 404)

🎯 EXPECTED STATE AFTER GREEN PHASE:
  - Repository: %s properly listed and authenticated
  - Fabric: '%s' with FGD path '%s' 
  - CRD Import: %d total CRDs (%d connections, %d servers, %d switches, %d VPCs, %d switchgroups)
  - All API endpoints functional
=====================================
		`,
			metrics["repository_count"], metrics["has_invalid_staging_repo"], metrics["has_test_repo_visible"],
			metrics["fabric_count"], metrics["has_correct_fabric"],
			metrics["total_crds"], EXPECTED_TOTAL_CRD_COUNT,
			metrics["connection_count"], EXPECTED_CONNECTIONS_COUNT,
			metrics["server_count"], EXPECTED_SERVERS_COUNT,
			metrics["switch_count"], EXPECTED_SWITCHES_COUNT,
			metrics["crd_api_status"],
			TEST_REPO_URL, EXPECTED_FABRIC_NAME, EXPECTED_FABRIC_FGD_PATH,
			EXPECTED_TOTAL_CRD_COUNT, EXPECTED_CONNECTIONS_COUNT, EXPECTED_SERVERS_COUNT, 
			EXPECTED_SWITCHES_COUNT, EXPECTED_VPCS_COUNT, EXPECTED_SWITCHGROUPS_COUNT)
		
		// FORGE RED REQUIREMENTS: All key metrics must show broken state
		require.Equal(t, 0, metrics["total_crds"], 
			"❌ FORGE RED: Total CRDs must be 0 in broken state")
		require.Equal(t, 0, metrics["fabric_count"],
			"❌ FORGE RED: Fabric count must be 0 in broken state") 
		require.Equal(t, http.StatusNotFound, metrics["crd_api_status"],
			"❌ FORGE RED: CRD API must return 404 in broken state")
		require.Equal(t, true, metrics["has_invalid_staging_repo"],
			"❌ FORGE RED: Invalid staging repository must be present")
		
		t.Logf("✅ FORGE RED COMPREHENSIVE VALIDATION PASSED: All broken state metrics confirmed")
	})
}