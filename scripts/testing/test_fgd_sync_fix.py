#!/usr/bin/env python3
"""
Comprehensive Test Suite for FGD Sync Fix

This test validates that the FGD sync functionality now correctly:
1. Creates YAML files in GitHub when CRs are created in HNP
2. Updates YAML files in GitHub when CRs are modified in HNP  
3. Deletes YAML files from GitHub when CRs are deleted from HNP

CRITICAL: This test will verify against the actual GitHub repository
to ensure changes are really being pushed, not just claimed.
"""

import os
import sys
import django
import time
import json
import requests
from datetime import datetime
from pathlib import Path

# Setup Django environment
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

from django.utils import timezone
from netbox_hedgehog.models.fabric import HedgehogFabric
from netbox_hedgehog.models.vpc_api import VPC
from netbox_hedgehog.services.github_sync_service import GitHubSyncService


class FGDSyncTestSuite:
    """Test suite for FGD sync functionality"""
    
    def __init__(self):
        self.test_results = {
            'started_at': datetime.now().isoformat(),
            'tests_run': 0,
            'tests_passed': 0,
            'tests_failed': 0,
            'details': []
        }
        self.fabric = None
        self.github_service = None
        self.test_vpc = None
        
    def setup(self):
        """Setup test environment"""
        print("\n" + "="*80)
        print("FGD SYNC TEST SUITE - COMPREHENSIVE VALIDATION")
        print("="*80)
        
        # Get test fabric
        try:
            self.fabric = HedgehogFabric.objects.filter(
                git_repository_url__isnull=False
            ).first()
            
            if not self.fabric:
                print("ERROR: No fabric with GitHub repository configured")
                return False
                
            print(f"✓ Using fabric: {self.fabric.name}")
            print(f"  Repository: {self.fabric.git_repository_url}")
            
            # Initialize GitHub service
            self.github_service = GitHubSyncService(self.fabric)
            
            # Test connection
            conn_test = self.github_service.test_connection()
            if not conn_test['success']:
                print(f"ERROR: GitHub connection failed: {conn_test['error']}")
                return False
                
            print(f"✓ GitHub connection successful")
            print(f"  Repository: {conn_test.get('repo_name')}")
            print(f"  Permissions: {conn_test.get('permissions')}")
            
            return True
            
        except Exception as e:
            print(f"ERROR: Setup failed: {e}")
            return False
    
    def test_create_cr_syncs_to_github(self):
        """Test that creating a CR writes YAML to GitHub"""
        test_name = "CREATE CR → GitHub Sync"
        print(f"\n--- Test: {test_name} ---")
        
        try:
            # Create a test VPC
            vpc_name = f"test-vpc-{int(time.time())}"
            print(f"Creating VPC: {vpc_name}")
            
            self.test_vpc = VPC.objects.create(
                name=vpc_name,
                fabric=self.fabric,
                namespace='default',
                spec=json.dumps({
                    'subnets': ['10.0.0.0/24'],
                    'permit': [{'name': 'internet', 'to': '0.0.0.0/0'}]
                })
            )
            
            print(f"✓ Created VPC with ID: {self.test_vpc.id}")
            
            # Wait for async operations
            time.sleep(2)
            
            # Verify file exists in GitHub
            file_path = self.github_service._get_managed_file_path(self.test_vpc)
            print(f"Checking GitHub for file: {file_path}")
            
            github_file = self.github_service._get_file_from_github(file_path)
            
            if github_file:
                print(f"✓ File found in GitHub: {file_path}")
                print(f"  SHA: {github_file['sha']}")
                print(f"  Size: {github_file['size']} bytes")
                
                # Verify content
                import base64
                content = base64.b64decode(github_file['content']).decode('utf-8')
                if vpc_name in content:
                    print(f"✓ File content contains VPC name: {vpc_name}")
                    self.record_test_result(test_name, True, "CR creation synced to GitHub")
                    return True
                else:
                    print(f"✗ File content does not contain VPC name")
                    self.record_test_result(test_name, False, "File exists but content incorrect")
                    return False
            else:
                print(f"✗ File NOT found in GitHub")
                self.record_test_result(test_name, False, "File not created in GitHub")
                return False
                
        except Exception as e:
            print(f"✗ Test failed: {e}")
            self.record_test_result(test_name, False, str(e))
            return False
    
    def test_update_cr_syncs_to_github(self):
        """Test that updating a CR updates YAML in GitHub"""
        test_name = "UPDATE CR → GitHub Sync"
        print(f"\n--- Test: {test_name} ---")
        
        if not self.test_vpc:
            print("Skipping - no test VPC created")
            self.record_test_result(test_name, False, "Prerequisite test failed")
            return False
        
        try:
            # Update the VPC
            original_spec = self.test_vpc.spec
            new_spec = json.dumps({
                'subnets': ['10.0.0.0/24', '10.0.1.0/24'],  # Added subnet
                'permit': [{'name': 'internet', 'to': '0.0.0.0/0'}]
            })
            
            print(f"Updating VPC spec to add subnet")
            self.test_vpc.spec = new_spec
            self.test_vpc.save()
            
            print(f"✓ Updated VPC {self.test_vpc.name}")
            
            # Wait for async operations
            time.sleep(2)
            
            # Verify file was updated in GitHub
            file_path = self.github_service._get_managed_file_path(self.test_vpc)
            github_file = self.github_service._get_file_from_github(file_path)
            
            if github_file:
                # Check content for new subnet
                import base64
                content = base64.b64decode(github_file['content']).decode('utf-8')
                
                if '10.0.1.0/24' in content:
                    print(f"✓ File updated in GitHub with new subnet")
                    self.record_test_result(test_name, True, "CR update synced to GitHub")
                    return True
                else:
                    print(f"✗ File not updated with new subnet")
                    self.record_test_result(test_name, False, "File exists but not updated")
                    return False
            else:
                print(f"✗ File not found in GitHub after update")
                self.record_test_result(test_name, False, "File missing after update")
                return False
                
        except Exception as e:
            print(f"✗ Test failed: {e}")
            self.record_test_result(test_name, False, str(e))
            return False
    
    def test_delete_cr_removes_from_github(self):
        """Test that deleting a CR removes YAML from GitHub"""
        test_name = "DELETE CR → GitHub Removal"
        print(f"\n--- Test: {test_name} ---")
        
        if not self.test_vpc:
            print("Skipping - no test VPC created")
            self.record_test_result(test_name, False, "Prerequisite test failed")
            return False
        
        try:
            # Get file path before deletion
            file_path = self.github_service._get_managed_file_path(self.test_vpc)
            vpc_name = self.test_vpc.name
            
            # Delete the VPC
            print(f"Deleting VPC: {vpc_name}")
            self.test_vpc.delete()
            print(f"✓ Deleted VPC from database")
            
            # Wait for async operations
            time.sleep(2)
            
            # Verify file was removed from GitHub
            print(f"Checking if file was removed from GitHub: {file_path}")
            github_file = self.github_service._get_file_from_github(file_path)
            
            if github_file:
                print(f"✗ File still exists in GitHub after deletion")
                self.record_test_result(test_name, False, "File not removed from GitHub")
                return False
            else:
                print(f"✓ File successfully removed from GitHub")
                self.record_test_result(test_name, True, "CR deletion synced to GitHub")
                return True
                
        except Exception as e:
            print(f"✗ Test failed: {e}")
            self.record_test_result(test_name, False, str(e))
            return False
    
    def test_github_api_direct(self):
        """Test GitHub API directly to ensure connectivity"""
        test_name = "GitHub API Direct Test"
        print(f"\n--- Test: {test_name} ---")
        
        try:
            # Get repository info
            url = f"https://api.github.com/repos/{self.github_service.owner}/{self.github_service.repo}"
            headers = {'Authorization': f'token {self.github_service.github_token}'}
            
            response = requests.get(url, headers=headers)
            
            if response.status_code == 200:
                repo_data = response.json()
                print(f"✓ GitHub API working")
                print(f"  Repository: {repo_data['full_name']}")
                print(f"  Default branch: {repo_data['default_branch']}")
                print(f"  Private: {repo_data['private']}")
                self.record_test_result(test_name, True, "GitHub API accessible")
                return True
            else:
                print(f"✗ GitHub API returned {response.status_code}")
                self.record_test_result(test_name, False, f"API returned {response.status_code}")
                return False
                
        except Exception as e:
            print(f"✗ Test failed: {e}")
            self.record_test_result(test_name, False, str(e))
            return False
    
    def test_gitops_directory_structure(self):
        """Test that GitOps directory structure exists in GitHub"""
        test_name = "GitOps Directory Structure"
        print(f"\n--- Test: {test_name} ---")
        
        try:
            base_path = self.github_service._get_gitops_base_path()
            
            # Check for managed directory
            managed_path = f"{base_path}/managed"
            url = f"https://api.github.com/repos/{self.github_service.owner}/{self.github_service.repo}/contents/{managed_path}"
            headers = {'Authorization': f'token {self.github_service.github_token}'}
            
            response = requests.get(url, headers=headers)
            
            if response.status_code == 200:
                contents = response.json()
                subdirs = [item['name'] for item in contents if item['type'] == 'dir']
                
                print(f"✓ Managed directory exists: {managed_path}")
                print(f"  Subdirectories: {', '.join(subdirs)}")
                
                # Check for expected CRD directories
                expected_dirs = ['vpcs', 'switches', 'servers', 'connections']
                missing = [d for d in expected_dirs if d not in subdirs]
                
                if not missing:
                    print(f"✓ All expected CRD directories present")
                    self.record_test_result(test_name, True, "GitOps structure valid")
                    return True
                else:
                    print(f"⚠ Missing directories: {', '.join(missing)}")
                    self.record_test_result(test_name, True, f"Partial structure (missing: {missing})")
                    return True
            else:
                print(f"✗ Managed directory not found")
                self.record_test_result(test_name, False, "Managed directory missing")
                return False
                
        except Exception as e:
            print(f"✗ Test failed: {e}")
            self.record_test_result(test_name, False, str(e))
            return False
    
    def record_test_result(self, test_name, passed, details):
        """Record test result"""
        self.test_results['tests_run'] += 1
        if passed:
            self.test_results['tests_passed'] += 1
        else:
            self.test_results['tests_failed'] += 1
        
        self.test_results['details'].append({
            'test': test_name,
            'passed': passed,
            'details': details,
            'timestamp': datetime.now().isoformat()
        })
    
    def cleanup(self):
        """Cleanup test artifacts"""
        print("\n--- Cleanup ---")
        
        try:
            # Clean up any remaining test VPCs
            test_vpcs = VPC.objects.filter(
                fabric=self.fabric,
                name__startswith='test-vpc-'
            )
            
            for vpc in test_vpcs:
                print(f"Cleaning up: {vpc.name}")
                vpc.delete()
            
            print("✓ Cleanup completed")
            
        except Exception as e:
            print(f"⚠ Cleanup warning: {e}")
    
    def run(self):
        """Run all tests"""
        if not self.setup():
            print("\nERROR: Setup failed, cannot run tests")
            return False
        
        # Run tests in order
        tests = [
            self.test_github_api_direct,
            self.test_gitops_directory_structure,
            self.test_create_cr_syncs_to_github,
            self.test_update_cr_syncs_to_github,
            self.test_delete_cr_removes_from_github
        ]
        
        for test in tests:
            try:
                test()
            except Exception as e:
                print(f"\nERROR: Test crashed: {e}")
                self.record_test_result(test.__name__, False, f"Crashed: {e}")
        
        # Cleanup
        self.cleanup()
        
        # Print summary
        self.print_summary()
        
        # Save results
        self.save_results()
        
        return self.test_results['tests_failed'] == 0
    
    def print_summary(self):
        """Print test summary"""
        print("\n" + "="*80)
        print("TEST SUMMARY")
        print("="*80)
        
        total = self.test_results['tests_run']
        passed = self.test_results['tests_passed']
        failed = self.test_results['tests_failed']
        
        print(f"Tests Run:    {total}")
        print(f"Tests Passed: {passed} ({passed/total*100:.1f}%)" if total > 0 else "Tests Passed: 0")
        print(f"Tests Failed: {failed}")
        
        if failed > 0:
            print("\nFailed Tests:")
            for detail in self.test_results['details']:
                if not detail['passed']:
                    print(f"  ✗ {detail['test']}: {detail['details']}")
        
        if passed == total and total > 0:
            print("\n🎉 ALL TESTS PASSED! FGD Sync is working correctly!")
        elif passed > 0:
            print(f"\n⚠ PARTIAL SUCCESS: {passed}/{total} tests passed")
        else:
            print("\n❌ ALL TESTS FAILED - FGD Sync is not working")
    
    def save_results(self):
        """Save test results to file"""
        self.test_results['completed_at'] = datetime.now().isoformat()
        
        filename = f"fgd_sync_test_results_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json"
        
        with open(filename, 'w') as f:
            json.dump(self.test_results, f, indent=2)
        
        print(f"\nResults saved to: {filename}")


if __name__ == '__main__':
    test_suite = FGDSyncTestSuite()
    success = test_suite.run()
    sys.exit(0 if success else 1)