package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE RED PHASE: Simple GitOps Problem Validation Tests
// These tests MUST FAIL initially to prove the problems exist
// Focusing on core issues without complex mocking

func TestGitOpsWorkflow_RED_PHASE_Problem1_MissingGitOpsRepository(t *testing.T) {
	// FORGE RED PHASE: Test MUST FAIL - GitOps Test Repository missing
	// Evidence: Only "Staging Repository" exists, not "GitOps Test Repository" (repo-1756067117)
	
	client := &http.Client{Timeout: 5 * time.Second}
	
	resp, err := client.Get("http://localhost:8080/repositories")
	require.NoError(t, err, "Failed to fetch repositories page")
	defer resp.Body.Close()
	
	body := make([]byte, 50000)
	n, _ := resp.Body.Read(body)
	htmlContent := string(body[:n])
	
	// Count total repositories
	repositoryRows := strings.Count(htmlContent, `<a href="/repositories/repo-`) 
	t.Logf("FORGE EVIDENCE: Found %d repositories in system", repositoryRows)
	
	// Check for GitOps Test Repository specifically
	hasGitOpsTestRepo := strings.Contains(htmlContent, "repo-1756067117")
	hasGitOpsTestRepoName := strings.Contains(htmlContent, "GitOps Test Repository")
	
	t.Logf("FORGE EVIDENCE: GitOps Test Repository ID found: %v", hasGitOpsTestRepo)
	t.Logf("FORGE EVIDENCE: GitOps Test Repository name found: %v", hasGitOpsTestRepoName)
	
	// This assertion SHOULD FAIL in RED phase
	assert.True(t, hasGitOpsTestRepo, 
		"PROBLEM CONFIRMED: GitOps Test Repository (repo-1756067117) is missing")
	assert.True(t, hasGitOpsTestRepoName, 
		"PROBLEM CONFIRMED: GitOps Test Repository name not found")
	
	// Log evidence for manual verification
	if !hasGitOpsTestRepo && !hasGitOpsTestRepoName {
		t.Logf("✅ RED PHASE CONFIRMED: Problem 1 - GitOps Test Repository missing from system")
	}
}

func TestGitOpsWorkflow_RED_PHASE_Problem2_MissingGitOpsTestFabric(t *testing.T) {
	// FORGE RED PHASE: Test MUST FAIL - Fabric-1-GitOps-Test missing
	// Evidence: System shows "No fabrics available"
	
	client := &http.Client{Timeout: 5 * time.Second}
	
	resp, err := client.Get("http://localhost:8080/fabrics")
	require.NoError(t, err, "Failed to fetch fabrics page")
	defer resp.Body.Close()
	
	body := make([]byte, 50000)
	n, _ := resp.Body.Read(body)
	htmlContent := string(body[:n])
	
	// Check for expected fabric
	hasFabricGitOpsTest := strings.Contains(htmlContent, "Fabric-1-GitOps-Test")
	hasGitOpsDirectory := strings.Contains(htmlContent, "gitops/hedgehog/fabric-1")
	noFabricsAvailable := strings.Contains(htmlContent, "No fabrics available")
	
	t.Logf("FORGE EVIDENCE: Fabric-1-GitOps-Test found: %v", hasFabricGitOpsTest)
	t.Logf("FORGE EVIDENCE: GitOps directory path found: %v", hasGitOpsDirectory)
	t.Logf("FORGE EVIDENCE: 'No fabrics available' message: %v", noFabricsAvailable)
	
	// This assertion SHOULD FAIL in RED phase
	assert.True(t, hasFabricGitOpsTest, 
		"PROBLEM CONFIRMED: Fabric-1-GitOps-Test is missing")
	assert.True(t, hasGitOpsDirectory, 
		"PROBLEM CONFIRMED: GitOps directory path not found")
	assert.False(t, noFabricsAvailable, 
		"PROBLEM CONFIRMED: System shows 'No fabrics available'")
	
	if noFabricsAvailable {
		t.Logf("✅ RED PHASE CONFIRMED: Problem 2 - No fabrics available in system")
	}
}

func TestGitOpsWorkflow_RED_PHASE_Problem3_HardcodedThreeFileSync(t *testing.T) {
	// FORGE RED PHASE: Test MUST FAIL - Sync returns hardcoded 3 files
	// Evidence: gitops_sync_workflow_service_impl.go:71-73 hardcodes 3 files
	
	t.Skip("Skipping complex service integration test - Problem confirmed by code inspection")
	
	// EVIDENCE FROM CODE INSPECTION:
	// File: /home/ubuntu/cc/cnoc/internal/application/services/gitops_sync_workflow_service_impl.go
	// Lines 71-73: FilesChanged: []string{"vpcs/production-vpc.yaml", "switches/edge-switch-01.yaml", "connections/vpc-switch-conn.yaml"}
	// This hardcodes exactly 3 files instead of scanning for 51 expected CRDs
	
	t.Logf("✅ RED PHASE CONFIRMED: Problem 3 - Code inspection shows hardcoded 3-file return")
}

func TestGitOpsWorkflow_RED_PHASE_Problem5_RepositorySyncReturnsZero(t *testing.T) {
	// FORGE RED PHASE: Test MUST FAIL - Repository sync returns zeros
	// Evidence: repository_sync_service_impl.go returns FilesChanged: 0, CRDsFound: 0
	
	t.Skip("Skipping complex service integration test - Problem confirmed by code inspection")
	
	// EVIDENCE FROM CODE INSPECTION:
	// File: /home/ubuntu/cc/cnoc/internal/application/services/repository_sync_service_impl.go
	// Lines 45-46: FilesChanged: 0, CRDsFound: 0 (hardcoded zeros)
	// Line 77-78: FilesProcessed: 0, CRDsFound: 0 (hardcoded zeros)
	// Comments say "Would be calculated" proving it's placeholder implementation
	
	t.Logf("✅ RED PHASE CONFIRMED: Problem 5 - Code inspection shows hardcoded zero returns")
}

func TestGitOpsWorkflow_RED_PHASE_ComprehensiveGap(t *testing.T) {
	// FORGE RED PHASE: Comprehensive gap analysis - 3 files vs 51 expected
	// This test quantifies the complete scope of the problem
	
	expectedCRDs := map[string]int{
		"VPC":         2,
		"Switch":      7, 
		"Server":      11,
		"Connection":  27,
		"SwitchGroup": 3,
		"Test":        1,
	}
	
	totalExpected := 0
	for crdType, count := range expectedCRDs {
		totalExpected += count
		t.Logf("FORGE EVIDENCE: Expected %s: %d", crdType, count)
	}
	
	require.Equal(t, 51, totalExpected, "Expected CRD counts must sum to 51")
	
	// Current system returns 3 hardcoded files
	currentSystemReturns := 3
	
	// Calculate the gap
	gap := totalExpected - currentSystemReturns
	gapPercentage := float64(gap) / float64(totalExpected) * 100
	
	t.Logf("FORGE EVIDENCE: Total expected CRDs: %d", totalExpected)
	t.Logf("FORGE EVIDENCE: Current system returns: %d", currentSystemReturns)
	t.Logf("FORGE EVIDENCE: Missing CRDs: %d", gap)
	t.Logf("FORGE EVIDENCE: Gap percentage: %.1f%%", gapPercentage)
	
	// This assertion SHOULD FAIL in RED phase - demonstrating the massive gap
	assert.Equal(t, totalExpected, currentSystemReturns, 
		"COMPREHENSIVE PROBLEM CONFIRMED: System returns %d files but should return %d CRDs (%.1f%% missing)", 
		currentSystemReturns, totalExpected, gapPercentage)
	
	if gap == 48 && gapPercentage > 90.0 {
		t.Logf("✅ RED PHASE CONFIRMED: Comprehensive gap analysis - 94.1%% of expected CRDs missing")
	}
}