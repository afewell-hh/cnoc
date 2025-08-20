#!/usr/bin/env python3
"""
Test NetBox authentication with different credentials
"""

import requests
import re

def test_auth(username, password):
    session = requests.Session()
    
    # Get login page and CSRF token
    response = session.get("http://localhost:8000/login/")
    match = re.search(r'name="csrfmiddlewaretoken" value="([^"]+)"', response.text)
    if not match:
        print(f"❌ {username}: No CSRF token found")
        return False
    
    csrf_token = match.group(1)
    
    # Attempt login
    login_data = {
        'username': username,
        'password': password,
        'csrfmiddlewaretoken': csrf_token,
    }
    
    response = session.post(
        "http://localhost:8000/login/",
        data=login_data,
        headers={'Referer': 'http://localhost:8000/login/'},
        allow_redirects=False
    )
    
    print(f"🧪 {username}: Status {response.status_code}")
    
    if response.status_code == 302:
        # Check redirect location
        location = response.headers.get('Location', '')
        if 'login' not in location:
            print(f"✅ {username}: Login successful - redirected to {location}")
            return True
        else:
            print(f"❌ {username}: Login failed - redirected back to login")
            return False
    elif response.status_code == 200:
        # Check if we're still on login page
        if 'login' in response.text.lower() and 'username' in response.text:
            print(f"❌ {username}: Login failed - still on login page")
            return False
        else:
            print(f"✅ {username}: Login successful")
            return True
    else:
        print(f"❌ {username}: Unexpected status {response.status_code}")
        return False

def main():
    # Common NetBox default credentials to try
    credentials = [
        ('admin', 'admin'),
        ('admin', 'password'),
        ('admin', 'netbox'),
        ('admin', ''),
        ('testadmin', 'admin'),
        ('testadmin', 'password'),
        ('afewell', 'admin'),
        ('afewell', 'password'),
    ]
    
    print("🔐 Testing NetBox Authentication")
    print("=" * 40)
    
    for username, password in credentials:
        if test_auth(username, password):
            print(f"\n🎉 Found working credentials: {username} / {password}")
            break
    else:
        print("\n❌ No working credentials found")

if __name__ == "__main__":
    main()