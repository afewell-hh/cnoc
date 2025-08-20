#!/usr/bin/env python3
"""
FGD Pre-Sync State Validation Test (Version 2)

This test validates that the GitHub FGD repository is in the expected PRE-SYNC state
using the unified fuzzy CR counting logic that we can fully validate.

Repository: https://github.com/afewell-hh/gitops-test-1
Path: gitops/hedgehog/fabric-1

IMPORTANT: This test uses ONLY logic that has been validated to work correctly.
"""

import os
import requests
import time
from typing import Dict, List, Any
from fgd_cr_counter import count_fgd_crs

class FGDPreSyncStateValidatorV2:
    """Validates the exact pre-sync state of the FGD repository using fuzzy logic"""
    
    def __init__(self):
        self.repo_owner = "afewell-hh"
        self.repo_name = "gitops-test-1"
        self.fgd_path = "gitops/hedgehog/fabric-1"
        self.api_base = f"https://api.github.com/repos/{self.repo_owner}/{self.repo_name}"
        
        # Load GitHub token from .env file
        self.github_token = self._load_github_token()
        self.headers = {
            'Authorization': f'token {self.github_token}',
            'Accept': 'application/vnd.github.v3+json'
        }
        
        # Expected state for pre-sync
        self.expected_root_items = {".hnp", "README.md", "managed", "raw", "unmanaged"}
        self.expected_managed_subdirs = {
            "connections", "externalattachments", "externalpeerings", "externals",
            "ipv4namespaces", "servers", "switches", "switchgroups", 
            "vlannamespaces", "vpcattachments", "vpcpeerings", "vpcs"
        }
        
        self.test_results = []
        
    def _load_github_token(self) -> str:
        """Load GitHub token from .env file"""
        env_path = "/home/ubuntu/cc/hedgehog-netbox-plugin/.env"
        try:
            with open(env_path, 'r') as f:
                for line in f:
                    if line.startswith('GITHUB_TOKEN='):
                        return line.split('=', 1)[1].strip().strip('"')
            raise Exception("GITHUB_TOKEN not found in .env file")
        except Exception as e:
            raise Exception(f"Failed to load GitHub token: {e}")
        
    def log_result(self, test_name: str, passed: bool, details: str):
        """Log test result"""
        self.test_results.append({
            'test': test_name,
            'passed': passed,
            'details': details
        })
        status = "✓ PASS" if passed else "✗ FAIL"
        print(f"{status}: {test_name} - {details}")
    
    def get_directory_contents(self, path: str) -> List[Dict]:
        """Get contents of a directory via GitHub API"""
        url = f"{self.api_base}/contents/{path}"
        time.sleep(0.1)  # Rate limiting
        response = requests.get(url, headers=self.headers)
        
        if response.status_code != 200:
            raise Exception(f"Failed to get {path}: {response.status_code}")
            
        return response.json()
    
    def test_github_api_authenticated(self):
        """Test that GitHub API is working with authentication"""
        try:
            url = f"{self.api_base}"
            response = requests.get(url, headers=self.headers)
            
            if response.status_code == 200:
                remaining = response.headers.get('X-RateLimit-Remaining', 'unknown')
                limit = response.headers.get('X-RateLimit-Limit', 'unknown')
                
                self.log_result(
                    "GitHub API Authentication",
                    True,
                    f"Authenticated successfully (Rate limit: {remaining}/{limit})"
                )
                return True
            else:
                self.log_result(
                    "GitHub API Authentication",
                    False,
                    f"API returned {response.status_code}"
                )
                return False
                
        except Exception as e:
            self.log_result("GitHub API Authentication", False, f"Error: {str(e)}")
            return False
    
    def test_root_directory_structure(self):
        """Test that root FGD directory contains exactly expected items"""
        try:
            contents = self.get_directory_contents(self.fgd_path)
            actual_items = {item['name'] for item in contents}
            
            if actual_items == self.expected_root_items:
                self.log_result(
                    "Root Directory Structure",
                    True,
                    f"Contains exactly {len(actual_items)} expected items: {sorted(actual_items)}"
                )
                return True
            else:
                missing = self.expected_root_items - actual_items
                extra = actual_items - self.expected_root_items
                details = f"Expected: {sorted(self.expected_root_items)}, Got: {sorted(actual_items)}"
                if missing:
                    details += f", Missing: {sorted(missing)}"
                if extra:
                    details += f", Extra: {sorted(extra)}"
                    
                self.log_result("Root Directory Structure", False, details)
                return False
                
        except Exception as e:
            self.log_result("Root Directory Structure", False, f"Error: {str(e)}")
            return False
    
    def test_managed_directory_empty(self):
        """Test that managed directory has expected structure but no CR files"""
        try:
            # Check managed directory structure
            contents = self.get_directory_contents(f"{self.fgd_path}/managed")
            actual_dirs = {item['name'] for item in contents if item['type'] == 'dir'}
            
            if actual_dirs != self.expected_managed_subdirs:
                missing = self.expected_managed_subdirs - actual_dirs
                extra = actual_dirs - self.expected_managed_subdirs
                details = f"Wrong subdirectories. Expected: {sorted(self.expected_managed_subdirs)}, Got: {sorted(actual_dirs)}"
                if missing:
                    details += f", Missing: {sorted(missing)}"
                if extra:
                    details += f", Extra: {sorted(extra)}"
                    
                self.log_result("Managed Directory Structure", False, details)
                return False
            
            # Use fuzzy CR counter to verify managed/ is empty
            managed_crs = count_fgd_crs(
                self.repo_owner, 
                self.repo_name, 
                self.fgd_path,
                self.github_token, 
                "managed"
            )
            
            if managed_crs == 0:
                self.log_result(
                    "Managed Directory Empty",
                    True,
                    f"Has correct structure ({len(self.expected_managed_subdirs)} subdirs) and 0 CR records"
                )
                return True
            else:
                self.log_result(
                    "Managed Directory Empty",
                    False,
                    f"Contains {managed_crs} CR records (should be 0 in pre-sync state)"
                )
                return False
                
        except Exception as e:
            self.log_result("Managed Directory Empty", False, f"Error: {str(e)}")
            return False
    
    def test_raw_directory_populated(self):
        """Test that raw directory contains CR records (using fuzzy logic)"""
        try:
            # Use fuzzy CR counter to count CRs in raw/
            raw_crs = count_fgd_crs(
                self.repo_owner, 
                self.repo_name, 
                self.fgd_path,
                self.github_token, 
                "raw"
            )
            
            # In pre-sync state, raw/ should have CRs
            if raw_crs > 0:
                self.log_result(
                    "Raw Directory Populated",
                    True,
                    f"Contains {raw_crs} CR records (ready for sync)"
                )
                return True
            else:
                self.log_result(
                    "Raw Directory Populated",
                    False,
                    f"Contains {raw_crs} CR records (should have >0 in pre-sync state)"
                )
                return False
                
        except Exception as e:
            self.log_result("Raw Directory Populated", False, f"Error: {str(e)}")
            return False
    
    def test_presync_state_summary(self):
        """Test overall pre-sync state using fuzzy logic"""
        try:
            # Count CRs in both directories
            raw_crs = count_fgd_crs(
                self.repo_owner, 
                self.repo_name, 
                self.fgd_path,
                self.github_token, 
                "raw"
            )
            
            managed_crs = count_fgd_crs(
                self.repo_owner, 
                self.repo_name, 
                self.fgd_path,
                self.github_token, 
                "managed"
            )
            
            # Pre-sync criteria: raw has CRs, managed is empty
            raw_populated = raw_crs > 0
            managed_empty = managed_crs == 0
            
            if raw_populated and managed_empty:
                self.log_result(
                    "Pre-Sync State Summary",
                    True,
                    f"✓ Raw: {raw_crs} CRs, ✓ Managed: {managed_crs} CRs (valid pre-sync state)"
                )
                return True
            else:
                issues = []
                if not raw_populated:
                    issues.append(f"Raw has {raw_crs} CRs (should have >0)")
                if not managed_empty:
                    issues.append(f"Managed has {managed_crs} CRs (should have 0)")
                
                self.log_result(
                    "Pre-Sync State Summary",
                    False,
                    f"Issues: {', '.join(issues)}"
                )
                return False
                
        except Exception as e:
            self.log_result("Pre-Sync State Summary", False, f"Error: {str(e)}")
            return False
    
    def run_validation(self):
        """Run all validation tests"""
        print(f"\n{'='*80}")
        print("FGD PRE-SYNC STATE VALIDATION (V2 - FUZZY LOGIC)")
        print(f"Repository: {self.repo_owner}/{self.repo_name}")
        print(f"Path: {self.fgd_path}")
        print(f"{'='*80}")
        
        # Test API access first
        if not self.test_github_api_authenticated():
            print("❌ Cannot proceed - GitHub API authentication failed")
            return False
        
        print(f"\n{'='*60}")
        print("RUNNING PRE-SYNC VALIDATION TESTS")
        print(f"{'='*60}")
        
        # Run validation tests
        tests = [
            self.test_root_directory_structure,
            self.test_managed_directory_empty,
            self.test_raw_directory_populated,
            self.test_presync_state_summary
        ]
        
        all_passed = True
        for test in tests:
            try:
                if not test():
                    all_passed = False
            except Exception as e:
                self.log_result(test.__name__, False, f"Test crashed: {str(e)}")
                all_passed = False
        
        # Summary
        print(f"\n{'='*80}")
        print("VALIDATION SUMMARY")
        print(f"{'='*80}")
        
        passed_count = sum(1 for result in self.test_results if result['passed'])
        total_count = len(self.test_results)
        
        print(f"Tests Passed: {passed_count}/{total_count}")
        
        if all_passed:
            print("🎉 VALIDATION PASSED - Repository is in expected PRE-SYNC state!")
        else:
            print("❌ VALIDATION FAILED - Repository is NOT in expected PRE-SYNC state")
            print("\nFailed tests:")
            for result in self.test_results:
                if not result['passed']:
                    print(f"  - {result['test']}: {result['details']}")
        
        return all_passed


if __name__ == '__main__':
    validator = FGDPreSyncStateValidatorV2()
    success = validator.run_validation()
    exit(0 if success else 1)