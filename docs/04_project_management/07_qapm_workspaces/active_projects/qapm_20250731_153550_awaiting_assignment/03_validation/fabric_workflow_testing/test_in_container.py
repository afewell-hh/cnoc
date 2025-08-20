#!/usr/bin/env python3
"""
Test script to run inside the NetBox container
"""

import os
import django
import json
import traceback

# Set up Django
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

def test_fabric_configuration():
    """Test 1: Find the fabric for gitops-test-1"""
    print("=" * 60)
    print("TEST 1: FABRIC CONFIGURATION")
    print("=" * 60)
    
    try:
        from netbox_hedgehog.models import HedgehogFabric
        
        fabrics = HedgehogFabric.objects.all()
        print(f"Total fabrics found: {fabrics.count()}")
        
        target_fabric = None
        for fabric in fabrics:
            print(f"\nFabric: {fabric.name}")
            if fabric.git_repository:
                print(f"  Repository: {fabric.git_repository.url}")
                print(f"  GitOps Dir: {fabric.gitops_directory}")
                
                if 'gitops-test-1' in fabric.git_repository.url:
                    target_fabric = fabric
                    print(f"  *** FOUND TARGET FABRIC ***")
                    break
            else:
                print("  No repository configured")
        
        if target_fabric:
            return target_fabric
        else:
            print("\nERROR: No fabric found for gitops-test-1")
            return None
            
    except Exception as e:
        print(f"ERROR: {e}")
        traceback.print_exc()
        return None

def test_github_access(fabric):
    """Test 2: GitHub access and raw directory analysis"""
    print("\n" + "=" * 60)
    print("TEST 2: GITHUB ACCESS")
    print("=" * 60)
    
    if not fabric:
        print("ERROR: No fabric provided")
        return None
    
    try:
        from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
        
        print(f"Testing fabric: {fabric.name}")
        print(f"GitOps directory: {fabric.gitops_directory}")
        
        # Create onboarding service
        onboarding_service = GitOpsOnboardingService(fabric)
        
        # Test path calculations
        base_path = onboarding_service._get_base_directory_path()
        print(f"Base path: {base_path}")
        
        # Get GitHub client
        github_client = onboarding_service._get_github_client(fabric.git_repository)
        print("GitHub client created successfully")
        
        # Check raw directory
        raw_path = f"{fabric.gitops_directory}/raw"
        print(f"Checking raw directory: {raw_path}")
        
        raw_contents = github_client.get_directory_contents(raw_path)
        print(f"Files in raw directory: {len(raw_contents)}")
        
        for file_info in raw_contents:
            print(f"  - {file_info.get('name')} ({file_info.get('type')})")
        
        return {
            'onboarding_service': onboarding_service,
            'github_client': github_client,
            'raw_contents': raw_contents,
            'raw_path': raw_path
        }
        
    except Exception as e:
        print(f"ERROR: {e}")
        traceback.print_exc()
        return None

def test_sync_execution(fabric, github_data):
    """Test 3: Manual sync execution"""
    print("\n" + "=" * 60)
    print("TEST 3: SYNC EXECUTION")
    print("=" * 60)
    
    if not fabric or not github_data:
        print("ERROR: Missing fabric or GitHub data")
        return None
    
    try:
        onboarding_service = github_data['onboarding_service']
        
        # Test validation-only sync
        print("Running validation-only sync...")
        validation_result = onboarding_service.sync_github_repository(validate_only=True)
        print(f"Validation success: {validation_result.get('success')}")
        
        if validation_result.get('error'):
            print(f"Validation error: {validation_result['error']}")
        
        # Test actual sync
        print("\nRunning actual sync...")
        sync_result = onboarding_service.sync_github_repository(validate_only=False)
        print(f"Sync success: {sync_result.get('success')}")
        print(f"Files processed: {sync_result.get('files_processed', 0)}")
        
        if sync_result.get('error'):
            print(f"Sync error: {sync_result['error']}")
        
        operations = sync_result.get('github_operations', [])
        print(f"GitHub operations: {len(operations)}")
        for op in operations:
            print(f"  - {op}")
        
        return sync_result
        
    except Exception as e:
        print(f"ERROR: {e}")
        traceback.print_exc()
        return None

def analyze_workflow_issues(fabric, github_data, sync_result):
    """Test 4: Analyze why files aren't being processed"""
    print("\n" + "=" * 60)
    print("TEST 4: WORKFLOW ANALYSIS")
    print("=" * 60)
    
    if not fabric or not github_data:
        print("ERROR: Missing fabric or GitHub data")
        return
    
    try:
        raw_contents = github_data['raw_contents']
        print(f"Raw directory has {len(raw_contents)} files")
        
        if not raw_contents:
            print("ERROR: No files in raw directory")
            return
        
        # Test file content retrieval
        github_client = github_data['github_client']
        
        for file_info in raw_contents[:3]:  # Test first 3 files
            if file_info.get('type') == 'file':
                filename = file_info['name']
                try:
                    file_path = f"{fabric.gitops_directory}/raw/{filename}"
                    content = github_client.get_file_content(file_path)
                    print(f"Retrieved {filename}: {len(content)} bytes")
                except Exception as e:
                    print(f"Failed to retrieve {filename}: {e}")
        
        # Analyze sync result
        if sync_result:
            if sync_result.get('success') and sync_result.get('files_processed', 0) == 0:
                print("\nISSUE: Sync succeeded but no files were processed")
                print("This suggests files are not being detected or processed correctly")
            elif not sync_result.get('success'):
                print(f"\nISSUE: Sync failed with error: {sync_result.get('error')}")
        
        # Check for processing methods
        onboarding_service = github_data['onboarding_service']
        
        if hasattr(onboarding_service, 'process_raw_files'):
            print("Found process_raw_files method")
        else:
            print("No process_raw_files method found")
        
        if hasattr(onboarding_service, '_process_files_in_directory'):
            print("Found _process_files_in_directory method")
        else:
            print("No _process_files_in_directory method found")
            
    except Exception as e:
        print(f"ERROR: {e}")
        traceback.print_exc()

def main():
    """Run all tests"""
    print("CRITICAL MISSION: Test actual FGD synchronization")
    print("Repository: https://github.com/afewell-hh/gitops-test-1.git")
    print("Expected path: gitops/hedgehog/fabric-1")
    
    # Test 1: Find fabric
    fabric = test_fabric_configuration()
    
    # Test 2: GitHub access
    github_data = test_github_access(fabric)
    
    # Test 3: Sync execution
    sync_result = test_sync_execution(fabric, github_data)
    
    # Test 4: Analyze issues
    analyze_workflow_issues(fabric, github_data, sync_result)
    
    print("\n" + "=" * 60)
    print("ANALYSIS COMPLETE")
    print("=" * 60)
    
    # Summary
    if fabric:
        print(f"✓ Found fabric: {fabric.name}")
        print(f"✓ GitOps directory: {fabric.gitops_directory}")
    else:
        print("✗ No fabric found")
        return
    
    if github_data:
        raw_count = len(github_data['raw_contents'])
        print(f"✓ GitHub access working, {raw_count} files in raw directory")
    else:
        print("✗ GitHub access failed")
        return
    
    if sync_result:
        if sync_result.get('success'):
            files_processed = sync_result.get('files_processed', 0)
            if files_processed > 0:
                print(f"✓ Sync successful, processed {files_processed} files")
            else:
                print("⚠ Sync successful but no files processed - THIS IS THE ISSUE")
        else:
            print(f"✗ Sync failed: {sync_result.get('error')}")
    else:
        print("✗ Sync execution failed")

if __name__ == "__main__":
    main()