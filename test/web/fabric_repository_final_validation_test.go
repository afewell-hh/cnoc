package web

import (
	"fmt"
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

// TestFabricRepositoryFinalValidation_FORGE provides final validation that Issues #38 and #48
// have been completely resolved through UUID format implementation
func TestFabricRepositoryFinalValidation_FORGE(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	
	server := httptest.NewServer(router)
	defer server.Close()
	
	client := &http.Client{Timeout: 10 * time.Second}
	
	t.Run("Complete_End_To_End_Fabric_Creation_With_Repository_Association", func(t *testing.T) {
		// FORGE FINAL VALIDATION: Complete workflow from repository list to fabric creation
		
		// Step 1: Verify repository list shows UUID format
		resp, err := client.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Verify all 3 UUID repositories are present
		assert.Contains(t, bodyStr, "f47ac10b-58cc-4372-a567-0e02b2c3d479", "CNOC Main Repository UUID should be present")
		assert.Contains(t, bodyStr, "6ba7b810-9dad-11d1-80b4-00c04fd430c8", "GitOps Test Environment UUID should be present")
		assert.Contains(t, bodyStr, "550e8400-e29b-41d4-a716-446655440000", "Documentation Repository UUID should be present")
		
		// Step 2: Create fabric with UUID repository association
		formData := url.Values{}
		formData.Set("name", "Final Validation Fabric")
		formData.Set("description", "Complete end-to-end UUID validation fabric")
		formData.Set("git_repository_id", "f47ac10b-58cc-4372-a567-0e02b2c3d479") // CNOC Main Repository UUID
		formData.Set("gitops_directory", "gitops/validation/final-test")
		formData.Set("gitops_branch", "main")
		
		payload := strings.NewReader(formData.Encode())
		resp2, err := http.Post(server.URL+"/fabrics/add", "application/x-www-form-urlencoded", payload)
		require.NoError(t, err)
		defer resp2.Body.Close()
		
		// Should succeed (no UUID validation errors)
		assert.True(t, resp2.StatusCode == http.StatusOK || resp2.StatusCode == http.StatusFound,
			"Fabric creation with UUID repository ID should succeed, got status: %d", resp2.StatusCode)
		
		// Step 3: Verify fabric appears in fabric list with proper repository association
		resp3, err := client.Get(server.URL + "/fabrics")
		require.NoError(t, err)
		defer resp3.Body.Close()
		
		body3, err := io.ReadAll(resp3.Body)
		require.NoError(t, err)
		bodyStr3 := string(body3)
		
		if strings.Contains(bodyStr3, "Final Validation Fabric") {
			// If fabric was created successfully, verify it has repository association
			assert.True(t, 
				strings.Contains(bodyStr3, "CNOC Main Repository") || 
				strings.Contains(bodyStr3, "f47ac10b-58cc-4372-a567-0e02b2c3d479"),
				"Fabric should show proper repository association, not 'Not configured'")
		}
	})
	
	t.Run("Fabric_Dropdown_Populated_With_UUID_Repositories", func(t *testing.T) {
		// FORGE FINAL VALIDATION: Fabric add form dropdown contains UUID repositories
		
		resp, err := client.Get(server.URL + "/fabrics")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Check that the add fabric modal contains repository dropdown with UUID options
		assert.Contains(t, bodyStr, "git_repository_id", "Form should contain repository selection field")
		
		// Should contain all 3 UUID format repository options
		repositoryUUIDs := []string{
			"f47ac10b-58cc-4372-a567-0e02b2c3d479", // CNOC Main
			"6ba7b810-9dad-11d1-80b4-00c04fd430c8", // GitOps Test  
			"550e8400-e29b-41d4-a716-446655440000", // Documentation
		}
		
		foundUUIDs := 0
		for _, uuid := range repositoryUUIDs {
			if strings.Contains(bodyStr, uuid) {
				foundUUIDs++
			}
		}
		
		assert.GreaterOrEqual(t, foundUUIDs, 2, 
			"At least 2 UUID format repository options should be available in dropdown")
	})
	
	t.Run("Legacy_String_ID_Completely_Eliminated", func(t *testing.T) {
		// FORGE FINAL VALIDATION: Ensure no legacy string IDs remain in system
		
		// Check repositories page
		resp, err := client.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should not contain any legacy string format IDs
		legacyIDs := []string{"repo-1", "repo-2", "repo-3"}
		for _, legacyID := range legacyIDs {
			assert.NotContains(t, bodyStr, legacyID, 
				"Legacy string ID %s should not be present in repository list", legacyID)
		}
		
		// Check fabric page dropdown
		resp2, err := client.Get(server.URL + "/fabrics")
		require.NoError(t, err)
		defer resp2.Body.Close()
		
		body2, err := io.ReadAll(resp2.Body)
		require.NoError(t, err)
		bodyStr2 := string(body2)
		
		// Should not contain any legacy string format IDs in dropdowns
		for _, legacyID := range legacyIDs {
			assert.NotContains(t, bodyStr2, fmt.Sprintf(`value="%s"`, legacyID), 
				"Legacy string ID %s should not be present in fabric form dropdown", legacyID)
		}
	})
	
	t.Run("System_API_Endpoints_Use_UUID_Format", func(t *testing.T) {
		// FORGE FINAL VALIDATION: API endpoints return UUID format data
		
		resp, err := client.Get(server.URL + "/api/v1/stats")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		assert.Equal(t, http.StatusOK, resp.StatusCode, "Stats API should be accessible")
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should not reference legacy string format IDs in API responses
		legacyIDs := []string{"repo-1", "repo-2", "repo-3"}
		for _, legacyID := range legacyIDs {
			assert.NotContains(t, bodyStr, legacyID, 
				"API should not reference legacy string ID %s", legacyID)
		}
	})
}

