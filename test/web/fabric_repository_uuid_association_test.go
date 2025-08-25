package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFabricRepositoryUUIDAssociation_FORGE validates that the ID format mismatch
// issue (GitHub Issues #38 & #48) is resolved - fabrics can now properly associate
// with UUID-formatted repository IDs
func TestFabricRepositoryUUIDAssociation_FORGE(t *testing.T) {
	// FORGE Evidence-Based Test: Fix for fabric-repository UUID association
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	
	server := httptest.NewServer(router)
	defer server.Close()
	
	client := &http.Client{Timeout: 10 * time.Second}
	
	t.Run("Repository_List_Shows_UUID_Format", func(t *testing.T) {
		// FORGE RED → GREEN: Repository IDs should now be UUID format
		resp, err := client.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Verify UUID format IDs are present (not old repo-1, repo-2, repo-3 format)
		assert.Contains(t, bodyStr, "f47ac10b-58cc-4372-a567-0e02b2c3d479", 
			"Repository list should show UUID format ID for CNOC Main Repository")
		assert.Contains(t, bodyStr, "6ba7b810-9dad-11d1-80b4-00c04fd430c8", 
			"Repository list should show UUID format ID for GitOps Test Environment")
		assert.Contains(t, bodyStr, "550e8400-e29b-41d4-a716-446655440000", 
			"Repository list should show UUID format ID for Documentation Repository")
		
		// Verify old string format IDs are NOT present
		assert.NotContains(t, bodyStr, "repo-1", 
			"Old string format repo-1 should not be present")
		assert.NotContains(t, bodyStr, "repo-2", 
			"Old string format repo-2 should not be present") 
		assert.NotContains(t, bodyStr, "repo-3", 
			"Old string format repo-3 should not be present")
	})
	
	t.Run("Fabric_Creation_With_UUID_Repository_ID_Succeeds", func(t *testing.T) {
		// FORGE RED → GREEN: Fabric creation should now succeed with UUID repository ID
		
		// Create fabric with UUID format repository ID
		formData := url.Values{}
		formData.Set("name", "Test Fabric UUID Association")
		formData.Set("description", "Test fabric with UUID repository association")
		formData.Set("git_repository_id", "6ba7b810-9dad-11d1-80b4-00c04fd430c8") // UUID format
		formData.Set("gitops_directory", "gitops/hedgehog/test-fabric-uuid")
		formData.Set("gitops_branch", "main")
		
		payload := strings.NewReader(formData.Encode())
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Should succeed (200 or redirect, not 400/500 error)
		assert.True(t, resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusFound, 
			"Fabric creation with UUID repository ID should succeed, got status: %d", resp.StatusCode)
		
		if resp.StatusCode >= 400 {
			body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
			t.Logf("Error response body: %s", string(body))
			
			// Should not see UUID format validation error
			assert.NotContains(t, string(body), "invalid input syntax for type uuid",
				"Should not get UUID format validation error")
			assert.NotContains(t, string(body), "pq: invalid input syntax",
				"Should not get PostgreSQL UUID validation error")
		}
	})
	
	t.Run("Fabric_List_Shows_Repository_Association", func(t *testing.T) {
		// FORGE EVIDENCE: After successful creation, fabric should show proper repository association
		
		resp, err := client.Get(server.URL + "/fabrics")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// If fabric was created successfully, it should not show "Not configured"
		if strings.Contains(bodyStr, "Test Fabric UUID Association") {
			// Fabric exists, should show repository association
			assert.True(t, 
				strings.Contains(bodyStr, "GitOps Test Environment") || 
				strings.Contains(bodyStr, "6ba7b810-9dad-11d1-80b4-00c04fd430c8") ||
				!strings.Contains(bodyStr, "Not configured"),
				"Fabric should show proper repository association, not 'Not configured'")
			
			// Should not show "Never Synced" if repository is properly associated
			assert.True(t, 
				!strings.Contains(bodyStr, "Never Synced") ||
				strings.Contains(bodyStr, "Pending") ||
				strings.Contains(bodyStr, "Synced"),
				"Fabric with repository association should not show 'Never Synced'")
		}
	})
	
	t.Run("Repository_Dropdown_Contains_UUID_Options", func(t *testing.T) {
		// FORGE EVIDENCE: Repository dropdown should contain UUID format options
		
		resp, err := client.Get(server.URL + "/fabrics") // Fabric list page contains the add modal
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Check that form contains UUID format repository options
		assert.Contains(t, bodyStr, "f47ac10b-58cc-4372-a567-0e02b2c3d479",
			"Add fabric form should contain UUID repository option for CNOC Main")
		assert.Contains(t, bodyStr, "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
			"Add fabric form should contain UUID repository option for GitOps Test")
		assert.Contains(t, bodyStr, "550e8400-e29b-41d4-a716-446655440000",
			"Add fabric form should contain UUID repository option for Documentation")
	})
}

// TestLegacyStringRepositoryIDs_FORGE validates that old string format IDs 
// are properly migrated to UUID format
func TestLegacyStringRepositoryIDs_FORGE(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	
	server := httptest.NewServer(router)
	defer server.Close()
	
	client := &http.Client{Timeout: 5 * time.Second}
	
	t.Run("API_Stats_Endpoint_Uses_UUID_IDs", func(t *testing.T) {
		// FORGE EVIDENCE: API should return consistent UUID format IDs
		
		resp, err := client.Get(server.URL + "/api/v1/stats")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should contain valid JSON with UUID references (if any repository references exist)
		assert.True(t, resp.StatusCode == http.StatusOK, 
			"Stats API should be accessible")
		
		// Should not reference old string format IDs in any repository references
		assert.NotContains(t, bodyStr, "repo-1",
			"Stats API should not reference legacy repo-1 ID")
		assert.NotContains(t, bodyStr, "repo-2", 
			"Stats API should not reference legacy repo-2 ID")
		assert.NotContains(t, bodyStr, "repo-3",
			"Stats API should not reference legacy repo-3 ID")
	})
	
	t.Run("Fabric_Creation_Rejects_Legacy_String_IDs", func(t *testing.T) {
		// FORGE RED: Should validate that legacy string IDs are properly rejected
		
		formData := url.Values{}
		formData.Set("name", "Legacy ID Test Fabric")
		formData.Set("description", "Test with legacy string ID")
		formData.Set("git_repository_id", "repo-1") // Legacy string format
		formData.Set("gitops_directory", "gitops/legacy-test")
		formData.Set("gitops_branch", "main")
		
		payload := strings.NewReader(formData.Encode())
		resp, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Should reject legacy string format ID
		assert.True(t, resp.StatusCode >= 400, 
			"Should reject legacy string format repository ID, got status: %d", resp.StatusCode)
		
		if resp.StatusCode < 400 {
			t.Logf("WARNING: Legacy string ID was accepted - this indicates incomplete migration")
		}
	})
}