package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE TDD: Repository Deletion Persistence Tests
// These tests MUST FAIL with current implementation to validate actual persistence

func TestRepositoryDeletionPersistence(t *testing.T) {
	server := createRepositoryPersistenceTestServer(t)
	defer server.Close()

	t.Run("Delete_Repository_Should_Actually_Remove_From_List", func(t *testing.T) {
		// FORGE RED: This test MUST FAIL with current mock implementation
		
		// First, verify repository exists in list
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// Should contain the repository before deletion
		assert.Contains(t, bodyStr, "CNOC Main Repository",
			"Repository should exist in list before deletion")
		assert.Contains(t, bodyStr, "repo-1",
			"Repository ID should exist in list before deletion")
		
		// Now delete the repository
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		deleteResp, err := client.Do(req)
		require.NoError(t, err)
		defer deleteResp.Body.Close()
		
		// Should return success
		assert.Equal(t, http.StatusOK, deleteResp.StatusCode,
			"Delete operation should return success")
		
		// Give server a moment to process
		time.Sleep(100 * time.Millisecond)
		
		// Now verify repository is actually gone from list
		listResp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer listResp.Body.Close()
		
		listBody := make([]byte, 100000)
		listN, _ := listResp.Body.Read(listBody)
		listBodyStr := string(listBody[:listN])
		
		// FORGE CRITICAL: Repository should NOT appear in list after deletion
		assert.NotContains(t, listBodyStr, "CNOC Main Repository",
			"Repository should be removed from list after deletion")
		assert.NotContains(t, listBodyStr, "repo-1",
			"Repository ID should be removed from list after deletion")
	})

	t.Run("Delete_Nonexistent_Repository_Should_Return_404", func(t *testing.T) {
		// FORGE Test: Proper error handling for nonexistent repositories
		
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/nonexistent-repo", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Should return 404 for nonexistent repository
		assert.Equal(t, http.StatusNotFound, resp.StatusCode,
			"Should return 404 when trying to delete nonexistent repository")
		
		body := make([]byte, 1000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// Should contain appropriate error message
		assert.Contains(t, bodyStr, "not found",
			"Should explain that repository was not found")
	})

	t.Run("Delete_Repository_Should_Return_Accurate_Response", func(t *testing.T) {
		// FORGE Quality: API responses should be accurate and honest
		
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-2", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 1000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// Parse JSON response
		var response map[string]interface{}
		err = json.Unmarshal(body[:n], &response)
		require.NoError(t, err, "Response should be valid JSON")
		
		// Should contain accurate information
		assert.Equal(t, "Repository deleted successfully", response["message"],
			"Response message should be accurate")
		assert.Equal(t, "repo-2", response["repository_id"],
			"Response should contain correct repository ID")
		
		// Should NOT contain mock-related information
		assert.NotContains(t, bodyStr, "mock",
			"Response should not mention mock implementation")
		assert.NotContains(t, strings.ToLower(bodyStr), "simulate",
			"Response should not mention simulation")
	})

	t.Run("Multiple_Deletions_Should_Work_Correctly", func(t *testing.T) {
		// FORGE Behavior: Multiple deletion operations should be consistent
		
		// Delete first repository
		req1, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp1, err := client.Do(req1)
		require.NoError(t, err)
		defer resp1.Body.Close()
		
		assert.Equal(t, http.StatusOK, resp1.StatusCode,
			"First deletion should succeed")
		
		// Try to delete same repository again
		req2, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		resp2, err := client.Do(req2)
		require.NoError(t, err)
		defer resp2.Body.Close()
		
		// Second deletion should return 404 since repository no longer exists
		assert.Equal(t, http.StatusNotFound, resp2.StatusCode,
			"Second deletion of same repository should return 404")
	})
}

// createRepositoryPersistenceTestServer creates a test server for persistence testing
func createRepositoryPersistenceTestServer(t *testing.T) *httptest.Server {
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	return server
}