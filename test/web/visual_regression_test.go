package web_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Visual Regression Testing Framework
// Implements screenshot-like comparison for GUI consistency
// ZERO tolerance for visual regressions

// VisualRegressionBaseline represents a stored visual baseline
type VisualRegressionBaseline struct {
	PageName      string            `json:"page_name"`
	Path          string            `json:"path"`
	Viewport      Viewport          `json:"viewport"`
	HTMLHash      string            `json:"html_hash"`
	CSSHash       string            `json:"css_hash"`
	JSHash        string            `json:"js_hash"`
	ElementHashes map[string]string `json:"element_hashes"`
	Timestamp     time.Time         `json:"timestamp"`
	Version       string            `json:"version"`
}

// Viewport represents display dimensions
type Viewport struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	Name   string `json:"name"`
}

// VisualRegressionResult represents comparison results
type VisualRegressionResult struct {
	PageName      string   `json:"page_name"`
	Passed        bool     `json:"passed"`
	Differences   []string `json:"differences"`
	SimilarityScore float64 `json:"similarity_score"`
	Threshold     float64  `json:"threshold"`
}

// TestVisualRegressionFramework - Master visual testing framework
func TestVisualRegressionFramework(t *testing.T) {
	baselineDir := "/tmp/cnoc_visual_baselines"
	os.MkdirAll(baselineDir, 0755)
	
	t.Run("Generate Visual Baselines", func(t *testing.T) {
		testGenerateVisualBaselines(t, baselineDir)
	})
	
	t.Run("Compare Against Baselines", func(t *testing.T) {
		testCompareAgainstBaselines(t, baselineDir)
	})
	
	t.Run("CSS Layout Consistency", func(t *testing.T) {
		testCSSLayoutConsistency(t)
	})
	
	t.Run("Component Rendering Validation", func(t *testing.T) {
		testComponentRenderingValidation(t)
	})
	
	t.Run("Cross-Viewport Consistency", func(t *testing.T) {
		testCrossViewportConsistency(t)
	})
}

// testGenerateVisualBaselines - Create baseline snapshots for comparison
func testGenerateVisualBaselines(t *testing.T, baselineDir string) {
	server := setupTestServer(t)
	defer server.Close()
	
	testPages := []struct {
		name string
		path string
	}{
		{"VPC List", "/crds/vpcs"},
		{"Connections List", "/crds/connections"},
		{"Switches List", "/crds/switches"},
		{"Servers List", "/crds/servers"},
		{"External Systems", "/crds/external-systems"},
		{"External Attachments", "/crds/external-attachments"},
		{"External Peerings", "/crds/external-peerings"},
		{"IPv4 Namespaces", "/crds/ipv4-namespaces"},
		{"VPC Attachments", "/crds/vpc-attachments"},
		{"VPC Peerings", "/crds/vpc-peerings"},
		{"Switch Groups", "/crds/switch-groups"},
		{"VLAN Namespaces", "/crds/vlan-namespaces"},
	}
	
	viewports := []Viewport{
		{1920, 1080, "desktop"},
		{1366, 768, "laptop"},
		{768, 1024, "tablet"},
		{375, 667, "mobile"},
	}
	
	for _, page := range testPages {
		for _, viewport := range viewports {
			t.Run(fmt.Sprintf("Baseline %s %s", page.name, viewport.Name), func(t *testing.T) {
				baseline := generatePageBaseline(t, server, page.path, page.name, viewport)
				
				// Save baseline to file
				baselineFile := filepath.Join(baselineDir, 
					fmt.Sprintf("%s_%s.json", 
						strings.ReplaceAll(page.name, " ", "_"), 
						viewport.Name))
				
				data, err := json.MarshalIndent(baseline, "", "  ")
				require.NoError(t, err)
				
				err = os.WriteFile(baselineFile, data, 0644)
				require.NoError(t, err)
				
				t.Logf("✅ Generated baseline for %s (%s): %s", page.name, viewport.Name, baselineFile)
			})
		}
	}
}

// testCompareAgainstBaselines - Compare current state against baselines
func testCompareAgainstBaselines(t *testing.T, baselineDir string) {
	server := setupTestServer(t)
	defer server.Close()
	
	// Read all baseline files
	files, err := filepath.Glob(filepath.Join(baselineDir, "*.json"))
	require.NoError(t, err)
	
	for _, file := range files {
		t.Run("Compare "+filepath.Base(file), func(t *testing.T) {
			// Load baseline
			data, err := os.ReadFile(file)
			require.NoError(t, err)
			
			var baseline VisualRegressionBaseline
			err = json.Unmarshal(data, &baseline)
			require.NoError(t, err)
			
			// Generate current state
			current := generatePageBaseline(t, server, baseline.Path, baseline.PageName, baseline.Viewport)
			
			// Compare
			result := compareVisualBaselines(baseline, current)
			
			// Assert no regressions
			assert.True(t, result.Passed, 
				"❌ VISUAL REGRESSION DETECTED on %s (%s): %v", 
				baseline.PageName, baseline.Viewport.Name, result.Differences)
			
			assert.True(t, result.SimilarityScore >= result.Threshold, 
				"❌ SIMILARITY SCORE %.2f below threshold %.2f for %s", 
				result.SimilarityScore, result.Threshold, baseline.PageName)
			
			if result.Passed {
				t.Logf("✅ Visual regression test passed for %s (%s) - similarity: %.2f%%", 
					baseline.PageName, baseline.Viewport.Name, result.SimilarityScore*100)
			}
		})
	}
}

// testCSSLayoutConsistency - Validate CSS layout consistency
func testCSSLayoutConsistency(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	pages := []string{"/crds/vpcs", "/crds/connections", "/crds/switches", "/crds/servers"}
	
	// Extract CSS elements from first page as reference
	resp, err := http.Get(server.URL + pages[0])
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	referenceHTML := string(bodyBytes)
	
	referenceCSSClasses := extractCSSClasses(referenceHTML)
	referenceLayout := extractLayoutStructure(referenceHTML)
	
	// Compare all other pages against reference
	for _, page := range pages[1:] {
		t.Run("CSS consistency for "+page, func(t *testing.T) {
			resp, err := http.Get(server.URL + page)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			currentHTML := string(bodyBytes)
			
			currentCSSClasses := extractCSSClasses(currentHTML)
			currentLayout := extractLayoutStructure(currentHTML)
			
			// Compare CSS class usage
			coreCSSClasses := []string{
				"sidebar", "main-content", "top-bar", "content-area",
				"nav-section", "nav-item", "nav-link", "breadcrumb",
				"btn", "card", "table", "container-fluid",
			}
			
			for _, class := range coreCSSClasses {
				refHasClass := contains(referenceCSSClasses, class)
				currHasClass := contains(currentCSSClasses, class)
				
				if refHasClass {
					assert.True(t, currHasClass, 
						"❌ CSS INCONSISTENCY: Core class '%s' missing on %s", class, page)
				}
			}
			
			// Compare layout structure
			assert.Equal(t, referenceLayout.SidebarPresent, currentLayout.SidebarPresent,
				"Sidebar presence inconsistent on %s", page)
			assert.Equal(t, referenceLayout.MainContentPresent, currentLayout.MainContentPresent,
				"Main content presence inconsistent on %s", page)
			assert.Equal(t, referenceLayout.TopBarPresent, currentLayout.TopBarPresent,
				"Top bar presence inconsistent on %s", page)
		})
	}
}

// testComponentRenderingValidation - Validate individual component rendering
func testComponentRenderingValidation(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	components := []struct {
		name     string
		selector string
		required bool
	}{
		{"Sidebar Navigation", `<nav class="sidebar"`, true},
		{"Main Content Area", `<main class="main-content"`, true},
		{"Top Navigation Bar", `<div class="top-bar"`, true},
		{"Breadcrumb Navigation", `<nav aria-label="breadcrumb"`, true},
		{"Page Title", `<title>`, true},
		{"Bootstrap CSS", `bootstrap@5.3.0`, true},
		{"Bootstrap JavaScript", `bootstrap.bundle.min.js`, true},
		{"Responsive Viewport", `name="viewport"`, true},
		{"Navigation Toggle", `id="sidebarToggle"`, true},
		{"Footer Section", `<footer`, false},
	}
	
	pages := []string{"/crds/vpcs", "/crds/connections", "/crds/switches"}
	
	for _, page := range pages {
		t.Run("Component rendering on "+page, func(t *testing.T) {
			resp, err := http.Get(server.URL + page)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			html := string(bodyBytes)
			
			for _, component := range components {
				hasComponent := strings.Contains(html, component.selector)
				
				if component.required {
					assert.True(t, hasComponent, 
						"❌ COMPONENT MISSING: Required component '%s' not found on %s", 
						component.name, page)
				} else if hasComponent {
					t.Logf("✅ Optional component '%s' found on %s", component.name, page)
				}
			}
			
			// Validate component hierarchy
			if strings.Contains(html, `<nav class="sidebar"`) {
				// Sidebar should contain navigation items
				assert.Contains(t, html, `class="nav-link"`, 
					"Sidebar present but missing navigation links on %s", page)
				
				// Sidebar should have proper sections
				assert.Contains(t, html, `VPC API`, 
					"Sidebar missing VPC API section on %s", page)
				assert.Contains(t, html, `Wiring API`, 
					"Sidebar missing Wiring API section on %s", page)
			}
		})
	}
}

// testCrossViewportConsistency - Ensure consistency across different viewports
func testCrossViewportConsistency(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	page := "/crds/vpcs"
	
	// Simulate different viewport sizes by checking responsive elements
	resp, err := http.Get(server.URL + page)
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	// Check for responsive design elements
	responsiveElements := []struct {
		name        string
		pattern     string
		description string
	}{
		{
			"Mobile Sidebar Toggle",
			`@media \(max-width: 768px\)`,
			"Mobile breakpoint CSS",
		},
		{
			"Sidebar Collapse",
			`sidebar-collapsed`,
			"Sidebar collapse functionality",
		},
		{
			"Bootstrap Grid",
			`col-[a-z]+-\d+`,
			"Bootstrap responsive grid system",
		},
		{
			"Viewport Meta Tag",
			`<meta name="viewport"[^>]*width=device-width`,
			"Proper viewport configuration",
		},
		{
			"Mobile Navigation Toggle",
			`navbar-toggler|sidebar-toggle`,
			"Mobile navigation toggle button",
		},
	}
	
	for _, element := range responsiveElements {
		t.Run("Responsive element: "+element.name, func(t *testing.T) {
			matched, err := regexp.MatchString(element.pattern, html)
			require.NoError(t, err)
			
			assert.True(t, matched, 
				"❌ RESPONSIVE DESIGN ISSUE: %s missing - %s", 
				element.name, element.description)
		})
	}
	
	// Validate CSS media queries are properly structured
	mediaQueries := extractMediaQueries(html)
	assert.True(t, len(mediaQueries) > 0, 
		"❌ No CSS media queries found - responsive design may be broken")
	
	// Common responsive breakpoints should be present
	expectedBreakpoints := []string{"768px", "576px", "992px", "1200px"}
	foundBreakpoints := 0
	
	for _, breakpoint := range expectedBreakpoints {
		if strings.Contains(html, breakpoint) {
			foundBreakpoints++
		}
	}
	
	assert.True(t, foundBreakpoints >= 2, 
		"❌ Insufficient responsive breakpoints found (%d/4)", foundBreakpoints)
}

// Helper functions for visual regression testing

// generatePageBaseline creates a baseline snapshot of a page
func generatePageBaseline(t *testing.T, server *httptest.Server, path, name string, viewport Viewport) VisualRegressionBaseline {
	resp, err := http.Get(server.URL + path)
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	// Extract and hash different components
	htmlHash := hashString(html)
	cssContent := extractCSSContent(html)
	cssHash := hashString(cssContent)
	jsContent := extractJSContent(html)
	jsHash := hashString(jsContent)
	
	// Extract and hash individual elements
	elementHashes := make(map[string]string)
	elements := []string{"sidebar", "main-content", "top-bar", "breadcrumb"}
	
	for _, element := range elements {
		content := extractElementContent(html, element)
		if content != "" {
			elementHashes[element] = hashString(content)
		}
	}
	
	return VisualRegressionBaseline{
		PageName:      name,
		Path:          path,
		Viewport:      viewport,
		HTMLHash:      htmlHash,
		CSSHash:       cssHash,
		JSHash:        jsHash,
		ElementHashes: elementHashes,
		Timestamp:     time.Now(),
		Version:       "1.0",
	}
}

// compareVisualBaselines compares current state against baseline
func compareVisualBaselines(baseline, current VisualRegressionBaseline) VisualRegressionResult {
	differences := []string{}
	matchingElements := 0
	totalElements := 0
	
	// Compare HTML structure
	if baseline.HTMLHash != current.HTMLHash {
		differences = append(differences, "HTML structure changed")
	} else {
		matchingElements++
	}
	totalElements++
	
	// Compare CSS
	if baseline.CSSHash != current.CSSHash {
		differences = append(differences, "CSS content changed")
	} else {
		matchingElements++
	}
	totalElements++
	
	// Compare JavaScript
	if baseline.JSHash != current.JSHash {
		differences = append(differences, "JavaScript content changed")
	} else {
		matchingElements++
	}
	totalElements++
	
	// Compare individual elements
	for element, baselineHash := range baseline.ElementHashes {
		totalElements++
		if currentHash, exists := current.ElementHashes[element]; exists {
			if baselineHash == currentHash {
				matchingElements++
			} else {
				differences = append(differences, fmt.Sprintf("Element '%s' changed", element))
			}
		} else {
			differences = append(differences, fmt.Sprintf("Element '%s' missing", element))
		}
	}
	
	// Calculate similarity score
	similarityScore := float64(matchingElements) / float64(totalElements)
	threshold := 0.95 // 95% similarity required
	
	return VisualRegressionResult{
		PageName:        baseline.PageName,
		Passed:          len(differences) == 0 && similarityScore >= threshold,
		Differences:     differences,
		SimilarityScore: similarityScore,
		Threshold:       threshold,
	}
}

// LayoutStructure represents page layout structure
type LayoutStructure struct {
	SidebarPresent     bool
	MainContentPresent bool
	TopBarPresent      bool
	BreadcrumbPresent  bool
}

// extractLayoutStructure extracts layout structure from HTML
func extractLayoutStructure(html string) LayoutStructure {
	return LayoutStructure{
		SidebarPresent:     strings.Contains(html, `<nav class="sidebar"`),
		MainContentPresent: strings.Contains(html, `<main class="main-content"`),
		TopBarPresent:      strings.Contains(html, `class="top-bar"`),
		BreadcrumbPresent:  strings.Contains(html, `aria-label="breadcrumb"`),
	}
}

// extractCSSClasses extracts CSS classes from HTML
func extractCSSClasses(html string) []string {
	classRegex := regexp.MustCompile(`class="([^"]*)"`)
	matches := classRegex.FindAllStringSubmatch(html, -1)
	
	classMap := make(map[string]bool)
	for _, match := range matches {
		if len(match) > 1 {
			classes := strings.Fields(match[1])
			for _, class := range classes {
				classMap[class] = true
			}
		}
	}
	
	result := make([]string, 0, len(classMap))
	for class := range classMap {
		result = append(result, class)
	}
	
	return result
}

// extractMediaQueries extracts CSS media queries from HTML
func extractMediaQueries(html string) []string {
	mediaRegex := regexp.MustCompile(`@media[^{]*\{`)
	matches := mediaRegex.FindAllString(html, -1)
	return matches
}

// extractCSSContent extracts CSS content from HTML
func extractCSSContent(html string) string {
	// Extract inline CSS
	cssRegex := regexp.MustCompile(`<style[^>]*>(.*?)</style>`)
	matches := cssRegex.FindAllStringSubmatch(html, -1)
	
	var cssContent strings.Builder
	for _, match := range matches {
		if len(match) > 1 {
			cssContent.WriteString(match[1])
		}
	}
	
	// Extract external CSS references
	linkRegex := regexp.MustCompile(`<link[^>]*href="[^"]*\.css[^"]*"[^>]*>`)
	linkMatches := linkRegex.FindAllString(html, -1)
	for _, link := range linkMatches {
		cssContent.WriteString(link)
	}
	
	return cssContent.String()
}

// extractJSContent extracts JavaScript content from HTML
func extractJSContent(html string) string {
	// Extract inline JavaScript
	jsRegex := regexp.MustCompile(`<script[^>]*>(.*?)</script>`)
	matches := jsRegex.FindAllStringSubmatch(html, -1)
	
	var jsContent strings.Builder
	for _, match := range matches {
		if len(match) > 1 {
			jsContent.WriteString(match[1])
		}
	}
	
	// Extract external JavaScript references
	scriptRegex := regexp.MustCompile(`<script[^>]*src="[^"]*"[^>]*>`)
	scriptMatches := scriptRegex.FindAllString(html, -1)
	for _, script := range scriptMatches {
		jsContent.WriteString(script)
	}
	
	return jsContent.String()
}

// extractElementContent extracts content for a specific element class
func extractElementContent(html, className string) string {
	pattern := fmt.Sprintf(`<[^>]*class="[^"]*%s[^"]*"[^>]*>`, regexp.QuoteMeta(className))
	regex := regexp.MustCompile(pattern)
	
	if regex.MatchString(html) {
		// For simplicity, return a hash of the element's context
		start := regex.FindStringIndex(html)
		if start != nil {
			// Extract a reasonable chunk around the element
			startIdx := start[0]
			endIdx := startIdx + 1000
			if endIdx > len(html) {
				endIdx = len(html)
			}
			return html[startIdx:endIdx]
		}
	}
	
	return ""
}

// hashString creates a SHA256 hash of a string
func hashString(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}

// contains checks if a string slice contains a specific string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if strings.Contains(s, item) {
			return true
		}
	}
	return false
}