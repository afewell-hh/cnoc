#!/usr/bin/env python3
"""
Test the correct fabric with gitops/hedgehog/fabric-1 path
"""

# Test the correct fabric
test_correct_fabric = """
from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService

print("=== TESTING CORRECT FABRIC ===")

# Find the fabric with the correct path
fabric = None
for f in HedgehogFabric.objects.filter(git_repository__url__contains='gitops-test-1'):
    print(f"Fabric: {f.name}")
    print(f"  GitOps Dir: {f.gitops_directory}")
    if f.gitops_directory == '/gitops/hedgehog/fabric-1/':
        fabric = f
        print("  >>> THIS IS THE CORRECT FABRIC")
        break

if not fabric:
    print("ERROR: No fabric with correct path found")
    # Show the paths that exist
    print("Available GitOps directories:")
    for f in HedgehogFabric.objects.filter(git_repository__url__contains='gitops-test-1'):
        print(f"  - {f.name}: {f.gitops_directory}")
else:
    print(f"Testing fabric: {fabric.name}")
    
    try:
        onboarding_service = GitOpsOnboardingService(fabric)
        github_client = onboarding_service._get_github_client(fabric.git_repository)
        
        # Test the correct path (remove leading slash)
        correct_path = "gitops/hedgehog/fabric-1"
        print(f"Testing GitHub path: {correct_path}")
        
        # Check if directory exists
        try:
            contents = github_client.get_directory_contents(correct_path)
            print(f"Directory found with {len(contents)} items:")
            for item in contents:
                print(f"  - {item.get('name')} ({item.get('type')})")
        except Exception as e:
            print(f"Directory check failed: {e}")
        
        # Check raw subdirectory
        raw_path = f"{correct_path}/raw"
        print(f"Testing raw directory: {raw_path}")
        
        try:
            raw_contents = github_client.get_directory_contents(raw_path)
            print(f"Raw directory found with {len(raw_contents)} files:")
            for file_info in raw_contents:
                print(f"  - {file_info.get('name')} ({file_info.get('type')})")
                
            # Test file content retrieval
            if raw_contents:
                first_file = raw_contents[0]
                if first_file.get('type') == 'file':
                    filename = first_file['name']
                    file_path = f"{raw_path}/{filename}"
                    print(f"Testing file retrieval: {file_path}")
                    try:
                        content = github_client.get_file_content(file_path)
                        print(f"Successfully retrieved {filename}: {len(content)} bytes")
                    except Exception as e:
                        print(f"File retrieval failed: {e}")
                        
        except Exception as e:
            print(f"Raw directory check failed: {e}")
        
        # Now test what happens if we fix the fabric's gitops_directory
        print("\\n=== TESTING PATH CORRECTION ===")
        
        # Show current vs expected
        print(f"Current path: {fabric.gitops_directory}")
        print(f"Expected path: gitops/hedgehog/fabric-1")
        print(f"Issue: Current path has leading slash and trailing slash")
        
        # Test sync with corrected understanding
        print("\\nTesting sync with path issue identified...")
        
        try:
            sync_result = onboarding_service.sync_github_repository(validate_only=False)
            print(f"Sync success: {sync_result.get('success')}")
            print(f"Files processed: {sync_result.get('files_processed', 0)}")
            
            if sync_result.get('error'):
                print(f"Sync error: {sync_result['error']}")
            
            operations = sync_result.get('github_operations', [])
            print(f"Operations: {len(operations)}")
            for op in operations:
                print(f"  - {op}")
        except Exception as e:
            print(f"Sync failed: {e}")
            import traceback
            traceback.print_exc()
            
    except Exception as e:
        print(f"ERROR: {e}")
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
    print("TESTING CORRECT FABRIC WITH PROPER PATH")
    print("=" * 80)
    
    stdout, stderr, code = run_django_command(test_correct_fabric)
    print(stdout)
    if stderr:
        print(f"STDERR: {stderr}")
    
    print("\n" + "=" * 80)
    print("ANALYSIS COMPLETE")
    print("=" * 80)