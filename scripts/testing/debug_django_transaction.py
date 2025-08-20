#!/usr/bin/env python3
"""
Debug Django Transaction Issues in GitOps Ingestion

This script tests the specific Django transaction behavior that might be
causing the ingestion service to fail silently.
"""

import os
import sys
import logging
from pathlib import Path

# Set up logging  
logging.basicConfig(level=logging.DEBUG)
logger = logging.getLogger(__name__)

def test_django_transaction_behavior():
    """Test Django transaction behavior and import issues"""
    print("=== Testing Django Transaction Behavior ===")
    
    # Test 1: Check if we can import Django at all
    print("\n--- Test 1: Django Import ---")
    try:
        import django
        print(f"✓ Django imported successfully (version: {django.get_version()})")
    except ImportError as e:
        print(f"✗ Django import failed: {e}")
        print("This explains why the ingestion service fails!")
        return 1
    
    # Test 2: Check if we can import the GitOpsIngestionService
    print("\n--- Test 2: GitOpsIngestionService Import ---")
    try:
        # Add the plugin path
        sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
        
        # Try to import without Django setup first
        from netbox_hedgehog.services.gitops_ingestion_service import GitOpsIngestionService
        print("✓ GitOpsIngestionService imported successfully")
    except ImportError as e:
        print(f"✗ GitOpsIngestionService import failed: {e}")
        print("This could be the issue - Django models may not be available!")
        return 1
    except Exception as e:
        print(f"✗ Other import error: {e}")
        return 1
    
    # Test 3: Test Django transaction behavior
    print("\n--- Test 3: Django Transaction Behavior ---")
    try:
        from django.db import transaction
        print("✓ Django transaction module imported")
        
        # Test transaction.atomic() context manager
        with transaction.atomic():
            print("✓ transaction.atomic() context created successfully")
            
            # Test if exceptions inside transactions are properly handled
            try:
                with transaction.atomic():
                    print("  ✓ Nested transaction.atomic() works")
                    # Simulate what happens in the ingestion service
                    raise Exception("Test exception to check rollback behavior")
            except Exception as e:
                print(f"  ✓ Exception caught inside transaction: {e}")
                print("  This shows transaction rollback is working")
        
    except Exception as e:
        print(f"✗ Django transaction test failed: {e}")
        return 1
    
    # Test 4: Test file operations in transaction context
    print("\n--- Test 4: File Operations in Transaction Context ---")
    try:
        test_file = Path("/tmp/transaction_test.txt")
        
        with transaction.atomic():
            # Write a test file
            with open(test_file, 'w') as f:
                f.write("test content")
            print("✓ File written inside transaction")
            
            # Check if file exists
            if test_file.exists():
                print("✓ File exists after write")
            else:
                print("✗ File does not exist after write")
                return 1
        
        # Clean up
        if test_file.exists():
            test_file.unlink()
            print("✓ Test file cleaned up")
            
    except Exception as e:
        print(f"✗ File operations in transaction failed: {e}")
        return 1
    
    # Test 5: Test specific GitOpsIngestionService creation
    print("\n--- Test 5: GitOpsIngestionService Creation with Mock Fabric ---")
    try:
        class MockFabric:
            def __init__(self):
                self.name = "test-fabric-gitops-mvp2"
                self.id = 1
                self.raw_directory_path = "/tmp/hedgehog-repos/test-fabric-gitops-mvp2/fabrics/test-fabric-gitops-mvp2/gitops/raw"
                self.managed_directory_path = "/tmp/hedgehog-repos/test-fabric-gitops-mvp2/fabrics/test-fabric-gitops-mvp2/gitops/managed"
                self.kubernetes_namespace = 'default'
        
        mock_fabric = MockFabric()
        
        # Try to create the ingestion service
        ingestion_service = GitOpsIngestionService(mock_fabric)
        print("✓ GitOpsIngestionService created with mock fabric")
        
        # Test path initialization
        ingestion_service._initialize_paths()
        print("✓ Path initialization successful")
        
        # Test structure validation
        structure_valid = ingestion_service._validate_structure()
        print(f"✓ Structure validation: {structure_valid}")
        
    except Exception as e:
        print(f"✗ GitOpsIngestionService creation failed: {e}")
        import traceback
        traceback.print_exc()
        return 1
    
    # Test 6: Test the actual process_raw_directory call
    print("\n--- Test 6: Actual process_raw_directory Call ---")
    try:
        print("Calling process_raw_directory()...")
        result = ingestion_service.process_raw_directory()
        
        print(f"Process result: {result}")
        
        if result.get('success'):
            print("✓ process_raw_directory() completed successfully!")
            print(f"  Files processed: {len(result.get('files_processed', []))}")
            print(f"  Documents extracted: {len(result.get('documents_extracted', []))}")
            print(f"  Files created: {len(result.get('files_created', []))}")
            
            # Check if files were actually created
            managed_path = Path(mock_fabric.managed_directory_path)
            managed_files = list(managed_path.glob('**/*.yaml'))
            print(f"  Actual managed files found: {len(managed_files)}")
            
            if len(managed_files) > 0:
                print("✓ Files were actually created in managed directories!")
                for f in managed_files[:5]:  # Show first 5
                    print(f"    - {f.relative_to(managed_path)}")
                if len(managed_files) > 5:
                    print(f"    ... and {len(managed_files) - 5} more")
                return 0
            else:
                print("✗ No files found in managed directories despite success=True")
                print("This indicates the exact issue - successful processing but no output!")
                return 1
        else:
            print(f"✗ process_raw_directory() failed: {result.get('error', 'Unknown error')}")
            return 1
        
    except Exception as e:
        print(f"✗ process_raw_directory() call failed: {e}")
        import traceback
        traceback.print_exc()
        return 1

if __name__ == "__main__":
    sys.exit(test_django_transaction_behavior())