#!/usr/bin/env python3
"""
Test Script for GitHub Issue #1 - GitOps Directory Fix
Tests that pre-existing YAML files are processed during fabric creation
"""

import os
import sys
import django
import tempfile
import shutil
from pathlib import Path

# Setup Django environment
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

from netbox_hedgehog.models import HedgehogFabric, GitRepository
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
from netbox_hedgehog.utils.fabric_creation_workflow import UnifiedFabricCreationWorkflow
from django.contrib.auth.models import User

def create_test_yaml_files(test_dir):
    """Create test YAML files in gitops directory root"""
    
    # Sample VPC YAML
    vpc_yaml = """
apiVersion: vpc.hedgehog.com/v1alpha2
kind: VPC
metadata:
  name: test-vpc-fix
  namespace: default
spec:
  vni: 1001
  subnet: "10.1.0.0/24"
"""

    # Sample Connection YAML
    connection_yaml = """
apiVersion: wiring.hedgehog.com/v1alpha2
kind: Connection
metadata:
  name: test-connection-fix
  namespace: default
spec:
  spine:
    port: "Ethernet1"
  leaf:
    port: "Ethernet48"
"""

    # Create files in gitops directory root (this is the problem we're fixing)
    vpc_file = test_dir / "test-vpc-fix.yaml"
    connection_file = test_dir / "test-connection-fix.yaml"
    
    with open(vpc_file, 'w') as f:
        f.write(vpc_yaml)
    
    with open(connection_file, 'w') as f:
        f.write(connection_yaml)
    
    print(f"✅ Created test YAML files:")
    print(f"   - {vpc_file}")
    print(f"   - {connection_file}")
    
    return [vpc_file, connection_file]

def validate_file_processing(test_dir, fabric):
    """Validate that files were processed correctly"""
    
    print("\n🔍 Validating file processing...")
    
    # Check if original files are archived
    original_files_exist = []
    for pattern in ["test-vpc-fix.yaml", "test-connection-fix.yaml"]:
        files = list(test_dir.glob(pattern))
        if files:
            original_files_exist.extend(files)
    
    if original_files_exist:
        print(f"❌ Original files still exist (should be archived): {original_files_exist}")
        return False
    else:
        print("✅ Original files properly archived")
    
    # Check if files exist in managed directory structure
    managed_dir = test_dir / "managed"
    if not managed_dir.exists():
        print("❌ Managed directory does not exist")
        return False
    
    # Look for processed files in managed structure
    vpc_files = list(managed_dir.rglob("*vpc*"))
    connection_files = list(managed_dir.rglob("*connection*"))
    
    print(f"📁 Found files in managed structure:")
    print(f"   VPC files: {vpc_files}")
    print(f"   Connection files: {connection_files}")
    
    if not vpc_files or not connection_files:
        print("❌ Files not found in managed directory structure")
        return False
    
    print("✅ Files successfully processed into managed directory structure")
    return True

def test_gitops_fix():
    """Main test function for GitHub Issue #1 fix"""
    
    print("🚀 Testing GitHub Issue #1 - GitOps Directory Fix")
    print("=" * 60)
    
    # Create temporary test directory
    with tempfile.TemporaryDirectory() as temp_dir:
        test_dir = Path(temp_dir) / "gitops-test"
        test_dir.mkdir(parents=True)
        
        print(f"📂 Using test directory: {test_dir}")
        
        # Step 1: Create test YAML files in gitops directory root
        print("\n📝 Step 1: Creating test YAML files in directory root")
        test_files = create_test_yaml_files(test_dir)
        
        # Verify files are in root
        root_files = [f for f in test_dir.iterdir() if f.suffix in ['.yaml', '.yml']]
        print(f"   Files in root: {len(root_files)}")
        
        # Remove existing test fabric and repository if they exist
        try:
            HedgehogFabric.objects.filter(name="GitOps-Fix-Test").delete()
            GitRepository.objects.filter(name="GitOps-Fix-Test-Repo").delete()
        except:
            pass
        
        # Step 2: Create test git repository
        print("\n🔧 Step 2: Creating test Git repository")
        user = User.objects.first()  # Use first available user
        if not user:
            print("❌ No user found - cannot proceed with test")
            return False
        
        git_repo = GitRepository.objects.create(
            name="GitOps-Fix-Test-Repo",
            url="file://" + str(test_dir),  # Use local file URL for testing
            provider="generic",
            authentication_type="none",
            created_by=user
        )
        print(f"✅ Created test Git repository: {git_repo.name}")
        
        # Step 3: Create fabric using UnifiedFabricCreationWorkflow (this triggers the fix)
        print("\n🏗️  Step 3: Creating fabric with GitOps integration")
        
        fabric_data = {
            'name': 'GitOps-Fix-Test',
            'description': 'Test fabric for GitHub Issue #1 fix',
            'status': 'active',
            'kubernetes_server': 'https://127.0.0.1:6443',
            'kubernetes_namespace': 'default',
            'sync_enabled': True,
            'sync_interval': 300
        }
        
        workflow = UnifiedFabricCreationWorkflow(user)
        result = workflow.create_fabric_with_git_repository(
            fabric_data=fabric_data,
            git_repo_id=git_repo.id,
            directory="/"
        )
        
        if not result.success:
            print(f"❌ Fabric creation failed: {result.error}")
            return False
        
        fabric = result.fabric
        print(f"✅ Created fabric: {fabric.name}")
        
        # Step 4: Validate file processing
        print("\n✅ Step 4: Validating file processing")
        
        # Check if GitOps initialization was successful
        integration_details = result.details.get('integration_details', {})
        print(f"   Integration success: {integration_details.get('success', False)}")
        
        # Validate files were processed
        processing_success = validate_file_processing(test_dir, fabric)
        
        # Step 5: Check fabric status
        print("\n📊 Step 5: Checking fabric status")
        fabric_fresh = HedgehogFabric.objects.get(id=fabric.id)
        print(f"   GitOps initialized: {getattr(fabric_fresh, 'gitops_initialized', 'N/A')}")
        print(f"   Raw directory path: {getattr(fabric_fresh, 'raw_directory_path', 'N/A')}")
        print(f"   Managed directory path: {getattr(fabric_fresh, 'managed_directory_path', 'N/A')}")
        
        # Final result
        print("\n" + "=" * 60)
        if processing_success:
            print("🎉 SUCCESS: GitHub Issue #1 fix is working correctly!")
            print("   ✅ Pre-existing YAML files were processed during fabric creation")
            print("   ✅ Files moved to opinionated directory structure")
            print("   ✅ Original files properly archived")
            return True
        else:
            print("❌ FAILED: GitHub Issue #1 fix is not working")
            print("   Files were not processed as expected")
            return False

if __name__ == "__main__":
    success = test_gitops_fix()
    sys.exit(0 if success else 1)