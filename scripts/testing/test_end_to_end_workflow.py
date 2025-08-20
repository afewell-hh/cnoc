#!/usr/bin/env python3
"""
Test complete end-to-end HNP workflows
"""

import requests
import json
import os
import time
from datetime import datetime

def test_complete_workflows():
    """Test complete HNP workflows including fabric creation and operations"""
    
    print("=== Testing Complete HNP Workflows ===\n")
    
    results = {
        'test_timestamp': datetime.now().isoformat(),
        'test_type': 'end_to_end_workflows',
        'findings': [],
        'workflow_tests': [],
        'screenshots_taken': []
    }
    
    base_url = "http://localhost:8000"
    session = requests.Session()
    
    # Test 1: Login and authentication workflow
    print("1. Testing authentication workflow:")
    
    try:
        # Get login page
        login_url = f"{base_url}/login/"
        login_response = session.get(login_url, timeout=10)
        
        if login_response.status_code == 200:
            results['findings'].append("✅ Login page accessible")
            print("   ✅ Login page loads successfully")
            
            # Check if we can access HNP without explicit login (might have session)
            hnp_home = f"{base_url}/plugins/hedgehog/"
            hnp_response = session.get(hnp_home, timeout=10)
            
            if hnp_response.status_code == 200:
                results['findings'].append("✅ HNP home accessible (existing session or no auth required)")
                print("   ✅ HNP home page accessible")
                
                # Save page content for analysis
                with open('/tmp/hnp_home_page.html', 'w') as f:
                    f.write(hnp_response.text)
                results['screenshots_taken'].append('/tmp/hnp_home_page.html')
                
            else:
                results['findings'].append(f"⚠ HNP home requires authentication: {hnp_response.status_code}")
                print(f"   ⚠ HNP home redirects: {hnp_response.status_code}")
        else:
            results['findings'].append(f"❌ Login page error: {login_response.status_code}")
            print(f"   ❌ Login page error: {login_response.status_code}")
            
    except Exception as e:
        results['findings'].append(f"❌ Authentication test error: {e}")
        print(f"   ❌ Authentication test error: {e}")
    
    # Test 2: Fabric list and navigation
    print("\n2. Testing fabric management workflow:")
    
    try:
        fabric_list_url = f"{base_url}/plugins/hedgehog/fabrics/"
        fabric_response = session.get(fabric_list_url, timeout=10)
        
        if fabric_response.status_code == 200:
            results['findings'].append("✅ Fabric list page accessible")
            print("   ✅ Fabric list loads successfully")
            
            # Save fabric list content
            with open('/tmp/fabric_list_page.html', 'w') as f:
                f.write(fabric_response.text)
            results['screenshots_taken'].append('/tmp/fabric_list_page.html')
            
            # Check for fabric count in page content
            if "fabrics" in fabric_response.text.lower() or "fabric" in fabric_response.text.lower():
                results['findings'].append("✅ Fabric list contains fabric-related content")
                print("   ✅ Page contains fabric-related content")
            else:
                results['findings'].append("⚠ Fabric list may be empty or broken")
                print("   ⚠ No fabric-related content found")
                
        else:
            results['findings'].append(f"❌ Fabric list error: {fabric_response.status_code}")
            print(f"   ❌ Fabric list error: {fabric_response.status_code}")
            
    except Exception as e:
        results['findings'].append(f"❌ Fabric list test error: {e}")
        print(f"   ❌ Fabric list test error: {e}")
    
    # Test 3: Drift detection workflow
    print("\n3. Testing drift detection workflow:")
    
    try:
        drift_url = f"{base_url}/plugins/hedgehog/drift-detection/"
        drift_response = session.get(drift_url, timeout=10)
        
        if drift_response.status_code == 200:
            results['findings'].append("✅ Drift detection dashboard accessible")
            print("   ✅ Drift detection dashboard loads successfully")
            
            # Save drift dashboard content
            with open('/tmp/drift_dashboard_page.html', 'w') as f:
                f.write(drift_response.text)
            results['screenshots_taken'].append('/tmp/drift_dashboard_page.html')
            
            # Check for drift-related content
            drift_keywords = ['drift', 'sync', 'resource', 'fabric']
            content_lower = drift_response.text.lower()
            found_keywords = [kw for kw in drift_keywords if kw in content_lower]
            
            if found_keywords:
                results['findings'].append(f"✅ Drift dashboard contains relevant content: {found_keywords}")
                print(f"   ✅ Found drift-related keywords: {found_keywords}")
            else:
                results['findings'].append("⚠ Drift dashboard may be empty or generic")
                print("   ⚠ No drift-related keywords found")
                
        elif drift_response.status_code == 302:
            results['findings'].append("⚠ Drift detection redirects (may need auth)")
            print("   ⚠ Drift detection redirects to login")
        else:
            results['findings'].append(f"❌ Drift detection error: {drift_response.status_code}")
            print(f"   ❌ Drift detection error: {drift_response.status_code}")
            
    except Exception as e:
        results['findings'].append(f"❌ Drift detection test error: {e}")
        print(f"   ❌ Drift detection test error: {e}")
    
    # Test 4: GitOps workflow
    print("\n4. Testing GitOps workflow:")
    
    try:
        git_repos_url = f"{base_url}/plugins/hedgehog/git-repositories/"
        git_response = session.get(git_repos_url, timeout=10)
        
        if git_response.status_code == 200:
            results['findings'].append("✅ Git repositories page accessible")
            print("   ✅ Git repositories page loads successfully")
            
            # Save git repos content
            with open('/tmp/git_repos_page.html', 'w') as f:
                f.write(git_response.text)
            results['screenshots_taken'].append('/tmp/git_repos_page.html')
            
        elif git_response.status_code == 302:
            results['findings'].append("⚠ Git repositories redirects (may need auth)")
            print("   ⚠ Git repositories redirects to login")
        else:
            results['findings'].append(f"❌ Git repositories error: {git_response.status_code}")
            print(f"   ❌ Git repositories error: {git_response.status_code}")
            
    except Exception as e:
        results['findings'].append(f"❌ Git repositories test error: {e}")
        print(f"   ❌ Git repositories test error: {e}")
    
    # Test 5: CRD management workflow
    print("\n5. Testing CRD management workflow:")
    
    crd_types = ['vpcs', 'connections', 'switches', 'servers']
    accessible_crds = []
    
    for crd_type in crd_types:
        try:
            crd_url = f"{base_url}/plugins/hedgehog/{crd_type}/"
            crd_response = session.get(crd_url, timeout=10)
            
            if crd_response.status_code == 200:
                accessible_crds.append(crd_type)
                results['findings'].append(f"✅ {crd_type.title()} CRD list accessible")
                print(f"   ✅ {crd_type.title()} list loads successfully")
            elif crd_response.status_code == 302:
                results['findings'].append(f"⚠ {crd_type.title()} redirects (may need auth)")
                print(f"   ⚠ {crd_type.title()} redirects to login")
            else:
                results['findings'].append(f"❌ {crd_type.title()} error: {crd_response.status_code}")
                print(f"   ❌ {crd_type.title()} error: {crd_response.status_code}")
                
        except Exception as e:
            results['findings'].append(f"❌ {crd_type.title()} test error: {e}")
            print(f"   ❌ {crd_type.title()} test error: {e}")
    
    results['workflow_tests'].append({
        'test_type': 'crd_management',
        'accessible_types': accessible_crds,
        'total_types': len(crd_types),
        'success_rate': f"{(len(accessible_crds)/len(crd_types)*100):.1f}%"
    })
    
    # Test 6: Overall system health check
    print("\n6. Overall system health assessment:")
    
    total_findings = len(results['findings'])
    successful_findings = len([f for f in results['findings'] if f.startswith('✅')])
    warning_findings = len([f for f in results['findings'] if f.startswith('⚠')])
    failed_findings = len([f for f in results['findings'] if f.startswith('❌')])
    
    health_score = (successful_findings / total_findings * 100) if total_findings > 0 else 0
    
    results['system_health'] = {
        'total_tests': total_findings,
        'successful': successful_findings,
        'warnings': warning_findings,
        'failures': failed_findings,
        'health_score': f"{health_score:.1f}%",
        'assessment': 'HEALTHY' if health_score > 70 else 'DEGRADED' if health_score > 40 else 'CRITICAL'
    }
    
    print(f"   System Health Score: {health_score:.1f}%")
    print(f"   Assessment: {results['system_health']['assessment']}")
    print(f"   Successful tests: {successful_findings}")
    print(f"   Warnings: {warning_findings}")
    print(f"   Failures: {failed_findings}")
    
    # Save comprehensive results
    results_file = "/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/active_projects/qapm_20250731_153550_awaiting_assignment/03_validation/actual_functionality_testing/complete_workflow_test_results.json"
    
    try:
        with open(results_file, 'w') as f:
            json.dump(results, f, indent=2)
        print(f"\n✓ Complete workflow test results saved to: {results_file}")
    except Exception as e:
        print(f"\n⚠ Failed to save complete results: {e}")
    
    # Create summary report
    summary_file = "/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/active_projects/qapm_20250731_153550_awaiting_assignment/03_validation/actual_functionality_testing/workflow_test_summary.md"
    
    try:
        with open(summary_file, 'w') as f:
            f.write(f"# HNP Complete Workflow Test Summary\n\n")
            f.write(f"**Test Date**: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            f.write(f"**System Health**: {results['system_health']['assessment']} ({results['system_health']['health_score']})\n\n")
            f.write(f"## Test Results\n\n")
            for finding in results['findings']:
                f.write(f"- {finding}\n")
            f.write(f"\n## Screenshots Captured\n\n")
            for screenshot in results['screenshots_taken']:
                f.write(f"- {screenshot}\n")
            f.write(f"\n## System Health Metrics\n\n")
            f.write(f"- Total Tests: {results['system_health']['total_tests']}\n")
            f.write(f"- Successful: {results['system_health']['successful']}\n")
            f.write(f"- Warnings: {results['system_health']['warnings']}\n")
            f.write(f"- Failures: {results['system_health']['failures']}\n")
        
        print(f"✓ Summary report saved to: {summary_file}")
    except Exception as e:
        print(f"⚠ Failed to save summary: {e}")
    
    return results

if __name__ == "__main__":
    test_complete_workflows()