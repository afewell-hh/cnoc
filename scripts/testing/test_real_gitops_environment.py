#!/usr/bin/env python3
"""
Test Real GitOps Environment

This script tests the actual GitOps implementation against the real test environment
to verify that files are properly ingested and processed.
"""

import requests
import json
import sys
import os
from pathlib import Path


def check_netbox_fabrics():
    """Check what fabrics exist in NetBox"""
    print("🔍 Checking NetBox fabrics...")
    
    headers = {
        'Authorization': f'Token {NETBOX_TOKEN}',
        'Content-Type': 'application/json'
    }
    
    try:
        response = requests.get(f"{NETBOX_URL}api/plugins/netbox-hedgehog/fabrics/", headers=headers)
        
        if response.status_code == 200:
            fabrics = response.json()['results']
            print(f"   Found {len(fabrics)} fabrics:")
            for fabric in fabrics:
                print(f"   - {fabric['name']}: {fabric.get('git_repository_url', 'No Git URL')}")
                print(f"     Git Path: {fabric.get('git_path', 'No Git Path')}")
                print(f"     Sync Status: {fabric.get('sync_status', 'Unknown')}")
                print(f"     Last Sync: {fabric.get('last_sync', 'Never')}")
                print()
            return fabrics
        else:
            print(f"   ❌ Failed to get fabrics: {response.status_code}")
            print(f"   Response: {response.text}")
            return []
    except Exception as e:
        print(f"   ❌ Error checking fabrics: {str(e)}")
        return []

def test_fabric_sync(fabric_id):
    """Test fabric sync functionality"""
    print(f"🔄 Testing fabric sync for ID {fabric_id}...")
    
    headers = {
        'Authorization': f'Token {NETBOX_TOKEN}',
        'Content-Type': 'application/json'
    }
    
    try:
        response = requests.post(f"{NETBOX_URL}fabrics/{fabric_id}/sync/", headers=headers)
        
        print(f"   Sync response status: {response.status_code}")
        if response.text:
            try:
                result = response.json()
                print(f"   Sync result: {json.dumps(result, indent=2)}")
                return result
            except:
                print(f"   Sync response text: {response.text}")
        return None
    except Exception as e:
        print(f"   ❌ Error testing sync: {str(e)}")
        return None

def trigger_fabric_initialization():
    """Try to trigger fabric initialization/onboarding"""
    print("🚀 Attempting to trigger fabric initialization...")
    
    headers = {
        'Authorization': f'Token {NETBOX_TOKEN}',
        'Content-Type': 'application/json'
    }
    
    # Try to find a fabric that matches the test repository
    fabrics = check_netbox_fabrics()
    target_fabric = None
    
    for fabric in fabrics:
        if 'gitops-test-1' in fabric.get('git_repository_url', ''):
            target_fabric = fabric
            break
    
    if not target_fabric:
        print("   ❌ No fabric found with gitops-test-1 repository")
        return False
    
    print(f"   Found target fabric: {target_fabric['name']} (ID: {target_fabric['id']})")
    
    # Test connection to force validation
    try:
        response = requests.post(f"{NETBOX_URL}fabrics/{target_fabric['id']}/test-connection/", headers=headers)
        print(f"   Connection test status: {response.status_code}")
        if response.text:
            try:
                result = response.json()
                print(f"   Connection test result: {json.dumps(result, indent=2)}")
            except:
                print(f"   Connection test response: {response.text}")
    except Exception as e:
        print(f"   ❌ Error testing connection: {str(e)}")
    
    # Try sync operation
    sync_result = test_fabric_sync(target_fabric['id'])
    
    return sync_result is not None

def check_github_repository_state():
    """Check current state of GitHub repository"""
    print("🔍 Checking GitHub repository state...")
    
    # Check root directory files
    api_url = "https://api.github.com/repos/afewell-hh/gitops-test-1/contents/gitops/hedgehog/fabric-1"
    headers = {'Authorization': f'token {GITHUB_TOKEN}'}
    
    try:
        response = requests.get(api_url, headers=headers)
        if response.status_code == 200:
            contents = response.json()
            
            print("   📁 Root directory contents:")
            yaml_files = []
            directories = []
            
            for item in contents:
                if item['type'] == 'file' and item['name'].endswith(('.yaml', '.yml')):
                    yaml_files.append(item['name'])
                    print(f"      📄 {item['name']} (UNPROCESSED - should be ingested!)")
                elif item['type'] == 'dir':
                    directories.append(item['name'])
                    print(f"      📁 {item['name']}/")
            
            # Check managed directory
            if 'managed' in directories:
                managed_url = f"{api_url}/managed"
                managed_response = requests.get(managed_url, headers=headers)
                if managed_response.status_code == 200:
                    managed_contents = managed_response.json()
                    print("   📁 Managed directory contents:")
                    for item in managed_contents:
                        print(f"      📁 {item['name']}/")
                        
                        # Check subdirectories
                        if item['type'] == 'dir':
                            subdir_url = f"{managed_url}/{item['name']}"
                            subdir_response = requests.get(subdir_url, headers=headers)
                            if subdir_response.status_code == 200:
                                subdir_contents = subdir_response.json()
                                for subitem in subdir_contents:
                                    print(f"         📄 {subitem['name']}")
            
            # Check raw directory
            if 'raw' in directories:
                raw_url = f"{api_url}/raw"
                raw_response = requests.get(raw_url, headers=headers)
                if raw_response.status_code == 200:
                    raw_contents = raw_response.json()
                    print("   📁 Raw directory contents:")
                    for item in raw_contents:
                        print(f"      📄 {item['name']}")
                        
            # Check unmanaged directory
            if 'unmanaged' in directories:
                unmanaged_url = f"{api_url}/unmanaged"
                unmanaged_response = requests.get(unmanaged_url, headers=headers)
                if unmanaged_response.status_code == 200:
                    unmanaged_contents = unmanaged_response.json()
                    print("   📁 Unmanaged directory contents:")
                    for item in unmanaged_contents:
                        print(f"      📄 {item['name']}")
            
            print(f"\n   📊 Analysis:")
            print(f"      ❌ Unprocessed YAML files in root: {len(yaml_files)}")
            print(f"      📁 Directory structure exists: {len(directories)} dirs")
            
            if yaml_files:
                print(f"      🚨 PROBLEM: Files {yaml_files} should have been ingested!")
                return False
            else:
                print(f"      ✅ All files properly processed")
                return True
                
        else:
            print(f"   ❌ Failed to check repository: {response.status_code}")
            return False
            
    except Exception as e:
        print(f"   ❌ Error checking repository: {str(e)}")
        return False

def main():
    """Main test execution"""
    print("🧪 Real GitOps Environment Test")
    print("=" * 50)
    
    # Step 1: Check current state
    print("\n📍 STEP 1: Check Current State")
    repo_clean = check_github_repository_state()
    
    # Step 2: Check NetBox fabrics
    print("\n📍 STEP 2: Check NetBox Fabrics")
    fabrics = check_netbox_fabrics()
    
    # Step 3: Try to trigger processing
    print("\n📍 STEP 3: Trigger Processing")
    processing_triggered = trigger_fabric_initialization()
    
    # Step 4: Check state after processing
    print("\n📍 STEP 4: Check State After Processing")
    repo_clean_after = check_github_repository_state()
    
    # Summary
    print("\n" + "=" * 50)
    print("📊 TEST RESULTS SUMMARY")
    print(f"   Repository initially clean: {repo_clean}")
    print(f"   Processing triggered: {processing_triggered}")
    print(f"   Repository clean after processing: {repo_clean_after}")
    
    if not repo_clean and repo_clean_after:
        print("   ✅ SUCCESS: Files were processed!")
        return True
    elif not repo_clean and not repo_clean_after:
        print("   ❌ FAILURE: Files still unprocessed - GitOps fix not working!")
        return False
    else:
        print("   ⚠️  UNKNOWN: Repository state unclear")
        return False

if __name__ == '__main__':
    success = main()
    sys.exit(0 if success else 1)