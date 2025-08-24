package e2e

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// TestSimpleLiveSystemValidation - This tests what YOU see in the browser
func TestSimpleLiveSystemValidation(t *testing.T) {
	baseURL := "http://localhost:8080"

	// Test the key pages you mentioned were broken
	testCases := []struct {
		route           string
		expectedTitle   string
		expectedContent []string
		forbiddenContent []string
		description     string
	}{
		{
			route:         "/fabrics",
			expectedTitle: "Fabrics - CNOC",
			expectedContent: []string{
				"Fabric Management",
				"Add Fabric", 
				"Git Repository",
				"Fabrics</li>", // Active breadcrumb
			},
			forbiddenContent: []string{
				"Virtual Private Clouds (VPCs)",
				"What are VPCs?",
			},
			description: "Fabrics page should show fabric content, not VPC content",
		},
		{
			route:         "/crds/vpcs",
			expectedTitle: "VPCs - CNOC",
			expectedContent: []string{
				"Virtual Private Clouds (VPCs)",
				"What are VPCs? (Virtual Private Clouds)", 
				"VPC Fundamentals",
				"VXLAN Network Identifier (VNI)",
			},
			forbiddenContent: []string{
				"<h3>Fabric Management</h3>", // Should not be main content header
				"Add Fabric</button>",        // Should not be action button in main content
			},
			description: "VPCs page should show VPC content, not fabric content",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.route, func(t *testing.T) {
			t.Logf("🌐 Testing live system: %s%s", baseURL, tc.route)

			// Make HTTP request to actual running server
			resp, err := http.Get(baseURL + tc.route)
			if err != nil {
				t.Fatalf("❌ FAILED to GET %s: %v", tc.route, err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("❌ Route %s returned status %d", tc.route, resp.StatusCode)
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("❌ Failed to read response: %v", err)
			}
			responseBody := string(body)

			t.Logf("✅ Successfully fetched %s (%d bytes)", tc.route, len(responseBody))

			// Check page title
			if !strings.Contains(responseBody, "<title>"+tc.expectedTitle) {
				// Extract actual title 
				if idx := strings.Index(responseBody, "<title>"); idx >= 0 {
					end := strings.Index(responseBody[idx:], "</title>") + idx
					if end > idx {
						actualTitle := responseBody[idx+7 : end]
						t.Errorf("❌ WRONG TITLE: Expected '%s' but got '%s'", tc.expectedTitle, actualTitle)
					}
				} else {
					t.Errorf("❌ NO TITLE FOUND in %s", tc.route)
				}
			} else {
				t.Logf("✅ Correct title: %s", tc.expectedTitle)
			}

			// Check expected content
			for _, expected := range tc.expectedContent {
				if !strings.Contains(responseBody, expected) {
					t.Errorf("❌ MISSING CONTENT: '%s' not found in %s", expected, tc.route)
				} else {
					t.Logf("✅ Found expected: '%s'", expected)
				}
			}

			// Check forbidden content  
			for _, forbidden := range tc.forbiddenContent {
				if strings.Contains(responseBody, forbidden) {
					t.Errorf("❌ CONTAMINATION: '%s' found in %s (should not be there)", forbidden, tc.route)
				} else {
					t.Logf("✅ Correctly excluded: '%s'", forbidden)
				}
			}

			// Overall assessment
			hasErrors := false
			if !strings.Contains(responseBody, "<title>"+tc.expectedTitle) {
				hasErrors = true
			}
			for _, expected := range tc.expectedContent {
				if !strings.Contains(responseBody, expected) {
					hasErrors = true
					break
				}
			}
			for _, forbidden := range tc.forbiddenContent {
				if strings.Contains(responseBody, forbidden) {
					hasErrors = true
					break
				}
			}

			if !hasErrors {
				t.Logf("🎉 SUCCESS: %s is working correctly", tc.route)
			} else {
				t.Errorf("💥 FAILURE: %s has issues", tc.route)
			}
		})
	}
}

// TestFabricsPageSpecifically - Focus on the fabrics page you mentioned
func TestFabricsPageSpecifically(t *testing.T) {
	resp, err := http.Get("http://localhost:8080/fabrics")
	if err != nil {
		t.Fatalf("Cannot reach fabrics page: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Cannot read response: %v", err)
	}
	html := string(body)

	t.Logf("Fabrics page size: %d bytes", len(html))

	// Key checks for what YOU should see
	checks := []struct {
		name     string
		content  string
		shouldHave bool
	}{
		{"Title", "Fabrics - CNOC", true},
		{"Add Fabric Button", "Add Fabric", true},
		{"Git Repository Text", "Git Repository", true},
		{"Fabric Management Header", "Fabric Management", true},
		{"Home Breadcrumb", "Home</a>", true},
		{"Fabrics Active Breadcrumb", "Fabrics</li>", true},
		{"VPC Content (SHOULD NOT HAVE)", "Virtual Private Clouds (VPCs)", false},
		{"VPC Question (SHOULD NOT HAVE)", "What are VPCs?", false},
	}

	for _, check := range checks {
		hasContent := strings.Contains(html, check.content)
		if check.shouldHave && !hasContent {
			t.Errorf("❌ MISSING: %s - '%s' not found", check.name, check.content)
		} else if !check.shouldHave && hasContent {
			t.Errorf("❌ CONTAMINATION: %s - '%s' found but should not be there", check.name, check.content)
		} else if check.shouldHave && hasContent {
			t.Logf("✅ CORRECT: %s found", check.name)
		} else if !check.shouldHave && !hasContent {
			t.Logf("✅ CORRECT: %s correctly excluded", check.name)
		}
	}
}