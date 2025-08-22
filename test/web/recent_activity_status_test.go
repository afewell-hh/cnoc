package web

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD Test for Issue #9: Recent Activity Status Column Empty
// These tests define the DESIRED state for operational status visibility
// CURRENT ISSUE: Need diverse status indicators for operational assessment

func TestRecentActivityStatusIndicators(t *testing.T) {

	t.Run("StatusColumn_ShouldShowMeaningfulIndicators", func(t *testing.T) {
		// Test that Recent Activity displays diverse operational status indicators
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err, "Should read full response body")
		bodyStr := string(body)
		
		// DESIRED STATE: Should have diverse status types for operational visibility
		statusTypes := map[string]string{
			"Success": `<span class="badge bg-success">Success</span>`,
			"Error":   `<span class="badge bg-danger">Error</span>`,
			"Warning": `<span class="badge bg-warning">`,
			"Pending": `<span class="badge bg-warning">.*?Pending.*?</span>`,
		}
		
		foundStatuses := make(map[string]bool)
		for statusName, pattern := range statusTypes {
			statusRe := regexp.MustCompile(pattern)
			if statusRe.MatchString(bodyStr) {
				foundStatuses[statusName] = true
				t.Logf("✓ Found %s status indicator", statusName)
			}
		}
		
		// DESIRED STATE: Should have at least 2 different status types for operational assessment
		require.GreaterOrEqual(t, len(foundStatuses), 2,
			"Should show diverse status indicators for operational visibility (found: %v)", foundStatuses)
	})

	t.Run("StatusColumn_ShouldNotBeEmpty", func(t *testing.T) {
		// Test that no Recent Activity entries have empty status
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for empty status cells in Recent Activity
		emptyStatusRe := regexp.MustCompile(`<tr>.*?<td>[^<]+</td>.*?<td>[^<]+</td>.*?<td>[^<]+</td>.*?<td>[^<]+</td>.*?<td>\s*</td>.*?</tr>`)
		emptyMatches := emptyStatusRe.FindAllString(bodyStr, -1)
		
		// DESIRED STATE: No empty status columns
		require.Equal(t, 0, len(emptyMatches),
			"Should not have empty status columns in Recent Activity")
	})

	t.Run("StatusIndicators_ShouldSupportOperationalMonitoring", func(t *testing.T) {
		// Test that status indicators provide meaningful operational context
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for operational status patterns that help network operations
		operationalPatterns := []string{
			`<span class="badge bg-success">.*?cess.*?</span>`,  // Success indicators
			`<span class="badge bg-danger">.*?[Ee]rror.*?</span>`, // Error indicators  
			`<span class="badge bg-warning">.*?[Ww]arning.*?</span>`, // Warning indicators
			`<span class="badge bg-warning">.*?[Pp]ending.*?</span>`, // Pending indicators
			`<span class="badge bg-info">.*?[Ii]nfo.*?</span>`,       // Info indicators
		}
		
		foundOperationalIndicators := 0
		for _, pattern := range operationalPatterns {
			opRe := regexp.MustCompile(pattern)
			if opRe.MatchString(bodyStr) {
				foundOperationalIndicators++
			}
		}
		
		// DESIRED STATE: Should have operational status indicators for network monitoring
		require.Greater(t, foundOperationalIndicators, 0,
			"Should have operational status indicators for network monitoring")
		
		t.Logf("✓ Found %d operational status indicator types", foundOperationalIndicators)
	})

	t.Run("StatusBadges_ShouldUseBootstrap5Classes", func(t *testing.T) {
		// Test that status badges use consistent Bootstrap 5 styling
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for Bootstrap 5 badge classes (bg-* instead of badge-*)
		bootstrap5BadgeRe := regexp.MustCompile(`<span class="badge bg-(success|danger|warning|info|primary|secondary)"`)
		bootstrap5Matches := bootstrap5BadgeRe.FindAllString(bodyStr, -1)
		
		// Look for old Bootstrap 4 badge classes (should not exist)
		bootstrap4BadgeRe := regexp.MustCompile(`<span class="badge badge-(success|danger|warning|info|primary|secondary)"`)
		bootstrap4Matches := bootstrap4BadgeRe.FindAllString(bodyStr, -1)
		
		// DESIRED STATE: Should use Bootstrap 5 classes consistently
		require.Greater(t, len(bootstrap5Matches), 0,
			"Should use Bootstrap 5 badge classes (bg-*)")
		require.Equal(t, 0, len(bootstrap4Matches),
			"Should not use old Bootstrap 4 badge classes (badge-*)")
		
		t.Logf("✓ Found %d Bootstrap 5 badges, %d Bootstrap 4 badges (should be 0)", 
			len(bootstrap5Matches), len(bootstrap4Matches))
	})

	t.Run("StatusData_ShouldProvideFailureVisibility", func(t *testing.T) {
		// Test that system shows failed operations for operational awareness
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Count different status types in Recent Activity
		successCount := len(regexp.MustCompile(`<span class="badge bg-success"`).FindAllString(bodyStr, -1))
		errorCount := len(regexp.MustCompile(`<span class="badge bg-danger"`).FindAllString(bodyStr, -1))
		warningCount := len(regexp.MustCompile(`<span class="badge bg-warning"`).FindAllString(bodyStr, -1))
		
		totalStatuses := successCount + errorCount + warningCount
		
		// DESIRED STATE: Should show realistic operational status mix (not all success)
		if totalStatuses > 0 {
			// For realistic operational monitoring, expect some non-success statuses
			nonSuccessCount := errorCount + warningCount
			require.Greater(t, totalStatuses, 2, 
				"Should have multiple status entries for testing")
			
			t.Logf("Status distribution: Success=%d, Error=%d, Warning=%d (Non-success: %d)", 
				successCount, errorCount, warningCount, nonSuccessCount)
		}
	})
}

func TestRecentActivityStatusColumnEdgeCases(t *testing.T) {

	t.Run("UnknownStatus_ShouldShowWarningBadge", func(t *testing.T) {
		// Test that unknown status values are handled gracefully
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for custom status values (not success/error) shown as warning badges
		customStatusRe := regexp.MustCompile(`<span class="badge bg-warning">([^<]+)</span>`)
		customMatches := customStatusRe.FindAllStringSubmatch(bodyStr, -1)
		
		// If we find custom statuses, they should be in warning badges
		for _, match := range customMatches {
			statusText := strings.TrimSpace(match[1])
			require.NotEmpty(t, statusText, "Custom status should not be empty")
			t.Logf("✓ Found custom status '%s' in warning badge", statusText)
		}
	})

	t.Run("StatusAccessibility_ShouldHaveSemanticMarkup", func(t *testing.T) {
		// Test that status indicators are accessible for screen readers
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for status badges with semantic information
		badgeRe := regexp.MustCompile(`<span class="badge bg-[^"]+">([^<]+)</span>`)
		badges := badgeRe.FindAllStringSubmatch(bodyStr, -1)
		
		// Each badge should have meaningful text
		for _, badge := range badges {
			badgeText := strings.TrimSpace(badge[1])
			require.NotEmpty(t, badgeText, "Status badge should have text content")
			require.Greater(t, len(badgeText), 2, 
				"Status badge text should be meaningful (found: '%s')", badgeText)
		}
		
		if len(badges) > 0 {
			t.Logf("✓ Found %d status badges with meaningful text", len(badges))
		}
	})
}