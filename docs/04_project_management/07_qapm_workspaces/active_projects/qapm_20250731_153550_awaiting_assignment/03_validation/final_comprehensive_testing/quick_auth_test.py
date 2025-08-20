#!/usr/bin/env python3
import requests
import re

session = requests.Session()

# Get login page and CSRF token
response = session.get("http://localhost:8000/login/")
match = re.search(r'name="csrfmiddlewaretoken" value="([^"]+)"', response.text)
csrf_token = match.group(1)

# Attempt login with new password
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

print(f"Status: {response.status_code}")
print(f"URL: {response.url}")
print(f"Success: {'dashboard' in response.url or 'home' in response.url or response.url == 'http://localhost:8000/'}")

if response.status_code == 200 and ('dashboard' in response.url or response.url == 'http://localhost:8000/'):
    print("✅ Authentication successful!")
    
    # Test drift detection URL
    drift_response = session.get("http://localhost:8000/plugins/hedgehog/drift-detection/")
    print(f"Drift detection: {drift_response.status_code}")
    if drift_response.status_code == 200:
        print("✅ Drift detection dashboard accessible!")
        print(f"Content size: {len(drift_response.content)} bytes")
    else:
        print(f"❌ Drift detection failed: {drift_response.status_code}")
        
    # Test fabric creation
    fabric_response = session.get("http://localhost:8000/plugins/hedgehog/fabrics/add/")
    print(f"Fabric creation: {fabric_response.status_code}")
    if fabric_response.status_code == 200:
        print("✅ Fabric creation form accessible!")
        # Check for GitOps features
        content = fabric_response.text
        gitops_features = ['gitops', 'git_directory', 'repository', 'ingestion']
        found = [f for f in gitops_features if f.lower() in content.lower()]
        print(f"GitOps features found: {found}")
    else:
        print(f"❌ Fabric creation failed: {fabric_response.status_code}")
        
else:
    print("❌ Authentication failed")
    print(response.text[:500])