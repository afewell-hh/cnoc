#!/usr/bin/env python3
"""
FGD Post-Sync State Validation Test

This test validates that the GitHub FGD repository is in the expected POST-SYNC state:
- Raw directory contains only .gitkeep (all CR files moved/processed)
- Managed directory contains individual YAML files for each CR that was in raw/
- Total number of YAML files in managed/ equals number of CRs that were in raw/

Repository: https://github.com/afewell-hh/gitops-test-1
Path: gitops/hedgehog/fabric-1

This test is "functionally focused" - it validates the sync worked without requiring
exact knowledge of filenames or directory structures.
"""

import os
import requests
import base64
import json
import time
import yaml
from typing import Dict, List, Any, Tuple

class FGDPostSyncStateValidator:
    """Validates the functional post-sync state of the FGD repository"""
    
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
        
        # Expected managed subdirectories
        self.managed_subdirs = {
            "connections", "externalattachments", "externalpeerings", "externals",
            "ipv4namespaces", "servers", "switches", "switchgroups", 
            "vlannamespaces", "vpcattachments", "vpcpeerings", "vpcs"
        }
        
        self.test_results = []
        
        # Cache for expected CR counts (determined by analyzing pre-sync state)
        self.expected_cr_counts = None
        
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
        time.sleep(0.1)  # Gentle rate limiting
        response = requests.get(url, headers=self.headers)
        
        if response.status_code != 200:
            raise Exception(f"Failed to get {path}: {response.status_code} - {response.text}")
            
        return response.json()
    
    def get_file_content(self, path: str) -> str:
        """Get content of a file via GitHub API"""
        url = f"{self.api_base}/contents/{path}"
        time.sleep(0.1)  # Gentle rate limiting
        response = requests.get(url, headers=self.headers)
        
        if response.status_code != 200:
            raise Exception(f"Failed to get {path}: {response.status_code} - {response.text}")
            
        file_data = response.json()
        return base64.b64decode(file_data['content']).decode('utf-8')
    
    def analyze_presync_raw_directory(self) -> Tuple[int, Dict[str, int]]:
        """
        Analyze what SHOULD be the expected post-sync state by counting CRs in raw/ files.
        This determines how many YAML files we expect to see in managed/ after sync.
        """
        try:
            print("Analyzing pre-sync raw directory to determine expected post-sync state...")
            
            # Get raw directory contents
            raw_contents = self.get_directory_contents(f"{self.fgd_path}/raw")
            yaml_files = [item['name'] for item in raw_contents 
                         if item['name'].endswith('.yaml') and item['name'] != '.gitkeep']
            
            print(f"Found {len(yaml_files)} YAML files in raw/: {yaml_files}")
            
            total_crs = 0
            cr_counts_by_type = {}
            
            # Analyze each YAML file
            for yaml_file in yaml_files:
                print(f"  Analyzing {yaml_file}...")
                content = self.get_file_content(f"{self.fgd_path}/raw/{yaml_file}")
                
                # Parse YAML documents
                documents = list(yaml.safe_load_all(content))
                valid_crs = [doc for doc in documents if doc and isinstance(doc, dict) and 'kind' in doc]
                
                print(f"    Found {len(valid_crs)} CR records")
                
                for cr in valid_crs:
                    cr_kind = cr.get('kind', 'Unknown')
                    cr_counts_by_type[cr_kind] = cr_counts_by_type.get(cr_kind, 0) + 1
                    total_crs += 1
            
            print(f"Total CRs expected to be processed: {total_crs}")
            print(f"CR counts by type: {cr_counts_by_type}")
            
            return total_crs, cr_counts_by_type
            
        except Exception as e:
            raise Exception(f"Failed to analyze pre-sync raw directory: {e}")
    
    def test_raw_directory_empty(self):
        """Test that raw directory contains only .gitkeep after sync"""
        try:
            contents = self.get_directory_contents(f"{self.fgd_path}/raw")
            file_names = [item['name'] for item in contents]
            
            if file_names == ['.gitkeep']:
                self.log_result(
                    "Raw Directory Empty",
                    True,
                    "Contains only .gitkeep - all CR files processed"
                )
                return True
            else:
                remaining_files = [f for f in file_names if f != '.gitkeep']
                self.log_result(
                    "Raw Directory Empty",
                    False,
                    f"Still contains files: {remaining_files} (should only have .gitkeep)"
                )
                return False
                
        except Exception as e:
            self.log_result("Raw Directory Empty", False, f"Error: {str(e)}")
            return False
    
    def count_yaml_files_in_managed(self) -> int:
        """Count total YAML files across all managed subdirectories"""
        total_yaml_files = 0
        
        try:
            for subdir in self.managed_subdirs:
                try:
                    contents = self.get_directory_contents(f"{self.fgd_path}/managed/{subdir}")
                    yaml_files = [item['name'] for item in contents 
                                 if item['name'].endswith('.yaml') and item['name'] != '.gitkeep']
                    
                    if yaml_files:
                        print(f"    {subdir}/: {len(yaml_files)} files")
                        total_yaml_files += len(yaml_files)
                    
                except Exception as e:
                    print(f"    {subdir}/: Error accessing - {e}")
                    # Continue counting other directories
                    pass
            
            return total_yaml_files
            
        except Exception as e:
            raise Exception(f"Failed to count YAML files in managed/: {e}")
    
    def test_managed_directory_populated(self):
        """Test that managed directory contains expected number of YAML files"""
        try:
            if not self.expected_cr_counts:
                self.log_result(
                    "Managed Directory Populated",
                    False,
                    "Cannot test - pre-sync analysis not completed"
                )
                return False
            
            expected_total, expected_by_type = self.expected_cr_counts
            
            print(f"Counting YAML files in managed subdirectories...")
            actual_total = self.count_yaml_files_in_managed()
            
            if actual_total == expected_total:
                self.log_result(
                    "Managed Directory Populated",
                    True,
                    f"Contains {actual_total} YAML files (matches {expected_total} CRs from raw/)"
                )
                return True
            else:
                self.log_result(
                    "Managed Directory Populated", 
                    False,
                    f"Contains {actual_total} YAML files, expected {expected_total} (from raw/ CRs)"
                )
                return False
                
        except Exception as e:
            self.log_result("Managed Directory Populated", False, f"Error: {str(e)}")
            return False
    
    def test_sync_completeness(self):
        """Test overall sync completeness - combines raw empty + managed populated"""
        try:
            # Check raw is empty
            raw_contents = self.get_directory_contents(f"{self.fgd_path}/raw")
            raw_yaml_files = [item['name'] for item in raw_contents 
                             if item['name'].endswith('.yaml') and item['name'] != '.gitkeep']
            
            # Count managed files
            managed_yaml_count = self.count_yaml_files_in_managed()
            
            if not self.expected_cr_counts:
                self.log_result(
                    "Sync Completeness",
                    False,
                    "Cannot test - pre-sync analysis not completed"
                )
                return False
            
            expected_total, _ = self.expected_cr_counts
            
            # Success criteria: raw is empty AND managed has expected count
            raw_empty = len(raw_yaml_files) == 0
            managed_correct = managed_yaml_count == expected_total
            
            if raw_empty and managed_correct:
                self.log_result(
                    "Sync Completeness",
                    True,
                    f"✓ Raw directory empty, ✓ Managed has {managed_yaml_count}/{expected_total} files"
                )
                return True
            else:
                issues = []
                if not raw_empty:
                    issues.append(f"Raw still has {len(raw_yaml_files)} YAML files")
                if not managed_correct:
                    issues.append(f"Managed has {managed_yaml_count}/{expected_total} files")
                
                self.log_result(
                    "Sync Completeness",
                    False,
                    f"Issues: {', '.join(issues)}"
                )
                return False
                
        except Exception as e:
            self.log_result("Sync Completeness", False, f"Error: {str(e)}")
            return False
    
    def test_github_api_authenticated(self):
        """Test that GitHub API is working with authentication"""
        try:
            url = f"{self.api_base}"
            response = requests.get(url, headers=self.headers)
            
            if response.status_code == 200:
                # Check rate limit headers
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
                    f"API returned {response.status_code}: {response.text}"
                )
                return False
                
        except Exception as e:
            self.log_result("GitHub API Authentication", False, f"Error: {str(e)}")
            return False
    
    def run_validation(self):
        """Run all validation tests"""
        print(f"\n{'='*80}")
        print("FGD POST-SYNC STATE VALIDATION")
        print(f"Repository: {self.repo_owner}/{self.repo_name}")
        print(f"Path: {self.fgd_path}")
        print(f"{'='*80}")
        
        # Test API access first
        if not self.test_github_api_authenticated():
            print("❌ Cannot proceed - GitHub API authentication failed")
            return False
        
        # Analyze pre-sync state to determine expected post-sync state
        try:
            self.expected_cr_counts = self.analyze_presync_raw_directory()
        except Exception as e:
            print(f"❌ Cannot proceed - Failed to analyze pre-sync state: {e}")
            return False
        
        print(f"\n{'='*60}")
        print("RUNNING POST-SYNC VALIDATION TESTS")
        print(f"{'='*60}")
        
        # Run validation tests
        tests = [
            self.test_raw_directory_empty,
            self.test_managed_directory_populated,
            self.test_sync_completeness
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
            print("🎉 VALIDATION PASSED - Repository is in expected POST-SYNC state!")
            print("✅ FGD Sync process appears to have worked correctly!")
        else:
            print("❌ VALIDATION FAILED - Repository is NOT in expected POST-SYNC state")
            print("❌ FGD Sync process did not complete successfully")
            print("\nFailed tests:")
            for result in self.test_results:
                if not result['passed']:
                    print(f"  - {result['test']}: {result['details']}")
        
        return all_passed


if __name__ == '__main__':
    validator = FGDPostSyncStateValidator()
    success = validator.run_validation()
    exit(0 if success else 1)