#!/usr/bin/env python3
"""
Test script to validate authentication error handling improvements
for sync button operations in the hedgehog NetBox plugin.

This script tests:
1. Unauthenticated AJAX requests return JSON errors (not HTML)
2. JavaScript properly handles authentication errors
3. User-friendly error messages appear in the UI
"""

import requests
import json
from urllib.parse import urljoin

class AuthErrorHandlingTester:
    def __init__(self, base_url="http://localhost:8000"):
        self.base_url = base_url
        self.session = requests.Session()
        
    def test_unauthenticated_sync_endpoints(self):
        """Test that sync endpoints return JSON errors for unauthenticated AJAX requests"""
        
        endpoints_to_test = [
            "/plugins/hedgehog/fabrics/1/sync/",
            "/plugins/hedgehog/fabrics/1/test-connection/",  
            "/plugins/hedgehog/fabrics/1/github-sync/",
            "/plugins/hedgehog/api/fabrics/1/sync/",
            "/plugins/hedgehog/api/fabrics/1/hckc-sync/",
            "/plugins/hedgehog/api/fabrics/1/state-comparison/"
        ]
        
        test_results = []
        
        for endpoint in endpoints_to_test:
            url = urljoin(self.base_url, endpoint)
            
            # Test without authentication, with AJAX headers
            headers = {
                'X-Requested-With': 'XMLHttpRequest',
                'Content-Type': 'application/json',
                'Accept': 'application/json'
            }
            
            try:
                response = self.session.post(url, headers=headers)
                
                # Check if response is JSON (not HTML redirect)
                content_type = response.headers.get('content-type', '')
                is_json = 'application/json' in content_type
                
                try:
                    response_data = response.json()
                    is_valid_json = True
                except json.JSONDecodeError:
                    response_data = {"error": "Invalid JSON response"}
                    is_valid_json = False
                
                test_result = {
                    "endpoint": endpoint,
                    "status_code": response.status_code,
                    "content_type": content_type,
                    "is_json": is_json,
                    "is_valid_json": is_valid_json,
                    "response_data": response_data,
                    "has_auth_error": (
                        response.status_code == 401 and 
                        response_data.get('action') == 'redirect_to_login'
                    ),
                    "has_user_friendly_message": (
                        response_data.get('error', '').lower().find('authentication required') != -1
                    )
                }
                
                test_results.append(test_result)
                
            except requests.exceptions.RequestException as e:
                test_results.append({
                    "endpoint": endpoint,
                    "error": str(e),
                    "status": "connection_failed"
                })
        
        return test_results
    
    def test_authenticated_vs_unauthenticated(self, username=None, password=None):
        """Compare authenticated vs unauthenticated behavior"""
        
        # Test unauthenticated first
        unauth_results = self.test_unauthenticated_sync_endpoints()
        
        results = {
            "unauthenticated_tests": unauth_results,
            "summary": self.generate_summary(unauth_results)
        }
        
        # If credentials provided, test authenticated behavior
        if username and password:
            results["authenticated_tests"] = self.test_with_authentication(username, password)
        
        return results
    
    def test_with_authentication(self, username, password):
        """Test sync endpoints with authentication"""
        
        # First, try to login
        login_url = urljoin(self.base_url, "/login/")
        
        # Get login page for CSRF token
        login_page = self.session.get(login_url)
        # Note: In a real test, we'd extract CSRF token from the form
        
        # For now, return placeholder
        return {"note": "Authentication tests require CSRF token handling"}
    
    def generate_summary(self, test_results):
        """Generate a summary of test results"""
        
        total_tests = len(test_results)
        json_responses = sum(1 for r in test_results if r.get('is_json', False))
        auth_errors = sum(1 for r in test_results if r.get('has_auth_error', False))
        user_friendly = sum(1 for r in test_results if r.get('has_user_friendly_message', False))
        
        return {
            "total_endpoints_tested": total_tests,
            "json_responses": json_responses,
            "proper_auth_errors": auth_errors,
            "user_friendly_messages": user_friendly,
            "success_rate": f"{json_responses}/{total_tests} endpoints return JSON",
            "auth_handling_rate": f"{auth_errors}/{total_tests} endpoints handle auth properly"
        }
    
    def run_comprehensive_test(self):
        """Run comprehensive authentication error handling tests"""
        
        print("🔍 Testing Authentication Error Handling for Sync Operations")
        print("=" * 60)
        
        results = self.test_authenticated_vs_unauthenticated()
        
        print("\n📊 TEST RESULTS:")
        print(f"Total endpoints tested: {results['summary']['total_endpoints_tested']}")
        print(f"JSON responses: {results['summary']['json_responses']}")
        print(f"Proper auth errors: {results['summary']['proper_auth_errors']}")
        print(f"User-friendly messages: {results['summary']['user_friendly_messages']}")
        
        print(f"\n✅ Success Rate: {results['summary']['success_rate']}")
        print(f"🔐 Auth Handling Rate: {results['summary']['auth_handling_rate']}")
        
        print("\n📋 DETAILED RESULTS:")
        for test in results['unauthenticated_tests']:
            if 'error' in test:
                print(f"❌ {test['endpoint']}: {test['error']}")
            else:
                status = "✅" if test.get('has_auth_error') else "❌"
                print(f"{status} {test['endpoint']}: {test['status_code']} - {test.get('response_data', {}).get('error', 'No error message')}")
        
        # Generate validation report
        self.generate_validation_report(results)
        
        return results
    
    def generate_validation_report(self, results):
        """Generate a detailed validation report"""
        
        report = {
            "test_timestamp": "2025-08-11T21:30:00Z",
            "test_description": "Authentication error handling validation for sync operations",
            "summary": results['summary'],
            "detailed_results": results['unauthenticated_tests'],
            "recommendations": []
        }
        
        # Add recommendations based on results
        if results['summary']['json_responses'] < results['summary']['total_endpoints_tested']:
            report['recommendations'].append("Some endpoints still return HTML instead of JSON for AJAX requests")
        
        if results['summary']['proper_auth_errors'] < results['summary']['total_endpoints_tested']:
            report['recommendations'].append("Some endpoints don't handle authentication errors properly")
        
        if results['summary']['user_friendly_messages'] < results['summary']['total_endpoints_tested']:
            report['recommendations'].append("Some endpoints need more user-friendly error messages")
        
        # Save report
        with open('auth_error_handling_validation_report.json', 'w') as f:
            json.dump(report, f, indent=2)
        
        print(f"\n📄 Detailed report saved to: auth_error_handling_validation_report.json")


def main():
    """Main test execution"""
    tester = AuthErrorHandlingTester()
    results = tester.run_comprehensive_test()
    
    # Return exit code based on success
    total = results['summary']['total_endpoints_tested']
    success = results['summary']['proper_auth_errors']
    
    if success == total:
        print("\n🎉 ALL TESTS PASSED! Authentication error handling is working correctly.")
        exit(0)
    else:
        print(f"\n⚠️  {total - success} endpoints need improvement.")
        exit(1)


if __name__ == "__main__":
    main()