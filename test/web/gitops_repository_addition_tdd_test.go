package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// FORGE TDD RED PHASE: GitOps Repository Addition Validation
//
// This test suite validates the SPECIFIC ISSUES identified:
// 1. Repository addition process fails or doesn't persist
// 2. Added repositories don't appear properly in the list
// 3. Repository authentication fails  
// 4. Fabric creation with FGD path fails
// 5. CRD sync doesn't import the expected 51 CRDs
//
// FORGE METHODOLOGY: Test-First Development
// RED: Tests MUST fail showing the current broken workflow
// GREEN: Implementation to make tests pass
// REFACTOR: Optimization after tests pass

const (
	GITOPS_TEST_REPOSITORY_URL       = "https://github.com/afewell-hh/gitops-test-1.git"
	GITOPS_TEST_REPOSITORY_NAME      = "GitOps Test Repository"
	GITOPS_TEST_FGD_PATH            = "gitops/hedgehog/fabric-1"
	GITOPS_TEST_FABRIC_NAME         = "Fabric-1-GitOps-Test"
	EXPECTED_CRD_TOTAL              = 51
	EXPECTED_CRD_CONNECTIONS        = 27
	EXPECTED_CRD_SERVERS            = 11
	EXPECTED_CRD_SWITCHES           = 7
	EXPECTED_CRD_VPCS               = 2
	EXPECTED_CRD_SWITCHGROUPS       = 3
	EXPECTED_CRD_TESTS              = 1
)

// TestGitOpsRepositoryAddition_RED validates the repository addition workflow failures
func TestGitOpsRepositoryAddition_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Validating GitOps repository addition broken workflow")
	
	// Load GitHub token for authentication
	err := loadEnvironmentVariables()
	if err != nil {
		t.Skip("⚠️ Cannot load environment variables - skipping repository addition tests")
	}
	
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		t.Skip("⚠️ GITHUB_TOKEN not set - skipping repository addition tests")
	}
	
	t.Run("MUST_FAIL_Repository_Addition_Does_Not_Persist", func(t *testing.T) {
		// RED: Repository addition should fail to persist or appear in list
		
		// Step 1: Record initial state
		initialResp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err, "Should be able to access repository list")
		defer initialResp.Body.Close()
		
		initialBody := make([]byte, 8192)
		initialN, _ := initialResp.Body.Read(initialBody)
		initialContent := string(initialBody[:initialN])
		initialRepoCount := strings.Count(initialContent, "<tr data-repo-id=")
		
		t.Logf("📊 Initial repository count: %d", initialRepoCount)
		
		// Step 2: Attempt repository addition
		formData := url.Values{}
		formData.Set("name", GITOPS_TEST_REPOSITORY_NAME)
		formData.Set("url", GITOPS_TEST_REPOSITORY_URL)
		formData.Set("auth_type", "personal_access_auth")
		formData.Set("credentials", githubToken)
		formData.Set("default_branch", "main")
		formData.Set("description", "Test repository for GitOps validation")
		
		addResp, err := http.PostForm("http://localhost:8080/repositories/add", formData)
		require.NoError(t, err, "Should be able to POST repository addition")
		defer addResp.Body.Close()
		
		// Addition might succeed (status 200/302/303) but not persist
		t.Logf("📊 Repository addition response status: %d", addResp.StatusCode)
		
		// Step 3: Check if repository appears in list after a reasonable wait
		time.Sleep(3 * time.Second) // Allow time for processing
		
		postAddResp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err, "Should be able to access repository list after addition")
		defer postAddResp.Body.Close()
		
		postAddBody := make([]byte, 8192)
		postAddN, _ := postAddResp.Body.Read(postAddBody)
		postAddContent := string(postAddBody[:postAddN])
		postAddRepoCount := strings.Count(postAddContent, "<tr data-repo-id=")
		
		t.Logf("📊 Post-addition repository count: %d", postAddRepoCount)
		
		// RED EXPECTATION: Repository should NOT be properly visible or count should not increase
		hasTestRepo := strings.Contains(postAddContent, GITOPS_TEST_REPOSITORY_URL) &&
			strings.Contains(postAddContent, GITOPS_TEST_REPOSITORY_NAME)
		
		if !hasTestRepo {
			t.Logf("✅ FORGE RED VALIDATED: Repository addition failed to make repository visible as expected")
		} else if postAddRepoCount <= initialRepoCount {
			t.Logf("✅ FORGE RED VALIDATED: Repository count did not increase properly (was %d, now %d)",
				initialRepoCount, postAddRepoCount)
		} else {
			t.Errorf("❌ FORGE RED FAILED: Repository addition unexpectedly succeeded - this indicates partial fix")
		}
		
		// Also validate that if the repository appears, it shows proper error states
		if hasTestRepo {
			// Check for authentication/validation status indicators
			if strings.Contains(postAddContent, "❌") || strings.Contains(postAddContent, "Failed") ||
				strings.Contains(postAddContent, "Error") || strings.Contains(postAddContent, "Invalid") {
				t.Logf("✅ FORGE RED VALIDATED: Repository shows error state as expected")
			}
		}
	})
}

// TestGitOpsFabricCreationAfterRepoAdd_RED validates fabric creation after repository addition
func TestGitOpsFabricCreationAfterRepoAdd_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Validating fabric creation after repository addition")
	
	t.Run("MUST_FAIL_Fabric_Creation_With_FGD_Path", func(t *testing.T) {
		// RED: Fabric creation with FGD path should fail or not work properly
		
		// Step 1: Attempt fabric creation
		formData := url.Values{}
		formData.Set("name", GITOPS_TEST_FABRIC_NAME)
		formData.Set("description", "Test fabric for GitOps repository validation")
		formData.Set("fgd_path", GITOPS_TEST_FGD_PATH)
		formData.Set("branch", "main")
		
		createResp, err := http.PostForm("http://localhost:8080/fabrics/add", formData)
		if err != nil {
			t.Logf("✅ FORGE RED VALIDATED: Fabric creation failed with connection error as expected")
			return
		}
		defer createResp.Body.Close()
		
		t.Logf("📊 Fabric creation response status: %d", createResp.StatusCode)
		
		// Step 2: Check if fabric appears in fabric list
		time.Sleep(2 * time.Second) // Allow processing time
		
		fabricsResp, err := http.Get("http://localhost:8080/fabrics")
		require.NoError(t, err, "Should be able to access fabrics list")
		defer fabricsResp.Body.Close()
		
		fabricsBody := make([]byte, 8192)
		fabricsN, _ := fabricsResp.Body.Read(fabricsBody)
		fabricsContent := string(fabricsBody[:fabricsN])
		
		fabricCount := strings.Count(fabricsContent, "<tr data-fabric-id=")
		t.Logf("📊 Current fabric count: %d", fabricCount)
		
		// RED EXPECTATION: Fabric should NOT be properly created or configured
		hasCorrectFabric := strings.Contains(fabricsContent, GITOPS_TEST_FABRIC_NAME) &&
			strings.Contains(fabricsContent, GITOPS_TEST_FGD_PATH)
		
		require.False(t, hasCorrectFabric,
			"❌ FORGE RED: Fabric with correct configuration MUST NOT exist in broken state")
		
		t.Logf("✅ FORGE RED VALIDATED: Fabric not properly created with FGD path as expected")
	})
}

// TestGitOpsCRDSyncAfterSetup_RED validates CRD synchronization after setup
func TestGitOpsCRDSyncAfterSetup_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Validating CRD sync after repository and fabric setup")
	
	t.Run("MUST_FAIL_CRD_Import_Shows_Zero_Records", func(t *testing.T) {
		// RED: CRD sync should show 0 imported records instead of expected 51
		
		// Allow time for any background sync processes
		time.Sleep(5 * time.Second)
		
		// Check API stats for CRD counts
		statsResp, err := http.Get("http://localhost:8080/api/v1/stats")
		require.NoError(t, err, "Should be able to access API stats")
		defer statsResp.Body.Close()
		
		statsBody := make([]byte, 4096)
		statsN, _ := statsResp.Body.Read(statsBody)
		
		var stats map[string]interface{}
		err = json.Unmarshal(statsBody[:statsN], &stats)
		require.NoError(t, err, "Should be able to parse stats JSON")
		
		// Extract CRD counts
		totalCRDs := int(stats["TotalCRDs"].(float64))
		connectionCount := int(stats["ConnectionCount"].(float64))
		serverCount := int(stats["ServerCount"].(float64))
		switchCount := int(stats["SwitchCount"].(float64))
		vpcCount := int(stats["VPCCount"].(float64))
		
		t.Logf(`📊 Current CRD Import State:
		Total CRDs: %d (expected: %d)
		Connections: %d (expected: %d) 
		Servers: %d (expected: %d)
		Switches: %d (expected: %d)
		VPCs: %d (expected: %d)`,
			totalCRDs, EXPECTED_CRD_TOTAL,
			connectionCount, EXPECTED_CRD_CONNECTIONS,
			serverCount, EXPECTED_CRD_SERVERS, 
			switchCount, EXPECTED_CRD_SWITCHES,
			vpcCount, EXPECTED_CRD_VPCS)
		
		// RED REQUIREMENTS: All counts should be 0 (broken sync)
		require.Equal(t, 0, totalCRDs, "❌ FORGE RED: Total CRDs must be 0 in broken state")
		require.Equal(t, 0, connectionCount, "❌ FORGE RED: Connection count must be 0 in broken state")
		require.Equal(t, 0, serverCount, "❌ FORGE RED: Server count must be 0 in broken state")
		require.Equal(t, 0, switchCount, "❌ FORGE RED: Switch count must be 0 in broken state")
		require.Equal(t, 0, vpcCount, "❌ FORGE RED: VPC count must be 0 in broken state")
		
		t.Logf("✅ FORGE RED VALIDATED: All CRD counts are 0 - sync is broken as expected")
	})
	
	t.Run("MUST_FAIL_CRD_Pages_Show_Empty_State", func(t *testing.T) {
		// RED: Individual CRD pages should show empty state instead of imported data
		
		crdPages := []struct {
			endpoint string
			name     string
			expected int
		}{
			{"/crds/connections", "Connections", EXPECTED_CRD_CONNECTIONS},
			{"/crds/servers", "Servers", EXPECTED_CRD_SERVERS},
			{"/crds/switches", "Switches", EXPECTED_CRD_SWITCHES},
			{"/crds/vpcs", "VPCs", EXPECTED_CRD_VPCS},
		}
		
		allEmpty := true
		for _, page := range crdPages {
			resp, err := http.Get("http://localhost:8080" + page.endpoint)
			if err != nil {
				t.Logf("⚠️ Could not access %s page: %v", page.name, err)
				continue
			}
			defer resp.Body.Close()
			
			if resp.StatusCode != http.StatusOK {
				t.Logf("⚠️ %s page returned status %d", page.name, resp.StatusCode)
				continue
			}
			
			body := make([]byte, 8192)
			n, _ := resp.Body.Read(body)
			content := string(body[:n])
			
			// Check for empty state indicators
			isEmpty := strings.Contains(content, "No records") ||
				strings.Contains(content, "No data") ||
				strings.Contains(content, "empty") ||
				!strings.Contains(content, "<tbody>") ||
				strings.Count(content, "<tr") <= 1 // Only header row
			
			if isEmpty {
				t.Logf("✅ %s page shows empty state as expected (should have %d records after fix)", 
					page.name, page.expected)
			} else {
				t.Logf("❌ %s page unexpectedly shows data - this indicates partial sync", page.name)
				allEmpty = false
			}
		}
		
		require.True(t, allEmpty, "❌ FORGE RED: All CRD pages must show empty state in broken sync")
		t.Logf("✅ FORGE RED VALIDATED: All CRD pages show empty state as expected")
	})
}

// TestGitOpsWorkflowIntegration_RED validates the complete workflow failure
func TestGitOpsWorkflowIntegration_RED(t *testing.T) {
	t.Log("🔴 FORGE RED PHASE: Validating complete GitOps workflow failure")
	
	t.Run("MUST_FAIL_End_To_End_Workflow", func(t *testing.T) {
		// RED: Complete workflow should fail at multiple points
		
		workflowState := map[string]bool{
			"repository_added":      false,
			"repository_visible":    false,
			"fabric_created":        false,
			"fabric_configured":     false,
			"crds_imported":         false,
			"sync_completed":        false,
		}
		
		// Check repository state
		repoResp, _ := http.Get("http://localhost:8080/repositories")
		if repoResp != nil {
			defer repoResp.Body.Close()
			body := make([]byte, 8192)
			n, _ := repoResp.Body.Read(body)
			content := string(body[:n])
			
			workflowState["repository_visible"] = strings.Contains(content, GITOPS_TEST_REPOSITORY_URL)
			workflowState["repository_added"] = strings.Count(content, "<tr data-repo-id=") > 0
		}
		
		// Check fabric state  
		fabricResp, _ := http.Get("http://localhost:8080/fabrics")
		if fabricResp != nil {
			defer fabricResp.Body.Close()
			body := make([]byte, 8192)
			n, _ := fabricResp.Body.Read(body)
			content := string(body[:n])
			
			workflowState["fabric_created"] = strings.Count(content, "<tr data-fabric-id=") > 0
			workflowState["fabric_configured"] = strings.Contains(content, GITOPS_TEST_FGD_PATH)
		}
		
		// Check CRD import state
		statsResp, _ := http.Get("http://localhost:8080/api/v1/stats")
		if statsResp != nil {
			defer statsResp.Body.Close()
			body := make([]byte, 4096)
			n, _ := statsResp.Body.Read(body)
			
			var stats map[string]interface{}
			if json.Unmarshal(body[:n], &stats) == nil {
				totalCRDs := int(stats["TotalCRDs"].(float64))
				workflowState["crds_imported"] = totalCRDs > 0
				workflowState["sync_completed"] = totalCRDs >= EXPECTED_CRD_TOTAL
			}
		}
		
		// Generate workflow failure report
		t.Logf(`
🔴 FORGE RED WORKFLOW VALIDATION REPORT:
=========================================
Repository Workflow:
  ✓ Repository Added: %v
  ✓ Repository Visible: %v

Fabric Workflow:
  ✓ Fabric Created: %v  
  ✓ Fabric Configured with FGD: %v

CRD Import Workflow:
  ✓ CRDs Imported: %v
  ✓ Sync Completed: %v

🎯 EXPECTED GREEN PHASE SUCCESS:
  - Repository: %s properly added and authenticated
  - Fabric: %s created with FGD path %s
  - CRDs: %d total imported (%d connections, %d servers, %d switches, etc.)
  - Complete workflow: Repository → Fabric → CRD Import → Sync
=========================================`,
			workflowState["repository_added"], workflowState["repository_visible"],
			workflowState["fabric_created"], workflowState["fabric_configured"],
			workflowState["crds_imported"], workflowState["sync_completed"],
			GITOPS_TEST_REPOSITORY_URL, GITOPS_TEST_FABRIC_NAME, GITOPS_TEST_FGD_PATH,
			EXPECTED_CRD_TOTAL, EXPECTED_CRD_CONNECTIONS, EXPECTED_CRD_SERVERS, EXPECTED_CRD_SWITCHES)
		
		// RED REQUIREMENTS: Workflow should be broken at key points
		completedSteps := 0
		for _, completed := range workflowState {
			if completed {
				completedSteps++
			}
		}
		
		// In broken state, expect <= 2 steps to be working
		require.LessOrEqual(t, completedSteps, 2,
			"❌ FORGE RED: Workflow should have ≤2 working steps in broken state, got %d", completedSteps)
		
		// Most critical: CRD import and sync must be failing
		require.False(t, workflowState["sync_completed"],
			"❌ FORGE RED: Sync must NOT be completed in broken state")
		
		t.Logf("✅ FORGE RED VALIDATED: Workflow is broken with %d/6 steps working as expected", completedSteps)
	})
}

// loadEnvironmentVariables loads .env file for testing
func loadEnvironmentVariables() error {
	data, err := os.ReadFile("/home/ubuntu/cc/cnoc/.env")
	if err != nil {
		return err
	}
	
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			os.Setenv(key, value)
		}
	}
	
	return nil
}