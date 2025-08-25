package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestServicePersistenceArchitecture validates that the service layer uses persistent storage
// FORGE TDD: RED PHASE - These tests MUST FAIL to prove current mock service usage
func TestServicePersistenceArchitecture(t *testing.T) {
	// Test server configuration
	serverURL := "http://localhost:9000"
	
	t.Run("FabricCreationPersistsAfterRestart", func(t *testing.T) {
		// FORGE Evidence: Test fabric persistence across service restart
		fabricName := fmt.Sprintf("test-fabric-%d", time.Now().Unix())
		
		// Step 1: Create fabric via API
		fabricPayload := map[string]interface{}{
			"name":        fabricName,
			"description": "FORGE TDD test fabric for persistence validation",
			"location":    "test-datacenter",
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
		
		// Step 2: Verify fabric exists before restart
		getResp, err := http.Get(fmt.Sprintf("%s/api/fabrics", serverURL))
		require.NoError(t, err, "Failed to get fabrics")
		require.Equal(t, http.StatusOK, getResp.StatusCode)
		
		var fabricsBeforeRestart []map[string]interface{}
		err = json.NewDecoder(getResp.Body).Decode(&fabricsBeforeRestart)
		require.NoError(t, err, "Failed to decode fabrics response")
		getResp.Body.Close()
		
		fabricFoundBefore := false
		for _, fabric := range fabricsBeforeRestart {
			if fabric["name"] == fabricName {
				fabricFoundBefore = true
				break
			}
		}
		require.True(t, fabricFoundBefore, "Fabric should exist before restart")
		
		// Step 3: Restart CNOC server to test persistence
		t.Log("Restarting CNOC server to test data persistence...")
		err = restartCNOCServerPersistence()
		require.NoError(t, err, "Failed to restart CNOC server")
		
		// Wait for server to be ready
		time.Sleep(3 * time.Second)
		
		// Step 4: Verify fabric persists after restart
		getAfterResp, err := http.Get(fmt.Sprintf("%s/api/fabrics", serverURL))
		require.NoError(t, err, "Failed to get fabrics after restart")
		require.Equal(t, http.StatusOK, getAfterResp.StatusCode)
		
		var fabricsAfterRestart []map[string]interface{}
		err = json.NewDecoder(getAfterResp.Body).Decode(&fabricsAfterRestart)
		require.NoError(t, err, "Failed to decode fabrics response after restart")
		getAfterResp.Body.Close()
		
		// FORGE EVIDENCE: This test MUST FAIL with mock services
		fabricFoundAfter := false
		for _, fabric := range fabricsAfterRestart {
			if fabric["name"] == fabricName {
				fabricFoundAfter = true
				break
			}
		}
		
		// This assertion will FAIL with mock services, proving the issue
		require.True(t, fabricFoundAfter, 
			"FORGE TDD FAILURE: Fabric '%s' should persist after server restart. "+
				"CURRENT ISSUE: System uses web.NewServiceFactory() (mock services) "+
				"instead of database.NewServiceFactory() (persistent storage)",
			fabricName)
	})
	
	t.Run("CRDImportPersistsAfterRestart", func(t *testing.T) {
		// FORGE Evidence: Test CRD import persistence
		crdName := fmt.Sprintf("test-crd-%d", time.Now().Unix())
		
		// Step 1: Import CRD via API
		crdPayload := map[string]interface{}{
			"name":       crdName,
			"apiVersion": "apiextensions.k8s.io/v1",
			"kind":       "CustomResourceDefinition",
			"spec": map[string]interface{}{
				"group":   "test.forge.com",
				"version": "v1",
				"scope":   "Namespaced",
				"names": map[string]interface{}{
					"plural":   "testresources",
					"singular": "testresource",
					"kind":     "TestResource",
				},
			},
		}
		
		payloadBytes, err := json.Marshal(crdPayload)
		require.NoError(t, err, "Failed to marshal CRD payload")
		
		importResp, err := http.Post(
			fmt.Sprintf("%s/api/crds", serverURL),
			"application/json",
			bytes.NewBuffer(payloadBytes),
		)
		require.NoError(t, err, "Failed to import CRD")
		require.Equal(t, http.StatusCreated, importResp.StatusCode,
			"CRD import should return 201 Created")
		importResp.Body.Close()
		
		// Step 2: Verify CRD exists before restart
		getResp, err := http.Get(fmt.Sprintf("%s/api/crds", serverURL))
		require.NoError(t, err, "Failed to get CRDs")
		require.Equal(t, http.StatusOK, getResp.StatusCode)
		
		var crdsBeforeRestart []map[string]interface{}
		err = json.NewDecoder(getResp.Body).Decode(&crdsBeforeRestart)
		require.NoError(t, err, "Failed to decode CRDs response")
		getResp.Body.Close()
		
		crdFoundBefore := false
		for _, crd := range crdsBeforeRestart {
			if crd["name"] == crdName {
				crdFoundBefore = true
				break
			}
		}
		require.True(t, crdFoundBefore, "CRD should exist before restart")
		
		// Step 3: Restart server
		err = restartCNOCServerPersistence()
		require.NoError(t, err, "Failed to restart CNOC server")
		time.Sleep(3 * time.Second)
		
		// Step 4: Verify CRD persistence
		getAfterResp, err := http.Get(fmt.Sprintf("%s/api/crds", serverURL))
		require.NoError(t, err, "Failed to get CRDs after restart")
		require.Equal(t, http.StatusOK, getAfterResp.StatusCode)
		
		var crdsAfterRestart []map[string]interface{}
		err = json.NewDecoder(getAfterResp.Body).Decode(&crdsAfterRestart)
		require.NoError(t, err, "Failed to decode CRDs response after restart")
		getAfterResp.Body.Close()
		
		// FORGE EVIDENCE: This test MUST FAIL with mock services
		crdFoundAfter := false
		for _, crd := range crdsAfterRestart {
			if crd["name"] == crdName {
				crdFoundAfter = true
				break
			}
		}
		
		require.True(t, crdFoundAfter,
			"FORGE TDD FAILURE: CRD '%s' should persist after server restart. "+
				"CURRENT ISSUE: Mock services lose all data on restart",
			crdName)
	})
	
	t.Run("RepositoryConfigurationPersistsToPostgreSQL", func(t *testing.T) {
		// FORGE Evidence: Test repository persistence to PostgreSQL
		repoName := fmt.Sprintf("test-repo-%d", time.Now().Unix())
		
		// Step 1: Add repository via API
		repoPayload := map[string]interface{}{
			"name":        repoName,
			"url":         "https://github.com/test/test-repo.git",
			"branch":      "main",
			"description": "FORGE TDD test repository",
		}
		
		payloadBytes, err := json.Marshal(repoPayload)
		require.NoError(t, err, "Failed to marshal repository payload")
		
		addResp, err := http.Post(
			fmt.Sprintf("%s/api/repositories", serverURL),
			"application/json",
			bytes.NewBuffer(payloadBytes),
		)
		require.NoError(t, err, "Failed to add repository")
		require.Equal(t, http.StatusCreated, addResp.StatusCode,
			"Repository addition should return 201 Created")
		addResp.Body.Close()
		
		// Step 2: Verify repository count before restart
		countBeforeResp, err := http.Get(fmt.Sprintf("%s/api/repositories/count", serverURL))
		require.NoError(t, err, "Failed to get repository count")
		require.Equal(t, http.StatusOK, countBeforeResp.StatusCode)
		
		var countBefore map[string]int
		err = json.NewDecoder(countBeforeResp.Body).Decode(&countBefore)
		require.NoError(t, err, "Failed to decode repository count")
		countBeforeResp.Body.Close()
		
		require.Greater(t, countBefore["count"], 0, "Repository count should be > 0 before restart")
		
		// Step 3: Restart server
		err = restartCNOCServerPersistence()
		require.NoError(t, err, "Failed to restart CNOC server")
		time.Sleep(3 * time.Second)
		
		// Step 4: Verify repository count after restart
		countAfterResp, err := http.Get(fmt.Sprintf("%s/api/repositories/count", serverURL))
		require.NoError(t, err, "Failed to get repository count after restart")
		require.Equal(t, http.StatusOK, countAfterResp.StatusCode)
		
		var countAfter map[string]int
		err = json.NewDecoder(countAfterResp.Body).Decode(&countAfter)
		require.NoError(t, err, "Failed to decode repository count after restart")
		countAfterResp.Body.Close()
		
		// FORGE EVIDENCE: This test MUST FAIL - repository count should be 0 with mock services
		require.Equal(t, countBefore["count"], countAfter["count"],
			"FORGE TDD FAILURE: Repository count should persist after restart. "+
				"Before: %d, After: %d. CURRENT ISSUE: Mock services reset to empty state on restart",
			countBefore["count"], countAfter["count"])
	})
}

// Helper function to restart CNOC server for testing
func restartCNOCServerPersistence() error {
	// Find CNOC server process
	findCmd := exec.Command("pgrep", "-f", "cnoc-server")
	output, err := findCmd.Output()
	if err != nil {
		return fmt.Errorf("failed to find CNOC server process: %v", err)
	}
	
	if len(output) > 0 {
		// Kill existing process
		killCmd := exec.Command("pkill", "-f", "cnoc-server")
		err = killCmd.Run()
		if err != nil {
			return fmt.Errorf("failed to kill CNOC server: %v", err)
		}
		
		// Wait for process to terminate
		time.Sleep(2 * time.Second)
	}
	
	// Start new server process in background
	startCmd := exec.Command("./cnoc-server")
	startCmd.Dir = "/home/ubuntu/cc/cnoc"
	startCmd.Env = append(os.Environ(), "PORT=9000")
	
	err = startCmd.Start()
	if err != nil {
		return fmt.Errorf("failed to start CNOC server: %v", err)
	}
	
	// Wait for server to be ready
	time.Sleep(2 * time.Second)
	
	return nil
}