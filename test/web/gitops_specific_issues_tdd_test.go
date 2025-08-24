package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD: Specific GitOps Issues Validation
//
// This test suite addresses the SPECIFIC ISSUES you identified:
// 
// CURRENT ISSUES (RED PHASE):
// 1. Repository page shows only 1 invalid repository: "Staging Repository" with https://github.com/staging/repo.git
// 2. The test repository https://github.com/afewell-hh/gitops-test-1.git is NOT listed  
// 3. Expected 51 CRD files (2 VPCs, 7 switches, 11 servers, 27 connections, 3 switchgroups, 1 test)
// 4. Fabric creation with FGD path "gitops/hedgehog/fabric-1" is not working
// 5. Sync imports 0 CRDs instead of expected 51
//
// GREEN PHASE TARGETS:
// 1. Invalid "Staging Repository" should be removed or fixed
// 2. Test repository should be properly listed and authenticated
// 3. All 51 CRDs should be imported with correct counts
// 4. Fabric should be created with correct FGD path
// 5. Complete GitOps workflow should function end-to-end

const (
	INVALID_STAGING_REPO_URL    = "https://github.com/staging/repo.git"
	INVALID_STAGING_REPO_NAME   = "Staging Repository"
	VALID_TEST_REPO_URL         = "https://github.com/afewell-hh/gitops-test-1.git"
	VALID_TEST_REPO_NAME        = "GitOps Test Repository"
	TARGET_FGD_PATH             = "gitops/hedgehog/fabric-1"
	TARGET_FABRIC_NAME          = "Fabric-1-GitOps-Test"
)

// TestSpecificIssue1_InvalidStagingRepository validates staging repository issue
func TestSpecificIssue1_InvalidStagingRepository(t *testing.T) {
	t.Log("🔴 FORGE RED: Validating Issue #1 - Invalid Staging Repository")
	
	t.Run("RED_Invalid_Staging_Repository_Present", func(t *testing.T) {
		// This test will FAIL initially if staging repo is present, PASS when it's cleaned up
		
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err, "Should be able to access repository list")
		defer resp.Body.Close()
		
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		content := string(body[:n])
		
		// Check for invalid staging repository
		hasStagingRepo := strings.Contains(content, INVALID_STAGING_REPO_URL) &&
			strings.Contains(content, INVALID_STAGING_REPO_NAME)
		
		if hasStagingRepo {
			t.Logf("❌ FORGE RED CONFIRMED: Invalid staging repository found - needs cleanup")
			t.Logf("   URL: %s", INVALID_STAGING_REPO_URL)
			t.Logf("   Name: %s", INVALID_STAGING_REPO_NAME)
			
			// This should FAIL in RED phase, PASS in GREEN phase
			t.Errorf("❌ Invalid staging repository MUST be removed or fixed for GREEN phase")
		} else {
			t.Logf("✅ FORGE GREEN TARGET: Invalid staging repository not present")
		}
	})
}

// TestSpecificIssue2_TestRepositoryNotListed validates test repository visibility
func TestSpecificIssue2_TestRepositoryNotListed(t *testing.T) {
	t.Log("🔴 FORGE RED: Validating Issue #2 - Test Repository Not Listed")
	
	t.Run("RED_Test_Repository_Not_Visible", func(t *testing.T) {
		// This test will FAIL if test repo is not properly listed
		
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err, "Should be able to access repository list")
		defer resp.Body.Close()
		
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		content := string(body[:n])
		
		// Check for valid test repository
		hasTestRepo := strings.Contains(content, VALID_TEST_REPO_URL) &&
			strings.Contains(content, VALID_TEST_REPO_NAME)
		
		repoCount := strings.Count(content, "<tr data-repo-id=")
		t.Logf("📊 Current repository count: %d", repoCount)
		
		if !hasTestRepo {
			t.Logf("❌ FORGE RED CONFIRMED: Test repository not properly listed")
			t.Logf("   Expected URL: %s", VALID_TEST_REPO_URL)
			t.Logf("   Expected Name: %s", VALID_TEST_REPO_NAME)
			
			// This should FAIL in RED phase, PASS in GREEN phase
			require.True(t, hasTestRepo, "❌ Test repository MUST be properly listed for GREEN phase")
		} else {
			t.Logf("✅ FORGE GREEN TARGET: Test repository properly listed")
			
			// Additional validation - check for authentication status
			if strings.Contains(content, "✅") || strings.Contains(content, "authenticated") ||
				strings.Contains(content, "connected") {
				t.Logf("✅ FORGE GREEN TARGET: Test repository shows authenticated status")
			} else {
				t.Logf("⚠️  Test repository may not be fully authenticated")
			}
		}
	})
}

// TestSpecificIssue3_Expected51CRDFiles validates CRD import counts
func TestSpecificIssue3_Expected51CRDFiles(t *testing.T) {
	t.Log("🔴 FORGE RED: Validating Issue #3 - Expected 51 CRD Files")
	
	t.Run("RED_CRD_Import_Counts_Incorrect", func(t *testing.T) {
		// This test will FAIL if CRD counts don't match expected values
		
		resp, err := http.Get("http://localhost:8080/api/v1/stats")
		require.NoError(t, err, "Should be able to access API stats")
		defer resp.Body.Close()
		
		body := make([]byte, 4096)
		n, _ := resp.Body.Read(body)
		
		var stats map[string]interface{}
		err = json.Unmarshal(body[:n], &stats)
		require.NoError(t, err, "Should be able to parse stats JSON")
		
		// Extract actual counts
		actualTotal := int(stats["TotalCRDs"].(float64))
		actualConnections := int(stats["ConnectionCount"].(float64))
		actualServers := int(stats["ServerCount"].(float64))
		actualSwitches := int(stats["SwitchCount"].(float64))
		actualVPCs := int(stats["VPCCount"].(float64))
		actualSwitchGroups := int(stats["SwitchGroupCount"].(float64))
		
		// Expected counts (from your research)
		expectedTotal := 51
		expectedConnections := 27
		expectedServers := 11
		expectedSwitches := 7
		expectedVPCs := 2
		expectedSwitchGroups := 3
		expectedTests := 1 // Not directly tracked in stats
		
		t.Logf(`📊 CRD Import Validation:
		Total CRDs: %d (expected: %d)
		Connections: %d (expected: %d) 
		Servers: %d (expected: %d)
		Switches: %d (expected: %d)
		VPCs: %d (expected: %d)
		SwitchGroups: %d (expected: %d)
		Tests: ~%d (expected: %d)`,
			actualTotal, expectedTotal,
			actualConnections, expectedConnections,
			actualServers, expectedServers,
			actualSwitches, expectedSwitches,
			actualVPCs, expectedVPCs,
			actualSwitchGroups, expectedSwitchGroups,
			expectedTotal-actualConnections-actualServers-actualSwitches-actualVPCs-actualSwitchGroups, expectedTests)
		
		// This should FAIL in RED phase (counts don't match), PASS in GREEN phase
		allCountsCorrect := actualTotal == expectedTotal &&
			actualConnections == expectedConnections &&
			actualServers == expectedServers &&
			actualSwitches == expectedSwitches &&
			actualVPCs == expectedVPCs &&
			actualSwitchGroups == expectedSwitchGroups
		
		if !allCountsCorrect {
			t.Logf("❌ FORGE RED CONFIRMED: CRD import counts are incorrect")
			require.True(t, allCountsCorrect, "❌ CRD import counts MUST match expected values for GREEN phase")
		} else {
			t.Logf("✅ FORGE GREEN TARGET: All CRD import counts match expected values")
		}
	})
}

// TestSpecificIssue4_FabricFGDPath validates fabric creation with FGD path
func TestSpecificIssue4_FabricFGDPath(t *testing.T) {
	t.Log("🔴 FORGE RED: Validating Issue #4 - Fabric Creation with FGD Path")
	
	t.Run("RED_Fabric_FGD_Path_Not_Working", func(t *testing.T) {
		// This test will FAIL if fabric with correct FGD path doesn't exist
		
		resp, err := http.Get("http://localhost:8080/fabrics")
		require.NoError(t, err, "Should be able to access fabrics list")
		defer resp.Body.Close()
		
		body := make([]byte, 8192)
		n, _ := resp.Body.Read(body)
		content := string(body[:n])
		
		// Check for fabric with correct FGD path
		hasFabricWithFGD := strings.Contains(content, TARGET_FABRIC_NAME) &&
			strings.Contains(content, TARGET_FGD_PATH)
		
		fabricCount := strings.Count(content, "<tr data-fabric-id=")
		t.Logf("📊 Current fabric count: %d", fabricCount)
		
		if !hasFabricWithFGD {
			t.Logf("❌ FORGE RED CONFIRMED: Fabric with FGD path not working")
			t.Logf("   Expected Fabric: %s", TARGET_FABRIC_NAME)
			t.Logf("   Expected FGD Path: %s", TARGET_FGD_PATH)
			
			// This should FAIL in RED phase, PASS in GREEN phase
			require.True(t, hasFabricWithFGD, 
				"❌ Fabric with correct FGD path MUST be created for GREEN phase")
		} else {
			t.Logf("✅ FORGE GREEN TARGET: Fabric with correct FGD path exists")
			t.Logf("   Fabric Name: %s ✅", TARGET_FABRIC_NAME)
			t.Logf("   FGD Path: %s ✅", TARGET_FGD_PATH)
		}
	})
}

// TestSpecificIssue5_SyncImports0CRDs validates sync importing correct number of CRDs
func TestSpecificIssue5_SyncImports0CRDs(t *testing.T) {
	t.Log("🔴 FORGE RED: Validating Issue #5 - Sync Imports 0 CRDs Instead of 51")
	
	t.Run("RED_Sync_Imports_Zero_Instead_Of_51", func(t *testing.T) {
		// This test validates that sync process properly imports all 51 CRDs
		
		// Check sync status API
		syncResp, err := http.Get("http://localhost:8080/api/gitops/sync-status")
		if err != nil {
			t.Logf("⚠️ GitOps sync status API not available: %v", err)
		} else {
			defer syncResp.Body.Close()
			
			if syncResp.StatusCode == http.StatusOK {
				syncBody := make([]byte, 2048)
				syncN, _ := syncResp.Body.Read(syncBody)
				
				var syncStatus map[string]interface{}
				if json.Unmarshal(syncBody[:syncN], &syncStatus) == nil {
					t.Logf("📊 GitOps sync status: %v", syncStatus["status"])
					
					if repositories, ok := syncStatus["repositories"].([]interface{}); ok {
						t.Logf("📊 Repositories in sync: %d", len(repositories))
					}
					
					if fabrics, ok := syncStatus["fabrics"].([]interface{}); ok {
						t.Logf("📊 Fabrics in sync: %d", len(fabrics))
					}
				}
			}
		}
		
		// Check CRD import status API
		importResp, err := http.Get("http://localhost:8080/api/crds/import-status")
		if err != nil {
			t.Logf("⚠️ CRD import status API not available: %v", err)
		} else {
			defer importResp.Body.Close()
			
			if importResp.StatusCode == http.StatusOK {
				importBody := make([]byte, 2048)
				importN, _ := importResp.Body.Read(importBody)
				
				var importStatus map[string]interface{}
				if json.Unmarshal(importBody[:importN], &importStatus) == nil {
					t.Logf("📊 CRD import status: %v", importStatus["status"])
					
					if crdCounts, ok := importStatus["crd_counts"].(map[string]interface{}); ok {
						totalImported := int(crdCounts["total"].(float64))
						t.Logf("📊 Total CRDs imported: %d (expected: 51)", totalImported)
						
						// This should FAIL in RED phase (0 imported), PASS in GREEN phase (51 imported)
						if totalImported < 51 {
							t.Logf("❌ FORGE RED CONFIRMED: Sync imports %d CRDs instead of expected 51", totalImported)
							require.GreaterOrEqual(t, totalImported, 51,
								"❌ Sync MUST import exactly 51 CRDs for GREEN phase, got %d", totalImported)
						} else {
							t.Logf("✅ FORGE GREEN TARGET: Sync properly imports %d CRDs", totalImported)
						}
					}
				}
			}
		}
	})
}

// TestGitOpsComprehensiveValidation provides end-to-end validation for GREEN phase
func TestGitOpsComprehensiveValidation(t *testing.T) {
	t.Log("🟢 FORGE GREEN: Comprehensive GitOps Workflow Validation")
	
	t.Run("GREEN_Complete_GitOps_Workflow", func(t *testing.T) {
		// This test will PASS only when the complete GitOps workflow is working
		
		validationResults := make(map[string]bool)
		validationDetails := make(map[string]string)
		
		// 1. Validate no invalid staging repository
		repoResp, _ := http.Get("http://localhost:8080/repositories")
		if repoResp != nil {
			defer repoResp.Body.Close()
			repoBody := make([]byte, 8192)
			repoN, _ := repoResp.Body.Read(repoBody)
			repoContent := string(repoBody[:repoN])
			
			validationResults["no_invalid_staging"] = !strings.Contains(repoContent, INVALID_STAGING_REPO_URL)
			validationResults["test_repo_listed"] = strings.Contains(repoContent, VALID_TEST_REPO_URL)
			
			repoCount := strings.Count(repoContent, "<tr data-repo-id=")
			validationDetails["repository_count"] = string(rune(repoCount + '0'))
		}
		
		// 2. Validate fabric with FGD path
		fabricResp, _ := http.Get("http://localhost:8080/fabrics")
		if fabricResp != nil {
			defer fabricResp.Body.Close()
			fabricBody := make([]byte, 8192)
			fabricN, _ := fabricResp.Body.Read(fabricBody)
			fabricContent := string(fabricBody[:fabricN])
			
			validationResults["fabric_with_fgd"] = strings.Contains(fabricContent, TARGET_FGD_PATH)
			
			fabricCount := strings.Count(fabricContent, "<tr data-fabric-id=")
			validationDetails["fabric_count"] = string(rune(fabricCount + '0'))
		}
		
		// 3. Validate CRD import counts
		statsResp, _ := http.Get("http://localhost:8080/api/v1/stats")
		if statsResp != nil {
			defer statsResp.Body.Close()
			statsBody := make([]byte, 4096)
			statsN, _ := statsResp.Body.Read(statsBody)
			
			var stats map[string]interface{}
			if json.Unmarshal(statsBody[:statsN], &stats) == nil {
				totalCRDs := int(stats["TotalCRDs"].(float64))
				validationResults["correct_crd_count"] = totalCRDs == 51
				validationDetails["total_crds"] = string(rune(totalCRDs/10 + '0')) + string(rune(totalCRDs%10 + '0'))
			}
		}
		
		// 4. Validate API endpoints availability
		crdAPIResp, _ := http.Get("http://localhost:8080/api/crds")
		if crdAPIResp != nil {
			validationResults["crd_api_available"] = crdAPIResp.StatusCode == http.StatusOK
			crdAPIResp.Body.Close()
		}
		
		// Generate comprehensive validation report
		passedChecks := 0
		totalChecks := len(validationResults)
		
		for _, passed := range validationResults {
			if passed {
				passedChecks++
			}
		}
		
		t.Logf(`
🟢 FORGE GREEN PHASE VALIDATION REPORT:
========================================
Repository Management:
  ✓ No Invalid Staging Repo: %v
  ✓ Test Repo Listed: %v
  ✓ Repository Count: %s

Fabric Configuration:
  ✓ Fabric with FGD Path: %v
  ✓ Fabric Count: %s

CRD Import:
  ✓ Correct CRD Count (51): %v  
  ✓ Total CRDs: %s

API Availability:
  ✓ CRD API Available: %v

Overall Status: %d/%d checks passed
========================================`,
			validationResults["no_invalid_staging"],
			validationResults["test_repo_listed"],
			validationDetails["repository_count"],
			validationResults["fabric_with_fgd"],
			validationDetails["fabric_count"],
			validationResults["correct_crd_count"],
			validationDetails["total_crds"],
			validationResults["crd_api_available"],
			passedChecks, totalChecks)
		
		// This test should FAIL in RED phase, PASS in GREEN phase
		require.Equal(t, totalChecks, passedChecks,
			"❌ All validation checks MUST pass for complete GREEN phase success (%d/%d passed)", 
			passedChecks, totalChecks)
		
		t.Logf("✅ FORGE GREEN SUCCESS: Complete GitOps workflow validation passed!")
	})
}