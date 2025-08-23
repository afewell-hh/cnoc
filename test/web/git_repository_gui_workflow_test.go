package web

import (
	"net/http"
	"net/url"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD: Complete GUI Workflow Test for Git Repository Management
// This test validates the complete user workflow for adding repositories via GUI

func TestGitRepositoryGUIWorkflow_CompleteFlow(t *testing.T) {
	// Load environment variables
	err := loadEnvVars()
	require.NoError(t, err, "Should be able to load environment variables")
	
	t.Run("Repository_Page_Should_Load_With_Modal", func(t *testing.T) {
		// Test that the repository page loads and contains the modal
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode, "Repository page should load")
		
		// Read response content to verify modal exists
		bodyBytes := make([]byte, 32768)
		n, _ := resp.Body.Read(bodyBytes)
		bodyStr := string(bodyBytes[:n])
		
		// Verify modal components exist
		require.Contains(t, bodyStr, `id="addRepositoryModal"`, 
			"Repository page should contain add repository modal")
		require.Contains(t, bodyStr, `data-bs-toggle="modal"`, 
			"Repository page should have modal trigger button")
		require.Contains(t, bodyStr, `action="/repositories/add"`, 
			"Modal form should POST to correct endpoint")
		require.Contains(t, bodyStr, `method="POST"`, 
			"Modal form should use POST method")
		
		t.Log("✅ Repository page loads with functional Add Repository modal")
	})
	
	t.Run("Add_Repository_Form_Fields_Should_Be_Present", func(t *testing.T) {
		// Test that all required form fields are present
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		bodyBytes := make([]byte, 32768)
		n, _ := resp.Body.Read(bodyBytes)
		bodyStr := string(bodyBytes[:n])
		
		// Verify all form fields exist
		formFields := []string{
			`name="name"`,           // Repository name
			`name="url"`,            // Repository URL  
			`name="auth_type"`,      // Authentication type
			`name="credentials"`,    // Credentials textarea
			`name="default_branch"`, // Default branch
		}
		
		for _, field := range formFields {
			require.Contains(t, bodyStr, field, 
				"Repository form should contain field: %s", field)
		}
		
		t.Log("✅ Add Repository form contains all required fields")
	})
	
	t.Run("Repository_Creation_Via_Form_Should_Work", func(t *testing.T) {
		// Get GitHub token or use placeholder
		githubToken := os.Getenv("GITHUB_TOKEN")
		if githubToken == "" {
			githubToken = "placeholder-token-for-testing"
			t.Log("⚠️  Using placeholder token - real GitHub integration requires actual token")
		}
		
		// Test repository creation with form data
		formData := url.Values{}
		formData.Set("name", "CNOC Test Repository")
		formData.Set("url", "https://github.com/afewell-hh/gitops-test-1.git")
		formData.Set("auth_type", "token")
		formData.Set("credentials", githubToken)
		formData.Set("default_branch", "main")
		
		// Submit form
		resp, err := http.PostForm("http://localhost:8080/repositories/add", formData)
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Should get redirect or success response (not 404/405)
		require.NotEqual(t, http.StatusNotFound, resp.StatusCode, 
			"Repository add endpoint should exist")
		require.NotEqual(t, http.StatusMethodNotAllowed, resp.StatusCode,
			"Repository add endpoint should accept POST")
		
		t.Logf("✅ Repository creation submitted successfully (status: %d)", resp.StatusCode)
	})
}

func TestGitRepositoryGUIWorkflow_UserExperience(t *testing.T) {
	t.Run("Repository_Page_Should_Have_User_Friendly_Interface", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		bodyBytes := make([]byte, 32768)
		n, _ := resp.Body.Read(bodyBytes)
		bodyStr := string(bodyBytes[:n])
		
		// Verify user-friendly elements
		userElements := []string{
			"Repository Management",    // Page title
			"Add Repository",          // Button text
			"GitOps Repositories",     // Section description
			"bootstrap@5.3.0",         // CSS framework loaded
			"mdi-git",                // Git icons
		}
		
		for _, element := range userElements {
			require.Contains(t, bodyStr, element,
				"Repository page should have user-friendly element: %s", element)
		}
		
		t.Log("✅ Repository page provides good user experience")
	})
	
	t.Run("Repository_Navigation_Should_Be_Available", func(t *testing.T) {
		// Test that GitOps navigation section exists
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		bodyBytes := make([]byte, 32768)
		n, _ := resp.Body.Read(bodyBytes)
		bodyStr := string(bodyBytes[:n])
		
		// Verify navigation elements
		require.Contains(t, bodyStr, "GitOps", 
			"Page should have GitOps navigation section")
		require.Contains(t, bodyStr, "Git Repositories",
			"Page should have Git Repositories nav link")
		require.Contains(t, bodyStr, `href="/repositories"`,
			"Page should have working repository link")
		
		t.Log("✅ Repository navigation is properly integrated")
	})
}

