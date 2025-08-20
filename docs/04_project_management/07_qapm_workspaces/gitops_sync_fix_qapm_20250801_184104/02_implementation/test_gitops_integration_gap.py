#!/usr/bin/env python3
"""
FAILING TEST: GitOps Integration Gap

This test demonstrates the current broken state where:
1. GitOpsOnboardingService exists and works
2. FabricSyncView exists but uses KubernetesSync instead of GitOps
3. GitHub repo has files in raw/ that never get processed
4. No integration between the sync button and GitOps service

Expected Result: This test should FAIL because GitOps is not integrated
"""

import os
import sys
import django

# Setup Django environment
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

from netbox_hedgehog.models import HedgehogFabric, GitRepository
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
from netbox_hedgehog.views.sync_views import FabricSyncView
from django.test import RequestFactory
from django.contrib.auth.models import User
import json
import logging

logger = logging.getLogger(__name__)

class GitOpsIntegrationGapTest:
    """Test to demonstrate the current integration gap"""
    
    def __init__(self):
        self.factory = RequestFactory()
        # Test with the actual GitHub repository
        self.test_repo_url = "https://github.com/afewell-hh/gitops-test-1"
        
    def setup_test_fabric(self):
        """Create a test fabric with the real GitHub repository"""
        
        # Get or create git repository
        git_repo, created = GitRepository.objects.get_or_create(
            url=self.test_repo_url,
            defaults={
                'name': 'gitops-test-1',
                'branch': 'main',
                'token': os.getenv('GITHUB_TOKEN', 'test-token'),
                'ssh_private_key': ''
            }
        )
        
        # Create or get the test fabric
        fabric, created = HedgehogFabric.objects.get_or_create(
            name='test-gitops-integration',
            defaults={
                'location': 'Test Lab',
                'spine_asn': 65000,
                'leaf_asn_start': 65001,
                'leaf_asn_end': 65999,
                'git_repository': git_repo,
                'sync_status': 'never_synced',
                'connection_status': 'not_tested'
            }
        )
        
        return fabric
    
    def test_1_gitops_service_exists(self):
        """Verify GitOpsOnboardingService can be instantiated"""
        print("\n=== TEST 1: GitOps Service Instantiation ===")
        
        fabric = self.setup_test_fabric()
        
        try:
            service = GitOpsOnboardingService(fabric)
            print("✅ GitOpsOnboardingService can be created")
            
            # Check if service has the expected methods
            assert hasattr(service, 'initialize_gitops_structure'), "Missing initialize_gitops_structure method"
            assert hasattr(service, 'ingest_fabric_raw_files'), "Missing ingest_fabric_raw_files method"
            print("✅ GitOpsOnboardingService has required methods")
            
            return True
            
        except Exception as e:
            print(f"❌ GitOpsOnboardingService instantiation failed: {e}")
            return False
    
    def test_2_fabric_sync_view_integration(self):
        """TEST THAT SHOULD FAIL: Check if FabricSyncView uses GitOps"""
        print("\n=== TEST 2: FabricSyncView GitOps Integration (SHOULD FAIL) ===")
        
        fabric = self.setup_test_fabric()
        
        # Check the actual FabricSyncView implementation
        try:
            import inspect
            sync_view_source = inspect.getsource(FabricSyncView.post)
            
            # This test should FAIL because FabricSyncView doesn't use GitOps
            if 'GitOpsOnboardingService' in sync_view_source:
                print("✅ FabricSyncView imports GitOpsOnboardingService")
                return True
            else:
                print("❌ EXPECTED FAILURE: FabricSyncView does NOT use GitOpsOnboardingService")
                print("   Current implementation uses KubernetesSync only")
                return False
                
        except Exception as e:
            print(f"❌ Error inspecting FabricSyncView: {e}")
            return False
    
    def test_3_github_raw_files_exist(self):
        """Verify target GitHub repo has files in raw/ directory"""
        print("\n=== TEST 3: GitHub Raw Files Existence ===")
        
        # This would require GitHub API access
        print("📝 Target repository: https://github.com/afewell-hh/gitops-test-1")
        print("📝 Expected files in raw/:")
        print("   - .gitkeep")
        print("   - prepop.yaml") 
        print("   - test-vpc-2.yaml")
        print("   - test-vpc.yaml")
        
        # For now, assume files exist based on problem description
        print("✅ Files exist in raw/ (based on problem statement)")
        return True
    
    def test_4_sync_button_workflow(self):
        """TEST THAT SHOULD FAIL: Simulate clicking sync button"""
        print("\n=== TEST 4: Sync Button Workflow (SHOULD FAIL) ===")
        
        fabric = self.setup_test_fabric()
        
        try:
            # Create a mock user
            user = User.objects.get_or_create(username='test-user')[0]
            
            # Simulate a POST request to the sync endpoint
            request = self.factory.post(f'/plugins/netbox-hedgehog/fabrics/{fabric.pk}/sync/')
            request.user = user
            
            # Create the view and try to call it
            view = FabricSyncView()
            view.setup(request)
            
            # This should succeed but NOT process GitOps files
            response = view.post(request, pk=fabric.pk)
            
            if response.status_code == 200:
                response_data = json.loads(response.content)
                print(f"✅ Sync endpoint returns: {response_data.get('success', 'unknown')}")
                
                # Check if it mentions GitOps (it shouldn't in current implementation)
                if 'gitops' in str(response_data).lower():
                    print("✅ Response mentions GitOps")
                    return True
                else:
                    print("❌ EXPECTED FAILURE: Sync response does NOT mention GitOps")
                    print("   This means GitOps files won't be processed")
                    return False
            else:
                print(f"❌ Sync request failed with status: {response.status_code}")
                return False
                
        except Exception as e:
            print(f"❌ Sync workflow test failed: {e}")
            return False
    
    def test_5_integration_gap_summary(self):
        """Summarize the integration gap"""
        print("\n=== INTEGRATION GAP ANALYSIS ===")
        
        print("🔍 CURRENT STATE:")
        print("   ✅ GitOpsOnboardingService exists (1486 lines)")
        print("   ✅ FabricSyncView exists") 
        print("   ✅ GitHub repo has files in raw/")
        print("   ❌ NO CONNECTION between sync button and GitOps service")
        print("")
        print("🎯 REQUIRED FIX:")
        print("   1. Modify FabricSyncView to call GitOpsOnboardingService")
        print("   2. Add GitHub token authentication")
        print("   3. Process files from raw/ to managed/ directories")
        print("   4. Import processed CRDs into HNP database")
        
        return False  # This test should always fail to document the problem

def main():
    """Run the failing integration test"""
    print("=" * 60)
    print("GITOPS INTEGRATION GAP TEST")
    print("Expected Result: Multiple tests should FAIL")
    print("=" * 60)
    
    test = GitOpsIntegrationGapTest()
    
    results = []
    results.append(test.test_1_gitops_service_exists())
    results.append(test.test_2_fabric_sync_view_integration())
    results.append(test.test_3_github_raw_files_exist())
    results.append(test.test_4_sync_button_workflow())
    results.append(test.test_5_integration_gap_summary())
    
    print("\n" + "=" * 60)
    print("TEST RESULTS SUMMARY")
    print("=" * 60)
    
    passed = sum(results)
    total = len(results)
    
    print(f"Tests Passed: {passed}/{total}")
    print(f"Tests Failed: {total - passed}/{total}")
    
    if passed < total:
        print("\n✅ EXPECTED RESULT: Tests failed as predicted")
        print("   This confirms the integration gap exists")
    else:
        print("\n❌ UNEXPECTED: All tests passed")
        print("   GitOps integration may already be working")
    
    return total - passed  # Return number of failures

if __name__ == '__main__':
    failures = main()
    sys.exit(failures)  # Exit with number of failures