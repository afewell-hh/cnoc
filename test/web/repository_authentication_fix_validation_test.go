package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRepositoryAuthenticationFixValidation validates the fix for GitHub Issue #47
// This test ensures repository authentication badges display correctly and 
// "Invalid: token" messages are eliminated.
func TestRepositoryAuthenticationFixValidation(t *testing.T) {
	
	// Create test repositories with different authentication types
	testCases := []struct {
		name          string
		authType      string
		expectedBadge string
		expectedIcon  string
	}{
		{
			name:          "Token Auth Validation",
			authType:      "personal_access_auth",
			expectedBadge: "Personal Access Token",
			expectedIcon:  "mdi-key",
		},
		{
			name:          "SSH Auth Validation", 
			authType:      "ssh_auth",
			expectedBadge: "SSH Key",
			expectedIcon:  "mdi-console",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Clean up any existing test repositories first
			cleanupTestRepositories(t)
			
			// Create test repository
			repoID := createTestRepository(t, tc.name, tc.authType)
			
			// Validate repository page displays correct authentication badge
			validateAuthenticationBadge(t, repoID, tc.expectedBadge, tc.expectedIcon)
			
			// Validate API returns correct authentication type
			validateAPIAuthenticationType(t, repoID, tc.authType)
			
			// Clean up
			deleteTestRepository(t, repoID)
		})
	}
}

func TestRepositoryAuthenticationErrorMessagesEliminated(t *testing.T) {
	t.Run("No_Invalid_Token_Messages_SSH", func(t *testing.T) {
		// Clean up first
		cleanupTestRepositories(t)
		
		// Create SSH repository
		repoID := createTestRepository(t, "SSH Error Test", "ssh_auth")
		
		// Get repository page
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should NOT contain "Invalid: token" for SSH repositories
		require.NotContains(t, bodyStr, "Invalid: token",
			"Repository page should NOT contain 'Invalid: token' for SSH repositories")
		
		// Should NOT contain "Invalid: ssh_key"
		require.NotContains(t, bodyStr, "Invalid: ssh_key",
			"Repository page should NOT contain 'Invalid: ssh_key' messages")
		
		// Clean up
		deleteTestRepository(t, repoID)
	})
	
	t.Run("Connection_Status_Not_Invalid", func(t *testing.T) {
		// Clean up first
		cleanupTestRepositories(t)
		
		// Create test repositories
		tokenRepoID := createTestRepository(t, "Token Status Test", "personal_access_auth")
		sshRepoID := createTestRepository(t, "SSH Status Test", "ssh_auth")
		
		// Get repository page
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Both repositories should show status other than "Invalid"
		// Should not contain any "Invalid:" status messages
		invalidStatuses := []string{
			"Invalid: token",
			"Invalid: ssh_key", 
			"Invalid: credentials",
			"Invalid authentication",
		}
		
		for _, invalidStatus := range invalidStatuses {
			require.NotContains(t, bodyStr, invalidStatus,
				fmt.Sprintf("Repository page should NOT contain '%s' status messages", invalidStatus))
		}
		
		// Clean up
		deleteTestRepository(t, tokenRepoID)
		deleteTestRepository(t, sshRepoID)
	})
}

// Helper Functions

func createTestRepository(t *testing.T, name, authType string) string {
	// Create repository via HTTP POST
	formData := url.Values{}
	formData.Set("name", name)
	formData.Set("url", "https://github.com/test/repo.git")
	formData.Set("auth_type", authType)
	formData.Set("credentials", "test-credentials")
	formData.Set("default_branch", "main")
	
	resp, err := http.PostForm("http://localhost:8080/repositories/add", formData)
	require.NoError(t, err)
	defer resp.Body.Close()
	
	// Get the repository ID from API
	apiResp, err := http.Get("http://localhost:8080/api/v1/repositories")
	require.NoError(t, err)
	defer apiResp.Body.Close()
	
	body, err := io.ReadAll(apiResp.Body)
	require.NoError(t, err)
	
	var result struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	
	err = json.Unmarshal(body, &result)
	require.NoError(t, err)
	
	// Find our repository
	for _, repo := range result.Items {
		if repo.Name == name {
			return repo.ID
		}
	}
	
	t.Fatalf("Could not find created repository: %s", name)
	return ""
}

func validateAuthenticationBadge(t *testing.T, repoID, expectedBadge, expectedIcon string) {
	resp, err := http.Get("http://localhost:8080/repositories")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(body)
	
	// Should contain the expected authentication badge text
	require.Contains(t, bodyStr, expectedBadge,
		fmt.Sprintf("Repository page should contain '%s' badge for repository %s", expectedBadge, repoID))
	
	// Should contain the expected icon
	require.Contains(t, bodyStr, expectedIcon,
		fmt.Sprintf("Repository page should contain '%s' icon for repository %s", expectedIcon, repoID))
	
	// Should have proper badge HTML structure
	badgePattern := fmt.Sprintf(`<span class="badge.*">.*%s.*</span>`, expectedIcon)
	require.Regexp(t, badgePattern, bodyStr,
		fmt.Sprintf("Repository should have proper badge HTML structure with %s icon", expectedIcon))
}

func validateAPIAuthenticationType(t *testing.T, repoID, expectedAuthType string) {
	resp, err := http.Get("http://localhost:8080/api/v1/repositories")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	
	var result struct {
		Items []struct {
			ID                 string `json:"id"`
			AuthenticationType string `json:"authentication_type"`
		} `json:"items"`
	}
	
	err = json.Unmarshal(body, &result)
	require.NoError(t, err)
	
	// Find our repository and validate auth type
	for _, repo := range result.Items {
		if repo.ID == repoID {
			require.Equal(t, expectedAuthType, repo.AuthenticationType,
				fmt.Sprintf("Repository %s should have authentication_type: %s", repoID, expectedAuthType))
			return
		}
	}
	
	t.Fatalf("Could not find repository %s in API response", repoID)
}

func deleteTestRepository(t *testing.T, repoID string) {
	// Note: This would need to be implemented based on the actual delete endpoint
	// For now, we'll leave repositories for manual cleanup
	t.Logf("Test repository %s should be cleaned up manually", repoID)
}

func cleanupTestRepositories(t *testing.T) {
	// Get all repositories
	resp, err := http.Get("http://localhost:8080/api/v1/repositories")
	if err != nil {
		t.Logf("Could not get repositories for cleanup: %v", err)
		return
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	
	var result struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	
	err = json.Unmarshal(body, &result)
	if err != nil {
		return
	}
	
	// Log test repositories that should be cleaned up
	testRepoNames := []string{
		"Token Auth Validation",
		"SSH Auth Validation", 
		"SSH Error Test",
		"Token Status Test",
		"SSH Status Test",
	}
	
	for _, repo := range result.Items {
		for _, testName := range testRepoNames {
			if strings.Contains(repo.Name, testName) {
				t.Logf("Test repository found for cleanup: %s (%s)", repo.Name, repo.ID)
			}
		}
	}
}