package web

import (
	"context"
	"testing"
	"time"

	"github.com/hedgehog/cnoc/internal/api/rest/dto"
	"github.com/hedgehog/cnoc/internal/infrastructure/database"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRepositoryDataConsistencyFix validates the critical repository data consistency issue fix
// FORGE Test-Driven Implementation: Tests MUST validate the exact problem and solution
func TestRepositoryDataConsistencyFix(t *testing.T) {
	ctx := context.Background()

	// Test Setup: Create service factory to test the actual service layer
	serviceFactory, err := database.NewServiceFactory()
	require.NoError(t, err, "Failed to create service factory")
	defer serviceFactory.Close()

	// Test Case 1: Validate ListRepositories returns populated data (not empty)
	t.Run("ListRepositories_Returns_Populated_Data", func(t *testing.T) {
		gitOpsService := serviceFactory.GetGitOpsRepositoryService()
		
		// Execute the method that was returning empty data
		result, err := gitOpsService.ListRepositories(ctx, 1, 10)
		
		// Assertions: The critical fix - must not be empty
		require.NoError(t, err, "ListRepositories should not error")
		assert.NotNil(t, result, "Result should not be nil")
		assert.NotEmpty(t, result.Items, "CRITICAL: Items must not be empty - this was the bug")
		assert.Greater(t, result.TotalCount, 0, "CRITICAL: TotalCount must be greater than 0 - this was the bug")
		
		// Business rule validation: TotalCount must match actual items
		assert.Equal(t, len(result.Items), result.TotalCount, "TotalCount must match actual number of items")
		
		// Validate the GitOps Test Repository is present (as specified in requirements)
		foundGitOpsTestRepo := false
		for _, item := range result.Items {
			if item.Name == "GitOps Test Environment" || 
			   item.URL == "git@github.com:afewell-hh/gitops-test-1.git" ||
			   item.URL == "https://github.com/afewell-hh/gitops-test-1.git" {
				foundGitOpsTestRepo = true
				break
			}
		}
		assert.True(t, foundGitOpsTestRepo, "GitOps Test Repository must be present in the list")
	})

	// Test Case 2: Validate API stats and UI use same data source
	t.Run("API_Stats_And_UI_Data_Consistency", func(t *testing.T) {
		// Create web handler with proper constructor (skip metrics to avoid nil pointer issues in tests)
		var metricsCollector *monitoring.MetricsCollector = nil
		webServiceFactory := web.NewServiceFactoryFromDatabaseServices(
			serviceFactory.GetConfigurationService(),
			serviceFactory.GetFabricService(),
			serviceFactory.GetGitOpsRepositoryService(),
		)
		webHandler, err := web.NewWebHandlerWithServiceFactory(metricsCollector, webServiceFactory)
		require.NoError(t, err)
		
		// Get mock repositories (used by API stats)
		mockRepos := webHandler.GetMockRepositoriesForTesting()
		
		// Get service repositories (used by UI)
		gitOpsService := serviceFactory.GetGitOpsRepositoryService()
		serviceResult, err := gitOpsService.ListRepositories(ctx, 1, 10)
		require.NoError(t, err)
		
		// Critical assertion: Counts must match
		assert.Equal(t, len(mockRepos), serviceResult.TotalCount, 
			"CRITICAL: API stats count and UI repository count must match")
		assert.Equal(t, len(mockRepos), len(serviceResult.Items), 
			"CRITICAL: API stats count and UI repository items count must match")
	})

	// Test Case 3: Validate specific repository data structure consistency
	t.Run("Repository_Data_Structure_Consistency", func(t *testing.T) {
		gitOpsService := serviceFactory.GetGitOpsRepositoryService()
		result, err := gitOpsService.ListRepositories(ctx, 1, 10)
		require.NoError(t, err)
		require.NotEmpty(t, result.Items)

		// Validate each repository has required fields
		for _, repo := range result.Items {
			assert.NotEmpty(t, repo.ID, "Repository ID must not be empty")
			assert.NotEmpty(t, repo.Name, "Repository Name must not be empty")
			assert.NotEmpty(t, repo.URL, "Repository URL must not be empty")
			assert.NotEmpty(t, repo.AuthenticationType, "Repository AuthenticationType must not be empty")
			assert.NotEmpty(t, repo.ConnectionStatus, "Repository ConnectionStatus must not be empty")
			
			// Validate timestamps are set
			assert.False(t, repo.CreatedAt.IsZero(), "CreatedAt must be set")
			assert.False(t, repo.UpdatedAt.IsZero(), "UpdatedAt must be set")
		}
	})

	// Test Case 4: Validate GitOps Test Repository specific requirements
	t.Run("GitOps_Test_Repository_Requirements", func(t *testing.T) {
		gitOpsService := serviceFactory.GetGitOpsRepositoryService()
		result, err := gitOpsService.ListRepositories(ctx, 1, 10)
		require.NoError(t, err)
		require.NotEmpty(t, result.Items)

		// Find the GitOps Test Repository
		var gitOpsTestRepo *dto.GitOpsRepositoryDTO
		for i, repo := range result.Items {
			if repo.Name == "GitOps Test Environment" || 
			   repo.URL == "git@github.com:afewell-hh/gitops-test-1.git" ||
			   repo.URL == "https://github.com/afewell-hh/gitops-test-1.git" {
				gitOpsTestRepo = &result.Items[i]
				break
			}
		}

		require.NotNil(t, gitOpsTestRepo, "GitOps Test Repository must be present")
		
		// Validate specific requirements for GitOps Test Repository
		assert.Contains(t, gitOpsTestRepo.URL, "gitops-test-1", "URL must reference gitops-test-1 repository")
		assert.Equal(t, "connected", gitOpsTestRepo.ConnectionStatus, "GitOps Test Repository should be connected")
		assert.NotEmpty(t, gitOpsTestRepo.Description, "GitOps Test Repository should have description")
	})

	// Test Case 5: Performance and pagination validation
	t.Run("Pagination_And_Performance_Validation", func(t *testing.T) {
		gitOpsService := serviceFactory.GetGitOpsRepositoryService()
		
		// Test pagination parameters are respected
		result1, err := gitOpsService.ListRepositories(ctx, 1, 2)
		require.NoError(t, err)
		assert.Equal(t, 1, result1.Page, "Page parameter should be respected")
		assert.Equal(t, 2, result1.PageSize, "PageSize parameter should be respected")
		
		// Test performance (should complete within reasonable time)
		start := time.Now()
		_, err = gitOpsService.ListRepositories(ctx, 1, 10)
		duration := time.Since(start)
		
		require.NoError(t, err)
		assert.Less(t, duration, 100*time.Millisecond, "Repository listing should be fast")
	})
}

// TestRepositoryServiceImplementationQuality validates implementation quality
func TestRepositoryServiceImplementationQuality(t *testing.T) {
	ctx := context.Background()
	
	serviceFactory, err := database.NewServiceFactory()
	require.NoError(t, err)
	defer serviceFactory.Close()
	
	gitOpsService := serviceFactory.GetGitOpsRepositoryService()

	// Test concurrent access safety
	t.Run("Concurrent_Access_Safety", func(t *testing.T) {
		const numGoroutines = 10
		results := make(chan *dto.GitOpsRepositoryListDTO, numGoroutines)
		errors := make(chan error, numGoroutines)

		// Launch concurrent requests
		for i := 0; i < numGoroutines; i++ {
			go func() {
				result, err := gitOpsService.ListRepositories(ctx, 1, 10)
				if err != nil {
					errors <- err
					return
				}
				results <- result
			}()
		}

		// Collect results
		for i := 0; i < numGoroutines; i++ {
			select {
			case result := <-results:
				assert.NotNil(t, result)
				assert.NotEmpty(t, result.Items)
				assert.Greater(t, result.TotalCount, 0)
			case err := <-errors:
				t.Fatalf("Concurrent access failed: %v", err)
			case <-time.After(5 * time.Second):
				t.Fatal("Timeout waiting for concurrent requests")
			}
		}
	})
}

// TestDataConsistencyBetweenLayers validates consistency between web and service layers
func TestDataConsistencyBetweenLayers(t *testing.T) {
	serviceFactory, err := database.NewServiceFactory()
	require.NoError(t, err)
	defer serviceFactory.Close()

	// Create web handler with proper constructor (skip metrics to avoid nil pointer issues in tests)
	var metricsCollector *monitoring.MetricsCollector = nil
	webServiceFactory := web.NewServiceFactoryFromDatabaseServices(
		serviceFactory.GetConfigurationService(),
		serviceFactory.GetFabricService(),
		serviceFactory.GetGitOpsRepositoryService(),
	)
	webHandler, err := web.NewWebHandlerWithServiceFactory(metricsCollector, webServiceFactory)
	require.NoError(t, err)
	
	gitOpsService := serviceFactory.GetGitOpsRepositoryService()
	ctx := context.Background()

	t.Run("Web_Handler_Statistics_Match_Service_Data", func(t *testing.T) {
		// Get statistics that web handler uses for dashboard
		stats := webHandler.GetDashboardStatsForTesting()
		
		// Get actual repository data from service
		serviceResult, err := gitOpsService.ListRepositories(ctx, 1, 100) // Get all
		require.NoError(t, err)
		
		// The counts should match
		expectedRepoCount := serviceResult.TotalCount
		
		// Stats should reflect the actual service data count
		// Note: We need to ensure the stats calculation uses the service, not the mock
		assert.Equal(t, expectedRepoCount, stats.RepositoryCount, 
			"Dashboard statistics repository count must match service repository count")
	})
}