#!/usr/bin/env python3
"""
FGD Ingestion Diagnostic Test Script

This script manually triggers the FGD ingestion process for the test fabric
to capture detailed logs and identify the exact failure point.

Target: Fabric ID 31 ("Test Fabric for GitOps Initialization")
"""

import os
import sys
import logging
import django

# Add the project root to Python path
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')

# Set up Django environment
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

from django.conf import settings
from netbox_hedgehog.models import Fabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService

# Set up comprehensive logging
logging.basicConfig(
    level=logging.DEBUG,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s',
    handlers=[
        logging.StreamHandler(sys.stdout),
        logging.FileHandler('/tmp/fgd_diagnostic.log')
    ]
)

logger = logging.getLogger(__name__)

def main():
    """Execute diagnostic test for FGD ingestion"""
    try:
        logger.info("=== FGD INGESTION DIAGNOSTIC TEST STARTING ===")
        
        # Find the target fabric
        logger.info("Looking for test fabric (ID 31)...")
        try:
            fabric = Fabric.objects.get(id=31)
            logger.info(f"Found fabric: {fabric.name} (ID: {fabric.id})")
            logger.info(f"Fabric details:")
            logger.info(f"  - Name: {fabric.name}")
            logger.info(f"  - GitOps Directory: {fabric.gitops_directory}")
            logger.info(f"  - Kubernetes Namespace: {fabric.kubernetes_namespace}")
            logger.info(f"  - Created: {fabric.created}")
        except Fabric.DoesNotExist:
            logger.error("Fabric with ID 31 not found!")
            logger.info("Available fabrics:")
            for f in Fabric.objects.all():
                logger.info(f"  - ID {f.id}: {f.name}")
            return False
        except Exception as e:
            logger.error(f"Error retrieving fabric: {e}")
            import traceback
            logger.error(f"Traceback: {traceback.format_exc()}")
            return False
        
        # Create GitOps onboarding service
        logger.info("Creating GitOpsOnboardingService...")
        try:
            onboarding_service = GitOpsOnboardingService(fabric)
            logger.info("GitOpsOnboardingService created successfully")
            
            # Check service initialization
            logger.info("Service paths:")
            logger.info(f"  - Base path: {onboarding_service.base_path}")
            logger.info(f"  - Raw path: {onboarding_service.raw_path}")
            logger.info(f"  - Managed path: {onboarding_service.managed_path}")
            logger.info(f"  - Metadata path: {onboarding_service.metadata_path}")
            
        except Exception as e:
            logger.error(f"Failed to create GitOpsOnboardingService: {e}")
            import traceback
            logger.error(f"Traceback: {traceback.format_exc()}")
            return False
        
        # Check if GitOps directory structure exists
        logger.info("Checking GitOps directory structure...")
        try:
            from pathlib import Path
            base_path = Path(onboarding_service.base_path)
            raw_path = Path(onboarding_service.raw_path)
            managed_path = Path(onboarding_service.managed_path)
            
            logger.info(f"Base path exists: {base_path.exists()}")
            logger.info(f"Raw path exists: {raw_path.exists()}")
            logger.info(f"Managed path exists: {managed_path.exists()}")
            
            if raw_path.exists():
                raw_files = list(raw_path.glob('*.yaml')) + list(raw_path.glob('*.yml'))
                logger.info(f"Files in raw directory: {len(raw_files)}")
                for f in raw_files:
                    logger.info(f"  - {f.name} ({f.stat().st_size} bytes)")
            else:
                logger.warning("Raw directory does not exist!")
                
        except Exception as e:
            logger.error(f"Error checking directory structure: {e}")
            import traceback
            logger.error(f"Traceback: {traceback.format_exc()}")
        
        # Test the ingestion process
        logger.info("=== STARTING INGESTION TEST ===")
        try:
            result = onboarding_service._execute_ingestion_with_validation()
            logger.info(f"Ingestion result: {result}")
            
            if result.get('success'):
                logger.info("✅ Ingestion completed successfully!")
                logger.info(f"Documents extracted: {len(result.get('documents_extracted', []))}")
                logger.info(f"Files created: {len(result.get('files_created', []))}")
            else:
                logger.error("❌ Ingestion failed!")
                logger.error(f"Error: {result.get('error', 'Unknown error')}")
                
        except Exception as e:
            logger.error(f"Exception during ingestion test: {e}")
            import traceback
            logger.error(f"Full traceback: {traceback.format_exc()}")
            return False
        
        # Final verification
        logger.info("=== FINAL VERIFICATION ===")
        try:
            from pathlib import Path
            managed_files = list(Path(onboarding_service.managed_path).glob('**/*.yaml'))
            logger.info(f"Final managed files count: {len(managed_files)}")
            for f in managed_files:
                logger.info(f"  - {f}")
                
        except Exception as e:
            logger.error(f"Error in final verification: {e}")
        
        logger.info("=== FGD INGESTION DIAGNOSTIC TEST COMPLETED ===")
        return True
        
    except Exception as e:
        logger.error(f"Diagnostic test failed: {e}")
        import traceback
        logger.error(f"Full traceback: {traceback.format_exc()}")
        return False

if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)