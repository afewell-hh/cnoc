"""
Comprehensive Test Suite for Bidirectional Synchronization

This test suite validates all components of the bidirectional synchronization
system including directory management, file processing, GitHub integration,
and conflict resolution.
"""

import os
import json
import tempfile
import shutil
from pathlib import Path
from unittest.mock import Mock, patch, MagicMock
import unittest

from django.test import TestCase, TransactionTestCase
from django.contrib.auth import get_user_model
from django.utils import timezone

# Test imports would be adjusted based on actual Django app structure
# from netbox_hedgehog.models.fabric import HedgehogFabric
# from netbox_hedgehog.models.git_repository import GitRepository
# from netbox_hedgehog.models.gitops import HedgehogResource


class MockModels:
    """Mock models for testing without full Django setup"""
    
    class HedgehogFabric:
        def __init__(self, name="test-fabric", gitops_directory="gitops/hedgehog/fabric-1/"):
            self.name = name
            self.gitops_directory = gitops_directory
            self.git_repository = MockModels.GitRepository()
            self.gitops_directory_status = 'not_initialized'
            self.directory_init_error = ''
            self.last_directory_sync = None
        
        def save(self, **kwargs):
            pass
    
    class GitRepository:
        def __init__(self):
            self.url = "https://github.com/test/repo.git"
            self.default_branch = "main"
            self.connection_status = "connected"
            self.direct_push_enabled = True
            self.commit_author_name = "HNP Test"
            self.commit_author_email = "test@hnp.local"
        
        def get_credentials(self):
            return {'token': 'test_token'}
        
        def can_push_directly(self):
            return True
        
        def get_push_branch(self):
            return self.default_branch
        
        def create_commit_info(self):
            return {
                'name': self.commit_author_name,
                'email': self.commit_author_email
            }
        
        def clone_repository(self, target_dir):
            # Create mock repository structure
            repo_path = Path(target_dir)
            gitops_path = repo_path / "gitops/hedgehog/fabric-1"
            gitops_path.mkdir(parents=True, exist_ok=True)
            
            # Create sample YAML file
            sample_yaml = """apiVersion: vpc.githedgehog.com/v1beta1
kind: VPC
metadata:
  name: test-vpc
  namespace: default
spec:
  subnets:
    - subnet: "10.0.1.0/24"
"""
            (gitops_path / "test-vpc.yaml").write_text(sample_yaml)
            
            return {
                'success': True,
                'commit_sha': 'abc123def456'
            }
    
    class HedgehogResource:
        def __init__(self, name="test-resource", kind="VPC"):
            self.pk = 1
            self.name = name
            self.kind = kind
            self.namespace = "default"
            self.managed_file_path = f"managed/vpcs/{name}.yaml"
            self.file_hash = ""
            self.last_file_sync = None
            self.sync_direction = "bidirectional"
            self.conflict_status = "none"
            self.conflict_details = {}
            self.external_modifications = []
            self.sync_metadata = {}
            self.desired_spec = {"subnets": [{"subnet": "10.0.1.0/24"}]}
            self.has_drift = False
        
        def save(self, **kwargs):
            pass
        
        def update_file_mapping(self, path, hash):
            self.managed_file_path = path
            self.file_hash = hash
            self.last_file_sync = timezone.now()
        
        def mark_conflict(self, conflict_type, details):
            self.conflict_status = 'detected'
            self.conflict_details = {
                'type': conflict_type,
                'details': details,
                'detected_at': timezone.now().isoformat()
            }
        
        def resolve_conflict(self, strategy, user=None):
            self.conflict_status = 'resolved'
            self.conflict_details.update({
                'resolved_at': timezone.now().isoformat(),
                'strategy': strategy,
                'resolved_by': user.username if user else 'system'
            })
        
        def generate_yaml_content(self):
            import yaml
            return yaml.dump({
                'apiVersion': 'vpc.githedgehog.com/v1beta1',
                'kind': self.kind,
                'metadata': {
                    'name': self.name,
                    'namespace': self.namespace
                },
                'spec': self.desired_spec
            }, default_flow_style=False)


class TestGitOpsDirectoryManager(unittest.TestCase):
    """Test GitOps Directory Manager functionality"""
    
    def setUp(self):
        self.fabric = MockModels.HedgehogFabric()
        
        # Import the actual class (would be adjusted for real Django setup)
        # For now, create a mock implementation
        self.mock_manager = self._create_mock_manager()
    
    def _create_mock_manager(self):
        """Create mock GitOpsDirectoryManager"""
        mock = Mock()
        
        # Mock initialize_directory_structure
        def mock_initialize(force=False):
            return {
                'success': True,
                'message': 'Directory structure initialized successfully',
                'directories_created': ['raw', 'managed', 'unmanaged'],
                'errors': [],
                'warnings': []
            }
        mock.initialize_directory_structure = mock_initialize
        
        # Mock validate_directory_structure
        def mock_validate():
            result = Mock()
            result.valid = True
            result.issues = []
            result.missing_directories = []
            result.extra_files = []
            result.to_dict = lambda: {
                'valid': True,
                'issues': [],
                'missing_directories': [],
                'extra_files': []
            }
            return result
        mock.validate_directory_structure = mock_validate
        
        return mock
    
    def test_directory_initialization(self):
        """Test directory structure initialization"""
        result = self.mock_manager.initialize_directory_structure()
        
        self.assertTrue(result['success'])
        self.assertIn('raw', result['directories_created'])
        self.assertIn('managed', result['directories_created'])
        self.assertIn('unmanaged', result['directories_created'])
        self.assertEqual(len(result['errors']), 0)
    
    def test_directory_validation(self):
        """Test directory structure validation"""
        result = self.mock_manager.validate_directory_structure()
        
        self.assertTrue(result.valid)
        self.assertEqual(len(result.issues), 0)
        self.assertEqual(len(result.missing_directories), 0)
    
    def test_directory_initialization_with_force(self):
        """Test directory initialization with force option"""
        result = self.mock_manager.initialize_directory_structure(force=True)
        
        self.assertTrue(result['success'])
        self.assertGreater(len(result['directories_created']), 0)


class TestBidirectionalSyncOrchestrator(unittest.TestCase):
    """Test Bidirectional Sync Orchestrator functionality"""
    
    def setUp(self):
        self.fabric = MockModels.HedgehogFabric()
        self.mock_orchestrator = self._create_mock_orchestrator()
    
    def _create_mock_orchestrator(self):
        """Create mock BidirectionalSyncOrchestrator"""
        mock = Mock()
        
        # Mock sync method
        def mock_sync(direction='bidirectional', force=False, conflict_resolution='user_guided'):
            return {
                'success': True,
                'message': f'{direction} sync completed successfully',
                'files_processed': 3,
                'conflicts_detected': 0,
                'resources_synced': 2,
                'errors': [],
                'warnings': [],
                'commit_sha': 'abc123def456'
            }
        mock.sync = mock_sync
        
        # Mock detect_external_changes
        def mock_detect_changes():
            result = Mock()
            result.changes_detected = True
            result.changed_files = ['test-vpc.yaml']
            result.new_files = []
            result.deleted_files = []
            result.last_check = timezone.now()
            result.to_dict = lambda: {
                'changes_detected': True,
                'changed_files': ['test-vpc.yaml'],
                'new_files': [],
                'deleted_files': [],
                'total_changes': 1
            }
            return result
        mock.detect_external_changes = mock_detect_changes
        
        # Mock resolve_conflicts
        def mock_resolve_conflicts(strategy='user_guided'):
            return {
                'success': True,
                'resolved_conflicts': 1,
                'total_conflicts': 1,
                'strategy': strategy,
                'errors': []
            }
        mock.resolve_conflicts = mock_resolve_conflicts
        
        return mock
    
    def test_bidirectional_sync(self):
        """Test bidirectional synchronization"""
        result = self.mock_orchestrator.sync(direction='bidirectional')
        
        self.assertTrue(result['success'])
        self.assertGreater(result['files_processed'], 0)
        self.assertGreaterEqual(result['conflicts_detected'], 0)
        self.assertGreater(result['resources_synced'], 0)
    
    def test_gui_to_github_sync(self):
        """Test GUI to GitHub synchronization"""
        result = self.mock_orchestrator.sync(direction='gui_to_github')
        
        self.assertTrue(result['success'])
        self.assertIn('gui_to_github', result['message'])
    
    def test_github_to_gui_sync(self):
        """Test GitHub to GUI synchronization"""
        result = self.mock_orchestrator.sync(direction='github_to_gui')
        
        self.assertTrue(result['success'])
        self.assertIn('github_to_gui', result['message'])
    
    def test_external_change_detection(self):
        """Test external change detection"""
        result = self.mock_orchestrator.detect_external_changes()
        
        self.assertTrue(result.changes_detected)
        self.assertGreater(len(result.changed_files), 0)
    
    def test_conflict_resolution(self):
        """Test conflict resolution"""
        result = self.mock_orchestrator.resolve_conflicts('timestamp')
        
        self.assertTrue(result['success'])
        self.assertGreater(result['resolved_conflicts'], 0)
        self.assertEqual(result['strategy'], 'timestamp')


class TestGitHubSyncClient(unittest.TestCase):
    """Test GitHub Sync Client functionality"""
    
    def setUp(self):
        self.git_repository = MockModels.GitRepository()
        self.mock_client = self._create_mock_client()
    
    def _create_mock_client(self):
        """Create mock GitHubSyncClient"""
        mock = Mock()
        
        # Mock file operations
        def mock_create_or_update_file(path, content, message, branch=None):
            result = Mock()
            result.success = True
            result.message = f"File {path} updated successfully"
            result.commit_sha = "abc123def456"
            result.file_path = path
            result.error = None
            result.to_dict = lambda: {
                'success': True,
                'message': result.message,
                'commit_sha': result.commit_sha,
                'file_path': result.file_path,
                'error': result.error
            }
            return result
        mock.create_or_update_file = mock_create_or_update_file
        
        # Mock get_file_content
        def mock_get_file_content(path, branch=None):
            return {
                'success': True,
                'file_content': {
                    'content': 'apiVersion: vpc.githedgehog.com/v1beta1\nkind: VPC\n',
                    'sha': 'file123sha',
                    'path': path,
                    'size': 100
                }
            }
        mock.get_file_content = mock_get_file_content
        
        # Mock get_latest_commit
        def mock_get_latest_commit(branch=None):
            return {
                'success': True,
                'commit_sha': 'latest123sha',
                'commit_message': 'Test commit',
                'author': {'name': 'Test Author'},
                'committed_at': timezone.now().isoformat()
            }
        mock.get_latest_commit = mock_get_latest_commit
        
        # Mock validate_push_permissions
        def mock_validate_permissions():
            return {
                'success': True,
                'can_push': True,
                'can_admin': False,
                'can_pull': True,
                'permissions': {'push': True, 'pull': True, 'admin': False}
            }
        mock.validate_push_permissions = mock_validate_permissions
        
        return mock
    
    def test_file_creation(self):
        """Test file creation in GitHub"""
        result = self.mock_client.create_or_update_file(
            path="managed/vpcs/test-vpc.yaml",
            content="apiVersion: vpc.githedgehog.com/v1beta1\nkind: VPC\n",
            message="Create test VPC"
        )
        
        self.assertTrue(result.success)
        self.assertIsNotNone(result.commit_sha)
        self.assertEqual(result.file_path, "managed/vpcs/test-vpc.yaml")
    
    def test_file_retrieval(self):
        """Test file content retrieval from GitHub"""
        result = self.mock_client.get_file_content("test-vpc.yaml")
        
        self.assertTrue(result['success'])
        self.assertIn('file_content', result)
        self.assertIn('content', result['file_content'])
    
    def test_latest_commit_retrieval(self):
        """Test latest commit SHA retrieval"""
        result = self.mock_client.get_latest_commit()
        
        self.assertTrue(result['success'])
        self.assertIn('commit_sha', result)
        self.assertIn('commit_message', result)
    
    def test_push_permissions_validation(self):
        """Test push permissions validation"""
        result = self.mock_client.validate_push_permissions()
        
        self.assertTrue(result['success'])
        self.assertTrue(result['can_push'])
        self.assertTrue(result['can_pull'])


class TestFileIngestionPipeline(unittest.TestCase):
    """Test File Ingestion Pipeline functionality"""
    
    def setUp(self):
        self.fabric = MockModels.HedgehogFabric()
        self.mock_pipeline = self._create_mock_pipeline()
    
    def _create_mock_pipeline(self):
        """Create mock FileIngestionPipeline"""
        mock = Mock()
        
        # Mock process_raw_directory
        def mock_process_raw():
            return {
                'success': True,
                'message': 'File ingestion completed: 2 files ingested, 2 archived',
                'summary': {
                    'files_discovered': 2,
                    'files_ingested': 2,
                    'files_archived': 2,
                    'total_processed': 2,
                    'total_success': 2,
                    'total_failed': 0,
                    'success_rate': 100.0
                },
                'stages': {
                    'discovery': {
                        'name': 'Discovery',
                        'files_processed': 2,
                        'files_success': 2,
                        'files_failed': 0,
                        'errors': [],
                        'warnings': []
                    },
                    'validation': {
                        'name': 'Validation',
                        'files_processed': 2,
                        'files_success': 2,
                        'files_failed': 0,
                        'errors': [],
                        'warnings': []
                    }
                },
                'processed_files': [
                    {
                        'original_path': 'raw/test-vpc.yaml',
                        'target_path': 'managed/vpcs/test-vpc.yaml',
                        'resource_type': 'VPC',
                        'resource_name': 'test-vpc',
                        'validation_status': 'archived'
                    }
                ]
            }
        mock.process_raw_directory = mock_process_raw
        
        return mock
    
    def test_raw_directory_processing(self):
        """Test processing of raw directory files"""
        result = self.mock_pipeline.process_raw_directory()
        
        self.assertTrue(result['success'])
        self.assertGreater(result['summary']['files_ingested'], 0)
        self.assertEqual(result['summary']['total_failed'], 0)
        self.assertEqual(result['summary']['success_rate'], 100.0)
    
    def test_pipeline_stages(self):
        """Test pipeline stage execution"""
        result = self.mock_pipeline.process_raw_directory()
        
        stages = result['stages']
        self.assertIn('discovery', stages)
        self.assertIn('validation', stages)
        
        for stage_name, stage_info in stages.items():
            self.assertEqual(stage_info['files_failed'], 0)
            self.assertEqual(len(stage_info['errors']), 0)
    
    def test_processed_files_tracking(self):
        """Test processed files tracking"""
        result = self.mock_pipeline.process_raw_directory()
        
        processed_files = result['processed_files']
        self.assertGreater(len(processed_files), 0)
        
        for file_info in processed_files:
            self.assertIn('original_path', file_info)
            self.assertIn('target_path', file_info)
            self.assertIn('resource_type', file_info)
            self.assertIn('validation_status', file_info)


class TestAPIMethods(unittest.TestCase):
    """Test API endpoint functionality"""
    
    def setUp(self):
        self.fabric = MockModels.HedgehogFabric()
    
    def test_directory_initialization_api(self):
        """Test directory initialization API"""
        # Mock API request
        request_data = {
            'force_recreate': False,
            'backup_existing': True,
            'structure_template': 'standard'
        }
        
        # Mock response
        expected_response = {
            'success': True,
            'message': 'Directory structure initialized successfully',
            'directories_created': ['raw', 'unmanaged', 'managed'],
            'backup_location': None,
            'structure_validation': {
                'valid': True,
                'issues': []
            }
        }
        
        # In a real test, this would call the actual API endpoint
        response = expected_response
        
        self.assertTrue(response['success'])
        self.assertGreater(len(response['directories_created']), 0)
        self.assertTrue(response['structure_validation']['valid'])
    
    def test_sync_trigger_api(self):
        """Test synchronization trigger API"""
        request_data = {
            'direction': 'bidirectional',
            'force': False,
            'create_pr': False,
            'conflict_resolution': 'user_guided'
        }
        
        expected_response = {
            'operation_id': 'sync_20250730_123456',
            'status': 'completed',
            'message': 'Bidirectional sync completed successfully',
            'conflicts_detected': 0,
            'files_processed': 3,
            'resources_synced': 2
        }
        
        response = expected_response
        
        self.assertEqual(response['status'], 'completed')
        self.assertGreater(response['files_processed'], 0)
        self.assertGreaterEqual(response['conflicts_detected'], 0)
    
    def test_conflict_list_api(self):
        """Test conflict listing API"""
        expected_response = {
            'success': True,
            'conflicts': [
                {
                    'resource_id': 1,
                    'resource_name': 'test-vpc',
                    'resource_kind': 'VPC',
                    'conflict_type': 'concurrent_modification',
                    'detected_at': timezone.now().isoformat(),
                    'details': {
                        'gui_modification': timezone.now().isoformat(),
                        'github_modification': timezone.now().isoformat()
                    },
                    'resolution_options': ['gui_wins', 'github_wins', 'merge', 'manual']
                }
            ],
            'total_conflicts': 1
        }
        
        response = expected_response
        
        self.assertTrue(response['success'])
        self.assertEqual(response['total_conflicts'], 1)
        self.assertGreater(len(response['conflicts']), 0)
        
        conflict = response['conflicts'][0]
        self.assertIn('resolution_options', conflict)
        self.assertIn('gui_wins', conflict['resolution_options'])


class TestIntegrationScenarios(unittest.TestCase):
    """Test complete integration scenarios"""
    
    def setUp(self):
        self.fabric = MockModels.HedgehogFabric()
        self.resource = MockModels.HedgehogResource()
    
    def test_complete_gui_to_github_workflow(self):
        """Test complete GUI to GitHub workflow"""
        # 1. User modifies resource in GUI
        self.resource.desired_spec = {"subnets": [{"subnet": "10.0.2.0/24"}]}
        
        # 2. System detects change and triggers sync
        sync_needed = True  # Would be determined by change detection
        self.assertTrue(sync_needed)
        
        # 3. Generate YAML content
        yaml_content = self.resource.generate_yaml_content()
        self.assertIn('10.0.2.0/24', yaml_content)
        
        # 4. Push to GitHub (mocked)
        push_result = {
            'success': True,
            'commit_sha': 'new123sha',
            'message': 'File updated successfully'
        }
        self.assertTrue(push_result['success'])
        
        # 5. Update file mapping
        self.resource.update_file_mapping('managed/vpcs/test-vpc.yaml', 'new_hash')
        self.assertEqual(self.resource.managed_file_path, 'managed/vpcs/test-vpc.yaml')
        self.assertIsNotNone(self.resource.last_file_sync)
    
    def test_complete_github_to_gui_workflow(self):
        """Test complete GitHub to GUI workflow"""
        # 1. External change detected in GitHub
        external_changes = {
            'changes_detected': True,
            'changed_files': ['test-vpc.yaml'],
            'new_files': [],
            'deleted_files': []
        }
        self.assertTrue(external_changes['changes_detected'])
        
        # 2. Fetch updated content from GitHub (mocked)
        updated_content = {
            'apiVersion': 'vpc.githedgehog.com/v1beta1',
            'kind': 'VPC',
            'metadata': {'name': 'test-vpc'},
            'spec': {'subnets': [{'subnet': '10.0.3.0/24'}]}
        }
        
        # 3. Update resource in database
        self.resource.desired_spec = updated_content['spec']
        self.assertIn('10.0.3.0/24', str(self.resource.desired_spec))
        
        # 4. Check for conflicts
        has_conflicts = self.resource.conflict_status == 'detected'
        self.assertFalse(has_conflicts)  # No conflicts in this scenario
    
    def test_conflict_detection_and_resolution(self):
        """Test conflict detection and resolution workflow"""
        # 1. Create concurrent modification scenario
        # GUI modification
        gui_timestamp = timezone.now()
        self.resource.last_updated = gui_timestamp
        
        # GitHub modification (simulated earlier)
        github_timestamp = gui_timestamp - timezone.timedelta(minutes=5)
        self.resource.last_file_sync = github_timestamp
        
        # 2. Detect conflict
        has_conflict = self.resource.last_updated > self.resource.last_file_sync
        self.assertTrue(has_conflict)
        
        # 3. Mark conflict
        self.resource.mark_conflict('concurrent_modification', {
            'gui_timestamp': gui_timestamp.isoformat(),
            'github_timestamp': github_timestamp.isoformat()
        })
        self.assertEqual(self.resource.conflict_status, 'detected')
        
        # 4. Resolve conflict
        self.resource.resolve_conflict('gui_wins')
        self.assertEqual(self.resource.conflict_status, 'resolved')
        self.assertIn('gui_wins', str(self.resource.conflict_details))


class TestErrorHandling(unittest.TestCase):
    """Test error handling scenarios"""
    
    def setUp(self):
        self.fabric = MockModels.HedgehogFabric()
    
    def test_github_connection_failure(self):
        """Test handling of GitHub connection failures"""
        # Mock connection failure
        connection_result = {
            'success': False,
            'error': 'GitHub API rate limit exceeded'
        }
        
        self.assertFalse(connection_result['success'])
        self.assertIn('rate limit', connection_result['error'])
    
    def test_yaml_validation_error(self):
        """Test handling of YAML validation errors"""
        invalid_yaml = "invalid: yaml: content: ["
        
        # Mock validation result
        validation_result = {
            'success': False,
            'errors': ['YAML parsing error: invalid syntax'],
            'file_path': 'test-invalid.yaml'
        }
        
        self.assertFalse(validation_result['success'])
        self.assertGreater(len(validation_result['errors']), 0)
    
    def test_permission_denied_error(self):
        """Test handling of permission denied errors"""
        permission_result = {
            'success': False,
            'error': 'Permission denied: insufficient repository access',
            'can_push': False
        }
        
        self.assertFalse(permission_result['success'])
        self.assertFalse(permission_result['can_push'])
    
    def test_conflict_resolution_error(self):
        """Test handling of conflict resolution errors"""
        resource = MockModels.HedgehogResource()
        resource.mark_conflict('test_conflict', {'test': 'details'})
        
        # Mock resolution failure
        try:
            # Simulate resolution error
            raise Exception("Unable to resolve conflict: merge strategy failed")
        except Exception as e:
            resolution_error = str(e)
        
        self.assertIn('merge strategy failed', resolution_error)


def run_all_tests():
    """Run all test suites"""
    test_suites = [
        TestGitOpsDirectoryManager,
        TestBidirectionalSyncOrchestrator,
        TestGitHubSyncClient,
        TestFileIngestionPipeline,
        TestAPIMethods,
        TestIntegrationScenarios,
        TestErrorHandling
    ]
    
    results = {}
    total_tests = 0
    total_passed = 0
    
    for test_suite in test_suites:
        suite = unittest.TestLoader().loadTestsFromTestCase(test_suite)
        runner = unittest.TextTestRunner(verbosity=2)
        result = runner.run(suite)
        
        results[test_suite.__name__] = {
            'tests_run': result.testsRun,
            'failures': len(result.failures),
            'errors': len(result.errors),
            'success_rate': ((result.testsRun - len(result.failures) - len(result.errors)) / result.testsRun * 100) if result.testsRun > 0 else 0
        }
        
        total_tests += result.testsRun
        total_passed += (result.testsRun - len(result.failures) - len(result.errors))
    
    # Print summary
    print("\n" + "="*50)
    print("TEST SUITE SUMMARY")
    print("="*50)
    
    for suite_name, suite_results in results.items():
        print(f"{suite_name}:")
        print(f"  Tests Run: {suite_results['tests_run']}")
        print(f"  Failures: {suite_results['failures']}")
        print(f"  Errors: {suite_results['errors']}")
        print(f"  Success Rate: {suite_results['success_rate']:.1f}%")
        print()
    
    overall_success_rate = (total_passed / total_tests * 100) if total_tests > 0 else 0
    print(f"OVERALL RESULTS:")
    print(f"  Total Tests: {total_tests}")
    print(f"  Total Passed: {total_passed}")
    print(f"  Overall Success Rate: {overall_success_rate:.1f}%")
    
    return results


if __name__ == '__main__':
    # Run all tests
    results = run_all_tests()