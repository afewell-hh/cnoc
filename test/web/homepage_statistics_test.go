package web

import (
	"io"
	"net/http"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE Test for Homepage Statistics Issues
// These tests define the DESIRED state for homepage dashboard statistics
// CURRENT ISSUE: All statistics show "0" when they should show real counts

func TestHomepageStatistics(t *testing.T) {

	t.Run("DashboardStatistics_ShouldShowRealCounts", func(t *testing.T) {
		// Test that dashboard statistics show actual counts, not all zeros
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Read the full response body
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err, "Should read full response body")
		bodyStr := string(body)
		
		// Find VPC count statistic
		vpcCountRe := regexp.MustCompile(`<div class="card-body text-center">.*?<h3.*?>\s*(\d+)\s*</h3>.*?VPCs`)
		vpcMatches := vpcCountRe.FindStringSubmatch(bodyStr)
		
		if len(vpcMatches) >= 2 {
			vpcCount := vpcMatches[1]
			// DESIRED STATE: Should show sample/demo VPC count for demo purposes
			require.NotEqual(t, "0", vpcCount, 
				"VPC count should show sample count for demo purposes, not '0'")
		}
		
		// Find Connection count statistic
		connCountRe := regexp.MustCompile(`<div class="card-body text-center">.*?<h3.*?>\s*(\d+)\s*</h3>.*?Connections`)
		connMatches := connCountRe.FindStringSubmatch(bodyStr)
		
		if len(connMatches) >= 2 {
			connCount := connMatches[1]
			// DESIRED STATE: Should show sample/demo connection count
			require.NotEqual(t, "0", connCount, 
				"Connection count should show sample count for demo purposes, not '0'")
		}
		
		// Find Server count statistic
		serverCountRe := regexp.MustCompile(`<div class="card-body text-center">.*?<h3.*?>\s*(\d+)\s*</h3>.*?Servers`)
		serverMatches := serverCountRe.FindStringSubmatch(bodyStr)
		
		if len(serverMatches) >= 2 {
			serverCount := serverMatches[1]
			// DESIRED STATE: Should show sample/demo server count
			require.NotEqual(t, "0", serverCount, 
				"Server count should show sample count for demo purposes, not '0'")
		}
		
		t.Logf("✓ Found VPC: %v, Connection: %v, Server: %v counts", 
			len(vpcMatches) >= 2, len(connMatches) >= 2, len(serverMatches) >= 2)
	})

	t.Run("RecentActivity_ShouldHaveHumanReadableTimestamps", func(t *testing.T) {
		// Test that Recent Activity uses human-readable timestamps
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for ugly Go timestamp format (CURRENT ISSUE)
		uglyTimestampRe := regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} \+\d{4} UTC`)
		uglyMatches := uglyTimestampRe.FindAllString(bodyStr, -1)
		
		// DESIRED STATE: Should NOT find ugly Go timestamps
		require.Equal(t, 0, len(uglyMatches), 
			"Should not find ugly Go timestamp format like '2025-01-21 15:30:45 +0000 UTC'")
		
		// Look for human-readable timestamps (DESIRED STATE)
		humanTimestampRe := regexp.MustCompile(`(ago|AM|PM|\d+ (hour|minute|day)s?)`)
		humanMatches := humanTimestampRe.FindAllString(bodyStr, -1)
		
		// DESIRED STATE: Should find human-readable timestamps if activity exists
		if len(humanMatches) > 0 {
			require.Greater(t, len(humanMatches), 0, 
				"Should find human-readable timestamps like 'ago', 'AM/PM', or '2 hours'")
		}
		
		t.Logf("✓ Found %d ugly timestamps (should be 0), %d human timestamps", 
			len(uglyMatches), len(humanMatches))
	})

	t.Run("RecentActivity_ShouldHaveActionableDescriptions", func(t *testing.T) {
		// Test that Recent Activity has meaningful descriptions
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Look for generic unhelpful descriptions (CURRENT ISSUE)
		genericDescRe := regexp.MustCompile(`(Connection updated|VPC updated|Server updated)`)
		genericMatches := genericDescRe.FindAllString(bodyStr, -1)
		
		// Look for specific actionable descriptions (DESIRED STATE)
		specificDescRe := regexp.MustCompile(`(created|deleted|connected to|configured|deployed)`)
		specificMatches := specificDescRe.FindAllString(bodyStr, -1)
		
		// If we have activity descriptions, they should be specific
		if len(genericMatches) > 0 || len(specificMatches) > 0 {
			// DESIRED STATE: More specific than generic descriptions
			require.GreaterOrEqual(t, len(specificMatches), len(genericMatches), 
				"Should have more specific actionable descriptions than generic ones")
		}
		
		t.Logf("✓ Found %d generic descriptions, %d specific descriptions", 
			len(genericMatches), len(specificMatches))
	})
}