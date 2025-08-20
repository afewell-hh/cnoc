#!/usr/bin/env python3
"""
Test GitOps sync integration claims
"""

import requests
import json
import os
from datetime import datetime

def test_gitops_sync_functionality():
    """Test claimed GitOps sync functionality"""
    
    print("=== Testing GitOps Sync Integration Claims ===\n")
    
    results = {
        'test_timestamp': datetime.now().isoformat(),
        'test_type': 'gitops_sync_functionality',
        'findings': [],
        'tests_performed': []
    }
    
    base_url = "http://localhost:8000"
    
    # Test 1: Fabric creation with GitOps initialization
    print("1. Testing fabric creation workflow:")
    
    try:
        # Test fabric creation URL
        fabric_add_url = f"{base_url}/plugins/hedgehog/fabrics/add/"
        response = requests.get(fabric_add_url, timeout=10, allow_redirects=False)
        
        if response.status_code == 302:
            results['findings'].append("✅ Fabric creation URL accessible (redirects to login)")
            print("   ✅ Fabric creation URL responds correctly")
        elif response.status_code == 404:
            results['findings'].append("❌ Fabric creation URL broken (404)")
            print("   ❌ Fabric creation URL returns 404")
        else:
            results['findings'].append(f"⚠ Fabric creation URL returns {response.status_code}")
            print(f"   ⚠ Fabric creation URL returns {response.status_code}")
            
        results['tests_performed'].append({
            'test': 'fabric_creation_url',
            'url': fabric_add_url,
            'status_code': response.status_code,
            'expected': 302,
            'passed': response.status_code == 302
        })
        
    except Exception as e:
        results['findings'].append(f"❌ Fabric creation URL test failed: {e}")
        print(f"   ❌ Fabric creation URL test error: {e}")
    
    # Test 2: GitOps API endpoints
    print("\n2. Testing GitOps API endpoints:")
    
    gitops_apis = [
        "/plugins/hedgehog/api/gitops/yaml-preview/",
        "/plugins/hedgehog/api/gitops/yaml-validation/",
    ]
    
    for api_path in gitops_apis:
        try:
            url = f"{base_url}{api_path}"
            response = requests.get(url, timeout=5, allow_redirects=False)
            
            if response.status_code in [200, 302, 405]:  # 405 = Method not allowed for GET
                results['findings'].append(f"✅ GitOps API accessible: {api_path}")
                print(f"   ✅ {api_path} -> {response.status_code}")
            elif response.status_code == 404:
                results['findings'].append(f"❌ GitOps API broken: {api_path}")
                print(f"   ❌ {api_path} -> 404")
            else:
                results['findings'].append(f"⚠ GitOps API unknown: {api_path} -> {response.status_code}")
                print(f"   ⚠ {api_path} -> {response.status_code}")
                
            results['tests_performed'].append({
                'test': 'gitops_api_endpoint',
                'url': url,
                'status_code': response.status_code,
                'accessible': response.status_code != 404
            })
            
        except Exception as e:
            results['findings'].append(f"❌ GitOps API error: {api_path} -> {e}")
            print(f"   ❌ {api_path} error: {e}")
    
    # Test 3: Git repository management
    print("\n3. Testing Git repository management:")
    
    git_urls = [
        "/plugins/hedgehog/git-repositories/",
        "/plugins/hedgehog/repositories/",
    ]
    
    for git_path in git_urls:
        try:
            url = f"{base_url}{git_path}"
            response = requests.get(url, timeout=5, allow_redirects=False)
            
            if response.status_code in [200, 302]:
                results['findings'].append(f"✅ Git repository URL works: {git_path}")
                print(f"   ✅ {git_path} -> {response.status_code}")
            elif response.status_code == 404:
                results['findings'].append(f"❌ Git repository URL broken: {git_path}")
                print(f"   ❌ {git_path} -> 404")
            else:
                results['findings'].append(f"⚠ Git repository URL: {git_path} -> {response.status_code}")
                print(f"   ⚠ {git_path} -> {response.status_code}")
                
            results['tests_performed'].append({
                'test': 'git_repository_url',
                'url': url,
                'status_code': response.status_code,
                'accessible': response.status_code != 404
            })
            
        except Exception as e:
            results['findings'].append(f"❌ Git repository URL error: {git_path} -> {e}")
            print(f"   ❌ {git_path} error: {e}")
    
    # Test 4: Sync endpoints
    print("\n4. Testing sync endpoints:")
    
    # Try to find a fabric to test sync with
    try:
        fabric_list_url = f"{base_url}/plugins/hedgehog/fabrics/"
        response = requests.get(fabric_list_url, timeout=5, allow_redirects=False)
        
        if response.status_code in [200, 302]:
            results['findings'].append("✅ Fabric list accessible for sync testing")
            print("   ✅ Fabric list URL accessible")
            
            # Test sync endpoint pattern (we can't test specific fabric without ID)
            sync_pattern_test = f"{base_url}/plugins/hedgehog/fabrics/1/sync/"
            sync_response = requests.get(sync_pattern_test, timeout=5, allow_redirects=False)
            
            if sync_response.status_code != 404:
                results['findings'].append("✅ Fabric sync endpoint pattern exists")
                print("   ✅ Fabric sync endpoint pattern recognized")
            else:
                results['findings'].append("❌ Fabric sync endpoint pattern broken")
                print("   ❌ Fabric sync endpoint returns 404")
                
        else:
            results['findings'].append("❌ Cannot test sync endpoints - fabric list not accessible")
            print("   ❌ Fabric list not accessible for sync testing")
            
    except Exception as e:
        results['findings'].append(f"❌ Sync endpoint test error: {e}")
        print(f"   ❌ Sync endpoint test error: {e}")
    
    # Test 5: Analyze claims vs reality
    print("\n5. Analyzing GitOps claims vs reality:")
    
    claims_analysis = {
        "Automatic GitOps initialization": "URL accessible but needs auth testing",
        "YAML file ingestion": "API endpoints exist but functionality untested",
        "Bidirectional sync": "Sync endpoints exist but operational status unknown",
        "Real-time monitoring": "Cannot verify without authentication",
        "GitOps workflow integration": "URLs respond but workflow needs validation"
    }
    
    for claim, reality in claims_analysis.items():
        results['findings'].append(f"📋 CLAIM: {claim} -> REALITY: {reality}")
        print(f"   📋 {claim}")
        print(f"      -> {reality}")
    
    # Calculate success metrics
    total_tests = len(results['tests_performed'])
    passed_tests = len([t for t in results['tests_performed'] if t.get('passed', t.get('accessible', False))])
    
    results['success_metrics'] = {
        'total_url_tests': total_tests,
        'accessible_urls': passed_tests,
        'broken_urls': total_tests - passed_tests,
        'accessibility_rate': f"{(passed_tests/total_tests*100):.1f}%" if total_tests > 0 else "0%"
    }
    
    print(f"\n6. GitOps Test Summary:")
    print(f"   Total URL tests: {total_tests}")
    print(f"   Accessible URLs: {passed_tests}")
    print(f"   Broken URLs: {total_tests - passed_tests}")
    print(f"   Accessibility rate: {results['success_metrics']['accessibility_rate']}")
    
    # Save results
    results_file = "/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/active_projects/qapm_20250731_153550_awaiting_assignment/03_validation/actual_functionality_testing/gitops_sync_test_results.json"
    
    try:
        with open(results_file, 'w') as f:
            json.dump(results, f, indent=2)
        print(f"\n✓ GitOps test results saved to: {results_file}")
    except Exception as e:
        print(f"\n⚠ Failed to save GitOps results: {e}")
    
    return results

if __name__ == "__main__":
    test_gitops_sync_functionality()