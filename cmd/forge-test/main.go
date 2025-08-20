package main

import (
	"fmt"
	"os"

	forgetesting "github.com/hedgehog/cnoc/internal/testing"
)

// FORGE Test Runner Main Entry Point
// Implements FORGE Symphony Movement 1: Test-First Development
// 
// Usage:
//   go run cmd/forge-test/main.go
//   go run cmd/forge-test/main.go -integration -performance -e2e
//   go run cmd/forge-test/main.go -evidence ./custom-evidence-dir
//   go run cmd/forge-test/main.go -timeout 45m -parallel

func main() {
	fmt.Println("🎯 FORGE Movement 1: Test-First Development")
	fmt.Println("🏗️  CNOC HNP Feature Parity Test Suite")
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println()
	
	// Run the comprehensive FORGE test suite
	exitCode := forgetesting.RunFORGETestSuite()
	
	if exitCode == 0 {
		fmt.Println()
		fmt.Println("✅ FORGE TEST-FIRST VALIDATION COMPLETE")
		fmt.Println("🚀 Ready to proceed with implementation phase")
		fmt.Println("📋 Review evidence reports for implementation guidance")
	} else {
		fmt.Println()
		fmt.Println("❌ FORGE TEST-FIRST VALIDATION FAILED")
		fmt.Println("🔍 Review failed tests and fix issues before implementation")
		fmt.Println("📋 Check evidence reports for detailed failure analysis")
	}
	
	os.Exit(exitCode)
}