#!/usr/bin/env python3
"""
HIVE MIND FABRIC CONFIGURATION FIX

Root Cause: Fabric model git_repository ForeignKey field is None, 
but GitOpsOnboardingService expects a GitRepository model instance.

Solution: Create GitRepository instance from fabric's legacy git_repository_url
and link them together.

This fixes the core workflow execution gap identified in issue #6.
"""

import os
import sys

def fix_fabric_gitrepository_configuration():
    """Fix the fabric GitRepository configuration that's causing FGD sync failures."""
    
    print("🔧 HIVE MIND: Fixing Fabric GitRepository Configuration")
    print("=" * 50)
    
    try:
        # Setup Django environment
        sys.path.insert(0, '.')
        os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
        
        import django
        django.setup()
        
        from netbox_hedgehog.models import HedgehogFabric, GitRepository
        from django.contrib.auth import get_user_model
        
        User = get_user_model()
        
        # Get the FGD Sync Validation Fabric (ID: 35)
        try:
            fabric = HedgehogFabric.objects.get(id=35)
            print(f"✅ Found target fabric: {fabric.name} (ID: {fabric.id})")
        except HedgehogFabric.DoesNotExist:
            print("❌ ERROR: Fabric with ID 35 not found")
            return False
            
        # Check current configuration
        print(f"📊 Current Configuration:")
        print(f"  - git_repository (FK): {fabric.git_repository}")
        print(f"  - git_repository_url (legacy): {fabric.git_repository_url}")
        print(f"  - gitops_directory: {fabric.gitops_directory}")
        
        # Check if fabric already has GitRepository configured
        if fabric.git_repository:
            print(f"✅ Fabric already has GitRepository configured: {fabric.git_repository}")
            print("   No fix needed - problem may be elsewhere")
            return True
            
        # Check if fabric has legacy git_repository_url
        if not fabric.git_repository_url:
            print("❌ ERROR: Fabric has no git_repository_url to migrate from")
            return False
            
        print(f"🔄 FIXING: Creating GitRepository instance from legacy URL...")
        
        # Check if GitRepository already exists for this URL
        existing_repo = GitRepository.objects.filter(url=fabric.git_repository_url).first()
        
        if existing_repo:
            print(f"✅ Found existing GitRepository: {existing_repo.name}")
            git_repo = existing_repo
        else:
            print(f"🆕 Creating new GitRepository instance...")
            
            # Get GitHub token from environment
            github_token = os.environ.get('GITHUB_TOKEN') or os.environ.get('GH_TOKEN')
            if not github_token:
                print("❌ ERROR: GITHUB_TOKEN environment variable not set")
                return False
                
            # Create new GitRepository instance
            git_repo = GitRepository.objects.create(
                name=f"{fabric.name} Repository",
                url=fabric.git_repository_url,
                provider='github' if 'github.com' in fabric.git_repository_url else 'generic',
                authentication_type='token',
                default_branch='main',
                is_private=True  # Assume private for safety
            )
            
            # Set credentials (encrypted)
            credentials = {
                'token': github_token,
                'username': 'token'  # For GitHub, username is 'token' when using PAT
            }
            git_repo.set_credentials(credentials)
            
            print(f"✅ Created GitRepository: {git_repo.name} (ID: {git_repo.id})")
        
        # Link GitRepository to Fabric
        fabric.git_repository = git_repo
        fabric.save(update_fields=['git_repository'])
        
        print(f"🔗 Linked Fabric to GitRepository")
        print(f"   Fabric: {fabric.name} -> GitRepository: {git_repo.name}")
        
        # Validate the fix
        fabric.refresh_from_db()
        if fabric.git_repository:
            print(f"✅ VALIDATION: Fabric.git_repository = {fabric.git_repository}")
            print(f"✅ VALIDATION: Repository URL = {fabric.git_repository.url}")
            
            # Test repository access
            try:
                test_result = git_repo.test_connection()
                if test_result.get('success'):
                    print(f"✅ VALIDATION: Repository connection test PASSED")
                else:
                    print(f"⚠️  VALIDATION: Repository connection test failed: {test_result.get('error')}")
            except Exception as e:
                print(f"⚠️  VALIDATION: Could not test repository connection: {e}")
            
            print("\n🎯 ROOT CAUSE FIXED!")
            print("   Fabric now has proper GitRepository model instance")
            print("   GitOpsOnboardingService should now work correctly")
            return True
        else:
            print("❌ VALIDATION FAILED: Fabric.git_repository is still None")
            return False
            
    except Exception as e:
        import traceback
        print(f"❌ CRITICAL ERROR: {e}")
        print("Full traceback:")
        print(traceback.format_exc())
        return False

if __name__ == "__main__":
    success = fix_fabric_gitrepository_configuration()
    exit(0 if success else 1)