#!/usr/bin/env python3
"""
Test and fix sync button authentication issues
Following issue #44 requirements for comprehensive validation
"""

import requests
import re
import json
from bs4 import BeautifulSoup

def test_sync_buttons_with_proper_auth():
    """Test sync buttons with proper session authentication"""
    
    session = requests.Session()
    base_url = "http://localhost:8000"
    
    print("🔧 TESTING SYNC BUTTON AUTHENTICATION FIX")
    print("=" * 60)
    
    # Step 1: Get login page
    print("1. Getting login page...")
    login_page = session.get(f"{base_url}/login/")
    soup = BeautifulSoup(login_page.text, 'html.parser')
    csrf_token = soup.find('input', {'name': 'csrfmiddlewaretoken'})['value']
    print(f"   CSRF Token: {csrf_token[:20]}...")
    
    # Step 2: Login with proper form data
    print("2. Logging in...")
    login_data = {
        'username': 'admin',
        'password': 'admin', 
        'csrfmiddlewaretoken': csrf_token
    }
    
    login_response = session.post(f"{base_url}/login/", data=login_data)
    print(f"   Status: {login_response.status_code}")
    
    if login_response.status_code != 302:
        print("   ❌ Login failed")
        return
    
    # Step 3: Access fabric page to get fresh CSRF token
    print("3. Getting fabric page...")
    fabric_url = f"{base_url}/plugins/hedgehog/fabrics/35/"
    fabric_page = session.get(fabric_url)
    
    if fabric_page.status_code != 200:
        print(f"   ❌ Cannot access fabric page: {fabric_page.status_code}")
        return
    
    # Extract CSRF token from page
    csrf_match = re.search(r'window\.CSRF_TOKEN = "([^"]+)"', fabric_page.text)
    if not csrf_match:
        print("   ❌ Cannot find CSRF token in page")
        return
    
    csrf_token = csrf_match.group(1)
    print(f"   ✅ Got fabric page CSRF token: {csrf_token[:20]}...")
    
    # Step 4: Test Sync from Fabric button
    print("4. Testing 'Sync from Fabric' button...")
    sync_fabric_url = f"{base_url}/plugins/hedgehog/fabrics/35/sync/"
    
    headers = {
        'X-CSRFToken': csrf_token,
        'X-Requested-With': 'XMLHttpRequest',
        'Content-Type': 'application/json',
        'Referer': fabric_url
    }
    
    sync_response = session.post(sync_fabric_url, headers=headers, json={})
    print(f"   Status: {sync_response.status_code}")
    
    if sync_response.status_code == 200:
        print("   ✅ Sync from Fabric - SUCCESS!")
        try:
            result = sync_response.json()
            print(f"   Response: {result}")
        except:
            print(f"   Response: {sync_response.text[:200]}...")
    else:
        print(f"   ❌ Sync from Fabric - FAILED: {sync_response.status_code}")
        print(f"   Response: {sync_response.text[:200]}...")
    
    # Step 5: Test Sync from Git button  
    print("5. Testing 'Sync from Git' button...")
    sync_git_url = f"{base_url}/plugins/hedgehog/fabrics/35/github-sync/"
    
    git_response = session.post(sync_git_url, headers=headers, json={})
    print(f"   Status: {git_response.status_code}")
    
    if git_response.status_code == 200:
        print("   ✅ Sync from Git - SUCCESS!")
        try:
            result = git_response.json()
            print(f"   Response: {result}")
        except:
            print(f"   Response: {git_response.text[:200]}...")
    else:
        print(f"   ❌ Sync from Git - FAILED: {git_response.status_code}")
        print(f"   Response: {git_response.text[:200]}...")
    
    print("\n🎯 TEST SUMMARY:")
    print("=" * 60)
    return {
        'login_success': login_response.status_code == 302,
        'fabric_access': fabric_page.status_code == 200,
        'sync_fabric_status': sync_response.status_code,
        'sync_git_status': git_response.status_code,
        'csrf_token_found': csrf_match is not None
    }

if __name__ == "__main__":
    try:
        results = test_sync_buttons_with_proper_auth()
        print(f"Results: {json.dumps(results, indent=2)}")
    except Exception as e:
        print(f"❌ Test failed: {str(e)}")
        import traceback
        traceback.print_exc()