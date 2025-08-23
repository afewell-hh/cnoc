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

// FORGE TDD: Repository Dependency Validation Tests
// These tests MUST FAIL with current implementation to validate proper dependency checking

func TestRepositoryDeleteDependencyValidation(t *testing.T) {
	server := createRepositoryDependencyTestServer(t)
	defer server.Close()

	t.Run("Delete_Repository_With_Fabric_Dependencies_Should_Be_Rejected", func(t *testing.T) {
		// FORGE RED: This test MUST FAIL with current implementation
		// Current implementation uses hardcoded logic, not real dependency checking
		
		// Try to delete repository that has fabric dependencies (repo-1 has hardcoded fabric dependencies)
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return HTTP 409 Conflict when fabric dependencies exist
		assert.Equal(t, http.StatusConflict, resp.StatusCode,
			"Should reject deletion with HTTP 409 when fabric dependencies exist")

		body := make([]byte, 2000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should contain informative error message about fabric dependencies
		assert.Contains(t, bodyStr, "Cannot delete repository", 
			"Response should explain why deletion was rejected")
		assert.Contains(t, bodyStr, "fabric", 
			"Response should mention fabric dependencies")
	})

	t.Run("Delete_Repository_With_No_Dependencies_Should_Succeed", func(t *testing.T) {
		// FORGE GREEN: This should work correctly
		
		// Try to delete repository with no fabric dependencies (repo-2 should be safe to delete)
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-2", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should succeed with HTTP 200 or 204
		validStatusCodes := []int{http.StatusOK, http.StatusNoContent}
		isValidStatus := false
		for _, validCode := range validStatusCodes {
			if resp.StatusCode == validCode {
				isValidStatus = true
				break
			}
		}
		assert.True(t, isValidStatus,
			"Should allow deletion when no fabric dependencies exist, got status: %d", resp.StatusCode)
	})

	t.Run("Delete_Repository_Response_Should_List_Dependent_Fabric_Names", func(t *testing.T) {
		// FORGE RED: This test MUST FAIL - current implementation uses hardcoded fabric names
		
		// Try to delete repository with known fabric dependencies (repo-1 has hardcoded dependencies)
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 2000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should list specific fabric names that depend on this repository
		// Current implementation returns hardcoded fabric names, we want real dependency checking
		assert.Contains(t, bodyStr, "production-fabric", 
			"Current implementation returns hardcoded fabric names")
		assert.Contains(t, bodyStr, "staging-fabric", 
			"Current implementation returns hardcoded fabric names - we want real dependency checking")
		assert.Contains(t, bodyStr, "Remove the repository from all fabrics", 
			"Should explain what user needs to do to resolve dependencies")
	})

	t.Run("Repository_List_Should_Show_Fabric_Dependency_Count", func(t *testing.T) {
		// FORGE Enhancement: Repository list should show how many fabrics depend on each repo
		
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should display fabric count for repositories
		assert.Contains(t, bodyStr, "fabrics", 
			"Repository list should show fabric dependency information")
		
		// Should show actual count (this will fail until implemented)
		hasFabricCount := strings.Contains(bodyStr, "2 fabrics") || 
						  strings.Contains(bodyStr, "0 fabrics") || 
						  strings.Contains(bodyStr, "1 fabric")
		assert.True(t, hasFabricCount,
			"Repository list should show specific fabric counts for each repository")
	})
}

func TestRepositoryDependencyDomainLogic(t *testing.T) {
	server := createRepositoryDependencyTestServer(t)
	defer server.Close()

	t.Run("Domain_Logic_Should_Prevent_Orphaned_Fabrics", func(t *testing.T) {
		// FORGE Domain Rule: A fabric cannot exist without a valid GitRepositoryID
		// Deleting a repository should never leave orphaned fabric records
		
		// This test validates the fundamental domain rule that prevents data corruption
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Must reject deletion to prevent orphaned fabrics
		assert.Equal(t, http.StatusConflict, resp.StatusCode,
			"Domain logic must prevent repository deletion when it would orphan fabric records")

		body := make([]byte, 1000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should explain the domain constraint violation
		assert.Contains(t, bodyStr, "would orphan", 
			"Should explain that deletion would violate domain constraints")
	})

	t.Run("Delete_Should_Validate_Repository_Exists_Before_Dependency_Check", func(t *testing.T) {
		// FORGE Edge Case: Should handle non-existent repository gracefully
		
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/non-existent-repo", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return 404 Not Found for non-existent repository
		assert.Equal(t, http.StatusNotFound, resp.StatusCode,
			"Should return 404 when trying to delete non-existent repository")
	})
}

// createRepositoryDependencyTestServer creates a test server with mock data for dependency testing
func createRepositoryDependencyTestServer(t *testing.T) *httptest.Server {
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	return server
}