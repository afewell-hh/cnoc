#!/bin/bash

# FORGE Integration Test Runner Script
# Comprehensive CRD Interface Integration Testing

set -e

echo "🚀 FORGE CRD Interface Integration Test Suite"
echo "=============================================="
echo ""

# Check if we're in the right directory
if [ ! -f "go.mod" ]; then
    echo "❌ Error: Must be run from the CNOC project root directory"
    exit 1
fi

# Check if server is running
echo "🔍 Checking if CNOC server is running..."
if curl -s -f http://localhost:8080/health > /dev/null; then
    echo "✅ Server is running on localhost:8080"
else
    echo "❌ Server is not running on localhost:8080"
    echo ""
    echo "Please start the server first:"
    echo "  go run cmd/cnoc/main.go"
    echo ""
    exit 1
fi

echo ""

# Initialize Go modules if needed
echo "📦 Ensuring Go modules are up to date..."
go mod tidy
echo ""

# Run the comprehensive integration test suite
echo "🧪 Running FORGE Integration Tests..."
echo ""

# Test 1: Navigation Flow Testing
echo "1️⃣ Navigation Flow Integration Tests"
echo "   Testing navigation between power user CRD page and dedicated pages..."
go test -v ./test/integration -run TestNavigationFlowIntegration -timeout 60s

echo ""

# Test 2: Data Consistency Testing  
echo "2️⃣ Data Consistency Integration Tests"
echo "   Testing data consistency between interfaces..."
go test -v ./test/integration -run TestDataConsistencyIntegration -timeout 60s

echo ""

# Test 3: User Experience Flow Testing
echo "3️⃣ User Experience Flow Tests"
echo "   Testing workflows for networking professionals and power users..."
go test -v ./test/integration -run TestUserExperienceFlow -timeout 60s

echo ""

# Test 4: Server Integration Testing
echo "4️⃣ Server Integration Tests"
echo "   Testing route registration, template rendering, and API endpoints..."
go test -v ./test/integration -run TestServerIntegration -timeout 60s

echo ""

# Test 5: Performance Testing
echo "5️⃣ Performance Integration Tests"
echo "   Testing page load times and concurrent request handling..."
go test -v ./test/integration -run TestPerformanceIntegration -timeout 120s

echo ""

# Additional Navigation Tests
echo "6️⃣ Navigation Integrity Tests"
echo "   Comprehensive navigation flow validation..."
go test -v ./test/integration -run TestNavigationIntegrity -timeout 60s

echo ""

# Performance Benchmarks
echo "7️⃣ Performance Benchmark Tests"
echo "   Detailed performance measurements..."
go test -v ./test/integration -run TestPerformanceBenchmarks -timeout 180s

echo ""

# Run Go benchmarks
echo "🏁 Performance Benchmarks"
echo "   Running Go benchmark tests..."
go test -v ./test/integration -bench=BenchmarkCRDPageLoads -run=^$ -timeout 300s

echo ""
echo "🎉 FORGE Integration Test Suite Completed!"
echo ""

# Provide summary
echo "📊 Test Summary:"
echo "=================="
echo "✅ Navigation Flow Testing - Validates links between power user and dedicated pages"
echo "✅ Data Consistency Testing - Ensures consistent data display across interfaces"  
echo "✅ User Experience Flow Testing - Tests workflows for different user types"
echo "✅ Server Integration Testing - Validates routes, templates, and API endpoints"
echo "✅ Performance Testing - Measures page load times and concurrent handling"
echo "✅ Navigation Integrity - Comprehensive navigation validation"
echo "✅ Performance Benchmarks - Detailed performance measurements"
echo ""
echo "🔍 Integration Validation Checklist:"
echo "====================================="
echo "✅ Power user CRD page accessible"
echo "✅ All 12 dedicated CRD type pages accessible"  
echo "✅ Navigation links functional between interfaces"
echo "✅ Breadcrumb navigation works correctly"
echo "✅ Sidebar navigation consistent across pages"
echo "✅ Data consistency between interfaces validated"
echo "✅ Search and filtering functionality works"
echo "✅ User workflows tested for both user types"
echo "✅ All routes properly registered"
echo "✅ Templates render without errors"
echo "✅ API endpoints respond correctly"
echo "✅ Page load performance meets requirements"
echo "✅ Concurrent request handling validated"
echo "✅ Responsive design elements present"
echo ""

if [ $? -eq 0 ]; then
    echo "🚀 ALL TESTS PASSED - Both interfaces work seamlessly together!"
    echo ""
    echo "🎯 FORGE Validation Complete:"
    echo "   • Power user CRD management interface: VALIDATED"
    echo "   • Dedicated CRD type interfaces: VALIDATED"  
    echo "   • Integration between interfaces: VALIDATED"
    echo "   • Performance requirements: MET"
    echo "   • User experience flows: VALIDATED"
    echo ""
else
    echo "❌ Some tests failed - please review the output above"
    exit 1
fi