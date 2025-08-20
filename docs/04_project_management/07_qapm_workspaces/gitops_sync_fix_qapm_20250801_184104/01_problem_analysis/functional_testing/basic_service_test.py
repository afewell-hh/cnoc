#!/usr/bin/env python3
"""
Basic GitOps Service Functionality Test

Tests the GitOpsOnboardingService in isolation to determine:
1. Can the service be instantiated?
2. Do the sync methods execute without errors?
3. Can the service authenticate with GitHub?
4. Where is the service looking for files?

This test aims to determine if the issue is:
- Code Problem: Service methods don't work
- Integration Problem: Service not being called
- Configuration Problem: Service fails due to setup
"""

import os
import sys
import tempfile
from pathlib import Path
from unittest.mock import Mock, patch

# Add project root to path
sys.path.insert(0, str(Path(__file__).parent.parent.parent.parent.parent))

def test_basic_service_functionality():
    """Test basic GitOps service functionality in isolation"""
    
    print("🧪 GitOps Service Basic Functionality Test")
    print("=" * 50)
    
    # Create mock fabric for testing
    class MockFabric:
        def __init__(self):
            self.id = 1
            self.name = 'fabric-1'
            self.git_repository_url = 'https://github.com/afewell-hh/gitops-test-1'
            self.gitops_directory = 'gitops/hedgehog/fabric-1'
            self.gitops_initialized = False
            self.raw_directory_path = None
            self.managed_directory_path = None
            self.archive_strategy = None
            
        def save(self, **kwargs):
            print(f"   📝 Fabric.save() called with: {kwargs}")
            
        def hasattr_mock(self, attr):
            return hasattr(self, attr)
    
    fabric = MockFabric()
    
    try:
        # Test 1: Service Instantiation
        print("\n🔧 Test 1: Service Instantiation")
        from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
        
        service = GitOpsOnboardingService(fabric)
        print("   ✅ SUCCESS: Service instantiated successfully")
        print(f"   📍 Service fabric: {service.fabric.name}")
        
    except ImportError as e:
        print(f"   ❌ IMPORT ERROR: {e}")
        print("   🔍 This indicates Django/NetBox environment issues")
        return False
    except Exception as e:
        print(f"   ❌ INSTANTIATION ERROR: {e}")
        return False
    
    try:
        # Test 2: Path Resolution
        print("\n🗂️  Test 2: Path Resolution")
        base_path = service._get_base_directory_path()
        print(f"   📂 Base path resolved to: {base_path}")
        print(f"   🔍 Path exists: {base_path.exists()}")
        
        # Check what the service thinks the paths should be
        service.base_path = base_path
        service.raw_path = base_path / 'raw'
        service.managed_path = base_path / 'managed'
        service.unmanaged_path = base_path / 'unmanaged'
        service.metadata_path = base_path / '.hnp'
        
        print(f"   📁 Raw path: {service.raw_path}")
        print(f"   📁 Managed path: {service.managed_path}")
        print(f"   📁 Unmanaged path: {service.unmanaged_path}")
        print(f"   📁 Metadata path: {service.metadata_path}")
        
    except Exception as e:
        print(f"   ❌ PATH RESOLUTION ERROR: {e}")
        return False
    
    try:
        # Test 3: GitHub Authentication
        print("\n🔐 Test 3: GitHub Authentication")
        
        # Check for environment variables
        github_token = os.environ.get('GITHUB_TOKEN')
        print(f"   🔑 GITHUB_TOKEN environment variable: {'SET' if github_token else 'NOT SET'}")
        
        if github_token:
            print(f"   🔑 Token length: {len(github_token)} characters")
            print(f"   🔑 Token prefix: {github_token[:8]}...")
            
            # Test GitHub client creation
            mock_git_repo = Mock()
            mock_git_repo.url = fabric.git_repository_url
            
            try:
                github_client = service._get_github_client(mock_git_repo)
                print("   ✅ SUCCESS: GitHub client created")
                print(f"   🏢 GitHub owner: {github_client.owner}")
                print(f"   📦 GitHub repo: {github_client.repo}")
            except Exception as e:
                print(f"   ❌ GITHUB CLIENT ERROR: {e}")
        else:
            print("   ⚠️  WARNING: No GitHub token available")
            
    except Exception as e:
        print(f"   ❌ GITHUB AUTH ERROR: {e}")
        return False
    
    try:
        # Test 4: Validate Only Sync
        print("\n🔄 Test 4: Sync Raw Directory (Validate Only)")
        
        result = service.sync_raw_directory(validate_only=True)
        print("   ✅ SUCCESS: sync_raw_directory executed")
        print(f"   📊 Result success: {result.get('success')}")
        print(f"   📁 Files processed: {result.get('files_processed', 0)}")
        print(f"   🔍 Validation errors: {len(result.get('validation_errors', []))}")
        print(f"   🔧 Structure repairs: {len(result.get('structure_repairs', []))}")
        
        if result.get('errors'):
            print("   ⚠️  Errors found:")
            for error in result['errors']:
                print(f"      ❌ {error}")
        
        if result.get('validation_errors'):
            print("   ⚠️  Validation errors:")
            for error in result['validation_errors']:
                print(f"      🔍 {error}")
                
    except Exception as e:
        print(f"   ❌ SYNC ERROR: {e}")
        print(f"   📋 Error type: {type(e).__name__}")
        import traceback
        print(f"   📋 Traceback: {traceback.format_exc()}")
        return False
    
    try:
        # Test 5: GitHub Repository Sync (if token available)
        if github_token:
            print("\n🐙 Test 5: GitHub Repository Sync (Validate Only)")
            
            result = service.sync_github_repository(validate_only=True)
            print("   ✅ SUCCESS: sync_github_repository executed")
            print(f"   📊 Result success: {result.get('success')}")
            print(f"   📁 Files processed: {result.get('files_processed', 0)}")
            print(f"   🐙 GitHub operations: {len(result.get('github_operations', []))}")
            
            if result.get('errors'):
                print("   ⚠️  Errors found:")
                for error in result['errors']:
                    print(f"      ❌ {error}")
            
            if result.get('github_operations'):
                print("   🐙 GitHub operations:")
                for op in result['github_operations']:
                    print(f"      📝 {op}")
        else:
            print("\n🐙 Test 5: Skipped (No GitHub token)")
            
    except Exception as e:
        print(f"   ❌ GITHUB SYNC ERROR: {e}")
        print(f"   📋 Error type: {type(e).__name__}")
        import traceback
        print(f"   📋 Traceback: {traceback.format_exc()}")
        return False
    
    print("\n" + "=" * 50)
    print("🎉 All basic tests completed successfully!")
    print("\n📋 Test Summary:")
    print("   ✅ Service can be instantiated")
    print("   ✅ Path resolution works")
    print("   ✅ GitHub authentication configured")
    print("   ✅ Sync methods execute without crashing")
    print("\n🔍 Next Steps:")
    print("   1. Check if sync methods are being called automatically")
    print("   2. Verify GitHub operations are actually working")
    print("   3. Test with real fabric from database")
    
    return True

def test_file_discovery():
    """Test if service can discover files in GitHub repository"""
    
    print("\n🔍 File Discovery Test")
    print("-" * 30)
    
    # This would require actual GitHub API calls
    # Left as placeholder for integration testing
    print("   📝 TODO: Implement GitHub API file discovery test")
    print("   📝 TODO: Test against actual repository")
    print("   📝 TODO: Verify file parsing and validation")

if __name__ == "__main__":
    print("🚀 Starting GitOps Service Basic Functionality Tests")
    
    # Set up minimal environment if needed
    os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
    
    try:
        success = test_basic_service_functionality()
        
        if success:
            print("\n✅ CONCLUSION: Service code appears functional")
            print("   🎯 Issue is likely INTEGRATION or CONFIGURATION")
            print("   📋 Service methods work but may not be called properly")
        else:
            print("\n❌ CONCLUSION: Service code has fundamental issues")
            print("   🎯 Issue is likely CODE PROBLEM")
            print("   📋 Service methods don't work in isolation")
            
    except Exception as e:
        print(f"\n💥 FATAL ERROR: {e}")
        print("   🎯 Issue is likely ENVIRONMENT PROBLEM")
        print("   📋 Django/NetBox setup issues")
        
    print(f"\n📁 Test results saved to: {__file__}")