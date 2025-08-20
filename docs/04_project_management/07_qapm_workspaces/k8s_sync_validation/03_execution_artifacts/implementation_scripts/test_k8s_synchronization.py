#!/usr/bin/env python3
"""
Test Kubernetes synchronization functionality
"""

import os
import json
import requests
import time
from datetime import datetime
from urllib.parse import urljoin

# Load environment variables from .env file
def load_env_file(env_path='/home/ubuntu/cc/hedgehog-netbox-plugin/.env'):
    """Load environment variables from .env file"""
    if os.path.exists(env_path):
        with open(env_path, 'r') as f:
            for line in f:
                line = line.strip()
                if line and not line.startswith('#') and '=' in line:
                    key, value = line.split('=', 1)
                    # Remove quotes if present
                    value = value.strip('"\'')
                    os.environ[key] = value

# Load environment variables
load_env_file()

def test_k8s_synchronization():
    """Test K8s synchronization functionality"""
    netbox_url = os.getenv('NETBOX_URL', 'http://localhost:8000/')
    netbox_token = os.getenv('NETBOX_TOKEN')
    fabric_id = 26
    
    session = requests.Session()
    session.headers.update({
        'Authorization': f'Token {netbox_token}',
        'Content-Type': 'application/json',
        'Accept': 'application/json'
    })
    
    test_results = {
        'test_timestamp': datetime.now().isoformat(),
        'fabric_id': fabric_id,
        'tests': [],
        'overall_status': 'UNKNOWN'
    }
    
    print("=== TESTING K8S SYNCHRONIZATION FUNCTIONALITY ===")
    
    # Test 1: Get initial fabric state
    print("\n1. Getting initial fabric state...")
    try:
        url = urljoin(netbox_url, f'api/plugins/hedgehog/fabrics/{fabric_id}/')
        response = session.get(url)
        response.raise_for_status()
        
        initial_fabric = response.json()
        print(f"   ✅ Initial state retrieved")
        print(f"   - Sync status: {initial_fabric.get('sync_status')}")
        print(f"   - Last sync: {initial_fabric.get('last_sync')}")
        print(f"   - Connection status: {initial_fabric.get('connection_status')}")
        print(f"   - CRD count: {initial_fabric.get('cached_crd_count', 0)}")
        
        test_results['tests'].append({
            'test': 'get_initial_fabric_state',
            'status': 'PASSED',
            'details': {
                'sync_status': initial_fabric.get('sync_status'),
                'last_sync': initial_fabric.get('last_sync'),
                'connection_status': initial_fabric.get('connection_status'),
                'cached_crd_count': initial_fabric.get('cached_crd_count', 0)
            }
        })
        
    except Exception as e:
        print(f"   ❌ Failed: {e}")
        test_results['tests'].append({
            'test': 'get_initial_fabric_state',
            'status': 'FAILED',
            'error': str(e)
        })
        return test_results
    
    # Test 2: Check if sync endpoint exists
    print("\n2. Testing sync endpoint availability...")
    try:
        sync_url = urljoin(netbox_url, f'api/plugins/hedgehog/fabrics/{fabric_id}/sync/')
        
        # Try a GET request first to see if the endpoint exists
        response = session.get(sync_url)
        
        if response.status_code == 405:  # Method Not Allowed - endpoint exists but GET not supported
            print(f"   ✅ Sync endpoint exists (GET not allowed, which is expected)")
            endpoint_exists = True
        elif response.status_code == 404:
            print(f"   ❌ Sync endpoint not found")
            endpoint_exists = False
        else:
            print(f"   ℹ️  Sync endpoint responded with status {response.status_code}")
            endpoint_exists = True
            
        test_results['tests'].append({
            'test': 'sync_endpoint_availability',
            'status': 'PASSED' if endpoint_exists else 'FAILED',
            'details': {'status_code': response.status_code}
        })
        
        if not endpoint_exists:
            return test_results
            
    except Exception as e:
        print(f"   ❌ Failed: {e}")
        test_results['tests'].append({
            'test': 'sync_endpoint_availability',
            'status': 'FAILED',
            'error': str(e)
        })
        return test_results
    
    # Test 3: Trigger GitOps sync (to establish baseline)
    print("\n3. Triggering GitOps sync...")
    try:
        sync_data = {'sync_source': 'gitops'}
        response = session.post(sync_url, json=sync_data)
        
        if response.status_code in [200, 202]:
            sync_result = response.json()
            print(f"   ✅ GitOps sync triggered successfully")
            print(f"   - Response: {sync_result}")
            
            test_results['tests'].append({
                'test': 'gitops_sync_trigger',
                'status': 'PASSED',
                'details': sync_result
            })
        else:
            print(f"   ❌ GitOps sync failed: {response.status_code} - {response.text}")
            test_results['tests'].append({
                'test': 'gitops_sync_trigger',
                'status': 'FAILED',
                'details': {'status_code': response.status_code, 'response': response.text}
            })
            
    except Exception as e:
        print(f"   ❌ Failed: {e}")
        test_results['tests'].append({
            'test': 'gitops_sync_trigger',
            'status': 'FAILED',
            'error': str(e)
        })
    
    # Test 4: Wait and check fabric state after GitOps sync
    print("\n4. Checking fabric state after GitOps sync...")
    time.sleep(5)  # Wait for sync to process
    
    try:
        response = session.get(url)
        response.raise_for_status()
        post_gitops_fabric = response.json()
        
        print(f"   ✅ Post-GitOps state retrieved")
        print(f"   - Sync status: {post_gitops_fabric.get('sync_status')}")
        print(f"   - Last sync: {post_gitops_fabric.get('last_sync')}")
        print(f"   - CRD count: {post_gitops_fabric.get('cached_crd_count', 0)}")
        print(f"   - Drift status: {post_gitops_fabric.get('drift_status')}")
        
        test_results['tests'].append({
            'test': 'post_gitops_sync_state',
            'status': 'PASSED',
            'details': {
                'sync_status': post_gitops_fabric.get('sync_status'),
                'last_sync': post_gitops_fabric.get('last_sync'),
                'cached_crd_count': post_gitops_fabric.get('cached_crd_count', 0),
                'drift_status': post_gitops_fabric.get('drift_status')
            }
        })
        
    except Exception as e:
        print(f"   ❌ Failed: {e}")
        test_results['tests'].append({
            'test': 'post_gitops_sync_state',
            'status': 'FAILED',
            'error': str(e)
        })
    
    # Test 5: Trigger K8s sync
    print("\n5. Triggering Kubernetes sync...")
    try:
        sync_data = {'sync_source': 'kubernetes'}
        response = session.post(sync_url, json=sync_data)
        
        if response.status_code in [200, 202]:
            k8s_sync_result = response.json()
            print(f"   ✅ K8s sync triggered successfully")
            print(f"   - Response: {k8s_sync_result}")
            
            test_results['tests'].append({
                'test': 'k8s_sync_trigger',
                'status': 'PASSED',
                'details': k8s_sync_result
            })
        else:
            print(f"   ❌ K8s sync failed: {response.status_code} - {response.text}")
            test_results['tests'].append({
                'test': 'k8s_sync_trigger',
                'status': 'FAILED',
                'details': {'status_code': response.status_code, 'response': response.text}
            })
            
    except Exception as e:
        print(f"   ❌ Failed: {e}")
        test_results['tests'].append({
            'test': 'k8s_sync_trigger',
            'status': 'FAILED',
            'error': str(e)
        })
    
    # Test 6: Monitor sync completion
    print("\n6. Monitoring sync completion...")
    max_wait = 60  # Wait up to 60 seconds
    check_interval = 5
    start_time = time.time()
    
    try:
        while time.time() - start_time < max_wait:
            response = session.get(url)
            response.raise_for_status()
            current_fabric = response.json()
            
            sync_status = current_fabric.get('sync_status')
            sync_error = current_fabric.get('sync_error', '')
            
            print(f"   - Sync status: {sync_status}, Error: {sync_error if sync_error else 'None'}")
            
            if sync_status in ['synced'] and not sync_error:
                print(f"   ✅ Sync completed successfully")
                test_results['tests'].append({
                    'test': 'sync_completion_monitoring',
                    'status': 'PASSED',
                    'details': {
                        'final_sync_status': sync_status,
                        'wait_time': time.time() - start_time
                    }
                })
                break
            elif sync_error:
                print(f"   ❌ Sync completed with error: {sync_error}")
                test_results['tests'].append({
                    'test': 'sync_completion_monitoring',
                    'status': 'FAILED',
                    'details': {
                        'sync_status': sync_status,
                        'sync_error': sync_error
                    }
                })
                break
                
            time.sleep(check_interval)
        else:
            print(f"   ⚠️  Sync monitoring timed out after {max_wait} seconds")
            test_results['tests'].append({
                'test': 'sync_completion_monitoring',
                'status': 'TIMEOUT',
                'details': {'timeout_seconds': max_wait}
            })
            
    except Exception as e:
        print(f"   ❌ Failed: {e}")
        test_results['tests'].append({
            'test': 'sync_completion_monitoring',
            'status': 'FAILED',
            'error': str(e)
        })
    
    # Test 7: Final state validation
    print("\n7. Final state validation...")
    try:
        response = session.get(url)
        response.raise_for_status()
        final_fabric = response.json()
        
        print(f"   Final fabric state:")
        print(f"   - Sync status: {final_fabric.get('sync_status')}")
        print(f"   - Connection status: {final_fabric.get('connection_status')}")
        print(f"   - CRD count: {final_fabric.get('cached_crd_count', 0)}")
        print(f"   - Drift status: {final_fabric.get('drift_status')}")
        print(f"   - Last sync: {final_fabric.get('last_sync')}")
        
        test_results['tests'].append({
            'test': 'final_state_validation',
            'status': 'PASSED',
            'details': {
                'sync_status': final_fabric.get('sync_status'),
                'connection_status': final_fabric.get('connection_status'),
                'cached_crd_count': final_fabric.get('cached_crd_count', 0),
                'drift_status': final_fabric.get('drift_status'),
                'last_sync': final_fabric.get('last_sync')
            }
        })
        
    except Exception as e:
        print(f"   ❌ Failed: {e}")
        test_results['tests'].append({
            'test': 'final_state_validation',
            'status': 'FAILED',
            'error': str(e)
        })
    
    # Determine overall status
    passed_tests = len([t for t in test_results['tests'] if t['status'] == 'PASSED'])
    total_tests = len(test_results['tests'])
    
    if passed_tests == total_tests:
        test_results['overall_status'] = 'PASSED'
        print(f"\n✅ ALL TESTS PASSED ({passed_tests}/{total_tests})")
    else:
        test_results['overall_status'] = 'PARTIAL' if passed_tests > 0 else 'FAILED'
        print(f"\n⚠️  PARTIAL SUCCESS ({passed_tests}/{total_tests} tests passed)")
    
    # Save test results
    os.makedirs('/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/k8s_sync_validation/04_evidence_collection/test_results', exist_ok=True)
    
    with open('/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/k8s_sync_validation/04_evidence_collection/test_results/k8s_synchronization_test_results.json', 'w') as f:
        json.dump(test_results, f, indent=2)
        
    print(f"\n📄 Test results saved to evidence collection")
    
    return test_results

if __name__ == '__main__':
    results = test_k8s_synchronization()
    print(f"\nK8s synchronization testing {'PASSED' if results['overall_status'] == 'PASSED' else 'COMPLETED WITH ISSUES'}")