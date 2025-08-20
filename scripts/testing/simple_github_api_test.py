#!/usr/bin/env python3
"""
Simple GitHub API Test - Direct API Execution Check
====================================================

Agent #15 Investigation: Are GitHub API calls executing?
This tests GitHub API directly without Django dependency.
"""

import os
import requests
import json
import base64
import time
from datetime import datetime

# GitHub configuration (from .env or environment)
GITHUB_TOKEN = os.environ.get('GITHUB_TOKEN')
if not GITHUB_TOKEN:
    # Check for .env file
    env_file = '/home/ubuntu/cc/hedgehog-netbox-plugin/.env'
    if os.path.exists(env_file):
        with open(env_file, 'r') as f:
            for line in f:
                if line.startswith('GITHUB_TOKEN='):
                    GITHUB_TOKEN = line.split('=', 1)[1].strip().strip('"\'')
                    break

# Repository configuration
REPO_OWNER = 'afewell-hh'
REPO_NAME = 'gitops-test-1'
BRANCH = 'main'
BASE_URL = f'https://api.github.com/repos/{REPO_OWNER}/{REPO_NAME}'

print("GitHub API Direct Test")
print("=" * 50)
print(f"Repository: {REPO_OWNER}/{REPO_NAME}")
print(f"Branch: {BRANCH}")
print(f"Token present: {'YES' if GITHUB_TOKEN else 'NO'}")
if GITHUB_TOKEN:
    print(f"Token starts with: {GITHUB_TOKEN[:8]}...")

if not GITHUB_TOKEN:
    print("❌ No GitHub token found!")
    print("Set GITHUB_TOKEN environment variable or add to .env file")
    exit(1)

headers = {
    'Authorization': f'token {GITHUB_TOKEN}',
    'Accept': 'application/vnd.github.v3+json'
}

def test_authentication():
    """Test GitHub API authentication."""
    print("\n🔐 Testing Authentication...")
    
    try:
        response = requests.get(BASE_URL, headers=headers)
        print(f"Response status: {response.status_code}")
        
        if response.status_code == 200:
            data = response.json()
            permissions = data.get('permissions', {})
            print("✅ Authentication successful!")
            print(f"Repository: {data.get('full_name')}")
            print(f"Default branch: {data.get('default_branch')}")
            print(f"Can push: {permissions.get('push', False)}")
            return True
        else:
            print(f"❌ Authentication failed: {response.status_code}")
            print(f"Response: {response.text}")
            return False
            
    except Exception as e:
        print(f"❌ Authentication error: {e}")
        return False

def test_file_creation():
    """Test creating a file via GitHub API."""
    print("\n📝 Testing File Creation...")
    
    # Create a test file
    test_file = f"gitops/hedgehog/fabric-1/managed/tests/api-test-{int(time.time())}.yaml"
    test_content = f"""# API Test File
# Created: {datetime.now()}
# Purpose: Verify GitHub API execution

apiVersion: v1
kind: ConfigMap
metadata:
  name: api-test-{int(time.time())}
  namespace: default
data:
  test: "GitHub API execution verification"
  timestamp: "{datetime.now().isoformat()}"
"""
    
    encoded_content = base64.b64encode(test_content.encode('utf-8')).decode('utf-8')
    
    data = {
        'message': f'API Test: Create test file at {datetime.now()}',
        'content': encoded_content,
        'branch': BRANCH
    }
    
    url = f"{BASE_URL}/contents/{test_file}"
    
    try:
        print(f"Creating file: {test_file}")
        print(f"Content length: {len(test_content)} chars")
        
        response = requests.put(url, headers=headers, json=data)
        
        print(f"Response status: {response.status_code}")
        print(f"Response headers: {dict(response.headers)}")
        
        if response.status_code in [200, 201]:
            result = response.json()
            commit_sha = result.get('commit', {}).get('sha', 'unknown')
            print("✅ File creation successful!")
            print(f"Commit SHA: {commit_sha}")
            print(f"File URL: {result.get('content', {}).get('html_url', 'unknown')}")
            return True
        else:
            print(f"❌ File creation failed: {response.status_code}")
            print(f"Response: {response.text[:500]}...")
            return False
            
    except Exception as e:
        print(f"❌ File creation error: {e}")
        return False

def test_recent_commits():
    """Check recent commits to see if any are from HNP."""
    print("\n📊 Checking Recent Commits...")
    
    try:
        url = f"{BASE_URL}/commits"
        params = {'per_page': 10, 'branch': BRANCH}
        
        response = requests.get(url, headers=headers, params=params)
        
        if response.status_code == 200:
            commits = response.json()
            print(f"Found {len(commits)} recent commits")
            
            hnp_commits = []
            for commit in commits:
                message = commit.get('commit', {}).get('message', '')
                author = commit.get('commit', {}).get('author', {}).get('name', '')
                
                if any(keyword in message.lower() for keyword in ['hnp', 'hedgehog', 'netbox', 'vpc', 'gitops']):
                    hnp_commits.append({
                        'sha': commit['sha'][:8],
                        'message': message.split('\n')[0][:80],
                        'author': author,
                        'date': commit.get('commit', {}).get('author', {}).get('date')
                    })
            
            if hnp_commits:
                print(f"✅ Found {len(hnp_commits)} HNP-related commits:")
                for commit in hnp_commits:
                    print(f"  {commit['sha']}: {commit['message']} by {commit['author']}")
                return True
            else:
                print("⚠️ No HNP-related commits found")
                print("Recent commits:")
                for commit in commits[:3]:
                    message = commit.get('commit', {}).get('message', '').split('\n')[0][:60]
                    print(f"  {commit['sha'][:8]}: {message}")
                return False
                
        else:
            print(f"❌ Failed to fetch commits: {response.status_code}")
            return False
            
    except Exception as e:
        print(f"❌ Commits check error: {e}")
        return False

def main():
    """Run all tests."""
    print(f"Starting GitHub API execution test at {datetime.now()}")
    
    results = {}
    
    # Test authentication
    results['auth'] = test_authentication()
    
    # Test file creation (actual API write operation)
    results['create_file'] = test_file_creation()
    
    # Check recent commits
    results['commits'] = test_recent_commits()
    
    # Summary
    print("\n" + "=" * 50)
    print("GITHUB API TEST SUMMARY")
    print("=" * 50)
    
    passed = sum(1 for result in results.values() if result)
    total = len(results)
    
    print(f"Tests passed: {passed}/{total}")
    
    for test, result in results.items():
        status = "✅ PASS" if result else "❌ FAIL"
        print(f"  {test}: {status}")
    
    if passed == total:
        print("\n🎉 ALL TESTS PASSED - GitHub API is working!")
        conclusion = "GitHub API calls are executing successfully"
    elif passed == 0:
        print("\n💥 ALL TESTS FAILED - GitHub API is not working!")
        conclusion = "GitHub API calls are completely broken"
    else:
        print(f"\n⚠️ PARTIAL SUCCESS - {passed}/{total} tests passed")
        conclusion = "GitHub API has some issues"
    
    # Save results
    report = {
        'timestamp': datetime.now().isoformat(),
        'conclusion': conclusion,
        'results': results,
        'success_rate': f"{passed}/{total}",
        'repository': f"{REPO_OWNER}/{REPO_NAME}",
        'branch': BRANCH
    }
    
    with open('simple_github_api_test_results.json', 'w') as f:
        json.dump(report, f, indent=2)
    
    print(f"\nReport saved to simple_github_api_test_results.json")
    
    return results

if __name__ == '__main__':
    main()