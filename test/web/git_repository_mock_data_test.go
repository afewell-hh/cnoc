package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD: Git Repository Mock Data Validation
// Issue: Mock repository data appearing when system should be empty
// User Report: "There is 1 mock git repository record that needs to be removed"

func TestGitRepositoryMockData_NoMockRecords(t *testing.T) {
	// RED: This test should FAIL initially because mock data exists
	
	t.Run("Repository_Page_Should_Show_No_Mock_Data", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Should NOT contain mock repository data
		require.NotContains(t, bodyStr, "Main Configuration Repository",
			"Repository page should NOT contain mock repository 'Main Configuration Repository'")
		
		require.NotContains(t, bodyStr, "https://github.com/company/hedgehog-config",
			"Repository page should NOT contain mock URL")
		
		// Should show "No Git Repositories Configured" message when empty
		if !strings.Contains(bodyStr, "<tr>") || !strings.Contains(bodyStr, "repo-1") {
			// If no table rows with repositories, should show empty state
			require.Contains(t, bodyStr, "No Git Repositories Configured",
				"Empty repository page should show 'No Git Repositories Configured' message")
		}
	})
	
	t.Run("Repository_Count_Should_Be_Zero", func(t *testing.T) {
		// Check dashboard or any page with navigation
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Repository count badge should show 0 (or be empty)
		// Looking for the nav-badge span after Git Repositories
		// pattern := `Git Repositories\s*<span class="nav-badge">(\d+)</span>`
		if strings.Contains(bodyStr, "nav-badge") {
			// If badge exists, it should show 0
			require.Contains(t, bodyStr, `<span class="nav-badge">0</span>`,
				"Repository count badge should show 0 when no repositories exist")
		}
	})
}

func TestGitRepositoryAddButton_Functionality(t *testing.T) {
	// The Add Repository button should trigger a modal
	
	t.Run("Add_Repository_Button_Should_Have_Modal_Trigger", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Check Add Repository button exists with modal trigger
		require.Contains(t, bodyStr, "Add Repository",
			"Page should have 'Add Repository' button")
		
		// Button should have data-bs-toggle="modal" attribute
		require.Contains(t, bodyStr, `data-bs-toggle="modal"`,
			"Add Repository button should have modal toggle attribute")
		
		// Should have target modal
		require.Contains(t, bodyStr, `data-bs-target="#addRepositoryModal"`,
			"Add Repository button should target #addRepositoryModal")
		
		// Modal should exist in the page
		require.Contains(t, bodyStr, `id="addRepositoryModal"`,
			"Page should contain addRepositoryModal element")
		
		// Modal should have form elements
		require.Contains(t, bodyStr, "Repository Name",
			"Add Repository modal should have Repository Name field")
		
		require.Contains(t, bodyStr, "Repository URL",
			"Add Repository modal should have Repository URL field")
	})
}

func TestGitRepositoryAPI_NoMockData(t *testing.T) {
	// API should return empty list, not mock data
	
	t.Run("API_Should_Return_Empty_Repository_List", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/api/v1/repositories")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		require.Equal(t, http.StatusOK, resp.StatusCode,
			"Repository API should return 200 OK")
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		
		var result map[string]interface{}
		err = json.Unmarshal(body, &result)
		
		// If parsing succeeds, check for empty items
		if err == nil {
			if items, ok := result["items"].([]interface{}); ok {
				require.Equal(t, 0, len(items),
					"Repository API should return 0 items when no repositories exist")
			}
			
			if total, ok := result["total"].(float64); ok {
				require.Equal(t, float64(0), total,
					"Repository API should return total of 0")
			}
		}
	})
}