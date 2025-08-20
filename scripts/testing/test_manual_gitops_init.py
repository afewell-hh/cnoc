#!/usr/bin/env python3
"""
Test Manual GitOps Initialization
Calls the ensure_gitops_structure function directly to trigger our fix
"""

import os
import sys
import json
import time
import requests
from datetime import datetime

def load_env_vars():
    """Load environment variables from .env file"""
    env_file = '/home/ubuntu/cc/hedgehog-netbox-plugin/.env'
    env_vars = {}
    
    try:
        with open(env_file, 'r') as f:
            for line in f:
                if '=' in line and not line.strip().startswith('#'):
                    key, value = line.strip().split('=', 1)
                    env_vars[key] = value.strip('"')
        return env_vars
    except Exception as e:
        print(f"❌ Failed to load environment: {e}")
        return {}

def find_fabric_with_test_files(env_vars):
    """Find fabric with test files in GitOps directory"""
    print("🔍 Finding Fabric with Test Files...")
    print("=" * 60)
    
    headers = {
        "Authorization": f"Token {env_vars['NETBOX_TOKEN']}"
    }
    
    try:
        # Get all fabrics
        api_url = "http://localhost:8000/api/plugins/hedgehog/fabrics/"
        response = requests.get(api_url, headers=headers, timeout=30)
        
        if response.status_code == 200:
            fabrics = response.json().get('results', [])
            
            # Look for fabric with the test GitOps directory
            for fabric in fabrics:
                gitops_dir = fabric.get('gitops_directory', '')
                if 'fabric-1' in gitops_dir:
                    print(f"✅ Found test fabric: {fabric['name']} (ID: {fabric['id']})")
                    print(f"   GitOps Directory: {gitops_dir}")
                    print(f"   Current Status: {fabric.get('gitops_setup_status', 'unknown')}")
                    return fabric
            
            print("❌ No fabric found with test files directory")
            return None
        else:
            print(f"❌ Failed to get fabrics: {response.status_code}")
            return None
            
    except Exception as e:
        print(f"❌ Error finding fabric: {e}")
        return None

def trigger_manual_gitops_init(fabric_id, env_vars):
    """Trigger manual GitOps initialization via fabric sync endpoint"""
    print(f"\n🚀 Triggering Manual GitOps Initialization (Fabric ID: {fabric_id})")
    print("=" * 60)
    
    headers = {
        "Authorization": f"Token {env_vars['NETBOX_TOKEN']}",
        "Content-Type": "application/json"
    }
    
    # Try the fabric sync endpoint that calls ensure_gitops_structure
    sync_endpoints = [
        f"http://localhost:8000/plugins/hedgehog/fabrics/{fabric_id}/sync/",
        f"http://localhost:8000/plugins/hedgehog/fabrics/{fabric_id}/github-sync/"
    ]
    
    for endpoint in sync_endpoints:
        try:
            print(f"🔄 Trying sync endpoint: {endpoint}")
            response = requests.post(endpoint, headers=headers, timeout=60)
            
            if response.status_code in [200, 201, 202]:
                print(f"✅ Sync triggered successfully!")
                print(f"   Status Code: {response.status_code}")
                try:
                    result = response.json()
                    print(f"   Response: {json.dumps(result, indent=2)}")
                    return result
                except:
                    print(f"   Response: {response.text[:500]}")
                return {'success': True, 'endpoint': endpoint}
            else:
                print(f"   Failed: {response.status_code} - {response.text[:200]}")
                
        except Exception as e:
            print(f"   Error: {e}")
    
    print("❌ All sync endpoints failed")
    return None

def validate_gitops_results(fabric_id, env_vars, wait_time=30):
    """Validate GitOps initialization results"""
    print(f"\n⏳ Waiting {wait_time} seconds for GitOps processing...")
    time.sleep(wait_time)
    
    print(f"\n📊 Validating GitOps Results (Fabric ID: {fabric_id})")
    print("=" * 60)
    
    headers = {
        "Authorization": f"Token {env_vars['NETBOX_TOKEN']}"
    }
    
    try:
        api_url = f"http://localhost:8000/api/plugins/hedgehog/fabrics/{fabric_id}/"
        response = requests.get(api_url, headers=headers, timeout=30)
        
        if response.status_code == 200:
            fabric = response.json()
            
            print("📋 GitOps Status After Manual Trigger:")
            gitops_initialized = fabric.get('gitops_initialized', False)
            setup_status = fabric.get('gitops_setup_status', 'unknown')
            setup_error = fabric.get('gitops_setup_error', '')
            
            print(f"   GitOps Initialized: {gitops_initialized}")
            print(f"   Setup Status: {setup_status}")
            print(f"   Setup Error: {setup_error}")
            print(f"   Sync Status: {fabric.get('sync_status', 'unknown')}")
            
            print("\n📊 File Processing Evidence:")
            crd_count = fabric.get('cached_crd_count', 0)
            vpc_count = fabric.get('cached_vpc_count', 0)
            connection_count = fabric.get('cached_connection_count', 0)
            server_count = fabric.get('servers_count', 0)
            switch_count = fabric.get('switches_count', 0)
            
            print(f"   Cached CRD Count: {crd_count}")
            print(f"   Cached VPC Count: {vpc_count}")
            print(f"   Cached Connection Count: {connection_count}")
            print(f"   Servers Count: {server_count}")
            print(f"   Switches Count: {switch_count}")
            
            total_processed = crd_count + vpc_count + connection_count + server_count + switch_count
            
            # Check for success
            if gitops_initialized and setup_status in ['configured', 'completed']:
                if total_processed > 0:
                    print(f"\n🎉 COMPLETE SUCCESS!")
                    print(f"✅ GitOps initialized: {gitops_initialized}")
                    print(f"✅ Setup status: {setup_status}")
                    print(f"✅ Objects processed: {total_processed}")
                    return True, total_processed
                else:
                    print(f"\n⚠️  PARTIAL SUCCESS!")
                    print(f"✅ GitOps initialized: {gitops_initialized}")
                    print(f"✅ Setup status: {setup_status}")
                    print(f"❌ No objects processed yet")
                    return False, total_processed
            else:
                print(f"\n❌ INITIALIZATION FAILED!")
                print(f"❌ GitOps initialized: {gitops_initialized}")
                print(f"❌ Setup status: {setup_status}")
                if setup_error:
                    print(f"❌ Setup error: {setup_error}")
                return False, total_processed
                
        else:
            print(f"❌ Error getting fabric state: {response.status_code}")
            return False, 0
            
    except Exception as e:
        print(f"❌ Error validating results: {e}")
        return False, 0

def main():
    """Main test function"""
    print("🚀 Manual GitOps Initialization Test")
    print("Testing manual trigger of ensure_gitops_structure function")
    print("=" * 70)
    
    # Load environment
    env_vars = load_env_vars()
    if not env_vars.get('NETBOX_TOKEN'):
        print("❌ NETBOX_TOKEN not found in environment")
        return False
    
    try:
        # Step 1: Find fabric with test files
        fabric = find_fabric_with_test_files(env_vars)
        if not fabric:
            print("❌ No suitable fabric found for testing")
            return False
        
        fabric_id = fabric['id']
        
        # Step 2: Trigger manual GitOps initialization
        sync_result = trigger_manual_gitops_init(fabric_id, env_vars)
        if not sync_result:
            print("❌ Failed to trigger GitOps initialization")
            return False
        
        # Step 3: Validate results
        success, processed_count = validate_gitops_results(fabric_id, env_vars)
        
        # Final results
        print("\n" + "=" * 70)
        print("🎯 FINAL TEST RESULTS")
        print("=" * 70)
        
        if success:
            print("🎉 SUCCESS: Manual GitOps initialization is working!")
            print(f"✅ {processed_count} objects processed successfully")
            print("✅ Our fix appears to be working correctly")
        else:
            print("❌ FAILURE: GitOps initialization needs more work")
            print(f"📊 Objects processed: {processed_count}")
            print("🔧 May need deeper investigation")
            
        print(f"\n📍 Manual Verification Required:")
        print("   Check GitHub repository for file changes:")
        print("   https://github.com/afewell-hh/gitops-test-1/tree/main/gitops/hedgehog/fabric-1")
        
        return success
        
    except Exception as e:
        print(f"❌ Test failed with exception: {e}")
        return False

if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)