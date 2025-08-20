#!/usr/bin/env python3
"""
Manual GitOps Sync Testing
Test the actual sync mechanisms to identify root cause
"""
import requests
import json
import sys
from datetime import datetime

# Found from test_real_gitops_environment.py
NETBOX_TOKEN = "ced6a3e0a978db0ad4de39cd66af4868372d7dd0"
NETBOX_URL = "http://localhost:8000"

def test_api(url, method="GET", data=None, description=""):
    """Test an API endpoint with authentication"""
    headers = {
        'Authorization': f'Token {NETBOX_TOKEN}',
        'Content-Type': 'application/json'
    }
    
    print(f"\n{'='*60}")
    print(f"TEST: {description}")
    print(f"{method} {url}")
    print('='*60)
    
    try:
        if method == "GET":
            response = requests.get(url, headers=headers, timeout=30)
        elif method == "POST":
            response = requests.post(url, headers=headers, json=data or {}, timeout=30)
        
        print(f"Status Code: {response.status_code}")
        
        if response.status_code < 400:
            try:
                result = response.json()
                print(f"✅ SUCCESS")
                print(f"Response: {json.dumps(result, indent=2)}")
                return result
            except:
                print(f"✅ SUCCESS (non-JSON response)")
                print(f"Response text: {response.text[:1000]}")
                return {"status": "success", "text": response.text}
        else:
            print(f"❌ ERROR: {response.status_code}")
            print(f"Error response: {response.text[:1000]}")
            return {"status": "error", "code": response.status_code, "text": response.text}
        
    except Exception as e:
        print(f"❌ EXCEPTION: {e}")
        return {"status": "exception", "error": str(e)}

def main():
    print("🚨 GITOPS SYNC ROOT CAUSE INVESTIGATION")
    print(f"Timestamp: {datetime.now()}")
    print()
    
    # Step 1: Get fabric information
    print("STEP 1: Getting fabric list...")
    fabrics_result = test_api(f"{NETBOX_URL}/api/plugins/hedgehog/fabrics/", 
                             description="Get fabric list")
    
    if fabrics_result.get('status') == 'error':
        print("❌ Cannot proceed - fabric list failed")
        return
    
    if not fabrics_result.get('results'):
        print("❌ No fabrics found")
        return
        
    fabric = fabrics_result['results'][0]
    fabric_id = fabric['id']
    fabric_name = fabric.get('name', 'Unknown')
    
    print(f"\n🎯 USING FABRIC: {fabric_name} (ID: {fabric_id})")
    print(f"   Git Repository: {fabric.get('git_repository')}")
    print(f"   GitOps Directory: {fabric.get('gitops_directory', 'Not set')}")
    print(f"   GitOps Initialized: {fabric.get('gitops_initialized', 'Not set')}")
    
    # Step 2: Check GitOps status
    print("\nSTEP 2: Checking GitOps initialization status...")
    gitops_status = test_api(f"{NETBOX_URL}/api/plugins/hedgehog/fabrics/{fabric_id}/gitops-status/",
                            description="Check GitOps status")
    
    # Step 3: Test the CURRENT sync mechanism (legacy)
    print("\nSTEP 3: Testing LEGACY GitOps sync (currently used)...")
    legacy_sync = test_api(f"{NETBOX_URL}/api/plugins/hedgehog/fabrics/{fabric_id}/gitops_sync/", 
                          method="POST",
                          description="Legacy GitOps sync (fabric.trigger_gitops_sync)")
    
    # Step 4: Initialize GitOps if not already done
    print("\nSTEP 4: Testing GitOps initialization...")
    init_result = test_api(f"{NETBOX_URL}/api/plugins/hedgehog/fabrics/{fabric_id}/init-gitops/", 
                          method="POST",
                          description="Initialize GitOps structure")
    
    # Step 5: Test the NEW ingestion mechanism
    print("\nSTEP 5: Testing NEW GitOps ingestion (raw/ directory processing)...")
    ingestion_result = test_api(f"{NETBOX_URL}/api/plugins/hedgehog/fabrics/{fabric_id}/ingest-raw/", 
                               method="POST",
                               description="Process raw/ directory files")
    
    # Step 6: Check database state after operations
    print("\nSTEP 6: Checking final database state...")
    final_fabric = test_api(f"{NETBOX_URL}/api/plugins/hedgehog/fabrics/{fabric_id}/",
                           description="Get updated fabric details")
    
    # Summary
    print("\n" + "="*80)
    print("🔍 ROOT CAUSE ANALYSIS SUMMARY")
    print("="*80)
    
    if legacy_sync.get('success'):
        print("✅ Legacy sync reported success")
    else:
        print("❌ Legacy sync failed or reported failure")
        print(f"   Error: {legacy_sync.get('error', 'Unknown error')}")
    
    if ingestion_result.get('success'):
        print("✅ New ingestion sync succeeded")
    else:
        print("❌ New ingestion sync failed")
        if ingestion_result.get('status') == 'error':
            print(f"   Error: {ingestion_result.get('text', 'Unknown error')}")
    
    print("\n🎯 NEXT STEPS:")
    print("   1. Check which sync mechanism actually processed the 3 YAML files")
    print("   2. Verify CRD record counts in database")
    print("   3. Check if files moved from raw/ to managed/ directories")

if __name__ == "__main__":
    main()