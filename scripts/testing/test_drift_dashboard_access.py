#!/usr/bin/env python3
"""
Test script to verify drift detection dashboard functionality
"""

import requests
import os
import json

def test_drift_dashboard():
    """Test drift detection dashboard access and functionality"""
    
    print("=== Testing Drift Detection Dashboard Access ===\n")
    
    # Test URLs
    base_url = "http://localhost:8000"
    urls_to_test = [
        f"{base_url}/plugins/hedgehog/drift-detection/",
        f"{base_url}/plugins/hedgehog/api/drift-analysis/",
        f"{base_url}/plugins/hedgehog/",  # Plugin home
    ]
    
    results = []
    
    # Test without authentication first
    print("1. Testing URL accessibility (without auth):")
    for url in urls_to_test:
        try:
            response = requests.get(url, timeout=10, allow_redirects=False)
            print(f"   {url} -> {response.status_code}")
            results.append({
                'url': url,
                'status_code': response.status_code,
                'authenticated': False,
                'accessible': response.status_code in [200, 302]  # 302 for login redirect is ok
            })
        except Exception as e:
            print(f"   {url} -> ERROR: {e}")
            results.append({
                'url': url,
                'status_code': 'ERROR',
                'error': str(e),
                'authenticated': False,
                'accessible': False
            })
    
    print("\n2. Testing with session authentication:")
    # Try to get a session and login
    session = requests.Session()
    
    try:
        # Get login page
        login_url = f"{base_url}/login/"
        response = session.get(login_url)
        
        if response.status_code == 200:
            print(f"   Login page accessible: {response.status_code}")
            
            # For this test, we'll just check if the drift URLs respond differently with session
            for url in urls_to_test:
                try:
                    response = session.get(url, timeout=10, allow_redirects=False)
                    print(f"   {url} -> {response.status_code} (with session)")
                    
                    # Check if we get actual content or redirect
                    if response.status_code == 200:
                        content_length = len(response.content)
                        print(f"      Content length: {content_length} bytes")
                        if content_length > 1000:
                            print("      ✓ Substantial content returned")
                        else:
                            print("      ⚠ Small content - may be error page")
                    
                except Exception as e:
                    print(f"   {url} -> ERROR: {e}")
        else:
            print(f"   Login page not accessible: {response.status_code}")
            
    except Exception as e:
        print(f"   Session test failed: {e}")
    
    print("\n3. Testing Django shell access:")
    # Test if we can access the models directly via Django shell
    try:
        import django
        os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
        django.setup()
        
        from netbox_hedgehog.models import HedgehogFabric
        from netbox_hedgehog.views.drift_dashboard import DriftDetectionDashboardView
        
        fabric_count = HedgehogFabric.objects.count()
        print(f"   Fabric count via Django: {fabric_count}")
        print(f"   DriftDetectionDashboardView exists: {DriftDetectionDashboardView is not None}")
        
        # Test if we can instantiate the view
        view = DriftDetectionDashboardView()
        print(f"   View template: {view.template_name}")
        
    except Exception as e:
        print(f"   Django shell test failed: {e}")
    
    # Save results
    results_file = "/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/active_projects/qapm_20250731_153550_awaiting_assignment/03_validation/actual_functionality_testing/drift_dashboard_test_results.json"
    
    try:
        with open(results_file, 'w') as f:
            json.dump({
                'test_timestamp': '2025-08-01',
                'test_type': 'drift_dashboard_access',
                'results': results,
                'summary': {
                    'urls_tested': len(urls_to_test),
                    'accessible_urls': len([r for r in results if r.get('accessible', False)]),
                    'django_models_accessible': fabric_count >= 0 if 'fabric_count' in locals() else False
                }
            }, f, indent=2)
        print(f"\n✓ Results saved to: {results_file}")
    except Exception as e:
        print(f"\n⚠ Failed to save results: {e}")
    
    return results

if __name__ == "__main__":
    test_drift_dashboard()