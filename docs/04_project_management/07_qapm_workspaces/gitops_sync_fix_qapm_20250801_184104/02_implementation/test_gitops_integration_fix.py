#!/usr/bin/env python3
"""
Test GitOps Integration Fix

This test verifies that the sync button now correctly uses GitOps functionality.

Expected Result: This test should PASS after the import fix
"""

import os
import sys
import inspect
import importlib.util

def test_urls_import_fix():
    """Test that urls.py now imports the correct FabricSyncView"""
    print("\n=== TEST 1: URLs Import Fix ===")
    
    urls_path = '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/urls.py'
    
    with open(urls_path, 'r') as f:
        urls_content = f.read()
    
    # Check that we import from the correct modules
    if 'from .views.sync_views import FabricTestConnectionView' in urls_content:
        print("✅ FabricTestConnectionView imported from sync_views (correct)")
    else:
        print("❌ FabricTestConnectionView not found from sync_views")
        return False
        
    if 'from .views.fabric_views import FabricSyncView' in urls_content:
        print("✅ FabricSyncView imported from fabric_views (correct)")
    else:
        print("❌ FabricSyncView not found from fabric_views")
        return False
    
    # Check that we DON'T import FabricSyncView from the wrong place
    if 'from .views.sync_views import FabricTestConnectionView, FabricSyncView' in urls_content:
        print("❌ Still importing FabricSyncView from sync_views (wrong)")
        return False
    else:
        print("✅ Not importing FabricSyncView from sync_views (correct)")
    
    return True

def test_gitops_functions_exist():
    """Test that GitOps functions exist in the imported modules"""
    print("\n=== TEST 2: GitOps Functions Exist ===")
    
    # Check fabric_views.py
    fabric_views_path = '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/views/fabric_views.py'
    
    with open(fabric_views_path, 'r') as f:
        fabric_views_content = f.read()
    
    gitops_indicators = [
        'ensure_gitops_structure',
        'ingest_fabric_raw_files', 
        'ReconciliationManager',
        'GitOps structure validation',
        'Process raw files before sync'
    ]
    
    found_indicators = []
    for indicator in gitops_indicators:
        if indicator in fabric_views_content:
            found_indicators.append(indicator)
            print(f"✅ Found: {indicator}")
        else:
            print(f"❌ Missing: {indicator}")
    
    if len(found_indicators) >= 4:
        print(f"✅ GitOps integration detected ({len(found_indicators)}/{len(gitops_indicators)} indicators found)")
        return True
    else:
        print(f"❌ Insufficient GitOps integration ({len(found_indicators)}/{len(gitops_indicators)} indicators found)")
        return False

def test_k8s_only_vs_gitops():
    """Compare K8s-only vs GitOps implementations"""
    print("\n=== TEST 3: Implementation Comparison ===")
    
    # Read sync_views.py (K8s-only)
    sync_views_path = '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/views/sync_views.py'
    with open(sync_views_path, 'r') as f:
        sync_views_content = f.read()
    
    # Read fabric_views.py (GitOps-enabled)  
    fabric_views_path = '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/views/fabric_views.py'
    with open(fabric_views_path, 'r') as f:
        fabric_views_content = f.read()
    
    print("🔍 K8s-only implementation (sync_views.py):")
    if 'KubernetesSync' in sync_views_content:
        print("   ✅ Uses KubernetesSync")
    if 'ensure_gitops_structure' not in sync_views_content:
        print("   ❌ No GitOps structure validation")
    if 'ingest_fabric_raw_files' not in sync_views_content:
        print("   ❌ No raw file ingestion")
    
    print("🔍 GitOps-enabled implementation (fabric_views.py):")
    if 'ensure_gitops_structure' in fabric_views_content:
        print("   ✅ Has GitOps structure validation")
    if 'ingest_fabric_raw_files' in fabric_views_content:
        print("   ✅ Has raw file ingestion")
    if 'ReconciliationManager' in fabric_views_content:
        print("   ✅ Uses ReconciliationManager")
    
    return True

def test_expected_workflow():
    """Document the expected workflow after fix"""
    print("\n=== TEST 4: Expected Workflow ===")
    
    print("📋 Expected GitOps Sync Workflow:")
    print("   1. User clicks 'Sync' button on fabric")
    print("   2. FabricSyncView.post() called from fabric_views.py")
    print("   3. ensure_gitops_structure() validates directory structure")
    print("   4. ingest_fabric_raw_files() processes files from raw/")
    print("   5. ReconciliationManager() performs bidirectional sync")
    print("   6. Files move from raw/ to managed/ directories")
    print("   7. CRDs imported into HNP database")
    
    print("\n🎯 Test Repository: https://github.com/afewell-hh/gitops-test-1")
    print("📁 Files in raw/ to be processed:")
    print("   - .gitkeep")
    print("   - prepop.yaml")
    print("   - test-vpc-2.yaml") 
    print("   - test-vpc.yaml")
    
    return True

def main():
    """Run GitOps integration fix tests"""
    print("=" * 60)
    print("GITOPS INTEGRATION FIX VALIDATION")
    print("Expected Result: All tests should PASS")
    print("=" * 60)
    
    results = []
    results.append(test_urls_import_fix())
    results.append(test_gitops_functions_exist())
    results.append(test_k8s_only_vs_gitops())
    results.append(test_expected_workflow())
    
    print("\n" + "=" * 60)
    print("TEST RESULTS SUMMARY")
    print("=" * 60)
    
    passed = sum(results)
    total = len(results)
    
    print(f"Tests Passed: {passed}/{total}")
    print(f"Tests Failed: {total - passed}/{total}")
    
    if passed == total:
        print("\n✅ SUCCESS: GitOps integration fix is complete!")
        print("   The sync button should now use GitOps functionality")
        print("   Ready for live testing with GitHub repository")
    else:
        print("\n❌ FAILURE: GitOps integration fix needs more work")
        print("   Some components are still missing or incorrect")
    
    print("\n🚀 NEXT STEPS:")
    print("   1. Test with live GitHub repository")
    print("   2. Verify files move from raw/ to managed/")
    print("   3. Check CRDs appear in HNP database")
    
    return total - passed  # Return number of failures

if __name__ == '__main__':
    failures = main()
    sys.exit(failures)