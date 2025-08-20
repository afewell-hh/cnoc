#!/usr/bin/env python3
"""
Database Constraint Fix Validator and Tester

This script:
1. Applies the database constraint fix migration
2. Validates the fix by testing HedgehogResource creation
3. Provides rollback instructions if needed
4. Tests sync functionality

Usage:
    python fix_database_constraints.py --apply    # Apply the fix
    python fix_database_constraints.py --test     # Test current state  
    python fix_database_constraints.py --validate # Validate fix is working
    python fix_database_constraints.py --rollback # Rollback if needed
"""

import os
import sys
import django
import logging
from django.db import connection, transaction
from django.core.management import call_command
from django.utils import timezone

# Setup Django environment
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

from netbox_hedgehog.models import HedgehogFabric, HedgehogResource

logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)


def check_current_database_state():
    """Check current state of database constraints"""
    logger.info("=== Checking Current Database State ===")
    
    with connection.cursor() as cursor:
        # Check if managed_file_path has default value
        cursor.execute("""
            SELECT column_name, is_nullable, column_default
            FROM information_schema.columns
            WHERE table_name = 'netbox_hedgehog_hedgehogresource'
            AND column_name IN ('managed_file_path', 'file_hash', 'sync_direction', 'conflict_status')
            ORDER BY column_name
        """)
        
        critical_fields = cursor.fetchall()
        
        logger.info("Critical field status:")
        has_defaults = True
        for field in critical_fields:
            col_name, nullable, default = field
            status = "✅ HAS DEFAULT" if default else "❌ NO DEFAULT"
            if not default:
                has_defaults = False
            logger.info(f"  {col_name}: {status} (nullable: {nullable})")
        
        return has_defaults


def test_hedgehogresource_creation():
    """Test if HedgehogResource can be created without constraint violations"""
    logger.info("=== Testing HedgehogResource Creation ===")
    
    try:
        # Get or create a test fabric
        fabric, created = HedgehogFabric.objects.get_or_create(
            name='test-constraint-fabric',
            defaults={
                'description': 'Test fabric for database constraint validation',
                'kubernetes_server': 'https://test.k8s.cluster:6443'
            }
        )
        
        logger.info(f"Using fabric: {fabric.name} (created: {created})")
        
        # Test 1: Basic resource creation (mimicking sync_actual_state code)
        logger.info("Test 1: Basic resource creation (sync_actual_state pattern)")
        
        test_resource_1 = HedgehogResource.objects.create(
            fabric=fabric,
            kind='VPC',
            name='test-vpc-basic',
            namespace='default',
            api_version='vpc.githedgehog.com/v1beta1',
            actual_spec={'test': 'data'},
            actual_status={'phase': 'Ready'},
            actual_resource_version='12345',
            actual_updated=timezone.now(),
            labels={'test': 'constraint-fix'},
            annotations={'managed-by': 'hedgehog-test'}
        )
        logger.info(f"✅ Successfully created basic resource: {test_resource_1.id}")
        
        # Test 2: Resource creation using get_or_create (mimicking sync_desired_state code)
        logger.info("Test 2: Resource creation via get_or_create (sync_desired_state pattern)")
        
        test_resource_2, created = HedgehogResource.objects.get_or_create(
            fabric=fabric,
            kind='Connection',
            name='test-connection-get-or-create',
            namespace='default',
            defaults={
                'desired_spec': {'connection': 'test'},
                'api_version': 'wiring.githedgehog.com/v1beta1',
                'desired_commit': 'abcd1234'
            }
        )
        logger.info(f"✅ Successfully created get_or_create resource: {test_resource_2.id} (created: {created})")
        
        # Test 3: Verify all required fields have values
        logger.info("Test 3: Verifying required fields have proper values")
        
        critical_fields = [
            'managed_file_path', 'file_hash', 'sync_direction', 'conflict_status',
            'conflict_details', 'sync_metadata', 'external_modifications'
        ]
        
        for resource in [test_resource_1, test_resource_2]:
            logger.info(f"Checking resource {resource.id}:")
            for field_name in critical_fields:
                value = getattr(resource, field_name)
                if value is None:
                    logger.error(f"  ❌ {field_name}: NULL (constraint violation!)")
                    return False
                else:
                    logger.info(f"  ✅ {field_name}: {repr(value)}")
        
        # Cleanup test resources
        test_resource_1.delete()
        test_resource_2.delete()
        if created:
            fabric.delete()
        
        logger.info("✅ All tests passed! HedgehogResource creation is working properly.")
        return True
        
    except Exception as e:
        logger.error(f"❌ HedgehogResource creation test failed: {str(e)}")
        return False


def apply_migration_fix():
    """Apply the database constraint fix migration"""
    logger.info("=== Applying Database Constraint Fix Migration ===")
    
    try:
        # Check if migration exists
        migration_file = '/opt/netbox/netbox_hedgehog/migrations/0022_fix_not_null_constraint_violations.py'
        if not os.path.exists(migration_file):
            logger.error(f"❌ Migration file not found: {migration_file}")
            logger.error("Please ensure the migration file is properly deployed to the container.")
            return False
        
        # Apply the migration
        logger.info("Applying migration netbox_hedgehog.0022...")
        call_command('migrate', 'netbox_hedgehog', verbosity=2)
        
        logger.info("✅ Migration applied successfully")
        return True
        
    except Exception as e:
        logger.error(f"❌ Migration failed: {str(e)}")
        return False


def rollback_migration():
    """Rollback the constraint fix migration"""
    logger.info("=== Rolling Back Database Constraint Fix Migration ===")
    
    try:
        logger.info("Rolling back to migration 0021...")
        call_command('migrate', 'netbox_hedgehog', '0021', verbosity=2)
        
        logger.info("✅ Migration rolled back successfully")
        return True
        
    except Exception as e:
        logger.error(f"❌ Rollback failed: {str(e)}")
        return False


def validate_sync_functionality():
    """Test that sync functionality works after the fix"""
    logger.info("=== Validating Sync Functionality ===")
    
    try:
        # Get a real fabric to test with
        fabric = HedgehogFabric.objects.first()
        if not fabric:
            logger.info("No fabrics found, creating test fabric...")
            fabric = HedgehogFabric.objects.create(
                name='validation-fabric',
                description='Fabric for sync validation',
                kubernetes_server='https://validation.k8s.cluster:6443'
            )
        
        logger.info(f"Using fabric: {fabric.name}")
        
        # Test the exact code paths that were failing
        logger.info("Testing sync_actual_state pattern...")
        
        # Simulate creating orphaned resource (the code that was failing)
        kind = 'Server'
        name = 'test-validation-server'
        namespace = 'default'
        
        test_resource = HedgehogResource.objects.create(
            fabric=fabric,
            kind=kind,
            name=name,
            namespace=namespace,
            api_version='wiring.githedgehog.com/v1beta1',
            actual_spec={'spec': 'test'},
            actual_status={'status': 'test'},
            actual_resource_version='v123',
            actual_updated=timezone.now(),
            labels={'test': 'validation'},
            annotations={'validation': 'sync-test'}
        )
        
        logger.info(f"✅ Successfully created validation resource: {test_resource.id}")
        
        # Verify the resource has all required fields populated
        required_fields = {
            'managed_file_path': str,
            'file_hash': str, 
            'sync_direction': str,
            'conflict_status': str,
            'conflict_details': dict,
            'sync_metadata': dict,
            'external_modifications': list
        }
        
        all_good = True
        for field_name, expected_type in required_fields.items():
            value = getattr(test_resource, field_name)
            if value is None:
                logger.error(f"  ❌ {field_name}: NULL")
                all_good = False
            elif not isinstance(value, expected_type):
                logger.error(f"  ❌ {field_name}: Wrong type {type(value)}, expected {expected_type}")
                all_good = False
            else:
                logger.info(f"  ✅ {field_name}: {repr(value)}")
        
        # Cleanup
        test_resource.delete()
        
        if all_good:
            logger.info("✅ Sync functionality validation passed!")
            return True
        else:
            logger.error("❌ Sync functionality validation failed!")
            return False
            
    except Exception as e:
        logger.error(f"❌ Sync functionality validation failed: {str(e)}")
        return False


def main():
    """Main function to handle command line arguments"""
    if len(sys.argv) != 2:
        print(__doc__)
        sys.exit(1)
    
    command = sys.argv[1].lower()
    
    if command == '--test':
        logger.info("🔍 Testing current database state...")
        has_defaults = check_current_database_state()
        
        if has_defaults:
            logger.info("✅ Database constraints appear to be fixed")
            success = test_hedgehogresource_creation()
            sys.exit(0 if success else 1)
        else:
            logger.info("❌ Database constraints need to be fixed")
            success = test_hedgehogresource_creation()
            sys.exit(1)
            
    elif command == '--apply':
        logger.info("🔧 Applying database constraint fix...")
        
        # Check current state
        has_defaults = check_current_database_state()
        if has_defaults:
            logger.info("✅ Fix already applied, validating...")
            success = test_hedgehogresource_creation()
            sys.exit(0 if success else 1)
        
        # Apply fix
        if apply_migration_fix():
            logger.info("✅ Fix applied successfully, validating...")
            success = test_hedgehogresource_creation()
            sys.exit(0 if success else 1)
        else:
            logger.error("❌ Failed to apply fix")
            sys.exit(1)
            
    elif command == '--validate':
        logger.info("🧪 Validating database constraint fix...")
        
        # Check database state
        has_defaults = check_current_database_state()
        if not has_defaults:
            logger.error("❌ Fix has not been applied yet. Run with --apply first.")
            sys.exit(1)
        
        # Test resource creation
        creation_success = test_hedgehogresource_creation()
        
        # Test sync functionality
        sync_success = validate_sync_functionality()
        
        if creation_success and sync_success:
            logger.info("🎉 All validations passed! Database constraints are fixed and sync should work.")
            sys.exit(0)
        else:
            logger.error("❌ Some validations failed.")
            sys.exit(1)
            
    elif command == '--rollback':
        logger.info("↩️  Rolling back database constraint fix...")
        
        if rollback_migration():
            logger.info("✅ Rollback completed")
            sys.exit(0)
        else:
            logger.error("❌ Rollback failed")  
            sys.exit(1)
            
    else:
        print(f"Unknown command: {command}")
        print(__doc__)
        sys.exit(1)


if __name__ == '__main__':
    main()