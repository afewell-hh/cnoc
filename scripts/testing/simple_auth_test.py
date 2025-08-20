#!/usr/bin/env python3
"""
Simple Authentication Test Script
Quick validation of authentication fixes
"""

import requests
import json
import sys
import time

def test_authentication_fixes():
    """Test the authentication fixes"""
    base_url = "http://localhost:8000"
    fabric_id = 1
    
    print("🔐 Testing Authentication Fixes")
    print("=" * 50)
    
    session = requests.Session()
    results = []
    
    # Test 1: Unauthenticated access to fabric page
    print("\n📋 Test 1: Unauthenticated fabric page access")
    try:
        fabric_url = f"{base_url}/plugins/hedgehog/fabrics/{fabric_id}/"
        response = session.get(fabric_url, allow_redirects=False)
        
        print(f"   Status: {response.status_code}")
        print(f"   Headers: {dict(response.headers)}")
        
        if response.status_code in [302, 301]:
            location = response.headers.get('Location', '')
            print(f"   Redirect location: {location}")
            if 'login' in location.lower():
                print("✅ PASS: Correctly redirected to login")
                results.append(("Fabric page authentication", True))
            else:
                print("❌ FAIL: Redirected but not to login page")
                results.append(("Fabric page authentication", False))
        elif response.status_code == 404:
            print("⚠️  WARNING: Fabric not found (404) - this might be expected")
            # Let's also test the fabric list page
            list_url = f"{base_url}/plugins/hedgehog/fabrics/"
            list_response = session.get(list_url, allow_redirects=False)
            if list_response.status_code in [302, 301] and 'login' in list_response.headers.get('Location', '').lower():
                print("✅ PASS: Fabric list redirected to login (authentication working)")
                results.append(("Fabric page authentication", True))
            else:
                print(f"❌ FAIL: Fabric list got {list_response.status_code} instead of login redirect")
                results.append(("Fabric page authentication", False))
        else:
            print(f"❌ FAIL: Expected login redirect, got {response.status_code}")
            results.append(("Fabric page authentication", False))
    except Exception as e:
        print(f"❌ ERROR: {e}")
        results.append(("Fabric page authentication", False))
    
    # Test 2: AJAX sync request without authentication  
    print("\n📋 Test 2: AJAX sync request authentication")
    try:
        sync_url = f"{base_url}/plugins/hedgehog/fabrics/{fabric_id}/sync/"
        headers = {
            'X-Requested-With': 'XMLHttpRequest',
            'Content-Type': 'application/json',
            'Accept': 'application/json'
        }
        
        print(f"   Testing URL: {sync_url}")
        response = session.post(sync_url, headers=headers)
        print(f"   Status: {response.status_code}")
        print(f"   Content-Type: {response.headers.get('content-type', 'Unknown')}")
        
        if response.status_code == 401:
            # Check if it's JSON response
            content_type = response.headers.get('content-type', '')
            if 'json' in content_type.lower():
                try:
                    data = response.json()
                    print("✅ PASS: Returned JSON 401 authentication error")
                    print(f"   Response: {data.get('error', 'No error message')}")
                    results.append(("AJAX authentication JSON response", True))
                except json.JSONDecodeError:
                    print("❌ FAIL: 401 status but not valid JSON")
                    results.append(("AJAX authentication JSON response", False))
            else:
                print(f"❌ FAIL: 401 status but content-type is {content_type}")
                results.append(("AJAX authentication JSON response", False))
        else:
            print(f"❌ FAIL: Expected 401, got {response.status_code}")
            results.append(("AJAX authentication JSON response", False))
    except Exception as e:
        print(f"❌ ERROR: {e}")
        results.append(("AJAX authentication JSON response", False))
    
    # Test 3: Check for HTML in AJAX response (common issue)
    print("\n📋 Test 3: AJAX HTML response check")
    try:
        sync_url = f"{base_url}/plugins/hedgehog/fabrics/{fabric_id}/sync/"
        headers = {
            'X-Requested-With': 'XMLHttpRequest',
        }
        
        print(f"   Testing URL: {sync_url}")
        response = session.post(sync_url, headers=headers)
        response_text = response.text[:200]  # First 200 chars
        print(f"   Status: {response.status_code}")
        print(f"   Content-Type: {response.headers.get('content-type', 'Unknown')}")
        print(f"   Response preview: {response_text}")
        
        if '<!DOCTYPE' in response_text or '<html' in response_text.lower():
            print("❌ FAIL: AJAX request returned HTML page")
            print(f"   Content preview: {response_text}")
            results.append(("AJAX no HTML response", False))
        else:
            print("✅ PASS: AJAX request did not return HTML page")
            results.append(("AJAX no HTML response", True))
    except Exception as e:
        print(f"❌ ERROR: {e}")
        results.append(("AJAX no HTML response", False))
    
    # Summary
    print("\n" + "=" * 50)
    print("📊 TEST SUMMARY")
    print("=" * 50)
    
    passed = sum(1 for _, status in results if status)
    total = len(results)
    
    for test_name, status in results:
        status_icon = "✅" if status else "❌"
        print(f"{status_icon} {test_name}")
    
    print(f"\n🎯 Overall: {passed}/{total} tests passed ({passed/total*100:.1f}%)")
    
    if passed == total:
        print("🎉 All authentication fixes are working!")
        return True
    else:
        print("⚠️  Some authentication issues remain")
        return False

if __name__ == "__main__":
    success = test_authentication_fixes()
    sys.exit(0 if success else 1)