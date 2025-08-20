#!/usr/bin/env python3
"""
GitOps Sync Fix Test Suite

TDD tests that demonstrate the GitOps sync issues and validate fixes.
These tests will initially FAIL, proving the issue exists.
After implementation, they should PASS, proving the fix works.

Usage:
    python -m pytest test_gitops_sync_fix.py -v
    python -m pytest test_gitops_sync_fix.py::test_sync_processes_raw_files -v
"""

import os
import sys
import pytest
import tempfile
import shutil
from pathlib import Path
from unittest.mock import Mock, patch, MagicMock

# Add the Django project to Python path
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')

import django
django.setup()

from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
from netbox_hedgehog.models import Fabric


class TestGitOpsSyncFix:
    """Test suite for GitOps sync fix validation."""
    
    @pytest.fixture
    def mock_fabric(self):
        """Create a mock fabric for testing."""
        fabric = Mock(spec=Fabric)
        fabric.name = 'test-fabric'
        fabric.id = 'test-fabric-001'
        fabric.git_repository_url = 'https://github.com/test-org/test-repo.git'
        fabric.gitops_directory = 'gitops/hedgehog/test-fabric'
        fabric.gitops_initialized = False
        
        # Mock git repository
        git_repo = Mock()
        git_repo.url = 'https://github.com/test-org/test-repo.git'
        git_repo.local_path = '/tmp/test-repo'
        fabric.git_repository = git_repo
        
        return fabric
    
    @pytest.fixture
    def test_workspace(self):
        """Create a temporary workspace for testing."""
        workspace = Path(tempfile.mkdtemp(prefix='gitops_sync_test_'))
        
        # Create directory structure
        raw_dir = workspace / 'raw'
        managed_dir = workspace / 'managed'
        unmanaged_dir = workspace / 'unmanaged'
        metadata_dir = workspace / '.hnp'
        
        raw_dir.mkdir(parents=True)
        managed_dir.mkdir(parents=True)
        unmanaged_dir.mkdir(parents=True)
        metadata_dir.mkdir(parents=True)
        
        yield workspace
        
        # Cleanup
        shutil.rmtree(workspace)
    
    @pytest.fixture
    def sample_yaml_files(self, test_workspace):
        """Create sample YAML files for testing."""
        raw_dir = test_workspace / 'raw'
        
        # Valid Hedgehog Server CR
        valid_server_content = """
apiVersion: fabric.githedgehog.com/v1alpha2
kind: Server
metadata:
  name: test-server-01
  namespace: default
spec:
  profile: default
"""
        
        # Valid Hedgehog Switch CR
        valid_switch_content = """
apiVersion: fabric.githedgehog.com/v1alpha2
kind: Switch
metadata:
  name: test-switch-01
  namespace: default
spec:
  profile: default
  role: spine
"""
        
        # Invalid YAML
        invalid_yaml_content = """
apiVersion: fabric.githedgehog.com/v1alpha2
kind: Server
metadata:
  name: invalid-server
spec:
  profile: default
  # Invalid YAML syntax
  invalid: [unclosed
"""
        
        # Non-Hedgehog CR
        non_hedgehog_content = """
apiVersion: v1
kind: ConfigMap
metadata:
  name: test-config
data:
  key: value
"""
        
        files = [
            ('valid_server.yaml', valid_server_content),
            ('valid_switch.yaml', valid_switch_content),
            ('invalid_syntax.yaml', invalid_yaml_content),
            ('non_hedgehog.yaml', non_hedgehog_content)
        ]
        
        created_files = []
        for filename, content in files:
            file_path = raw_dir / filename
            with open(file_path, 'w') as f:
                f.write(content.strip())
            created_files.append(file_path)
        
        return created_files
    
    # CRITICAL TEST: This test should FAIL initially, proving the issue exists
    def test_sync_processes_raw_files(self, mock_fabric, test_workspace, sample_yaml_files):
        """
        Test that sync_raw_directory actually processes files from raw directory.
        
        THIS TEST WILL INITIALLY FAIL - proving the sync issue exists.
        After implementation fix, this test should PASS.
        """
        # Arrange
        service = GitOpsOnboardingService(mock_fabric)
        
        # Override paths to use test workspace
        service.base_path = test_workspace
        service.raw_path = test_workspace / 'raw'
        service.managed_path = test_workspace / 'managed'
        service.unmanaged_path = test_workspace / 'unmanaged'
        service.metadata_path = test_workspace / '.hnp'
        
        # Verify files exist in raw before sync
        raw_files_before = list(service.raw_path.glob('*.yaml'))
        assert len(raw_files_before) == 4, f"Expected 4 files in raw/, found {len(raw_files_before)}"
        
        # Act - Run the sync
        result = service.sync_raw_directory(validate_only=False)
        
        # Assert - Verify sync was successful
        assert result['success'], f"Sync failed: {result.get('error', 'Unknown error')}"
        
        # Assert - Files should be processed
        assert result['files_processed'] > 0, "No files were processed"
        
        # Assert - Valid files should be ready for ingestion (remain in raw for now)
        # Invalid files should be moved to unmanaged
        raw_files_after = list(service.raw_path.glob('*.yaml'))
        unmanaged_files = list(service.unmanaged_path.glob('*.yaml'))
        
        # Expected: 2 valid Hedgehog CRs should remain in raw/ for ingestion
        # Expected: 2 invalid files should be in unmanaged/
        assert len(raw_files_after) == 2, f"Expected 2 valid files in raw/, found {len(raw_files_after)}"
        assert len(unmanaged_files) == 2, f"Expected 2 invalid files in unmanaged/, found {len(unmanaged_files)}"
        
        # Verify specific file movements
        raw_filenames = [f.name for f in raw_files_after]
        unmanaged_filenames = [f.name for f in unmanaged_files]
        
        assert 'valid_server.yaml' in raw_filenames, "Valid server file should remain in raw/"
        assert 'valid_switch.yaml' in raw_filenames, "Valid switch file should remain in raw/"
        assert 'invalid_syntax.yaml' in unmanaged_filenames, "Invalid YAML should be in unmanaged/"
        assert 'non_hedgehog.yaml' in unmanaged_filenames, "Non-Hedgehog CR should be in unmanaged/"
    
    def test_sync_handles_empty_raw_directory(self, mock_fabric, test_workspace):
        """Test sync handles empty raw directory gracefully."""
        # Arrange
        service = GitOpsOnboardingService(mock_fabric)
        service.base_path = test_workspace
        service.raw_path = test_workspace / 'raw'
        service.managed_path = test_workspace / 'managed'
        service.unmanaged_path = test_workspace / 'unmanaged'
        service.metadata_path = test_workspace / '.hnp'
        
        # Act
        result = service.sync_raw_directory(validate_only=False)
        
        # Assert
        assert result['success'], f"Sync failed: {result.get('error', 'Unknown error')}"
        assert result['files_processed'] == 0, "Should process 0 files in empty directory"
    
    def test_sync_validates_without_changes(self, mock_fabric, test_workspace, sample_yaml_files):
        """Test sync validation mode doesn't make changes."""
        # Arrange
        service = GitOpsOnboardingService(mock_fabric)
        service.base_path = test_workspace
        service.raw_path = test_workspace / 'raw'
        service.managed_path = test_workspace / 'managed'
        service.unmanaged_path = test_workspace / 'unmanaged'
        service.metadata_path = test_workspace / '.hnp'
        
        raw_files_before = list(service.raw_path.glob('*.yaml'))
        
        # Act - Validate only
        result = service.sync_raw_directory(validate_only=True)
        
        # Assert
        assert result['success'], f"Validation failed: {result.get('error', 'Unknown error')}"
        assert result['validate_only'] is True
        
        # Files should not have moved
        raw_files_after = list(service.raw_path.glob('*.yaml'))
        assert len(raw_files_after) == len(raw_files_before), "Files should not move in validation mode"
    
    @pytest.mark.integration
    def test_github_sync_integration(self, mock_fabric):
        """
        Integration test for GitHub sync functionality.
        
        THIS TEST REQUIRES GITHUB ACCESS AND WILL BE MARKED AS INTEGRATION.
        """
        # This test will be implemented based on Problem Scoping findings
        # It should test the actual GitHub integration
        pytest.skip("Integration test - requires GitHub setup")
    
    def test_concurrent_sync_handling(self, mock_fabric, test_workspace, sample_yaml_files):
        """Test that concurrent sync operations are handled safely."""
        # Arrange
        service = GitOpsOnboardingService(mock_fabric)
        service.base_path = test_workspace
        service.raw_path = test_workspace / 'raw'
        service.managed_path = test_workspace / 'managed'
        service.unmanaged_path = test_workspace / 'unmanaged'
        service.metadata_path = test_workspace / '.hnp'
        
        # Create a lock file to simulate concurrent access
        lock_file = service.metadata_path / 'processing.lock'
        lock_file.touch()
        
        # Act
        result = service.sync_raw_directory(validate_only=False)
        
        # Assert - Should handle concurrent access gracefully
        # Implementation details depend on Problem Scoping findings
        # This might pass or fail depending on lock handling
        
    def test_file_validation_accuracy(self, mock_fabric, test_workspace):
        """Test that file validation correctly identifies valid/invalid files."""
        # Arrange
        service = GitOpsOnboardingService(mock_fabric)
        service.base_path = test_workspace
        service.raw_path = test_workspace / 'raw'
        
        # Create test files with specific validation scenarios
        test_cases = [
            ('valid_hedgehog.yaml', True, """
apiVersion: fabric.githedgehog.com/v1alpha2
kind: Server
metadata:
  name: test-server
spec:
  profile: default
"""),
            ('invalid_api_version.yaml', False, """
apiVersion: v1
kind: Server
metadata:
  name: test-server
spec:
  profile: default
"""),
            ('missing_metadata.yaml', False, """
apiVersion: fabric.githedgehog.com/v1alpha2
kind: Server
spec:
  profile: default
"""),
            ('malformed_yaml.yaml', False, """
apiVersion: fabric.githedgehog.com/v1alpha2
kind: Server
metadata:
  name: test-server
  invalid: [unclosed
""")
        ]
        
        for filename, should_be_valid, content in test_cases:
            file_path = service.raw_path / filename
            with open(file_path, 'w') as f:
                f.write(content.strip())
        
        # Act
        result = service.sync_raw_directory(validate_only=False)
        
        # Assert
        assert result['success'], f"Sync failed: {result.get('error', 'Unknown error')}"
        
        # Check file movements based on validation
        raw_files = [f.name for f in service.raw_path.glob('*.yaml')]
        unmanaged_files = [f.name for f in service.unmanaged_path.glob('*.yaml')]
        
        # Only valid_hedgehog.yaml should remain in raw/
        assert 'valid_hedgehog.yaml' in raw_files, "Valid file should remain in raw/"
        
        # All invalid files should be in unmanaged/
        invalid_files = ['invalid_api_version.yaml', 'missing_metadata.yaml', 'malformed_yaml.yaml']
        for invalid_file in invalid_files:
            assert invalid_file in unmanaged_files, f"Invalid file {invalid_file} should be in unmanaged/"


# Performance and stress tests
class TestGitOpsSyncPerformance:
    """Performance tests for GitOps sync functionality."""
    
    def test_sync_performance_with_many_files(self, mock_fabric, test_workspace):
        """Test sync performance with large number of files."""
        # This test will be implemented based on performance requirements
        pytest.skip("Performance test - implement after core fix")
    
    def test_sync_memory_usage(self, mock_fabric, test_workspace):
        """Test sync memory usage doesn't grow excessively."""
        # This test will monitor memory usage during sync
        pytest.skip("Memory test - implement after core fix")


if __name__ == '__main__':
    # Run the tests
    pytest.main([__file__, '-v'])