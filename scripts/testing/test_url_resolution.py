#!/usr/bin/env python3
"""
URL Resolution Testing Script

Tests all fabric-related URLs to identify 404 issues and routing problems.
"""

import os
import sys
import django
from django.conf import settings

# Setup Django environment
sys.path.append('/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')

# Initialize Django
try:
    django.setup()
except Exception as e:
    print(f"Failed to setup Django: {e}")
    sys.exit(1)

from django.urls import reverse, resolve, NoReverseMatch
from django.test import Client
from django.contrib.auth.models import User
from netbox_hedgehog.models import HedgehogFabric
import json

def test_url_resolution():
    """Test URL resolution for all sync endpoints"""
    results = {
        'url_resolution_tests': [],
        'fabric_endpoints': [],
        'sync_endpoints': [],
        'issues_found': []
    }
    
    print("🔍 PHASE 2: Testing URL Resolution")
    print("=" * 50)
    
    # Get test fabric
    try:
        fabric = HedgehogFabric.objects.first()
        if fabric:
            fabric_id = fabric.pk
            print(f"✅ Using test fabric: ID={fabric_id}, Name='{fabric.name}'")
        else:
            print("❌ No fabrics found in database")
            return results
    except Exception as e:
        print(f"❌ Error accessing fabric: {e}")
        return results
    
    # List of URLs to test
    test_urls = [
        # Fabric detail and basic URLs
        ('fabric_detail', [fabric_id], f'/plugins/hedgehog/fabrics/{fabric_id}/'),
        ('fabric_list', [], '/plugins/hedgehog/fabrics/'),
        ('fabric_edit', [fabric_id], f'/plugins/hedgehog/fabrics/{fabric_id}/edit/'),
        
        # Sync-related URLs
        ('fabric_sync', [fabric_id], f'/plugins/hedgehog/fabrics/{fabric_id}/sync/'),
        ('fabric_test_connection', [fabric_id], f'/plugins/hedgehog/fabrics/{fabric_id}/test-connection/'),
        ('fabric_github_sync', [fabric_id], f'/plugins/hedgehog/fabrics/{fabric_id}/github-sync/'),
        
        # GitOps URLs  
        ('fabric_crds', [fabric_id], f'/plugins/hedgehog/fabrics/{fabric_id}/crds/'),
        
        # Overview
        ('overview', [], '/plugins/hedgehog/'),
    ]
    
    print("\n📋 Testing URL Resolution:")
    print("-" * 30)
    
    for url_name, args, expected_path in test_urls:
        try:
            # Test reverse lookup
            resolved_path = reverse(f'plugins:netbox_hedgehog:{url_name}', args=args)
            
            # Check if matches expected
            matches_expected = resolved_path == expected_path
            status = "✅ PASS" if matches_expected else "⚠️  PATH MISMATCH"
            
            result = {
                'url_name': url_name,
                'args': args,
                'resolved_path': resolved_path,
                'expected_path': expected_path,
                'matches_expected': matches_expected,
                'status': 'PASS' if matches_expected else 'PATH_MISMATCH'
            }
            
            print(f"{status} {url_name}: {resolved_path}")
            if not matches_expected:
                print(f"     Expected: {expected_path}")
                results['issues_found'].append(f"Path mismatch for {url_name}: got {resolved_path}, expected {expected_path}")
            
            results['url_resolution_tests'].append(result)
            
        except NoReverseMatch as e:
            print(f"❌ FAIL {url_name}: NoReverseMatch - {e}")
            results['issues_found'].append(f"NoReverseMatch for {url_name}: {e}")
            results['url_resolution_tests'].append({
                'url_name': url_name,
                'args': args,
                'error': str(e),
                'status': 'NO_REVERSE_MATCH'
            })
        except Exception as e:
            print(f"❌ ERROR {url_name}: {e}")
            results['issues_found'].append(f"Error resolving {url_name}: {e}")
            results['url_resolution_tests'].append({
                'url_name': url_name,
                'args': args,
                'error': str(e),
                'status': 'ERROR'
            })
    
    print("\n🔍 Testing URL Resolution (Reverse):")
    print("-" * 40)
    
    # Test reverse resolution of paths
    test_paths = [
        f'/plugins/hedgehog/fabrics/{fabric_id}/',
        f'/plugins/hedgehog/fabrics/{fabric_id}/sync/',
        f'/plugins/hedgehog/fabrics/{fabric_id}/test-connection/',
        '/plugins/hedgehog/fabrics/',
        '/plugins/hedgehog/',
    ]
    
    for path in test_paths:
        try:
            resolved = resolve(path)
            print(f"✅ {path} -> {resolved.view_name}")
            results['fabric_endpoints'].append({
                'path': path,
                'view_name': resolved.view_name,
                'status': 'RESOLVED'
            })
        except Exception as e:
            print(f"❌ {path} -> ERROR: {e}")
            results['fabric_endpoints'].append({
                'path': path,
                'error': str(e),
                'status': 'RESOLUTION_ERROR'
            })
            results['issues_found'].append(f"Path resolution error for {path}: {e}")
    
    return results

def test_http_responses():
    """Test actual HTTP responses to identify 404s"""
    results = {
        'http_tests': [],
        'status_codes': {},
        'issues_found': []
    }
    
    print("\n🌐 Testing HTTP Responses:")
    print("-" * 30)
    
    try:
        fabric = HedgehogFabric.objects.first()
        if not fabric:
            print("❌ No fabric found for HTTP testing")
            return results
            
        fabric_id = fabric.pk
        
        # Create test client
        client = Client()
        
        # Create test user
        try:
            user = User.objects.get(username='admin')
        except User.DoesNotExist:
            user = User.objects.create_superuser('testuser', 'test@example.com', 'testpass')
        
        # Login
        client.force_login(user)
        
        # Test URLs with HTTP requests
        test_urls = [
            f'/plugins/hedgehog/',
            f'/plugins/hedgehog/fabrics/',
            f'/plugins/hedgehog/fabrics/{fabric_id}/',
            f'/plugins/hedgehog/fabrics/{fabric_id}/sync/',
            f'/plugins/hedgehog/fabrics/{fabric_id}/test-connection/',
        ]
        
        for url in test_urls:
            try:
                response = client.get(url)
                status_code = response.status_code
                status_name = {
                    200: 'OK',
                    404: 'NOT_FOUND',
                    403: 'FORBIDDEN',
                    500: 'INTERNAL_ERROR',
                    302: 'REDIRECT'
                }.get(status_code, f'HTTP_{status_code}')
                
                if status_code == 404:
                    print(f"❌ {url} -> {status_code} {status_name}")
                    results['issues_found'].append(f"404 Not Found: {url}")
                elif status_code == 200:
                    print(f"✅ {url} -> {status_code} {status_name}")
                else:
                    print(f"⚠️  {url} -> {status_code} {status_name}")
                
                results['http_tests'].append({
                    'url': url,
                    'status_code': status_code,
                    'status_name': status_name
                })
                
                # Track status code frequency
                results['status_codes'][status_code] = results['status_codes'].get(status_code, 0) + 1
                
            except Exception as e:
                print(f"❌ {url} -> ERROR: {e}")
                results['http_tests'].append({
                    'url': url,
                    'error': str(e)
                })
                results['issues_found'].append(f"HTTP test error for {url}: {e}")
        
    except Exception as e:
        print(f"❌ HTTP testing failed: {e}")
        results['issues_found'].append(f"HTTP testing setup failed: {e}")
    
    return results

def analyze_url_patterns():
    """Analyze URL patterns in urls.py for issues"""
    results = {
        'pattern_analysis': [],
        'namespace_info': {},
        'issues_found': []
    }
    
    print("\n📊 Analyzing URL Patterns:")
    print("-" * 30)
    
    try:
        # Read the main urls.py file
        urls_path = '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/urls.py'
        with open(urls_path, 'r') as f:
            content = f.read()
        
        # Check for common patterns
        patterns_to_check = [
            'app_name = ',
            'fabric_sync',
            'test-connection',
            'github-sync',
            'FabricSyncView',
            'FabricTestConnectionView',
            'FabricGitHubSyncView',
        ]
        
        found_patterns = []
        for pattern in patterns_to_check:
            if pattern in content:
                print(f"✅ Found: {pattern}")
                found_patterns.append(pattern)
            else:
                print(f"❌ Missing: {pattern}")
                results['issues_found'].append(f"Missing pattern in urls.py: {pattern}")
        
        results['pattern_analysis'] = found_patterns
        
        # Extract app_name
        if 'app_name = ' in content:
            for line in content.split('\n'):
                if 'app_name = ' in line:
                    app_name = line.split('=')[1].strip().strip("'\"")
                    results['namespace_info']['app_name'] = app_name
                    print(f"📝 App name: {app_name}")
                    break
        
    except Exception as e:
        print(f"❌ URL pattern analysis failed: {e}")
        results['issues_found'].append(f"URL pattern analysis failed: {e}")
    
    return results

def main():
    """Main test execution"""
    print("🚀 URL ROUTING AND 404 DIAGNOSIS")
    print("=" * 50)
    
    all_results = {
        'timestamp': str(timezone.now()) if 'timezone' in globals() else str(datetime.now()),
        'test_summary': {},
        'all_issues': []
    }
    
    # Run all tests
    test_functions = [
        ('URL Resolution', test_url_resolution),
        ('HTTP Response', test_http_responses),
        ('Pattern Analysis', analyze_url_patterns)
    ]
    
    for test_name, test_func in test_functions:
        print(f"\n{'=' * 20} {test_name} {'=' * 20}")
        try:
            results = test_func()
            all_results[test_name.lower().replace(' ', '_')] = results
            all_results['all_issues'].extend(results.get('issues_found', []))
            
            # Count issues for this test
            issue_count = len(results.get('issues_found', []))
            all_results['test_summary'][test_name] = {
                'issues_count': issue_count,
                'status': 'PASS' if issue_count == 0 else 'ISSUES_FOUND'
            }
            
        except Exception as e:
            print(f"❌ {test_name} test failed: {e}")
            all_results['test_summary'][test_name] = {
                'issues_count': 1,
                'status': 'TEST_FAILED',
                'error': str(e)
            }
            all_results['all_issues'].append(f"{test_name} test failed: {e}")
    
    # Summary
    print("\n" + "=" * 50)
    print("📊 SUMMARY")
    print("=" * 50)
    
    total_issues = len(all_results['all_issues'])
    if total_issues == 0:
        print("✅ No issues found - URLs should be working correctly")
    else:
        print(f"❌ Found {total_issues} issues:")
        for issue in all_results['all_issues']:
            print(f"   • {issue}")
    
    # Save results
    results_file = 'url_resolution_analysis.json'
    with open(results_file, 'w') as f:
        json.dump(all_results, f, indent=2, default=str)
    
    print(f"\n💾 Detailed results saved to: {results_file}")
    
    return all_results

if __name__ == '__main__':
    results = main()