package web

import (
	"fmt"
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

// createActualTestServer creates a test server with the real web handler
func createActualTestServer(t *testing.T) *httptest.Server {
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	return server
}

// TestRepositoryClickThroughValidation validates that clicking repository elements produces correct results
func TestRepositoryClickThroughValidation(t *testing.T) {
	// FORGE TDD: Comprehensive click-through validation tests
	
	testCases := []struct {
		name            string
		url             string
		expectedStatus  int
		mustContain     []string
		mustNotContain  []string
		description     string
	}{
		{
			name:           "Repository_List_Page_Loads",
			url:            "/repositories",
			expectedStatus: 200,
			mustContain: []string{
				"Repository Management",
				"Add Repository", 
				"CNOC Main Repository",
				"GitOps Test Environment",
				"Documentation Repository",
			},
			mustNotContain: []string{
				"What are VPCs",
				"Virtual Private Clouds",
				"VPC configuration",
			},
			description: "Repository list should display repositories, not VPC content",
		},
		{
			name:           "Repository_Detail_Page_Shows_Repository_Content",
			url:            "/repositories/repo-1",
			expectedStatus: 200,
			mustContain: []string{
				"Repository Details",
				"Repository Information",
				"Connection Status", 
				"repo-1",
				"Edit Repository",
			},
			mustNotContain: []string{
				"What are VPCs",
				"Virtual Private Clouds", 
				"VPC configuration",
				"Create New VPC",
				"VPC Name",
			},
			description: "Repository detail should show repository info, not VPC content",
		},
		{
			name:           "Repository_Edit_Page_Accessible",
			url:            "/repositories/repo-1/edit",
			expectedStatus: 200,
			mustContain: []string{
				"Edit Repository",
				"Repository Name",
				"Authentication Type",
				"Save Changes",
				"Cancel",
			},
			mustNotContain: []string{
				"404",
				"page not found",
				"What are VPCs",
			},
			description: "Repository edit page should be accessible with correct form",
		},
		{
			name:           "Repository_Edit_Page_Shows_Form_Fields",
			url:            "/repositories/repo-2/edit", 
			expectedStatus: 200,
			mustContain: []string{
				"repositoryName",
				"repositoryUrl",
				"authType",
				"credentials",
				"personal_access_auth",
				"ssh_auth",
			},
			mustNotContain: []string{
				"VPC Name",
				"VNI", 
				"VPC description",
			},
			description: "Edit form should contain repository fields, not VPC fields",
		},
		{
			name:           "All_Repository_Detail_Pages_Work",
			url:            "/repositories/repo-3",
			expectedStatus: 200,
			mustContain: []string{
				"Repository Details",
				"repo-3",
			},
			mustNotContain: []string{
				"What are VPCs",
			},
			description: "All repository IDs should work for detail pages",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create test server
			server := createActualTestServer(t)
			defer server.Close()

			// Make request
			resp, err := http.Get(server.URL + tc.url)
			require.NoError(t, err)
			defer resp.Body.Close()

			// Check status code
			assert.Equal(t, tc.expectedStatus, resp.StatusCode,
				"URL %s should return status %d: %s", tc.url, tc.expectedStatus, tc.description)

			// Read response body
			body := make([]byte, 50000)
			n, _ := resp.Body.Read(body)
			bodyStr := string(body[:n])

			// Check required content
			for _, mustContain := range tc.mustContain {
				assert.Contains(t, bodyStr, mustContain,
					"URL %s must contain '%s': %s", tc.url, mustContain, tc.description)
			}

			// Check prohibited content
			for _, mustNotContain := range tc.mustNotContain {
				assert.NotContains(t, bodyStr, mustNotContain,
					"URL %s must NOT contain '%s': %s", tc.url, mustNotContain, tc.description)
				
				// If prohibited content is found, log some context
				if strings.Contains(bodyStr, mustNotContain) {
					t.Logf("VALIDATION FAILURE: Found prohibited content '%s' in response for %s", mustNotContain, tc.url)
					// Log surrounding context
					if idx := strings.Index(bodyStr, mustNotContain); idx >= 0 {
						start := 0
						if idx > 100 {
							start = idx - 100
						}
						end := len(bodyStr)
						if idx+len(mustNotContain)+100 < len(bodyStr) {
							end = idx + len(mustNotContain) + 100
						}
						t.Logf("Context: ...%s...", bodyStr[start:end])
					}
				}
			}
		})
	}
}

// TestRepositoryRouteConsistency validates that repository routes are consistent
func TestRepositoryRouteConsistency(t *testing.T) {
	server := createActualTestServer(t)
	defer server.Close()

	repositoryIDs := []string{"repo-1", "repo-2", "repo-3"}
	
	for _, repoID := range repositoryIDs {
		t.Run(fmt.Sprintf("Repository_%s_Routes", repoID), func(t *testing.T) {
			// Test detail page
			detailResp, err := http.Get(server.URL + "/repositories/" + repoID)
			require.NoError(t, err)
			defer detailResp.Body.Close()
			assert.Equal(t, 200, detailResp.StatusCode, "Detail page should be accessible")

			// Test edit page  
			editResp, err := http.Get(server.URL + "/repositories/" + repoID + "/edit")
			require.NoError(t, err)
			defer editResp.Body.Close()
			assert.Equal(t, 200, editResp.StatusCode, "Edit page should be accessible")

			// Read edit page content
			editBody := make([]byte, 50000)
			n, _ := editResp.Body.Read(editBody)
			editBodyStr := string(editBody[:n])
			
			// Edit page should contain the repository ID
			assert.Contains(t, editBodyStr, repoID, "Edit page should reference the repository ID")
		})
	}
}

// TestRepositoryContentValidation specifically tests for content separation
func TestRepositoryContentValidation(t *testing.T) {
	server := createActualTestServer(t)
	defer server.Close()

	t.Run("Repository_Pages_Do_Not_Contain_VPC_Content", func(t *testing.T) {
		vpcSpecificTerms := []string{
			"What are VPCs",
			"Virtual Private Clouds",
			"VPC Name",
			"VNI",
			"vpc-vni", 
			"vpc-name",
			"Create New VPC",
			"VPC configuration",
			"VPC purpose and usage",
		}

		repositoryURLs := []string{
			"/repositories",
			"/repositories/repo-1", 
			"/repositories/repo-1/edit",
			"/repositories/repo-2",
			"/repositories/repo-2/edit",
		}

		for _, url := range repositoryURLs {
			resp, err := http.Get(server.URL + url)
			require.NoError(t, err)
			defer resp.Body.Close()

			body := make([]byte, 50000)
			n, _ := resp.Body.Read(body)
			bodyStr := string(body[:n])

			for _, vpcTerm := range vpcSpecificTerms {
				if strings.Contains(bodyStr, vpcTerm) {
					t.Errorf("Repository page %s contains VPC-specific term: '%s'", url, vpcTerm)
					
					// Find and log context
					if idx := strings.Index(bodyStr, vpcTerm); idx >= 0 {
						start := 0
						if idx > 150 {
							start = idx - 150
						}
						end := len(bodyStr)
						if idx+len(vpcTerm)+150 < len(bodyStr) {
							end = idx + len(vpcTerm) + 150
						}
						t.Logf("VPC content context in %s: ...%s...", url, bodyStr[start:end])
					}
				}
			}
		}
	})
}

