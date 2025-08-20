#!/usr/bin/env python3
import requests
import re

session = requests.Session()

# Get login page and CSRF token
response = session.get("http://localhost:8000/login/")
match = re.search(r'name="csrfmiddlewaretoken" value="([^"]+)"', response.text)
csrf_token = match.group(1)

# Login
login_data = {
    'username': 'admin',
    'password': 'admin123',
    'csrfmiddlewaretoken': csrf_token,
}

response = session.post(
    "http://localhost:8000/login/",
    data=login_data,
    headers={'Referer': 'http://localhost:8000/login/'},
    allow_redirects=True
)

if response.status_code == 200:
    print("✅ Authenticated successfully")
    
    # Test drift detection and get detailed error
    print("\n🧪 Testing drift detection dashboard...")
    drift_response = session.get("http://localhost:8000/plugins/hedgehog/drift-detection/")
    print(f"Status: {drift_response.status_code}")
    if drift_response.status_code != 200:
        print("Error response:")
        print(drift_response.text[:2000])
        
        # Save full error to file
        with open('/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/active_projects/qapm_20250731_153550_awaiting_assignment/03_validation/failed_features_documentation/drift_detection_error.html', 'w') as f:
            f.write(drift_response.text)
        print("Full error saved to drift_detection_error.html")
    
    # Test fabric creation and get detailed error
    print("\n🧪 Testing fabric creation form...")
    fabric_response = session.get("http://localhost:8000/plugins/hedgehog/fabrics/add/")
    print(f"Status: {fabric_response.status_code}")
    if fabric_response.status_code != 200:
        print("Error response:")
        print(fabric_response.text[:2000])
        
        # Save full error to file
        with open('/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/active_projects/qapm_20250731_153550_awaiting_assignment/03_validation/failed_features_documentation/fabric_creation_error.html', 'w') as f:
            f.write(fabric_response.text)
        print("Full error saved to fabric_creation_error.html")
    
    # Test other URLs that should work
    print("\n🧪 Testing basic plugin pages...")
    test_urls = [
        "/plugins/hedgehog/",
        "/plugins/hedgehog/fabrics/",
        "/plugins/hedgehog/git-repositories/",
        "/plugins/hedgehog/vpcs/"
    ]
    
    for url in test_urls:
        resp = session.get(f"http://localhost:8000{url}")
        status = "✅" if resp.status_code == 200 else "❌"
        print(f"{status} {url}: {resp.status_code}")
        if resp.status_code != 200:
            error_file = f"/home/ubuntu/cc/hedgehog-netbox-plugin/project_management/07_qapm_workspaces/active_projects/qapm_20250731_153550_awaiting_assignment/03_validation/failed_features_documentation/{url.replace('/', '_').replace('plugins_hedgehog_', '')}_error.html"
            with open(error_file, 'w') as f:
                f.write(resp.text)
            print(f"  Error saved to {error_file}")

else:
    print("❌ Authentication failed")