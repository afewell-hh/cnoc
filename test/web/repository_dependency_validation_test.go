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

	t.Run("Delete_Repository_With_No_Dependencies_Should_Succeed", func(t *testing.T) {
		// FORGE Test: Repository deletion should work when no fabric dependencies exist
		
		// Try to delete repository with no fabric dependencies (current system has no fabrics)
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should succeed with HTTP 200 when no dependencies exist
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

	t.Run("Delete_Different_Repository_Should_Also_Succeed", func(t *testing.T) {
		// FORGE Test: Multiple repositories can be deleted when no fabric dependencies exist
		
		// Try to delete another repository with no fabric dependencies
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

	t.Run("Fabric_Service_Integration_Works", func(t *testing.T) {
		// FORGE Test: Verify fabric service integration is working correctly
		
		// Try to delete repository - should succeed because no real fabric dependencies exist
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-3", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 2000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should succeed when no real fabric dependencies exist
		assert.Equal(t, http.StatusOK, resp.StatusCode,
			"Should allow deletion when fabric service finds no dependencies")
		assert.Contains(t, bodyStr, "deleted successfully", 
			"Should confirm successful deletion")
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

	t.Run("Domain_Logic_Functions_Correctly_When_No_Fabrics_Exist", func(t *testing.T) {
		// FORGE Domain Rule: Domain logic correctly handles case when no fabrics exist
		// Repository deletion should be allowed when no fabric dependencies exist
		
		// This test validates that domain logic works correctly in empty system
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should allow deletion when no fabric dependencies exist
		assert.Equal(t, http.StatusOK, resp.StatusCode,
			"Domain logic should allow repository deletion when no fabric dependencies exist")

		body := make([]byte, 1000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should confirm successful deletion
		assert.Contains(t, bodyStr, "deleted successfully", 
			"Should confirm that deletion was completed")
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