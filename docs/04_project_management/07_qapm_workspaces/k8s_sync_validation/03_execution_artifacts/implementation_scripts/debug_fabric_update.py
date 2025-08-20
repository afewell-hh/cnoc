#!/usr/bin/env python3
"""
Debug fabric update to understand the 400 error
"""

import os
import json
import requests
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

def test_fabric_update():
    """Test fabric update with different payloads"""
    netbox_url = os.getenv('NETBOX_URL', 'http://localhost:8000/')
    netbox_token = os.getenv('NETBOX_TOKEN')
    k8s_server = os.getenv('TEST_FABRIC_K8S_API_SERVER')
    k8s_token = os.getenv('TEST_FABRIC_K8S_TOKEN')
    k8s_ca_cert = os.getenv('TEST_FABRIC_K8S_API_SERVER_CA')
    fabric_id = 26
    
    session = requests.Session()
    session.headers.update({
        'Authorization': f'Token {netbox_token}',
        'Content-Type': 'application/json',
        'Accept': 'application/json'
    })
    
    # First, get current fabric state
    print("=== GETTING CURRENT FABRIC STATE ===")
    try:
        url = urljoin(netbox_url, f'api/plugins/hedgehog/fabrics/{fabric_id}/')
        response = session.get(url)
        response.raise_for_status()
        
        fabric_data = response.json()
        print(f"Current fabric data (partial):")
        print(f"  ID: {fabric_data.get('id')}")
        print(f"  Name: {fabric_data.get('name')}")
        print(f"  kubernetes_server: '{fabric_data.get('kubernetes_server')}'")
        print(f"  kubernetes_token: {'SET' if fabric_data.get('kubernetes_token') else 'EMPTY'}")
        print(f"  kubernetes_ca_cert: {'SET' if fabric_data.get('kubernetes_ca_cert') else 'EMPTY'}")
        print(f"  kubernetes_namespace: '{fabric_data.get('kubernetes_namespace')}'")
        
    except requests.exceptions.RequestException as e:
        print(f"Error getting fabric: {e}")
        if hasattr(e.response, 'text'):
            print(f"Response: {e.response.text}")
        return
    
    # Test different update payloads
    test_payloads = [
        {
            "name": "Test 1: Only server",
            "data": {
                'kubernetes_server': k8s_server
            }
        },
        {
            "name": "Test 2: Server and namespace", 
            "data": {
                'kubernetes_server': k8s_server,
                'kubernetes_namespace': 'default'
            }
        },
        {
            "name": "Test 3: All K8s fields",
            "data": {
                'kubernetes_server': k8s_server,
                'kubernetes_token': k8s_token,
                'kubernetes_ca_cert': k8s_ca_cert,
                'kubernetes_namespace': 'default'
            }
        }
    ]
    
    for test in test_payloads:
        print(f"\n=== {test['name']} ===")
        try:
            url = urljoin(netbox_url, f'api/plugins/hedgehog/fabrics/{fabric_id}/')
            response = session.patch(url, json=test['data'])
            
            if response.status_code == 200:
                print("✅ SUCCESS")
                updated_data = response.json()
                print(f"  Updated kubernetes_server: '{updated_data.get('kubernetes_server')}'")
                break  # Stop on first success
            else:
                print(f"❌ FAILED: {response.status_code}")
                print(f"  Response: {response.text}")
                
        except requests.exceptions.RequestException as e:
            print(f"❌ ERROR: {e}")
            if hasattr(e.response, 'text'):
                print(f"  Response: {e.response.text}")

if __name__ == '__main__':
    test_fabric_update()