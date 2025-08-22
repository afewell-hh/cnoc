#!/bin/bash

# FORGE GREEN PHASE VERIFICATION
# Test that sidebar navigation badges show non-zero counts as required by failing test

echo "🧪 FORGE GREEN PHASE VERIFICATION"
echo "Testing sidebar navigation badge counts across pages..."
echo "Original Issue: All badges showed '0' - should show real counts or be hidden"

pages=(
    "/"
    "/crds/vpcs"
    "/crds/connections" 
    "/crds/servers"
    "/crds/external-systems"
    "/crds/vpc-attachments"
)

total_tests=0
passing_tests=0

for page in "${pages[@]}"; do
    echo "=== Testing page: $page ==="
    
    # Get all badge counts from the page
    badge_counts=$(curl -s "http://localhost:8080$page" | grep -o 'class="nav-badge">[0-9]*</span>' | grep -o '[0-9]*' | head -5)
    
    if [ -z "$badge_counts" ]; then
        echo "❌ No badges found on page $page"
        total_tests=$((total_tests + 1))
        continue
    fi
    
    # Count how many badges show 0 vs non-zero
    zero_count=0
    nonzero_count=0
    total_badge_count=0
    
    while IFS= read -r count; do
        total_badge_count=$((total_badge_count + 1))
        if [ "$count" = "0" ]; then
            zero_count=$((zero_count + 1))
        else
            nonzero_count=$((nonzero_count + 1))
        fi
    done <<< "$badge_counts"
    
    total_tests=$((total_tests + 1))
    
    # Test requirement: Not ALL badges should be zero
    if [ $total_badge_count -gt 0 ] && [ $nonzero_count -gt 0 ]; then
        echo "✅ PASS: Found $nonzero_count non-zero badges, $zero_count zero badges"
        echo "   Badge counts: $(echo "$badge_counts" | tr '\n' ' ')"
        passing_tests=$((passing_tests + 1))
    else
        echo "❌ FAIL: All badges show zero ($zero_count zeros, $nonzero_count non-zeros)"
        echo "   Badge counts: $(echo "$badge_counts" | tr '\n' ' ')"
    fi
    echo
done

echo "=== FORGE GREEN PHASE RESULTS ==="
echo "Tests passed: $passing_tests/$total_tests"

if [ $passing_tests -eq $total_tests ]; then
    echo "🎉 GREEN PHASE SUCCESS: All tests pass - sidebar badges show real counts!"
    echo "✅ Issue #3 UX Enhancement requirement satisfied"
    exit 0
else
    echo "⚠️  GREEN PHASE PARTIAL: Some tests still failing"
    echo "🔄 Needs further investigation"
    exit 1
fi