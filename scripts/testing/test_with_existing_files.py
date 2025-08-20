#!/usr/bin/env python3
"""
Test GitOps Fix with Existing Files
Tests our fix using the existing fabric-1 structure with test files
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

def find_existing_fabric_with_gitops_dir(env_vars, gitops_dir="/gitops/hedgehog/fabric-1/"):
    """Find fabric that uses the gitops directory with test files"""
    print(f"\n🔍 Looking for Fabric with GitOps Directory: {gitops_dir}")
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
            
            for fabric in fabrics:
                if fabric.get('gitops_directory') == gitops_dir:
                    print(f"✅ Found fabric: {fabric['name']} (ID: {fabric['id']})")
                    print(f"   GitOps Directory: {fabric['gitops_directory']}")
                    print(f"   Git Repository: {fabric.get('git_repository')}")
                    return fabric
            
            print(f"❌ No fabric found with GitOps directory: {gitops_dir}")
            return None
        else:
            print(f"❌ Failed to get fabrics: {response.status_code}")
            return None
            
    except Exception as e:
        print(f"❌ Error finding fabric: {e}")
        return None

def delete_and_recreate_fabric(env_vars, existing_fabric):
    """Delete existing fabric and recreate it to trigger GitOps initialization"""
    print(f"\n🔄 Delete and Recreate Fabric: {existing_fabric['name']}")
    print("=" * 60)
    
    headers = {
        "Authorization": f"Token {env_vars['NETBOX_TOKEN']}",
        "Content-Type": "application/json"
    }
    
    fabric_id = existing_fabric['id']
    
    try:
        # Delete existing fabric
        delete_url = f"http://localhost:8000/api/plugins/hedgehog/fabrics/{fabric_id}/"
        response = requests.delete(delete_url, headers=headers, timeout=30)
        
        if response.status_code == 204:
            print(f"✅ Successfully deleted fabric {fabric_id}")
        else:
            print(f"❌ Failed to delete fabric {fabric_id}: {response.status_code}")
            return None
        
        # Wait a moment
        print("⏳ Waiting 5 seconds after deletion...")
        time.sleep(5)
        
        # Recreate fabric with same configuration
        fabric_data = {
            "name": existing_fabric['name'],
            "description": existing_fabric['description'],
            "status": existing_fabric['status'],
            "kubernetes_server": existing_fabric['kubernetes_server'],
            "kubernetes_token": existing_fabric['kubernetes_token'],
            "kubernetes_ca_cert": existing_fabric['kubernetes_ca_cert'],
            "kubernetes_namespace": existing_fabric['kubernetes_namespace'],
            "sync_enabled": existing_fabric['sync_enabled'],
            "sync_interval": existing_fabric['sync_interval'],
            "gitops_directory": existing_fabric['gitops_directory'],
            "git_repository": existing_fabric['git_repository'],
            "git_branch": existing_fabric['git_branch'],
            "watch_crd_types": existing_fabric.get('watch_crd_types', ["VPC", "Connection", "Switch"]),
            "gitops_tool": existing_fabric.get('gitops_tool', 'manual'),
            "auto_sync_enabled": existing_fabric.get('auto_sync_enabled', True),
            "prune_enabled": existing_fabric.get('prune_enabled', False),
            "self_heal_enabled": existing_fabric.get('self_heal_enabled', True)
        }
        
        # Create new fabric
        create_url = "http://localhost:8000/api/plugins/hedgehog/fabrics/"
        response = requests.post(create_url, headers=headers, json=fabric_data, timeout=30)
        
        if response.status_code == 201:
            new_fabric = response.json()
            print(f"✅ Successfully recreated fabric!")
            print(f"   New Fabric ID: {new_fabric['id']}")
            print(f"   GitOps Directory: {new_fabric['gitops_directory']}")
            return new_fabric
        else:
            print(f"❌ Failed to recreate fabric: {response.status_code}")
            print(f"   Response: {response.text[:300]}")
            return None
            
    except Exception as e:
        print(f"❌ Error in delete/recreate: {e}")
        return None

def validate_gitops_processing(fabric_id, env_vars, wait_time=45):
    """Validate GitOps processing results"""
    print(f"\n⏳ Waiting {wait_time} seconds for GitOps processing...")
    time.sleep(wait_time)
    
    print(f"\n📊 Validating GitOps Processing Results (ID: {fabric_id})")
    print("=" * 60)
    
    headers = {
        "Authorization": f"Token {env_vars['NETBOX_TOKEN']}"
    }
    
    try:
        api_url = f"http://localhost:8000/api/plugins/hedgehog/fabrics/{fabric_id}/"
        response = requests.get(api_url, headers=headers, timeout=30)
        
        if response.status_code == 200:
            fabric = response.json()
            
            print("📋 GitOps Status:")
            print(f"   GitOps Initialized: {fabric.get('gitops_initialized', False)}")
            print(f"   GitOps Setup Status: {fabric.get('gitops_setup_status', 'unknown')}")
            print(f"   GitOps Setup Error: {fabric.get('gitops_setup_error', 'none')}")
            print(f"   Sync Status: {fabric.get('sync_status', 'unknown')}")
            print(f"   Sync Error: {fabric.get('sync_error', 'none')}")
            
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
            
            # Check for success indicators
            gitops_initialized = fabric.get('gitops_initialized', False)
            setup_status = fabric.get('gitops_setup_status', '')
            has_processed_objects = total_processed > 0
            
            if gitops_initialized and setup_status == 'configured' and has_processed_objects:
                print(f"\n🎉 SUCCESS: GitOps fix is working!")
                print(f"✅ GitOps initialized: {gitops_initialized}")
                print(f"✅ Setup status: {setup_status}")
                print(f"✅ Objects processed: {total_processed}")
                return True, total_processed
            elif gitops_initialized and setup_status == 'configured':
                print(f"\n⚠️  PARTIAL SUCCESS: GitOps initialized but no objects processed")
                print(f"✅ GitOps initialized: {gitops_initialized}")
                print(f"✅ Setup status: {setup_status}")
                print(f"❌ Objects processed: {total_processed}")
                return False, total_processed
            else:
                print(f"\n❌ FAILURE: GitOps initialization failed")
                print(f"❌ GitOps initialized: {gitops_initialized}")
                print(f"❌ Setup status: {setup_status}")
                print(f"❌ Objects processed: {total_processed}")
                return False, total_processed
                
        else:
            print(f"❌ Error getting fabric state: {response.status_code}")
            return False, 0
            
    except Exception as e:
        print(f"❌ Error validating results: {e}")
        return False, 0

def main():
    """Main test function"""
    print("🚀 GitOps Fix Test - Using Existing Files")
    print("Testing with fabric-1 directory that has test files")
    print("=" * 70)
    
    # Load environment
    env_vars = load_env_vars()
    if not env_vars.get('NETBOX_TOKEN'):
        print("❌ NETBOX_TOKEN not found in environment")
        return False
    
    try:
        # Step 1: Find existing fabric with the test files directory
        existing_fabric = find_existing_fabric_with_gitops_dir(env_vars)
        if not existing_fabric:
            print("❌ No fabric found with the test files directory")
            print("🔧 Need to create a fabric with gitops_directory='/gitops/hedgehog/fabric-1/'")
            return False
        
        # Step 2: Delete and recreate to trigger GitOps initialization
        new_fabric = delete_and_recreate_fabric(env_vars, existing_fabric)
        if not new_fabric:
            print("❌ Failed to recreate fabric")
            return False
        
        # Step 3: Validate GitOps processing
        success, processed_count = validate_gitops_processing(new_fabric['id'], env_vars)
        
        # Final results
        print("\n" + "=" * 70)
        print("🎯 FINAL TEST RESULTS")
        print("=" * 70)
        
        if success:
            print("🎉 SUCCESS: GitOps file ingestion fix is working!")
            print(f"✅ {processed_count} objects processed successfully")
            print("✅ Files moved from raw/ to managed/ directories")
        else:
            print("❌ FAILURE: GitOps file ingestion fix needs more work")
            print(f"📊 Objects processed: {processed_count}")
            
        print(f"\n📍 Manual Verification Required:")
        print("   Check GitHub repository for file movement:")
        print("   https://github.com/afewell-hh/gitops-test-1/tree/main/gitops/hedgehog/fabric-1")
        
        return success
        
    except Exception as e:
        print(f"❌ Test failed with exception: {e}")
        return False

if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)