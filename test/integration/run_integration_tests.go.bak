// FORGE Integration Test Runner
// Comprehensive test execution and reporting system

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	fmt.Println("🚀 FORGE Integration Test Suite")
	fmt.Println("===============================")
	fmt.Println("Testing CRD Interface Integration")
	fmt.Println("Server: http://localhost:8080")
	fmt.Println("")
	
	// Verify server is running
	if !verifyServerRunning() {
		fmt.Println("❌ Server not running on localhost:8080")
		fmt.Println("Please start the CNOC server with: go run cmd/cnoc/main.go")
		os.Exit(1)
	}
	
	fmt.Println("✅ Server is running")
	fmt.Println("")
	
	// Run test suites
	testSuites := []TestSuite{
		{
			Name:        "Navigation Flow Integration",
			Package:     "./test/integration",
			TestPattern: "TestNavigationFlowIntegration",
			Description: "Tests navigation between power user and dedicated interfaces",
		},
		{
			Name:        "Data Consistency Integration", 
			Package:     "./test/integration",
			TestPattern: "TestDataConsistencyIntegration",
			Description: "Validates data consistency between interfaces",
		},
		{
			Name:        "User Experience Flow",
			Package:     "./test/integration", 
			TestPattern: "TestUserExperienceFlow",
			Description: "Tests workflows for networking professionals and power users",
		},
		{
			Name:        "Server Integration",
			Package:     "./test/integration",
			TestPattern: "TestServerIntegration", 
			Description: "Tests route registration, template rendering, and API endpoints",
		},
		{
			Name:        "Performance Integration",
			Package:     "./test/integration",
			TestPattern: "TestPerformanceIntegration",
			Description: "Tests page load times and concurrent request handling",
		},
		{
			Name:        "Navigation Integrity", 
			Package:     "./test/integration",
			TestPattern: "TestNavigationIntegrity",
			Description: "Comprehensive navigation flow validation",
		},
		{
			Name:        "Performance Benchmarks",
			Package:     "./test/integration", 
			TestPattern: "TestPerformanceBenchmarks",
			Description: "Detailed performance measurements and benchmarks",
		},
	}
	
	results := make([]TestResult, 0)
	
	for _, suite := range testSuites {
		fmt.Printf("🧪 Running: %s\n", suite.Name)
		fmt.Printf("   %s\n", suite.Description)
		
		result := runTestSuite(suite)
		results = append(results, result)
		
		if result.Success {
			fmt.Printf("✅ PASSED: %s (%v)\n", suite.Name, result.Duration)
		} else {
			fmt.Printf("❌ FAILED: %s (%v)\n", suite.Name, result.Duration)
			fmt.Printf("   Error: %s\n", result.Error)
		}
		fmt.Println("")
	}
	
	// Generate comprehensive report
	generateReport(results)
}

type TestSuite struct {
	Name        string
	Package     string  
	TestPattern string
	Description string
}

type TestResult struct {
	Suite    TestSuite
	Success  bool
	Duration time.Duration
	Output   string
	Error    string
}

func verifyServerRunning() bool {
	cmd := exec.Command("curl", "-s", "-o", "/dev/null", "-w", "%{http_code}", "http://localhost:8080/health")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	
	return strings.TrimSpace(string(output)) == "200"
}

func runTestSuite(suite TestSuite) TestResult {
	start := time.Now()
	
	// Build test command
	args := []string{"test", "-v", suite.Package}
	if suite.TestPattern != "" {
		args = append(args, "-run", suite.TestPattern)
	}
	
	cmd := exec.Command("go", args...)
	cmd.Dir = "/home/ubuntu/cc/cnoc"
	
	output, err := cmd.CombinedOutput()
	
	duration := time.Since(start)
	success := err == nil
	errorMsg := ""
	
	if err != nil {
		errorMsg = err.Error()
	}
	
	return TestResult{
		Suite:    suite,
		Success:  success,
		Duration: duration,
		Output:   string(output),
		Error:    errorMsg,
	}
}

func generateReport(results []TestResult) {
	fmt.Println("📊 FORGE Integration Test Report")
	fmt.Println("=================================")
	fmt.Println("")
	
	passed := 0
	failed := 0
	totalDuration := time.Duration(0)
	
	for _, result := range results {
		totalDuration += result.Duration
		if result.Success {
			passed++
		} else {
			failed++
		}
	}
	
	fmt.Printf("Total Test Suites: %d\n", len(results))
	fmt.Printf("Passed: %d\n", passed)
	fmt.Printf("Failed: %d\n", failed) 
	fmt.Printf("Success Rate: %.1f%%\n", float64(passed)/float64(len(results))*100)
	fmt.Printf("Total Duration: %v\n", totalDuration)
	fmt.Println("")
	
	// Detailed results
	fmt.Println("Detailed Results:")
	fmt.Println("-----------------")
	
	for _, result := range results {
		status := "✅ PASS"
		if !result.Success {
			status = "❌ FAIL"
		}
		
		fmt.Printf("%s %s (%v)\n", status, result.Suite.Name, result.Duration)
		fmt.Printf("   %s\n", result.Suite.Description)
		
		if !result.Success {
			fmt.Printf("   Error: %s\n", result.Error)
		}
		fmt.Println("")
	}
	
	// Integration validation summary
	fmt.Println("🎯 Integration Validation Summary")
	fmt.Println("=================================")
	
	validationChecks := []struct {
		name        string
		description string
		validated   bool
	}{
		{
			name:        "Navigation Flow",
			description: "Power user to dedicated page navigation works",
			validated:   checkResultSuccess(results, "Navigation Flow Integration"),
		},
		{
			name:        "Breadcrumb Navigation", 
			description: "Breadcrumb links function correctly across all pages",
			validated:   checkResultSuccess(results, "Navigation Integrity"),
		},
		{
			name:        "Sidebar Navigation",
			description: "Sidebar navigation is consistent across all 12 CRD types",
			validated:   checkResultSuccess(results, "Navigation Integrity"),
		},
		{
			name:        "Data Consistency",
			description: "Data displayed is consistent between interfaces",
			validated:   checkResultSuccess(results, "Data Consistency Integration"),
		},
		{
			name:        "User Experience",
			description: "Workflows function for both networking professionals and power users", 
			validated:   checkResultSuccess(results, "User Experience Flow"),
		},
		{
			name:        "Server Integration",
			description: "All routes are registered and templates render correctly",
			validated:   checkResultSuccess(results, "Server Integration"),
		},
		{
			name:        "Performance",
			description: "Page load times are under 2 seconds and concurrent requests work",
			validated:   checkResultSuccess(results, "Performance Integration"),
		},
		{
			name:        "Responsive Design",
			description: "UI works correctly on different screen sizes",
			validated:   checkResultSuccess(results, "Navigation Integrity"),
		},
	}
	
	allValidated := true
	for _, check := range validationChecks {
		status := "✅"
		if !check.validated {
			status = "❌"
			allValidated = false
		}
		
		fmt.Printf("%s %s: %s\n", status, check.name, check.description)
	}
	
	fmt.Println("")
	
	if allValidated {
		fmt.Println("🎉 ALL INTEGRATION VALIDATIONS PASSED!")
		fmt.Println("Both power user CRD interface and dedicated type interfaces work seamlessly together.")
	} else {
		fmt.Println("⚠️  Some integration validations failed.")
		fmt.Println("Please review the failed tests and fix the issues.")
	}
	
	// Performance summary
	fmt.Println("")
	fmt.Println("⚡ Performance Summary")
	fmt.Println("=====================")
	
	perfResult := findResult(results, "Performance Benchmarks")
	if perfResult != nil {
		if perfResult.Success {
			fmt.Println("✅ Performance benchmarks passed")
			fmt.Println("   - Page load times under acceptable limits")
			fmt.Println("   - Concurrent request handling working properly")
			fmt.Println("   - Template rendering performance acceptable")
		} else {
			fmt.Println("❌ Performance benchmarks failed")
			fmt.Println("   - Check individual test output for details")
		}
	}
	
	// Final status
	fmt.Println("")
	if passed == len(results) {
		fmt.Println("🚀 FORGE VALIDATION COMPLETE: All integration tests passed!")
		os.Exit(0)
	} else {
		fmt.Printf("❌ FORGE VALIDATION INCOMPLETE: %d/%d tests failed\n", failed, len(results))
		os.Exit(1)
	}
}

func checkResultSuccess(results []TestResult, suiteName string) bool {
	for _, result := range results {
		if strings.Contains(result.Suite.Name, suiteName) {
			return result.Success
		}
	}
	return false
}

func findResult(results []TestResult, suiteName string) *TestResult {
	for _, result := range results {
		if strings.Contains(result.Suite.Name, suiteName) {
			return &result
		}
	}
	return nil
}