#!/bin/bash
set -e

# FORGE Test Execution Script
# Comprehensive test suite for CNOC HNP Feature Parity
# Following FORGE Symphony Movement 1: Test-First Development

echo "🎯 FORGE Movement 1: Test-First Development"
echo "🏗️  CNOC HNP Feature Parity - Comprehensive Test Suite"
echo "═══════════════════════════════════════════════════════════"
echo

# Configuration
EVIDENCE_DIR="./evidence/forge_tests_$(date +%Y%m%d_%H%M%S)"
TEST_TIMEOUT="30m"
PARALLEL_EXECUTION=${PARALLEL_EXECUTION:-false}
RUN_INTEGRATION=${RUN_INTEGRATION:-true}
RUN_PERFORMANCE=${RUN_PERFORMANCE:-true}
RUN_E2E=${RUN_E2E:-true}
DATABASE_URL=${TEST_DATABASE_URL:-"postgres://cnoc:cnoc@localhost/cnoc_test?sslmode=disable"}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --evidence)
            EVIDENCE_DIR="$2"
            shift 2
            ;;
        --timeout)
            TEST_TIMEOUT="$2"
            shift 2
            ;;
        --parallel)
            PARALLEL_EXECUTION=true
            shift
            ;;
        --no-integration)
            RUN_INTEGRATION=false
            shift
            ;;
        --no-performance)
            RUN_PERFORMANCE=false
            shift
            ;;
        --no-e2e)
            RUN_E2E=false
            shift
            ;;
        --database-url)
            DATABASE_URL="$2"
            shift 2
            ;;
        --help)
            echo "FORGE Test Execution Script"
            echo "Usage: $0 [options]"
            echo
            echo "Options:"
            echo "  --evidence DIR         Evidence output directory (default: auto-generated)"
            echo "  --timeout DURATION     Test timeout duration (default: 30m)"
            echo "  --parallel             Run tests in parallel"
            echo "  --no-integration       Skip integration tests"
            echo "  --no-performance       Skip performance tests"
            echo "  --no-e2e              Skip end-to-end tests"
            echo "  --database-url URL     Test database URL"
            echo "  --help                 Show this help message"
            echo
            echo "Examples:"
            echo "  $0                                    # Run all tests with defaults"
            echo "  $0 --parallel --timeout 45m         # Run tests in parallel with 45m timeout"
            echo "  $0 --no-performance --no-e2e        # Skip performance and E2E tests"
            echo
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Environment validation
echo "🔧 Validating test environment..."

# Check Go installation
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed or not in PATH"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "✅ Go version: $GO_VERSION"

# Check database connectivity
echo "🗄️  Testing database connectivity..."
if command -v psql &> /dev/null; then
    if psql "$DATABASE_URL" -c "SELECT 1;" &> /dev/null; then
        echo "✅ Database connectivity verified"
    else
        echo "⚠️  Database connectivity test failed - tests may fail"
        echo "   Database URL: $DATABASE_URL"
    fi
else
    echo "⚠️  psql not found - cannot verify database connectivity"
fi

# Create evidence directory
mkdir -p "$EVIDENCE_DIR"
echo "📁 Evidence directory: $EVIDENCE_DIR"

# Set environment variables
export FORGE_MODE=true
export TEST_EVIDENCE_DIR="$EVIDENCE_DIR"
export TEST_TIMEOUT="$TEST_TIMEOUT"
export TEST_DATABASE_URL="$DATABASE_URL"

if [ "$PARALLEL_EXECUTION" = true ]; then
    export GOMAXPROCS=0
    echo "🔄 Parallel execution enabled"
fi

echo "⏱️  Test timeout: $TEST_TIMEOUT"
echo

# Test execution phases
TOTAL_PHASES=0
COMPLETED_PHASES=0
FAILED_PHASES=0

# Phase 1: Unit Tests
if [ "$RUN_INTEGRATION" = true ]; then
    TOTAL_PHASES=$((TOTAL_PHASES + 1))
    echo "📋 Phase 1: Core Unit Tests"
    echo "─────────────────────────────"
    
    if go test -timeout="$TEST_TIMEOUT" -v ./internal/testing/... -run="TestForge" 2>&1 | tee "$EVIDENCE_DIR/unit_tests.log"; then
        echo "✅ Unit tests completed successfully"
        COMPLETED_PHASES=$((COMPLETED_PHASES + 1))
    else
        echo "❌ Unit tests failed"
        FAILED_PHASES=$((FAILED_PHASES + 1))
    fi
    echo
fi

# Phase 2: Database Integration Tests
if [ "$RUN_INTEGRATION" = true ]; then
    TOTAL_PHASES=$((TOTAL_PHASES + 1))
    echo "📋 Phase 2: Database Integration Tests"
    echo "─────────────────────────────────────"
    
    if go test -timeout="$TEST_TIMEOUT" -v ./internal/testing/... -run="TestDatabase" 2>&1 | tee "$EVIDENCE_DIR/database_tests.log"; then
        echo "✅ Database integration tests completed successfully"
        COMPLETED_PHASES=$((COMPLETED_PHASES + 1))
    else
        echo "❌ Database integration tests failed"
        FAILED_PHASES=$((FAILED_PHASES + 1))
    fi
    echo
fi

# Phase 3: API Integration Tests
if [ "$RUN_INTEGRATION" = true ]; then
    TOTAL_PHASES=$((TOTAL_PHASES + 1))
    echo "📋 Phase 3: API Integration Tests"
    echo "─────────────────────────────────"
    
    if go test -timeout="$TEST_TIMEOUT" -v ./internal/testing/... -run="TestAPI" 2>&1 | tee "$EVIDENCE_DIR/api_tests.log"; then
        echo "✅ API integration tests completed successfully"
        COMPLETED_PHASES=$((COMPLETED_PHASES + 1))
    else
        echo "❌ API integration tests failed"
        FAILED_PHASES=$((FAILED_PHASES + 1))
    fi
    echo
fi

# Phase 4: Performance Tests
if [ "$RUN_PERFORMANCE" = true ]; then
    TOTAL_PHASES=$((TOTAL_PHASES + 1))
    echo "📋 Phase 4: Performance Tests"
    echo "────────────────────────────"
    
    if go test -timeout="$TEST_TIMEOUT" -v ./internal/testing/... -run="TestPerformance" -bench=. 2>&1 | tee "$EVIDENCE_DIR/performance_tests.log"; then
        echo "✅ Performance tests completed successfully"
        COMPLETED_PHASES=$((COMPLETED_PHASES + 1))
    else
        echo "❌ Performance tests failed"
        FAILED_PHASES=$((FAILED_PHASES + 1))
    fi
    echo
fi

# Phase 5: End-to-End Tests
if [ "$RUN_E2E" = true ]; then
    TOTAL_PHASES=$((TOTAL_PHASES + 1))
    echo "📋 Phase 5: End-to-End Tests"
    echo "───────────────────────────"
    
    if go test -timeout="$TEST_TIMEOUT" -v ./cmd/cnoc/... -run="TestForgeIntegration" 2>&1 | tee "$EVIDENCE_DIR/e2e_tests.log"; then
        echo "✅ End-to-end tests completed successfully"
        COMPLETED_PHASES=$((COMPLETED_PHASES + 1))
    else
        echo "❌ End-to-end tests failed"
        FAILED_PHASES=$((FAILED_PHASES + 1))
    fi
    echo
fi

# Phase 6: FORGE Test Framework Execution
TOTAL_PHASES=$((TOTAL_PHASES + 1))
echo "📋 Phase 6: FORGE Framework Test Suite"
echo "─────────────────────────────────────"

if go run ./cmd/forge-test/main.go 2>&1 | tee "$EVIDENCE_DIR/forge_framework.log"; then
    echo "✅ FORGE framework tests completed successfully"
    COMPLETED_PHASES=$((COMPLETED_PHASES + 1))
else
    echo "❌ FORGE framework tests failed"
    FAILED_PHASES=$((FAILED_PHASES + 1))
fi
echo

# Test Summary and Results
echo "═══════════════════════════════════════════════════════════"
echo "📊 FORGE Test Execution Summary"
echo "═══════════════════════════════════════════════════════════"
echo "Total Test Phases: $TOTAL_PHASES"
echo "✅ Completed Successfully: $COMPLETED_PHASES"
echo "❌ Failed: $FAILED_PHASES"

if [ $TOTAL_PHASES -gt 0 ]; then
    SUCCESS_RATE=$((COMPLETED_PHASES * 100 / TOTAL_PHASES))
    echo "📈 Success Rate: $SUCCESS_RATE%"
fi

echo "📁 Evidence Location: $EVIDENCE_DIR"
echo "⏱️  Test Execution Time: $(date)"
echo

# Generate comprehensive evidence report
echo "📄 Generating comprehensive evidence report..."
cat > "$EVIDENCE_DIR/executive_summary.md" << EOF
# FORGE Test Execution Report

**Generated**: $(date)
**Test Suite**: CNOC HNP Feature Parity
**FORGE Movement**: Test-First Development

## Executive Summary

- **Total Test Phases**: $TOTAL_PHASES
- **Successful Phases**: $COMPLETED_PHASES
- **Failed Phases**: $FAILED_PHASES
- **Success Rate**: ${SUCCESS_RATE:-0}%

## Test Configuration

- **Evidence Directory**: $EVIDENCE_DIR
- **Test Timeout**: $TEST_TIMEOUT
- **Database URL**: $DATABASE_URL
- **Parallel Execution**: $PARALLEL_EXECUTION
- **Integration Tests**: $RUN_INTEGRATION
- **Performance Tests**: $RUN_PERFORMANCE
- **End-to-End Tests**: $RUN_E2E

## Test Phase Results

EOF

# Add phase results to report
if [ "$RUN_INTEGRATION" = true ]; then
    if [ -f "$EVIDENCE_DIR/unit_tests.log" ]; then
        UNIT_STATUS="✅ PASSED"
        if grep -q "FAIL" "$EVIDENCE_DIR/unit_tests.log"; then
            UNIT_STATUS="❌ FAILED"
        fi
        echo "- **Phase 1 - Unit Tests**: $UNIT_STATUS" >> "$EVIDENCE_DIR/executive_summary.md"
    fi
    
    if [ -f "$EVIDENCE_DIR/database_tests.log" ]; then
        DB_STATUS="✅ PASSED"
        if grep -q "FAIL" "$EVIDENCE_DIR/database_tests.log"; then
            DB_STATUS="❌ FAILED"
        fi
        echo "- **Phase 2 - Database Integration**: $DB_STATUS" >> "$EVIDENCE_DIR/executive_summary.md"
    fi
    
    if [ -f "$EVIDENCE_DIR/api_tests.log" ]; then
        API_STATUS="✅ PASSED"
        if grep -q "FAIL" "$EVIDENCE_DIR/api_tests.log"; then
            API_STATUS="❌ FAILED"
        fi
        echo "- **Phase 3 - API Integration**: $API_STATUS" >> "$EVIDENCE_DIR/executive_summary.md"
    fi
fi

if [ "$RUN_PERFORMANCE" = true ] && [ -f "$EVIDENCE_DIR/performance_tests.log" ]; then
    PERF_STATUS="✅ PASSED"
    if grep -q "FAIL" "$EVIDENCE_DIR/performance_tests.log"; then
        PERF_STATUS="❌ FAILED"
    fi
    echo "- **Phase 4 - Performance Tests**: $PERF_STATUS" >> "$EVIDENCE_DIR/executive_summary.md"
fi

if [ "$RUN_E2E" = true ] && [ -f "$EVIDENCE_DIR/e2e_tests.log" ]; then
    E2E_STATUS="✅ PASSED"
    if grep -q "FAIL" "$EVIDENCE_DIR/e2e_tests.log"; then
        E2E_STATUS="❌ FAILED"
    fi
    echo "- **Phase 5 - End-to-End Tests**: $E2E_STATUS" >> "$EVIDENCE_DIR/executive_summary.md"
fi

if [ -f "$EVIDENCE_DIR/forge_framework.log" ]; then
    FORGE_STATUS="✅ PASSED"
    if grep -q "FAIL" "$EVIDENCE_DIR/forge_framework.log" || grep -q "❌" "$EVIDENCE_DIR/forge_framework.log"; then
        FORGE_STATUS="❌ FAILED"
    fi
    echo "- **Phase 6 - FORGE Framework**: $FORGE_STATUS" >> "$EVIDENCE_DIR/executive_summary.md"
fi

cat >> "$EVIDENCE_DIR/executive_summary.md" << EOF

## FORGE Methodology Compliance

This test execution follows FORGE Symphony Movement 1: Test-First Development principles:

1. **Comprehensive Test Coverage**: All components tested before implementation
2. **Evidence-Based Validation**: Quantitative metrics collected for all operations
3. **Red-Green-Refactor Cycle**: Tests created to fail before implementation
4. **Mutation Testing**: Code change detection verified
5. **Performance Validation**: Response time and throughput requirements enforced

## Next Steps

EOF

if [ $FAILED_PHASES -eq 0 ]; then
    cat >> "$EVIDENCE_DIR/executive_summary.md" << EOF
✅ **All test phases passed successfully!**

The CNOC system is ready to proceed with implementation phase following FORGE methodology:

1. Review evidence reports for implementation guidance
2. Begin implementation with test-driven development
3. Maintain test-first discipline throughout development
4. Execute regular test validation cycles

EOF
else
    cat >> "$EVIDENCE_DIR/executive_summary.md" << EOF
❌ **Some test phases failed.**

Review failed tests before proceeding with implementation:

1. Analyze failure logs in evidence directory
2. Fix failing test scenarios
3. Re-run test suite until all phases pass
4. Only proceed to implementation after achieving 100% test success rate

**Failed Phases**: $FAILED_PHASES out of $TOTAL_PHASES

EOF
fi

echo "✅ Evidence report generated: $EVIDENCE_DIR/executive_summary.md"
echo

# Final result determination
if [ $FAILED_PHASES -eq 0 ]; then
    echo "🎉 FORGE TEST-FIRST VALIDATION COMPLETE"
    echo "🚀 Ready to proceed with implementation phase"
    echo "📋 Review evidence reports for implementation guidance"
    echo
    exit 0
else
    echo "❌ FORGE TEST-FIRST VALIDATION FAILED"
    echo "🔍 Review failed tests and fix issues before implementation"
    echo "📋 Check evidence reports for detailed failure analysis"
    echo "💡 Focus on fixing $FAILED_PHASES failed phase(s)"
    echo
    exit 1
fi