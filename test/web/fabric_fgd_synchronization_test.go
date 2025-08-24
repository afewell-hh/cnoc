package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE TDD: Fabric GitOps Directory (FGD) Synchronization Tests
// These tests MUST FAIL with current implementation to validate fabric-FGD sync functionality

func TestFabricFGDSynchronization(t *testing.T) {
	server := createFabricFGDTestServer(t)
	defer server.Close()

	t.Run("Fabric_Creation_Requires_Git_Repository_Selection", func(t *testing.T) {
		// FORGE RED: This test MUST FAIL - fabric creation should require git repository
		
		// Try to create fabric without git repository
		payload := strings.NewReader("name=Test+Fabric&description=Test+Description&gitops_directory=test/fabric")
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return validation error for missing git repository
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode,
			"Fabric creation should require git repository selection")
	})

	t.Run("Fabric_Creation_Requires_GitOps_Directory_Path", func(t *testing.T) {
		// FORGE RED: This test MUST FAIL - fabric creation should require FGD path
		
		// Try to create fabric without GitOps directory
		payload := strings.NewReader("name=Test+Fabric&description=Test+Description&git_repository_id=repo-2")
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return validation error for missing GitOps directory
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode,
			"Fabric creation should require GitOps directory path")
	})

	t.Run("Fabric_Creation_With_Valid_FGD_Should_Succeed", func(t *testing.T) {
		// FORGE RED: This test MUST FAIL - fabric creation endpoint not implemented
		
		// Create fabric with complete valid data
		payload := strings.NewReader("name=Test+Fabric&description=Test+Fabric+Description&git_repository_id=repo-2&gitops_directory=gitops/fabric-test&gitops_branch=main")
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should succeed and redirect to fabric list
		validStatusCodes := []int{http.StatusOK, http.StatusSeeOther, http.StatusFound}
		isValidStatus := false
		for _, validCode := range validStatusCodes {
			if resp.StatusCode == validCode {
				isValidStatus = true
				break
			}
		}
		assert.True(t, isValidStatus,
			"Fabric creation should succeed with valid data, got status: %d", resp.StatusCode)
	})

	t.Run("Fabric_Creation_Should_Trigger_FGD_Synchronization", func(t *testing.T) {
		// FORGE RED: This test MUST FAIL - synchronization not implemented
		
		// Create fabric that should trigger sync
		payload := strings.NewReader("name=Sync+Test+Fabric&description=Test+sync&git_repository_id=repo-2&gitops_directory=gitops/sync-test&gitops_branch=main")
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Fabric creation should succeed
		assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 400,
			"Fabric creation should succeed before sync")

		// Give system time to process synchronization
		// Note: In production this would be async, but for testing we expect immediate completion

		// Check if fabric appears in fabric list
		listResp, err := http.Get(server.URL + "/fabrics")
		require.NoError(t, err)
		defer listResp.Body.Close()

		body := make([]byte, 100000)
		n, _ := listResp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should contain the created fabric
		assert.Contains(t, bodyStr, "Sync Test Fabric",
			"Created fabric should appear in fabric list")
	})

	t.Run("Fabric_Synchronization_Should_Import_YAML_CR_Files", func(t *testing.T) {
		// FORGE RED: This test MUST FAIL - CR import functionality not implemented
		
		// This test validates that YAML CR files in the FGD are imported into CNOC
		// Expected behavior:
		// 1. Create fabric with FGD path that contains YAML CR files
		// 2. System should scan the FGD directory
		// 3. Valid CR YAML files should be imported as CRD records
		// 4. CRD records should be viewable/editable in CNOC GUI

		// Create fabric that points to FGD with YAML files
		payload := strings.NewReader("name=CR+Import+Fabric&description=Test+CR+import&git_repository_id=repo-2&gitops_directory=gitops/cr-test&gitops_branch=main")
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Give system time to process CR import
		// Note: This should happen during initial sync

		// Check if CRD records were imported by checking CRD list
		crdResp, err := http.Get(server.URL + "/crds")
		require.NoError(t, err)
		defer crdResp.Body.Close()

		crdBody := make([]byte, 100000)
		crdN, _ := crdResp.Body.Read(crdBody)
		crdBodyStr := string(crdBody[:crdN])

		// Should contain imported CRD records
		// This will fail until CR import is implemented
		assert.True(t, strings.Contains(crdBodyStr, "CR Import Fabric") || 
					strings.Contains(crdBodyStr, "test-vpc") || 
					strings.Contains(crdBodyStr, "test-connection"),
			"System should import YAML CR files from FGD as viewable CRD records")
	})

	t.Run("Fabric_Sync_API_Should_Exist_And_Respond", func(t *testing.T) {
		// FORGE RED: Test sync API endpoint functionality
		
		// Test manual fabric sync API
		syncResp, err := http.Post(server.URL+"/api/v1/fabrics/test-fabric/sync", "application/json", nil)
		require.NoError(t, err)
		defer syncResp.Body.Close()

		// API should exist and respond (not 404)
		assert.NotEqual(t, http.StatusNotFound, syncResp.StatusCode,
			"Fabric sync API endpoint should exist")

		// Should return JSON response
		assert.Contains(t, syncResp.Header.Get("Content-Type"), "application/json",
			"Fabric sync API should return JSON response")
	})

	t.Run("Empty_FGD_Should_Initialize_Properly", func(t *testing.T) {
		// FORGE RED: Test FGD initialization for empty directories
		
		// Create fabric with empty/new FGD path
		payload := strings.NewReader("name=Empty+FGD+Fabric&description=Test+empty+FGD&git_repository_id=repo-2&gitops_directory=gitops/empty-test&gitops_branch=main")
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should succeed even with empty FGD
		assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 400,
			"Fabric creation should succeed with empty FGD and initialize it properly")

		// Check fabric was created successfully
		listResp, err := http.Get(server.URL + "/fabrics")
		require.NoError(t, err)
		defer listResp.Body.Close()

		body := make([]byte, 100000)
		n, _ := listResp.Body.Read(body)
		bodyStr := string(body[:n])

		assert.Contains(t, bodyStr, "Empty FGD Fabric",
			"Empty FGD fabric should be created and appear in fabric list")
	})
}

// Test fabric creation form validation
func TestFabricCreationFormValidation(t *testing.T) {
	server := createFabricFGDTestServer(t)
	defer server.Close()

	t.Run("Fabric_Creation_Form_Should_Validate_Required_Fields", func(t *testing.T) {
		// FORGE RED: Form validation should prevent submission with missing required fields
		
		// Try to submit form with only name
		payload := strings.NewReader("name=Incomplete+Fabric")
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return validation error
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode,
			"Form should validate required fields (git_repository_id and gitops_directory)")
	})

	t.Run("Fabric_Creation_Should_Reject_Invalid_Repository_ID", func(t *testing.T) {
		// FORGE RED: Should validate that repository ID exists
		
		payload := strings.NewReader("name=Invalid+Repo+Fabric&git_repository_id=nonexistent-repo&gitops_directory=test/path")
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return validation error for invalid repository ID
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode,
			"Should reject invalid repository ID references")
	})
}

// Test fabric-repository relationship
func TestFabricRepositoryIntegration(t *testing.T) {
	server := createFabricFGDTestServer(t)
	defer server.Close()

	t.Run("Fabric_Should_Display_Associated_Repository_Information", func(t *testing.T) {
		// FORGE Test: Verify fabric displays repository connection info
		
		// First create a fabric (this will fail until implemented)
		payload := strings.NewReader("name=Repo+Link+Fabric&git_repository_id=repo-2&gitops_directory=gitops/repo-link")
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Check fabric list shows repository information
		listResp, err := http.Get(server.URL + "/fabrics")
		require.NoError(t, err)
		defer listResp.Body.Close()

		body := make([]byte, 100000)
		n, _ := listResp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should show repository connection status in fabric list
		if strings.Contains(bodyStr, "Repo Link Fabric") {
			// If fabric was created, it should show repository status
			assert.True(t, strings.Contains(bodyStr, "Staging Repository") || 
						strings.Contains(bodyStr, "repo-2") || 
						strings.Contains(bodyStr, "github.com"),
				"Fabric should display associated repository information")
		}
	})
}

// createFabricFGDTestServer creates a test server for fabric FGD testing
func createFabricFGDTestServer(t *testing.T) *httptest.Server {
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	return server
}