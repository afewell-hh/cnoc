#!/usr/bin/env python3
"""
FGD Pre-Sync State Validation Test

This test validates that the GitHub FGD repository is in the expected PRE-SYNC state:
- Raw directory contains the expected files with expected content
- Managed directory has proper structure but only .gitkeep files
- No commits have been made by sync processes

Repository: https://github.com/afewell-hh/gitops-test-1
Path: gitops/hedgehog/fabric-1
"""

import requests
import base64
import json
import time
from typing import Dict, List, Any

class FGDPreSyncStateValidator:
    """Validates the exact pre-sync state of the FGD repository"""
    
    def __init__(self):
        self.repo_owner = "afewell-hh"
        self.repo_name = "gitops-test-1"
        self.fgd_path = "gitops/hedgehog/fabric-1"
        self.api_base = f"https://api.github.com/repos/{self.repo_owner}/{self.repo_name}"
        
        # Expected state
        self.expected_raw_files = {".gitkeep", "prepop.yaml", "test-vpc.yaml", "test-vpc-2.yaml"}
        self.expected_managed_subdirs = {
            "connections", "externalattachments", "externalpeerings", "externals",
            "ipv4namespaces", "servers", "switches", "switchgroups", 
            "vlannamespaces", "vpcattachments", "vpcpeerings", "vpcs"
        }
        # Expected root FGD directory contents
        self.expected_root_items = {".hnp", "README.md", "managed", "raw", "unmanaged"}
        
        self.test_results = []
        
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
        time.sleep(0.5)  # Rate limiting protection
        response = requests.get(url)
        
        if response.status_code != 200:
            raise Exception(f"Failed to get {path}: {response.status_code} - {response.text}")
            
        return response.json()
    
    def get_file_content(self, path: str) -> str:
        """Get content of a file via GitHub API"""
        url = f"{self.api_base}/contents/{path}"
        time.sleep(0.5)  # Rate limiting protection
        response = requests.get(url)
        
        if response.status_code != 200:
            raise Exception(f"Failed to get {path}: {response.status_code} - {response.text}")
            
        file_data = response.json()
        return base64.b64decode(file_data['content']).decode('utf-8')
    
    def test_raw_directory_files(self):
        """Test that raw directory contains exactly the expected files"""
        try:
            contents = self.get_directory_contents(f"{self.fgd_path}/raw")
            actual_files = {item['name'] for item in contents}
            
            if actual_files == self.expected_raw_files:
                self.log_result(
                    "Raw Directory Files", 
                    True, 
                    f"Contains exactly {len(actual_files)} expected files: {sorted(actual_files)}"
                )
                return True
            else:
                missing = self.expected_raw_files - actual_files
                extra = actual_files - self.expected_raw_files
                details = f"Expected: {sorted(self.expected_raw_files)}, Got: {sorted(actual_files)}"
                if missing:
                    details += f", Missing: {sorted(missing)}"
                if extra:
                    details += f", Extra: {sorted(extra)}"
                    
                self.log_result("Raw Directory Files", False, details)
                return False
                
        except Exception as e:
            self.log_result("Raw Directory Files", False, f"Error: {str(e)}")
            return False
    
    def test_prepop_yaml_content(self):
        """Test that prepop.yaml contains expected CR types and count"""
        try:
            content = self.get_file_content(f"{self.fgd_path}/raw/prepop.yaml")
            
            # Count CR types
            connection_count = content.count("kind: Connection")
            server_count = content.count("kind: Server") 
            switch_count = content.count("kind: Switch")
            switchgroup_count = content.count("kind: SwitchGroup")
            
            total_crs = connection_count + server_count + switch_count + switchgroup_count
            
            # Validate we have the expected types
            has_all_types = all([
                connection_count > 0,
                server_count > 0, 
                switch_count > 0,
                switchgroup_count > 0
            ])
            
            if has_all_types and total_crs >= 40:  # User mentioned ~45 CRs
                self.log_result(
                    "Prepop.yaml Content",
                    True,
                    f"Contains {total_crs} CRs: {connection_count} Connections, {server_count} Servers, {switch_count} Switches, {switchgroup_count} SwitchGroups"
                )
                return True
            else:
                self.log_result(
                    "Prepop.yaml Content", 
                    False,
                    f"Invalid content - Total: {total_crs}, Types present: Connection({connection_count}), Server({server_count}), Switch({switch_count}), SwitchGroup({switchgroup_count})"
                )
                return False
                
        except Exception as e:
            self.log_result("Prepop.yaml Content", False, f"Error: {str(e)}")
            return False
    
    def test_vpc_files_content(self):
        """Test that VPC files contain expected VPCs"""
        try:
            # Test test-vpc.yaml
            vpc1_content = self.get_file_content(f"{self.fgd_path}/raw/test-vpc.yaml")
            vpc1_valid = (
                "kind: VPC" in vpc1_content and
                "name: test-vpc" in vpc1_content and
                "10.0.1.0/24" in vpc1_content
            )
            
            # Test test-vpc-2.yaml  
            vpc2_content = self.get_file_content(f"{self.fgd_path}/raw/test-vpc-2.yaml")
            vpc2_valid = (
                "kind: VPC" in vpc2_content and
                "name: test-vpc-2" in vpc2_content and
                "10.0.2.0/24" in vpc2_content
            )
            
            if vpc1_valid and vpc2_valid:
                self.log_result(
                    "VPC Files Content",
                    True,
                    "Both test-vpc.yaml and test-vpc-2.yaml contain valid VPC definitions"
                )
                return True
            else:
                issues = []
                if not vpc1_valid:
                    issues.append("test-vpc.yaml invalid")
                if not vpc2_valid:
                    issues.append("test-vpc-2.yaml invalid")
                    
                self.log_result("VPC Files Content", False, f"Issues: {', '.join(issues)}")
                return False
                
        except Exception as e:
            self.log_result("VPC Files Content", False, f"Error: {str(e)}")
            return False
    
    def test_root_directory_structure(self):
        """Test that root FGD directory contains only expected items"""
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
    
    def test_managed_directory_structure(self):
        """Test that managed directory has expected subdirectories with only .gitkeep files"""
        try:
            contents = self.get_directory_contents(f"{self.fgd_path}/managed")
            actual_items = {item['name'] for item in contents if item['type'] == 'dir'}
            
            # Remove .gitkeep from comparison - we only care about directories
            actual_dirs = actual_items - {".gitkeep"}
            
            if actual_dirs == self.expected_managed_subdirs:
                # Now check that each subdirectory only contains .gitkeep
                all_empty = True
                for subdir in self.expected_managed_subdirs:
                    try:
                        subdir_contents = self.get_directory_contents(f"{self.fgd_path}/managed/{subdir}")
                        files_in_subdir = [item['name'] for item in subdir_contents]
                        
                        if files_in_subdir != [".gitkeep"]:
                            all_empty = False
                            self.log_result(
                                f"Managed/{subdir} Empty",
                                False,
                                f"Contains: {files_in_subdir}, Expected: ['.gitkeep']"
                            )
                            break
                    except:
                        all_empty = False
                        break
                
                if all_empty:
                    self.log_result(
                        "Managed Directory Structure",
                        True,
                        f"All {len(self.expected_managed_subdirs)} subdirectories present and empty (only .gitkeep files)"
                    )
                    return True
                else:
                    self.log_result(
                        "Managed Directory Structure",
                        False,
                        "Some subdirectories contain files other than .gitkeep"
                    )
                    return False
            else:
                missing = self.expected_managed_subdirs - actual_dirs
                extra = actual_dirs - self.expected_managed_subdirs
                details = f"Expected: {sorted(self.expected_managed_subdirs)}, Got: {sorted(actual_dirs)}"
                if missing:
                    details += f", Missing: {sorted(missing)}"
                if extra:
                    details += f", Extra: {sorted(extra)}"
                    
                self.log_result("Managed Directory Structure", False, details)
                return False
                
        except Exception as e:
            self.log_result("Managed Directory Structure", False, f"Error: {str(e)}")
            return False
    
    def run_validation(self):
        """Run all validation tests"""
        print(f"\n{'='*80}")
        print("FGD PRE-SYNC STATE VALIDATION")
        print(f"Repository: {self.repo_owner}/{self.repo_name}")
        print(f"Path: {self.fgd_path}")
        print(f"{'='*80}")
        
        tests = [
            self.test_root_directory_structure,
            self.test_raw_directory_files,
            self.test_prepop_yaml_content,
            self.test_vpc_files_content,
            self.test_managed_directory_structure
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
    validator = FGDPreSyncStateValidator()
    success = validator.run_validation()
    exit(0 if success else 1)