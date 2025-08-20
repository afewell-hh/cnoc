#!/usr/bin/env python3
"""
Minimal Test: GitHub Sync Button Functionality

This script tests the FGD (File-Git-Directory) sync functionality
by simulating a button click on the NetBox interface.

CRITICAL: This test is designed to provide definitive evidence
of whether the sync functionality works or fails.
"""

import os
import sys
import requests
import json
from datetime import datetime

# Test configuration
NETBOX_URL = "http://localhost:8000"
NETBOX_TOKEN = "ced6a3e0a978db0ad4de39cd66af4868372d7dd0"
TEST_FABRIC_ID = 31  # "Test Fabric for GitOps Initialization"
SYNC_ENDPOINT = f"/plugins/hedgehog/fabrics/{TEST_FABRIC_ID}/github-sync/"

def get_csrf_token():
    """Get CSRF token from NetBox login page."""
    try:
        response = requests.get(f"{NETBOX_URL}/login/")
        if response.status_code == 200:
            # Extract CSRF token from response
            from bs4 import BeautifulSoup
            soup = BeautifulSoup(response.text, 'html.parser')
            csrf_token = soup.find('input', {'name': 'csrfmiddlewaretoken'})
            if csrf_token:
                return csrf_token.get('value')
        return None
    except Exception as e:
        print(f"Error getting CSRF token: {e}")
        return None

def login_to_netbox():
    """Login to NetBox and get session cookies."""
    session = requests.Session()
    
    # Get login page and CSRF token
    login_url = f"{NETBOX_URL}/login/"
    response = session.get(login_url)
    
    if response.status_code != 200:
        return None, "Failed to access login page"
    
    # For this test, we'll use the API token approach instead
    # of session-based authentication
    return session, "Using API token authentication"

def test_github_sync():
    """Test the GitHub sync functionality."""
    print("🔍 Testing GitHub Sync Button Functionality")
    print("=" * 50)
    
    # Prepare headers for API request
    headers = {
        'Authorization': f'Token {NETBOX_TOKEN}',
        'Content-Type': 'application/json',
        'Accept': 'application/json',
    }
    
    # Test 1: Check fabric accessibility
    print(f"📋 Testing fabric access (ID: {TEST_FABRIC_ID})...")
    fabric_url = f"{NETBOX_URL}/api/plugins/hedgehog/fabrics/{TEST_FABRIC_ID}/"
    
    try:
        response = requests.get(fabric_url, headers=headers)
        print(f"   Fabric API Response: {response.status_code}")
        
        if response.status_code != 200:
            print(f"❌ Cannot access fabric {TEST_FABRIC_ID}")
            print(f"   Response: {response.text[:200]}")
            return False, "Fabric not accessible"
            
    except Exception as e:
        print(f"❌ Error accessing fabric: {e}")
        return False, f"Fabric access error: {e}"
    
    # Test 2: Attempt GitHub sync
    print(f"🔄 Attempting GitHub sync...")
    sync_url = f"{NETBOX_URL}{SYNC_ENDPOINT}"
    
    try:
        # Use POST request to trigger sync (as per sync_views.py)
        response = requests.post(sync_url, headers=headers)
        
        print(f"   Sync Response Status: {response.status_code}")
        print(f"   Response Headers: {dict(response.headers)}")
        
        # Log the complete response for analysis
        response_data = {
            'status_code': response.status_code,
            'headers': dict(response.headers),
            'content': response.text[:1000] if response.text else None,
            'timestamp': datetime.now().isoformat()
        }
        
        # Save response for analysis
        with open('sync_response.json', 'w') as f:
            json.dump(response_data, f, indent=2)
        
        if response.status_code == 200:
            print("✅ Sync request completed successfully")
            try:
                result = response.json()
                return True, result
            except:
                return True, response.text
        else:
            print(f"❌ Sync request failed with status {response.status_code}")
            return False, f"HTTP {response.status_code}: {response.text[:200]}"
            
    except Exception as e:
        print(f"❌ Error during sync operation: {e}")
        return False, f"Sync operation error: {e}"

def main():
    """Main test execution."""
    print("🚀 FGD Sync Button Test - Minimal Validation")
    print("=" * 60)
    
    # Record test start time
    start_time = datetime.now()
    print(f"⏰ Test Start Time: {start_time.isoformat()}")
    
    # Execute sync test
    success, result = test_github_sync()
    
    # Record results
    end_time = datetime.now()
    duration = (end_time - start_time).total_seconds()
    
    print(f"\n📊 Test Results")
    print("=" * 30)
    print(f"Success: {'✅ YES' if success else '❌ NO'}")
    print(f"Duration: {duration:.2f} seconds")
    print(f"Result: {result}")
    
    # Save test evidence
    evidence = {
        'test_type': 'github_sync_button',
        'fabric_id': TEST_FABRIC_ID,
        'start_time': start_time.isoformat(),
        'end_time': end_time.isoformat(),
        'duration_seconds': duration,
        'success': success,
        'result': str(result),
        'sync_url': f"{NETBOX_URL}{SYNC_ENDPOINT}"
    }
    
    with open('test_evidence.json', 'w') as f:
        json.dump(evidence, f, indent=2)
    
    return success

if __name__ == "__main__":
    sys.exit(0 if main() else 1)