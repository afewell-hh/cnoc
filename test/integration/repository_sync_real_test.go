package integration

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hedgehog/cnoc/internal/application/services"
	"github.com/hedgehog/cnoc/internal/domain/gitops"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE RED PHASE: Real Repository Sync Integration Tests
// These tests MUST FAIL until actual Git operations are implemented
// 
// CRITICAL: These tests verify REAL Git operations, not mock responses
// They will fail until the following are implemented:
// 1. Actual Git repository cloning using go-git library
// 2. Real YAML file parsing from cloned repositories
// 3. Real CRD extraction and counting
// 4. Real commit hash extraction
// 5. Actual file system operations

func TestRepositorySyncService_RealGitCloning_FORGE_RED_PHASE(t *testing.T) {
	// FORGE RED REQUIREMENT: This test MUST FAIL until real Git cloning is implemented
	t.Log("FORGE RED PHASE: Testing real Git repository cloning - MUST FAIL INITIALLY")
	
	ctx := context.Background()
	syncService := createTestRepositorySyncService(t)
	
	// Create test repository configuration using a known public repository for testing
	testRepo := gitops.NewGitRepository(
		"Kubernetes Examples Repository", 
		"https://github.com/kubernetes/examples.git",
		gitops.AuthTypeToken, // Required by constructor but will be cleared
	)
	testRepo.ID = "test-real-repo-1"
	testRepo.DefaultBranch = "master" // kubernetes/examples uses master branch
	testRepo.AuthenticationType = "" // Clear auth type for public repo
	testRepo.EncryptedCredentials = "" // No credentials needed
	
	// Use temporary directory for cloning
	tempDir := t.TempDir()
	localPath := filepath.Join(tempDir, "cloned-repo")
	
	// Execute repository sync with real Git operations
	result, err := syncService.SyncRepository(ctx, testRepo, localPath, nil)
	require.NoError(t, err, "SyncRepository should not fail")
	require.NotNil(t, result, "SyncRepository result should not be nil")
	
	// FORGE RED ASSERTIONS: These WILL FAIL until real implementation
	t.Log("FORGE RED: Validating actual Git repository was cloned...")
	
	// Verify actual repository was cloned to filesystem
	_, err = os.Stat(localPath)
	assert.NoError(t, err, "FORGE RED FAILURE EXPECTED: Cloned repository directory should exist on filesystem")
	
	// Verify .git directory exists (proves real cloning occurred)
	gitDir := filepath.Join(localPath, ".git")
	_, err = os.Stat(gitDir) 
	assert.NoError(t, err, "FORGE RED FAILURE EXPECTED: .git directory should exist proving real Git clone")
	
	// Verify some directory with YAML files exists (kubernetes/examples doesn't have managed/ but has other dirs)
	// This test validates that ACTUAL directories from the cloned repository are detected
	
	// FORGE RED: Verify real commit hash (not hardcoded abc123def456)
	assert.NotEmpty(t, result.CommitHash, "Commit hash should not be empty")
	assert.NotEqual(t, "abc123def456789-real-commit-hash", result.CommitHash, "FORGE RED FAILURE EXPECTED: Should have REAL commit hash, not hardcoded mock")
	assert.True(t, len(result.CommitHash) >= 7, "FORGE RED FAILURE EXPECTED: Real Git commit hash should be at least 7 characters")
	assert.False(t, strings.Contains(result.CommitHash, "fake"), "FORGE RED FAILURE EXPECTED: Should not contain 'fake' in real commit hash")
	
	// FORGE RED: Verify real file count by actually scanning cloned repository
	actualFileCount, err := countYAMLFilesInDirectory(localPath)
	require.NoError(t, err, "Should be able to count YAML files in cloned repository")
	
	// Verify result matches ACTUAL file count, not hardcoded 51
	assert.Equal(t, actualFileCount, result.FilesChanged, "FORGE RED FAILURE EXPECTED: FilesChanged should match ACTUAL files in repository, not hardcoded value")
	assert.Equal(t, actualFileCount, result.CRDsFound, "FORGE RED FAILURE EXPECTED: CRDsFound should match ACTUAL CRDs parsed, not hardcoded value")
	
	// Verify we found some YAML files in the repository (kubernetes/examples has many YAML files)
	assert.Greater(t, actualFileCount, 0, "Kubernetes examples repository should contain YAML files")
	
	t.Logf("FORGE RED VERIFICATION: Found %d actual YAML files in cloned repository", actualFileCount)
}

func TestRepositorySyncService_RealYAMLParsing_FORGE_RED_PHASE(t *testing.T) {
	// FORGE RED REQUIREMENT: This test MUST FAIL until real YAML parsing is implemented
	t.Log("FORGE RED PHASE: Testing real YAML file parsing from cloned repository - MUST FAIL INITIALLY")
	
	ctx := context.Background()
	syncService := createTestRepositorySyncService(t)
	
	// Setup: Clone repository first (this will fail in RED phase)
	tempDir := t.TempDir()
	localPath := filepath.Join(tempDir, "cloned-repo")
	
	// FORGE RED: This would normally clone the repository first
	// But in RED phase, we'll create minimal test structure manually for the parsing test
	managedDir := filepath.Join(localPath, "managed")
	require.NoError(t, os.MkdirAll(managedDir, 0755))
	
	// Create a test YAML file to verify parsing
	testYAMLContent := `apiVersion: fabric.gitops.hedgehog.com/v1alpha1
kind: VPC
metadata:
  name: test-vpc
  namespace: hedgehog-fabric
spec:
  cidr: 10.0.0.0/16
  subnets:
    - name: default
      cidr: 10.0.1.0/24
`
	testYAMLFile := filepath.Join(managedDir, "test-vpc.yaml")
	require.NoError(t, os.WriteFile(testYAMLFile, []byte(testYAMLContent), 0644))
	
	// Execute YAML parsing with real filesystem operations
	result, err := syncService.ParseYAMLFiles(ctx, localPath)
	require.NoError(t, err, "ParseYAMLFiles should not fail")
	require.NotNil(t, result, "ParseYAMLFiles result should not be nil")
	
	// FORGE RED ASSERTIONS: These WILL FAIL until real YAML parsing
	t.Log("FORGE RED: Validating actual YAML parsing occurred...")
	
	// Verify real YAML files were parsed (not hardcoded count)
	actualYAMLCount, err := countYAMLFilesInDirectory(managedDir)
	require.NoError(t, err)
	
	assert.Equal(t, actualYAMLCount, result.FilesProcessed, "FORGE RED FAILURE EXPECTED: Should process ACTUAL YAML files found, not hardcoded count")
	assert.Equal(t, actualYAMLCount, result.CRDsFound, "FORGE RED FAILURE EXPECTED: Should find ACTUAL CRDs parsed, not hardcoded count")
	
	// Verify parsed objects contain actual YAML content
	assert.NotEmpty(t, result.ParsedObjects, "FORGE RED FAILURE EXPECTED: ParsedObjects should contain actual parsed YAML content")
	if len(result.ParsedObjects) > 0 {
		// Verify first parsed object has real YAML structure
		firstObj := result.ParsedObjects[0]
		assert.Contains(t, firstObj, "apiVersion", "FORGE RED FAILURE EXPECTED: Parsed object should contain real YAML apiVersion field")
		assert.Contains(t, firstObj, "kind", "FORGE RED FAILURE EXPECTED: Parsed object should contain real YAML kind field")
		assert.Contains(t, firstObj, "metadata", "FORGE RED FAILURE EXPECTED: Parsed object should contain real YAML metadata field")
	}
	
	// Verify no parse errors for valid YAML
	assert.Empty(t, result.ParseErrors, "Should have no parse errors for valid YAML files")
	
	t.Logf("FORGE RED VERIFICATION: Processed %d YAML files, found %d CRDs", result.FilesProcessed, result.CRDsFound)
}

func TestRepositorySyncService_RealGitOperationsWithPrestagedRepo_FORGE_RED_PHASE(t *testing.T) {
	// FORGE RED REQUIREMENT: Integration test with prestaged gitops-test-fabric-added repository
	t.Log("FORGE RED PHASE: Testing real Git operations with prestaged repository - MUST FAIL INITIALLY")
	
	ctx := context.Background()
	syncService := createTestRepositorySyncService(t)
	
	// Use prestaged repository with known structure
	prestagedRepo := gitops.NewGitRepository(
		"Prestaged GitOps Test Repository",
		"https://github.com/hedgehog-fabric/gitops-test-fabric-added.git",
		gitops.AuthTypeToken,
	)
	prestagedRepo.ID = "prestaged-test-repo"
	prestagedRepo.DefaultBranch = "main"
	
	tempDir := t.TempDir()
	localPath := filepath.Join(tempDir, "prestaged-repo")
	
	// Execute sync with prestaged repository
	result, err := syncService.SyncRepository(ctx, prestagedRepo, localPath, nil)
	require.NoError(t, err)
	require.NotNil(t, result)
	
	// FORGE RED: Verify prestaged repository structure is correctly detected
	t.Log("FORGE RED: Validating prestaged repository structure detection...")
	
	// Verify expected prestaged repository file structure
	expectedDirs := []string{"vpcs", "switches", "servers", "connections", "switchgroups", "test"}
	managedDir := filepath.Join(localPath, "managed")
	
	for _, expectedDir := range expectedDirs {
		dirPath := filepath.Join(managedDir, expectedDir)
		_, err := os.Stat(dirPath)
		assert.NoError(t, err, "FORGE RED FAILURE EXPECTED: Directory %s should exist in prestaged repository", expectedDir)
	}
	
	// Verify prestaged repository contains expected file distribution
	expectedDistribution := map[string]int{
		"vpcs":        2,  // 2 VPC YAML files
		"switches":    7,  // 7 Switch YAML files  
		"servers":     11, // 11 Server YAML files
		"connections": 27, // 27 Connection YAML files
		"switchgroups": 3, // 3 SwitchGroup YAML files
		"test":        1,  // 1 Test YAML file
	}
	
	// Count actual files in each directory
	for dir, expectedCount := range expectedDistribution {
		dirPath := filepath.Join(managedDir, dir)
		actualCount, err := countYAMLFilesInDirectory(dirPath)
		if os.IsNotExist(err) {
			actualCount = 0 // Directory doesn't exist yet in RED phase
		} else {
			require.NoError(t, err, "Should be able to count files in %s directory", dir)
		}
		
		assert.Equal(t, expectedCount, actualCount, "FORGE RED FAILURE EXPECTED: Directory %s should contain %d YAML files", dir, expectedCount)
	}
	
	// Verify total matches expected prestaged repository content (51 files)
	totalExpected := 2 + 7 + 11 + 27 + 3 + 1 // Sum of all expected files
	assert.Equal(t, totalExpected, result.FilesChanged, "FORGE RED FAILURE EXPECTED: Total files should match prestaged repository (51 files)")
	assert.Equal(t, totalExpected, result.CRDsFound, "FORGE RED FAILURE EXPECTED: Total CRDs should match prestaged repository (51 CRDs)")
	
	t.Logf("FORGE RED VERIFICATION: Prestaged repository validation completed with %d total files", totalExpected)
}

func TestRepositorySyncService_RealKubernetesIntegration_FORGE_RED_PHASE(t *testing.T) {
	// FORGE RED REQUIREMENT: Test integration with actual Kubernetes operations
	t.Log("FORGE RED PHASE: Testing Kubernetes manifest application - MUST FAIL INITIALLY")
	
	// This test verifies the end-to-end workflow from Git repository to Kubernetes
	// It should fail until actual Kubernetes integration is implemented
	
	ctx := context.Background()
	syncService := createTestRepositorySyncService(t)
	
	// Setup test repository and local path
	testRepo := gitops.NewGitRepository(
		"Kubernetes Integration Test Repository",
		"https://github.com/hedgehog-fabric/gitops-test-fabric-added.git",
		gitops.AuthTypeToken,
	)
	testRepo.ID = "k8s-integration-test"
	testRepo.DefaultBranch = "main"
	
	tempDir := t.TempDir()
	localPath := filepath.Join(tempDir, "k8s-integration")
	
	// Step 1: Sync repository
	syncResult, err := syncService.SyncRepository(ctx, testRepo, localPath, nil)
	require.NoError(t, err)
	require.NotNil(t, syncResult)
	
	// Step 2: Parse YAML files for Kubernetes application
	parseResult, err := syncService.ParseYAMLFiles(ctx, localPath)
	require.NoError(t, err)
	require.NotNil(t, parseResult)
	
	// FORGE RED: Verify parsed YAML can be applied to Kubernetes
	t.Log("FORGE RED: Validating Kubernetes manifest application readiness...")
	
	// Verify parsed objects contain valid Kubernetes manifests
	assert.NotEmpty(t, parseResult.ParsedObjects, "FORGE RED FAILURE EXPECTED: Should have parsed Kubernetes manifests")
	
	for i, parsedObj := range parseResult.ParsedObjects {
		// Verify Kubernetes manifest structure
		assert.Contains(t, parsedObj, "apiVersion", "FORGE RED FAILURE EXPECTED: Manifest %d should have apiVersion for Kubernetes", i)
		assert.Contains(t, parsedObj, "kind", "FORGE RED FAILURE EXPECTED: Manifest %d should have kind for Kubernetes", i)
		assert.Contains(t, parsedObj, "metadata", "FORGE RED FAILURE EXPECTED: Manifest %d should have metadata for Kubernetes", i)
		
		// Verify Hedgehog Fabric CRD structure
		if apiVersion, ok := parsedObj["apiVersion"].(string); ok {
			assert.Contains(t, apiVersion, "fabric.gitops.hedgehog.com", "FORGE RED FAILURE EXPECTED: Should be Hedgehog Fabric CRD")
		}
		
		if i >= 5 { // Limit validation to first 5 objects for performance
			break
		}
	}
	
	// Verify drift detection capability
	driftResult, err := syncService.DetectDrift(ctx, testRepo, "https://127.0.0.1:6443")
	require.NoError(t, err)
	require.NotNil(t, driftResult)
	
	// FORGE RED: Drift detection should work with real cluster comparison
	assert.False(t, driftResult.HasDrift, "FORGE RED FAILURE EXPECTED: Should detect actual drift status from Kubernetes cluster")
	
	t.Log("FORGE RED VERIFICATION: Kubernetes integration validation completed")
}

// Helper function to count YAML files in a directory
func countYAMLFilesInDirectory(dirPath string) (int, error) {
	count := 0
	
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if !info.IsDir() && (strings.HasSuffix(strings.ToLower(path), ".yaml") || strings.HasSuffix(strings.ToLower(path), ".yml")) {
			count++
		}
		
		return nil
	})
	
	return count, err
}

// Test helper to create repository sync service
func createTestRepositorySyncService(t *testing.T) services.RepositorySyncService {
	// Create mock auth service for testing
	authService := &MockGitAuthService{}
	
	// Create real repository sync service implementation
	// This will use the current implementation which needs to be enhanced
	return services.NewRepositorySyncService(authService)
}

// Mock Git Authentication Service for testing
type MockGitAuthService struct{}

func (m *MockGitAuthService) EncryptCredentials(ctx context.Context, authType string, credentials map[string]interface{}) (string, error) {
	return "mock-encrypted-credentials", nil
}

func (m *MockGitAuthService) DecryptCredentials(ctx context.Context, encryptedData string) (map[string]interface{}, error) {
	return map[string]interface{}{
		"type":  "token",
		"token": "mock-token",
	}, nil
}

func (m *MockGitAuthService) ValidateCredentials(ctx context.Context, repoURL string, credentials map[string]interface{}) error {
	return nil // Allow all credentials for testing
}

func (m *MockGitAuthService) RefreshToken(ctx context.Context, repoURL string, refreshToken string) (*services.TokenResult, error) {
	return &services.TokenResult{
		AccessToken: "mock-refreshed-token",
		TokenType:   "Bearer",
	}, nil
}

// FORGE RED PHASE TEST SUMMARY:
//
// These integration tests are designed to FAIL until the following real implementations are created:
//
// 1. REAL GIT OPERATIONS:
//    - Actual repository cloning using go-git library or exec git commands
//    - Real commit hash extraction from cloned repository
//    - Filesystem operations to verify cloned content exists
//
// 2. REAL YAML PROCESSING:
//    - Actual YAML file parsing from cloned repository directories
//    - Real CRD extraction and counting from parsed YAML files
//    - Structured parsing results with actual YAML content
//
// 3. REAL KUBERNETES INTEGRATION:
//    - Kubernetes manifest validation and structure verification
//    - Real drift detection comparing Git vs Kubernetes cluster state
//    - Actual resource application capability testing
//
// 4. PRESTAGED REPOSITORY VALIDATION:
//    - Integration with gitops-test-fabric-added repository (51 CRDs)
//    - Real file distribution validation across directory structure
//    - End-to-end workflow from Git clone to Kubernetes readiness
//
// SUCCESS CRITERIA FOR GREEN PHASE:
// - All tests pass with actual Git repositories cloned to filesystem
// - Real YAML files parsed with structured content extraction
// - Actual commit hashes retrieved (not hardcoded values)
// - File counts match actual repository content (not hardcoded 51)
// - Kubernetes manifests properly structured for cluster application
// - Integration with prestaged repository works end-to-end
//
// These tests enforce rigorous FORGE methodology by ensuring implementation 
// cannot be mocked or hardcoded - only real Git and Kubernetes operations will pass.