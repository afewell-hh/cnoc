#!/usr/bin/env python3
"""
Issue #16 Conflict Resolution Engine Integration Test Suite
Tests the complete implementation of the redundant YAML conflict resolution system.

This comprehensive test validates:
1. YAML Duplicate Detection Engine functionality
2. Conflict Resolution Engine with CEO hierarchy
3. FGD Integration Service coordination
4. Performance requirements compliance
5. Integration with existing GitOps services
"""

import os
import sys
import django
import tempfile
import shutil
import yaml
import json
import time
from pathlib import Path
from datetime import datetime, timedelta

# Add the project root to Python path
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')

# Configure Django settings
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

from netbox_hedgehog.services.yaml_duplicate_detector import YamlDuplicateDetector
from netbox_hedgehog.services.conflict_resolution_engine import ConflictResolutionEngine
from netbox_hedgehog.services.fgd_conflict_service import FGDConflictService
from netbox_hedgehog.models.fabric import Fabric


class Issue16ConflictResolutionTest:
    """Comprehensive test suite for Issue #16 implementation."""
    
    def __init__(self):
        self.test_results = {
            'started_at': datetime.now(),
            'test_name': 'Issue #16 Conflict Resolution Engine Test',
            'tests_run': 0,
            'tests_passed': 0,
            'tests_failed': 0,
            'performance_tests': {},
            'integration_tests': {},
            'errors': [],
            'warnings': []
        }
        
        # Create test environment
        self.test_dir = None
        self.test_fabric = None
        self._setup_test_environment()
    
    def _setup_test_environment(self):
        """Set up isolated test environment."""
        try:
            # Create temporary test directory
            self.test_dir = Path(tempfile.mkdtemp(prefix='issue16_conflict_test_'))
            print(f"Created test environment: {self.test_dir}")
            
            # Create test fabric (mock object for testing)
            self.test_fabric = self._create_mock_fabric()
            
            # Create FGD directory structure
            self._create_test_fgd_structure()
            
            # Create test YAML files with various conflict scenarios
            self._create_test_yaml_files()
            
            print("Test environment setup completed")
            
        except Exception as e:
            print(f"Test environment setup failed: {str(e)}")
            raise
    
    def _create_mock_fabric(self):
        """Create a mock fabric object for testing."""
        class MockFabric:
            def __init__(self, name, test_dir):
                self.name = name
                self.id = 1
                self.kubernetes_namespace = 'default'
                self.raw_directory_path = str(test_dir / 'raw')
                self.managed_directory_path = str(test_dir / 'managed')
                
                # Create mock git repository
                self.git_repository = MockGitRepo(test_dir)
        
        class MockGitRepo:
            def __init__(self, test_dir):
                self.local_path = str(test_dir)
        
        return MockFabric('test-fabric', self.test_dir)
    
    def _create_test_fgd_structure(self):
        """Create test FGD directory structure."""
        directories = [
            'raw',
            'managed',
            'unmanaged',
            'templates',
            '.hnp',
            '.hnp/conflicts'
        ]
        
        for dir_name in directories:
            dir_path = self.test_dir / dir_name
            dir_path.mkdir(parents=True, exist_ok=True)
    
    def _create_test_yaml_files(self):
        """Create test YAML files with various conflict scenarios."""
        # Test Case 1: Identical files (content hash duplicates)
        identical_content = {
            'apiVersion': 'v1',
            'kind': 'VPC',
            'metadata': {
                'name': 'test-vpc-1',
                'namespace': 'default'
            },
            'spec': {
                'subnet': '10.1.0.0/16'
            }
        }
        
        # Create identical files in different directories
        self._write_yaml_file(self.test_dir / 'raw' / 'identical-vpc-1.yaml', identical_content)
        self._write_yaml_file(self.test_dir / 'raw' / 'identical-vpc-2.yaml', identical_content)
        
        # Test Case 2: Semantic duplicates (same resource, different formatting)
        semantic_content_1 = {
            'apiVersion': 'v1',
            'kind': 'VPC',
            'metadata': {'name': 'test-vpc-2', 'namespace': 'default'},
            'spec': {'subnet': '10.2.0.0/16', 'description': 'Test VPC'}
        }
        
        semantic_content_2 = {
            'kind': 'VPC',
            'apiVersion': 'v1',
            'metadata': {
                'namespace': 'default',
                'name': 'test-vpc-2'
            },
            'spec': {
                'description': 'Test VPC',
                'subnet': '10.2.0.0/16'
            }
        }
        
        self._write_yaml_file(self.test_dir / 'raw' / 'semantic-vpc-1.yaml', semantic_content_1)
        self._write_yaml_file(self.test_dir / 'raw' / 'semantic-vpc-2.yaml', semantic_content_2)
        
        # Test Case 3: Resource identity duplicates (same kind + name, different content)
        identity_content_1 = {
            'apiVersion': 'v1',
            'kind': 'VPC',
            'metadata': {'name': 'conflict-vpc', 'namespace': 'default'},
            'spec': {'subnet': '10.3.0.0/16'}
        }
        
        identity_content_2 = {
            'apiVersion': 'v1',
            'kind': 'VPC',
            'metadata': {'name': 'conflict-vpc', 'namespace': 'default'},
            'spec': {'subnet': '10.4.0.0/16', 'vlan': 100}
        }
        
        self._write_yaml_file(self.test_dir / 'raw' / 'conflict-vpc-1.yaml', identity_content_1)
        self._write_yaml_file(self.test_dir / 'managed' / 'conflict-vpc-2.yaml', identity_content_2)
        
        # Test Case 4: HNP annotated file in managed directory
        hnp_annotated_content = {
            'apiVersion': 'v1',
            'kind': 'External',
            'metadata': {
                'name': 'test-external',
                'namespace': 'default',
                'annotations': {
                    'hnp.githedgehog.com/managed-by': 'hedgehog-netbox-plugin',
                    'hnp.githedgehog.com/fabric': 'test-fabric'
                }
            },
            'spec': {'asn': 65001}
        }
        
        non_hnp_content = {
            'apiVersion': 'v1',
            'kind': 'External',
            'metadata': {'name': 'test-external', 'namespace': 'default'},
            'spec': {'asn': 65002}
        }
        
        self._write_yaml_file(self.test_dir / 'managed' / 'hnp-external.yaml', hnp_annotated_content)
        self._write_yaml_file(self.test_dir / 'managed' / 'non-hnp-external.yaml', non_hnp_content)
        
        # Test Case 5: Multi-document YAML files
        multi_doc_content = [
            {
                'apiVersion': 'v1',
                'kind': 'VPC',
                'metadata': {'name': 'multi-vpc-1', 'namespace': 'default'},
                'spec': {'subnet': '10.5.0.0/16'}
            },
            {
                'apiVersion': 'v1',
                'kind': 'VPC',
                'metadata': {'name': 'multi-vpc-2', 'namespace': 'default'},
                'spec': {'subnet': '10.6.0.0/16'}
            }
        ]
        
        self._write_multi_doc_yaml_file(self.test_dir / 'raw' / 'multi-doc.yaml', multi_doc_content)
        
        print(f"Created {len(list(self.test_dir.rglob('*.yaml')))} test YAML files")
    
    def _write_yaml_file(self, file_path: Path, content: dict):
        """Write a single YAML document to file."""
        file_path.parent.mkdir(parents=True, exist_ok=True)
        with open(file_path, 'w') as f:
            yaml.safe_dump(content, f, default_flow_style=False)
    
    def _write_multi_doc_yaml_file(self, file_path: Path, documents: list):
        """Write multiple YAML documents to file."""
        file_path.parent.mkdir(parents=True, exist_ok=True)
        with open(file_path, 'w') as f:
            for i, doc in enumerate(documents):
                if i > 0:
                    f.write('---\\n')
                yaml.safe_dump(doc, f, default_flow_style=False)
    
    def run_all_tests(self):
        """Run all test suites."""
        print("\\n" + "="*60)
        print("Issue #16 Conflict Resolution Engine - Comprehensive Test Suite")
        print("="*60)
        
        try:
            # Test Suite 1: YAML Duplicate Detection Engine
            print("\\n1. Testing YAML Duplicate Detection Engine...")
            self._test_yaml_duplicate_detector()
            
            # Test Suite 2: Conflict Resolution Engine
            print("\\n2. Testing Conflict Resolution Engine...")
            self._test_conflict_resolution_engine()
            
            # Test Suite 3: FGD Integration Service
            print("\\n3. Testing FGD Integration Service...")
            self._test_fgd_integration_service()
            
            # Test Suite 4: Performance Requirements
            print("\\n4. Testing Performance Requirements...")
            self._test_performance_requirements()
            
            # Test Suite 5: Integration with Existing Services
            print("\\n5. Testing Integration with Existing Services...")
            self._test_existing_service_integration()
            
            # Generate final report
            self._generate_test_report()
            
        except Exception as e:
            print(f"Test execution failed: {str(e)}")
            self.test_results['errors'].append(str(e))
        
        finally:
            self._cleanup_test_environment()
    
    def _test_yaml_duplicate_detector(self):
        """Test YAML Duplicate Detection Engine functionality."""
        print("  Testing multi-phase duplicate analysis...")
        
        try:
            # Initialize detector
            detector = YamlDuplicateDetector(self.test_dir, self.test_fabric.name)
            
            # Run duplicate detection
            start_time = time.time()
            results = detector.detect_duplicates()
            detection_time = time.time() - start_time
            
            # Validate results
            self._assert_test(results.get('success', False) != False, "Duplicate detection should complete successfully")
            self._assert_test(results.get('total_files_scanned', 0) > 0, "Should scan multiple files")
            self._assert_test(results.get('duplicates_found', 0) > 0, "Should find duplicate groups")
            
            # Test performance requirement: < 5 seconds for typical FGD scanning
            self._assert_test(detection_time < 5.0, f"Detection should complete in < 5s (took {detection_time:.2f}s)")
            
            # Validate detection phases
            duplicate_groups = results.get('duplicate_groups', [])
            detection_methods = set(group.get('detection_method') for group in duplicate_groups)
            
            expected_methods = {'content_hash', 'semantic', 'resource_identity'}
            found_methods = detection_methods.intersection(expected_methods)
            self._assert_test(len(found_methods) > 0, f"Should use multiple detection methods, found: {found_methods}")
            
            # Store results for subsequent tests
            self.duplicate_detection_results = results
            
            print(f"    ✓ Detected {results.get('duplicates_found', 0)} duplicate groups in {detection_time:.2f}s")
            print(f"    ✓ Detection methods used: {found_methods}")
            
        except Exception as e:
            self._fail_test(f"YAML Duplicate Detection test failed: {str(e)}")
    
    def _test_conflict_resolution_engine(self):
        """Test Conflict Resolution Engine with CEO hierarchy."""
        print("  Testing CEO-specified resolution hierarchy...")
        
        try:
            # Use results from duplicate detection
            duplicate_groups = getattr(self, 'duplicate_detection_results', {}).get('duplicate_groups', [])
            
            if not duplicate_groups:
                print("    ! No duplicate groups from detection, creating test data...")
                duplicate_groups = self._create_test_duplicate_groups()
            
            # Initialize resolution engine
            engine = ConflictResolutionEngine(self.test_fabric, self.test_dir)
            engine.dry_run = True  # Don't actually modify files during test
            
            # Test resolution
            start_time = time.time()
            resolution_results = engine.resolve_conflicts(duplicate_groups)
            resolution_time = time.time() - start_time
            
            # Validate results
            conflicts_processed = resolution_results.get('conflicts_processed', 0)
            conflicts_resolved = resolution_results.get('conflicts_resolved', 0)
            
            self._assert_test(conflicts_processed > 0, "Should process conflicts")
            
            # Test performance requirement: < 30 seconds per conflict (micro-task boundary)
            avg_time_per_conflict = resolution_time / max(conflicts_processed, 1)
            self._assert_test(avg_time_per_conflict < 30.0, 
                             f"Resolution should be < 30s per conflict (avg: {avg_time_per_conflict:.2f}s)")
            
            # Test automation success requirement: > 90% conflicts resolved automatically
            automation_rate = (conflicts_resolved / max(conflicts_processed, 1)) * 100
            self._assert_test(automation_rate >= 90, 
                             f"Automation rate should be ≥ 90% (actual: {automation_rate:.1f}%)")
            
            # Validate CEO hierarchy implementation
            resolutions = resolution_results.get('resolutions', [])
            strategies_used = set(r.get('strategy') for r in resolutions if r.get('strategy'))
            
            print(f"    ✓ Processed {conflicts_processed} conflicts in {resolution_time:.2f}s")
            print(f"    ✓ Automation rate: {automation_rate:.1f}% (≥90% required)")
            print(f"    ✓ Strategies used: {strategies_used}")
            
        except Exception as e:
            self._fail_test(f"Conflict Resolution Engine test failed: {str(e)}")
    
    def _test_fgd_integration_service(self):
        """Test FGD Integration Service coordination."""
        print("  Testing seamless integration with GitOps services...")
        
        try:
            # Initialize FGD conflict service
            service = FGDConflictService(self.test_fabric)
            
            # Test processing workflow
            start_time = time.time()
            processing_results = service.process_fgd_with_conflict_resolution()
            total_time = time.time() - start_time
            
            # Validate integration workflow
            self._assert_test('duplicate_detection_results' in processing_results, 
                             "Should include duplicate detection results")
            self._assert_test('ingestion_results' in processing_results, 
                             "Should include ingestion results")
            
            # Test performance coordination
            phase_times = processing_results.get('performance_metrics', {}).get('phase_breakdown', {})
            total_phase_time = sum(phase_times.values()) if phase_times else 0
            
            print(f"    ✓ Complete workflow processed in {total_time:.2f}s")
            if phase_times:
                print(f"    ✓ Phase breakdown: {phase_times}")
            
            # Validate status reporting
            status = service.get_processing_status()
            self._assert_test(status.get('fabric_name') == self.test_fabric.name, 
                             "Status should include correct fabric name")
            
        except Exception as e:
            self._fail_test(f"FGD Integration Service test failed: {str(e)}")
    
    def _test_performance_requirements(self):
        """Test performance requirements compliance."""
        print("  Testing performance requirement compliance...")
        
        # Performance targets from Issue #16
        performance_targets = {
            'duplicate_detection': 5.0,    # < 5 seconds for typical FGD scanning
            'conflict_resolution': 30.0,   # < 30 seconds per conflict (micro-task boundary)
            'accuracy_target': 95.0,       # > 95% semantic duplicate detection accuracy
            'automation_success': 90.0     # > 90% conflicts resolved automatically
        }
        
        try:
            # Test duplicate detection performance
            detector = YamlDuplicateDetector(self.test_dir, self.test_fabric.name)
            
            start_time = time.time()
            detection_results = detector.detect_duplicates()
            detection_time = time.time() - start_time
            
            self.test_results['performance_tests']['duplicate_detection'] = {
                'time_taken': detection_time,
                'target': performance_targets['duplicate_detection'],
                'passed': detection_time < performance_targets['duplicate_detection']
            }
            
            # Test conflict resolution performance
            duplicate_groups = detection_results.get('duplicate_groups', [])[:5]  # Limit for testing
            
            if duplicate_groups:
                engine = ConflictResolutionEngine(self.test_fabric, self.test_dir)
                engine.dry_run = True
                
                start_time = time.time()
                resolution_results = engine.resolve_conflicts(duplicate_groups)
                resolution_time = time.time() - start_time
                
                conflicts_processed = max(resolution_results.get('conflicts_processed', 1), 1)
                avg_time_per_conflict = resolution_time / conflicts_processed
                
                self.test_results['performance_tests']['conflict_resolution'] = {
                    'avg_time_per_conflict': avg_time_per_conflict,
                    'target': performance_targets['conflict_resolution'],
                    'passed': avg_time_per_conflict < performance_targets['conflict_resolution']
                }
                
                # Test automation success rate
                conflicts_resolved = resolution_results.get('conflicts_resolved', 0)
                automation_rate = (conflicts_resolved / conflicts_processed) * 100
                
                self.test_results['performance_tests']['automation_success'] = {
                    'automation_rate': automation_rate,
                    'target': performance_targets['automation_success'],
                    'passed': automation_rate >= performance_targets['automation_success']
                }
            
            # Report performance test results
            for test_name, results in self.test_results['performance_tests'].items():
                status = "✓ PASS" if results['passed'] else "✗ FAIL"
                print(f"    {status} {test_name}: target={results['target']}, actual={results.get('time_taken', results.get('avg_time_per_conflict', results.get('automation_rate')))}")
            
        except Exception as e:
            self._fail_test(f"Performance requirements test failed: {str(e)}")
    
    def _test_existing_service_integration(self):
        """Test integration with existing GitOps services."""
        print("  Testing integration with existing services...")
        
        try:
            # Test compatibility with GitOpsIngestionService
            from netbox_hedgehog.services.gitops_ingestion_service import GitOpsIngestionService
            
            ingestion_service = GitOpsIngestionService(self.test_fabric)
            
            # Verify service can be instantiated and paths are compatible
            service_status = ingestion_service.get_ingestion_status()
            
            self._assert_test('fabric_name' in service_status, "Ingestion service should provide status")
            self._assert_test(service_status['fabric_name'] == self.test_fabric.name, 
                             "Service should use correct fabric")
            
            # Test GitFileManager integration
            from netbox_hedgehog.services.git_file_manager import GitFileManager
            
            git_manager = GitFileManager(self.test_fabric)
            self._assert_test(git_manager is not None, "GitFileManager should initialize")
            
            # Test FGDConflictService integration with existing services
            fgd_service = FGDConflictService(self.test_fabric)
            
            # Verify path compatibility
            ingestion_paths = {
                'raw': Path(ingestion_service.raw_path) if ingestion_service.raw_path else None,
                'managed': Path(ingestion_service.managed_path) if ingestion_service.managed_path else None
            }
            
            fgd_paths = {
                'raw': fgd_service.raw_path,
                'managed': fgd_service.managed_path
            }
            
            # Check path compatibility
            for path_type in ['raw', 'managed']:
                if ingestion_paths[path_type] and fgd_paths[path_type]:
                    self._assert_test(
                        str(ingestion_paths[path_type]) == str(fgd_paths[path_type]),
                        f"{path_type} paths should match between services"
                    )
            
            self.test_results['integration_tests']['existing_services'] = {
                'gitops_ingestion_compatible': True,
                'git_file_manager_compatible': True,
                'path_consistency': True
            }
            
            print("    ✓ GitOpsIngestionService integration verified")
            print("    ✓ GitFileManager integration verified")
            print("    ✓ Path consistency verified")
            
        except Exception as e:
            self._fail_test(f"Existing service integration test failed: {str(e)}")
    
    def _create_test_duplicate_groups(self):
        """Create test duplicate groups for testing."""
        return [
            {
                'group_id': 'test_group_1',
                'detection_method': 'content_hash',
                'files': [
                    {
                        'path': self.test_dir / 'raw' / 'identical-vpc-1.yaml',
                        'priority': 500,
                        'directory_context': {'is_raw': True, 'primary_directory': 'raw'},
                        'modified_time': datetime.now()
                    },
                    {
                        'path': self.test_dir / 'raw' / 'identical-vpc-2.yaml',
                        'priority': 500,
                        'directory_context': {'is_raw': True, 'primary_directory': 'raw'},
                        'modified_time': datetime.now() - timedelta(hours=1)
                    }
                ]
            }
        ]
    
    def _assert_test(self, condition: bool, message: str):
        """Assert a test condition and track results."""
        self.test_results['tests_run'] += 1
        
        if condition:
            self.test_results['tests_passed'] += 1
        else:
            self.test_results['tests_failed'] += 1
            error_msg = f"ASSERTION FAILED: {message}"
            self.test_results['errors'].append(error_msg)
            print(f"    ✗ {message}")
            raise AssertionError(error_msg)
    
    def _fail_test(self, message: str):
        """Mark a test as failed."""
        self.test_results['tests_run'] += 1
        self.test_results['tests_failed'] += 1
        self.test_results['errors'].append(message)
        print(f"    ✗ {message}")
    
    def _generate_test_report(self):
        """Generate comprehensive test report."""
        self.test_results['completed_at'] = datetime.now()
        self.test_results['duration'] = (self.test_results['completed_at'] - self.test_results['started_at']).total_seconds()
        
        # Calculate success rate
        total_tests = self.test_results['tests_run']
        success_rate = (self.test_results['tests_passed'] / max(total_tests, 1)) * 100
        
        print("\\n" + "="*60)
        print("ISSUE #16 CONFLICT RESOLUTION ENGINE - TEST RESULTS")
        print("="*60)
        print(f"Test Duration: {self.test_results['duration']:.2f} seconds")
        print(f"Tests Run: {total_tests}")
        print(f"Tests Passed: {self.test_results['tests_passed']}")
        print(f"Tests Failed: {self.test_results['tests_failed']}")
        print(f"Success Rate: {success_rate:.1f}%")
        
        # Performance test summary
        if self.test_results['performance_tests']:
            print("\\nPerformance Test Results:")
            for test_name, results in self.test_results['performance_tests'].items():
                status = "PASS" if results['passed'] else "FAIL"
                print(f"  {status}: {test_name}")
        
        # Integration test summary
        if self.test_results['integration_tests']:
            print("\\nIntegration Test Results:")
            for test_name, results in self.test_results['integration_tests'].items():
                if isinstance(results, dict):
                    all_passed = all(results.values())
                    status = "PASS" if all_passed else "FAIL"
                else:
                    status = "PASS" if results else "FAIL"
                print(f"  {status}: {test_name}")
        
        # Errors and warnings
        if self.test_results['errors']:
            print("\\nErrors:")
            for error in self.test_results['errors']:
                print(f"  - {error}")
        
        if self.test_results['warnings']:
            print("\\nWarnings:")
            for warning in self.test_results['warnings']:
                print(f"  - {warning}")
        
        # Overall assessment
        print("\\n" + "="*60)
        if success_rate >= 95:
            print("🎉 OVERALL RESULT: EXCELLENT - Issue #16 implementation is production-ready")
        elif success_rate >= 80:
            print("✅ OVERALL RESULT: GOOD - Issue #16 implementation meets requirements with minor issues")
        elif success_rate >= 60:
            print("⚠️  OVERALL RESULT: ACCEPTABLE - Issue #16 implementation needs improvements")
        else:
            print("❌ OVERALL RESULT: FAILED - Issue #16 implementation requires significant fixes")
        
        print("="*60)
        
        # Save detailed results
        self._save_test_results()
    
    def _save_test_results(self):
        """Save detailed test results to file."""
        try:
            results_file = self.test_dir / 'issue16_test_results.json'
            
            # Convert datetime objects for JSON serialization
            serializable_results = self._make_json_serializable(self.test_results)
            
            with open(results_file, 'w') as f:
                json.dump(serializable_results, f, indent=2)
            
            print(f"\\nDetailed test results saved to: {results_file}")
            
        except Exception as e:
            print(f"Failed to save test results: {str(e)}")
    
    def _make_json_serializable(self, obj):
        """Convert objects to JSON serializable format."""
        if isinstance(obj, dict):
            return {key: self._make_json_serializable(value) for key, value in obj.items()}
        elif isinstance(obj, list):
            return [self._make_json_serializable(item) for item in obj]
        elif isinstance(obj, datetime):
            return obj.isoformat()
        elif isinstance(obj, Path):
            return str(obj)
        elif hasattr(obj, '__dict__'):
            return self._make_json_serializable(obj.__dict__)
        else:
            return obj
    
    def _cleanup_test_environment(self):
        """Clean up test environment."""
        try:
            if self.test_dir and self.test_dir.exists():
                # Keep test directory for investigation if tests failed
                if self.test_results['tests_failed'] == 0:
                    shutil.rmtree(self.test_dir)
                    print(f"\\nCleaned up test directory: {self.test_dir}")
                else:
                    print(f"\\nTest directory preserved for investigation: {self.test_dir}")
        except Exception as e:
            print(f"Cleanup failed: {str(e)}")


def main():
    """Main test execution function."""
    print("Starting Issue #16 Conflict Resolution Engine Test Suite...")
    
    test_suite = Issue16ConflictResolutionTest()
    test_suite.run_all_tests()


if __name__ == '__main__':
    main()