#!/usr/bin/env python3
"""
Check if fabrics exist and test correct URLs
"""

import requests
from pathlib import Path

def test_netbox_plugin_structure():
    """Test NetBox plugin structure and fabric existence"""
    
    print("🔍 Testing NetBox Plugin Structure...")
    
    base_url = "http://localhost:8000"
    
    # Test 1: Main plugin page
    print("\n1️⃣  Testing main plugin page...")
    plugin_response = requests.get(f"{base_url}/plugins/netbox-hedgehog/")
    print(f"   Status: {plugin_response.status_code}")
    if plugin_response.status_code == 200:
        print("   ✅ Plugin accessible")
    elif plugin_response.status_code == 302:
        print(f"   🔄 Redirects to: {plugin_response.headers.get('Location')}")
    else:
        print(f"   ❌ Plugin not accessible")
    
    # Test 2: Fabrics list page
    print("\n2️⃣  Testing fabrics list page...")
    fabrics_response = requests.get(f"{base_url}/plugins/netbox-hedgehog/fabrics/")
    print(f"   Status: {fabrics_response.status_code}")
    if fabrics_response.status_code == 200:
        print("   ✅ Fabrics page accessible")
        # Look for fabric links in the response
        if "href=" in fabrics_response.text and "fabric" in fabrics_response.text.lower():
            print("   📋 Found fabric links in page")
        else:
            print("   📭 No fabric links found - may be empty")
    else:
        print(f"   ❌ Fabrics page not accessible")
    
    # Test 3: Try specific fabric ID 1
    print("\n3️⃣  Testing fabric ID 1...")
    fabric1_response = requests.get(f"{base_url}/plugins/netbox-hedgehog/fabrics/1/")
    print(f"   Status: {fabric1_response.status_code}")
    
    # Test 4: Try sync endpoint with correct URL
    print("\n4️⃣  Testing sync endpoint with correct URL...")
    sync_response = requests.post(f"{base_url}/plugins/netbox-hedgehog/fabrics/1/sync/")
    print(f"   Status: {sync_response.status_code}")
    
    # Test 5: Check if we need authentication by looking at responses
    print("\n5️⃣  Checking authentication requirements...")
    
    results = {
        "plugin_main": plugin_response.status_code,
        "fabrics_list": fabrics_response.status_code,
        "fabric_1": fabric1_response.status_code,
        "sync_endpoint": sync_response.status_code
    }
    
    print("\n" + "=" * 50)
    print("📋 URL Test Results:")
    print(f"Plugin main page: HTTP {results['plugin_main']}")
    print(f"Fabrics list: HTTP {results['fabrics_list']}")
    print(f"Fabric 1 detail: HTTP {results['fabric_1']}")
    print(f"Sync endpoint: HTTP {results['sync_endpoint']}")
    
    # Analysis
    if results['sync_endpoint'] == 403:
        print("\n❌ AUTHENTICATION ISSUE CONFIRMED")
        print("   Sync endpoint returns HTTP 403 - authentication required")
    elif results['sync_endpoint'] == 404:
        print("\n🔍 FABRIC DOESN'T EXIST")
        print("   Sync endpoint returns HTTP 404 - fabric ID 1 may not exist")
    elif results['sync_endpoint'] in [200, 201, 302]:
        print("\n✅ SYNC ENDPOINT ACCESSIBLE")
        print("   Authentication may be working or not required")
    
    return results

if __name__ == "__main__":
    test_netbox_plugin_structure()