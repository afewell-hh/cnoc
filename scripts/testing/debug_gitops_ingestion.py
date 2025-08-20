#!/usr/bin/env python3
"""
Standalone GitOps Ingestion Service Debugging Script

This script tests the GitOpsIngestionService without requiring Django setup.
It directly tests the YAML parsing and file processing logic.
"""

import os
import sys
import logging
import yaml
from pathlib import Path
from typing import Dict, List, Any, Optional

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

# Simplified GitOpsIngestionService for testing
class TestGitOpsIngestionService:
    def __init__(self, fabric):
        self.fabric = fabric
        self.raw_path = None
        self.managed_path = None
        self.metadata_path = None
        
        # CRD kind to directory mapping
        self.kind_to_directory = {
            'VPC': 'vpcs',
            'External': 'externals',
            'ExternalAttachment': 'externalattachments',
            'ExternalPeering': 'externalpeerings',
            'IPv4Namespace': 'ipv4namespaces',
            'VPCAttachment': 'vpcattachments',
            'VPCPeering': 'vpcpeerings',
            'Connection': 'connections',
            'Server': 'servers',
            'Switch': 'switches',
            'SwitchGroup': 'switchgroups',
            'VLANNamespace': 'vlannamespaces'
        }

    def _initialize_paths(self):
        """Initialize directory paths from fabric configuration."""
        if hasattr(self.fabric, 'raw_directory_path') and self.fabric.raw_directory_path:
            self.raw_path = Path(self.fabric.raw_directory_path)
        else:
            # Fallback path construction
            base_path = self._get_base_directory_path()
            self.raw_path = base_path / 'raw'
        
        if hasattr(self.fabric, 'managed_directory_path') and self.fabric.managed_directory_path:
            self.managed_path = Path(self.fabric.managed_directory_path)
        else:
            base_path = self._get_base_directory_path()
            self.managed_path = base_path / 'managed'
        
        base_path = self.raw_path.parent if self.raw_path else self._get_base_directory_path()
        self.metadata_path = base_path / '.hnp'

    def _get_base_directory_path(self) -> Path:
        """Get the base directory path for this fabric's GitOps structure."""
        # Use existing Git repository path if available
        if hasattr(self.fabric, 'git_repository') and self.fabric.git_repository:
            git_path = getattr(self.fabric.git_repository, 'local_path', None)
            if git_path:
                return Path(git_path) / 'fabrics' / self.fabric.name / 'gitops'
        
        # Fall back to legacy Git configuration
        if hasattr(self.fabric, 'git_repository_url') and self.fabric.git_repository_url:
            repo_name = self.fabric.name.lower().replace(' ', '-').replace('_', '-')
            return Path(f"/tmp/hedgehog-repos/{repo_name}/fabrics/{self.fabric.name}/gitops")
        
        # Default fallback
        return Path(f"/var/lib/hedgehog/fabrics/{self.fabric.name}/gitops")

    def _validate_structure(self) -> bool:
        """Validate that required directory structure exists."""
        required_paths = [self.raw_path, self.managed_path, self.metadata_path]
        for path in required_paths:
            if not path or not path.exists():
                logger.error(f"Required path does not exist: {path}")
                return False
        return True

    def _find_yaml_files_in_raw(self) -> List[Path]:
        """Find all YAML files in the raw directory."""
        yaml_files = []
        try:
            # Look for both .yaml and .yml files
            for pattern in ['*.yaml', '*.yml']:
                yaml_files.extend(self.raw_path.glob(pattern))
            
            # Sort by modification time (oldest first)
            yaml_files.sort(key=lambda x: x.stat().st_mtime)
            
        except Exception as e:
            logger.error(f"Error scanning raw directory: {str(e)}")
        
        return yaml_files

    def _parse_multi_document_yaml(self, file_path: Path) -> List[Dict[str, Any]]:
        """Safely parse multi-document YAML files."""
        documents = []
        
        try:
            with open(file_path, 'r', encoding='utf-8') as f:
                # Use yaml.safe_load_all for multi-document support
                for doc in yaml.safe_load_all(f):
                    if doc and isinstance(doc, dict):
                        # Validate document has required Kubernetes fields
                        if self._is_valid_k8s_document(doc):
                            documents.append(doc)
                        else:
                            logger.warning(f"Skipping invalid document in {file_path}: missing required fields")
                    elif doc:
                        logger.warning(f"Skipping non-dict document in {file_path}: {type(doc)}")
                        
        except yaml.YAMLError as e:
            raise Exception(f"YAML parsing error: {str(e)}")
        except Exception as e:
            raise Exception(f"File reading error: {str(e)}")
        
        return documents

    def _is_valid_k8s_document(self, document: Dict[str, Any]) -> bool:
        """Validate that document has required Kubernetes fields."""
        required_fields = ['apiVersion', 'kind', 'metadata']
        
        for field in required_fields:
            if field not in document:
                return False
        
        # Check metadata has name
        metadata = document.get('metadata', {})
        if not isinstance(metadata, dict) or 'name' not in metadata:
            return False
        
        return True

def main():
    print("=== GitOps Ingestion Service Debugging ===")
    
    # Test with the actual fabric path
    fabric_name = "test-fabric-gitops-mvp2"
    raw_path = f"/tmp/hedgehog-repos/{fabric_name}/fabrics/{fabric_name}/gitops/raw"
    managed_path = f"/tmp/hedgehog-repos/{fabric_name}/fabrics/{fabric_name}/gitops/managed"
    
    print(f"Testing fabric: {fabric_name}")
    print(f"Raw path: {raw_path}")
    print(f"Managed path: {managed_path}")
    
    # Create mock fabric
    fabric = MockFabric(fabric_name, raw_path, managed_path)
    
    # Create ingestion service
    try:
        ingestion_service = TestGitOpsIngestionService(fabric)
        print("✓ GitOpsIngestionService created successfully")
    except Exception as e:
        print(f"✗ Failed to create GitOpsIngestionService: {e}")
        return 1
    
    # Test path initialization
    try:
        ingestion_service._initialize_paths()
        print(f"✓ Path initialization successful")
        print(f"  Raw path: {ingestion_service.raw_path}")
        print(f"  Managed path: {ingestion_service.managed_path}")
        print(f"  Metadata path: {ingestion_service.metadata_path}")
        print(f"  Raw path exists: {ingestion_service.raw_path.exists()}")
        print(f"  Managed path exists: {ingestion_service.managed_path.exists()}")
        print(f"  Metadata path exists: {ingestion_service.metadata_path.exists()}")
    except Exception as e:
        print(f"✗ Path initialization failed: {e}")
        import traceback
        traceback.print_exc()
        return 1
    
    # Test structure validation
    try:
        structure_valid = ingestion_service._validate_structure()
        print(f"✓ Structure validation: {structure_valid}")
        if not structure_valid:
            print("✗ Structure validation failed - missing required directories")
            return 1
    except Exception as e:
        print(f"✗ Structure validation failed: {e}")
        import traceback
        traceback.print_exc()
        return 1
    
    # Test file discovery
    try:
        yaml_files = ingestion_service._find_yaml_files_in_raw()
        print(f"✓ YAML files found: {len(yaml_files)}")
        for file in yaml_files:
            print(f"  - {file}")
    except Exception as e:
        print(f"✗ File discovery failed: {e}")
        import traceback
        traceback.print_exc()
        return 1
    
    # Test YAML parsing for each file
    for yaml_file in yaml_files:
        print(f"\n--- Testing file: {yaml_file} ---")
        try:
            documents = ingestion_service._parse_multi_document_yaml(yaml_file)
            print(f"✓ Documents parsed: {len(documents)}")
            for i, doc in enumerate(documents):
                kind = doc.get('kind', 'Unknown')
                name = doc.get('metadata', {}).get('name', 'No name')
                print(f"  Document {i}: {kind} - {name}")
                
                # Check if kind is supported
                if kind in ingestion_service.kind_to_directory:
                    target_dir = ingestion_service.kind_to_directory[kind]
                    print(f"    → Would be placed in: managed/{target_dir}/")
                else:
                    print(f"    ⚠ Unsupported kind: {kind}")
                    
        except Exception as e:
            print(f"✗ YAML parsing failed for {yaml_file}: {e}")
            import traceback
            traceback.print_exc()
            return 1
    
    print("\n=== Debug Complete ===")
    print("All basic tests passed. The YAML files can be parsed successfully.")
    print("The issue may be in the Django integration or transaction handling.")
    
    return 0

if __name__ == "__main__":
    sys.exit(main())