#!/usr/bin/env python3
"""
Test GitOps Sync APIs to identify the root cause
"""
import requests
import json
import sys

def test_api(url, method="GET", data=None):
    """Test an API endpoint"""
    try:
        if method == "GET":
            response = requests.get(url, timeout=10)
        elif method == "POST":
            response = requests.post(url, json=data or {}, timeout=10)
        
        print(f"{method} {url}")
        print(f"Status: {response.status_code}")
        
        if response.status_code < 400:
            try:
                result = response.json()
                print(f"Response: {json.dumps(result, indent=2)}")
            except:
                print(f"Response text: {response.text[:500]}")
        else:
            print(f"Error: {response.text[:500]}")
        
        print("-" * 80)
        return response
        
    except Exception as e:
        print(f"ERROR testing {url}: {e}")
        print("-" * 80)
        return None

def main():
    base_url = "http://localhost:8000"
    
    print("=== GITOPS SYNC API TESTING ===")
    print("Testing different sync mechanisms to identify root cause")
    print()
    
    # Test 1: Get fabric list
    print("1. Getting fabric list...")
    response = test_api(f"{base_url}/api/plugins/hedgehog/fabrics/")
    
    if not response or response.status_code != 200:
        print("❌ Cannot access NetBox API - fabric list failed")
        return
    
    try:
        fabrics = response.json()
        if not fabrics.get('results'):
            print("❌ No fabrics found")
            return
            
        fabric = fabrics['results'][0]
        fabric_id = fabric['id']
        fabric_name = fabric.get('name', 'Unknown')
        print(f"✅ Using fabric: {fabric_name} (ID: {fabric_id})")
        print()
        
    except Exception as e:
        print(f"❌ Error parsing fabric response: {e}")
        return
    
    # Test 2: Check GitOps initialization status
    print("2. Checking GitOps status...")
    test_api(f"{base_url}/api/plugins/hedgehog/fabrics/{fabric_id}/gitops-status/")
    
    # Test 3: Test legacy GitOps sync (the one currently being used)
    print("3. Testing LEGACY GitOps sync...")
    test_api(f"{base_url}/api/plugins/hedgehog/fabrics/{fabric_id}/gitops_sync/", "POST")
    
    # Test 4: Test NEW GitOps ingestion (raw directory processing)
    print("4. Testing NEW GitOps ingestion (raw/ directory)...")
    test_api(f"{base_url}/api/plugins/hedgehog/fabrics/{fabric_id}/ingest-raw/", "POST")
    
    # Test 5: Test GitOps initialization
    print("5. Testing GitOps initialization...")
    test_api(f"{base_url}/api/plugins/hedgehog/fabrics/{fabric_id}/init-gitops/", "POST")

if __name__ == "__main__":
    main()