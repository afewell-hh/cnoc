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

// createVisualTestServer creates a test server for visual design validation
func createVisualTestServer(t *testing.T) *httptest.Server {
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	return server
}

func TestRepositoryActionButtonsVisualDesign(t *testing.T) {
	server := createVisualTestServer(t)
	defer server.Close()

	t.Run("Action_Buttons_Should_Not_Look_Like_Flat_Multicolor_Bar", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Test that buttons are NOT using btn-group which creates a flat bar appearance
		// Instead they should be individual buttons with proper spacing
		btnGroupCount := strings.Count(bodyStr, `btn-group`)
		t.Logf("Found %d btn-group instances - this creates flat bar appearance", btnGroupCount)
		
		// FAILING TEST: This should be 0 for proper individual button design
		// btn-group makes buttons appear as a connected multicolor bar
		assert.Equal(t, 0, btnGroupCount, 
			"Action buttons should NOT use btn-group class as it creates confusing flat multicolor bar appearance")
	})

	t.Run("Action_Buttons_Should_Have_Individual_Button_Styling", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Buttons should be individually spaced, not connected
		// Should use margin classes like 'me-1' or 'mx-1' for spacing
		hasSpacing := strings.Contains(bodyStr, `me-1`) || 
					  strings.Contains(bodyStr, `mx-1`) || 
					  strings.Contains(bodyStr, `ms-1`)
		
		assert.True(t, hasSpacing,
			"Action buttons should have proper spacing classes (me-1, mx-1, ms-1) to appear as individual buttons")
	})

	t.Run("Action_Buttons_Should_Have_Clear_Visual_Indication_They_Are_Buttons", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should have text labels that make it clear these are buttons
		testButtonsWithText := strings.Count(bodyStr, `<span class="d-none d-xl-inline ms-1">Test</span>`)
		editButtonsWithText := strings.Count(bodyStr, `<span class="d-none d-xl-inline ms-1">Edit</span>`)
		deleteButtonsWithText := strings.Count(bodyStr, `<span class="d-none d-xl-inline ms-1">Delete</span>`)

		assert.True(t, testButtonsWithText > 0 && editButtonsWithText > 0 && deleteButtonsWithText > 0,
			"Action buttons should have visible text labels on larger screens to clearly indicate they are buttons")
	})

	t.Run("Action_Buttons_Should_Not_Require_Guessing_What_They_Do", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should have tooltips that explain functionality
		hasDescriptiveTooltips := strings.Contains(bodyStr, `title="Test repository connection"`) &&
								 strings.Contains(bodyStr, `title="Edit repository settings"`) &&
								 strings.Contains(bodyStr, `title="Delete repository`)

		assert.True(t, hasDescriptiveTooltips,
			"Action buttons must have descriptive tooltips so users don't have to guess what they do")
	})
}

func TestRepositoryDeleteFunctionality(t *testing.T) {
	server := createVisualTestServer(t)
	defer server.Close()

	t.Run("Delete_Button_Should_Not_Return_Not_Implemented_Error", func(t *testing.T) {
		// This test should FAIL until delete functionality is properly implemented
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 1000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should NOT contain "not implemented" error
		hasNotImplementedError := strings.Contains(strings.ToLower(bodyStr), "not implemented")
		assert.False(t, hasNotImplementedError,
			"Delete API should be implemented, not return 'not implemented' error. Got response: %s", bodyStr)
	})

	t.Run("Delete_Button_Should_Handle_Repository_Deletion_Properly", func(t *testing.T) {
		// Test that delete API responds appropriately (either success or proper error)
		req, err := http.NewRequest("DELETE", server.URL + "/api/v1/repositories/repo-1", nil)
		require.NoError(t, err)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return proper HTTP status codes
		validStatusCodes := []int{200, 204, 404, 409} // Success, No Content, Not Found, or Conflict
		isValidStatus := false
		for _, validCode := range validStatusCodes {
			if resp.StatusCode == validCode {
				isValidStatus = true
				break
			}
		}

		assert.True(t, isValidStatus,
			"Delete API should return proper HTTP status code (200, 204, 404, 409), got: %d", resp.StatusCode)
	})
}

func TestRepositoryButtonsLookLikeProperGUIElements(t *testing.T) {
	server := createVisualTestServer(t)
	defer server.Close()

	t.Run("Action_Buttons_Should_Look_Like_Standard_GUI_Buttons", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should use standard Bootstrap button classes (small variant for compact display)
		// Check for btn-sm btn-primary (with possible extra classes like btn-test-connection)
		hasStandardButtons := strings.Contains(bodyStr, `btn-sm btn-primary`) &&
							  strings.Contains(bodyStr, `btn-sm btn-warning`) &&
							  strings.Contains(bodyStr, `btn-sm btn-danger`)

		assert.True(t, hasStandardButtons,
			"Action buttons should use standard Bootstrap button classes")

		// Should NOT look like a flat bar - buttons should be separate
		// This tests the fundamental user complaint about visual appearance
		hasConnectedBarAppearance := strings.Contains(bodyStr, `btn-group`)
		assert.False(t, hasConnectedBarAppearance,
			"Action buttons should NOT use btn-group as it creates a flat connected bar that doesn't look like standard GUI buttons")
	})

	t.Run("Action_Buttons_Should_Be_Recognizable_As_Interactive_Elements", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()

		body := make([]byte, 100000)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])

		// Should have proper button elements and anchor elements
		buttonElements := strings.Count(bodyStr, `<button class="btn`)
		anchorElements := strings.Count(bodyStr, `<a href=`)

		assert.True(t, buttonElements > 0 && anchorElements > 0,
			"Should have proper HTML button and anchor elements that browsers render as interactive GUI elements")
	})
}