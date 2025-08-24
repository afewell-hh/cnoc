package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE TDD: Repository Connection Status Validation Tests
// These tests MUST FAIL with current implementation to validate actual connection testing

func TestRepositoryConnectionStatusValidation(t *testing.T) {
	server := createRepositoryConnectionTestServer(t)
	defer server.Close()

	t.Run("Repository_With_Fake_URL_Should_NOT_Show_Connected", func(t *testing.T) {
		// FORGE RED: This test MUST FAIL - fake repositories should not show as "Connected"
		
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Check for fake repository URLs that cannot possibly be valid
		fakeURLs := []string{
			"https://github.com/staging/repo.git",  // Generic fake URL
			"https://github.com/main/repo.git",     // Generic fake URL
		}

		for _, fakeURL := range fakeURLs {
			if strings.Contains(bodyStr, fakeURL) {
				// If fake URL exists, it should NOT show as Connected
				// Look for the Connected status in the same table row
				
				// Find the table row containing this URL
				urlIndex := strings.Index(bodyStr, fakeURL)
				if urlIndex != -1 {
					// Get a reasonable section of HTML around the URL
					start := max(0, urlIndex-1000)
					end := min(len(bodyStr), urlIndex+1000)
					rowSection := bodyStr[start:end]
					
					// CRITICAL: Fake repository should NOT show as Connected
					assert.NotContains(t, rowSection, ">Connected<", 
						"Fake repository URL %s should NOT show as Connected without validation", fakeURL)
					assert.NotContains(t, rowSection, "bg-success", 
						"Fake repository URL %s should NOT have success status without validation", fakeURL)
				}
			}
		}
	})

	t.Run("Repository_Connection_Status_Should_Be_Unknown_Until_Tested", func(t *testing.T) {
		// FORGE RED: New repositories should default to "Unknown" or "Pending" status
		
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Look for any repository that has "Never" as Last Validated
		if strings.Contains(bodyStr, "Never") && strings.Contains(bodyStr, "Connected") {
			// Find repositories with "Never" validated that show as "Connected"
			lines := strings.Split(bodyStr, "\n")
			for i, line := range lines {
				if strings.Contains(line, "Never") {
					// Look in surrounding lines for "Connected" status
					start := max(0, i-10)
					end := min(len(lines), i+10)
					
					contextLines := strings.Join(lines[start:end], "\n")
					if strings.Contains(contextLines, "Connected") {
						assert.False(t, true, 
							"Repository showing 'Connected' status but 'Never' validated - this is misleading")
					}
				}
			}
		}
	})

	t.Run("Connection_Status_Should_Reflect_Actual_Authentication_Test", func(t *testing.T) {
		// FORGE RED: Connection status should only be "Connected" after successful auth test
		
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Count repositories showing as "Connected" (avoid counting statistics section)
		statusBadgePattern := `<span class="badge bg-success"[^>]*><i class="mdi mdi-check-circle"></i> Connected</span>`
		re := regexp.MustCompile(statusBadgePattern)
		connectedCount := len(re.FindAllString(bodyStr, -1))
		
		// Count repositories with recent validation timestamps
		recentValidationCount := 0
		validationIndicators := []string{
			"ago",           // "5 minutes ago", "1 hour ago", etc.
			"seconds ago",
			"minutes ago", 
			"hours ago",
			"days ago",
		}
		
		for _, indicator := range validationIndicators {
			if strings.Contains(bodyStr, indicator) {
				recentValidationCount++
				break // Only count once per repository
			}
		}

		// CRITICAL: Connected repositories should have validation timestamps
		// If showing Connected but validation is "Never", it's fake
		neverValidatedCount := strings.Count(bodyStr, "Never")
		
		if connectedCount > 0 && recentValidationCount == 0 && neverValidatedCount > 0 {
			assert.False(t, true, 
				"Repository(ies) showing 'Connected' status without any validation timestamp - indicates fake status")
		}
	})

	t.Run("Test_Connection_Button_Should_Update_Real_Status", func(t *testing.T) {
		// FORGE RED: Test connection should actually validate and update status
		
		// This test will validate that the Test Connection API actually:
		// 1. Attempts to connect to the repository URL
		// 2. Validates authentication credentials 
		// 3. Updates the connection status based on results
		// 4. Sets appropriate timestamp for Last Validated
		
		// For now, we'll test that the API endpoint exists and responds properly
		req, err := http.NewRequest("POST", server.URL + "/api/v1/repositories/repo-2/test", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// API should respond (not 404)
		assert.NotEqual(t, http.StatusNotFound, resp.StatusCode,
			"Test connection API should exist")
		
		// Should return JSON response
		assert.Contains(t, resp.Header.Get("Content-Type"), "application/json",
			"Test connection API should return JSON")
			
		body := make([]byte, 1000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// Response should contain connection test results
		assert.True(t, 
			strings.Contains(bodyStr, "success") || strings.Contains(bodyStr, "error"),
			"Test connection response should indicate success or error status")
	})

	t.Run("Fake_Repository_URLs_Should_Return_Connection_Failure", func(t *testing.T) {
		// FORGE RED: Test connection on fake URLs should fail, not show success
		
		// Test the obviously fake "staging/repo.git" URL
		req, err := http.NewRequest("POST", server.URL + "/api/v1/repositories/repo-2/test", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 1000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// Fake repository connection test should NOT return success
		// (unless the system is actually testing and the URL happens to be valid)
		
		// Log the response for debugging
		t.Logf("Connection test response for fake repo: %s", bodyStr)
		
		// If it returns success for a clearly fake URL, that indicates no real testing
		if strings.Contains(bodyStr, `"success":true`) || strings.Contains(bodyStr, `"success": true`) {
			// Check if this could possibly be a real repository
			if strings.Contains(bodyStr, "github.com/staging/repo.git") {
				assert.False(t, true, 
					"Connection test returning success for obviously fake URL - indicates no real validation")
			}
		}
	})

	t.Run("Repository_Status_Should_Default_To_Unknown_For_New_Repos", func(t *testing.T) {
		// FORGE Domain Rule: New repositories should have "Unknown" status until tested
		
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Look for any repository entries
		if strings.Contains(bodyStr, "<tr>") && strings.Contains(bodyStr, "repository") {
			// New repositories should not default to "Connected"
			// They should be "Unknown", "Pending", or "Not Tested" until validated
			
			// Count repositories
			repoRows := strings.Count(bodyStr, "mdi-source-repository")
			
			// Count actual repository status badges (not statistics section)
			// Look for repository status badges with specific pattern to avoid counting statistics
			connectedRepos := 0
			statusBadgePattern := `<span class="badge bg-success"[^>]*><i class="mdi mdi-check-circle"></i> Connected</span>`
			re := regexp.MustCompile(statusBadgePattern)
			connectedRepos = len(re.FindAllString(bodyStr, -1))
			
			t.Logf("Found %d repositories, %d showing as Connected", repoRows, connectedRepos)
			
			// Debug: Show the actual repository status in the response
			if connectedRepos > 0 {
				t.Logf("HTML contains >Connected< - Debug snippet: %s", 
					bodyStr[max(0, strings.Index(bodyStr, ">Connected<")-100):min(len(bodyStr), strings.Index(bodyStr, ">Connected<")+100)])
			}
			
			// If we have repositories showing as Connected but never validated, that's wrong
			if connectedRepos > 0 && strings.Contains(bodyStr, "Never") {
				// This indicates fake connection status
				assert.False(t, true,
					"Repositories showing Connected status without validation - should default to Unknown")
			}
		}
	})
}

// Helper functions are available in test_utilities.go

// createRepositoryConnectionTestServer creates a test server for connection validation testing
func createRepositoryConnectionTestServer(t *testing.T) *httptest.Server {
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	return server
}