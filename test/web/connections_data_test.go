package web

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// FORGE Test for Issues #4, #5, #6, #7: Connections Data Problems
// These tests define the DESIRED state for connections page data display
// They MUST FAIL until real backend data integration is implemented

func TestConnectionsDataIntegrationReal(t *testing.T) {
	
	t.Run("ConnectionsStatistics_ShouldShowRealData", func(t *testing.T) {
		// Test that connections statistics show real data, not zeros
		resp, err := http.Get("http://localhost:8080/crds/connections")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Read the full response body
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err, "Should read full response body")
		bodyStr := string(body)
		
		// CURRENT ISSUE: All statistics show "0"
		// DESIRED STATE: Statistics should show real data or be calculated from actual connections
		
		// Find total connections statistic (handle potential newlines)
		totalConnRe := regexp.MustCompile(`id="total-connections"[^>]*>(\d+)</h3>`)
		matches := totalConnRe.FindStringSubmatch(bodyStr)
		
		// Debug: Print relevant section of HTML if not found
		if len(matches) != 2 {
			if idx := strings.Index(bodyStr, "total-connections"); idx >= 0 {
				start := max(0, idx-50)
				end := min(len(bodyStr), idx+100)
				t.Logf("Found 'total-connections' at position %d, context: %q", idx, bodyStr[start:end])
				t.Logf("Regex pattern: %q", `id="total-connections"[^>]*>(\d+)</h3>`)
			} else {
				t.Logf("'total-connections' not found in HTML response")
			}
		}
		
		require.Len(t, matches, 2, "Should find total-connections element")
		
		totalConnections := matches[1]
		
		// If there are connections in the table, total should not be "0"
		if strings.Contains(bodyStr, "fabric-connection-01") {
			require.NotEqual(t, "0", totalConnections, 
				"Total connections should not be '0' when connections exist in table")
		}
		
		// Find active connections statistic
		activeConnRe := regexp.MustCompile(`id="active-connections">(\d+)</h3>`)
		matches = activeConnRe.FindStringSubmatch(bodyStr)
		require.Len(t, matches, 2, "Should find active-connections element")
		
		activeConnections := matches[1]
		
		// Active connections should be consistent with total
		require.NotEqual(t, "0", activeConnections, 
			"Active connections should show real data, not placeholder '0'")
		
		t.Logf("✓ Connections statistics validation: Total=%s, Active=%s", 
			totalConnections, activeConnections)
	})
	
	t.Run("ConnectionsBreakdown_ShouldShowRealData", func(t *testing.T) {
		// Test that connection type breakdown shows real data
		resp, err := http.Get("http://localhost:8080/crds/connections")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Read the full response body
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err, "Should read full response body")
		bodyStr := string(body)
		
		// CURRENT ISSUE: All breakdown statistics show "0"
		// DESIRED STATE: Should show counts by connection type
		
		// Find server connections
		serverConnRe := regexp.MustCompile(`id="server-connections"[^>]*>(\d+)</h3>`)
		matches := serverConnRe.FindStringSubmatch(bodyStr)
		require.Len(t, matches, 2, "Should find server-connections element")
		serverConnections := matches[1]
		
		// Find switch connections
		switchConnRe := regexp.MustCompile(`id="switch-connections"[^>]*>(\d+)</h3>`)
		matches = switchConnRe.FindStringSubmatch(bodyStr)
		require.Len(t, matches, 2, "Should find switch-connections element")
		switchConnections := matches[1]
		
		// If there's a fabric connection in the table, switch connections should not be "0"
		if strings.Contains(bodyStr, "fabric-connection-01") {
			require.NotEqual(t, "0", switchConnections, 
				"Switch connections should not be '0' when fabric connections exist")
		}
		
		t.Logf("✓ Connection type breakdown: Server=%s, Switch=%s", 
			serverConnections, switchConnections)
	})
	
	t.Run("ConnectionTableData_ShouldPopulateAllFields", func(t *testing.T) {
		// Test that connection table rows have all fields populated
		resp, err := http.Get("http://localhost:8080/crds/connections")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 16384)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// CURRENT ISSUE: Connection table has empty fields
		// DESIRED STATE: All connection fields should be populated
		
		// Look for the fabric-connection-01 row
		if strings.Contains(bodyStr, "fabric-connection-01") {
			
			// Check for Type field - should not be empty badge
			require.NotContains(t, bodyStr, `<span class="badge bg-info"></span>`,
				"Connection type badge should not be empty")
			
			// Should contain actual type
			require.True(t, 
				strings.Contains(bodyStr, `<span class="badge bg-info">fabric</span>`) ||
				strings.Contains(bodyStr, `<span class="badge bg-info">server</span>`) ||
				strings.Contains(bodyStr, `<span class="badge bg-info">external</span>`),
				"Connection should have valid type badge")
			
			// Check for Switch field - should not be empty
			switchPattern := `<strong></strong>`
			switchOccurrences := strings.Count(bodyStr, switchPattern)
			require.Equal(t, 0, switchOccurrences, 
				"Connection switch field should not be empty")
			
			// Should have actual switch name
			require.True(t,
				strings.Contains(bodyStr, "<strong>leaf-") || 
				strings.Contains(bodyStr, "<strong>spine-") ||
				strings.Contains(bodyStr, "<strong>switch-"),
				"Connection should show actual switch name")
			
			// Check for Target field - should not be empty
			require.True(t,
				strings.Contains(bodyStr, "server-") ||
				strings.Contains(bodyStr, "leaf-") ||
				strings.Contains(bodyStr, "host-"),
				"Connection should show actual target device")
			
			// Check for Port field - should show actual port
			require.True(t,
				strings.Contains(bodyStr, "Ethernet") ||
				strings.Contains(bodyStr, "eth") ||
				strings.Contains(bodyStr, "GigE"),
				"Connection should show actual port information")
		}
		
		t.Logf("✓ Connection table data validation: All fields should be populated")
	})
	
	t.Run("ConnectionStatus_ShouldShowRealStatus", func(t *testing.T) {
		// Test that connection status shows real states, not placeholder
		resp, err := http.Get("http://localhost:8080/crds/connections")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 16384)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: Connections should show real status with proper badges
		
		// Should have status badges with actual states
		statusFound := strings.Contains(bodyStr, `badge bg-success`) ||
					 strings.Contains(bodyStr, `badge bg-warning`) ||
					 strings.Contains(bodyStr, `badge bg-danger`) ||
					 strings.Contains(bodyStr, `badge bg-info`)
		
		require.True(t, statusFound, "Connections should have status badges")
		
		// Should have status text
		statusTextFound := strings.Contains(bodyStr, ">active<") ||
						  strings.Contains(bodyStr, ">pending<") ||
						  strings.Contains(bodyStr, ">error<") ||
						  strings.Contains(bodyStr, ">disabled<")
		
		require.True(t, statusTextFound, "Connections should have status text")
		
		t.Logf("✓ Connection status validation: Should show real status states")
	})
	
	t.Run("ConnectionLastSync_ShouldShowRealTimestamp", func(t *testing.T) {
		// Test that last sync information shows real data
		resp, err := http.Get("http://localhost:8080/crds/connections")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 16384)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: Should show actual sync timestamps
		
		// Should not show "Never synced" for all connections
		neverSyncedCount := strings.Count(bodyStr, "Never synced")
		totalConnections := strings.Count(bodyStr, "connection-checkbox")
		
		if totalConnections > 0 {
			// At least some connections should have sync information
			require.Less(t, neverSyncedCount, totalConnections,
				"Not all connections should show 'Never synced'")
		}
		
		// Should show actual sync timestamps
		syncTimestampFound := strings.Contains(bodyStr, "ago") ||
							 strings.Contains(bodyStr, "minutes") ||
							 strings.Contains(bodyStr, "hours") ||
							 strings.Contains(bodyStr, "days")
		
		if totalConnections > 0 {
			require.True(t, syncTimestampFound, 
				"Connections should show real sync timestamps")
		}
		
		t.Logf("✓ Connection sync timestamp validation: Should show real sync data")
	})
}

// TestConnectionsUIConsistencyReal validates UI elements are consistent
func TestConnectionsUIConsistencyReal(t *testing.T) {
	
	t.Run("ConnectionsBreadcrumb_ShouldBeComplete", func(t *testing.T) {
		// Test for Issue #10: Incomplete breadcrumb
		resp, err := http.Get("http://localhost:8080/crds/connections")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		// Read the full response body
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err, "Should read full response body")
		bodyStr := string(body)
		
		// CURRENT ISSUE: Breadcrumb only shows "Dashboard"
		// DESIRED STATE: Should show full breadcrumb trail
		
		// Should have complete breadcrumb
		require.Contains(t, bodyStr, `<a href="/">`, "Should have Dashboard link")
		require.Contains(t, bodyStr, `<a href="/crds">`, "Should have CRDs link")
		require.Contains(t, bodyStr, "Connections", "Should show Connections in breadcrumb")
		
		// Check for proper breadcrumb structure
		breadcrumbPattern := `<li class="breadcrumb-item active".*?>Connections</li>`
		breadcrumbRe := regexp.MustCompile(breadcrumbPattern)
		require.True(t, breadcrumbRe.MatchString(bodyStr), 
			"Should have active Connections breadcrumb item")
		
		t.Logf("✓ Connections breadcrumb validation: Should be complete")
	})
	
	t.Run("ConnectionsModal_ShouldExist", func(t *testing.T) {
		// Test for Issue #9 equivalent: Create Connection modal should exist
		resp, err := http.Get("http://localhost:8080/crds/connections")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 32768) // Larger buffer for full page
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// DESIRED STATE: Create Connection button should have working modal
		
		// Should have Create Connection button
		require.Contains(t, bodyStr, "Create Connection", 
			"Should have Create Connection button")
		
		// Should reference a modal
		buttonPattern := `data-bs-toggle="modal".*?data-bs-target="#createConnectionModal"`
		buttonRe := regexp.MustCompile(buttonPattern)
		
		if buttonRe.MatchString(bodyStr) {
			// If button references modal, modal should exist
			require.Contains(t, bodyStr, `id="createConnectionModal"`,
				"Create Connection modal should exist if referenced by button")
		}
		
		t.Logf("✓ Connection modal validation: Create Connection functionality should work")
	})
}

// TestConnectionsDataConsistencyReal validates data consistency across page
func TestConnectionsDataConsistencyReal(t *testing.T) {
	
	t.Run("ConnectionsCount_ShouldMatchTable", func(t *testing.T) {
		// Test that statistics match actual table content
		resp, err := http.Get("http://localhost:8080/crds/connections")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body := make([]byte, 16384)
		n, _ := resp.Body.Read(body)
		bodyStr := string(body[:n])
		
		// Count connections in table
		tableConnections := strings.Count(bodyStr, "connection-checkbox")
		
		// Get total from statistics
		totalConnRe := regexp.MustCompile(`id="total-connections">(\d+)</h3>`)
		matches := totalConnRe.FindStringSubmatch(bodyStr)
		
		if len(matches) >= 2 {
			totalFromStats := matches[1]
			
			// DESIRED STATE: Table count should match statistics
			if tableConnections > 0 {
				require.NotEqual(t, "0", totalFromStats,
					"Statistics should match table - if %d connections in table, total should not be 0",
					tableConnections)
			}
		}
		
		t.Logf("✓ Connection count consistency: Table=%d connections", tableConnections)
	})
}