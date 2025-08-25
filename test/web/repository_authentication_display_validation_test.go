package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRepositoryAuthenticationDisplayValidation validates that GitHub Issue #47 fix
// correctly displays authentication badges and eliminates "Invalid: token" messages
func TestRepositoryAuthenticationDisplayValidation(t *testing.T) {
	
	t.Run("Authentication_Badges_Display_Correctly", func(t *testing.T) {
		// Get current repositories from API
		repos := getCurrentRepositories(t)
		if len(repos) == 0 {
			t.Skip("No repositories available for testing authentication display")
		}
		
		// Get repository page HTML
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Validate each repository has correct authentication badge
		for _, repo := range repos {
			switch repo.AuthType {
			case "personal_access_auth":
				require.Contains(t, bodyStr, "Personal Access Token",
					"Repository with personal_access_auth should show 'Personal Access Token' badge")
				require.Contains(t, bodyStr, "mdi-key",
					"Personal Access Token badge should have key icon")
				
			case "ssh_auth":
				require.Contains(t, bodyStr, "SSH Key",
					"Repository with ssh_auth should show 'SSH Key' badge")
				require.Contains(t, bodyStr, "mdi-console",
					"SSH Key badge should have console icon")
			}
		}
	})
	
	t.Run("Invalid_Token_Messages_Eliminated", func(t *testing.T) {
		// Get repository page HTML
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Verify no "Invalid: token" messages appear
		invalidMessages := []string{
			"Invalid: token",
			"Invalid: ssh_key", 
			"Invalid: credentials",
			"Invalid authentication",
		}
		
		for _, invalidMsg := range invalidMessages {
			require.NotContains(t, bodyStr, invalidMsg,
				"Repository page should not contain '%s' error message", invalidMsg)
		}
	})
	
	t.Run("Connection_Status_Not_Invalid", func(t *testing.T) {
		// Get current repositories
		repos := getCurrentRepositories(t)
		if len(repos) == 0 {
			t.Skip("No repositories available for testing connection status")
		}
		
		// Get repository page HTML
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should show "Unknown" status instead of "Invalid" for all repos
		for _, repo := range repos {
			// Look for status badge pattern for this repository
			statusBadgeID := "repo-status-" + repo.ID
			require.Contains(t, bodyStr, statusBadgeID,
				"Repository %s should have status badge element", repo.ID)
			
			// Should not contain "Invalid" in connection status
			require.NotContains(t, bodyStr, statusBadgeID+`">Invalid`,
				"Repository %s should not show 'Invalid' connection status", repo.ID)
		}
	})
	
	t.Run("API_Authentication_Types_Correct", func(t *testing.T) {
		repos := getCurrentRepositories(t)
		if len(repos) == 0 {
			t.Skip("No repositories available for API validation")
		}
		
		// Validate that API returns valid authentication types
		validAuthTypes := []string{
			"personal_access_auth",
			"ssh_auth", 
			"delegated_auth",
			"basic_auth",
		}
		
		for _, repo := range repos {
			require.Contains(t, validAuthTypes, repo.AuthType,
				"Repository %s has invalid authentication type: %s", repo.ID, repo.AuthType)
			
			require.NotEmpty(t, repo.AuthType,
				"Repository %s should have authentication type set", repo.ID)
		}
	})
}

// Repository represents a repository from the API
type Repository struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	AuthType string `json:"authentication_type"`
	Status   string `json:"connection_status"`
}

func getCurrentRepositories(t *testing.T) []Repository {
	resp, err := http.Get("http://localhost:8080/api/v1/repositories")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	
	var result struct {
		Items []Repository `json:"items"`
	}
	
	err = json.Unmarshal(body, &result)
	require.NoError(t, err)
	
	return result.Items
}

// Test authentication badge CSS classes and structure
func TestRepositoryAuthenticationBadgeStructure(t *testing.T) {
	t.Run("Badge_CSS_Classes_Present", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should contain Bootstrap badge classes
		require.True(t, 
			strings.Contains(bodyStr, `badge bg-primary`) || 
			strings.Contains(bodyStr, `badge bg-info`),
			"Repository page should contain Bootstrap badge classes for authentication")
		
		// Should have proper badge structure with icons
		require.True(t,
			strings.Contains(bodyStr, `<span class="badge`) && 
			(strings.Contains(bodyStr, `mdi-key`) || strings.Contains(bodyStr, `mdi-console`)),
			"Authentication badges should have proper HTML structure with Material Design icons")
	})
}

// Test for issue regression prevention
func TestGitHubIssue47RegressionPrevention(t *testing.T) {
	t.Run("SSH_Repositories_Not_Showing_Token_Errors", func(t *testing.T) {
		repos := getCurrentRepositories(t)
		
		// Find SSH repositories
		var sshRepos []Repository
		for _, repo := range repos {
			if repo.AuthType == "ssh_auth" {
				sshRepos = append(sshRepos, repo)
			}
		}
		
		if len(sshRepos) == 0 {
			t.Skip("No SSH repositories available for regression test")
		}
		
		// Get repository page
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Critical: SSH repositories should NEVER show "Invalid: token"
		for _, sshRepo := range sshRepos {
			// Look for the repository in the HTML
			require.Contains(t, bodyStr, sshRepo.Name,
				"SSH repository %s should be present in page", sshRepo.Name)
			
			// Should show "SSH Key" badge, not "Invalid: token"
			require.Contains(t, bodyStr, "SSH Key",
				"SSH repository %s should show 'SSH Key' badge", sshRepo.Name)
			
			// MUST NOT contain "Invalid: token" anywhere near this repository
			require.NotContains(t, bodyStr, "Invalid: token",
				"Page should not contain 'Invalid: token' for SSH repository %s", sshRepo.Name)
		}
	})
}