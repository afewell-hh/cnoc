package web

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD: Git Repository Navigation Validation
// Issue: Git repository functionality exists but has NO navigation access

func TestGitRepositoryNavigation_SidebarLinkExists(t *testing.T) {
	// RED: This test should FAIL initially because no Git repository nav link exists
	
	t.Run("Dashboard_Should_Have_Git_Repository_Link", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode,
			"Dashboard should return 200 OK")
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should contain Git repositories navigation link
		require.Contains(t, bodyStr, "href=\"/repositories\"",
			"Dashboard sidebar should contain Git repositories navigation link")
		
		// Should contain Git repositories section in navigation
		require.Contains(t, bodyStr, "Git Repositories",
			"Navigation should contain 'Git Repositories' text")
		
		// Should contain Git icon for repositories
		require.Contains(t, bodyStr, "mdi-git",
			"Git repositories nav should have git icon")
	})
	
	t.Run("Git_Repositories_Route_Should_Be_Accessible", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode,
			"Git repositories route should return 200 OK")
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should contain repository management content
		require.Contains(t, bodyStr, "Repository Management",
			"Repository page should contain management heading")
		
		// Should contain Add Repository button
		require.Contains(t, bodyStr, "Add Repository",
			"Repository page should have Add Repository functionality")
	})
}

func TestGitRepositoryNavigation_ProperSectionPlacement(t *testing.T) {
	// Git repositories should be in GitOps section, not mixed with CRDs
	
	t.Run("Repository_Section_Should_Be_In_GitOps_Section", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should have GitOps section in navigation
		require.Contains(t, bodyStr, "GitOps",
			"Navigation should contain GitOps section header")
		
		// Git repositories link should come after GitOps section header
		gitOpsIndex := strings.Index(bodyStr, "GitOps")
		repositoriesIndex := strings.Index(bodyStr, "href=\"/repositories\"")
		
		if gitOpsIndex != -1 && repositoriesIndex != -1 {
			require.True(t, repositoriesIndex > gitOpsIndex,
				"Git repositories link should appear after GitOps section header")
		}
	})
}

func TestGitRepositoryNavigation_ActiveStateManagement(t *testing.T) {
	// When on repository page, navigation should show active state
	
	t.Run("Repository_Page_Should_Highlight_Repository_Nav", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Repository nav link should be marked as active
		require.Contains(t, bodyStr, "nav-link active",
			"Repository page should have active navigation state")
		
		// Should not have VPC nav highlighted when on repository page
		require.NotContains(t, bodyStr, "vpcs.*active",
			"VPC navigation should NOT be active when on repository page")
	})
}

func TestGitRepositoryNavigation_WorkflowConsistency(t *testing.T) {
	// Repository management should integrate with fabric creation workflow
	
	t.Run("Repository_Should_Be_Required_For_Fabric_Creation", func(t *testing.T) {
		// This test validates the FGD (Fabric GitOps Directory) requirement
		
		resp, err := http.Get("http://localhost:8080/fabrics/add")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Fabric creation form should require Git repository selection
		require.Contains(t, bodyStr, "repository",
			"Fabric creation should require Git repository selection")
		
		// Should provide link to add repository if none exist
		require.Contains(t, bodyStr, "Add Repository",
			"Fabric creation should provide path to add Git repository")
	})
}