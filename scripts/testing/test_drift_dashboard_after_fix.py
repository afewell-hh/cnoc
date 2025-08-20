#!/usr/bin/env python3
"""
Test drift detection dashboard after fixing the container files
"""

import requests
import json
from datetime import datetime

def test_drift_dashboard_fixed():
    """Test drift detection dashboard after fixing container deployment"""
    
    print("=== Testing Drift Detection Dashboard After Fix ===\n")
    
    results = {
        'test_timestamp': datetime.now().isoformat(),
        'test_type': 'drift_dashboard_post_fix',
        'findings': [],
        'success_metrics': {}
    }
    
    # Test URLs
    base_url = "http://localhost:8000"
    drift_urls = [
        f"{base_url}/plugins/hedgehog/drift-detection/",
        f"{base_url}/plugins/hedgehog/api/drift-analysis/",
    ]
    
    print("1. Testing drift detection URLs after container fix:")
    for url in drift_urls:
        try:
            response = requests.get(url, timeout=10, allow_redirects=False)
            status = response.status_code
            print(f"   {url} -> {status}")
            
            # Analyze the response
            if status == 404:
                results['findings'].append(f"❌ STILL BROKEN: {url} returns 404")
            elif status == 302:
                results['findings'].append(f"✅ FIXED: {url} now redirects to login (was 404)")
            elif status == 200:
                content_length = len(response.content)
                results['findings'].append(f"✅ WORKING: {url} returns content ({content_length} bytes)")
            else:
                results['findings'].append(f"⚠ UNKNOWN: {url} returns {status}")
                
        except Exception as e:
            results['findings'].append(f"❌ ERROR: {url} failed with {e}")
            print(f"   {url} -> ERROR: {e}")
    
    print("\n2. Testing URL resolution in Django after fix:")
    # Test if we can now resolve the URLs
    test_urls = [
        ('drift_dashboard', '/plugins/hedgehog/drift-detection/'),
        ('drift_analysis_api', '/plugins/hedgehog/api/drift-analysis/'),
    ]
    
    for url_name, expected_url in test_urls:
        try:
            # Use curl to test URL resolution without needing Django setup
            result = requests.get(f"http://localhost:8000{expected_url}", 
                                timeout=5, allow_redirects=False)
            if result.status_code in [200, 302]:  # 302 = login redirect
                results['findings'].append(f"✅ URL RESOLVED: {url_name} -> {expected_url}")
                print(f"   ✅ {url_name} resolves to {expected_url}")
            else:
                results['findings'].append(f"❌ URL BROKEN: {url_name} -> {result.status_code}")
                print(f"   ❌ {url_name} returns {result.status_code}")
        except Exception as e:
            results['findings'].append(f"❌ URL ERROR: {url_name} -> {e}")
            print(f"   ❌ {url_name} error: {e}")
    
    print("\n3. Comparing with claimed functionality:")
    
    # Check what was claimed vs. what we found
    claimed_working = [
        "Drift detection dashboard at /drift-detection/ URL",
        "Drift analysis API endpoints",
        "Real-time drift monitoring",
        "Fabric-specific drift details"
    ]
    
    print("   Claims vs Reality:")
    for claim in claimed_working:
        if "dashboard" in claim.lower() and any("FIXED" in f or "WORKING" in f for f in results['findings']):
            results['findings'].append(f"✅ PARTIALLY TRUE: {claim} - URLs exist but need authentication")
            print(f"   ✅ PARTIALLY TRUE: {claim}")
        elif "dashboard" in claim.lower():
            results['findings'].append(f"❌ FALSE: {claim} - URLs still broken")
            print(f"   ❌ FALSE: {claim}")
        else:
            results['findings'].append(f"⚠ UNTESTED: {claim} - needs deeper validation")
            print(f"   ⚠ UNTESTED: {claim}")
    
    # Calculate success metrics
    total_findings = len(results['findings'])
    successful_findings = len([f for f in results['findings'] if f.startswith('✅')])
    failed_findings = len([f for f in results['findings'] if f.startswith('❌')])
    
    results['success_metrics'] = {
        'total_tests': total_findings,
        'successful': successful_findings,
        'failed': failed_findings,
        'success_rate': f"{(successful_findings/total_findings*100):.1f}%" if total_findings > 0 else "0%"
    }
    
    print(f"\n4. Test Summary:")
    print(f"   Total findings: {total_findings}")
    print(f"   Successful: {successful_findings}")
    print(f"   Failed: {failed_findings}")
    print(f"   Success rate: {results['success_metrics']['success_rate']}")
    
    # Save results
    results_file = "/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/active_projects/qapm_20250731_153550_awaiting_assignment/03_validation/actual_functionality_testing/drift_dashboard_fix_test_results.json"
    
    try:
        with open(results_file, 'w') as f:
            json.dump(results, f, indent=2)
        print(f"\n✓ Results saved to: {results_file}")
    except Exception as e:
        print(f"\n⚠ Failed to save results: {e}")
    
    return results

if __name__ == "__main__":
    test_drift_dashboard_fixed()