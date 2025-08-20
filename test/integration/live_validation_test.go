// FORGE Live Validation
// Real-time validation script for testing the currently running server

package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const BaseURL = "http://localhost:8080"

func main() {
	fmt.Println("🔍 FORGE Live Validation Test")
	fmt.Println("==============================")
	fmt.Printf("Server: %s\n", BaseURL)
	fmt.Println("")

	client := &http.Client{Timeout: 10 * time.Second}

	// Validate server is running
	if !validateServerHealth(client) {
		fmt.Println("❌ Server validation failed")
		os.Exit(1)
	}

	// Run validation tests
	tests := []ValidationTest{
		{"Server Health", validateServerHealth},
		{"Power User CRD Interface", validatePowerUserInterface},
		{"Dedicated VPC Interface", validateVPCInterface},
		{"Dedicated Connections Interface", validateConnectionsInterface},
		{"Navigation Links", validateNavigationLinks},
		{"Breadcrumb Navigation", validateBreadcrumbNavigation},
		{"API Endpoints", validateAPIEndpoints},
		{"Template Rendering", validateTemplateRendering},
		{"Performance Check", validatePerformance},
		{"All 12 CRD Types", validateAllCRDTypes},
	}

	passed := 0
	failed := 0

	for _, test := range tests {
		fmt.Printf("🧪 %s... ", test.Name)
		
		if test.Func(client) {
			fmt.Println("✅ PASS")
			passed++
		} else {
			fmt.Println("❌ FAIL")
			failed++
		}
	}

	fmt.Println("")
	fmt.Printf("📊 Results: %d passed, %d failed\n", passed, failed)
	
	if failed == 0 {
		fmt.Println("🎉 All validations passed! Both interfaces work seamlessly together.")
	} else {
		fmt.Printf("⚠️  %d validations failed. Please check the server.\n", failed)
		os.Exit(1)
	}
}

type ValidationTest struct {
	Name string
	Func func(*http.Client) bool
}

func validateServerHealth(client *http.Client) bool {
	resp, err := client.Get(BaseURL + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func validatePowerUserInterface(client *http.Client) bool {
	resp, err := client.Get(BaseURL + "/crds")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return false
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false
	}
	
	content := string(body)
	
	// Check for key elements of power user interface
	requiredElements := []string{
		"Custom Resource Definitions",
		"VPC Resources",
		"Connection Resources", 
		"Switch Resources",
		"Server Resources",
	}
	
	for _, element := range requiredElements {
		if !strings.Contains(content, element) {
			return false
		}
	}
	
	return true
}

func validateVPCInterface(client *http.Client) bool {
	resp, err := client.Get(BaseURL + "/crds/vpcs")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return false
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false
	}
	
	content := string(body)
	
	// Check for key elements of VPC dedicated interface
	requiredElements := []string{
		"Virtual Private Clouds",
		"What are VPCs",
		"VXLAN",
		"VNI",
		"Create VPC",
	}
	
	for _, element := range requiredElements {
		if !strings.Contains(content, element) {
			return false
		}
	}
	
	return true
}

func validateConnectionsInterface(client *http.Client) bool {
	resp, err := client.Get(BaseURL + "/crds/connections")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	return resp.StatusCode == http.StatusOK
}

func validateNavigationLinks(client *http.Client) bool {
	// Test power user to dedicated navigation
	resp, err := client.Get(BaseURL + "/crds")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return false
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false
	}
	
	content := string(body)
	
	// Check for links to dedicated pages
	dedicatedLinks := []string{
		"/crds/vpcs",
		"/crds/connections",
		"/crds/switches", 
		"/crds/servers",
	}
	
	for _, link := range dedicatedLinks {
		if !strings.Contains(content, link) {
			return false
		}
	}
	
	return true
}

func validateBreadcrumbNavigation(client *http.Client) bool {
	// Test breadcrumbs on VPC page
	resp, err := client.Get(BaseURL + "/crds/vpcs")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return false
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false
	}
	
	content := string(body)
	
	// Check for breadcrumb elements
	breadcrumbElements := []string{
		"breadcrumb",
		`href="/"`,
		`href="/crds"`,
	}
	
	for _, element := range breadcrumbElements {
		if !strings.Contains(content, element) {
			return false
		}
	}
	
	return true
}

func validateAPIEndpoints(client *http.Client) bool {
	endpoints := []string{
		"/api/v1/dashboard/stats",
		"/api/v1/fabrics",
		"/health",
		"/ready",
	}
	
	for _, endpoint := range endpoints {
		resp, err := client.Get(BaseURL + endpoint)
		if err != nil {
			return false
		}
		resp.Body.Close()
		
		if resp.StatusCode != http.StatusOK {
			return false
		}
	}
	
	return true
}

func validateTemplateRendering(client *http.Client) bool {
	pages := []string{"/crds", "/crds/vpcs", "/crds/connections"}
	
	for _, page := range pages {
		resp, err := client.Get(BaseURL + page)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		
		if resp.StatusCode != http.StatusOK {
			return false
		}
		
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return false
		}
		
		content := string(body)
		
		// Check for valid HTML structure
		if !strings.Contains(content, "<!DOCTYPE html>") {
			return false
		}
		if !strings.Contains(content, "<html") {
			return false
		}
		if !strings.Contains(content, "</html>") {
			return false
		}
		
		// Check for template errors
		if strings.Contains(content, "template:") {
			return false
		}
		if strings.Contains(content, "&lt;no value&gt;") {
			return false
		}
	}
	
	return true
}

func validatePerformance(client *http.Client) bool {
	// Test page load performance
	start := time.Now()
	
	resp, err := client.Get(BaseURL + "/crds")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	duration := time.Since(start)
	
	// Should load in under 3 seconds
	return resp.StatusCode == http.StatusOK && duration < 3*time.Second
}

func validateAllCRDTypes(client *http.Client) bool {
	// Test all 12 CRD type pages
	crdTypes := []string{
		"/crds/vpcs",
		"/crds/connections",
		"/crds/switches", 
		"/crds/servers",
		"/crds/external-systems",
		"/crds/external-attachments",
		"/crds/external-peerings", 
		"/crds/ipv4-namespaces",
		"/crds/vpc-attachments",
		"/crds/vpc-peerings",
		"/crds/switch-groups",
		"/crds/vlan-namespaces",
	}
	
	for _, crdType := range crdTypes {
		resp, err := client.Get(BaseURL + crdType)
		if err != nil {
			return false
		}
		resp.Body.Close()
		
		if resp.StatusCode != http.StatusOK {
			return false
		}
	}
	
	return true
}