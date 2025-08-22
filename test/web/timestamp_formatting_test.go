package web

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FORGE TDD RED PHASE: Comprehensive Timestamp Formatting Validation Tests
// Issue #8: Recent Activity Timestamps Show Ugly Go Format Instead of Human-Readable Time
//
// These tests define the DESIRED state for timestamp display across all pages
// CURRENT ISSUE: Ugly Go timestamp format instead of human-readable format
//
// EXPECTED FAILURES (RED PHASE):
// - Ugly Go timestamp formats are currently displayed: "2025-08-21 18:44:57.310402794 +0000 UTC m=+226.942670691"
// - Missing human-readable relative time: "5 minutes ago", "1 hour ago"
// - Inconsistent timestamp formatting across pages
// - No timezone handling clarity

func TestRecentActivityTimestampFormatting(t *testing.T) {
	// Core test for Issue #8: Recent Activity timestamp display
	
	t.Run("RecentActivity_ShouldNotShowUglyGoFormat", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// RED PHASE: This should FAIL - we expect to find ugly Go timestamps currently
		// Ugly Go format patterns that should NOT be in user interface:
		uglyPatterns := []string{
			`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ (\+|&#43;)\d{4} UTC m=(\+|&#43;)\d+\.\d+`,  // Full ugly with HTML entities
			`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ (\+|&#43;)\d{4} UTC`,                    // Partial ugly with HTML entities
			`m=(\+|&#43;)\d+\.\d+`,                                                             // Monotonic time with HTML entities
			`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ \+\d{4} UTC m=\+\d+\.\d+`,             // Original patterns without HTML encoding
		}
		
		for _, pattern := range uglyPatterns {
			uglyRe := regexp.MustCompile(pattern)
			matches := uglyRe.FindAllString(bodyStr, -1)
			
			// RED PHASE EXPECTATION: This should FAIL (we currently have ugly timestamps)
			require.Equal(t, 0, len(matches), 
				"FAILED AS EXPECTED (RED PHASE): Found ugly Go timestamp format '%s' in Recent Activity. Found matches: %v", 
				pattern, matches)
		}
	})
	
	t.Run("RecentActivity_ShouldShowHumanReadableTime", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Check if Recent Activity section exists
		if !strings.Contains(bodyStr, "Recent Activity") {
			t.Skip("Recent Activity section not found - may be empty")
			return
		}
		
		// RED PHASE: These patterns should be found but currently aren't
		// Expected human-readable timestamp formats:
		humanReadablePatterns := []string{
			`\d+ minutes? ago`,           // "5 minutes ago", "1 minute ago"
			`\d+ hours? ago`,             // "2 hours ago", "1 hour ago"
			`\d+ days? ago`,              // "3 days ago", "1 day ago"
			`\d+ weeks? ago`,             // "2 weeks ago", "1 week ago"
			`(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) \d{1,2}`, // "Aug 21"
			`\d{1,2}:\d{2} (AM|PM)`,     // "6:44 PM"
			`(Today|Yesterday)`,          // "Today", "Yesterday"
			`just now`,                   // "just now" for very recent
		}
		
		humanTimestampFound := false
		for _, pattern := range humanReadablePatterns {
			humanRe := regexp.MustCompile(pattern)
			matches := humanRe.FindAllString(bodyStr, -1)
			if len(matches) > 0 {
				humanTimestampFound = true
				t.Logf("Found human-readable timestamps: %v", matches)
			}
		}
		
		// RED PHASE EXPECTATION: This should FAIL (we don't have human-readable timestamps yet)
		require.True(t, humanTimestampFound, 
			"FAILED AS EXPECTED (RED PHASE): No human-readable timestamps found in Recent Activity section")
	})
}

func TestTimestampFormattingConsistencyAcrossPages(t *testing.T) {
	// Comprehensive test for timestamp consistency across all pages
	
	pages := []struct {
		url         string
		name        string
		expectsTime bool
	}{
		{"http://localhost:8080/", "Dashboard", true},
		{"http://localhost:8080/crds/vpcs", "VPCs List", true},
		{"http://localhost:8080/crds/connections", "Connections List", true},
		{"http://localhost:8080/crds/servers", "Servers List", true},
		{"http://localhost:8080/crds/external-attachments", "External Attachments", true},
		{"http://localhost:8080/crds/vpc-peerings", "VPC Peerings", true},
		{"http://localhost:8080/crds/external-peerings", "External Peerings", true},
		{"http://localhost:8080/crds/external-systems", "External Systems", true},
		{"http://localhost:8080/crds/ipv4-namespaces", "IPv4 Namespaces", true},
		{"http://localhost:8080/crds/vlan-namespaces", "VLAN Namespaces", true},
		{"http://localhost:8080/crds/switch-groups", "Switch Groups", true},
		{"http://localhost:8080/crds/vpc-attachments", "VPC Attachments", true},
		{"http://localhost:8080/fabrics", "Fabrics List", true},
	}
	
	for _, page := range pages {
		t.Run(page.name+"_TimestampConsistency", func(t *testing.T) {
			resp, err := http.Get(page.url)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// RED PHASE: Should find ugly timestamps on pages that display time data
			uglyTimestampRe := regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}(\.\d+)? \+\d{4} UTC`)
			uglyMatches := uglyTimestampRe.FindAllString(bodyStr, -1)
			
			if page.expectsTime && len(uglyMatches) > 0 {
				// RED PHASE EXPECTATION: Finding ugly timestamps is the current problematic state
				t.Logf("FOUND EXPECTED UGLY TIMESTAMPS (RED PHASE) on %s page: %v", page.name, uglyMatches)
			}
			
			// RED PHASE: Should not find human-readable timestamps yet
			require.Equal(t, 0, len(uglyMatches), 
				"FAILED AS EXPECTED (RED PHASE): Found ugly Go timestamp format on %s page", page.name)
		})
	}
}

func TestLastSyncTimestampFormatting(t *testing.T) {
	// Test "Last Sync" columns across CRD pages
	
	crdPages := []struct {
		url  string
		name string
	}{
		{"http://localhost:8080/crds/vpcs", "VPCs"},
		{"http://localhost:8080/crds/connections", "Connections"},
		{"http://localhost:8080/crds/servers", "Servers"},
		{"http://localhost:8080/crds/vpc-peerings", "VPC Peerings"},
		{"http://localhost:8080/crds/external-attachments", "External Attachments"},
	}
	
	for _, page := range crdPages {
		t.Run(page.name+"_LastSyncFormat", func(t *testing.T) {
			resp, err := http.Get(page.url)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// Check if page has "Last Sync" column
			if !strings.Contains(bodyStr, "Last Sync") {
				t.Skip("Page does not have Last Sync column")
				return
			}
			
			// RED PHASE: Should not find relative time patterns yet (they don't exist)
			relativeSyncPatterns := []string{
				`\d+ minutes? ago`,    // "5 minutes ago"
				`\d+ hours? ago`,      // "2 hours ago"  
				`\d+ days? ago`,       // "3 days ago"
				`just now`,            // "just now"
				`Never synced`,        // "Never synced"
			}
			
			relativeSyncFound := false
			for _, pattern := range relativeSyncPatterns {
				syncRe := regexp.MustCompile(pattern)
				if syncRe.MatchString(bodyStr) {
					relativeSyncFound = true
					break
				}
			}
			
			// RED PHASE EXPECTATION: This should FAIL (no relative sync times implemented yet)
			require.True(t, relativeSyncFound, 
				"FAILED AS EXPECTED (RED PHASE): No human-readable Last Sync times found on %s page", page.name)
		})
	}
}

func TestTimestampFunctionalityRequirements(t *testing.T) {
	// Test functional requirements for timestamp behavior
	
	t.Run("Timezone_ShouldBeIndicatedClearly", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// RED PHASE: Should find clear timezone indication
		timezonePatterns := []string{
			`\(UTC\)`,          // "(UTC)"
			`\(Local\)`,        // "(Local)"
			`UTC`,              // "UTC" indicator
			`Local time`,       // "Local time" indicator
		}
		
		timezoneIndicated := false
		for _, pattern := range timezonePatterns {
			tzRe := regexp.MustCompile(pattern)
			if tzRe.MatchString(bodyStr) {
				timezoneIndicated = true
				break
			}
		}
		
		// RED PHASE EXPECTATION: This should FAIL (no clear timezone indication)
		require.True(t, timezoneIndicated, 
			"FAILED AS EXPECTED (RED PHASE): No clear timezone indication found")
	})
	
	t.Run("RecentTimestamps_ShouldUseRelativeFormat", func(t *testing.T) {
		// Test that timestamps within last 24 hours use relative format
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// RED PHASE: Look for relative time patterns for recent activity
		recentPatterns := []string{
			`\d+ seconds? ago`,
			`\d+ minutes? ago`,
			`\d+ hours? ago`,
			`just now`,
		}
		
		hasRecentRelativeTime := false
		for _, pattern := range recentPatterns {
			recentRe := regexp.MustCompile(pattern)
			if recentRe.MatchString(bodyStr) {
				hasRecentRelativeTime = true
				break
			}
		}
		
		// RED PHASE EXPECTATION: This should FAIL (no relative time formatting)
		require.True(t, hasRecentRelativeTime, 
			"FAILED AS EXPECTED (RED PHASE): No relative time formatting found for recent timestamps")
	})
	
	t.Run("OldTimestamps_ShouldUseAbsoluteFormat", func(t *testing.T) {
		// Test that old timestamps (>24 hours) use absolute format
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// RED PHASE: Look for absolute time patterns for older activity
		absolutePatterns := []string{
			`(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) \d{1,2}, \d{4}`,  // "Aug 21, 2025"
			`\d{1,2}:\d{2} (AM|PM)`,                                            // "6:44 PM"
			`(Monday|Tuesday|Wednesday|Thursday|Friday|Saturday|Sunday)`,        // "Monday"
		}
		
		hasAbsoluteTime := false
		for _, pattern := range absolutePatterns {
			absRe := regexp.MustCompile(pattern)
			if absRe.MatchString(bodyStr) {
				hasAbsoluteTime = true
				break
			}
		}
		
		// RED PHASE EXPECTATION: This should FAIL (no absolute time formatting)
		require.True(t, hasAbsoluteTime, 
			"FAILED AS EXPECTED (RED PHASE): No absolute time formatting found for older timestamps")
	})
}

func TestTimestampEdgeCases(t *testing.T) {
	// Test edge cases and error conditions
	
	t.Run("VeryRecentTimestamps_ShouldShowJustNow", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// RED PHASE: Should handle very recent timestamps (< 1 minute)
		veryRecentPatterns := []string{
			`just now`,
			`a few seconds ago`,
			`less than a minute ago`,
		}
		
		hasVeryRecentHandling := false
		for _, pattern := range veryRecentPatterns {
			recentRe := regexp.MustCompile(pattern)
			if recentRe.MatchString(bodyStr) {
				hasVeryRecentHandling = true
				break
			}
		}
		
		// RED PHASE EXPECTATION: This should FAIL (no very recent time handling)
		require.True(t, hasVeryRecentHandling, 
			"FAILED AS EXPECTED (RED PHASE): No 'just now' handling for very recent timestamps")
	})
	
	t.Run("MissingTimestamps_ShouldShowNeverSynced", func(t *testing.T) {
		// Test handling of null/missing timestamps
		pages := []string{
			"http://localhost:8080/crds/vpcs",
			"http://localhost:8080/crds/connections",
		}
		
		for _, pageURL := range pages {
			resp, err := http.Get(pageURL)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// RED PHASE: Should handle missing timestamps gracefully
			missingTimestampPatterns := []string{
				`Never synced`,
				`No sync data`,
				`Unknown`,
				`N/A`,
			}
			
			hasMissingHandling := false
			for _, pattern := range missingTimestampPatterns {
				missingRe := regexp.MustCompile(pattern)
				if missingRe.MatchString(bodyStr) {
					hasMissingHandling = true
					break
				}
			}
			
			// RED PHASE EXPECTATION: This should FAIL (no missing timestamp handling)
			require.True(t, hasMissingHandling, 
				"FAILED AS EXPECTED (RED PHASE): No handling for missing timestamps on page %s", pageURL)
		}
	})
	
	t.Run("InvalidTimestamps_ShouldShowErrorState", func(t *testing.T) {
		// Test handling of invalid timestamp data
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// RED PHASE: Should not find invalid timestamp representations
		invalidTimestampPatterns := []string{
			`0001-01-01`,       // Go zero time
			`1970-01-01`,       // Unix epoch
			`Invalid date`,     // Error states
			`<no value>`,       // Template errors
		}
		
		hasInvalidTimestamps := false
		for _, pattern := range invalidTimestampPatterns {
			invalidRe := regexp.MustCompile(pattern)
			if invalidRe.MatchString(bodyStr) {
				hasInvalidTimestamps = true
				t.Logf("Found invalid timestamp pattern: %s", pattern)
			}
		}
		
		// RED PHASE EXPECTATION: Should not have invalid timestamp representations
		require.False(t, hasInvalidTimestamps, 
			"FAILED AS EXPECTED (RED PHASE): Found invalid timestamp representations")
	})
}

func TestTimestampUserExperienceRequirements(t *testing.T) {
	// Test UX requirements for network operations monitoring
	
	t.Run("NetworkOps_TimestampsShouldSupportOperationalMonitoring", func(t *testing.T) {
		// For network operations, timestamps should help operators understand:
		// - How recent an event was (operational urgency)
		// - Pattern recognition (when things typically happen)
		// - Trend analysis (improving vs degrading)
		
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// RED PHASE: Should support operational time awareness
		operationalTimePatterns := []string{
			`\d+ minutes? ago`,    // Immediate operational context
			`\d+ hours? ago`,      // Recent operational context  
			`last (hour|day)`,     // Trend context
			`(Today|Yesterday)`,   // Pattern context
		}
		
		hasOperationalContext := false
		for _, pattern := range operationalTimePatterns {
			opRe := regexp.MustCompile(pattern)
			if opRe.MatchString(bodyStr) {
				hasOperationalContext = true
				break
			}
		}
		
		// RED PHASE EXPECTATION: This should FAIL (no operational time context)
		require.True(t, hasOperationalContext, 
			"FAILED AS EXPECTED (RED PHASE): No operational time context for network monitoring")
	})
	
	t.Run("TimestampAccessibility_ShouldHaveProperAttributes", func(t *testing.T) {
		// Test that timestamps have proper accessibility attributes
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// RED PHASE: Should have accessibility attributes for timestamps
		accessibilityPatterns := []string{
			`title="[^"]*\d{4}-\d{2}-\d{2}[^"]*"`,  // title attribute with full timestamp
			`datetime="[^"]*"`,                      // datetime attribute
			`aria-label="[^"]*time[^"]*"`,          // aria-label for screen readers
		}
		
		hasAccessibility := false
		for _, pattern := range accessibilityPatterns {
			accRe := regexp.MustCompile(pattern)
			if accRe.MatchString(bodyStr) {
				hasAccessibility = true
				break
			}
		}
		
		// RED PHASE EXPECTATION: This should FAIL (no accessibility attributes)
		require.True(t, hasAccessibility, 
			"FAILED AS EXPECTED (RED PHASE): No accessibility attributes for timestamps")
	})
}

// Integration test to validate end-to-end timestamp functionality
func TestTimestampIntegrationScenario(t *testing.T) {
	t.Run("EndToEnd_TimestampUserJourney", func(t *testing.T) {
		// Simulate a network operator checking system status
		// 1. Check dashboard for recent activity
		// 2. Check VPC sync status 
		// 3. Check connection last sync times
		// All should show consistent, human-readable timestamps
		
		journeyPages := []struct {
			url     string
			name    string
			context string
		}{
			{"http://localhost:8080/", "Dashboard", "Recent system activity overview"},
			{"http://localhost:8080/crds/vpcs", "VPCs", "VPC synchronization status"},
			{"http://localhost:8080/crds/connections", "Connections", "Connection sync monitoring"},
		}
		
		for _, page := range journeyPages {
			t.Run(page.name+"_UserJourney", func(t *testing.T) {
				resp, err := http.Get(page.url)
				require.NoError(t, err)
				defer resp.Body.Close()
				
				body, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				bodyStr := string(body)
				
				// RED PHASE: Comprehensive validation of user-facing timestamp quality
				
				// 1. No ugly technical formats
				uglyRe := regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ \+\d{4} UTC`)
				uglyMatches := uglyRe.FindAllString(bodyStr, -1)
				require.Equal(t, 0, len(uglyMatches), 
					"FAILED AS EXPECTED (RED PHASE): %s page shows ugly timestamps for %s", page.name, page.context)
				
				// 2. Presence of human-readable formats
				humanRe := regexp.MustCompile(`(\d+ (minutes?|hours?|days?) ago|just now|(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) \d{1,2})`)
				humanMatches := humanRe.FindAllString(bodyStr, -1)
				require.Greater(t, len(humanMatches), 0, 
					"FAILED AS EXPECTED (RED PHASE): %s page lacks human-readable timestamps for %s", page.name, page.context)
				
				// 3. Operational context clarity
				if strings.Contains(bodyStr, "Recent Activity") || strings.Contains(bodyStr, "Last Sync") {
					operationalRe := regexp.MustCompile(`(ago|now|Today|Yesterday|Never|minutes|hours)`)
					opMatches := operationalRe.FindAllString(bodyStr, -1)
					require.Greater(t, len(opMatches), 0, 
						"FAILED AS EXPECTED (RED PHASE): %s page lacks operational time context for %s", page.name, page.context)
				}
			})
		}
	})
}

// Benchmark test to ensure timestamp formatting doesn't impact performance
func BenchmarkTimestampFormatting(b *testing.B) {
	// Benchmark current timestamp rendering performance
	for i := 0; i < b.N; i++ {
		resp, err := http.Get("http://localhost:8080/")
		if err != nil {
			b.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
		
		// Basic timestamp pattern detection (simulate processing)
		_ = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`).FindAllString(string(body), -1)
	}
}

// Test helper functions for timestamp validation
func containsHumanReadableTime(content string) bool {
	patterns := []string{
		`\d+ (second|minute|hour|day|week|month|year)s? ago`,
		`(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) \d{1,2}`,
		`\d{1,2}:\d{2} (AM|PM)`,
		`(Today|Yesterday|just now)`,
	}
	
	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, content); matched {
			return true
		}
	}
	return false
}

func containsUglyGoTimestamp(content string) bool {
	patterns := []string{
		`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ \+\d{4} UTC m=\+\d+\.\d+`,
		`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ \+\d{4} UTC`,
		`m=\+\d+\.\d+`,
	}
	
	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, content); matched {
			return true
		}
	}
	return false
}

func extractTimestampContext(content, timestampPattern string) []string {
	// Extract surrounding context for timestamp analysis
	re := regexp.MustCompile(fmt.Sprintf(`(.{0,50})%s(.{0,50})`, timestampPattern))
	matches := re.FindAllStringSubmatch(content, -1)
	
	var contexts []string
	for _, match := range matches {
		if len(match) >= 3 {
			contexts = append(contexts, strings.TrimSpace(match[1]+" [TIMESTAMP] "+match[2]))
		}
	}
	return contexts
}

// Test documentation helper
func init() {
	// This test file implements FORGE TDD RED PHASE for Issue #8
	// Expected behavior: ALL TESTS SHOULD FAIL initially
	// 
	// Current problematic timestamp format:
	// "2025-08-21 18:44:57.310402794 +0000 UTC m=+226.942670691"
	//
	// Expected improved formats:
	// - "5 minutes ago" (for recent)
	// - "Aug 21, 6:44 PM" (for older)
	// - "just now" (for very recent)
	// - "Never synced" (for missing)
	//
	// Next phase: Implementation to make these tests pass (GREEN PHASE)
}