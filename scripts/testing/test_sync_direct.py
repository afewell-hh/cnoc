#!/usr/bin/env python3
"""
Direct sync endpoint test to check authentication behavior
"""

import requests
import json
from datetime import datetime

def test_sync_endpoint_direct():
    """Test sync endpoint directly to see authentication behavior"""
    
    print("🔍 Testing sync endpoint authentication behavior...")
    
    base_url = "http://localhost:8000"
    sync_url = f"{base_url}/plugins/netbox-hedgehog/fabrics/1/sync/"
    
    # Test 1: No authentication at all
    print("\n1️⃣  Testing with NO authentication...")
    response1 = requests.post(sync_url)
    print(f"   Status: {response1.status_code}")
    print(f"   Response: {response1.text[:200]}")
    
    # Test 2: Try with basic headers
    print("\n2️⃣  Testing with basic headers...")
    headers = {
        'Content-Type': 'application/json',
        'User-Agent': 'Mozilla/5.0 (Linux; Ubuntu)'
    }
    response2 = requests.post(sync_url, headers=headers)
    print(f"   Status: {response2.status_code}")
    print(f"   Response: {response2.text[:200]}")
    
    # Test 3: Try to get the fabric page first
    print("\n3️⃣  Testing fabric page access...")
    fabric_url = f"{base_url}/plugins/netbox-hedgehog/fabrics/1/"
    response3 = requests.get(fabric_url)
    print(f"   Status: {response3.status_code}")
    print(f"   Response length: {len(response3.text)}")
    if response3.status_code == 302:
        print(f"   Redirect to: {response3.headers.get('Location', 'Unknown')}")
    
    # Test 4: Check if we can access the main page
    print("\n4️⃣  Testing main NetBox page...")
    response4 = requests.get(base_url)
    print(f"   Status: {response4.status_code}")
    if response4.status_code == 302:
        print(f"   Redirect to: {response4.headers.get('Location', 'Unknown')}")
    
    # Return summary
    results = {
        "no_auth_sync": {"status": response1.status_code, "response": response1.text[:100]},
        "headers_sync": {"status": response2.status_code, "response": response2.text[:100]},
        "fabric_page": {"status": response3.status_code, "redirect": response3.headers.get('Location')},
        "main_page": {"status": response4.status_code, "redirect": response4.headers.get('Location')},
        "timestamp": datetime.now().isoformat()
    }
    
    return results

if __name__ == "__main__":
    print("🚀 Direct Sync Endpoint Authentication Test")
    print("=" * 50)
    
    results = test_sync_endpoint_direct()
    
    print("\n" + "=" * 50)
    print("📋 SUMMARY:")
    print(f"Sync (no auth): HTTP {results['no_auth_sync']['status']}")
    print(f"Sync (headers): HTTP {results['headers_sync']['status']}")
    print(f"Fabric page: HTTP {results['fabric_page']['status']}")
    print(f"Main page: HTTP {results['main_page']['status']}")
    
    # Analysis
    if results['no_auth_sync']['status'] == 403:
        print("\n❌ AUTHENTICATION STILL BROKEN")
        print("   Sync endpoint still returns HTTP 403")
    elif results['no_auth_sync']['status'] in [200, 201, 302]:
        print("\n✅ AUTHENTICATION MAY BE FIXED")
        print("   Sync endpoint no longer returns HTTP 403")
    else:
        print(f"\n⚠️  UNEXPECTED BEHAVIOR")
        print(f"   Sync endpoint returns HTTP {results['no_auth_sync']['status']}")
        
    # Save results
    with open('/tmp/direct_sync_test_results.json', 'w') as f:
        json.dump(results, f, indent=2)
    print(f"\n💾 Results saved to: /tmp/direct_sync_test_results.json")