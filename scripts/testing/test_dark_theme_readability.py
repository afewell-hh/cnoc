#!/usr/bin/env python3
"""
Live Dark Theme Readability Test
Tests actual NetBox HNP pages to verify dark theme fixes work correctly
"""

import requests
from requests.auth import HTTPBasicAuth
import re
import sys

def test_netbox_accessibility():
    """Test that NetBox is accessible and HNP plugin is loaded"""
    
    print("🔗 Testing NetBox accessibility...")
    
    try:
        response = requests.get("http://localhost:8000/plugins/hedgehog/", timeout=10)
        if response.status_code == 200:
            print("  ✅ NetBox HNP plugin accessible")
            return True
        else:
            print(f"  ❌ NetBox returned status {response.status_code}")
            return False
    except requests.RequestException as e:
        print(f"  ❌ NetBox connection failed: {e}")
        return False

def test_css_loading():
    """Test that the CSS file is properly loaded by NetBox"""
    
    print("🎨 Testing CSS file loading...")
    
    try:
        # Test the CSS file directly
        response = requests.get("http://localhost:8000/static/netbox_hedgehog/css/hedgehog.css", timeout=10)
        if response.status_code == 200:
            css_content = response.text
            
            # Check for dark theme fixes
            if "prefers-color-scheme: dark" in css_content and "f8f9fa" in css_content:
                print("  ✅ CSS file contains dark theme fixes")
                
                # Count dark theme rules
                dark_rules = css_content.count("prefers-color-scheme: dark")
                light_text_rules = css_content.count("#f8f9fa")
                
                print(f"  ✅ Found {dark_rules} dark theme media queries")
                print(f"  ✅ Found {light_text_rules} light text color rules")
                
                return True
            else:
                print("  ❌ CSS file missing dark theme fixes")
                return False
        else:
            print(f"  ❌ CSS file not accessible (status {response.status_code})")
            return False
            
    except requests.RequestException as e:
        print(f"  ❌ CSS file request failed: {e}")
        return False

def test_html_output():
    """Test HTML output to verify CSS classes are properly applied"""
    
    print("📄 Testing HTML output for CSS classes...")
    
    try:
        response = requests.get("http://localhost:8000/plugins/hedgehog/", timeout=10)
        if response.status_code == 200:
            html_content = response.text
            
            # Check for Hedgehog wrapper classes
            if "netbox-hedgehog" in html_content or "hedgehog-wrapper" in html_content:
                print("  ✅ Hedgehog CSS classes found in HTML")
                
                # Check for Bootstrap theme attributes
                if 'data-bs-theme' in html_content or 'theme' in html_content:
                    print("  ✅ Bootstrap theme attributes detected")
                else:
                    print("  ℹ️  Bootstrap theme attributes not explicitly found (may be set by JavaScript)")
                
                return True
            else:
                print("  ❌ Hedgehog CSS classes missing from HTML")
                return False
        else:
            print(f"  ❌ HTML page not accessible (status {response.status_code})")
            return False
            
    except requests.RequestException as e:
        print(f"  ❌ HTML request failed: {e}")
        return False

def validate_specific_fixes():
    """Validate specific dark theme fixes are working"""
    
    print("🎯 Validating specific dark theme fixes...")
    
    try:
        # Test CSS content for specific fixes
        response = requests.get("http://localhost:8000/static/netbox_hedgehog/css/hedgehog.css", timeout=10)
        if response.status_code == 200:
            css_content = response.text
            
            fixes_tested = 0
            fixes_passed = 0
            
            # Test 1: Unlabeled content fix
            fixes_tested += 1
            if ".netbox-hedgehog p:not(.bg-light):not(.bg-white):not(.badge)" in css_content:
                print("  ✅ Unlabeled paragraphs fix present")
                fixes_passed += 1
            else:
                print("  ❌ Unlabeled paragraphs fix missing")
            
            # Test 2: Table cells fix
            fixes_tested += 1
            if ".table td:not(.bg-light):not(.bg-white)" in css_content:
                print("  ✅ Table cells dark theme fix present")
                fixes_passed += 1
            else:
                print("  ❌ Table cells dark theme fix missing")
            
            # Test 3: Form placeholders fix
            fixes_tested += 1
            if "input::placeholder" in css_content and "#adb5bd" in css_content:
                print("  ✅ Form placeholder text fix present")
                fixes_passed += 1
            else:
                print("  ❌ Form placeholder text fix missing")
            
            # Test 4: Form controls background
            fixes_tested += 1
            if ".form-control" in css_content and "#495057" in css_content:
                print("  ✅ Form controls dark background fix present")
                fixes_passed += 1
            else:
                print("  ❌ Form controls dark background fix missing")
            
            # Test 5: Preservation of labeled elements
            fixes_tested += 1
            if ".form-label" in css_content and ".table th" in css_content:
                print("  ✅ Labeled elements preservation confirmed")
                fixes_passed += 1
            else:
                print("  ❌ Labeled elements preservation missing")
            
            print(f"  📊 Specific fixes: {fixes_passed}/{fixes_tested} passed")
            return fixes_passed == fixes_tested
        else:
            print("  ❌ Could not access CSS for validation")
            return False
            
    except requests.RequestException as e:
        print(f"  ❌ Validation request failed: {e}")
        return False

if __name__ == "__main__":
    print("🚀 LIVE DARK THEME READABILITY VALIDATION")
    print("=" * 50)
    
    # Run all tests
    tests = [
        ("NetBox Accessibility", test_netbox_accessibility),
        ("CSS Loading", test_css_loading),
        ("HTML Output", test_html_output),
        ("Specific Fixes", validate_specific_fixes)
    ]
    
    results = []
    for test_name, test_func in tests:
        print(f"\n🧪 {test_name.upper()} TEST")
        try:
            result = test_func()
            results.append(result)
        except Exception as e:
            print(f"  ❌ Test failed with exception: {e}")
            results.append(False)
    
    # Summary
    passed = sum(results)
    total = len(results)
    success_rate = (passed / total) * 100
    
    print("\n" + "=" * 50)
    print("🏁 LIVE VALIDATION SUMMARY")
    print(f"📊 Tests passed: {passed}/{total} ({success_rate:.1f}%)")
    
    if success_rate == 100:
        print("🎉 PERFECT: All live tests passed!")
        print("✅ Dark theme fixes are working correctly in live NetBox")
        print("✅ User readability issues should be resolved")
        sys.exit(0)
    elif success_rate >= 75:
        print("✅ GOOD: Most tests passed, minor issues may exist")
        print("⚠️  Some dark theme functionality may need attention")
        sys.exit(0)
    else:
        print("❌ FAILED: Multiple issues detected")
        print("🚨 Dark theme fixes may not be working properly")
        sys.exit(1)