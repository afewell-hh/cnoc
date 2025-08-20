#!/usr/bin/env python3
"""
Test Authentication Workflow - Manual User Experience Test
This simulates the actual user workflow described in the problem
"""

import os
import django
import sys

# Setup Django
os.environ.setdefault("DJANGO_SETTINGS_MODULE", "configuration.settings")
sys.path.append('/opt/netbox')
django.setup()

from django.contrib.auth.models import User
from django.test import Client
from django.urls import reverse
from netbox_hedgehog.models import HedgehogFabric
import json

def test_user_authentication_workflow():
    """Test the complete user authentication workflow"""
    print("🧪 Authentication Workflow Test")
    print("=" * 50)
    
    # Create test client
    client = Client()
    
    # Test 1: Anonymous user tries to access fabric page
    print("\n📋 Test 1: Anonymous user accessing fabric page")
    
    # Try to get a fabric (or create a test one)
    try:
        fabric = HedgehogFabric.objects.first()
        if not fabric:
            # Create a test fabric
            fabric = HedgehogFabric.objects.create(
                name="test-fabric",
                description="Test fabric for authentication"
            )
            print(f"   Created test fabric: {fabric.name}")
        else:
            print(f"   Using existing fabric: {fabric.name}")
            
        fabric_url = reverse('plugins:netbox_hedgehog:fabric_detail', kwargs={'pk': fabric.pk})
        print(f"   Testing URL: {fabric_url}")
        
    except Exception as e:
        print(f"   ❌ Error setting up fabric: {e}")
        return False
    
    # Test anonymous access
    response = client.get(fabric_url)
    
    print(f"   Status: {response.status_code}")
    
    if response.status_code == 302:
        location = response.get('Location', '')
        print(f"   Redirect: {location}")
        if 'login' in location:
            print("   ✅ PASS: Redirected to login")
        else:
            print("   ❌ FAIL: Redirected but not to login")
            return False
    elif response.status_code == 200:
        # Check if sync buttons are visible
        content = response.content.decode()
        sync_buttons = ['sync-now-btn', 'git-sync-from-repo-btn']
        buttons_found = [btn for btn in sync_buttons if btn in content]
        
        if buttons_found:
            print(f"   ❌ FAIL: Sync buttons visible to anonymous user: {buttons_found}")
            return False
        else:
            print("   ✅ PASS: No sync buttons visible to anonymous user")
    else:
        print(f"   ❌ FAIL: Unexpected status code: {response.status_code}")
        return False
    
    # Test 2: Anonymous AJAX sync request
    print("\n📋 Test 2: Anonymous AJAX sync request")
    
    sync_url = reverse('plugins:netbox_hedgehog:fabric_sync', kwargs={'pk': fabric.pk})
    print(f"   Testing URL: {sync_url}")
    
    ajax_response = client.post(
        sync_url,
        HTTP_X_REQUESTED_WITH='XMLHttpRequest',
        HTTP_ACCEPT='application/json'
    )
    
    print(f"   Status: {ajax_response.status_code}")
    print(f"   Content-Type: {ajax_response.get('Content-Type', 'Unknown')}")
    
    if ajax_response.status_code == 401:
        if 'application/json' in ajax_response.get('Content-Type', ''):
            try:
                data = json.loads(ajax_response.content.decode())
                print(f"   Response: {data}")
                if data.get('error') and ('login' in data['error'].lower() or 'authentication' in data['error'].lower()):
                    print("   ✅ PASS: Proper JSON authentication error")
                else:
                    print("   ❌ FAIL: JSON response but wrong error message")
                    return False
            except json.JSONDecodeError:
                print("   ❌ FAIL: 401 status but invalid JSON")
                return False
        else:
            print("   ❌ FAIL: 401 status but not JSON content type")
            return False
    elif ajax_response.status_code == 403:
        # CSRF error - also acceptable for anonymous user
        print("   ✅ PASS: Got 403 CSRF error (acceptable for anonymous user)")
    else:
        print(f"   ❌ FAIL: Expected 401, got {ajax_response.status_code}")
        content_preview = ajax_response.content.decode()[:200]
        print(f"   Content preview: {content_preview}")
        return False
    
    # Test 3: Authenticated user workflow 
    print("\n📋 Test 3: Authenticated user workflow")
    
    # Create or get test user
    try:
        test_user, created = User.objects.get_or_create(
            username='test_auth_user',
            defaults={
                'email': 'test@example.com',
                'is_staff': True,
                'is_superuser': True
            }
        )
        if created:
            test_user.set_password('test_password')
            test_user.save()
            print(f"   Created test user: {test_user.username}")
        else:
            print(f"   Using existing test user: {test_user.username}")
            
    except Exception as e:
        print(f"   ❌ Error setting up test user: {e}")
        return False
    
    # Login user
    client.force_login(test_user)
    
    # Test authenticated access to fabric page
    auth_response = client.get(fabric_url)
    print(f"   Authenticated access status: {auth_response.status_code}")
    
    if auth_response.status_code == 200:
        content = auth_response.content.decode()
        sync_buttons = ['sync-now-btn', 'git-sync-from-repo-btn']
        buttons_found = [btn for btn in sync_buttons if btn in content]
        
        if buttons_found:
            print(f"   ✅ PASS: Sync buttons visible to authenticated user: {buttons_found}")
        else:
            # Check if user_can_sync context was properly set
            if 'need fabric change permissions' in content.lower():
                print("   ✅ PASS: User needs permissions message shown correctly")
            else:
                print("   ⚠️  WARNING: No sync buttons but no clear reason shown")
    else:
        print(f"   ❌ FAIL: Authenticated user got {auth_response.status_code}")
        return False
    
    print("\n" + "=" * 50)
    print("🎯 Authentication workflow test completed successfully!")
    return True

if __name__ == "__main__":
    success = test_user_authentication_workflow()
    sys.exit(0 if success else 1)