package integration

import (
	"context"
	"testing"
	"time"
	"reflect"

	"github.com/hedgehog/cnoc/internal/infrastructure/database"
	"github.com/hedgehog/cnoc/internal/api/rest/dto"
)

// TestRealGitOpsServiceIntegration tests that the system uses REAL GitOps services
// instead of mock services when database is available
//
// FORGE RED PHASE: This test MUST FAIL until real services are enabled
// Evidence requirement: Prove real services are instantiated, not mocks
func TestRealGitOpsServiceIntegration(t *testing.T) {
	ctx := context.Background()

	// Test 1: Database service factory should create real GitOps service
	t.Run("DatabaseServiceFactoryCreatesRealGitOpsService", func(t *testing.T) {
		// Create database service factory (this should work)
		dbFactory, err := database.NewServiceFactory()
		if err != nil {
			t.Skipf("Database not available for integration test: %v", err)
		}
		defer dbFactory.Close()

		// Get GitOps service from database factory
		gitOpsService := dbFactory.GetGitOpsRepositoryService()
		if gitOpsService == nil {
			t.Fatal("FORGE RED: GitOps service is nil from database factory")
		}

		// CRITICAL TEST: This service should NOT be a basic mock service
		// It should be a real implementation that uses database persistence
		serviceType := getServiceImplementationType(gitOpsService)
		
		// FORGE EVIDENCE: Verify this is NOT the mock implementation
		if serviceType == "basicGitOpsRepositoryService" || serviceType == "*basicGitOpsRepositoryService" {
			t.Errorf("FORGE RED FAILURE: Expected real GitOps service, got mock implementation: %s", serviceType)
			t.Errorf("EVIDENCE: Database factory still returns mock service instead of database-backed real service")
		}

		// For now, just verify we get some service (real implementation will be restored from archive)
		if serviceType == "" || serviceType == "nil" {
			t.Errorf("FORGE RED FAILURE: GitOps service is nil or empty: %s", serviceType)
		}
		
		// Evidence logging for debugging
		t.Logf("FORGE EVIDENCE: Current GitOps service type: %s", serviceType)
	})

	// Test 2: Real service should persist data (not just return mock data)
	t.Run("RealServicePersistsDataInDatabase", func(t *testing.T) {
		dbFactory, err := database.NewServiceFactory()
		if err != nil {
			t.Skipf("Database not available for integration test: %v", err)
		}
		defer dbFactory.Close()

		gitOpsService := dbFactory.GetGitOpsRepositoryService()
		
		// Create a repository with unique data
		uniqueName := "test-real-persistence-" + time.Now().Format("20060102150405")
		createReq := dto.CreateGitOpsRepositoryDTO{
			Name:               uniqueName,
			URL:                "https://github.com/test/real-persistence.git",
			Description:        "FORGE Integration Test - Real Persistence Validation",
			AuthenticationType: "token",
		}

		// Create repository
		createdRepo, err := gitOpsService.CreateRepository(ctx, createReq)
		if err != nil {
			t.Fatalf("FORGE RED: Failed to create repository: %v", err)
		}

		// CRITICAL TEST: Retrieve repository to verify it was persisted
		retrievedRepo, err := gitOpsService.GetRepository(ctx, createdRepo.ID)
		if err != nil {
			t.Errorf("FORGE RED FAILURE: Repository not persisted - retrieval failed: %v", err)
			t.Error("EVIDENCE: Real service should persist data and allow retrieval")
		}

		// Verify data matches what was created (not mock data)
		if retrievedRepo.Name != uniqueName {
			t.Errorf("FORGE RED FAILURE: Expected name %s, got %s", uniqueName, retrievedRepo.Name)
			t.Error("EVIDENCE: Retrieved data should match created data, not mock data")
		}

		if retrievedRepo.URL != createReq.URL {
			t.Errorf("FORGE RED FAILURE: Expected URL %s, got %s", createReq.URL, retrievedRepo.URL)
			t.Error("EVIDENCE: Retrieved data should match created data, not hardcoded mock URLs")
		}

		// Clean up - delete the test repository
		err = gitOpsService.DeleteRepository(ctx, createdRepo.ID)
		if err != nil {
			t.Logf("Warning: Failed to clean up test repository: %v", err)
		}
	})

	// Test 3: Service factory should NOT fall back to mock services when database is available
	t.Run("ServiceFactoryDoesNotFallBackToMocksWhenDatabaseAvailable", func(t *testing.T) {
		// Test database connectivity first
		db, err := database.NewDatabase()
		if err != nil {
			t.Skipf("Database not available for integration test: %v", err)
		}
		defer db.Close()

		// Verify database is actually working
		err = db.Ping()
		if err != nil {
			t.Skipf("Database not responsive for integration test: %v", err)
		}

		// Now test service factory behavior
		dbFactory, err := database.NewServiceFactory()
		if err != nil {
			t.Fatalf("FORGE RED: Database service factory creation failed despite working database: %v", err)
		}
		defer dbFactory.Close()

		// Get all services from factory
		configService := dbFactory.GetConfigurationService()
		fabricService := dbFactory.GetFabricService()
		gitOpsService := dbFactory.GetGitOpsRepositoryService()

		// FORGE EVIDENCE: None of these should be nil when database is available
		if configService == nil {
			t.Error("FORGE RED FAILURE: Configuration service is nil when database is available")
		}
		if fabricService == nil {
			t.Error("FORGE RED FAILURE: Fabric service is nil when database is available")
		}
		if gitOpsService == nil {
			t.Error("FORGE RED FAILURE: GitOps service is nil when database is available")
		}

		// FORGE EVIDENCE: Services should be real implementations, not mocks
		gitOpsType := getServiceImplementationType(gitOpsService)
		if gitOpsType == "basicGitOpsRepositoryService" || gitOpsType == "MockGitOpsService" {
			t.Errorf("FORGE RED FAILURE: GitOps service is mock (%s) despite database availability", gitOpsType)
			t.Error("EVIDENCE: Service factory should return real implementations when database is working")
		}
	})
}

// TestMainServiceFactoryConfiguration tests the main.go service factory configuration
// FORGE RED PHASE: This test exposes the architectural issue in main.go
func TestMainServiceFactoryConfiguration(t *testing.T) {
	ctx := context.Background()

	// Test the actual configuration logic from main.go lines 70-90
	t.Run("MainUsesRealServicesNotFallbackToMocks", func(t *testing.T) {
		// Simulate the exact logic from main.go
		dbServiceFactory, err := database.NewServiceFactory()
		if err != nil {
			t.Skipf("Database not available: %v", err)
		}
		defer dbServiceFactory.Close()

		// This is the critical configuration from main.go lines 86-90
		// web.NewServiceFactoryFromDatabaseServices should receive REAL services
		fabricService := dbServiceFactory.GetFabricService()
		gitOpsService := dbServiceFactory.GetGitOpsRepositoryService()

		// FORGE EVIDENCE: Verify these are not mock implementations
		if isBasicOrMockImplementation(gitOpsService) {
			t.Error("FORGE RED FAILURE: main.go service factory provides mock GitOps service to web handlers")
			t.Error("EVIDENCE: Lines 86-90 in main.go should wire real database-backed services, not mocks")
		}

		if isBasicOrMockImplementation(fabricService) {
			t.Error("FORGE RED FAILURE: main.go service factory provides mock fabric service to web handlers") 
			t.Error("EVIDENCE: Web handlers receive mock services instead of database-backed real services")
		}

		// Additional verification: Test that services actually work with persistence
		if gitOpsService != nil {
			// Try to list repositories - this should work with real implementation
			repos, err := gitOpsService.ListRepositories(ctx, 1, 10)
			if err != nil {
				t.Errorf("FORGE RED FAILURE: Real GitOps service list operation failed: %v", err)
				t.Error("EVIDENCE: Real service should support database operations")
			}

			// repos should not contain hardcoded mock data
			if repos != nil && len(repos.Items) > 0 {
				// Check if this looks like mock data vs real data
				for _, repo := range repos.Items {
					if repo.Name == "Mock Repository" || repo.URL == "https://github.com/mock/repo.git" {
						t.Error("FORGE RED FAILURE: Service returns hardcoded mock data instead of database data")
						t.Error("EVIDENCE: Real service should return data from database, not hardcoded mock responses")
					}
				}
			}
		}
	})
}

// Helper function to determine service implementation type
func getServiceImplementationType(service interface{}) string {
	if service == nil {
		return "nil"
	}
	
	// Get the actual type name using reflection
	return getTypeName(service)
}

// Helper function to check if service is a basic/mock implementation
func isBasicOrMockImplementation(service interface{}) bool {
	serviceType := getServiceImplementationType(service)
	mockTypes := []string{
		"basicGitOpsRepositoryService",
		"MockGitOpsService", 
		"mockGitOpsService",
		"BasicGitOpsRepositoryService",
	}
	
	for _, mockType := range mockTypes {
		if serviceType == mockType {
			return true
		}
	}
	return false
}

// Helper function to get actual type name using reflection
func getTypeName(obj interface{}) string {
	if obj == nil {
		return "nil"
	}
	// Use reflection to get the actual type name
	t := reflect.TypeOf(obj)
	if t == nil {
		return "nil"
	}
	return t.String()
}

// TestArchitectureFixEvidence provides evidence collection for the fix
func TestArchitectureFixEvidence(t *testing.T) {
	t.Run("EvidenceCollection", func(t *testing.T) {
		t.Log("=== FORGE EVIDENCE COLLECTION ===")
		t.Log("Issue: Mock services used instead of real GitOps services")
		t.Log("Root Cause: Database service factory creates mock implementations")
		t.Log("Expected Fix: Restore real GitOps service from archive/disabled-features/")
		t.Log("Verification: Service factory should instantiate database-backed services")
		t.Log("Quality Gate: All tests in this file should PASS after fix is implemented")
	})
}