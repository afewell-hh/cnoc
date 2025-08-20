#!/usr/bin/env python3
"""
FGD Post-Sync State Validation Test (Version 2 - MINIMAL & SAFE)

This test validates that the GitHub FGD repository is in the expected POST-SYNC state
using ONLY the unified fuzzy CR counting logic that we have fully validated.

Repository: https://github.com/afewell-hh/gitops-test-1
Path: gitops/hedgehog/fabric-1

CRITICAL: This test uses ONLY logic that has been proven to work correctly.
It makes NO assumptions about file names, directory structures, or exact content.
It only validates the minimal functional outcome of a successful sync.
"""

import os
from typing import Dict, List, Any
from fgd_cr_counter import count_fgd_crs

class FGDPostSyncStateValidatorV2:
    """
    Validates post-sync state using ONLY proven fuzzy CR counting logic.
    
    This is intentionally minimal to avoid untested logic that could mislead future agents.
    """
    
    def __init__(self):
        self.repo_owner = "afewell-hh"
        self.repo_name = "gitops-test-1"
        self.fgd_path = "gitops/hedgehog/fabric-1"
        
        # Load GitHub token from .env file (same as validated pre-sync test)
        self.github_token = self._load_github_token()
        
        self.test_results = []
        
    def _load_github_token(self) -> str:
        """Load GitHub token from .env file (same logic as pre-sync test)"""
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
        """Log test result (same as pre-sync test)"""
        self.test_results.append({
            'test': test_name,
            'passed': passed,
            'details': details
        })
        status = "✓ PASS" if passed else "✗ FAIL"
        print(f"{status}: {test_name} - {details}")
    
    def test_determine_expected_state(self):
        """
        Determine what post-sync state should look like by analyzing current state.
        This uses the same fuzzy CR counting logic that we've validated.
        """
        try:
            # Count CRs in raw directory (should be >0 in pre-sync, 0 in post-sync)
            raw_crs = count_fgd_crs(
                self.repo_owner, 
                self.repo_name, 
                self.fgd_path,
                self.github_token, 
                "raw"
            )
            
            # Count CRs in managed directory (should be 0 in pre-sync, >0 in post-sync)
            managed_crs = count_fgd_crs(
                self.repo_owner, 
                self.repo_name, 
                self.fgd_path,
                self.github_token, 
                "managed"
            )
            
            total_crs = raw_crs + managed_crs
            
            # Store expected state for other tests
            self.expected_total_crs = total_crs
            
            if total_crs > 0:
                self.log_result(
                    "Determine Expected State",
                    True,
                    f"Found {total_crs} total CRs ({raw_crs} in raw/, {managed_crs} in managed/)"
                )
                return True
            else:
                self.log_result(
                    "Determine Expected State",
                    False,
                    f"Found 0 total CRs - cannot determine expected state"
                )
                return False
                
        except Exception as e:
            self.log_result("Determine Expected State", False, f"Error: {str(e)}")
            return False
    
    def test_raw_directory_empty(self):
        """Test that raw/ directory has no CR records (using validated fuzzy logic)"""
        try:
            raw_crs = count_fgd_crs(
                self.repo_owner, 
                self.repo_name, 
                self.fgd_path,
                self.github_token, 
                "raw"
            )
            
            if raw_crs == 0:
                self.log_result(
                    "Raw Directory Empty",
                    True,
                    f"Contains 0 CR records (sync processed all files)"
                )
                return True
            else:
                self.log_result(
                    "Raw Directory Empty",
                    False,
                    f"Contains {raw_crs} CR records (should be 0 after sync)"
                )
                return False
                
        except Exception as e:
            self.log_result("Raw Directory Empty", False, f"Error: {str(e)}")
            return False
    
    def test_managed_directory_populated(self):
        """Test that managed/ directory has CR records (using validated fuzzy logic)"""
        try:
            if not hasattr(self, 'expected_total_crs'):
                self.log_result(
                    "Managed Directory Populated",
                    False,
                    "Cannot test - expected state not determined"
                )
                return False
            
            managed_crs = count_fgd_crs(
                self.repo_owner, 
                self.repo_name, 
                self.fgd_path,
                self.github_token, 
                "managed"
            )
            
            if managed_crs == self.expected_total_crs:
                self.log_result(
                    "Managed Directory Populated",
                    True,
                    f"Contains {managed_crs} CR records (matches expected {self.expected_total_crs})"
                )
                return True
            else:
                self.log_result(
                    "Managed Directory Populated",
                    False,
                    f"Contains {managed_crs} CR records, expected {self.expected_total_crs}"
                )
                return False
                
        except Exception as e:
            self.log_result("Managed Directory Populated", False, f"Error: {str(e)}")
            return False
    
    def test_sync_completeness(self):
        """Test that sync moved all CRs from raw/ to managed/ (using validated fuzzy logic)"""
        try:
            if not hasattr(self, 'expected_total_crs'):
                self.log_result(
                    "Sync Completeness",
                    False,
                    "Cannot test - expected state not determined"
                )
                return False
            
            # Count CRs in both directories using validated logic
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
            
            total_current = raw_crs + managed_crs
            
            # Success criteria: raw empty, managed has all CRs, total unchanged
            raw_empty = (raw_crs == 0)
            managed_complete = (managed_crs == self.expected_total_crs)
            total_preserved = (total_current == self.expected_total_crs)
            
            if raw_empty and managed_complete and total_preserved:
                self.log_result(
                    "Sync Completeness",
                    True,
                    f"✓ Raw: 0 CRs, ✓ Managed: {managed_crs} CRs, ✓ Total: {total_current}/{self.expected_total_crs}"
                )
                return True
            else:
                issues = []
                if not raw_empty:
                    issues.append(f"Raw still has {raw_crs} CRs")
                if not managed_complete:
                    issues.append(f"Managed has {managed_crs}/{self.expected_total_crs} CRs")
                if not total_preserved:
                    issues.append(f"Total CRs changed {total_current}/{self.expected_total_crs}")
                
                self.log_result(
                    "Sync Completeness",
                    False,
                    f"Issues: {', '.join(issues)}"
                )
                return False
                
        except Exception as e:
            self.log_result("Sync Completeness", False, f"Error: {str(e)}")
            return False
    
    def run_validation(self):
        """Run minimal post-sync validation using only proven logic"""
        print(f"\n{'='*80}")
        print("FGD POST-SYNC STATE VALIDATION (V2 - MINIMAL & SAFE)")
        print(f"Repository: {self.repo_owner}/{self.repo_name}")
        print(f"Path: {self.fgd_path}")
        print(f"Uses ONLY validated fuzzy CR counting logic")
        print(f"{'='*80}")
        
        print(f"\n{'='*60}")
        print("DETERMINING EXPECTED POST-SYNC STATE")
        print(f"{'='*60}")
        
        # First determine what we expect to see after sync
        if not self.test_determine_expected_state():
            print("❌ Cannot proceed - unable to determine expected state")
            return False
        
        print(f"\n{'='*60}")
        print("RUNNING POST-SYNC VALIDATION TESTS")
        print(f"{'='*60}")
        
        # Run minimal validation tests using only proven logic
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
        
        print(f"\n{'='*80}")
        print("IMPORTANT: This test uses ONLY logic validated in pre-sync test")
        print("It provides evidence of sync progress, not comprehensive validation")
        print(f"{'='*80}")
        
        return all_passed


if __name__ == '__main__':
    validator = FGDPostSyncStateValidatorV2()
    success = validator.run_validation()
    exit(0 if success else 1)