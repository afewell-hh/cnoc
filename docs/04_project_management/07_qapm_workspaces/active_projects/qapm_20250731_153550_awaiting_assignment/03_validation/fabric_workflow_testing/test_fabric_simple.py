#!/usr/bin/env python3
"""
Simple test to find the fabric and test GitOps sync
"""

import subprocess
import json

def run_in_netbox(cmd):
    """Run a command in the NetBox Docker container"""
    full_cmd = f'sudo docker exec netbox-docker-netbox-1 python -c "{cmd}"'
    result = subprocess.run(full_cmd, shell=True, capture_output=True, text=True)
    return result.stdout, result.stderr, result.returncode

def test_fabric_exists():
    """Test if fabric exists for gitops-test-1"""
    print("Testing fabric configuration...")
    
    cmd = '''
import os, django
os.environ.setdefault("DJANGO_SETTINGS_MODULE", "netbox.settings")
django.setup()

from netbox_hedgehog.models import HedgehogFabric

fabrics = HedgehogFabric.objects.all()
print(f"Total fabrics: {fabrics.count()}")

for fabric in fabrics:
    print(f"Fabric: {fabric.name}")
    if fabric.git_repository:
        print(f"  Repo: {fabric.git_repository.url}")
        print(f"  GitOps Dir: {fabric.gitops_directory}")
        if "gitops-test-1" in fabric.git_repository.url:
            print(f"  >>> FOUND TARGET FABRIC: {fabric.name}")
    else:
        print(f"  No repository")
'''
    
    stdout, stderr, returncode = run_in_netbox(cmd)
    print("STDOUT:")
    print(stdout)
    if stderr:
        print("STDERR:")
        print(stderr)
    print(f"Return code: {returncode}")

def test_github_access():
    """Test GitHub access for the fabric"""
    print("\nTesting GitHub access...")
    
    cmd = '''
import os, django
os.environ.setdefault("DJANGO_SETTINGS_MODULE", "netbox.settings")
django.setup()

from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService

# Find the target fabric
fabric = None
for f in HedgehogFabric.objects.all():
    if f.git_repository and "gitops-test-1" in f.git_repository.url:
        fabric = f
        break

if fabric:
    print(f"Testing fabric: {fabric.name}")
    print(f"GitOps directory: {fabric.gitops_directory}")
    
    # Test onboarding service
    try:
        onboarding_service = GitOpsOnboardingService(fabric)
        github_client = onboarding_service._get_github_client(fabric.git_repository)
        
        # Check raw directory
        raw_path = f"{fabric.gitops_directory}/raw"
        print(f"Checking raw directory: {raw_path}")
        
        raw_contents = github_client.get_directory_contents(raw_path)
        print(f"Files in raw: {len(raw_contents)}")
        
        for file_info in raw_contents:
            print(f"  - {file_info.get('name')} ({file_info.get('type')})")
            
    except Exception as e:
        print(f"GitHub access failed: {e}")
        import traceback
        traceback.print_exc()
else:
    print("No target fabric found")
'''
    
    stdout, stderr, returncode = run_in_netbox(cmd)
    print("STDOUT:")
    print(stdout)
    if stderr:
        print("STDERR:")
        print(stderr)
    print(f"Return code: {returncode}")

def test_sync_execution():
    """Test actual sync execution"""
    print("\nTesting sync execution...")
    
    cmd = '''
import os, django
os.environ.setdefault("DJANGO_SETTINGS_MODULE", "netbox.settings")
django.setup()

from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService

# Find the target fabric
fabric = None
for f in HedgehogFabric.objects.all():
    if f.git_repository and "gitops-test-1" in f.git_repository.url:
        fabric = f
        break

if fabric:
    print(f"Running sync for fabric: {fabric.name}")
    
    try:
        onboarding_service = GitOpsOnboardingService(fabric)
        
        # Try validation first
        print("Running validation...")
        validation_result = onboarding_service.sync_github_repository(validate_only=True)
        print(f"Validation success: {validation_result.get('success')}")
        
        if validation_result.get('error'):
            print(f"Validation error: {validation_result['error']}")
        
        # Try actual sync
        print("Running actual sync...")
        sync_result = onboarding_service.sync_github_repository(validate_only=False)
        print(f"Sync success: {sync_result.get('success')}")
        print(f"Files processed: {sync_result.get('files_processed', 0)}")
        
        if sync_result.get('error'):
            print(f"Sync error: {sync_result['error']}")
            
        operations = sync_result.get('github_operations', [])
        print(f"GitHub operations: {len(operations)}")
        for op in operations:
            print(f"  - {op}")
            
    except Exception as e:
        print(f"Sync execution failed: {e}")
        import traceback
        traceback.print_exc()
else:
    print("No target fabric found")
'''
    
    stdout, stderr, returncode = run_in_netbox(cmd)
    print("STDOUT:")
    print(stdout)
    if stderr:
        print("STDERR:")
        print(stderr)
    print(f"Return code: {returncode}")

if __name__ == "__main__":
    print("CRITICAL MISSION: Test actual FGD synchronization with gitops-test-1")
    print("=" * 80)
    
    test_fabric_exists()
    test_github_access()
    test_sync_execution()
    
    print("\n" + "=" * 80)
    print("TEST COMPLETE")