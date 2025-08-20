#!/usr/bin/env python3
"""
COMPREHENSIVE GITHUB GITOPS SYNC DEBUGGING SCRIPT

This script performs FUNCTIONAL testing of the GitHub GitOps sync implementation
to determine why the code doesn't work despite being present.

CRITICAL CONTEXT: Previous agents claimed sync was "100% COMPLETE" but GitHub repository 
state proves this is false - files remain unprocessed in raw/ directory.

DEBUGGING OBJECTIVES:
1. Test actual API endpoints
2. Check Django/NetBox environment
3. Validate GitHub authentication
4. Identify specific error points
5. Provide evidence of failures
"""

import os
import sys
import json
import requests
import traceback
from pathlib import Path
from datetime import datetime

class GitHubSyncDebugger:
    """Comprehensive debugger for GitHub GitOps sync functionality"""
    
    def __init__(self):
        self.results = {
            'timestamp': datetime.now().isoformat(),
            'debug_results': {},
            'critical_errors': [],
            'evidence': {}
        }
        
    def debug_imports(self):
        """Test if Django/NetBox environment can import required modules"""
        print("=" * 60)
        print("1. TESTING DJANGO/NETBOX IMPORTS")
        print("=" * 60)
        
        import_tests = [
            ('django', 'Django framework'),
            ('netbox', 'NetBox core'),
            ('netbox_hedgehog.models', 'HedgehogFabric model'),
            ('netbox_hedgehog.services.gitops_onboarding_service', 'GitOps service'),
            ('netbox_hedgehog.views.sync_views', 'Sync views'),
            ('requests', 'HTTP requests library'),
            ('yaml', 'YAML parsing'),
        ]
        
        results = {}
        for module, description in import_tests:
            try:
                __import__(module)
                results[module] = {'status': 'SUCCESS', 'error': None}
                print(f"✅ {description}: IMPORTED")
            except ImportError as e:
                results[module] = {'status': 'FAILED', 'error': str(e)}
                print(f"❌ {description}: FAILED - {e}")
                self.results['critical_errors'].append(f"Import failed: {module} - {e}")
            except Exception as e:
                results[module] = {'status': 'ERROR', 'error': str(e)}
                print(f"⚠️  {description}: ERROR - {e}")
        
        self.results['debug_results']['imports'] = results
        return results
    
    def debug_django_environment(self):
        """Test if Django environment is properly configured"""
        print("\n" + "=" * 60)
        print("2. TESTING DJANGO ENVIRONMENT SETUP")
        print("=" * 60)
        
        env_results = {}
        
        # Check Django settings
        try:
            os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
            import django
            django.setup()
            
            from django.conf import settings
            env_results['django_setup'] = {'status': 'SUCCESS', 'settings_module': settings.SETTINGS_MODULE}
            print("✅ Django environment: CONFIGURED")
            
            # Test database connection
            from django.db import connection
            with connection.cursor() as cursor:
                cursor.execute("SELECT 1")
                result = cursor.fetchone()
                if result and result[0] == 1:
                    env_results['database'] = {'status': 'SUCCESS', 'connection': 'active'}
                    print("✅ Database connection: ACTIVE")
                else:
                    env_results['database'] = {'status': 'FAILED', 'error': 'Invalid query result'}
                    print("❌ Database connection: FAILED")
                    
        except Exception as e:
            env_results['django_setup'] = {'status': 'FAILED', 'error': str(e)}
            print(f"❌ Django environment: FAILED - {e}")
            self.results['critical_errors'].append(f"Django setup failed: {e}")
            return env_results
        
        # Test NetBox models
        try:
            from netbox_hedgehog.models import HedgehogFabric, GitRepository
            fabric_count = HedgehogFabric.objects.count()
            repo_count = GitRepository.objects.count()
            
            env_results['models'] = {
                'status': 'SUCCESS',
                'fabric_count': fabric_count,
                'repo_count': repo_count
            }
            print(f"✅ Models accessible: {fabric_count} fabrics, {repo_count} repositories")
            
            # Get first fabric for testing
            if fabric_count > 0:
                test_fabric = HedgehogFabric.objects.first()
                env_results['test_fabric'] = {
                    'id': test_fabric.id,
                    'name': test_fabric.name,
                    'has_git_repo': hasattr(test_fabric, 'git_repository') and test_fabric.git_repository is not None
                }
                print(f"✅ Test fabric available: {test_fabric.name} (ID: {test_fabric.id})")
            else:
                env_results['test_fabric'] = None
                print("⚠️  No test fabrics available")
                
        except Exception as e:
            env_results['models'] = {'status': 'FAILED', 'error': str(e)}
            print(f"❌ Model access: FAILED - {e}")
            self.results['critical_errors'].append(f"Model access failed: {e}")
        
        self.results['debug_results']['django_environment'] = env_results
        return env_results
    
    def debug_gitops_service(self):
        """Test GitOps onboarding service functionality"""
        print("\n" + "=" * 60)
        print("3. TESTING GITOPS ONBOARDING SERVICE")
        print("=" * 60)
        
        service_results = {}
        
        try:
            from netbox_hedgehog.models import HedgehogFabric
            from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
            
            # Get test fabric
            fabric = HedgehogFabric.objects.first()
            if not fabric:
                service_results['no_fabric'] = {'status': 'FAILED', 'error': 'No fabric available for testing'}
                print("❌ No fabric available for testing")
                return service_results
            
            print(f"🔍 Testing with fabric: {fabric.name}")
            
            # Create service instance
            service = GitOpsOnboardingService(fabric)
            service_results['service_creation'] = {'status': 'SUCCESS', 'fabric_name': fabric.name}
            print("✅ GitOps service instance created")
            
            # Test directory path calculation
            try:
                base_path = service._get_base_directory_path()
                service_results['directory_path'] = {
                    'status': 'SUCCESS',
                    'base_path': str(base_path),
                    'exists': base_path.exists() if base_path else False
                }
                print(f"✅ Base directory path: {base_path}")
            except Exception as e:
                service_results['directory_path'] = {'status': 'FAILED', 'error': str(e)}
                print(f"❌ Directory path calculation: FAILED - {e}")
            
            # Test structure validation
            try:
                validation = service.validate_structure()
                service_results['structure_validation'] = {
                    'status': 'SUCCESS' if validation['valid'] else 'VALIDATION_FAILED',
                    'valid': validation['valid'],
                    'errors': validation['errors'],
                    'warnings': validation['warnings']
                }
                print(f"✅ Structure validation: {'VALID' if validation['valid'] else 'INVALID'}")
                if validation['errors']:
                    print(f"   Errors: {validation['errors']}")
                if validation['warnings']:
                    print(f"   Warnings: {validation['warnings']}")
            except Exception as e:
                service_results['structure_validation'] = {'status': 'FAILED', 'error': str(e)}
                print(f"❌ Structure validation: FAILED - {e}")
                
            # Test GitHub sync method (validate only)
            try:
                if hasattr(fabric, 'git_repository') and fabric.git_repository:
                    print(f"🔍 Testing GitHub sync with repository: {fabric.git_repository.url}")
                    github_result = service.sync_github_repository(validate_only=True)
                    service_results['github_sync_validation'] = {
                        'status': 'SUCCESS' if github_result['success'] else 'FAILED',
                        'success': github_result['success'],
                        'files_processed': github_result.get('files_processed', 0),
                        'error': github_result.get('error'),
                        'github_operations': github_result.get('github_operations', [])
                    }
                    
                    if github_result['success']:
                        print(f"✅ GitHub sync validation: SUCCESS ({github_result['files_processed']} files)")
                    else:
                        print(f"❌ GitHub sync validation: FAILED - {github_result.get('error')}")
                        self.results['critical_errors'].append(f"GitHub sync validation failed: {github_result.get('error')}")
                else:
                    service_results['github_sync_validation'] = {'status': 'SKIPPED', 'reason': 'No GitHub repository configured'}
                    print("⚠️  GitHub sync validation: SKIPPED (no repository configured)")
                    
            except Exception as e:
                service_results['github_sync_validation'] = {'status': 'FAILED', 'error': str(e)}
                print(f"❌ GitHub sync validation: FAILED - {e}")
                self.results['critical_errors'].append(f"GitHub sync validation error: {e}")
                
        except Exception as e:
            service_results['service_error'] = {'status': 'FAILED', 'error': str(e)}
            print(f"❌ GitOps service testing: FAILED - {e}")
            self.results['critical_errors'].append(f"GitOps service error: {e}")
        
        self.results['debug_results']['gitops_service'] = service_results
        return service_results
    
    def debug_api_endpoints(self):
        """Test actual API endpoints if Django server is running"""
        print("\n" + "=" * 60)
        print("4. TESTING API ENDPOINTS")
        print("=" * 60)
        
        api_results = {}
        
        # Common test URLs (assuming default NetBox setup)
        test_urls = [
            'http://localhost:8000/plugins/hedgehog/',
            'http://127.0.0.1:8000/plugins/hedgehog/',
            'http://localhost:8080/plugins/hedgehog/',
        ]
        
        for base_url in test_urls:
            try:
                print(f"🔍 Testing base URL: {base_url}")
                response = requests.get(base_url, timeout=5)
                
                if response.status_code == 200:
                    api_results['base_url'] = {
                        'status': 'SUCCESS',
                        'url': base_url,
                        'status_code': response.status_code
                    }
                    print(f"✅ Base URL accessible: {base_url}")
                    
                    # Test fabric GitHub sync endpoint
                    fabric_sync_url = f"{base_url.rstrip('/')}/fabrics/1/github-sync/"
                    try:
                        # Use POST as that's what the view expects
                        sync_response = requests.post(fabric_sync_url, timeout=10)
                        api_results['github_sync_endpoint'] = {
                            'status': 'RESPONSE_RECEIVED',
                            'url': fabric_sync_url,
                            'status_code': sync_response.status_code,
                            'response_text': sync_response.text[:500]  # First 500 chars
                        }
                        print(f"✅ GitHub sync endpoint responded: {sync_response.status_code}")
                        
                        if sync_response.status_code == 403:
                            print("⚠️  Authentication required for GitHub sync endpoint")
                        elif sync_response.status_code == 404:
                            print("❌ GitHub sync endpoint not found")
                            self.results['critical_errors'].append("GitHub sync endpoint returns 404")
                        elif sync_response.status_code == 500:
                            print("❌ GitHub sync endpoint server error")
                            self.results['critical_errors'].append("GitHub sync endpoint returns 500")
                            
                    except requests.RequestException as e:
                        api_results['github_sync_endpoint'] = {'status': 'FAILED', 'error': str(e)}
                        print(f"❌ GitHub sync endpoint: FAILED - {e}")
                    
                    break  # Found working base URL
                    
            except requests.RequestException as e:
                print(f"❌ Base URL failed: {base_url} - {e}")
                continue
        
        if 'base_url' not in api_results:
            api_results['base_url'] = {'status': 'FAILED', 'error': 'No accessible base URL found'}
            print("❌ No accessible API endpoints found")
            self.results['critical_errors'].append("No accessible API endpoints found")
        
        self.results['debug_results']['api_endpoints'] = api_results
        return api_results
    
    def debug_github_authentication(self):
        """Test GitHub authentication configuration"""
        print("\n" + "=" * 60)
        print("5. TESTING GITHUB AUTHENTICATION")
        print("=" * 60)
        
        auth_results = {}
        
        # Check environment variables
        github_token = os.environ.get('GITHUB_TOKEN')
        if github_token:
            auth_results['environment_token'] = {
                'status': 'FOUND',
                'token_length': len(github_token),
                'token_prefix': github_token[:4] + '...' if len(github_token) > 4 else 'too_short'
            }
            print(f"✅ GitHub token found in environment (length: {len(github_token)})")
        else:
            auth_results['environment_token'] = {'status': 'NOT_FOUND'}
            print("⚠️  No GitHub token in environment variables")
        
        # Test GitHub API access if token available
        if github_token:
            try:
                headers = {'Authorization': f'token {github_token}'}
                response = requests.get('https://api.github.com/user', headers=headers, timeout=10)
                
                if response.status_code == 200:
                    user_data = response.json()
                    auth_results['github_api_test'] = {
                        'status': 'SUCCESS',
                        'user': user_data.get('login'),
                        'rate_limit_remaining': response.headers.get('X-RateLimit-Remaining')
                    }
                    print(f"✅ GitHub API access: SUCCESS (user: {user_data.get('login')})")
                else:
                    auth_results['github_api_test'] = {
                        'status': 'FAILED',
                        'status_code': response.status_code,
                        'error': response.text[:200]
                    }
                    print(f"❌ GitHub API access: FAILED ({response.status_code})")
                    self.results['critical_errors'].append(f"GitHub API authentication failed: {response.status_code}")
                    
            except Exception as e:
                auth_results['github_api_test'] = {'status': 'ERROR', 'error': str(e)}
                print(f"❌ GitHub API test: ERROR - {e}")
        
        # Check Django settings for GitHub token
        try:
            from django.conf import settings
            django_token = getattr(settings, 'GITHUB_TOKEN', None)
            if django_token:
                auth_results['django_settings_token'] = {
                    'status': 'FOUND',
                    'token_length': len(django_token)
                }
                print(f"✅ GitHub token found in Django settings (length: {len(django_token)})")
            else:
                auth_results['django_settings_token'] = {'status': 'NOT_FOUND'}
                print("⚠️  No GitHub token in Django settings")
        except Exception as e:
            auth_results['django_settings_token'] = {'status': 'ERROR', 'error': str(e)}
            print(f"❌ Django settings check: ERROR - {e}")
        
        self.results['debug_results']['github_authentication'] = auth_results
        return auth_results
    
    def debug_file_processing(self):
        """Test actual file processing functionality"""
        print("\n" + "=" * 60)
        print("6. TESTING FILE PROCESSING")
        print("=" * 60)
        
        file_results = {}
        
        try:
            from netbox_hedgehog.models import HedgehogFabric
            from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
            
            fabric = HedgehogFabric.objects.first()
            if not fabric:
                file_results['no_fabric'] = {'status': 'FAILED', 'error': 'No fabric for testing'}
                return file_results
            
            service = GitOpsOnboardingService(fabric)
            
            # Test raw directory sync
            try:
                sync_result = service.sync_raw_directory(validate_only=True)
                file_results['raw_directory_sync'] = {
                    'status': 'SUCCESS' if sync_result['success'] else 'FAILED',
                    'success': sync_result['success'],
                    'files_processed': sync_result.get('files_processed', 0),
                    'files_moved_to_unmanaged': sync_result.get('files_moved_to_unmanaged', 0),
                    'validation_errors': sync_result.get('validation_errors', []),
                    'error': sync_result.get('error')
                }
                
                if sync_result['success']:
                    print(f"✅ Raw directory sync validation: SUCCESS ({sync_result['files_processed']} files)")
                else:
                    print(f"❌ Raw directory sync validation: FAILED - {sync_result.get('error')}")
                    self.results['critical_errors'].append(f"Raw directory sync failed: {sync_result.get('error')}")
                    
            except Exception as e:
                file_results['raw_directory_sync'] = {'status': 'ERROR', 'error': str(e)}
                print(f"❌ Raw directory sync: ERROR - {e}")
                
            # Test YAML validation
            try:
                test_yaml = """
apiVersion: wiring.githedgehog.com/v1alpha2
kind: Connection
metadata:
  name: test-connection
spec:
  spine:
    name: spine-1
    port: Ethernet1
  leaf:
    name: leaf-1
    port: Ethernet1
"""
                yaml_validation = service._validate_yaml_content(test_yaml)
                file_results['yaml_validation'] = {
                    'status': 'SUCCESS' if yaml_validation['valid'] else 'FAILED',
                    'valid': yaml_validation['valid'],
                    'document_count': yaml_validation.get('document_count', 0),
                    'error': yaml_validation.get('error')
                }
                
                if yaml_validation['valid']:
                    print(f"✅ YAML validation: SUCCESS ({yaml_validation['document_count']} documents)")
                    
                    # Test Hedgehog CR validation
                    cr_validation = service._validate_hedgehog_crs(yaml_validation['documents'])
                    file_results['hedgehog_cr_validation'] = {
                        'status': 'SUCCESS',
                        'valid_crs': len(cr_validation['valid_crs']),
                        'invalid_docs': len(cr_validation['invalid_docs'])
                    }
                    print(f"✅ Hedgehog CR validation: {len(cr_validation['valid_crs'])} valid CRs")
                else:
                    print(f"❌ YAML validation: FAILED - {yaml_validation.get('error')}")
                    
            except Exception as e:
                file_results['yaml_validation'] = {'status': 'ERROR', 'error': str(e)}
                print(f"❌ YAML validation: ERROR - {e}")
                
        except Exception as e:
            file_results['processing_error'] = {'status': 'ERROR', 'error': str(e)}
            print(f"❌ File processing test: ERROR - {e}")
            self.results['critical_errors'].append(f"File processing error: {e}")
        
        self.results['debug_results']['file_processing'] = file_results
        return file_results
    
    def run_full_debug(self):
        """Run complete debugging suite"""
        print("🔍 GITHUB GITOPS SYNC COMPREHENSIVE DEBUGGING")
        print("=" * 80)
        print("CRITICAL MISSION: Determine why GitHub sync doesn't work despite code being present")
        print("=" * 80)
        
        try:
            # Run all debug tests
            self.debug_imports()
            self.debug_django_environment()
            self.debug_gitops_service()
            self.debug_api_endpoints()
            self.debug_github_authentication()
            self.debug_file_processing()
            
            # Summary
            print("\n" + "=" * 60)
            print("DEBUGGING SUMMARY")
            print("=" * 60)
            
            critical_count = len(self.results['critical_errors'])
            if critical_count > 0:
                print(f"❌ CRITICAL ERRORS FOUND: {critical_count}")
                for i, error in enumerate(self.results['critical_errors'], 1):
                    print(f"   {i}. {error}")
            else:
                print("✅ No critical errors detected")
            
            # Evidence collection
            self.results['evidence']['total_tests'] = len(self.results['debug_results'])
            self.results['evidence']['critical_errors_count'] = critical_count
            self.results['evidence']['debug_completed'] = True
            
            return self.results
            
        except Exception as e:
            print(f"\n❌ DEBUGGING FAILED: {e}")
            print(f"Stack trace: {traceback.format_exc()}")
            self.results['debug_failed'] = {'error': str(e), 'traceback': traceback.format_exc()}
            return self.results
    
    def save_results(self, filename='github_sync_debug_results.json'):
        """Save debugging results to file"""
        try:
            with open(filename, 'w') as f:
                json.dump(self.results, f, indent=2, default=str)
            print(f"\n📄 Debug results saved to: {filename}")
        except Exception as e:
            print(f"\n❌ Failed to save results: {e}")


def main():
    """Main debugging function"""
    print("Starting comprehensive GitHub GitOps sync debugging...")
    
    debugger = GitHubSyncDebugger()
    results = debugger.run_full_debug()
    debugger.save_results()
    
    # Exit with appropriate code
    if results['critical_errors']:
        print(f"\n🚨 DEBUGGING COMPLETE: {len(results['critical_errors'])} critical issues found")
        sys.exit(1)
    else:
        print("\n✅ DEBUGGING COMPLETE: No critical issues detected")
        sys.exit(0)


if __name__ == '__main__':
    main()