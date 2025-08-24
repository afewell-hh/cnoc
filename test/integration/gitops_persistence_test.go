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

// TestGitOpsPersistence validates GitOps data persistence across service restarts
// FORGE TDD: RED PHASE - These tests MUST FAIL to prove current mock service usage
func TestGitOpsPersistence(t *testing.T) {
	serverURL := "http://localhost:9000"
	
	t.Run("FabricCreationWithFGDPersists", func(t *testing.T) {
		// FORGE Evidence: Test fabric creation with Fabric Generation Document persistence
		fabricName := fmt.Sprintf("gitops-fabric-%d", time.Now().Unix())
		
		// Step 1: Create fabric with FGD configuration
		fabricPayload := map[string]interface{}{
			"name":        fabricName,
			"description": "FORGE TDD GitOps fabric with FGD",
			"location":    "test-datacenter",
			"fgd_config": map[string]interface{}{
				"enabled":         true,
				"repository_url":  "https://github.com/test/test-fabric.git",
				"branch":          "main",
				"sync_interval":   "5m",
				"auto_sync":       true,
			},
		}
		
		payloadBytes, err := json.Marshal(fabricPayload)
		require.NoError(t, err, "Failed to marshal fabric with FGD payload")
		
		createResp, err := http.Post(
			fmt.Sprintf("%s/api/fabrics", serverURL),
			"application/json",
			bytes.NewBuffer(payloadBytes),
		)
		require.NoError(t, err, "Failed to create fabric with FGD")
		require.Equal(t, http.StatusCreated, createResp.StatusCode,
			"Fabric with FGD creation should return 201 Created")
		createResp.Body.Close()
		
		// Step 2: Verify FGD configuration exists
		fgdResp, err := http.Get(fmt.Sprintf("%s/api/fabrics/%s/fgd", serverURL, fabricName))
		require.NoError(t, err, "Failed to get FGD configuration")
		require.Equal(t, http.StatusOK, fgdResp.StatusCode)
		
		var fgdConfigBefore map[string]interface{}
		err = json.NewDecoder(fgdResp.Body).Decode(&fgdConfigBefore)
		require.NoError(t, err, "Failed to decode FGD configuration")
		fgdResp.Body.Close()
		
		require.True(t, fgdConfigBefore["enabled"].(bool), "FGD should be enabled")
		require.Equal(t, "https://github.com/test/test-fabric.git", 
			fgdConfigBefore["repository_url"], "FGD repository URL should match")
		
		// Step 3: Restart server to test persistence
		t.Log("Restarting CNOC server to test GitOps data persistence...")
		err = restartCNOCServer()
		require.NoError(t, err, "Failed to restart CNOC server")
		time.Sleep(3 * time.Second)
		
		// Step 4: Verify FGD configuration persists after restart
		fgdAfterResp, err := http.Get(fmt.Sprintf("%s/api/fabrics/%s/fgd", serverURL, fabricName))
		
		// FORGE EVIDENCE: This test MUST FAIL with mock services - fabric won't exist after restart
		require.NoError(t, err, "Failed to get FGD configuration after restart")
		require.Equal(t, http.StatusOK, fgdAfterResp.StatusCode,
			"FORGE TDD FAILURE: FGD configuration should persist after restart. "+
				"CURRENT ISSUE: Mock services lose all fabric data on restart")
		
		var fgdConfigAfter map[string]interface{}
		err = json.NewDecoder(fgdAfterResp.Body).Decode(&fgdConfigAfter)
		require.NoError(t, err, "Failed to decode FGD configuration after restart")
		fgdAfterResp.Body.Close()
		
		require.Equal(t, fgdConfigBefore["enabled"], fgdConfigAfter["enabled"],
			"FORGE TDD FAILURE: FGD enabled status should persist")
		require.Equal(t, fgdConfigBefore["repository_url"], fgdConfigAfter["repository_url"],
			"FORGE TDD FAILURE: FGD repository URL should persist")
	})
	
	t.Run("GitOpsSyncResultsPersist", func(t *testing.T) {
		// FORGE Evidence: Test GitOps sync results persistence to database
		fabricName := fmt.Sprintf("sync-fabric-%d", time.Now().Unix())
		
		// Step 1: Create fabric and trigger GitOps sync
		fabricPayload := map[string]interface{}{
			"name":        fabricName,
			"description": "FORGE TDD fabric for sync testing",
			"location":    "test-datacenter",
		}
		
		payloadBytes, err := json.Marshal(fabricPayload)
		require.NoError(t, err, "Failed to marshal sync fabric payload")
		
		createResp, err := http.Post(
			fmt.Sprintf("%s/api/fabrics", serverURL),
			"application/json",
			bytes.NewBuffer(payloadBytes),
		)
		require.NoError(t, err, "Failed to create sync fabric")
		require.Equal(t, http.StatusCreated, createResp.StatusCode)
		createResp.Body.Close()
		
		// Step 2: Trigger GitOps sync operation
		syncPayload := map[string]interface{}{
			"force_sync": true,
			"dry_run":    false,
		}
		
		syncBytes, err := json.Marshal(syncPayload)
		require.NoError(t, err, "Failed to marshal sync payload")
		
		syncResp, err := http.Post(
			fmt.Sprintf("%s/api/fabrics/%s/sync", serverURL, fabricName),
			"application/json",
			bytes.NewBuffer(syncBytes),
		)
		require.NoError(t, err, "Failed to trigger GitOps sync")
		require.Equal(t, http.StatusOK, syncResp.StatusCode)
		syncResp.Body.Close()
		
		// Wait for sync operation to complete
		time.Sleep(2 * time.Second)
		
		// Step 3: Get sync history before restart
		historyResp, err := http.Get(fmt.Sprintf("%s/api/fabrics/%s/sync/history", serverURL, fabricName))
		require.NoError(t, err, "Failed to get sync history")
		require.Equal(t, http.StatusOK, historyResp.StatusCode)
		
		var syncHistoryBefore []map[string]interface{}
		err = json.NewDecoder(historyResp.Body).Decode(&syncHistoryBefore)
		require.NoError(t, err, "Failed to decode sync history")
		historyResp.Body.Close()
		
		require.Greater(t, len(syncHistoryBefore), 0, "Sync history should exist before restart")
		
		// Step 4: Restart server
		err = restartCNOCServer()
		require.NoError(t, err, "Failed to restart CNOC server")
		time.Sleep(3 * time.Second)
		
		// Step 5: Verify sync history persists
		historyAfterResp, err := http.Get(fmt.Sprintf("%s/api/fabrics/%s/sync/history", serverURL, fabricName))
		
		// FORGE EVIDENCE: This test MUST FAIL - sync history should be lost with mock services
		require.NoError(t, err, "Failed to get sync history after restart")
		require.Equal(t, http.StatusOK, historyAfterResp.StatusCode,
			"FORGE TDD FAILURE: Sync history API should be available after restart. "+
				"CURRENT ISSUE: Fabric doesn't exist after restart with mock services")
		
		var syncHistoryAfter []map[string]interface{}
		err = json.NewDecoder(historyAfterResp.Body).Decode(&syncHistoryAfter)
		require.NoError(t, err, "Failed to decode sync history after restart")
		historyAfterResp.Body.Close()
		
		require.Equal(t, len(syncHistoryBefore), len(syncHistoryAfter),
			"FORGE TDD FAILURE: Sync history count should persist. "+
				"Before: %d, After: %d. CURRENT ISSUE: Mock services lose sync data on restart",
			len(syncHistoryBefore), len(syncHistoryAfter))
	})
	
	t.Run("RepositoryConfigurationsSurviveRestart", func(t *testing.T) {
		// FORGE Evidence: Test repository configurations survive service restarts
		repoName := fmt.Sprintf("gitops-repo-%d", time.Now().Unix())
		
		// Step 1: Add repository with GitOps configuration
		repoPayload := map[string]interface{}{
			"name":        repoName,
			"url":         "https://github.com/test/gitops-repo.git",
			"branch":      "main",
			"description": "FORGE TDD GitOps repository",
			"gitops_config": map[string]interface{}{
				"auto_sync":      true,
				"sync_interval":  "10m",
				"path":           "manifests/",
				"target_cluster": "default",
				"namespace":      "gitops-test",
			},
		}
		
		payloadBytes, err := json.Marshal(repoPayload)
		require.NoError(t, err, "Failed to marshal GitOps repository payload")
		
		addResp, err := http.Post(
			fmt.Sprintf("%s/api/repositories", serverURL),
			"application/json",
			bytes.NewBuffer(payloadBytes),
		)
		require.NoError(t, err, "Failed to add GitOps repository")
		require.Equal(t, http.StatusCreated, addResp.StatusCode)
		addResp.Body.Close()
		
		// Step 2: Verify repository GitOps configuration
		configResp, err := http.Get(fmt.Sprintf("%s/api/repositories/%s/gitops", serverURL, repoName))
		require.NoError(t, err, "Failed to get repository GitOps config")
		require.Equal(t, http.StatusOK, configResp.StatusCode)
		
		var gitopsConfigBefore map[string]interface{}
		err = json.NewDecoder(configResp.Body).Decode(&gitopsConfigBefore)
		require.NoError(t, err, "Failed to decode GitOps configuration")
		configResp.Body.Close()
		
		require.True(t, gitopsConfigBefore["auto_sync"].(bool), "Auto sync should be enabled")
		require.Equal(t, "10m", gitopsConfigBefore["sync_interval"], "Sync interval should match")
		require.Equal(t, "manifests/", gitopsConfigBefore["path"], "Path should match")
		
		// Step 3: Restart server
		err = restartCNOCServer()
		require.NoError(t, err, "Failed to restart CNOC server")
		time.Sleep(3 * time.Second)
		
		// Step 4: Verify GitOps configuration survives restart
		configAfterResp, err := http.Get(fmt.Sprintf("%s/api/repositories/%s/gitops", serverURL, repoName))
		
		// FORGE EVIDENCE: This test MUST FAIL - repository won't exist after restart
		require.NoError(t, err, "Failed to get repository GitOps config after restart")
		require.Equal(t, http.StatusOK, configAfterResp.StatusCode,
			"FORGE TDD FAILURE: Repository GitOps configuration should survive restart. "+
				"CURRENT ISSUE: Mock services lose all repository data on restart")
		
		var gitopsConfigAfter map[string]interface{}
		err = json.NewDecoder(configAfterResp.Body).Decode(&gitopsConfigAfter)
		require.NoError(t, err, "Failed to decode GitOps configuration after restart")
		configAfterResp.Body.Close()
		
		require.Equal(t, gitopsConfigBefore["auto_sync"], gitopsConfigAfter["auto_sync"],
			"FORGE TDD FAILURE: Auto sync setting should persist")
		require.Equal(t, gitopsConfigBefore["sync_interval"], gitopsConfigAfter["sync_interval"],
			"FORGE TDD FAILURE: Sync interval should persist")
		require.Equal(t, gitopsConfigBefore["path"], gitopsConfigAfter["path"],
			"FORGE TDD FAILURE: GitOps path should persist")
	})
	
	t.Run("ArgocdApplicationsPersistToDatabase", func(t *testing.T) {
		// FORGE Evidence: Test ArgoCD application definitions persist to PostgreSQL
		appName := fmt.Sprintf("test-app-%d", time.Now().Unix())
		
		// Step 1: Create ArgoCD application via API
		appPayload := map[string]interface{}{
			"name":      appName,
			"namespace": "argocd",
			"project":   "default",
			"source": map[string]interface{}{
				"repoURL":        "https://github.com/test/test-app.git",
				"targetRevision": "HEAD",
				"path":           "k8s/",
			},
			"destination": map[string]interface{}{
				"server":    "https://kubernetes.default.svc",
				"namespace": "default",
			},
			"syncPolicy": map[string]interface{}{
				"automated": map[string]interface{}{
					"prune":    true,
					"selfHeal": true,
				},
			},
		}
		
		payloadBytes, err := json.Marshal(appPayload)
		require.NoError(t, err, "Failed to marshal ArgoCD application payload")
		
		createResp, err := http.Post(
			fmt.Sprintf("%s/api/argocd/applications", serverURL),
			"application/json",
			bytes.NewBuffer(payloadBytes),
		)
		require.NoError(t, err, "Failed to create ArgoCD application")
		require.Equal(t, http.StatusCreated, createResp.StatusCode)
		createResp.Body.Close()
		
		// Step 2: Verify application count before restart
		listResp, err := http.Get(fmt.Sprintf("%s/api/argocd/applications", serverURL))
		require.NoError(t, err, "Failed to list ArgoCD applications")
		require.Equal(t, http.StatusOK, listResp.StatusCode)
		
		var appsBefore []map[string]interface{}
		err = json.NewDecoder(listResp.Body).Decode(&appsBefore)
		require.NoError(t, err, "Failed to decode applications list")
		listResp.Body.Close()
		
		appsCountBefore := len(appsBefore)
		require.Greater(t, appsCountBefore, 0, "ArgoCD applications should exist before restart")
		
		// Step 3: Restart server
		err = restartCNOCServer()
		require.NoError(t, err, "Failed to restart CNOC server")
		time.Sleep(3 * time.Second)
		
		// Step 4: Verify applications persist
		listAfterResp, err := http.Get(fmt.Sprintf("%s/api/argocd/applications", serverURL))
		require.NoError(t, err, "Failed to list ArgoCD applications after restart")
		require.Equal(t, http.StatusOK, listAfterResp.StatusCode)
		
		var appsAfter []map[string]interface{}
		err = json.NewDecoder(listAfterResp.Body).Decode(&appsAfter)
		require.NoError(t, err, "Failed to decode applications list after restart")
		listAfterResp.Body.Close()
		
		appsCountAfter := len(appsAfter)
		
		// FORGE EVIDENCE: This test MUST FAIL - application count should be 0 with mock services
		require.Equal(t, appsCountBefore, appsCountAfter,
			"FORGE TDD FAILURE: ArgoCD application count should persist. "+
				"Before: %d, After: %d. CURRENT ISSUE: Mock services reset application store on restart",
			appsCountBefore, appsCountAfter)
	})
}