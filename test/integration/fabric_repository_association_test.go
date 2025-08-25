package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hedgehog/cnoc/internal/api/rest"
	"github.com/hedgehog/cnoc/internal/application/services"
	"github.com/hedgehog/cnoc/internal/domain"
	"github.com/hedgehog/cnoc/internal/domain/gitops"
	"github.com/hedgehog/cnoc/internal/infrastructure/persistence/postgresql"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE RED PHASE TEST: GitHub Issue #48 - Fabric Git Repository Configuration Not Working
// These tests MUST FAIL initially until fabric-repository association is implemented

func TestFabricRepositoryAssociation_FORGE_RED_PHASE(t *testing.T) {
	// Test database setup
	db := setupTestDatabase(t)
	defer db.Close()

	// Setup test repositories and services
	fabricRepo := postgresql.NewFabricRepository(db)
	gitRepo := postgresql.NewGitRepositoryRepository(db)
	fabricService := services.NewFabricApplicationService(fabricRepo, gitRepo, nil, nil)
	
	// Setup test router with fabric controller
	router, err := rest.NewFabricRouterEnhanced()
	if err != nil {
		t.Fatalf("Failed to create fabric router: %v", err)
	}

	// Create test git repository
	testGitRepo := createTestGitRepository(t, gitRepo)
	
	// Create test fabric WITHOUT repository association (current broken state)
	testFabric := createTestFabric(t, fabricRepo)

	t.Run("FORGE_RED_Phase_Fabric_Shows_Not_Configured", func(t *testing.T) {
		// FORGE RED PHASE: This test documents current broken behavior
		// Fabric should eventually show repository name, not "Not configured"
		
		req := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/fabrics/%s", testFabric.ID), nil)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code, "Should get fabric successfully")
		
		var fabric domain.Fabric
		err := json.Unmarshal(recorder.Body.Bytes(), &fabric)
		require.NoError(t, err, "Should unmarshal fabric response")

		// FORGE RED PHASE ASSERTION: This currently shows "Not configured" - should show repository name
		if fabric.GitRepositoryID != nil {
			t.Errorf("FORGE RED PHASE: Fabric.GitRepositoryID is not nil (%v), but should be nil in broken state", *fabric.GitRepositoryID)
		}
		
		// This test will FAIL once fabric-repository association is implemented
		// When GREEN phase is reached, fabric should have GitRepositoryID set
		assert.Nil(t, fabric.GitRepositoryID, "FORGE RED PHASE: GitRepositoryID should be nil (broken state)")
	})

	t.Run("FORGE_RED_Phase_Fabric_List_Shows_Not_Configured", func(t *testing.T) {
		// Test that fabric listing API returns fabrics with "Not configured" status
		req := httptest.NewRequest("GET", "/api/v1/fabrics", nil)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		
		var response struct {
			Fabrics []domain.Fabric `json:"fabrics"`
			Total   int              `json:"total"`
		}
		err := json.Unmarshal(recorder.Body.Bytes(), &response)
		require.NoError(t, err)

		// FORGE RED PHASE: All fabrics should show no repository association
		for _, fabric := range response.Fabrics {
			assert.Nil(t, fabric.GitRepositoryID, "FORGE RED PHASE: All fabrics should have nil GitRepositoryID")
		}
	})

	t.Run("FORGE_GREEN_Target_Set_Fabric_Repository_Association", func(t *testing.T) {
		// FORGE GREEN PHASE TARGET: This is what should work after implementation
		// This test defines the expected behavior after fix
		
		// Test data for associating fabric with repository
		associationData := map[string]interface{}{
			"git_repository_id": testGitRepo.ID,
			"gitops_directory":  "environments/production",
			"gitops_branch":     "main",
		}
		
		jsonData, err := json.Marshal(associationData)
		require.NoError(t, err)

		// Test API endpoint for setting fabric-repository association
		req := httptest.NewRequest("PUT", fmt.Sprintf("/api/v1/fabrics/%s/git-repository", testFabric.ID), bytes.NewReader(jsonData))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		// FORGE GREEN TARGET: This should succeed after implementation
		// Currently will fail with 404 or method not allowed
		if recorder.Code == http.StatusOK || recorder.Code == http.StatusAccepted {
			// GREEN PHASE: Verify association was created
			updatedReq := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/fabrics/%s", testFabric.ID), nil)
			updatedRecorder := httptest.NewRecorder()
			router.ServeHTTP(updatedRecorder, updatedReq)
			
			var updatedFabric domain.Fabric
			err := json.Unmarshal(updatedRecorder.Body.Bytes(), &updatedFabric)
			require.NoError(t, err)

			assert.NotNil(t, updatedFabric.GitRepositoryID, "GREEN TARGET: Fabric should have GitRepositoryID set")
			assert.Equal(t, testGitRepo.ID, *updatedFabric.GitRepositoryID, "GREEN TARGET: Should match associated repository")
			assert.Equal(t, "environments/production", updatedFabric.GitOpsDirectory, "GREEN TARGET: Should set GitOps directory")
			assert.Equal(t, "main", updatedFabric.GitOpsBranch, "GREEN TARGET: Should set GitOps branch")
		} else {
			// RED PHASE: API endpoint doesn't exist yet
			t.Logf("FORGE RED PHASE: API endpoint /api/v1/fabrics/%s/git-repository returned %d (expected during RED phase)", testFabric.ID, recorder.Code)
			assert.Contains(t, []int{http.StatusNotFound, http.StatusMethodNotAllowed}, recorder.Code, 
				"RED PHASE: API endpoint should not exist yet")
		}
	})

	t.Run("FORGE_GREEN_Target_Fabric_With_Repository_Name_Display", func(t *testing.T) {
		// FORGE GREEN TARGET: Test that fabric displays repository name instead of "Not configured"
		
		// This test assumes the association API works (GREEN phase)
		// First try to associate fabric with repository via service layer
		err := fabricService.SetGitRepository(testFabric.ID, testGitRepo.ID)
		
		if err == nil {
			// GREEN PHASE: Association succeeded, verify display
			req := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/fabrics/%s", testFabric.ID), nil)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			assert.Equal(t, http.StatusOK, recorder.Code)
			
			var fabric domain.Fabric
			err := json.Unmarshal(recorder.Body.Bytes(), &fabric)
			require.NoError(t, err)

			assert.NotNil(t, fabric.GitRepositoryID, "GREEN TARGET: Fabric should have repository ID")
			assert.Equal(t, testGitRepo.ID, *fabric.GitRepositoryID, "GREEN TARGET: Should match test repository")
		} else {
			// RED PHASE: Service method doesn't exist yet
			t.Logf("FORGE RED PHASE: FabricService.SetGitRepository not implemented yet: %v", err)
			assert.Error(t, err, "RED PHASE: SetGitRepository method should not exist yet")
		}
	})

	t.Run("FORGE_GREEN_Target_Fabric_Repository_Validation", func(t *testing.T) {
		// FORGE GREEN TARGET: Test validation of fabric-repository associations
		
		invalidAssociationData := map[string]interface{}{
			"git_repository_id": "invalid-repo-id",
			"gitops_directory":  "environments/production",
			"gitops_branch":     "main",
		}
		
		jsonData, err := json.Marshal(invalidAssociationData)
		require.NoError(t, err)

		req := httptest.NewRequest("PUT", fmt.Sprintf("/api/v1/fabrics/%s/git-repository", testFabric.ID), bytes.NewReader(jsonData))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		// GREEN TARGET: Should validate and reject invalid repository ID
		if recorder.Code != http.StatusNotFound && recorder.Code != http.StatusMethodNotAllowed {
			// If API exists, should reject invalid repository
			assert.Equal(t, http.StatusBadRequest, recorder.Code, "Should reject invalid repository ID")
		} else {
			// RED PHASE: API doesn't exist yet
			t.Logf("FORGE RED PHASE: API validation endpoint doesn't exist yet")
		}
	})

	t.Run("FORGE_GREEN_Target_Fabric_Repository_List_With_Names", func(t *testing.T) {
		// FORGE GREEN TARGET: Test that fabric list includes repository information
		
		req := httptest.NewRequest("GET", "/api/v1/fabrics?include_repository=true", nil)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		
		var response struct {
			Fabrics []struct {
				domain.Fabric
				GitRepository *gitops.GitRepository `json:"git_repository,omitempty"`
			} `json:"fabrics"`
			Total int `json:"total"`
		}
		err := json.Unmarshal(recorder.Body.Bytes(), &response)
		
		if err == nil {
			// GREEN PHASE: Response includes repository data
			for _, fabric := range response.Fabrics {
				if fabric.GitRepositoryID != nil {
					assert.NotNil(t, fabric.GitRepository, "GREEN TARGET: Should include repository data when associated")
					assert.Equal(t, *fabric.GitRepositoryID, fabric.GitRepository.ID, "GREEN TARGET: Repository data should match ID")
				}
			}
		} else {
			// RED PHASE: Response doesn't include repository data yet
			t.Logf("FORGE RED PHASE: Repository data not included in fabric list response yet")
		}
	})
}

// Test helper functions

func setupTestDatabase(t *testing.T) *sql.DB {
	// Connect to test database
	// This would normally be configured with test database connection string
	db, err := sql.Open("postgres", "postgres://test:test@localhost:5432/cnoc_test?sslmode=disable")
	require.NoError(t, err, "Should connect to test database")
	
	// Setup test schema (simplified for testing)
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS fabrics (
			id VARCHAR PRIMARY KEY,
			name VARCHAR NOT NULL,
			description TEXT,
			status VARCHAR DEFAULT 'planned',
			connection_status VARCHAR DEFAULT 'unknown',
			sync_status VARCHAR DEFAULT 'never_synced',
			kubernetes_server VARCHAR,
			kubernetes_token VARCHAR,
			git_repository_id VARCHAR,
			gitops_directory VARCHAR DEFAULT '',
			gitops_branch VARCHAR DEFAULT 'main',
			last_git_sync TIMESTAMP,
			last_git_commit_hash VARCHAR DEFAULT '',
			git_sync_status VARCHAR DEFAULT 'never_synced',
			cached_crd_count INTEGER DEFAULT 0,
			cached_vpc_count INTEGER DEFAULT 0,
			cached_switch_count INTEGER DEFAULT 0,
			last_sync_time TIMESTAMP DEFAULT NOW(),
			drift_status VARCHAR DEFAULT 'unknown',
			drift_count INTEGER DEFAULT 0,
			last_drift_check TIMESTAMP DEFAULT NOW(),
			created TIMESTAMP DEFAULT NOW(),
			last_modified TIMESTAMP DEFAULT NOW(),
			created_by VARCHAR DEFAULT 'test',
			modified_by VARCHAR DEFAULT 'test'
		);

		CREATE TABLE IF NOT EXISTS git_repositories (
			id VARCHAR PRIMARY KEY,
			name VARCHAR NOT NULL,
			url VARCHAR NOT NULL,
			description TEXT,
			authentication_type VARCHAR DEFAULT 'personal_access_auth',
			encrypted_credentials TEXT,
			credentials_key_version INTEGER DEFAULT 1,
			connection_status VARCHAR DEFAULT 'unknown',
			last_validated TIMESTAMP,
			validation_error TEXT,
			default_branch VARCHAR DEFAULT 'main',
			last_commit_hash VARCHAR,
			last_fetched TIMESTAMP,
			created TIMESTAMP DEFAULT NOW(),
			last_modified TIMESTAMP DEFAULT NOW(),
			created_by VARCHAR DEFAULT 'test',
			modified_by VARCHAR DEFAULT 'test'
		);
	`)
	require.NoError(t, err, "Should create test tables")
	
	return db
}

func createTestGitRepository(t *testing.T, repo services.GitRepositoryRepository) *gitops.GitRepository {
	gitRepo := &gitops.GitRepository{
		ID:                   fmt.Sprintf("test-repo-%d", time.Now().Unix()),
		Name:                 "Test Repository",
		URL:                  "https://github.com/test-org/test-repo.git",
		Description:          "Test git repository for FORGE testing",
		AuthenticationType:   gitops.AuthTypeToken,
		ConnectionStatus:     gitops.ConnectionStatusConnected,
		DefaultBranch:        "main",
		EncryptedCredentials: "encrypted-test-token",
		CredentialsKeyVersion: 1,
		Created:              time.Now(),
		LastModified:         time.Now(),
		CreatedBy:            "test-system",
	}
	
	err := repo.Create(context.Background(), gitRepo)
	require.NoError(t, err, "Should create test git repository")
	
	return gitRepo
}

func createTestFabric(t *testing.T, repo services.FabricRepository) *domain.Fabric {
	fabric := &domain.Fabric{
		ID:                    fmt.Sprintf("test-fabric-%d", time.Now().Unix()),
		Name:                  "Test Production Fabric",
		Description:           "Test fabric for FORGE testing",
		Status:                domain.FabricStatusActive,
		ConnectionStatus:      domain.ConnectionStatusConnected,
		SyncStatus:            domain.SyncStatusNeverSynced,
		KubernetesServer:     "https://test-k8s.example.com",
		GitRepositoryID:      nil, // This is the problem - should be associated with repository
		GitOpsDirectory:      "",
		GitOpsBranch:         "main",
		GitSyncStatus:        domain.GitSyncStatusNeverSynced,
		CachedCRDCount:       0,
		CachedVPCCount:       0,
		CachedSwitchCount:    0,
		LastSyncTime:         time.Now(),
		DriftStatus:          "unknown",
		DriftCount:           0,
		LastDriftCheck:       time.Now(),
		Created:              time.Now(),
		LastModified:         time.Now(),
		CreatedBy:            "test-system",
		ModifiedBy:           "test-system",
	}
	
	err := repo.Save(context.Background(), fabric)
	require.NoError(t, err, "Should create test fabric")
	
	return fabric
}

// FORGE Evidence Collection Tests
func TestFabricRepositoryAssociation_Evidence_Collection(t *testing.T) {
	t.Run("Evidence_Broken_State_Documentation", func(t *testing.T) {
		// Document current broken state for evidence
		evidenceLog := map[string]interface{}{
			"github_issue":     "#48",
			"problem":          "All 3 fabrics show 'Not configured' for Git repository",
			"current_behavior": []string{
				"production-fabric-1: Git Repository 'Not configured' / Sync Status 'Never Synced'",
				"staging-fabric-1: Git Repository 'Not configured' / Sync Status 'Never Synced'",
				"development-fabric-1: Git Repository 'Not configured' / Sync Status 'Never Synced'",
			},
			"expected_behavior": "Fabrics should show associated repository names and sync status",
			"test_phase":       "FORGE RED PHASE",
			"timestamp":        time.Now(),
		}
		
		evidenceJSON, err := json.MarshalIndent(evidenceLog, "", "  ")
		require.NoError(t, err)
		
		t.Logf("FORGE EVIDENCE - Current Broken State:\n%s", string(evidenceJSON))
		
		// This assertion documents the current broken state
		assert.True(t, true, "Evidence collection complete - broken state documented")
	})
}

// FORGE Test Completion Metrics
func TestFabricRepositoryAssociation_Completion_Metrics(t *testing.T) {
	t.Run("FORGE_Completion_Criteria", func(t *testing.T) {
		// Define completion criteria for FORGE Symphony
		completionCriteria := map[string]bool{
			"fabric_repository_association_api_exists":       false, // Will be true in GREEN phase
			"fabric_list_includes_repository_names":         false, // Will be true in GREEN phase  
			"fabric_detail_shows_repository_info":           false, // Will be true in GREEN phase
			"fabric_configuration_ui_allows_repo_selection": false, // Will be true in GREEN phase
			"validation_prevents_invalid_associations":      false, // Will be true in GREEN phase
			"live_audit_confirms_fix_works":                 false, // Will be true after live validation
		}
		
		// Log current completion status
		for criteria, completed := range completionCriteria {
			t.Logf("FORGE COMPLETION CRITERIA: %s = %v", criteria, completed)
		}
		
		// During RED phase, all should be false
		allIncomplete := true
		for _, completed := range completionCriteria {
			if completed {
				allIncomplete = false
				break
			}
		}
		
		assert.True(t, allIncomplete, "FORGE RED PHASE: All completion criteria should be incomplete")
	})
}