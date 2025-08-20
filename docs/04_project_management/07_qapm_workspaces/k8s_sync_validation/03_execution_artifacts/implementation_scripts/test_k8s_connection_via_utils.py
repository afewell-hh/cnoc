#!/usr/bin/env python3
"""
Test K8s connection and sync using the existing utils.kubernetes module
"""

import os
import json
import subprocess
import time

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

def test_k8s_connection_and_sync():
    """Test K8s connection and sync using existing utilities"""
    fabric_id = 26
    
    print("=== TESTING K8S CONNECTION AND SYNC VIA UTILS ===")
    
    # Create a Django shell script to test connection and sync
    django_script = f'''
from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.utils.kubernetes import KubernetesClient
import json
import traceback
from datetime import datetime

try:
    print("Getting fabric...")
    fabric = HedgehogFabric.objects.get(id={fabric_id})
    print(f"Found fabric: {{fabric.name}}")
    
    print("\\nChecking K8s configuration...")
    print(f"  kubernetes_server: {{fabric.kubernetes_server}}")
    print(f"  kubernetes_token: {{'SET' if fabric.kubernetes_token else 'EMPTY'}}")
    print(f"  kubernetes_ca_cert: {{'SET' if fabric.kubernetes_ca_cert else 'EMPTY'}}")
    print(f"  kubernetes_namespace: {{fabric.kubernetes_namespace}}")
    
    # Initialize the Kubernetes client
    print("\\nInitializing Kubernetes client...")
    k8s_client = KubernetesClient(fabric)
    
    # Test connection
    print("\\nTesting Kubernetes connection...")
    connection_result = k8s_client.test_connection()
    print(f"Connection test result: {{connection_result}}")
    
    if connection_result.get('success', False):
        print("✅ Kubernetes connection successful")
        
        # Update fabric connection status
        fabric.connection_status = 'connected'
        fabric.connection_error = ''
        
        # Try to list some resources
        print("\\nListing Kubernetes resources...")
        try:
            # Check what methods are available
            available_methods = [method for method in dir(k8s_client) if not method.startswith('_')]
            print(f"Available methods: {{available_methods}}")
            
            # Try to sync or list CRDs
            if hasattr(k8s_client, 'sync_from_kubernetes'):
                print("\\nAttempting sync_from_kubernetes...")
                sync_result = k8s_client.sync_from_kubernetes()
                print(f"Sync result: {{sync_result}}")
                
                if sync_result.get('success', False):
                    print("✅ Kubernetes synchronization successful")
                    fabric.sync_status = 'synced'
                    fabric.sync_error = ''
                    fabric.last_sync = datetime.now()
                    
                    # Update CRD counts if available
                    if 'counts' in sync_result:
                        counts = sync_result['counts']
                        fabric.cached_crd_count = counts.get('total', 0)
                        fabric.cached_vpc_count = counts.get('vpcs', 0) 
                        fabric.cached_connection_count = counts.get('connections', 0)
                        
                else:
                    print("❌ Kubernetes synchronization failed")
                    fabric.sync_status = 'error'
                    fabric.sync_error = sync_result.get('error', 'Unknown sync error')
                    
            elif hasattr(k8s_client, 'list_crds'):
                print("\\nAttempting to list CRDs...")
                crds_result = k8s_client.list_crds()
                print(f"CRDs result: {{crds_result}}")
                
            elif hasattr(k8s_client, 'get_cluster_info'):
                print("\\nAttempting to get cluster info...")
                cluster_info = k8s_client.get_cluster_info()
                print(f"Cluster info: {{cluster_info}}")
                
            else:
                print("No suitable sync method found, but connection is working")
                
        except Exception as sync_e:
            print(f"❌ Sync attempt failed: {{sync_e}}")
            fabric.sync_status = 'error'
            fabric.sync_error = str(sync_e)
            
        fabric.save()
        print("✅ Fabric state updated")
            
    else:
        print("❌ Kubernetes connection failed")
        fabric.connection_status = 'error'
        fabric.connection_error = connection_result.get('error', 'Unknown connection error')
        fabric.save()
    
    # Export final state
    fabric.refresh_from_db()
    result = {{
        "fabric_id": fabric.id,
        "fabric_name": fabric.name,
        "connection_status": fabric.connection_status,
        "connection_error": fabric.connection_error,
        "sync_status": fabric.sync_status,
        "sync_error": fabric.sync_error,
        "last_sync": fabric.last_sync.isoformat() if fabric.last_sync else None,
        "cached_crd_count": fabric.cached_crd_count,
        "cached_vpc_count": fabric.cached_vpc_count,
        "cached_connection_count": fabric.cached_connection_count,
        "vpcs_count": fabric.vpcs_count,
        "connections_count": fabric.connections_count,
        "switches_count": fabric.switches_count,
        "servers_count": fabric.servers_count,
        "drift_status": fabric.drift_status,
        "connection_test_result": connection_result,
        "timestamp": datetime.now().isoformat()
    }}
    
    with open('/tmp/k8s_connection_test_result.json', 'w') as f:
        json.dump(result, f, indent=2)
        
    print("\\n=== FINAL FABRIC STATE ===")
    print(f"Connection Status: {{fabric.connection_status}}")
    print(f"Sync Status: {{fabric.sync_status}}")
    print(f"Last Sync: {{fabric.last_sync}}")
    print(f"CRD Count: {{fabric.cached_crd_count}}")
    print(f"Drift Status: {{fabric.drift_status}}")
        
except Exception as e:
    print(f"❌ ERROR: {{e}}")
    traceback.print_exc()
    
    result = {{
        "error": str(e),
        "traceback": traceback.format_exc(),
        "timestamp": datetime.now().isoformat()
    }}
    
    with open('/tmp/k8s_connection_test_result.json', 'w') as f:
        json.dump(result, f, indent=2)
'''
    
    try:
        # Execute the Django shell script in the NetBox container
        cmd = [
            'sudo', 'docker', 'exec', '-i', 'netbox-docker-netbox-1',
            'python', '/opt/netbox/netbox/manage.py', 'shell'
        ]
        
        print("Executing K8s connection test in NetBox container...")
        result = subprocess.run(cmd, input=django_script, text=True, 
                              capture_output=True, timeout=180)
        
        print("STDOUT:")
        print(result.stdout)
        
        if result.stderr:
            print("STDERR:")
            print(result.stderr)
            
        # Copy the result file from the container
        os.makedirs('/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/k8s_sync_validation/04_evidence_collection/test_results', exist_ok=True)
        
        copy_cmd = [
            'sudo', 'docker', 'cp',
            'netbox-docker-netbox-1:/tmp/k8s_connection_test_result.json',
            '/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/k8s_sync_validation/04_evidence_collection/test_results/k8s_connection_test_result.json'
        ]
        
        try:
            subprocess.run(copy_cmd, check=True)
            print("\n✅ Connection test result copied to evidence collection")
        except subprocess.CalledProcessError:
            print("\n⚠️  Could not copy result file (may not have been created)")
        
        return result.returncode == 0
        
    except subprocess.TimeoutExpired:
        print("❌ ERROR: Command timed out")
        return False
    except Exception as e:
        print(f"❌ ERROR: {e}")
        return False

if __name__ == '__main__':
    success = test_k8s_connection_and_sync()
    print(f"\nK8s connection test {'succeeded' if success else 'failed'}")