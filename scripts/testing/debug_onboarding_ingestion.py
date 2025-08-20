#!/usr/bin/env python3
"""
Debug GitOps Onboarding Service's Ingestion Call

This script tests the exact ingestion call flow that happens during fabric creation.
"""

import os
import sys
import logging
import yaml
from pathlib import Path
from typing import Dict, List, Any

# Set up logging
logging.basicConfig(level=logging.DEBUG)
logger = logging.getLogger(__name__)

# Mock fabric object for testing
class MockFabric:
    def __init__(self, name: str, raw_path: str, managed_path: str):
        self.name = name
        self.id = 1
        self.raw_directory_path = raw_path
        self.managed_directory_path = managed_path
        self.kubernetes_namespace = 'default'
        self.git_repository_url = None

def test_onboarding_ingestion_flow():
    """Test the exact flow that happens during fabric creation"""
    print("=== Testing GitOps Onboarding Service Ingestion Flow ===")
    
    # Test with the actual fabric path
    fabric_name = "test-fabric-gitops-mvp2"
    raw_path = f"/tmp/hedgehog-repos/{fabric_name}/fabrics/{fabric_name}/gitops/raw"
    managed_path = f"/tmp/hedgehog-repos/{fabric_name}/fabrics/{fabric_name}/gitops/managed"
    
    print(f"Testing fabric: {fabric_name}")
    print(f"Raw path: {raw_path}")
    print(f"Managed path: {managed_path}")
    
    # Create mock fabric
    fabric = MockFabric(fabric_name, raw_path, managed_path)
    
    # Import the simplified GitOps ingestion service
    sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
    
    # Copy the relevant code from GitOpsOnboardingService._execute_ingestion_with_validation
    from pathlib import Path
    raw_files = list(Path(raw_path).glob('*.yaml')) + list(Path(raw_path).glob('*.yml'))
    
    print(f"Found {len(raw_files)} files in raw directory:")
    for f in raw_files:
        print(f"  - {f.name}")
    
    if not raw_files:
        print("No files to process - this matches expected state!")
        return 0
    
    # Test the exact ingestion flow
    print("\n--- Testing Ingestion Service Creation ---")
    try:
        # Import the GitOpsIngestionService like onboarding service does
        from debug_gitops_ingestion import TestGitOpsIngestionService
        
        # Create ingestion service (mock version)
        ingestion_service = TestGitOpsIngestionService(fabric)
        print("✓ GitOpsIngestionService created successfully")
        
        # Initialize paths like the real service
        ingestion_service._initialize_paths()
        print(f"✓ Paths initialized")
        print(f"  Raw path: {ingestion_service.raw_path}")
        print(f"  Managed path: {ingestion_service.managed_path}")
        print(f"  Metadata path: {ingestion_service.metadata_path}")
        
        # Validate structure like the real service
        structure_valid = ingestion_service._validate_structure()
        print(f"✓ Structure validation: {structure_valid}")
        
        if not structure_valid:
            print("✗ Structure validation failed - this could be the issue!")
            return 1
        
        # Find YAML files like the real service
        yaml_files = ingestion_service._find_yaml_files_in_raw()
        print(f"✓ Found {len(yaml_files)} YAML files to process")
        
        # Test processing each file
        print("\n--- Testing File Processing ---")
        processing_results = []
        
        for yaml_file in yaml_files:
            print(f"\nProcessing: {yaml_file.name}")
            try:
                # Parse documents
                documents = ingestion_service._parse_multi_document_yaml(yaml_file)
                print(f"  ✓ Parsed {len(documents)} documents")
                
                # Test normalization for each document
                for i, document in enumerate(documents):
                    try:
                        kind = document.get('kind')
                        name = document.get('metadata', {}).get('name', 'unknown')
                        print(f"    Document {i}: {kind}/{name}")
                        
                        # Test if we can determine the target directory
                        if kind in ingestion_service.kind_to_directory:
                            target_dir = ingestion_service.kind_to_directory[kind]
                            target_path = ingestion_service.managed_path / target_dir
                            print(f"      → Target: managed/{target_dir}/")
                            
                            # Check if target directory exists
                            if not target_path.exists():
                                print(f"      ✗ Target directory does not exist: {target_path}")
                                print(f"        This could be the issue - let's check what directories exist:")
                                if ingestion_service.managed_path.exists():
                                    existing_dirs = [d.name for d in ingestion_service.managed_path.iterdir() if d.is_dir()]
                                    print(f"        Existing managed subdirs: {existing_dirs}")
                                else:
                                    print(f"        Managed directory does not exist: {ingestion_service.managed_path}")
                                return 1
                            else:
                                print(f"      ✓ Target directory exists")
                                
                        else:
                            print(f"      ⚠ Unsupported kind: {kind}")
                        
                    except Exception as doc_error:
                        print(f"      ✗ Document processing error: {doc_error}")
                        import traceback
                        traceback.print_exc()
                        return 1
                
                processing_results.append({
                    'file': yaml_file.name,
                    'documents': len(documents),
                    'success': True
                })
                
            except Exception as file_error:
                print(f"  ✗ File processing error: {file_error}")
                import traceback
                traceback.print_exc()
                processing_results.append({
                    'file': yaml_file.name,
                    'error': str(file_error),
                    'success': False
                })
                return 1
        
        print(f"\n--- Processing Summary ---")
        total_files = len(processing_results)
        successful_files = len([r for r in processing_results if r['success']])
        total_documents = sum(r.get('documents', 0) for r in processing_results if r['success'])
        
        print(f"Files processed: {successful_files}/{total_files}")
        print(f"Total documents: {total_documents}")
        
        if successful_files == total_files:
            print("✓ All files processed successfully")
            print("The GitOps ingestion service should work correctly!")
            print("\nThe issue may be:")
            print("1. Django transaction rollback masking the real error")
            print("2. Import errors in the Django environment")
            print("3. Permissions or path resolution in the Django context")
            print("4. Database transaction issues")
        else:
            print("✗ Some files failed processing")
            return 1
        
        return 0
        
    except Exception as e:
        print(f"✗ Ingestion service creation failed: {e}")
        import traceback
        traceback.print_exc()
        return 1

if __name__ == "__main__":
    sys.exit(test_onboarding_ingestion_flow())