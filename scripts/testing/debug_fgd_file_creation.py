#!/usr/bin/env python3
"""
Diagnostic tool to identify why FGD ingestion file creation is failing.
Focus on the _normalize_document_to_file() method.
"""

import os
import sys
import django
from pathlib import Path

# Setup Django
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

from netbox_hedgehog.models.fabric import Fabric
from netbox_hedgehog.services.gitops_ingestion_service import GitOpsIngestionService
import logging

# Setup logging to capture all details
logging.basicConfig(
    level=logging.DEBUG,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

def debug_file_creation():
    """Debug the file creation process step by step."""
    
    try:
        # Get fabric 31
        fabric = Fabric.objects.get(id=31)
        logger.info(f"Found fabric: {fabric.name}")
        
        # Create service
        service = GitOpsIngestionService(fabric)
        service._initialize_paths()
        
        logger.info(f"Raw path: {service.raw_path}")
        logger.info(f"Managed path: {service.managed_path}")
        
        # Check if paths exist
        logger.info(f"Raw path exists: {service.raw_path.exists() if service.raw_path else 'None'}")
        logger.info(f"Managed path exists: {service.managed_path.exists() if service.managed_path else 'None'}")
        
        if service.raw_path and service.raw_path.exists():
            raw_files = list(service.raw_path.glob('*.yaml')) + list(service.raw_path.glob('*.yml'))
            logger.info(f"Raw files found: {len(raw_files)}")
            for f in raw_files:
                logger.info(f"  - {f.name} ({f.stat().st_size} bytes)")
        
        if service.managed_path and service.managed_path.exists():
            managed_subdirs = [d for d in service.managed_path.iterdir() if d.is_dir()]
            logger.info(f"Managed subdirectories: {len(managed_subdirs)}")
            for d in managed_subdirs:
                files = list(d.glob('*.yaml'))
                logger.info(f"  - {d.name}: {len(files)} files")
        
        # Check kind_to_directory mapping
        logger.info(f"Supported CRD kinds: {list(service.kind_to_directory.keys())}")
        
        # Try to process one file manually
        if service.raw_path and service.raw_path.exists():
            yaml_files = list(service.raw_path.glob('*.yaml')) + list(service.raw_path.glob('*.yml'))
            if yaml_files:
                test_file = yaml_files[0]
                logger.info(f"Testing with file: {test_file}")
                
                # Parse documents
                documents = service._parse_yaml_file(test_file)
                logger.info(f"Parsed {len(documents)} documents from {test_file}")
                
                # Test first document
                if documents:
                    doc = documents[0]
                    logger.info(f"First document kind: {doc.get('kind')}")
                    logger.info(f"First document metadata: {doc.get('metadata', {})}")
                    
                    # Check if kind is supported
                    kind = doc.get('kind')
                    if kind in service.kind_to_directory:
                        logger.info(f"Kind '{kind}' is supported, maps to: {service.kind_to_directory[kind]}")
                        
                        # Try to create managed file
                        try:
                            result = service._normalize_document_to_file(doc, test_file, 0)
                            if result:
                                logger.info(f"Successfully created file: {result}")
                            else:
                                logger.error("_normalize_document_to_file returned None!")
                        except Exception as e:
                            logger.error(f"Error in _normalize_document_to_file: {e}")
                    else:
                        logger.warning(f"Kind '{kind}' is not supported")
                        logger.info(f"Available kinds: {list(service.kind_to_directory.keys())}")
        
        # Full ingestion test
        logger.info("Starting full ingestion process...")
        result = service.process_raw_directory()
        logger.info(f"Ingestion result: {result}")
        
    except Exception as e:
        logger.error(f"Debug failed: {e}")
        import traceback
        traceback.print_exc()

if __name__ == "__main__":
    debug_file_creation()