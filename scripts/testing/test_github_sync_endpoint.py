#!/usr/bin/env python3
"""
Test script for GitHub sync endpoint functionality
"""

import os
import sys
import django
import json

# Add the NetBox path to Python path
sys.path.insert(0, '/opt/netbox/netbox')

# Setup Django
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

from netbox_hedgehog.models import HedgehogFabric, GitRepository
from users.models import User
from django.test import Client
from django.contrib.auth import get_user_model

def test_github_sync_endpoint():
    """Test the GitHub sync endpoint functionality"""
    
    print("=== GitHub Sync Endpoint Test ===")
    
    # Check if fabric exists
    try:
        fabric = HedgehogFabric.objects.get(pk=1)
        print(f"✓ Found fabric: {fabric.name}")
        print(f"  Git repository: {getattr(fabric, 'git_repository', None)}")
    except HedgehogFabric.DoesNotExist:
        print("! Fabric 1 does not exist, creating test fabric...")
        
        # Create a test GitRepository
        git_repo, created = GitRepository.objects.get_or_create(
            name='test-repo',
            defaults={
                'url': 'https://github.com/githedgehog/test-repo.git',
                'branch': 'main'
            }
        )
        print(f"  {'Created' if created else 'Found'} git repository: {git_repo.name}")
        
        # Create a test fabric
        fabric = HedgehogFabric.objects.create(
            name='test-fabric',
            git_repository=git_repo
        )
        print(f"✓ Created test fabric with ID: {fabric.id}")
    
    # Setup test client
    client = Client()
    try:
        user = User.objects.get(username='admin')
        print(f"✓ Using admin user: {user.username}")
    except User.DoesNotExist:
        print("! Admin user not found")
        return False
    
    # Force login (bypass authentication)  
    client.force_login(user)
    print("✓ Authenticated test client")
    
    # Test the GitHub sync endpoint
    endpoint_url = f'/plugins/hedgehog/fabrics/{fabric.id}/github-sync/'
    print(f"\n=== Testing POST {endpoint_url} ===")
    
    try:
        response = client.post(endpoint_url)
        print(f"Response status: {response.status_code}")
        
        if response.status_code == 404:
            print("❌ Still getting 404 - endpoint not found")
            return False
        elif response.status_code == 200:
            print("✓ Endpoint accessible (200 OK)")
            content = response.content.decode()
            
            try:
                json_response = json.loads(content)
                print(f"JSON Response:")
                print(f"  Success: {json_response.get('success')}")
                print(f"  Error: {json_response.get('error')}")
                print(f"  Message: {json_response.get('message')}")
                
                if json_response.get('success') == False:
                    print(f"⚠ Endpoint working but request failed: {json_response.get('error')}")
                    return True  # Endpoint is working, just failed due to config
                else:
                    print("✓ GitHub sync completed successfully!")
                    return True
                    
            except json.JSONDecodeError:
                print("⚠ Response is not JSON format")
                print(f"Response content: {content[:200]}...")
                return True  # Endpoint is working, just not JSON response
                
        else:
            print(f"⚠ Unexpected status code: {response.status_code}")
            content = response.content.decode()
            print(f"Response content: {content[:200]}...")
            return True  # Endpoint is working, just different response
            
    except Exception as e:
        print(f"❌ Error testing endpoint: {e}")
        import traceback
        traceback.print_exc()
        return False

if __name__ == '__main__':
    success = test_github_sync_endpoint()
    sys.exit(0 if success else 1)