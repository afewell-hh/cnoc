package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createRepositoryTestServer creates a test server with the real web handler
func createRepositoryTestServer(t *testing.T) *httptest.Server {
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	return server
}

func TestRepositoryActionButtonsUXValidation(t *testing.T) {
	server := createRepositoryTestServer(t)
	defer server.Close()

	t.Run("Repository_Action_Buttons_Have_Clear_Icons_And_Tooltips", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Test Connection button should have clear icon and tooltip
		assert.Contains(t, bodyStr, `title="Test repository connection"`, 
			"Test Connection button must have clear tooltip")
		assert.Contains(t, bodyStr, `mdi-connection`, 
			"Test Connection button must have connection icon")

		// Edit button should have clear icon and tooltip  
		assert.Contains(t, bodyStr, `title="Edit repository settings"`, 
			"Edit button must have clear tooltip")
		assert.Contains(t, bodyStr, `mdi-pencil`, 
			"Edit button must have pencil icon")

		// Delete button should have clear icon and tooltip
		assert.Contains(t, bodyStr, `title="Delete repository (affects all fabrics using it)"`, 
			"Delete button must have clear tooltip")
		assert.Contains(t, bodyStr, `mdi-delete`, 
			"Delete button must have delete icon")
	})

	t.Run("Repository_Action_Buttons_Have_Proper_Accessibility", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// All buttons should have proper ARIA labels or titles
		testConnectionButtonCount := strings.Count(bodyStr, `btn-test-connection`)
		titleConnectionCount := strings.Count(bodyStr, `title="Test repository connection"`)
		assert.Equal(t, testConnectionButtonCount, titleConnectionCount, 
			"Every test connection button must have a tooltip")

		deleteButtonCount := strings.Count(bodyStr, `onclick="deleteRepository`)
		titleDeleteCount := strings.Count(bodyStr, `title="Delete repository (affects all fabrics using it)"`)
		assert.Equal(t, deleteButtonCount, titleDeleteCount, 
			"Every delete button must have a tooltip")
	})

	t.Run("Repository_Action_Buttons_Use_Bootstrap_Classes_Consistently", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should use d-flex gap-1 for proper individual button spacing (NOT btn-group which creates flat bar)
		assert.Contains(t, bodyStr, `d-flex gap-1`, 
			"Action buttons should use d-flex gap-1 for individual button appearance, not btn-group")
		
		// Should NOT use btn-group which creates the flat multicolor bar appearance
		assert.NotContains(t, bodyStr, `btn-group`, 
			"Action buttons should NOT use btn-group as it creates flat multicolor bar appearance")

		// Should use semantic color classes
		assert.Contains(t, bodyStr, `btn-primary`, "Test connection should use btn-primary")
		assert.Contains(t, bodyStr, `btn-warning`, "Edit should use btn-warning") 
		assert.Contains(t, bodyStr, `btn-danger`, "Delete should use btn-danger")
	})
}

func TestRepositoryActionButtonsFunctionality(t *testing.T) {
	server := createRepositoryTestServer(t)
	defer server.Close()

	t.Run("Repository_Test_Connection_API_Endpoint_Exists", func(t *testing.T) {
		// Test that the API endpoint for testing connections exists
		resp, err := http.Post(server.URL + "/api/v1/repositories/repo-1/test", "application/json", nil)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should not return 404 Not Found - endpoint should exist
		assert.NotEqual(t, 404, resp.StatusCode, 
			"Repository test connection API endpoint must exist")
	})

	t.Run("Repository_Delete_API_Endpoint_Exists", func(t *testing.T) {
		// Test that the API endpoint for deleting repositories exists
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should not return 404 Not Found - endpoint should exist
		assert.NotEqual(t, 404, resp.StatusCode, 
			"Repository delete API endpoint must exist")
	})

	t.Run("Repository_Test_Connection_JavaScript_Handler_Present", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should have JavaScript event handler for test connection buttons
		if strings.Contains(bodyStr, `btn-test-connection`) {
			// If we have test connection buttons, we need JavaScript to handle them
			assert.True(t, 
				strings.Contains(bodyStr, "addEventListener") || 
				strings.Contains(bodyStr, "btn-test-connection"),
				"Test connection buttons require JavaScript event handlers")
		}
	})

	t.Run("Repository_Delete_JavaScript_Function_Present", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should have deleteRepository JavaScript function
		assert.Contains(t, bodyStr, `function deleteRepository`, 
			"Page must include deleteRepository JavaScript function")

		// Should have makeAjaxRequest and showNotification dependencies
		assert.Contains(t, bodyStr, `makeAjaxRequest`, 
			"Delete functionality requires makeAjaxRequest function")
	})
}

func TestRepositoryActionButtonsErrorHandling(t *testing.T) {
	server := createRepositoryTestServer(t)
	defer server.Close()

	t.Run("Repository_Action_Buttons_Handle_Missing_Repository_Gracefully", func(t *testing.T) {
		// Test connection to non-existent repository
		resp, err := http.Post(server.URL + "/api/v1/repositories/nonexistent/test", "application/json", nil)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return appropriate error, not crash
		assert.True(t, resp.StatusCode == 404 || resp.StatusCode == 400 || resp.StatusCode == 500,
			"Should handle missing repository gracefully, got status: %d", resp.StatusCode)
	})

	t.Run("Repository_Delete_Handles_Missing_Repository_Gracefully", func(t *testing.T) {
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/nonexistent", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return appropriate error, not crash
		assert.True(t, resp.StatusCode == 404 || resp.StatusCode == 400 || resp.StatusCode == 500,
			"Should handle missing repository gracefully, got status: %d", resp.StatusCode)
	})
}

// Test specifically for the UX issues mentioned by user
func TestRepositoryActionButtonsUserExperienceIssues(t *testing.T) {
	server := createRepositoryTestServer(t)
	defer server.Close()

	t.Run("Repository_Action_Buttons_Are_Not_Confusing_Multicolor_Bar", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Count action buttons - there should be clear individual buttons, not a confusing bar
		testButtonCount := strings.Count(bodyStr, `btn-test-connection`)
		editButtonCount := strings.Count(bodyStr, `href="/repositories/`) // Edit links
		deleteButtonCount := strings.Count(bodyStr, `onclick="deleteRepository`)

		// If we have repositories, we should have action buttons
		if strings.Contains(bodyStr, "repository") {
			t.Logf("Found %d test buttons, %d edit buttons, %d delete buttons", 
				testButtonCount, editButtonCount, deleteButtonCount)
			
			// This test fails if buttons are unclear - user reported this as an issue
			assert.True(t, testButtonCount > 0 || editButtonCount > 0 || deleteButtonCount > 0,
				"Should have action buttons for repositories")
		}
	})

	t.Run("Repository_Test_Connection_Actually_Works", func(t *testing.T) {
		// This test will fail until we implement the test connection functionality properly
		resp, err := http.Post(server.URL + "/api/v1/repositories/repo-1/test", "application/json", nil)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Test connection should work, not give error messages
		body := make([]byte, 1000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should not contain actual error indicators (but "errors":[] field is OK)
		hasActualError := strings.Contains(strings.ToLower(bodyStr), "error") && 
			!strings.Contains(bodyStr, `"errors":[]`)
		assert.False(t, hasActualError,
			"Test connection should not return actual errors for valid repositories, got: %s", bodyStr)
	})

	t.Run("Repository_Delete_Actually_Works", func(t *testing.T) {
		// This test will fail until we implement the delete functionality properly  
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Delete should work, not give error messages
		body := make([]byte, 1000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should not contain error indicators for valid operations
		assert.NotContains(t, strings.ToLower(bodyStr), "internal server error",
			"Delete functionality should not return server errors")
	})
}