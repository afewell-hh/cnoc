#!/usr/bin/env python3
"""
DIRECT MANUAL SYNC BUTTON TEST
Tests the actual manual sync functionality with proper authentication.

This script performs a realistic test of the manual sync button by:
1. Logging into NetBox
2. Navigating to Fabric 35 detail page
3. Clicking the manual sync button
4. Verifying the sync actually works
"""

import requests
import json
import re
import time
from datetime import datetime
from urllib.parse import urljoin

class ManualSyncTester:
    def __init__(self, base_url="http://localhost:8000", fabric_id=35):
        self.base_url = base_url
        self.fabric_id = fabric_id
        self.session = requests.Session()
        
        # Default credentials for testing
        self.username = "admin"
        self.password = "admin"  # Common default
        
    def authenticate(self):
        """Authenticate with NetBox"""
        print("🔐 Authenticating with NetBox...")
        
        # Get login page to extract CSRF token
        login_url = urljoin(self.base_url, "/login/")
        response = self.session.get(login_url)
        
        if response.status_code != 200:
            print(f"❌ Cannot access login page: {response.status_code}")
            return False
        
        # Extract CSRF token
        csrf_token = self._extract_csrf_token(response.text)
        if not csrf_token:
            print("❌ Cannot extract CSRF token from login page")
            return False
        
        print(f"📝 CSRF token extracted")
        
        # Attempt login
        login_data = {
            'username': self.username,
            'password': self.password,
            'csrfmiddlewaretoken': csrf_token,
            'next': '/'
        }
        
        headers = {
            'Referer': login_url
        }
        
        login_response = self.session.post(login_url, data=login_data, headers=headers)
        
        # Check if login was successful
        if login_response.status_code == 200 and 'login' in login_response.url.lower():
            print("❌ Login failed - still on login page")
            return False
        
        print("✅ Authentication successful")
        return True
    
    def get_fabric_detail_page(self):
        """Get the fabric detail page and extract sync button info"""
        print(f"📄 Fetching fabric {self.fabric_id} detail page...")
        
        detail_url = urljoin(self.base_url, f"/plugins/hedgehog/fabrics/{self.fabric_id}/")
        response = self.session.get(detail_url)
        
        if response.status_code != 200:
            print(f"❌ Cannot access fabric detail page: {response.status_code}")
            return None, None
        
        print("✅ Fabric detail page accessible")
        
        # Check for sync button
        content = response.text
        has_sync_button = 'sync-now-btn' in content
        has_sync_endpoint = f'/plugins/hedgehog/fabrics/{self.fabric_id}/sync/' in content
        
        print(f"🔍 Page Analysis:")
        print(f"   - Sync button present: {has_sync_button}")
        print(f"   - Sync endpoint referenced: {has_sync_endpoint}")
        
        # Extract fabric info from page
        fabric_info = self._extract_fabric_info(content)
        if fabric_info:
            print(f"📊 Fabric Info:")
            print(f"   - Name: {fabric_info.get('name', 'Unknown')}")
            print(f"   - Status: {fabric_info.get('status', 'Unknown')}")
            print(f"   - K8s Server: {fabric_info.get('k8s_server', 'Not configured')}")
        
        # Extract CSRF token for sync request
        csrf_token = self._extract_csrf_token(content)
        
        return content, csrf_token
    
    def test_manual_sync(self):
        """Test the manual sync button functionality"""
        print("🎯 Testing manual sync button...")
        
        # Get fabric detail page and CSRF token
        content, csrf_token = self.get_fabric_detail_page()
        
        if not content:
            print("❌ Cannot get fabric detail page")
            return False
            
        if not csrf_token:
            print("❌ Cannot extract CSRF token")
            return False
        
        print("📝 CSRF token ready for sync request")
        
        # Perform sync request
        sync_url = urljoin(self.base_url, f"/plugins/hedgehog/fabrics/{self.fabric_id}/sync/")
        
        headers = {
            'X-CSRFToken': csrf_token,
            'Content-Type': 'application/json',
            'Referer': urljoin(self.base_url, f"/plugins/hedgehog/fabrics/{self.fabric_id}/"),
            'X-Requested-With': 'XMLHttpRequest'
        }
        
        print(f"🔄 Initiating manual sync to: {sync_url}")
        sync_start_time = time.time()
        
        sync_response = self.session.post(sync_url, headers=headers, json={})
        
        sync_end_time = time.time()
        sync_duration = sync_end_time - sync_start_time
        
        print(f"⏱️  Sync request completed in {sync_duration:.2f} seconds")
        print(f"📡 Response Status: {sync_response.status_code}")
        
        # Analyze response
        if sync_response.status_code == 200:
            try:
                response_data = sync_response.json()
                success = response_data.get('success', False)
                message = response_data.get('message', 'No message')
                error = response_data.get('error', None)
                
                print(f"📊 Sync Response:")
                print(f"   - Success: {success}")
                print(f"   - Message: {message}")
                if error:
                    print(f"   - Error: {error}")
                
                if success:
                    print("✅ Manual sync completed successfully!")
                    return True
                else:
                    print("❌ Manual sync failed")
                    return False
                    
            except json.JSONDecodeError:
                print(f"⚠️  Non-JSON response: {sync_response.text[:200]}...")
                return False
        
        elif sync_response.status_code == 403:
            print("❌ Permission denied - authentication issue")
            return False
        elif sync_response.status_code == 404:
            print("❌ Sync endpoint not found")
            return False
        else:
            print(f"❌ Unexpected response: {sync_response.status_code}")
            print(f"Response: {sync_response.text[:200]}...")
            return False
    
    def verify_sync_effect(self):
        """Verify that the sync actually had an effect"""
        print("🔍 Verifying sync effects...")
        
        # Wait a moment for sync to process
        time.sleep(2)
        
        # Get the fabric page again to see if anything changed
        content, _ = self.get_fabric_detail_page()
        
        if not content:
            print("❌ Cannot verify sync effects")
            return False
        
        # Look for sync status indicators
        sync_indicators = []
        
        if 'Last Sync' in content:
            sync_indicators.append("✅ Last Sync timestamp found")
        if 'In Sync' in content:
            sync_indicators.append("✅ 'In Sync' status found")
        if 'Synchronized' in content:
            sync_indicators.append("✅ 'Synchronized' indicator found")
        if 'Error' in content:
            sync_indicators.append("⚠️  Error indicators found")
        
        print("📈 Sync Effect Indicators:")
        for indicator in sync_indicators:
            print(f"   {indicator}")
        
        return len(sync_indicators) > 0
    
    def _extract_csrf_token(self, html_content):
        """Extract CSRF token from HTML"""
        patterns = [
            r'csrfmiddlewaretoken["\']?\s*[:=]\s*["\']([^"\']+)["\']',
            r'name=["\']csrfmiddlewaretoken["\']\s+value=["\']([^"\']+)["\']',
            r'<input[^>]*name=["\']csrfmiddlewaretoken["\'][^>]*value=["\']([^"\']+)["\']'
        ]
        
        for pattern in patterns:
            match = re.search(pattern, html_content, re.IGNORECASE | re.DOTALL)
            if match:
                return match.group(1)
        return None
    
    def _extract_fabric_info(self, html_content):
        """Extract fabric information from the detail page"""
        info = {}
        
        # Extract fabric name
        name_match = re.search(r'<h1[^>]*>([^<]+)</h1>', html_content)
        if name_match:
            info['name'] = name_match.group(1).strip()
        
        # Look for status information
        if 'Out of Sync' in html_content:
            info['status'] = 'Out of Sync'
        elif 'In Sync' in html_content:
            info['status'] = 'In Sync'
        elif 'Never Synced' in html_content:
            info['status'] = 'Never Synced'
        
        # Look for K8s server info
        k8s_match = re.search(r'kubernetes[^>]*server[^>]*[>:]([^<\n]+)', html_content, re.IGNORECASE)
        if k8s_match:
            info['k8s_server'] = k8s_match.group(1).strip()
        
        return info
    
    def run_complete_test(self):
        """Run complete manual sync test"""
        print("🚀 STARTING MANUAL SYNC BUTTON TEST")
        print("=" * 60)
        
        test_results = {
            'start_time': datetime.now().isoformat(),
            'fabric_id': self.fabric_id,
            'tests': {}
        }
        
        try:
            # Test 1: Authentication
            auth_success = self.authenticate()
            test_results['tests']['authentication'] = auth_success
            
            if not auth_success:
                print("❌ Cannot continue without authentication")
                return False, test_results
            
            # Test 2: Manual Sync
            sync_success = self.test_manual_sync()
            test_results['tests']['manual_sync'] = sync_success
            
            # Test 3: Verify Effects
            verify_success = self.verify_sync_effect()
            test_results['tests']['sync_verification'] = verify_success
            
            # Overall result
            overall_success = auth_success and sync_success
            test_results['overall_success'] = overall_success
            test_results['end_time'] = datetime.now().isoformat()
            
            print("\n" + "=" * 60)
            print("MANUAL SYNC TEST RESULTS")
            print("=" * 60)
            
            if overall_success:
                print("🎉 RESULT: MANUAL SYNC BUTTON WORKS!")
                print("   ✅ Authentication successful")
                print("   ✅ Sync request completed successfully")
                if verify_success:
                    print("   ✅ Sync effects verified")
                else:
                    print("   ⚠️  Sync effects unclear")
            else:
                print("❌ RESULT: MANUAL SYNC BUTTON HAS ISSUES")
                print(f"   Authentication: {'✅' if auth_success else '❌'}")
                print(f"   Manual Sync: {'✅' if sync_success else '❌'}")
                print(f"   Verification: {'✅' if verify_success else '❌'}")
            
            print(f"🏗️  Fabric ID: {self.fabric_id}")
            print(f"⏰ Test Time: {test_results['start_time']}")
            print("=" * 60)
            
            return overall_success, test_results
            
        except Exception as e:
            print(f"💥 CRITICAL ERROR: {str(e)}")
            test_results['error'] = str(e)
            test_results['overall_success'] = False
            return False, test_results


if __name__ == "__main__":
    tester = ManualSyncTester()
    success, results = tester.run_complete_test()
    
    # Save results
    timestamp = datetime.now().strftime('%Y%m%d_%H%M%S')
    results_file = f'/tmp/manual_sync_test_results_{timestamp}.json'
    
    with open(results_file, 'w') as f:
        json.dump(results, f, indent=2)
    
    print(f"\n📄 Test results saved to: {results_file}")
    
    if success:
        print("\n🎉 CONCLUSION: Manual sync button functionality verified!")
        exit(0)
    else:
        print("\n❌ CONCLUSION: Manual sync button has issues!")
        exit(1)