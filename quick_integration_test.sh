#!/bin/bash

# Quick Integration Test for CRD Interfaces
# Tests the key integration points between power user and dedicated interfaces

set -e

echo "🚀 Quick CRD Interface Integration Test"
echo "======================================"
echo ""

BASE_URL="http://localhost:8080"
PASSED=0
FAILED=0

test_endpoint() {
    local name="$1"
    local url="$2"
    local expected_content="$3"
    
    echo -n "Testing $name... "
    
    if response=$(curl -s -w "%{http_code}" "$BASE_URL$url" 2>/dev/null); then
        status_code="${response: -3}"
        content="${response%???}"
        
        if [ "$status_code" = "200" ] && [[ "$content" == *"$expected_content"* ]]; then
            echo "✅ PASS"
            ((PASSED++))
        else
            echo "❌ FAIL (Status: $status_code)"
            ((FAILED++))
        fi
    else
        echo "❌ FAIL (Connection Error)"
        ((FAILED++))
    fi
}

test_navigation() {
    local source_url="$1"
    local target_url="$2"
    local link_text="$3"
    
    echo -n "Testing navigation $source_url → $target_url... "
    
    if source_content=$(curl -s "$BASE_URL$source_url" 2>/dev/null); then
        if [[ "$source_content" == *"$target_url"* ]] && [[ "$source_content" == *"$link_text"* ]]; then
            if target_response=$(curl -s -w "%{http_code}" "$BASE_URL$target_url" 2>/dev/null); then
                status_code="${target_response: -3}"
                if [ "$status_code" = "200" ]; then
                    echo "✅ PASS"
                    ((PASSED++))
                else
                    echo "❌ FAIL (Target not accessible)"
                    ((FAILED++))
                fi
            else
                echo "❌ FAIL (Target connection error)"
                ((FAILED++))
            fi
        else
            echo "❌ FAIL (Link not found)"
            ((FAILED++))
        fi
    else
        echo "❌ FAIL (Source connection error)"
        ((FAILED++))
    fi
}

# Check if server is running
echo "🔍 Checking server availability..."
if ! curl -s "$BASE_URL/health" > /dev/null 2>&1; then
    echo "❌ Server not running on $BASE_URL"
    echo "Please start the server with: go run cmd/cnoc/main.go"
    exit 1
fi
echo "✅ Server is running"
echo ""

# Test 1: Core Interface Accessibility
echo "1️⃣ Testing Core Interface Accessibility"
test_endpoint "Power User CRDs" "/crds" "Custom Resource Definitions"
test_endpoint "VPC Dedicated" "/crds/vpcs" "Virtual Private Clouds"
test_endpoint "Connections Dedicated" "/crds/connections" "Connection"
test_endpoint "Switches Dedicated" "/crds/switches" "Switch"
echo ""

# Test 2: Navigation Integration
echo "2️⃣ Testing Navigation Integration"
test_navigation "/crds" "/crds/vpcs" "VPC Resources"
test_navigation "/crds" "/crds/connections" "Connection Resources"
test_navigation "/crds" "/crds/switches" "Switch Resources"
test_navigation "/crds" "/crds/servers" "Server Resources"
echo ""

# Test 3: All 12 CRD Type Pages
echo "3️⃣ Testing All 12 CRD Type Pages"
test_endpoint "VPCs" "/crds/vpcs" "VPC"
test_endpoint "Connections" "/crds/connections" "Connection"
test_endpoint "Switches" "/crds/switches" "Switch"
test_endpoint "Servers" "/crds/servers" "Server"
test_endpoint "External Systems" "/crds/external-systems" "External"
test_endpoint "External Attachments" "/crds/external-attachments" "Attachment"
test_endpoint "External Peerings" "/crds/external-peerings" "Peering"
test_endpoint "IPv4 Namespaces" "/crds/ipv4-namespaces" "Namespace"
test_endpoint "VPC Attachments" "/crds/vpc-attachments" "Attachment"
test_endpoint "VPC Peerings" "/crds/vpc-peerings" "Peering"
test_endpoint "Switch Groups" "/crds/switch-groups" "Group"
test_endpoint "VLAN Namespaces" "/crds/vlan-namespaces" "Namespace"
echo ""

# Test 4: API Endpoints
echo "4️⃣ Testing API Endpoints"
test_endpoint "Dashboard Stats API" "/api/v1/dashboard/stats" "fabricCount"
test_endpoint "Fabrics API" "/api/v1/fabrics" "["
test_endpoint "Health Check" "/health" "healthy"
test_endpoint "Ready Check" "/ready" "ready"
echo ""

# Test 5: Template Integrity
echo "5️⃣ Testing Template Integrity"
echo -n "Testing Power User template integrity... "
if content=$(curl -s "$BASE_URL/crds" 2>/dev/null); then
    if [[ "$content" == *"<!DOCTYPE html>"* ]] && [[ "$content" == *"</html>"* ]] && [[ "$content" != *"template:"* ]]; then
        echo "✅ PASS"
        ((PASSED++))
    else
        echo "❌ FAIL (Template errors detected)"
        ((FAILED++))
    fi
else
    echo "❌ FAIL (Connection error)"
    ((FAILED++))
fi

echo -n "Testing VPC template integrity... "
if content=$(curl -s "$BASE_URL/crds/vpcs" 2>/dev/null); then
    if [[ "$content" == *"<!DOCTYPE html>"* ]] && [[ "$content" == *"</html>"* ]] && [[ "$content" != *"template:"* ]]; then
        echo "✅ PASS"
        ((PASSED++))
    else
        echo "❌ FAIL (Template errors detected)"
        ((FAILED++))
    fi
else
    echo "❌ FAIL (Connection error)"
    ((FAILED++))
fi
echo ""

# Test 6: Performance Check
echo "6️⃣ Testing Performance"
echo -n "Testing page load performance... "
start_time=$(date +%s%N)
if curl -s "$BASE_URL/crds" > /dev/null 2>&1; then
    end_time=$(date +%s%N)
    duration=$(( (end_time - start_time) / 1000000 ))  # Convert to milliseconds
    if [ $duration -lt 3000 ]; then
        echo "✅ PASS (${duration}ms)"
        ((PASSED++))
    else
        echo "⚠️ SLOW (${duration}ms - over 3s limit)"
        ((FAILED++))
    fi
else
    echo "❌ FAIL (Connection error)"
    ((FAILED++))
fi
echo ""

# Results Summary
echo "📊 Test Results Summary"
echo "======================="
echo "Total Tests: $((PASSED + FAILED))"
echo "Passed: $PASSED"
echo "Failed: $FAILED"
echo "Success Rate: $(( PASSED * 100 / (PASSED + FAILED) ))%"
echo ""

if [ $FAILED -eq 0 ]; then
    echo "🎉 ALL TESTS PASSED!"
    echo ""
    echo "✅ Integration Validation Complete:"
    echo "   • Power user CRD management interface: Working"
    echo "   • All 12 dedicated CRD type interfaces: Accessible"
    echo "   • Navigation between interfaces: Functional"
    echo "   • API endpoints: Responding correctly"
    echo "   • Template rendering: No errors detected"
    echo "   • Performance: Meeting requirements"
    echo ""
    echo "🚀 Both interfaces work seamlessly together!"
else
    echo "❌ Some tests failed ($FAILED failures)"
    echo ""
    echo "Please review the failed tests above and check:"
    echo "   • Server is running correctly"
    echo "   • All templates are properly configured"
    echo "   • Network connectivity is working"
    exit 1
fi