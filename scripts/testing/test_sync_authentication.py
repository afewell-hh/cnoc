#!/usr/bin/env python3
"""
Final Validation: Test sync button authentication and file processing
Tests that authentication fixes resolved the sync button functionality
"""

import requests
import json
import time
from datetime import datetime
from pathlib import Path

class SyncAuthenticationValidator:
    def __init__(self):
        self.base_url = "http://localhost:8000"
        self.session = requests.Session()
        self.evidence_dir = Path("/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/active_projects/qapm_20250804_171200_awaiting_assignment/02_implementation/minimal_validation_evidence")
        self.evidence_dir.mkdir(parents=True, exist_ok=True)
        
    def login_to_netbox(self):
        """Login to NetBox to get authenticated session"""
        print("🔐 Logging into NetBox...")
        
        # Get login page to extract CSRF token
        login_page = self.session.get(f"{self.base_url}/login/")
        if login_page.status_code != 200:
            raise Exception(f"Failed to access login page: {login_page.status_code}")
            
        # Extract CSRF token from login page
        csrf_token = None
        for line in login_page.text.split('\n'):
            if 'csrfmiddlewaretoken' in line and 'value=' in line:
                csrf_token = line.split('value="')[1].split('"')[0]
                break
                
        if not csrf_token:
            raise Exception("Could not find CSRF token in login page")
            
        print(f"✓ Found CSRF token: {csrf_token[:10]}...")
        
        # Attempt login with default credentials
        login_data = {
            'username': 'admin',
            'password': 'admin', 
            'csrfmiddlewaretoken': csrf_token
        }
        
        response = self.session.post(f"{self.base_url}/login/", data=login_data)
        
        if response.status_code == 200 and 'login' not in response.url:
            print("✓ Successfully logged into NetBox")
            return True
        else:
            print(f"❌ Login failed: Status {response.status_code}, URL: {response.url}")
            return False
    
    def get_fabric_page(self):
        """Navigate to fabric page to find sync button"""
        print("📄 Accessing fabric page...")
        
        # Look for fabric in the system
        fabrics_response = self.session.get(f"{self.base_url}/plugins/netbox-hedgehog/fabrics/")
        if fabrics_response.status_code != 200:
            print(f"❌ Failed to access fabrics page: {fabrics_response.status_code}")
            return None
            
        print("✓ Successfully accessed fabrics page")
        
        # Try to find a specific fabric (assuming fabric with ID 1 exists)
        fabric_detail_response = self.session.get(f"{self.base_url}/plugins/netbox-hedgehog/fabrics/1/")
        if fabric_detail_response.status_code == 200:
            print("✓ Successfully accessed fabric detail page")
            return fabric_detail_response
        else:
            print(f"❌ Failed to access fabric detail page: {fabric_detail_response.status_code}")
            return None
    
    def test_sync_button_authentication(self):
        """Test the sync button to verify authentication works"""
        print("🔄 Testing sync button authentication...")
        
        # Get the fabric page first to get CSRF token
        fabric_page = self.get_fabric_page()
        if not fabric_page:
            return {"status": "failed", "reason": "Could not access fabric page"}
            
        # Extract CSRF token from fabric page
        csrf_token = None
        for line in fabric_page.text.split('\n'):
            if 'csrfmiddlewaretoken' in line and 'value=' in line:
                csrf_token = line.split('value="')[1].split('"')[0]
                break
                
        if not csrf_token:
            # Try to find it in meta tag
            for line in fabric_page.text.split('\n'):
                if 'csrf-token' in line and 'content=' in line:
                    csrf_token = line.split('content="')[1].split('"')[0]
                    break
                    
        if not csrf_token:
            return {"status": "failed", "reason": "Could not find CSRF token in fabric page"}
            
        print(f"✓ Found CSRF token: {csrf_token[:10]}...")
        
        # Test the sync endpoint
        sync_url = f"{self.base_url}/plugins/netbox-hedgehog/fabrics/1/sync/"
        
        headers = {
            'X-CSRFToken': csrf_token,
            'Content-Type': 'application/json',
            'Referer': f"{self.base_url}/plugins/netbox-hedgehog/fabrics/1/"
        }
        
        # Make the sync request
        start_time = time.time()
        sync_response = self.session.post(sync_url, headers=headers, json={})
        end_time = time.time()
        
        result = {
            "status_code": sync_response.status_code,
            "response_time": end_time - start_time,
            "response_headers": dict(sync_response.headers),
            "timestamp": datetime.now().isoformat()
        }
        
        if sync_response.status_code == 403:
            result["status"] = "authentication_failed"
            result["reason"] = "HTTP 403 - Authentication still failing"
            print(f"❌ Authentication still failing: HTTP 403")
        elif sync_response.status_code in [200, 201, 202]:
            result["status"] = "authentication_success"
            result["reason"] = f"HTTP {sync_response.status_code} - Authentication working"
            print(f"✓ Authentication working: HTTP {sync_response.status_code}")
            
            # Try to get response body if possible
            try:
                result["response_body"] = sync_response.json()
            except:
                result["response_body"] = sync_response.text[:500]
                
        else:
            result["status"] = "unexpected_response"
            result["reason"] = f"HTTP {sync_response.status_code} - Unexpected response"
            print(f"⚠️  Unexpected response: HTTP {sync_response.status_code}")
            
        return result
    
    def save_evidence(self, test_result):
        """Save test evidence to file"""
        evidence_file = self.evidence_dir / "sync_operation" / "authentication_test_evidence.json"
        evidence_file.parent.mkdir(parents=True, exist_ok=True)
        
        with open(evidence_file, 'w') as f:
            json.dump(test_result, f, indent=2)
            
        print(f"✓ Evidence saved to: {evidence_file}")
    
    def run_validation(self):
        """Run the complete validation test"""
        print("🚀 Starting Sync Button Authentication Validation")
        print("=" * 60)
        
        try:
            # Step 1: Login
            if not self.login_to_netbox():
                return {"status": "failed", "reason": "Could not login to NetBox"}
                
            # Step 2: Test sync button authentication
            test_result = self.test_sync_button_authentication()
            
            # Step 3: Save evidence
            self.save_evidence(test_result)
            
            return test_result
            
        except Exception as e:
            error_result = {
                "status": "error",
                "reason": str(e),
                "timestamp": datetime.now().isoformat()
            }
            print(f"❌ Validation failed with error: {e}")
            return error_result

if __name__ == "__main__":
    validator = SyncAuthenticationValidator()
    result = validator.run_validation()
    
    print("\n" + "=" * 60)
    print("🏁 FINAL RESULT:")
    print(f"Status: {result['status']}")
    print(f"Reason: {result['reason']}")
    
    if result['status'] == 'authentication_success':
        print("\n✅ SUCCESS: Authentication fixes are working!")
        print("🔄 Sync button no longer returns HTTP 403 errors")
        print("📝 Next: Check if files are being processed")
    elif result['status'] == 'authentication_failed':
        print("\n❌ FAILURE: Authentication still broken")
        print("🔧 Backend Technical Specialist fixes did not resolve the issue")
        print("📝 Next: Review authentication implementation")
    else:
        print(f"\n⚠️  UNCLEAR: {result['status']}")
        print("📝 Next: Manual investigation required")