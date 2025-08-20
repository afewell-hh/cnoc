#!/usr/bin/env python3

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

def check_api_schema():
    """Check the API schema for fabric fields"""
    netbox_url = os.getenv('NETBOX_URL', 'http://localhost:8000/')
    netbox_token = os.getenv('NETBOX_TOKEN')
    
    session = requests.Session()
    session.headers.update({
        'Authorization': f'Token {netbox_token}',
        'Content-Type': 'application/json',
        'Accept': 'application/json'
    })
    
    try:
        url = urljoin(netbox_url, 'api/plugins/hedgehog/fabrics/')
        response = session.options(url)
        response.raise_for_status()
        
        schema = response.json()
        
        # Look for sync_status choices
        if 'actions' in schema and 'POST' in schema['actions']:
            post_schema = schema['actions']['POST']
            
            if 'sync_status' in post_schema:
                sync_status_field = post_schema['sync_status']
                print("sync_status field info:")
                print(json.dumps(sync_status_field, indent=2))
                
            if 'watch_crd_types' in post_schema:
                watch_field = post_schema['watch_crd_types']
                print("\nwatch_crd_types field info:")
                print(json.dumps(watch_field, indent=2))
        
        # Save full schema for analysis
        with open('/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/k8s_sync_validation/temp/fabric_api_schema.json', 'w') as f:
            json.dump(schema, f, indent=2)
            
        print("\nFull schema saved to temp/fabric_api_schema.json")
        
    except requests.exceptions.RequestException as e:
        print(f"Error: {e}")

if __name__ == '__main__':
    # Create temp dir
    os.makedirs('/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/k8s_sync_validation/temp', exist_ok=True)
    check_api_schema()