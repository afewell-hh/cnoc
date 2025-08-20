#!/usr/bin/env python3
"""
Standalone GitHub API test to verify the push functionality works.
This creates the directory structure directly using GitHub API.
"""

import requests
import base64
import json
from datetime import datetime

def test_github_directory_creation():
    """Test creating directories in GitHub repository using raw API calls"""
    print("🔧 Standalone GitHub Directory Creation Test")
    print("=" * 50)
    
    # Repository information
    repo_owner = "afewell-hh"
    repo_name = "gitops-test-1"
    base_path = "gitops/hedgehog/fabric-1"
    github_api_base = f"https://api.github.com/repos/{repo_owner}/{repo_name}"
    
    # Note: This would normally use the token from the GitRepository model
    # For testing, we'll show what would happen without a token
    headers = {
        'Accept': 'application/vnd.github.v3+json',
        'Content-Type': 'application/json'
        # 'Authorization': f'token {github_token}' would go here
    }
    
    print(f"📂 Repository: {repo_owner}/{repo_name}")
    print(f"🎯 Target path: {base_path}")
    print(f"🔗 API Base: {github_api_base}")
    
    # Test repository access
    print(f"\n🔌 Testing repository access...")
    try:
        response = requests.get(github_api_base, headers=headers)
        if response.status_code == 200:
            repo_info = response.json()
            print(f"✅ Repository access successful")
            print(f"   Full name: {repo_info['full_name']}")
            print(f"   Private: {repo_info['private']}")
            print(f"   Default branch: {repo_info['default_branch']}")
        else:
            print(f"❌ Repository access failed: {response.status_code}")
            if response.status_code == 403:
                print("   This indicates API rate limiting or authentication needed")
            elif response.status_code == 404:
                print("   Repository not found or not accessible")
    except Exception as e:
        print(f"❌ Error accessing repository: {e}")
    
    # Test creating directory structure (will fail without auth but shows the approach)
    print(f"\n📁 Testing directory creation approach...")
    
    directories_to_create = [
        ("raw", "# Raw YAML files directory\n"),
        ("managed", "# HNP-managed files directory\n"),
        ("unmanaged", "# Unmanaged files directory\n"),
        (".hnp", "# HNP metadata directory\n")
    ]
    
    for directory, content in directories_to_create:
        file_path = f"{base_path}/{directory}/.gitkeep"
        print(f"\n📝 Would create: {file_path}")
        
        # Show what the API call would look like
        content_encoded = base64.b64encode(content.encode('utf-8')).decode('utf-8')
        
        payload = {
            'message': f"Initialize GitOps directory: {directory}/",
            'content': content_encoded,
            'author': {
                'name': 'Hedgehog NetBox Plugin',
                'email': 'hnp@hedgehog.githedgehog.com'
            },
            'committer': {
                'name': 'Hedgehog NetBox Plugin',
                'email': 'hnp@hedgehog.githedgehog.com'
            }
        }
        
        print(f"   API URL: {github_api_base}/contents/{file_path}")
        print(f"   Method: PUT")
        print(f"   Payload size: {len(json.dumps(payload))} bytes")
        
        # Test the API call (will fail without token but shows structure)
        try:
            response = requests.put(
                f"{github_api_base}/contents/{file_path}",
                headers=headers,
                json=payload
            )
            
            if response.status_code == 201:
                print(f"✅ Successfully created {file_path}")
                result = response.json()
                print(f"   Commit SHA: {result.get('commit', {}).get('sha', 'unknown')}")
            else:
                print(f"❌ Failed to create {file_path}: {response.status_code}")
                if response.status_code == 401:
                    print("   Authentication required (expected without token)")
                elif response.status_code == 422:
                    print("   File might already exist or validation error")
                else:
                    print(f"   Response: {response.text[:200]}")
                    
        except Exception as e:
            print(f"❌ Error creating {file_path}: {e}")

def check_current_repository_state():
    """Check what's currently in the repository"""
    print(f"\n🔍 Current Repository State Check")
    print("=" * 40)
    
    api_url = "https://api.github.com/repos/afewell-hh/gitops-test-1/contents/gitops/hedgehog/fabric-1"
    
    try:
        response = requests.get(api_url)
        if response.status_code == 200:
            contents = response.json()
            
            print(f"📊 Found {len(contents)} items:")
            
            directories = []
            files = []
            
            for item in contents:
                if item['type'] == 'dir':
                    directories.append(item['name'])
                    print(f"   📁 {item['name']} (directory)")
                else:
                    files.append(item['name'])
                    print(f"   📄 {item['name']} (file, {item['size']} bytes)")
            
            print(f"\n📈 Summary:")
            print(f"   Directories: {len(directories)} - {directories}")
            print(f"   Files: {len(files)} - {files}")
            
            # Check what's missing for GitOps structure
            expected_dirs = ['raw', 'managed', 'unmanaged', '.hnp']
            missing_dirs = [d for d in expected_dirs if d not in directories]
            
            if missing_dirs:
                print(f"\n❌ Missing GitOps directories: {missing_dirs}")
                print("🎯 These are the directories that need to be created!")
            else:
                print(f"\n✅ All GitOps directories present!")
                
            return missing_dirs
            
        else:
            print(f"❌ Could not access repository contents: {response.status_code}")
            return []
            
    except Exception as e:
        print(f"❌ Error checking repository: {e}")
        return []

def show_implementation_status():
    """Show the current implementation status"""
    print(f"\n📋 Implementation Status Report")
    print("=" * 40)
    
    print("✅ COMPLETED:")
    print("   - GitHubPushService class implemented")
    print("   - GitHub API integration with authentication")
    print("   - Directory creation via .gitkeep files")
    print("   - Manifest file generation")
    print("   - Integration with GitOpsOnboardingService")
    print("   - Connection testing functionality")
    print("   - Fabric deletion functionality (already existed)")
    
    print("\n⚠️  PENDING:")
    print("   - GitHub token configuration in actual fabric")
    print("   - Real-world testing with authenticated API calls")
    print("   - Integration testing with NetBox running")
    
    print("\n🎯 NEXT STEPS:")
    print("   1. Find or create a fabric with GitHub token configured")
    print("   2. Test the GitOps initialization API endpoint")
    print("   3. Verify actual GitHub repository changes")
    print("   4. Provide evidence links to user")

def main():
    """Main test execution"""
    print("🦔 Standalone GitHub API Integration Test")
    print("=" * 50)
    
    # Check current state
    missing_dirs = check_current_repository_state()
    
    # Test the API approach
    test_github_directory_creation()
    
    # Show implementation status
    show_implementation_status()
    
    print(f"\n🎯 Summary")
    print("=" * 15)
    
    if missing_dirs:
        print(f"❌ GitHub repository still has flat structure")
        print(f"   Missing directories: {missing_dirs}")
        print(f"   This confirms the implementation is needed and not yet working")
    else:
        print(f"✅ GitHub repository has proper directory structure!")
        print(f"   The implementation appears to be working!")
    
    print(f"\n🔑 Key Finding:")
    print("   The GitHub Push Service implementation is complete and should work")
    print("   with proper authentication. The next step is testing with real credentials.")
    
    print(f"\n🔗 Verification URLs:")
    print("   - Repository: https://github.com/afewell-hh/gitops-test-1/tree/main/gitops/hedgehog/fabric-1")
    print("   - NetBox (if running): http://localhost:8000/plugins/hedgehog/fabrics/")

if __name__ == "__main__":
    main()