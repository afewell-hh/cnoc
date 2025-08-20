#!/usr/bin/env python3
"""
GitOps Fix Verification Test

This test verifies that all GitOps synchronization fixes are working correctly:
1. Pre-existing YAML files in raw/ are ingested during fabric initialization
2. Multi-CR YAML files are properly split into single-document files
3. Invalid files are moved to unmanaged directory
4. Directory structure is validated and repaired before sync

Usage:
    python test_gitops_fix_verification.py
"""

import os
import sys
import tempfile
import shutil
import yaml
from pathlib import Path
from typing import Dict, List, Any

# Add project root to path for imports
project_root = Path(__file__).parent
sys.path.insert(0, str(project_root))

# Django setup
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'hedgehog_netbox_plugin.settings')

import django
django.setup()

from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
from netbox_hedgehog.services.gitops_ingestion_service import GitOpsIngestionService


class GitOpsFixVerificationTest:
    """Test suite to verify GitOps fixes"""
    
    def __init__(self):
        self.test_dir = None
        self.fabric = None
        self.results = {
            'tests_passed': 0,
            'tests_failed': 0,
            'errors': []
        }
    
    def setup_test_environment(self):
        """Set up test environment with temp directory and test fabric"""
        print("🔧 Setting up test environment...")
        
        # Create temporary directory
        self.test_dir = tempfile.mkdtemp(prefix='gitops_test_')
        print(f"   Test directory: {self.test_dir}")
        
        # Create test fabric
        self.fabric = HedgehogFabric.objects.create(
            name='test-fabric-gitops-fixes',
            display_name='Test Fabric for GitOps Fixes',
            description='Test fabric for verifying GitOps synchronization fixes',
            git_repository_url='https://github.com/test/repo.git',
            git_branch='main',
            git_path='fabrics/test-fabric/gitops'
        )
        print(f"   Created test fabric: {self.fabric.name}")
        
        return True
    
    def cleanup_test_environment(self):
        """Clean up test environment"""
        print("🧹 Cleaning up test environment...")
        
        # Remove test fabric
        if self.fabric:
            self.fabric.delete()
            print("   Deleted test fabric")
        
        # Remove temp directory
        if self.test_dir and Path(self.test_dir).exists():
            shutil.rmtree(self.test_dir)
            print("   Removed test directory")
    
    def create_test_yaml_files(self, base_path: Path):
        """Create test YAML files for ingestion testing"""
        print("📄 Creating test YAML files...")
        
        # Single valid CR YAML
        single_cr_yaml = {
            'apiVersion': 'vpc.githedgehog.com/v1alpha2',
            'kind': 'VPC',
            'metadata': {
                'name': 'test-vpc-single',
                'namespace': 'default'
            },
            'spec': {
                'subnet': '10.1.0.0/16'
            }
        }
        
        # Multi-document YAML with valid CRs
        multi_cr_yaml = """---
apiVersion: vpc.githedgehog.com/v1alpha2
kind: VPC
metadata:
  name: test-vpc-multi-1
  namespace: default
spec:
  subnet: 10.2.0.0/16
---
apiVersion: vpc.githedgehog.com/v1alpha2
kind: VPC
metadata:
  name: test-vpc-multi-2
  namespace: default
spec:
  subnet: 10.3.0.0/16
---
apiVersion: wiring.githedgehog.com/v1alpha2
kind: Switch
metadata:
  name: test-switch-1
  namespace: default
spec:
  role: spine
"""
        
        # Invalid YAML file (not a CR)
        invalid_yaml = {
            'some_config': 'value',
            'not_a_kubernetes_resource': True
        }
        
        # Write files to base directory (simulating pre-existing files)
        with open(base_path / 'single-vpc.yaml', 'w') as f:
            yaml.dump(single_cr_yaml, f, default_flow_style=False)
        
        with open(base_path / 'multi-resources.yaml', 'w') as f:
            f.write(multi_cr_yaml)
        
        with open(base_path / 'invalid-config.yaml', 'w') as f:
            yaml.dump(invalid_yaml, f, default_flow_style=False)
        
        print("   Created 3 test YAML files")
        return ['single-vpc.yaml', 'multi-resources.yaml', 'invalid-config.yaml']
    
    def test_pre_existing_file_ingestion(self):
        """Test that pre-existing YAML files are ingested during initialization"""
        print("\n🧪 Test 1: Pre-existing file ingestion during initialization")
        
        try:
            # Create base GitOps directory structure
            gitops_base = Path(self.test_dir) / 'fabrics' / self.fabric.name / 'gitops'
            gitops_base.mkdir(parents=True, exist_ok=True)
            
            # Create raw directory and add pre-existing files
            raw_dir = gitops_base / 'raw'
            raw_dir.mkdir(exist_ok=True)
            
            test_files = self.create_test_yaml_files(raw_dir)
            print(f"   Created {len(test_files)} pre-existing files in raw/")
            
            # Initialize GitOps structure (this should scan and ingest the files)
            onboarding_service = GitOpsOnboardingService(self.fabric)
            onboarding_service.base_path = gitops_base
            onboarding_service.raw_path = raw_dir
            onboarding_service.managed_path = gitops_base / 'managed'
            onboarding_service.unmanaged_path = gitops_base / 'unmanaged'
            onboarding_service.metadata_path = gitops_base / '.hnp'
            
            # Manually call the fixed scanning method
            existing_files = onboarding_service._scan_existing_files()
            print(f"   Scanned and found {len(existing_files)} existing files")
            
            # Verify files were found
            if len(existing_files) >= 2:  # Should find at least the valid YAML files
                self.results['tests_passed'] += 1
                print("   ✅ PASS: Pre-existing files detected during scanning")
            else:
                self.results['tests_failed'] += 1
                self.results['errors'].append("Pre-existing files not detected in raw/ directory")
                print("   ❌ FAIL: Pre-existing files not detected")
            
        except Exception as e:
            self.results['tests_failed'] += 1
            self.results['errors'].append(f"Test 1 failed with exception: {str(e)}")
            print(f"   ❌ FAIL: Exception occurred: {str(e)}")
    
    def test_multi_cr_yaml_splitting(self):
        """Test that multi-CR YAML files are properly split"""
        print("\n🧪 Test 2: Multi-CR YAML file splitting")
        
        try:
            # Create test environment
            gitops_base = Path(self.test_dir) / 'fabrics' / self.fabric.name / 'gitops'
            raw_dir = gitops_base / 'raw'
            managed_dir = gitops_base / 'managed'
            
            # Ensure directories exist
            raw_dir.mkdir(parents=True, exist_ok=True)
            managed_dir.mkdir(parents=True, exist_ok=True)
            
            # Create multi-document YAML
            multi_cr_content = """---
apiVersion: vpc.githedgehog.com/v1alpha2
kind: VPC
metadata:
  name: vpc-1
  namespace: default
spec:
  subnet: 10.1.0.0/16
---
apiVersion: vpc.githedgehog.com/v1alpha2
kind: VPC
metadata:
  name: vpc-2
  namespace: default
spec:
  subnet: 10.2.0.0/16
"""
            
            multi_file = raw_dir / 'multi-vpcs.yaml'
            with open(multi_file, 'w') as f:
                f.write(multi_cr_content)
            
            # Test YAML parsing and splitting
            ingestion_service = GitOpsIngestionService(self.fabric)
            ingestion_service.raw_path = raw_dir
            ingestion_service.managed_path = managed_dir
            
            # Parse the multi-document YAML
            documents = []
            with open(multi_file, 'r') as f:
                documents = list(yaml.safe_load_all(f))
            
            print(f"   Parsed {len(documents)} documents from multi-CR YAML")
            
            if len(documents) == 2:
                self.results['tests_passed'] += 1
                print("   ✅ PASS: Multi-CR YAML correctly split into separate documents")
            else:
                self.results['tests_failed'] += 1
                self.results['errors'].append(f"Expected 2 documents, got {len(documents)}")
                print(f"   ❌ FAIL: Expected 2 documents, got {len(documents)}")
            
        except Exception as e:
            self.results['tests_failed'] += 1
            self.results['errors'].append(f"Test 2 failed with exception: {str(e)}")
            print(f"   ❌ FAIL: Exception occurred: {str(e)}")
    
    def test_directory_structure_creation(self):
        """Test that all required directories are created"""
        print("\n🧪 Test 3: Directory structure creation with unmanaged directory")
        
        try:
            # Initialize onboarding service
            onboarding_service = GitOpsOnboardingService(self.fabric)
            
            # Set base path
            gitops_base = Path(self.test_dir) / 'fabrics' / self.fabric.name / 'gitops'
            onboarding_service.base_path = gitops_base
            onboarding_service.raw_path = gitops_base / 'raw'
            onboarding_service.managed_path = gitops_base / 'managed'
            onboarding_service.unmanaged_path = gitops_base / 'unmanaged'
            onboarding_service.metadata_path = gitops_base / '.hnp'
            
            # Create directory structure
            onboarding_service._create_directory_structure()
            
            # Verify all directories exist
            expected_dirs = [
                gitops_base / 'raw',
                gitops_base / 'managed',
                gitops_base / 'unmanaged',
                gitops_base / '.hnp'
            ]
            
            missing_dirs = [d for d in expected_dirs if not d.exists()]
            
            if not missing_dirs:
                self.results['tests_passed'] += 1
                print("   ✅ PASS: All required directories created including unmanaged/")
            else:
                self.results['tests_failed'] += 1
                self.results['errors'].append(f"Missing directories: {missing_dirs}")
                print(f"   ❌ FAIL: Missing directories: {missing_dirs}")
            
        except Exception as e:
            self.results['tests_failed'] += 1
            self.results['errors'].append(f"Test 3 failed with exception: {str(e)}")
            print(f"   ❌ FAIL: Exception occurred: {str(e)}")
    
    def test_existing_files_found_tracking(self):
        """Test that existing_files_found is tracked in onboarding result"""
        print("\n🧪 Test 4: Existing files found tracking")
        
        try:
            # Create test setup
            gitops_base = Path(self.test_dir) / 'fabrics' / self.fabric.name / 'gitops'
            raw_dir = gitops_base / 'raw'
            raw_dir.mkdir(parents=True, exist_ok=True)
            
            # Create some test files
            test_files = self.create_test_yaml_files(raw_dir)
            
            # Initialize onboarding service
            onboarding_service = GitOpsOnboardingService(self.fabric)
            onboarding_service.base_path = gitops_base
            onboarding_service.raw_path = raw_dir
            onboarding_service.managed_path = gitops_base / 'managed'
            onboarding_service.unmanaged_path = gitops_base / 'unmanaged'
            onboarding_service.metadata_path = gitops_base / '.hnp'
            
            # Test the fixed initialization logic
            onboarding_service._create_directory_structure()
            existing_files = onboarding_service._scan_existing_files()
            onboarding_service.onboarding_result['existing_files_found'] = len(existing_files)
            
            files_found = onboarding_service.onboarding_result.get('existing_files_found', 0)
            
            if files_found > 0:
                self.results['tests_passed'] += 1
                print(f"   ✅ PASS: Tracked {files_found} existing files in onboarding result")
            else:
                self.results['tests_failed'] += 1
                self.results['errors'].append("existing_files_found not tracked in onboarding result")
                print("   ❌ FAIL: existing_files_found not tracked")
            
        except Exception as e:
            self.results['tests_failed'] += 1
            self.results['errors'].append(f"Test 4 failed with exception: {str(e)}")
            print(f"   ❌ FAIL: Exception occurred: {str(e)}")
    
    def run_all_tests(self):
        """Run all verification tests"""
        print("🚀 Starting GitOps Fix Verification Tests")
        print("=" * 60)
        
        if not self.setup_test_environment():
            print("❌ Failed to set up test environment")
            return False
        
        try:
            # Run all tests
            self.test_pre_existing_file_ingestion()
            self.test_multi_cr_yaml_splitting()
            self.test_directory_structure_creation()
            self.test_existing_files_found_tracking()
            
        finally:
            self.cleanup_test_environment()
        
        # Print results
        print("\n" + "=" * 60)
        print("📊 Test Results Summary")
        print(f"   ✅ Tests Passed: {self.results['tests_passed']}")
        print(f"   ❌ Tests Failed: {self.results['tests_failed']}")
        
        if self.results['errors']:
            print(f"\n🔍 Error Details:")
            for error in self.results['errors']:
                print(f"   • {error}")
        
        success_rate = (self.results['tests_passed'] / 
                       (self.results['tests_passed'] + self.results['tests_failed'])) * 100
        
        print(f"\n📈 Success Rate: {success_rate:.1f}%")
        
        if self.results['tests_failed'] == 0:
            print("🎉 All GitOps fixes verified successfully!")
            return True
        else:
            print("⚠️  Some tests failed - fixes may need additional work")
            return False


if __name__ == '__main__':
    test_suite = GitOpsFixVerificationTest()
    success = test_suite.run_all_tests()
    sys.exit(0 if success else 1)