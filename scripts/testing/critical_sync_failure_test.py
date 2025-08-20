#!/usr/bin/env python3
"""
CRITICAL SYNC FAILURE TEST - Real Endpoint Investigation
========================================================

MISSION: Test the ACTUAL sync endpoints found in the application
- /plugins/hedgehog/fabrics/35/github-sync/ (Git sync)
- /plugins/hedgehog/fabrics/35/sync/ (Fabric sync)

These are the endpoints that the JavaScript on the fabric detail page calls.
"""

import requests
import json
import time
from datetime import datetime

class CriticalSyncFailureTest:
    def __init__(self):
        self.base_url = "http://localhost:8000"
        self.fabric_id = 35
        self.session = requests.Session()
        
        # Get CSRF token first
        self.csrf_token = None
        self._get_csrf_token()
    
    def _get_csrf_token(self):
        """Get CSRF token from the fabric detail page"""
        try:
            response = self.session.get(f"{self.base_url}/plugins/hedgehog/fabrics/{self.fabric_id}/")
            if response.status_code == 200:
                # Extract CSRF token from the page
                import re
                match = re.search(r'name="csrfmiddlewaretoken"\s+value="([^"]+)"', response.text)
                if match:
                    self.csrf_token = match.group(1)
                    print(f"✅ CSRF token extracted: {self.csrf_token[:20]}...")
                else:
                    # Try to get it from cookies
                    csrf_cookie = response.cookies.get('csrftoken')
                    if csrf_cookie:
                        self.csrf_token = csrf_cookie
                        print(f"✅ CSRF token from cookie: {self.csrf_token[:20]}...")
                    else:
                        print("❌ Could not extract CSRF token")
        except Exception as e:
            print(f"❌ Error getting CSRF token: {e}")
    
    def test_git_sync_endpoint(self):
        """Test the Git sync endpoint"""
        print(f"\n🔍 TESTING GIT SYNC ENDPOINT...")
        print(f"URL: {self.base_url}/plugins/hedgehog/fabrics/{self.fabric_id}/github-sync/")
        
        headers = {
            'X-CSRFToken': self.csrf_token,
            'Content-Type': 'application/json',
            'X-Requested-With': 'XMLHttpRequest'
        }
        
        data = {}
        
        try:
            start_time = time.time()
            response = self.session.post(
                f"{self.base_url}/plugins/hedgehog/fabrics/{self.fabric_id}/github-sync/",
                headers=headers,
                json=data,
                timeout=120  # 2 minute timeout
            )
            end_time = time.time()
            
            result = {
                "timestamp": datetime.now().isoformat(),
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/github-sync/",
                "method": "POST",
                "status_code": response.status_code,
                "execution_time": end_time - start_time,
                "headers": dict(response.headers),
                "content": response.text[:2000] if len(response.text) > 2000 else response.text,
                "success": response.status_code in [200, 201, 202]
            }
            
            # Try to parse JSON response
            try:
                result["json_response"] = response.json()
            except:
                result["json_response"] = None
            
            print(f"Status Code: {response.status_code}")
            print(f"Execution Time: {result['execution_time']:.2f} seconds")
            print(f"Response Preview: {result['content'][:200]}...")
            
            return result
            
        except requests.exceptions.Timeout:
            return {
                "timestamp": datetime.now().isoformat(),
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/github-sync/",
                "error": "TIMEOUT",
                "timeout_duration": 120,
                "execution_time": 120
            }
        except Exception as e:
            return {
                "timestamp": datetime.now().isoformat(),
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/github-sync/",
                "error": str(e),
                "error_type": type(e).__name__
            }
    
    def test_fabric_sync_endpoint(self):
        """Test the Fabric sync endpoint (K8s sync)"""
        print(f"\n🔍 TESTING FABRIC SYNC ENDPOINT...")
        print(f"URL: {self.base_url}/plugins/hedgehog/fabrics/{self.fabric_id}/sync/")
        
        headers = {
            'X-CSRFToken': self.csrf_token,
            'Content-Type': 'application/json',
            'X-Requested-With': 'XMLHttpRequest'
        }
        
        data = {}
        
        try:
            start_time = time.time()
            response = self.session.post(
                f"{self.base_url}/plugins/hedgehog/fabrics/{self.fabric_id}/sync/",
                headers=headers,
                json=data,
                timeout=180  # 3 minute timeout
            )
            end_time = time.time()
            
            result = {
                "timestamp": datetime.now().isoformat(),
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/sync/",
                "method": "POST",
                "status_code": response.status_code,
                "execution_time": end_time - start_time,
                "headers": dict(response.headers),
                "content": response.text[:2000] if len(response.text) > 2000 else response.text,
                "success": response.status_code in [200, 201, 202]
            }
            
            # Try to parse JSON response
            try:
                result["json_response"] = response.json()
            except:
                result["json_response"] = None
            
            print(f"Status Code: {response.status_code}")
            print(f"Execution Time: {result['execution_time']:.2f} seconds")
            print(f"Response Preview: {result['content'][:200]}...")
            
            return result
            
        except requests.exceptions.Timeout:
            return {
                "timestamp": datetime.now().isoformat(),
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/sync/",
                "error": "TIMEOUT - This matches user's curl timeout issue!",
                "timeout_duration": 180,
                "execution_time": 180
            }
        except Exception as e:
            return {
                "timestamp": datetime.now().isoformat(),
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/sync/",
                "error": str(e),
                "error_type": type(e).__name__
            }
    
    def test_fabric_configuration(self):
        """Check fabric configuration via API if available"""
        print(f"\n🔍 CHECKING FABRIC CONFIGURATION...")
        
        try:
            # Try to get fabric configuration
            response = self.session.get(
                f"{self.base_url}/api/plugins/hedgehog/fabrics/{self.fabric_id}/",
                timeout=10
            )
            
            if response.status_code == 200:
                fabric_data = response.json()
                
                config_check = {
                    "fabric_name": fabric_data.get("name"),
                    "kubernetes_server": fabric_data.get("kubernetes_server"),
                    "sync_enabled": fabric_data.get("sync_enabled"),
                    "sync_status": fabric_data.get("sync_status"),
                    "connection_status": fabric_data.get("connection_status"),
                    "last_sync": fabric_data.get("last_sync"),
                    "sync_error": fabric_data.get("sync_error"),
                    "connection_error": fabric_data.get("connection_error"),
                    "git_repository_url": fabric_data.get("git_repository_url")
                }
                
                print(f"Fabric Name: {config_check['fabric_name']}")
                print(f"K8s Server: {config_check['kubernetes_server']}")
                print(f"Sync Enabled: {config_check['sync_enabled']}")
                print(f"Sync Status: {config_check['sync_status']}")
                print(f"Last Sync: {config_check['last_sync']}")
                print(f"Sync Error: {config_check['sync_error']}")
                
                return config_check
            else:
                print(f"❌ API not accessible: {response.status_code}")
                return {"error": f"API returned {response.status_code}"}
                
        except Exception as e:
            print(f"❌ Error checking configuration: {e}")
            return {"error": str(e)}
    
    def run_critical_test(self):
        """Execute the complete critical sync failure test"""
        print("=" * 80)
        print("CRITICAL SYNC FAILURE TEST - REAL ENDPOINTS")
        print("=" * 80)
        print(f"Base URL: {self.base_url}")
        print(f"Fabric ID: {self.fabric_id}")
        print(f"Started: {datetime.now()}")
        print("=" * 80)
        
        results = {
            "test_start": datetime.now().isoformat(),
            "fabric_id": self.fabric_id,
            "base_url": self.base_url
        }
        
        # Step 1: Check fabric configuration
        print("\n📋 STEP 1: Fabric Configuration Check")
        results["fabric_config"] = self.test_fabric_configuration()
        
        # Step 2: Test Git sync endpoint
        print("\n🔄 STEP 2: Git Sync Endpoint Test")
        results["git_sync_test"] = self.test_git_sync_endpoint()
        
        # Step 3: Test Fabric sync endpoint (This is where the timeout likely occurs)
        print("\n⚙️  STEP 3: Fabric Sync Endpoint Test (K8s)")
        print("⚠️  WARNING: This test may timeout like the user's curl command")
        results["fabric_sync_test"] = self.test_fabric_sync_endpoint()
        
        # Step 4: Summary and Analysis
        results["test_complete"] = datetime.now().isoformat()
        results["total_duration"] = (
            datetime.fromisoformat(results["test_complete"]) - 
            datetime.fromisoformat(results["test_start"])
        ).total_seconds()
        
        # Save detailed results
        results_file = f"critical_sync_failure_results_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json"
        with open(results_file, 'w') as f:
            json.dump(results, f, indent=2)
        
        print(f"\n📊 CRITICAL TEST RESULTS:")
        print("=" * 80)
        
        # Analyze Git sync
        git_result = results.get("git_sync_test", {})
        if git_result.get("error") == "TIMEOUT":
            print("🟠 Git Sync: TIMEOUT (similar to user issue)")
        elif git_result.get("success"):
            print("✅ Git Sync: SUCCESS")
        else:
            print(f"❌ Git Sync: FAILED - {git_result.get('status_code', 'Unknown')}")
        
        # Analyze Fabric sync  
        fabric_result = results.get("fabric_sync_test", {})
        if fabric_result.get("error") == "TIMEOUT":
            print("🔴 Fabric Sync: TIMEOUT - MATCHES USER'S CURL TIMEOUT ISSUE!")
        elif fabric_result.get("success"):
            print("✅ Fabric Sync: SUCCESS")
        else:
            print(f"❌ Fabric Sync: FAILED - {fabric_result.get('status_code', 'Unknown')}")
        
        print(f"\n💾 Detailed results saved to: {results_file}")
        print("=" * 80)
        
        return results

def main():
    tester = CriticalSyncFailureTest()
    results = tester.run_critical_test()
    return results

if __name__ == "__main__":
    results = main()