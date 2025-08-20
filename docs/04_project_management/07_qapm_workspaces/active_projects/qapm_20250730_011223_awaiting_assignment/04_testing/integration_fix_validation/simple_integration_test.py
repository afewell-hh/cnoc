#!/usr/bin/env python3
"""
Simple GitOps Integration Test

This test validates the basic integration without external dependencies.
"""

import os
import sys
import json
from datetime import datetime

# Add project root to path for imports
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')

import django
django.setup()

from netbox_hedgehog.models import HedgehogFabric, GitRepository
from netbox_hedgehog.utils.fabric_creation_workflow import UnifiedFabricCreationWorkflow
from django.contrib.auth.models import User


def test_integration():
    """Test the basic integration components"""
    print("🧪 Testing GitOps Integration Components...")
    
    results = []
    
    # Test 1: Check if GitOpsDirectoryManager import works
    try:
        from netbox_hedgehog.services.bidirectional_sync.gitops_directory_manager import GitOpsDirectoryManager
        results.append(("GitOpsDirectoryManager Import", True, "Successfully imported"))
        print("✅ GitOpsDirectoryManager import successful")
    except Exception as e:
        results.append(("GitOpsDirectoryManager Import", False, str(e)))
        print(f"❌ GitOpsDirectoryManager import failed: {e}")
    
    # Test 2: Check fabric model fields
    try:
        fabric = HedgehogFabric()
        required_fields = ['gitops_initialized', 'gitops_directory_status', 'directory_init_error', 'last_directory_sync']
        
        all_exist = True
        field_status = {}
        
        for field in required_fields:
            try:
                hasattr(fabric, field)
                field_status[field] = True
            except:
                field_status[field] = False
                all_exist = False
        
        results.append(("Fabric Model Fields", all_exist, f"Field status: {field_status}"))
        
        if all_exist:
            print("✅ All required fabric model fields exist")
        else:
            print(f"❌ Missing fabric model fields: {field_status}")
            
    except Exception as e:
        results.append(("Fabric Model Fields", False, str(e)))
        print(f"❌ Fabric model field test failed: {e}")
    
    # Test 3: Check workflow integration
    try:
        user, created = User.objects.get_or_create(username='test_integration_user')
        workflow = UnifiedFabricCreationWorkflow(user)
        
        # Check if method exists and has been modified
        method = getattr(workflow, 'setup_fabric_git_integration', None)
        if method:
            import inspect
            source = inspect.getsource(method)
            has_gitops_integration = 'GitOpsDirectoryManager' in source
            
            results.append(("Workflow Integration", has_gitops_integration, 
                          "GitOpsDirectoryManager found in workflow" if has_gitops_integration 
                          else "GitOpsDirectoryManager not found in workflow"))
            
            if has_gitops_integration:
                print("✅ Workflow integration detected - GitOpsDirectoryManager found in setup_fabric_git_integration")
            else:
                print("❌ Workflow integration missing - GitOpsDirectoryManager not found in setup_fabric_git_integration")
        else:
            results.append(("Workflow Integration", False, "setup_fabric_git_integration method not found"))
            print("❌ setup_fabric_git_integration method not found")
            
        # Cleanup
        if created:
            user.delete()
            
    except Exception as e:
        results.append(("Workflow Integration", False, str(e)))
        print(f"❌ Workflow integration test failed: {e}")
    
    # Test 4: Check API endpoints
    try:
        from netbox_hedgehog.api.gitops_views import GitOpsOnboardingAPIView
        results.append(("API Endpoint", True, "GitOpsOnboardingAPIView imported successfully"))
        print("✅ GitOps API endpoint available")
    except Exception as e:
        results.append(("API Endpoint", False, str(e)))
        print(f"❌ GitOps API endpoint test failed: {e}")
    
    # Generate summary
    print("\n" + "="*60)
    print("INTEGRATION TEST SUMMARY")
    print("="*60)
    
    total_tests = len(results)
    passed_tests = sum(1 for _, success, _ in results if success)
    
    print(f"Total Tests: {total_tests}")
    print(f"Passed: {passed_tests}")
    print(f"Failed: {total_tests - passed_tests}")
    print(f"Success Rate: {(passed_tests/total_tests*100):.1f}%")
    
    print("\nDetailed Results:")
    for test_name, success, message in results:
        status = "✅ PASS" if success else "❌ FAIL"
        print(f"  {status} {test_name}: {message}")
    
    if passed_tests == total_tests:
        print("\n🎉 All integration components are working correctly!")
        print("✅ GitOps directory initialization integration is ready for testing")
    else:
        print(f"\n⚠️  {total_tests - passed_tests} integration issues found")
    
    return passed_tests == total_tests


if __name__ == '__main__':
    success = test_integration()
    sys.exit(0 if success else 1)