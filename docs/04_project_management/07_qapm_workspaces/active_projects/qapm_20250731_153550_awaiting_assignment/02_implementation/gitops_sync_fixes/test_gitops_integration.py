"""
Integration tests for GitOps workflow fixes.

Tests the complete fabric creation -> GitOps initialization -> file ingestion workflow.
"""

import os
import tempfile
import shutil
import yaml
from pathlib import Path
from unittest.mock import patch, MagicMock

from django.test import TestCase, TransactionTestCase
from django.contrib.auth.models import User
from django.urls import reverse

from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
from netbox_hedgehog.services.gitops_ingestion_service import GitOpsIngestionService
from netbox_hedgehog.signals import (
    initialize_fabric_gitops, 
    ingest_fabric_raw_files, 
    ensure_gitops_structure,
    validate_gitops_structure
)


class GitOpsIntegrationTestCase(TransactionTestCase):
    """
    Test complete GitOps integration workflow.
    
    Uses TransactionTestCase to properly test model signals.
    """
    
    def setUp(self):
        """Set up test environment."""
        self.user = User.objects.create_superuser(
            username='testuser',
            password='testpass',
            email='test@example.com'
        )
        
        # Create temporary directory for testing
        self.temp_dir = Path(tempfile.mkdtemp())
        
    def tearDown(self):
        """Clean up test environment."""
        if self.temp_dir.exists():
            shutil.rmtree(self.temp_dir)
    
    def test_fabric_creation_triggers_gitops_initialization(self):
        """Test that creating a fabric automatically initializes GitOps structure."""
        # Mock the directory path to use our temp directory
        with patch.object(GitOpsOnboardingService, '_get_base_directory_path') as mock_path:
            mock_path.return_value = self.temp_dir / 'gitops'
            
            # Create fabric - this should trigger GitOps initialization via signals
            fabric = HedgehogFabric.objects.create(
                name='test-fabric-1',
                description='Test fabric for GitOps integration',
                kubernetes_namespace='test'
            )
            
            # Verify GitOps initialization was triggered
            self.assertTrue(fabric.gitops_initialized)
            
            # Verify directory structure was created
            gitops_path = self.temp_dir / 'gitops'
            self.assertTrue(gitops_path.exists())
            self.assertTrue((gitops_path / 'raw').exists())
            self.assertTrue((gitops_path / 'managed').exists())
            self.assertTrue((gitops_path / '.hnp').exists())
            
            # Verify managed subdirectories exist
            managed_path = gitops_path / 'managed'
            expected_dirs = [
                'connections', 'servers', 'switches', 'switchgroups', 'vlannamespaces',
                'vpcs', 'externals', 'externalattachments', 'externalpeerings',
                'ipv4namespaces', 'vpcattachments', 'vpcpeerings'
            ]
            
            for dir_name in expected_dirs:
                self.assertTrue((managed_path / dir_name).exists(), f"Missing directory: {dir_name}")
            
            # Verify manifest files exist
            manifest_path = gitops_path / '.hnp' / 'manifest.yaml'
            self.assertTrue(manifest_path.exists())
            
            with open(manifest_path) as f:
                manifest = yaml.safe_load(f)
                self.assertEqual(manifest['fabric_name'], fabric.name)
                self.assertEqual(manifest['fabric_id'], fabric.id)
    
    def test_existing_file_migration_and_ingestion(self):
        """Test that existing YAML files are migrated and ingested properly."""
        # Create a test YAML file in the gitops directory before fabric creation
        gitops_path = self.temp_dir / 'gitops'
        gitops_path.mkdir(parents=True)
        
        # Create test multi-document YAML file
        test_yaml_content = """---
apiVersion: vpc.githedgehog.com/v1alpha2
kind: VPC
metadata:
  name: test-vpc-1
  namespace: test
spec:
  ipv4Namespace: default
  permit:
    - 192.168.1.0/24
---
apiVersion: wiring.githedgehog.com/v1alpha2
kind: Switch
metadata:
  name: test-switch-1
  namespace: test
spec:
  role: spine
  asn: 65100
"""
        
        test_file = gitops_path / 'existing-resources.yaml'
        with open(test_file, 'w') as f:
            f.write(test_yaml_content)
        
        # Mock the directory path
        with patch.object(GitOpsOnboardingService, '_get_base_directory_path') as mock_path:
            mock_path.return_value = gitops_path
            
            # Create fabric - should migrate and ingest the file
            fabric = HedgehogFabric.objects.create(
                name='test-fabric-2',
                description='Test fabric with existing files',
                kubernetes_namespace='test'
            )
            
            # Verify original file was archived
            archived_files = list(gitops_path.glob('*.archived*'))
            self.assertTrue(len(archived_files) > 0, "Original file should be archived")
            
            # Verify files were ingested into managed directories
            vpc_files = list((gitops_path / 'managed' / 'vpcs').glob('*.yaml'))
            switch_files = list((gitops_path / 'managed' / 'switches').glob('*.yaml'))
            
            self.assertEqual(len(vpc_files), 1, "Should have 1 VPC file")
            self.assertEqual(len(switch_files), 1, "Should have 1 Switch file")
            
            # Verify file contents
            with open(vpc_files[0]) as f:
                vpc_content = yaml.safe_load(f)
                self.assertEqual(vpc_content['metadata']['name'], 'test-vpc-1')
                self.assertIn('hnp.githedgehog.com/managed-by', vpc_content['metadata']['annotations'])
            
            with open(switch_files[0]) as f:
                switch_content = yaml.safe_load(f)
                self.assertEqual(switch_content['metadata']['name'], 'test-switch-1')
                self.assertIn('hnp.githedgehog.com/managed-by', switch_content['metadata']['annotations'])
    
    def test_sync_view_integration(self):
        """Test that sync view properly validates GitOps structure and ingests files."""
        # Create fabric first
        fabric = HedgehogFabric.objects.create(
            name='test-fabric-sync',
            description='Test fabric for sync integration',
            kubernetes_namespace='test'
        )
        
        # Create a test file in raw directory
        with patch.object(GitOpsOnboardingService, '_get_base_directory_path') as mock_path:
            mock_path.return_value = self.temp_dir / 'gitops'
            
            # Initialize structure
            initialize_fabric_gitops(fabric)
            
            # Add a file to raw directory
            raw_path = self.temp_dir / 'gitops' / 'raw'
            test_file = raw_path / 'new-vpc.yaml'
            
            vpc_yaml = """---
apiVersion: vpc.githedgehog.com/v1alpha2
kind: VPC
metadata:
  name: new-vpc
  namespace: test
spec:
  ipv4Namespace: default
  permit:
    - 10.0.0.0/24
"""
            with open(test_file, 'w') as f:
                f.write(vpc_yaml)
            
            # Mock the reconciliation manager to avoid K8s calls
            with patch('netbox_hedgehog.utils.reconciliation.ReconciliationManager') as mock_reconciliation:
                mock_reconciliation.return_value.perform_reconciliation.return_value = {
                    'initialization_success': True,
                    'actions_taken': {'imported_to_netbox': 1, 'applied_to_cluster': 1}
                }
                
                # Call sync view
                self.client.force_login(self.user)
                response = self.client.post(
                    reverse('plugins:netbox_hedgehog:fabric_sync', kwargs={'pk': fabric.pk})
                )
                
                # Verify sync succeeded
                self.assertEqual(response.status_code, 200)
                response_data = response.json()
                self.assertTrue(response_data['success'])
                
                # Verify file was ingested
                managed_vpc_files = list((self.temp_dir / 'gitops' / 'managed' / 'vpcs').glob('*.yaml'))
                self.assertEqual(len(managed_vpc_files), 1)
                
                # Verify original file was archived
                archived_files = list(raw_path.glob('*.archived*'))
                self.assertTrue(len(archived_files) > 0)
    
    def test_structure_validation_and_repair(self):
        """Test GitOps structure validation and automatic repair."""
        # Create fabric
        fabric = HedgehogFabric.objects.create(
            name='test-fabric-validation',
            description='Test fabric for validation',
            kubernetes_namespace='test'
        )
        
        with patch.object(GitOpsOnboardingService, '_get_base_directory_path') as mock_path:
            mock_path.return_value = self.temp_dir / 'gitops'
            
            # Initially structure doesn't exist
            validation = validate_gitops_structure(fabric)
            self.assertFalse(validation['valid'])
            
            # Ensure structure creates it
            result = ensure_gitops_structure(fabric)
            self.assertTrue(result['success'])
            self.assertEqual(result['action'], 'initialized')
            
            # Now validation should pass
            validation = validate_gitops_structure(fabric)
            self.assertTrue(validation['valid'])
            
            # Ensure structure again should just validate
            result = ensure_gitops_structure(fabric)
            self.assertTrue(result['success'])
            self.assertEqual(result['action'], 'validated')
            
            # Damage the structure by removing a directory
            managed_path = self.temp_dir / 'gitops' / 'managed'
            shutil.rmtree(managed_path / 'vpcs')
            
            # Validation should fail
            validation = validate_gitops_structure(fabric)
            self.assertFalse(validation['valid'])
            
            # Ensure structure should repair it
            result = ensure_gitops_structure(fabric)
            self.assertTrue(result['success'])
            self.assertEqual(result['action'], 'initialized')
            
            # VPCs directory should be recreated
            self.assertTrue((managed_path / 'vpcs').exists())
    
    def test_ingestion_service_multi_document_handling(self):
        """Test ingestion service properly handles multi-document YAML files."""
        # Create fabric and initialize structure
        fabric = HedgehogFabric.objects.create(
            name='test-fabric-ingestion',
            description='Test fabric for ingestion',
            kubernetes_namespace='test'
        )
        
        with patch.object(GitOpsIngestionService, '_get_base_directory_path') as mock_path:
            mock_path.return_value = self.temp_dir / 'gitops'
            
            # Initialize structure manually
            initialize_fabric_gitops(fabric)
            
            # Create multi-document YAML with various resource types
            raw_path = self.temp_dir / 'gitops' / 'raw'
            test_file = raw_path / 'multi-resources.yaml'
            
            multi_doc_yaml = """---
apiVersion: vpc.githedgehog.com/v1alpha2
kind: VPC
metadata:
  name: prod-vpc
  namespace: production
spec:
  ipv4Namespace: production
---
apiVersion: wiring.githedgehog.com/v1alpha2
kind: Switch
metadata:
  name: spine-01
  namespace: production
spec:
  role: spine
  asn: 65001
---
apiVersion: wiring.githedgehog.com/v1alpha2
kind: Connection
metadata:
  name: spine-to-leaf-01
  namespace: production
spec:
  spine:
    port: "Ethernet1"
  leaf:
    port: "Ethernet49"
---
# Invalid document - should be skipped
invalid: document
without: required_fields
---
apiVersion: vpc.githedgehog.com/v1alpha2
kind: IPv4Namespace
metadata:
  name: production-ipv4
  namespace: production
spec:
  subnet: "10.0.0.0/16"
"""
            
            with open(test_file, 'w') as f:
                f.write(multi_doc_yaml)
            
            # Process the file
            ingest_fabric_raw_files(fabric)
            
            # Verify files were created in correct directories
            managed_path = self.temp_dir / 'gitops' / 'managed'
            
            vpc_files = list((managed_path / 'vpcs').glob('*.yaml'))
            switch_files = list((managed_path / 'switches').glob('*.yaml'))
            connection_files = list((managed_path / 'connections').glob('*.yaml'))
            ipv4_files = list((managed_path / 'ipv4namespaces').glob('*.yaml'))
            
            self.assertEqual(len(vpc_files), 1)
            self.assertEqual(len(switch_files), 1)
            self.assertEqual(len(connection_files), 1)
            self.assertEqual(len(ipv4_files), 1)
            
            # Verify original file was archived
            archived_files = list(raw_path.glob('*.archived*'))
            self.assertEqual(len(archived_files), 1)
            
            # Verify file contents have HNP annotations
            with open(vpc_files[0]) as f:
                vpc_content = yaml.safe_load(f)
                annotations = vpc_content['metadata']['annotations']
                self.assertEqual(annotations['hnp.githedgehog.com/managed-by'], 'hedgehog-netbox-plugin')
                self.assertEqual(annotations['hnp.githedgehog.com/fabric'], fabric.name)
    
    def test_error_handling_and_rollback(self):
        """Test error handling and rollback functionality."""
        fabric = HedgehogFabric.objects.create(
            name='test-fabric-errors',
            description='Test fabric for error handling',
            kubernetes_namespace='test'
        )
        
        # Test invalid directory path
        with patch.object(GitOpsOnboardingService, '_get_base_directory_path') as mock_path:
            # Use a path that will cause permission errors
            mock_path.return_value = Path('/root/forbidden')
            
            # This should handle the error gracefully
            initialize_fabric_gitops(fabric)
            
            # Fabric should not be marked as initialized
            fabric.refresh_from_db()
            self.assertFalse(getattr(fabric, 'gitops_initialized', False))
        
        # Test ingestion with invalid YAML
        with patch.object(GitOpsIngestionService, '_get_base_directory_path') as mock_path:
            mock_path.return_value = self.temp_dir / 'gitops'
            
            # Initialize structure first
            initialize_fabric_gitops(fabric)
            
            # Create invalid YAML file
            raw_path = self.temp_dir / 'gitops' / 'raw'
            bad_file = raw_path / 'invalid.yaml'
            
            with open(bad_file, 'w') as f:
                f.write('invalid: yaml: content: [unclosed')
            
            # Ingestion should handle the error gracefully
            ingest_fabric_raw_files(fabric)
            
            # Bad file should still exist (not archived) since parsing failed
            self.assertTrue(bad_file.exists())


class GitOpsManagementCommandTestCase(TestCase):
    """Test management command integration with GitOps services."""
    
    def setUp(self):
        """Set up test environment."""
        self.fabric = HedgehogFabric.objects.create(
            name='test-fabric-mgmt',
            description='Test fabric for management commands',
            kubernetes_namespace='test'
        )
        
        self.temp_dir = Path(tempfile.mkdtemp())
    
    def tearDown(self):
        """Clean up test environment."""
        if self.temp_dir.exists():
            shutil.rmtree(self.temp_dir)
    
    def test_init_gitops_command_integration(self):
        """Test that init_gitops management command uses GitOpsOnboardingService."""
        from django.core.management import call_command
        from io import StringIO
        
        with patch.object(GitOpsOnboardingService, '_get_base_directory_path') as mock_path:
            mock_path.return_value = self.temp_dir / 'gitops'
            
            # Mock the command to avoid actual execution
            with patch('netbox_hedgehog.management.commands.init_gitops.GitOpsOnboardingService') as mock_service:
                mock_service.return_value.initialize_gitops_structure.return_value = {
                    'success': True,
                    'message': 'GitOps structure initialized'
                }
                
                out = StringIO()
                call_command('init_gitops', fabric_name=self.fabric.name, stdout=out)
                
                # Verify service was called
                mock_service.assert_called_once()
                mock_service.return_value.initialize_gitops_structure.assert_called_once()
    
    def test_ingest_raw_files_command_integration(self):
        """Test that ingest_raw_files management command uses GitOpsIngestionService."""
        from django.core.management import call_command
        from io import StringIO
        
        with patch.object(GitOpsIngestionService, '_get_base_directory_path') as mock_path:
            mock_path.return_value = self.temp_dir / 'gitops'
            
            # Mock the command to avoid actual execution
            with patch('netbox_hedgehog.management.commands.ingest_raw_files.GitOpsIngestionService') as mock_service:
                mock_service.return_value.process_raw_directory.return_value = {
                    'success': True,
                    'message': 'Raw files processed'
                }
                
                out = StringIO()
                call_command('ingest_raw_files', fabric_name=self.fabric.name, stdout=out)
                
                # Verify service was called
                mock_service.assert_called_once()
                mock_service.return_value.process_raw_directory.assert_called_once()


if __name__ == '__main__':
    import django
    from django.conf import settings
    from django.test.utils import get_runner
    
    # Configure Django settings
    if not settings.configured:
        settings.configure(
            DEBUG=True,
            DATABASES={'default': {'ENGINE': 'django.db.backends.sqlite3', 'NAME': ':memory:'}},
            INSTALLED_APPS=['netbox_hedgehog'],
            SECRET_KEY='test-secret-key'
        )
        django.setup()
    
    # Run tests
    TestRunner = get_runner(settings)
    test_runner = TestRunner()
    failures = test_runner.run_tests(['__main__'])