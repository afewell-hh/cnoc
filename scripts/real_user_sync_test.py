#!/usr/bin/env python3
"""
REAL USER SYNC TEST
==================

This script simulates the EXACT user workflow to test if sync actually works
when triggered through the web interface rather than Django shell commands.

This addresses the critical discrepancy between our test results and user reports.
"""

import os
import sys
import requests
import json
from bs4 import BeautifulSoup
from datetime import datetime

def test_real_user_sync_workflow(fabric_id=35, base_url="http://localhost:8000"):
    """
    Test the complete user workflow:
    1. Login to NetBox
    2. Navigate to fabric detail page
    3. Extract CSRF token from the page
    4. Click "Sync to Kubernetes" button (via AJAX)
    5. Verify the result
    """
    
    results = {
        'test_timestamp': datetime.now().isoformat(),
        'workflow_steps': [],
        'authentication_flow': [],
        'sync_execution': [],
        'errors_encountered': [],
        'final_result': None
    }
    
    # Create session to maintain cookies
    session = requests.Session()
    
    try:
        print("🧪 REAL USER SYNC TEST - Starting Complete Workflow")
        print("="*60)
        
        # Step 1: Get login page and CSRF token
        print("Step 1: Getting login page...")
        login_url = f"{base_url}/login/"
        login_response = session.get(login_url)
        
        if login_response.status_code != 200:
            raise Exception(f"Login page not accessible: {login_response.status_code}")
        
        # Extract CSRF token from login page
        soup = BeautifulSoup(login_response.content, 'html.parser')
        csrf_token = soup.find('input', {'name': 'csrfmiddlewaretoken'})
        
        if not csrf_token:
            raise Exception("CSRF token not found on login page")
        
        csrf_value = csrf_token.get('value')
        results['workflow_steps'].append({
            'step': 1,
            'action': 'get_login_page',
            'status': 'success',
            'csrf_token_found': True
        })
        
        # Step 2: Login (you'll need to provide credentials)
        print("Step 2: Attempting login...")
        print("⚠️ NOTE: This test requires valid NetBox credentials")
        
        # For testing purposes, try common default credentials
        # In real testing, these should be provided as environment variables
        username = os.getenv('NETBOX_USERNAME', 'admin')
        password = os.getenv('NETBOX_PASSWORD', 'admin')
        
        login_data = {
            'username': username,
            'password': password,
            'csrfmiddlewaretoken': csrf_value,
            'next': f'/plugins/hedgehog/fabrics/{fabric_id}/'
        }
        
        login_post_response = session.post(login_url, data=login_data)
        
        # Check if login was successful
        if '/login/' in login_post_response.url:
            # Still on login page = login failed
            results['authentication_flow'].append({
                'step': 'login',
                'status': 'failed',
                'error': 'Invalid credentials or login failed'
            })
            print("❌ Login failed - using fallback test method")
            return test_without_authentication(fabric_id, base_url, results)
        
        results['authentication_flow'].append({
            'step': 'login',
            'status': 'success',
            'redirected_to': login_post_response.url
        })
        
        print("✅ Login successful")
        
        # Step 3: Navigate to fabric detail page
        print(f"Step 3: Loading fabric {fabric_id} detail page...")
        fabric_url = f"{base_url}/plugins/hedgehog/fabrics/{fabric_id}/"
        fabric_response = session.get(fabric_url)
        
        if fabric_response.status_code != 200:
            raise Exception(f"Fabric page not accessible: {fabric_response.status_code}")
        
        # Extract page information
        fabric_soup = BeautifulSoup(fabric_response.content, 'html.parser')
        
        # Find sync button
        sync_button = fabric_soup.find('button', {'id': 'sync-now-btn'})
        if not sync_button:
            raise Exception("Sync button not found on fabric detail page")
        
        # Extract new CSRF token from fabric page
        csrf_meta = fabric_soup.find('meta', {'name': 'csrf-token'})
        csrf_input = fabric_soup.find('input', {'name': 'csrfmiddlewaretoken'})
        
        if csrf_meta:
            csrf_token_value = csrf_meta.get('content')
        elif csrf_input:
            csrf_token_value = csrf_input.get('value')
        else:
            # Try to get from cookies
            csrf_token_value = session.cookies.get('csrftoken')
        
        if not csrf_token_value:
            raise Exception("CSRF token not found on fabric detail page")
        
        results['workflow_steps'].append({
            'step': 3,
            'action': 'load_fabric_page',
            'status': 'success',
            'sync_button_found': True,
            'csrf_token_found': True
        })
        
        print("✅ Fabric detail page loaded with sync button")
        
        # Step 4: Execute sync via AJAX (simulating button click)
        print("Step 4: Clicking 'Sync to Kubernetes' button...")
        
        sync_url = f"{base_url}/plugins/hedgehog/api/fabrics/{fabric_id}/sync/"
        
        sync_headers = {
            'X-CSRFToken': csrf_token_value,
            'X-Requested-With': 'XMLHttpRequest',
            'Content-Type': 'application/json',
            'Accept': 'application/json'
        }
        
        sync_response = session.post(sync_url, headers=sync_headers)
        
        results['sync_execution'].append({
            'step': 'sync_request',
            'url': sync_url,
            'status_code': sync_response.status_code,
            'headers_sent': sync_headers,
            'response_received': sync_response.status_code == 200
        })
        
        if sync_response.status_code == 200:
            try:
                sync_result = sync_response.json()
                results['sync_execution'].append({
                    'step': 'sync_response',
                    'status': 'success',
                    'result': sync_result
                })
                
                if sync_result.get('success'):
                    print("✅ SYNC SUCCESSFUL via web interface!")
                    results['final_result'] = 'success'
                    return results
                else:
                    print(f"❌ SYNC FAILED: {sync_result.get('error', 'Unknown error')}")
                    results['final_result'] = 'sync_error'
                    results['errors_encountered'].append({
                        'type': 'sync_failure',
                        'error': sync_result.get('error', 'Unknown error')
                    })
                    return results
                    
            except json.JSONDecodeError:
                print("❌ Invalid JSON response from sync endpoint")
                results['errors_encountered'].append({
                    'type': 'invalid_json',
                    'response_text': sync_response.text[:500]
                })
                results['final_result'] = 'json_error'
                return results
        else:
            print(f"❌ HTTP Error: {sync_response.status_code}")
            results['errors_encountered'].append({
                'type': 'http_error',
                'status_code': sync_response.status_code,
                'response_text': sync_response.text[:500]
            })
            results['final_result'] = 'http_error'
            return results
        
    except Exception as e:
        print(f"❌ Test failed with exception: {str(e)}")
        results['errors_encountered'].append({
            'type': 'exception',
            'error': str(e)
        })
        results['final_result'] = 'exception'
        return results


def test_without_authentication(fabric_id, base_url, results):
    """
    Fallback test that attempts to access sync endpoint without full authentication
    to demonstrate the difference between authenticated and unauthenticated access
    """
    print("🔓 TESTING WITHOUT FULL AUTHENTICATION (Fallback)")
    
    try:
        # Attempt direct sync API call without proper session
        sync_url = f"{base_url}/plugins/hedgehog/api/fabrics/{fabric_id}/sync/"
        
        response = requests.post(sync_url, headers={
            'Content-Type': 'application/json'
        })
        
        results['authentication_flow'].append({
            'step': 'unauthenticated_sync_attempt',
            'status_code': response.status_code,
            'expected': '401 or 403',
            'actual': response.status_code
        })
        
        if response.status_code in [401, 403]:
            print("✅ EXPECTED: Sync rejected without authentication")
            results['final_result'] = 'authentication_required_correctly'
        else:
            print(f"⚠️ UNEXPECTED: Got {response.status_code} instead of auth error")
            results['final_result'] = 'unexpected_response'
            
    except Exception as e:
        results['errors_encountered'].append({
            'type': 'fallback_test_exception',
            'error': str(e)
        })
        results['final_result'] = 'fallback_failed'
    
    return results


def main():
    """Main test execution"""
    print("🚨 REAL USER SYNC WORKFLOW TEST")
    print("="*60)
    print("This test simulates the EXACT user experience:")
    print("1. Login to NetBox web interface")
    print("2. Navigate to fabric detail page")
    print("3. Click 'Sync to Kubernetes' button")
    print("4. Verify sync execution")
    print()
    
    # Default to fabric 35 (commonly used in tests)
    fabric_id = 35
    base_url = "http://localhost:8000"  # Assuming local development
    
    # Override with environment variables if provided
    if 'FABRIC_ID' in os.environ:
        fabric_id = int(os.environ['FABRIC_ID'])
    
    if 'NETBOX_URL' in os.environ:
        base_url = os.environ['NETBOX_URL']
    
    print(f"Testing with:")
    print(f"  Fabric ID: {fabric_id}")
    print(f"  NetBox URL: {base_url}")
    print(f"  Username: {os.getenv('NETBOX_USERNAME', 'admin (default)')}")
    print()
    
    # Run the test
    results = test_real_user_sync_workflow(fabric_id, base_url)
    
    # Save results
    with open('/home/ubuntu/cc/hedgehog-netbox-plugin/real_user_sync_test_results.json', 'w') as f:
        json.dump(results, f, indent=2)
    
    # Print summary
    print("\n" + "="*60)
    print("🎯 TEST RESULTS SUMMARY")
    print("="*60)
    print(f"Final Result: {results['final_result']}")
    print(f"Workflow Steps Completed: {len(results['workflow_steps'])}")
    print(f"Authentication Steps: {len(results['authentication_flow'])}")
    print(f"Sync Execution Steps: {len(results['sync_execution'])}")
    print(f"Errors Encountered: {len(results['errors_encountered'])}")
    
    if results['errors_encountered']:
        print("\n❌ ERRORS:")
        for i, error in enumerate(results['errors_encountered'], 1):
            print(f"  {i}. {error['type']}: {error.get('error', 'Unknown')}")
    
    print(f"\n📄 Full results saved to: real_user_sync_test_results.json")
    
    return results


if __name__ == "__main__":
    main()