#!/usr/bin/env python3
"""
Final Implementation Test - End-to-End Validation
Tests the complete GitOps fix implementation with live environment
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

def delete_existing_fabric(env_vars, fabric_id=26):
    """Delete the existing test fabric to start fresh"""
    print(f"\n🗑️  Deleting Existing Fabric (ID: {fabric_id})")
    print("=" * 60)
    
    headers = {
        "Authorization": f"Token {env_vars['NETBOX_TOKEN']}"
    }
    
    try:
        # First check if fabric exists
        check_url = f"http://localhost:8000/api/plugins/hedgehog/fabrics/{fabric_id}/"
        response = requests.get(check_url, headers=headers, timeout=30)
        
        if response.status_code == 404:
            print(f"✅ Fabric {fabric_id} does not exist (already deleted or different ID)")
            return True
        elif response.status_code != 200:
            print(f"⚠️  Cannot check fabric {fabric_id}: {response.status_code}")
            return True  # Continue anyway
        
        # Delete the fabric
        delete_url = f"http://localhost:8000/api/plugins/hedgehog/fabrics/{fabric_id}/"
        response = requests.delete(delete_url, headers=headers, timeout=30)
        
        if response.status_code == 204:
            print(f"✅ Successfully deleted fabric {fabric_id}")
            return True
        else:
            print(f"❌ Failed to delete fabric {fabric_id}: {response.status_code}")
            return False
            
    except Exception as e:
        print(f"❌ Error deleting fabric: {e}")
        return False

def create_test_fabric(env_vars):
    """Create a new test fabric"""
    print("\n🏗️  Creating New Test Fabric")
    print("=" * 60)
    
    headers = {
        "Authorization": f"Token {env_vars['NETBOX_TOKEN']}",
        "Content-Type": "application/json"
    }
    
    fabric_data = {
        "name": "GitOps Fix Test Fabric",
        "description": "Test fabric for validating GitOps file ingestion fix",
        "status": "planned",
        "kubernetes_server": "https://172.18.0.8:6443",
        "kubernetes_token": env_vars.get('TEST_FABRIC_K8S_TOKEN', ''),
        "kubernetes_ca_cert": env_vars.get('TEST_FABRIC_K8S_API_SERVER_CA', ''),
        "kubernetes_namespace": "default",
        "sync_enabled": True,
        "sync_interval": 300,
        "gitops_directory": f"/gitops/hedgehog/test-fabric-{int(time.time())}/",
        "git_repository": 6,
        "git_branch": "main",
        "watch_crd_types": ["VPC", "Connection", "Switch"],
        "gitops_tool": "manual",
        "auto_sync_enabled": True,
        "prune_enabled": False,
        "self_heal_enabled": True
    }
    
    try:
        api_url = "http://localhost:8000/api/plugins/hedgehog/fabrics/"
        response = requests.post(api_url, headers=headers, json=fabric_data, timeout=30)
        
        if response.status_code == 201:
            fabric = response.json()
            print(f"✅ Fabric created successfully!")
            print(f"   Fabric ID: {fabric['id']}")
            print(f"   Name: {fabric['name']}")
            return fabric
        else:
            print(f"❌ Failed to create fabric: {response.status_code}")
            print(f"   Response: {response.text[:300]}")
            return None
            
    except Exception as e:
        print(f"❌ Error creating fabric: {e}")
        return None

def check_github_state_before(description="BEFORE Test"):
    """Check current GitHub repository state"""
    print(f"\n🔍 Checking GitHub Repository State: {description}")
    print("=" * 60)
    
    # Instructions for manual verification
    print("📁 GitHub Repository URLs to check:")
    print("   Raw directory: https://github.com/afewell-hh/gitops-test-1/tree/main/gitops/hedgehog/fabric-1/raw")
    print("   Managed directory: https://github.com/afewell-hh/gitops-test-1/tree/main/gitops/hedgehog/fabric-1/managed")
    print("")
    print("🔍 Expected BEFORE test:")
    print("   Raw directory: 3 YAML files (prepop.yaml, test-vpc.yaml, test-vpc-2.yaml)")
    print("   Managed subdirectories: All empty (only .gitkeep files)")
    
    return True

def wait_and_validate_fabric_state(fabric_id, env_vars, wait_time=30):
    """Wait for fabric processing and validate final state"""
    print(f"\n⏳ Waiting {wait_time} seconds for GitOps processing...")
    time.sleep(wait_time)
    
    print(f"\n📊 Validating Final Fabric State (ID: {fabric_id})")
    print("=" * 60)
    
    headers = {
        "Authorization": f"Token {env_vars['NETBOX_TOKEN']}"
    }
    
    try:
        api_url = f"http://localhost:8000/api/plugins/hedgehog/fabrics/{fabric_id}/"
        response = requests.get(api_url, headers=headers, timeout=30)
        
        if response.status_code == 200:
            fabric = response.json()
            
            print("📋 Fabric State:")
            print(f"   Sync Status: {fabric.get('sync_status', 'unknown')}")
            print(f"   GitOps Initialized: {fabric.get('gitops_initialized', False)}")
            print(f"   Connection Status: {fabric.get('connection_status', 'unknown')}")
            print(f"   Last Sync: {fabric.get('last_sync', 'never')}")
            
            print("\n📊 Critical Evidence - Cached Counts:")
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
            
            # Calculate total processed objects
            total_cached = crd_count + vpc_count + connection_count + server_count + switch_count
            
            if total_cached > 0:
                print(f"\n🎉 SUCCESS: {total_cached} objects processed!")
                print("✅ File ingestion appears to be working!")
                return True, total_cached
            else:
                print(f"\n❌ FAILURE: All cached counts are zero")
                print("❌ No file ingestion occurred")
                return False, 0
                
        else:
            print(f"❌ Error getting fabric state: {response.status_code}")
            return False, 0
            
    except Exception as e:
        print(f"❌ Error validating fabric state: {e}")
        return False, 0

def check_github_state_after():
    """Check GitHub repository state after processing"""
    print(f"\n🔍 Checking GitHub Repository State: AFTER Test")
    print("=" * 60)
    
    print("📁 GitHub Repository URLs to verify:")
    print("   Raw directory: https://github.com/afewell-hh/gitops-test-1/tree/main/gitops/hedgehog/fabric-1/raw")
    print("   Managed directory: https://github.com/afewell-hh/gitops-test-1/tree/main/gitops/hedgehog/fabric-1/managed")
    print("")
    print("🎯 Expected AFTER successful fix:")
    print("   Raw directory: Files moved/archived (should be different from before)")
    print("   Managed subdirectories: Individual YAML files in vpcs/, connections/, servers/, switches/ etc.")
    print("")
    print("📋 Manual Verification Required:")
    print("   1. Open both URLs in your browser")
    print("   2. Compare with BEFORE state")
    print("   3. Confirm files have been processed and moved to managed/ subdirectories")
    
    return True

def main():
    """Main test function"""
    print("🚀 GitOps Fix Implementation - End-to-End Validation")
    print("Testing GitHub Issue #1 with actual implementation")
    print("=" * 80)
    
    # Load environment
    env_vars = load_env_vars()
    if not env_vars.get('NETBOX_TOKEN'):
        print("❌ NETBOX_TOKEN not found in environment")
        return False
    
    try:
        # Step 1: Check initial GitHub state
        check_github_state_before()
        
        # Step 2: Delete existing fabric (clean slate)
        if not delete_existing_fabric(env_vars):
            print("⚠️  Could not delete existing fabric, continuing anyway...")
        
        # Small delay after deletion
        print("\n⏳ Waiting 5 seconds after deletion...")
        time.sleep(5)
        
        # Step 3: Create new test fabric (triggers our fix)
        fabric = create_test_fabric(env_vars)
        if not fabric:
            print("❌ Failed to create test fabric")
            return False
        
        fabric_id = fabric['id']
        
        # Step 4: Wait for processing and validate results
        success, processed_count = wait_and_validate_fabric_state(fabric_id, env_vars)
        
        # Step 5: Check final GitHub state
        check_github_state_after()
        
        # Final assessment
        print("\n" + "=" * 80)
        print("🎯 FINAL TEST RESULTS")
        print("=" * 80)
        
        if success:
            print("🎉 SUCCESS: GitOps file ingestion fix appears to be working!")
            print(f"✅ {processed_count} objects processed successfully")
            print("📋 NEXT: Manually verify GitHub repository shows processed files")
            print("   - Check that files moved from raw/ to managed/ subdirectories")
        else:
            print("❌ FAILURE: GitOps file ingestion fix is not working")
            print("📊 Evidence: All cached counts remain zero")
            print("🔧 Need to investigate further")
        
        print(f"\n📍 Live Repository Validation Required:")
        print("   https://github.com/afewell-hh/gitops-test-1/tree/main/gitops/hedgehog/fabric-1")
        print(f"\n📋 Test Fabric Info:")
        print(f"   Fabric ID: {fabric_id}")
        print(f"   Name: {fabric['name']}")
        
        return success
        
    except Exception as e:
        print(f"❌ Test failed with exception: {e}")
        return False

if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)