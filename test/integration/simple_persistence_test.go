package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestSimplePersistence demonstrates RED phase failures without external dependencies
// FORGE TDD: These tests MUST FAIL to prove mock service usage
func TestSimplePersistence(t *testing.T) {
	serverURL := "http://localhost:9000"
	
	t.Run("FabricCountIncrementsAndPersists", func(t *testing.T) {
		// FORGE Evidence: Test that fabric count behaves like persistent storage
		
		// Step 1: Get initial fabric count
		initialResp, err := http.Get(fmt.Sprintf("%s/api/fabrics", serverURL))
		require.NoError(t, err, "Failed to get initial fabrics")
		require.Equal(t, http.StatusOK, initialResp.StatusCode)
		
		var initialFabrics []map[string]interface{}
		err = json.NewDecoder(initialResp.Body).Decode(&initialFabrics)
		require.NoError(t, err, "Failed to decode initial fabrics")
		initialResp.Body.Close()
		
		initialCount := len(initialFabrics)
		t.Logf("Initial fabric count: %d", initialCount)
		
		// Step 2: Create a new fabric
		fabricName := fmt.Sprintf("persist-test-%d", time.Now().Unix())
		fabricPayload := map[string]interface{}{
			"name":        fabricName,
			"description": "FORGE TDD persistence test",
			"location":    "test-location",
		}
		
		payloadBytes, err := json.Marshal(fabricPayload)
		require.NoError(t, err, "Failed to marshal fabric payload")
		
		createResp, err := http.Post(
			fmt.Sprintf("%s/api/fabrics", serverURL),
			"application/json",
			bytes.NewBuffer(payloadBytes),
		)
		require.NoError(t, err, "Failed to create fabric")
		require.Equal(t, http.StatusCreated, createResp.StatusCode,
			"Fabric creation should return 201 Created")
		createResp.Body.Close()
		
		// Step 3: Verify count increased
		afterCreateResp, err := http.Get(fmt.Sprintf("%s/api/fabrics", serverURL))
		require.NoError(t, err, "Failed to get fabrics after creation")
		require.Equal(t, http.StatusOK, afterCreateResp.StatusCode)
		
		var afterCreateFabrics []map[string]interface{}
		err = json.NewDecoder(afterCreateResp.Body).Decode(&afterCreateFabrics)
		require.NoError(t, err, "Failed to decode fabrics after creation")
		afterCreateResp.Body.Close()
		
		afterCreateCount := len(afterCreateFabrics)
		t.Logf("Count after creation: %d", afterCreateCount)
		
		require.Equal(t, initialCount+1, afterCreateCount,
			"Fabric count should increment by 1 after creation")
		
		// Step 4: Wait and check again (simulating persistence check)
		time.Sleep(5 * time.Second)
		
		finalResp, err := http.Get(fmt.Sprintf("%s/api/fabrics", serverURL))
		require.NoError(t, err, "Failed to get fabrics after wait")
		require.Equal(t, http.StatusOK, finalResp.StatusCode)
		
		var finalFabrics []map[string]interface{}
		err = json.NewDecoder(finalResp.Body).Decode(&finalFabrics)
		require.NoError(t, err, "Failed to decode final fabrics")
		finalResp.Body.Close()
		
		finalCount := len(finalFabrics)
		t.Logf("Final count: %d", finalCount)
		
		// FORGE EVIDENCE: With persistent storage, count should remain stable
		// With mock services starting fresh each time, count will be different
		require.Equal(t, afterCreateCount, finalCount,
			"FORGE TDD FAILURE: Fabric count should remain stable. "+
				"After creation: %d, After wait: %d. "+
				"POSSIBLE ISSUE: System restarts or uses non-persistent mock services",
			afterCreateCount, finalCount)
		
		// Verify our specific fabric still exists
		fabricFound := false
		for _, fabric := range finalFabrics {
			if fabric["name"] == fabricName {
				fabricFound = true
				break
			}
		}
		
		require.True(t, fabricFound,
			"FORGE TDD FAILURE: Created fabric '%s' should still exist. "+
				"ROOT CAUSE: System likely uses web.NewServiceFactory() (mock services) "+
				"instead of database.NewServiceFactory() (persistent storage)",
			fabricName)
	})
	
	t.Run("RepositoryCountBehavior", func(t *testing.T) {
		// FORGE Evidence: Test repository persistence behavior
		
		// Get initial count
		initialResp, err := http.Get(fmt.Sprintf("%s/api/repositories", serverURL))
		require.NoError(t, err, "Failed to get initial repositories")
		require.Equal(t, http.StatusOK, initialResp.StatusCode)
		
		var initialRepos []map[string]interface{}
		err = json.NewDecoder(initialResp.Body).Decode(&initialRepos)
		require.NoError(t, err, "Failed to decode initial repositories")
		initialResp.Body.Close()
		
		initialCount := len(initialRepos)
		t.Logf("Initial repository count: %d", initialCount)
		
		// Expected behavior with persistent storage: count should be > 0 and stable
		// Expected behavior with mock storage: count resets to 0 on each server start
		
		if initialCount == 0 {
			t.Logf("FORGE TDD EVIDENCE: Repository count is 0 - indicates fresh mock service state")
			
			// Create a repository to test increment
			repoName := fmt.Sprintf("test-repo-%d", time.Now().Unix())
			repoPayload := map[string]interface{}{
				"name":        repoName,
				"url":         "https://github.com/test/test.git",
				"branch":      "main",
				"description": "FORGE TDD test repository",
			}
			
			payloadBytes, err := json.Marshal(repoPayload)
			require.NoError(t, err, "Failed to marshal repository payload")
			
			createResp, err := http.Post(
				fmt.Sprintf("%s/api/repositories", serverURL),
				"application/json",
				bytes.NewBuffer(payloadBytes),
			)
			require.NoError(t, err, "Failed to create repository")
			require.Equal(t, http.StatusCreated, createResp.StatusCode)
			createResp.Body.Close()
			
			// Verify count increased
			afterCreateResp, err := http.Get(fmt.Sprintf("%s/api/repositories", serverURL))
			require.NoError(t, err, "Failed to get repositories after creation")
			require.Equal(t, http.StatusOK, afterCreateResp.StatusCode)
			
			var afterCreateRepos []map[string]interface{}
			err = json.NewDecoder(afterCreateResp.Body).Decode(&afterCreateRepos)
			require.NoError(t, err, "Failed to decode repositories after creation")
			afterCreateResp.Body.Close()
			
			afterCreateCount := len(afterCreateRepos)
			t.Logf("Count after repository creation: %d", afterCreateCount)
			
			require.Equal(t, 1, afterCreateCount,
				"Repository count should be 1 after creating first repository in fresh system")
		} else {
			t.Logf("FORGE TDD EVIDENCE: Repository count is %d - indicates persistent storage or pre-existing data", initialCount)
		}
		
		// KEY TEST: If this is persistent storage, repeated calls should return same count
		// If this is mock storage that resets, count may vary
		counts := make([]int, 3)
		for i := 0; i < 3; i++ {
			time.Sleep(2 * time.Second)
			
			resp, err := http.Get(fmt.Sprintf("%s/api/repositories", serverURL))
			require.NoError(t, err, "Failed to get repositories in loop %d", i)
			require.Equal(t, http.StatusOK, resp.StatusCode)
			
			var repos []map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&repos)
			require.NoError(t, err, "Failed to decode repositories in loop %d", i)
			resp.Body.Close()
			
			counts[i] = len(repos)
			t.Logf("Repository count check %d: %d", i+1, counts[i])
		}
		
		// FORGE EVIDENCE: Consistent counts indicate persistent storage
		// Varying counts indicate system instability or service restarts
		for i := 1; i < len(counts); i++ {
			require.Equal(t, counts[0], counts[i],
				"FORGE TDD FAILURE: Repository count should be consistent across calls. "+
					"Call 1: %d, Call %d: %d. ROOT CAUSE: System uses non-persistent storage or restarts frequently",
				counts[0], i+1, counts[i])
		}
	})
	
	t.Run("ServiceLayerConsistencyTest", func(t *testing.T) {
		// FORGE Evidence: Test service layer consistency across different resource types
		
		testStart := time.Now()
		
		// Test multiple resource types simultaneously
		resourceEndpoints := []string{"/api/fabrics", "/api/repositories"}
		initialCounts := make(map[string]int)
		
		// Get baseline counts
		for _, endpoint := range resourceEndpoints {
			resp, err := http.Get(fmt.Sprintf("%s%s", serverURL, endpoint))
			require.NoError(t, err, "Failed to get %s", endpoint)
			require.Equal(t, http.StatusOK, resp.StatusCode)
			
			var items []map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&items)
			require.NoError(t, err, "Failed to decode %s", endpoint)
			resp.Body.Close()
			
			initialCounts[endpoint] = len(items)
			t.Logf("Initial count for %s: %d", endpoint, len(items))
		}
		
		// Create resources
		creationData := []struct {
			endpoint string
			payload  map[string]interface{}
		}{
			{
				endpoint: "/api/fabrics",
				payload: map[string]interface{}{
					"name":        fmt.Sprintf("consistency-fabric-%d", testStart.Unix()),
					"description": "Service consistency test fabric",
					"location":    "test-location",
				},
			},
			{
				endpoint: "/api/repositories", 
				payload: map[string]interface{}{
					"name":        fmt.Sprintf("consistency-repo-%d", testStart.Unix()),
					"url":         "https://github.com/test/consistency.git",
					"branch":      "main",
					"description": "Service consistency test repository",
				},
			},
		}
		
		for _, data := range creationData {
			payloadBytes, err := json.Marshal(data.payload)
			require.NoError(t, err, "Failed to marshal payload for %s", data.endpoint)
			
			createResp, err := http.Post(
				fmt.Sprintf("%s%s", serverURL, data.endpoint),
				"application/json",
				bytes.NewBuffer(payloadBytes),
			)
			require.NoError(t, err, "Failed to create resource at %s", data.endpoint)
			require.Equal(t, http.StatusCreated, createResp.StatusCode)
			createResp.Body.Close()
		}
		
		// Verify counts increased consistently
		for _, endpoint := range resourceEndpoints {
			resp, err := http.Get(fmt.Sprintf("%s%s", serverURL, endpoint))
			require.NoError(t, err, "Failed to get %s after creation", endpoint)
			require.Equal(t, http.StatusOK, resp.StatusCode)
			
			var items []map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&items)
			require.NoError(t, err, "Failed to decode %s after creation", endpoint)
			resp.Body.Close()
			
			currentCount := len(items)
			expectedCount := initialCounts[endpoint] + 1
			
			// FORGE EVIDENCE: This test detects service layer consistency
			require.Equal(t, expectedCount, currentCount,
				"FORGE TDD FAILURE: %s count should increment consistently. "+
					"Expected: %d, Actual: %d. ROOT CAUSE ANALYSIS:\n"+
					"- Mock services may reset between operations\n"+
					"- Service layer may be unstable\n"+
					"- web.NewServiceFactory() creates non-persistent storage\n"+
					"- Required: database.NewServiceFactory() for persistence",
				endpoint, expectedCount, currentCount)
		}
	})
}