#!/usr/bin/env python3
"""
Implement the fix and validate that it works
"""

fix_and_test = """
from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService

print("=== IMPLEMENTING FIX ===")

# Find the correct fabric
fabric = HedgehogFabric.objects.get(name="Test Fabric for GitOps Initialization")
print(f"Found fabric: {fabric.name}")
print(f"Current GitOps directory: '{fabric.gitops_directory}'")

# Show the issue
if fabric.gitops_directory.startswith('/') or fabric.gitops_directory.endswith('/'):
    print("❌ ISSUE: Path has leading or trailing slashes")
    print(f"   Current: '{fabric.gitops_directory}'")
    
    # Apply the fix
    original_path = fabric.gitops_directory
    corrected_path = fabric.gitops_directory.strip('/')
    
    print(f"   Corrected: '{corrected_path}'")
    
    # Update the fabric
    fabric.gitops_directory = corrected_path
    fabric.save()
    
    print("✅ Fix applied and saved")
    
    # Refresh from database
    fabric.refresh_from_db()
    print(f"✅ Verified updated path: '{fabric.gitops_directory}'")
    
else:
    print("✅ Path format is already correct")

print("\\n=== TESTING AFTER FIX ===")

try:
    onboarding_service = GitOpsOnboardingService(fabric)
    github_client = onboarding_service._get_github_client(fabric.git_repository)
    
    # Test GitHub access with corrected path
    print(f"Testing GitHub access with path: '{fabric.gitops_directory}'")
    
    # Check main directory
    try:
        contents = github_client.get_directory_contents(fabric.gitops_directory)
        print(f"✅ Main directory accessible: {len(contents)} items")
    except Exception as e:
        print(f"❌ Main directory failed: {e}")
    
    # Check raw directory
    raw_path = f"{fabric.gitops_directory}/raw"
    try:
        raw_contents = github_client.get_directory_contents(raw_path)
        print(f"✅ Raw directory accessible: {len(raw_contents)} files")
        
        yaml_files = [f for f in raw_contents if f.get('name', '').endswith('.yaml') and f.get('name') != '.gitkeep']
        print(f"✅ YAML files found: {len(yaml_files)}")
        for f in yaml_files:
            print(f"   - {f.get('name')}")
            
    except Exception as e:
        print(f"❌ Raw directory failed: {e}")
    
    print("\\n=== RUNNING SYNC TEST ===")
    
    # Test the sync now
    sync_result = onboarding_service.sync_github_repository(validate_only=False)
    print(f"Sync success: {sync_result.get('success')}")
    print(f"Files processed: {sync_result.get('files_processed', 0)}")
    
    if sync_result.get('error'):
        print(f"Sync error: {sync_result['error']}")
    
    operations = sync_result.get('github_operations', [])
    print(f"GitHub operations: {len(operations)}")
    for op in operations:
        print(f"  - {op}")
    
    # Final diagnosis
    print("\\n=== FINAL DIAGNOSIS ===")
    if sync_result.get('success'):
        files_processed = sync_result.get('files_processed', 0)
        if files_processed > 0:
            print(f"🎉 SUCCESS: Fix works! Processed {files_processed} files")
        else:
            print("⚠️  Sync succeeded but still no files processed")
            print("   This may indicate another issue beyond path formatting")
    else:
        print(f"❌ Sync still failing: {sync_result.get('error')}")

except Exception as e:
    print(f"❌ ERROR during testing: {e}")
    import traceback
    traceback.print_exc()
"""

import subprocess

def run_django_command(cmd):
    """Run a Django shell command"""
    # Write command to temporary file
    with open('/tmp/django_cmd.py', 'w') as f:
        f.write(cmd)
    
    # Copy to container
    subprocess.run(['sudo', 'docker', 'cp', '/tmp/django_cmd.py', 'netbox-docker-netbox-1:/tmp/django_cmd.py'])
    
    # Execute in Django shell
    result = subprocess.run(
        ['sudo', 'docker', 'exec', 'netbox-docker-netbox-1', 'python', '/opt/netbox/netbox/manage.py', 'shell', '-c', 'exec(open("/tmp/django_cmd.py").read())'],
        capture_output=True, text=True
    )
    
    return result.stdout, result.stderr, result.returncode

if __name__ == "__main__":
    print("IMPLEMENTING FIX AND VALIDATING SOLUTION")
    print("=" * 80)
    
    stdout, stderr, code = run_django_command(fix_and_test)
    print(stdout)
    if stderr:
        print(f"STDERR: {stderr}")
    
    print("\n" + "=" * 80)
    print("FIX IMPLEMENTATION COMPLETE")
    print("=" * 80)