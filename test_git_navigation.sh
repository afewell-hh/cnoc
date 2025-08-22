#!/bin/bash

echo "🔍 Testing Git Repository Navigation Implementation"
echo "================================================="

echo ""
echo "1. Checking if GitOps section is in base_with_sidebar.html:"
if grep -q "GitOps" /home/ubuntu/cc/cnoc/web/templates/base_with_sidebar.html; then
    echo "✅ GitOps section found in sidebar template"
    grep -A5 -B1 "GitOps" /home/ubuntu/cc/cnoc/web/templates/base_with_sidebar.html | head -10
else
    echo "❌ GitOps section NOT found in sidebar template"
fi

echo ""
echo "2. Checking if Git repositories link is properly configured:"
if grep -q "href=\"/repositories\"" /home/ubuntu/cc/cnoc/web/templates/base_with_sidebar.html; then
    echo "✅ Git repositories navigation link found"
    grep -A3 -B1 "repositories" /home/ubuntu/cc/cnoc/web/templates/base_with_sidebar.html | head -8
else
    echo "❌ Git repositories navigation link NOT found"
fi

echo ""
echo "3. Checking if repository_list template routing is configured:"
if grep -q "repository_list" /home/ubuntu/cc/cnoc/web/templates/base_with_sidebar.html; then
    echo "✅ Repository list template routing found"
    grep -A2 -B1 "repository_list" /home/ubuntu/cc/cnoc/web/templates/base_with_sidebar.html
else
    echo "❌ Repository list template routing NOT found"
fi

echo ""
echo "4. Checking if RepositoryCount is in DashboardStats:"
if grep -q "RepositoryCount" /home/ubuntu/cc/cnoc/internal/web/handlers.go; then
    echo "✅ RepositoryCount field found in handlers"
    grep -A2 -B2 "RepositoryCount" /home/ubuntu/cc/cnoc/internal/web/handlers.go | head -5
else
    echo "❌ RepositoryCount field NOT found"
fi

echo ""
echo "5. Checking repository template existence:"
if [ -f "/home/ubuntu/cc/cnoc/web/templates/repository_list.html" ]; then
    echo "✅ Repository list template exists"
    head -5 /home/ubuntu/cc/cnoc/web/templates/repository_list.html
else
    echo "❌ Repository list template does NOT exist"
fi

echo ""
echo "6. Testing server response (if running):"
if curl -s --max-time 3 http://localhost:8080/ >/dev/null 2>&1; then
    echo "✅ Server is running, testing navigation:"
    
    # Test if GitOps section appears in sidebar
    if curl -s --max-time 5 http://localhost:8080/ | grep -q "GitOps"; then
        echo "✅ GitOps section appears in live navigation"
    else
        echo "⚠️  GitOps section NOT in live navigation (may need server restart)"
    fi
    
    # Test repository route
    if curl -s --max-time 5 http://localhost:8080/repositories | grep -q "Repository Management"; then
        echo "✅ Repository route returns correct content"
    else
        echo "⚠️  Repository route returns incorrect content (template issue)"
    fi
else
    echo "⚠️  Server not running - cannot test live functionality"
fi

echo ""
echo "================================================="
echo "🎯 Git Repository Navigation Test Complete"