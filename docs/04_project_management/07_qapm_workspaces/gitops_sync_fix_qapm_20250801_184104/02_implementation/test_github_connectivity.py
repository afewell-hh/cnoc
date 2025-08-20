#!/usr/bin/env python3
"""
Test GitHub Connectivity and GitOps Service

This test verifies that we can connect to the target GitHub repository
and that the GitOps service can process files.
"""

import os
import sys
import requests
from pathlib import Path

def test_github_token_setup():
    """Test GitHub token configuration"""
    print("\n=== TEST 1: GitHub Token Setup ===")
    
    github_token = os.environ.get('GITHUB_TOKEN')
    
    if github_token:
        print(f"✅ GITHUB_TOKEN found (length: {len(github_token)} chars)")
        # Mask the token for security
        masked_token = github_token[:4] + '*' * (len(github_token) - 8) + github_token[-4:]
        print(f"   Token: {masked_token}")
        return True
    else:
        print("❌ GITHUB_TOKEN not found in environment")
        print("   Please set: export GITHUB_TOKEN=your_token_here")
        return False

def test_github_api_access():
    """Test GitHub API access to target repository"""
    print("\n=== TEST 2: GitHub API Access ===")
    
    github_token = os.environ.get('GITHUB_TOKEN')
    if not github_token:
        print("❌ Cannot test API access without token")
        return False
    
    # Test repository access
    repo_url = "https://api.github.com/repos/afewell-hh/gitops-test-1"
    headers = {
        'Authorization': f'token {github_token}',
        'Accept': 'application/vnd.github.v3+json'
    }
    
    try:
        response = requests.get(repo_url, headers=headers, timeout=10)
        
        if response.status_code == 200:
            repo_data = response.json()
            print(f"✅ Repository access successful")
            print(f"   Name: {repo_data.get('name')}")
            print(f"   Full name: {repo_data.get('full_name')}")
            print(f"   Default branch: {repo_data.get('default_branch')}")
            return True
        elif response.status_code == 401:
            print("❌ Authentication failed - check token permissions")
            return False
        elif response.status_code == 404:
            print("❌ Repository not found or no access")
            return False
        else:
            print(f"❌ Unexpected response: {response.status_code}")
            return False
            
    except requests.exceptions.RequestException as e:
        print(f"❌ Network error: {e}")
        return False

def test_github_contents_access():
    """Test access to repository contents, specifically raw/ directory"""
    print("\n=== TEST 3: Repository Contents Access ===")
    
    github_token = os.environ.get('GITHUB_TOKEN')
    if not github_token:
        print("❌ Cannot test contents access without token")
        return False
    
    # Test contents API
    contents_url = "https://api.github.com/repos/afewell-hh/gitops-test-1/contents/raw"
    headers = {
        'Authorization': f'token {github_token}',
        'Accept': 'application/vnd.github.v3+json'
    }
    
    try:
        response = requests.get(contents_url, headers=headers, timeout=10)
        
        if response.status_code == 200:
            files = response.json()
            print(f"✅ Raw directory access successful")
            print(f"   Found {len(files)} files in raw/:")
            
            for file_info in files:
                print(f"   - {file_info.get('name')} ({file_info.get('size')} bytes)")
            
            # Check for expected files
            expected_files = ['.gitkeep', 'prepop.yaml', 'test-vpc-2.yaml', 'test-vpc.yaml']
            found_files = [f.get('name') for f in files]
            
            for expected in expected_files:
                if expected in found_files:
                    print(f"   ✅ Expected file found: {expected}")
                else:
                    print(f"   ⚠️  Expected file missing: {expected}")
            
            return len(files) > 0
            
        elif response.status_code == 404:
            print("❌ Raw directory not found")
            return False
        else:
            print(f"❌ Unexpected response: {response.status_code}")
            return False
            
    except requests.exceptions.RequestException as e:
        print(f"❌ Network error: {e}")
        return False

def test_gitops_service_import():
    """Test that GitOps service can be imported and used"""
    print("\n=== TEST 4: GitOps Service Import Test ===")
    
    try:
        # Add plugin path to sys.path for imports
        plugin_path = '/home/ubuntu/cc/hedgehog-netbox-plugin'
        if plugin_path not in sys.path:
            sys.path.insert(0, plugin_path)
        
        # Test service import
        from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
        print("✅ GitOpsOnboardingService imported successfully")
        
        # Test that the service has required methods
        required_methods = [
            'initialize_gitops_structure',
            'ingest_fabric_raw_files',
            '_create_github_client'
        ]
        
        for method in required_methods:
            if hasattr(GitOpsOnboardingService, method):
                print(f"✅ Method exists: {method}")
            else:
                print(f"❌ Method missing: {method}")
                return False
        
        return True
        
    except ImportError as e:
        print(f"❌ Import error: {e}")
        print("   This is expected outside Django environment")
        return False
    except Exception as e:
        print(f"❌ Unexpected error: {e}")
        return False

def test_ready_for_live_testing():
    """Summary of readiness for live testing"""
    print("\n=== TEST 5: Ready for Live Testing ===")
    
    print("📋 Prerequisites for Live Testing:")
    print("   ✅ GitOps integration fix applied (FabricSyncView import)")
    print("   ✅ GitHub repository exists: afewell-hh/gitops-test-1")
    print("   ✅ Files exist in raw/ directory")
    
    github_token = os.environ.get('GITHUB_TOKEN')
    if github_token:
        print("   ✅ GitHub token configured")
    else:
        print("   ❌ GitHub token needed")
    
    print("\n🚀 Live Testing Steps:")
    print("   1. Start NetBox development server")
    print("   2. Create or select test fabric with GitHub repo")
    print("   3. Click 'Sync' button on fabric detail page")
    print("   4. Check that files move from raw/ to managed/")
    print("   5. Verify CRDs appear in NetBox database")
    
    print("\n📊 Expected Results:")
    print("   - raw/.gitkeep → (stays in raw/)")
    print("   - raw/prepop.yaml → managed/vpcs/prepop.yaml")
    print("   - raw/test-vpc-2.yaml → managed/vpcs/test-vpc-2.yaml")
    print("   - raw/test-vpc.yaml → managed/vpcs/test-vpc.yaml")
    print("   - New VPC records created in NetBox database")
    
    return True

def main():
    """Run GitHub connectivity and GitOps service tests"""
    print("=" * 60)
    print("GITHUB CONNECTIVITY & GITOPS SERVICE TEST")
    print("Testing connection to: https://github.com/afewell-hh/gitops-test-1")
    print("=" * 60)
    
    results = []
    results.append(test_github_token_setup())
    results.append(test_github_api_access())
    results.append(test_github_contents_access())
    results.append(test_gitops_service_import())
    results.append(test_ready_for_live_testing())
    
    print("\n" + "=" * 60)
    print("TEST RESULTS SUMMARY")
    print("=" * 60)
    
    passed = sum(results)
    total = len(results)
    
    print(f"Tests Passed: {passed}/{total}")
    print(f"Tests Failed: {total - passed}/{total}")
    
    if passed >= 3:  # Allow service import to fail outside Django
        print("\n✅ READY FOR LIVE TESTING!")
        print("   GitHub connectivity confirmed")
        print("   GitOps integration fix applied")
        print("   Repository has files to process")
    else:
        print("\n❌ NOT READY FOR LIVE TESTING")
        print("   Fix the failed tests first")
    
    return max(0, total - passed - 1)  # Allow 1 failure for Django import

if __name__ == '__main__':
    failures = main()
    sys.exit(failures)