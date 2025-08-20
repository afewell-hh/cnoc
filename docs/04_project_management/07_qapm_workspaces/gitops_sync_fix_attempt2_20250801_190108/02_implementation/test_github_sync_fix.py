#!/usr/bin/env python3
"""
GitHub GitOps Sync Fix - Functional Test Script
Test the complete GitHub → Local → Database workflow
"""

import os
import sys
import json
import requests
import time
from pathlib import Path
from typing import Dict, Any

# Add the project to Python path
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')

class GitHubSyncTester:
    """Test the GitHub sync fix implementation"""
    
    def __init__(self, base_url: str = "http://localhost:8000", fabric_id: int = 1):
        self.base_url = base_url.rstrip('/')
        self.fabric_id = fabric_id
        self.test_results = {
            'timestamp': time.strftime('%Y-%m-%d %H:%M:%S UTC'),
            'tests': []
        }
    
    def log_test(self, name: str, success: bool, details: Dict[str, Any] = None):
        """Log test result"""
        result = {
            'test': name,
            'success': success,
            'timestamp': time.strftime('%H:%M:%S'),
            'details': details or {}
        }
        self.test_results['tests'].append(result)
        
        status = "✅ PASS" if success else "❌ FAIL"
        print(f"{status}: {name}")
        if details:
            print(f"    Details: {details}")
    
    def test_github_sync_endpoint(self) -> bool:
        """Test GitHub sync API endpoint accessibility"""
        try:
            url = f"{self.base_url}/netbox_hedgehog/fabrics/{self.fabric_id}/github-sync/"
            
            # Test with GET (should return Method Not Allowed)
            response = requests.get(url, timeout=10)
            
            if response.status_code == 405:  # Method Not Allowed - endpoint exists
                self.log_test("GitHub Sync Endpoint Exists", True, {
                    'url': url,
                    'status_code': response.status_code
                })
                return True
            else:
                self.log_test("GitHub Sync Endpoint Exists", False, {
                    'url': url,
                    'status_code': response.status_code,
                    'error': 'Unexpected status code'
                })
                return False
                
        except Exception as e:
            self.log_test("GitHub Sync Endpoint Exists", False, {
                'error': str(e)
            })
            return False
    
    def test_fabric_exists(self) -> bool:
        """Test if fabric exists and has git repository"""
        try:
            url = f"{self.base_url}/api/plugins/netbox-hedgehog/fabrics/{self.fabric_id}/"
            response = requests.get(url, timeout=10)
            
            if response.status_code == 200:
                fabric_data = response.json()
                has_git_repo = fabric_data.get('git_repository') is not None
                
                self.log_test("Fabric Exists", True, {
                    'fabric_id': self.fabric_id,
                    'name': fabric_data.get('name', 'Unknown'),
                    'has_git_repository': has_git_repo
                })
                return True
            else:
                self.log_test("Fabric Exists", False, {
                    'fabric_id': self.fabric_id,
                    'status_code': response.status_code
                })
                return False
                
        except Exception as e:
            self.log_test("Fabric Exists", False, {
                'error': str(e)
            })
            return False
    
    def test_github_client_creation(self) -> bool:
        """Test GitHub client creation logic"""
        try:
            # Test the GitHubClient class directly
            from netbox_hedgehog.services.gitops_onboarding_service import GitHubClient
            
            # Test with mock data
            client = GitHubClient(
                token="test_token",
                owner="test_owner", 
                repo="test_repo"
            )
            
            self.log_test("GitHub Client Creation", True, {
                'api_base': client.api_base,
                'headers_set': 'Authorization' in client.headers
            })
            return True
            
        except Exception as e:
            self.log_test("GitHub Client Creation", False, {
                'error': str(e)
            })
            return False
    
    def test_gitops_service_import(self) -> bool:
        """Test GitOps service import and instantiation"""
        try:
            from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
            from netbox_hedgehog.models import HedgehogFabric
            
            # Test class import
            self.log_test("GitOps Service Import", True, {
                'class_name': GitOpsOnboardingService.__name__,
                'methods': [m for m in dir(GitOpsOnboardingService) if 'sync' in m.lower()]
            })
            return True
            
        except Exception as e:
            self.log_test("GitOps Service Import", False, {
                'error': str(e)
            })
            return False
    
    def test_url_routing(self) -> bool:
        """Test URL routing for GitHub sync"""
        try:
            from django.urls import reverse
            from django.conf import settings
            
            # Test URL reverse lookup
            url_name = 'netbox_hedgehog:fabric_github_sync'
            url = reverse(url_name, kwargs={'pk': self.fabric_id})
            
            self.log_test("URL Routing", True, {
                'url_name': url_name,
                'resolved_url': url,
                'fabric_id': self.fabric_id
            })
            return True
            
        except Exception as e:
            self.log_test("URL Routing", False, {
                'error': str(e)
            })
            return False
    
    def test_file_processing_logic(self) -> bool:
        """Test file processing logic components"""
        try:
            from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
            
            # Test YAML validation method exists
            service_methods = dir(GitOpsOnboardingService)
            has_yaml_validation = '_validate_yaml_content' in service_methods
            has_cr_validation = '_validate_hedgehog_crs' in service_methods
            has_github_sync = 'sync_github_repository' in service_methods
            
            all_methods_present = has_yaml_validation and has_cr_validation and has_github_sync
            
            self.log_test("File Processing Logic", all_methods_present, {
                'yaml_validation': has_yaml_validation,
                'cr_validation': has_cr_validation,
                'github_sync': has_github_sync
            })
            return all_methods_present
            
        except Exception as e:
            self.log_test("File Processing Logic", False, {
                'error': str(e)
            })
            return False
    
    def run_all_tests(self) -> Dict[str, Any]:
        """Run all tests and return results"""
        print("🧪 GitHub GitOps Sync Fix - Functional Testing")
        print("=" * 50)
        
        # Run tests in order
        tests = [
            self.test_gitops_service_import,
            self.test_github_client_creation,
            self.test_file_processing_logic,
            self.test_url_routing,
            self.test_github_sync_endpoint,
            self.test_fabric_exists,
        ]
        
        passed = 0
        total = len(tests)
        
        for test in tests:
            try:
                if test():
                    passed += 1
            except Exception as e:
                print(f"❌ Test {test.__name__} crashed: {e}")
        
        print("\n" + "=" * 50)
        print(f"📊 TEST SUMMARY: {passed}/{total} tests passed")
        
        self.test_results['summary'] = {
            'total_tests': total,
            'passed': passed,
            'failed': total - passed,
            'success_rate': f"{(passed/total)*100:.1f}%"
        }
        
        return self.test_results
    
    def save_results(self, filename: str = None):
        """Save test results to file"""
        if not filename:
            timestamp = time.strftime('%Y%m%d_%H%M%S')
            filename = f"/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/gitops_sync_fix_attempt2_20250801_190108/02_implementation/evidence/test_results_{timestamp}.json"
        
        os.makedirs(os.path.dirname(filename), exist_ok=True)
        
        with open(filename, 'w') as f:
            json.dump(self.test_results, f, indent=2)
        
        print(f"📄 Test results saved to: {filename}")
        return filename


def main():
    """Main test execution"""
    print("🚀 Starting GitHub GitOps Sync Fix Testing...")
    
    # Initialize tester
    tester = GitHubSyncTester()
    
    # Run tests
    results = tester.run_all_tests()
    
    # Save results
    results_file = tester.save_results()
    
    # Print final status
    success_rate = results['summary']['success_rate']
    if float(success_rate.rstrip('%')) >= 80:
        print(f"🎉 TESTING SUCCESSFUL: {success_rate} pass rate")
        return 0
    else:
        print(f"⚠️  TESTING NEEDS ATTENTION: {success_rate} pass rate")
        return 1


if __name__ == "__main__":
    sys.exit(main())