#!/usr/bin/env python3
"""
Critical Mission: Test actual FGD synchronization with real GitHub repository
Repository: https://github.com/afewell-hh/gitops-test-1.git
FGD Path: gitops/hedgehog/fabric-1
Issue: Files in gitops/hedgehog/fabric-1/raw are not being processed

This script runs via Docker exec to access the NetBox Django environment
"""

import subprocess
import json
import sys
from pathlib import Path

# Docker container name for NetBox
NETBOX_CONTAINER = "netbox-docker-netbox-1"

def run_django_command(python_code):
    """Execute Python code in the NetBox Django environment via Docker"""
    # Escape quotes and format the command
    escaped_code = python_code.replace('"', '\\"').replace("'", "\\'")
    
    # Create the shell command
    shell_cmd = f'''
import os, django, sys, traceback, json
os.environ.setdefault("DJANGO_SETTINGS_MODULE", "netbox.settings")
django.setup()

try:
    {escaped_code}
except Exception as e:
    print(f"ERROR: {{e}}")
    traceback.print_exc()
'''
    
    # Execute via Docker
    cmd = [
        "sudo", "docker", "exec", "-i", NETBOX_CONTAINER,
        "python", "-c", shell_cmd
    ]
    
    try:
        result = subprocess.run(cmd, capture_output=True, text=True, timeout=30)
        return result.stdout, result.stderr, result.returncode
    except subprocess.TimeoutExpired:
        return "", "Command timed out", 1
    except Exception as e:
        return "", f"Execution failed: {e}", 1

def test_fabric_configuration():
    """Test 1: Find and examine the fabric configured for gitops-test-1 repository"""
    print("=" * 80)
    print("TEST 1: FABRIC CONFIGURATION ANALYSIS")
    print("=" * 80)
    
    python_code = '''
from netbox_hedgehog.models import HedgehogFabric

print("Searching for fabric using gitops-test-1 repository...")

# Find the fabric that uses this repository
fabrics = HedgehogFabric.objects.all()
target_fabric = None

print(f"Total fabrics found: {fabrics.count()}")

for fabric in fabrics:
    print(f"\\nFabric: {fabric.name}")
    if fabric.git_repository:
        print(f"  Repository URL: {fabric.git_repository.url}")
        print(f"  GitOps Directory: {fabric.gitops_directory}")
        
        if "afewell-hh/gitops-test-1" in fabric.git_repository.url:
            target_fabric = fabric
            print(f"  *** FOUND TARGET FABRIC: {fabric.name} ***")
            break
    else:
        print("  No git repository configured")

if not target_fabric:
    print("\\n❌ ERROR: No fabric found for the gitops-test-1 repository")
    print("\\nAvailable fabrics:")
    for fabric in fabrics:
        repo_info = fabric.git_repository.url if fabric.git_repository else "No repository"
        print(f"  - {fabric.name}: {repo_info}")
else:
    print(f"\\n✅ SUCCESS: Found target fabric")
    print(f"Fabric Name: {target_fabric.name}")
    print(f"GitOps Directory: {target_fabric.gitops_directory}")
    print(f"Repository: {target_fabric.git_repository.url}")
    print(f"Expected Path: gitops/hedgehog/fabric-1")
    
    # Validate the gitops_directory setting
    expected_path = "gitops/hedgehog/fabric-1"
    if target_fabric.gitops_directory == expected_path:
        print(f"✅ GitOps directory matches expected path")
    else:
        print(f"❌ GitOps directory mismatch:")
        print(f"   Expected: {expected_path}")
        print(f"   Actual: {target_fabric.gitops_directory}")
    
    # Store fabric info for next tests
    print(f"\\n=== FABRIC_INFO_JSON ===")
    fabric_info = {
        "id": target_fabric.id,
        "name": target_fabric.name,
        "gitops_directory": target_fabric.gitops_directory,
        "repository_url": target_fabric.git_repository.url if target_fabric.git_repository else None
    }
    print(json.dumps(fabric_info))
    print(f"=== END_FABRIC_INFO_JSON ===")
'''
    
    stdout, stderr, returncode = run_django_command(python_code)
    
    if returncode != 0:
        print(f"❌ Command failed with return code {returncode}")
        print(f"stderr: {stderr}")
        return None
    
    print(stdout)
    
    # Extract fabric info from output
    fabric_info = None
    lines = stdout.split('\n')
    capture_json = False
    json_lines = []
    
    for line in lines:
        if "=== FABRIC_INFO_JSON ===" in line:
            capture_json = True
            continue
        elif "=== END_FABRIC_INFO_JSON ===" in line:
            capture_json = False
            if json_lines:
                try:
                    fabric_info = json.loads('\n'.join(json_lines))
                except json.JSONDecodeError as e:
                    print(f"Failed to parse fabric info JSON: {e}")
            break
        elif capture_json:
            json_lines.append(line)
    
    return fabric_info

def test_github_access(fabric_info):
    """Test 2: Test GitHub repository access and analyze fabric directory structure"""
    print("\n" + "=" * 80)
    print("TEST 2: GITHUB REPOSITORY ACCESS")
    print("=" * 80)
    
    if not fabric_info:
        print("❌ Cannot test GitHub access: No fabric provided")
        return None
    
    python_code = f'''
from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService

# Get the fabric
fabric = HedgehogFabric.objects.get(id={fabric_info["id"]})
print(f"Testing fabric: {{fabric.name}}")

# Create GitOps onboarding service
onboarding_service = GitOpsOnboardingService(fabric)

# Test path calculations
print("\\nTesting path calculations...")
try:
    base_path = onboarding_service._get_base_directory_path()
    print(f"✅ Base directory path: {{base_path}}")
    print(f"Expected raw path: {{base_path / 'raw'}}")
    print(f"Expected managed path: {{base_path / 'managed'}}")
except Exception as e:
    print(f"❌ Path calculation failed: {{e}}")

# Test GitHub client access
print("\\nTesting GitHub client access...")
try:
    github_client = onboarding_service._get_github_client(fabric.git_repository)
    print(f"✅ GitHub client created successfully")
    
    # Test analyzing the fabric directory
    print(f"\\nAnalyzing fabric directory: {{fabric.gitops_directory}}")
    analysis = github_client.analyze_fabric_directory(fabric.gitops_directory)
    print(f"✅ GitHub analysis completed:")
    print(json.dumps(analysis, indent=2))
    
    # Check specifically for files in raw directory
    raw_path = f"{{fabric.gitops_directory}}/raw"
    print(f"\\nChecking raw directory: {{raw_path}}")
    raw_contents = github_client.get_directory_contents(raw_path)
    print(f"✅ Files in raw directory: {{len(raw_contents)}}")
    
    if raw_contents:
        print("Raw directory contents:")
        for file in raw_contents:
            print(f"  - {{file['name']}} ({{file.get('type', 'unknown')}})")
    else:
        print("❌ No files found in raw directory")
    
    # Store results for next test
    print(f"\\n=== GITHUB_INFO_JSON ===")
    github_info = {{
        "analysis": analysis,
        "raw_contents": raw_contents,
        "raw_path": raw_path
    }}
    print(json.dumps(github_info))
    print(f"=== END_GITHUB_INFO_JSON ===")
    
except Exception as e:
    print(f"❌ GitHub access failed: {{e}}")
    import traceback
    traceback.print_exc()
'''
    
    stdout, stderr, returncode = run_django_command(python_code)
    
    if returncode != 0:
        print(f"❌ Command failed with return code {returncode}")
        print(f"stderr: {stderr}")
        return None
    
    print(stdout)
    
    # Extract GitHub info from output
    github_info = None
    lines = stdout.split('\n')
    capture_json = False
    json_lines = []
    
    for line in lines:
        if "=== GITHUB_INFO_JSON ===" in line:
            capture_json = True
            continue
        elif "=== END_GITHUB_INFO_JSON ===" in line:
            capture_json = False
            if json_lines:
                try:
                    github_info = json.loads('\n'.join(json_lines))
                except json.JSONDecodeError as e:
                    print(f"Failed to parse GitHub info JSON: {e}")
            break
        elif capture_json:
            json_lines.append(line)
    
    return github_info

def test_manual_sync(fabric_info, github_info):
    """Test 3: Test manual sync trigger and examine sync workflow execution"""
    print("\n" + "=" * 80)
    print("TEST 3: MANUAL SYNC TRIGGER")
    print("=" * 80)
    
    if not fabric_info or not github_info:
        print("❌ Cannot test manual sync: Missing fabric or GitHub data")
        return None
    
    python_code = f'''
from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService

# Get the fabric
fabric = HedgehogFabric.objects.get(id={fabric_info["id"]})
onboarding_service = GitOpsOnboardingService(fabric)

print("Testing fabric sync methods...")
if hasattr(fabric, 'trigger_gitops_sync'):
    print("✅ Fabric has trigger_gitops_sync method")
    try:
        result = fabric.trigger_gitops_sync()
        print(f"✅ Fabric sync result: {{result}}")
    except Exception as e:
        print(f"❌ Fabric sync failed: {{e}}")
else:
    print("❌ No trigger_gitops_sync method found on fabric")

print("\\nTesting GitOps onboarding service sync...")
try:
    # Test validation-only sync first
    print("Running validation-only sync...")
    validation_result = onboarding_service.sync_github_repository(validate_only=True)
    print(f"✅ Validation result:")
    print(json.dumps(validation_result, indent=2))
    
    # Test actual sync execution
    print("\\nRunning actual sync execution...")
    github_result = onboarding_service.sync_github_repository(validate_only=False)
    print(f"✅ GitHub sync result:")
    print(json.dumps(github_result, indent=2))
    
    if github_result.get('success'):
        print(f"✅ Sync successful!")
        print(f"Files processed: {{github_result.get('files_processed', 0)}}")
        operations = github_result.get('github_operations', [])
        if operations:
            print("GitHub operations performed:")
            for op in operations:
                print(f"  - {{op}}")
        else:
            print("❌ No GitHub operations performed")
    else:
        print(f"❌ Sync failed: {{github_result.get('error', 'Unknown error')}}")
    
    # Store sync result
    print(f"\\n=== SYNC_RESULT_JSON ===")
    print(json.dumps(github_result))
    print(f"=== END_SYNC_RESULT_JSON ===")
    
except Exception as e:
    print(f"❌ Onboarding service sync failed: {{e}}")
    import traceback
    traceback.print_exc()
'''
    
    stdout, stderr, returncode = run_django_command(python_code)
    
    if returncode != 0:
        print(f"❌ Command failed with return code {returncode}")
        print(f"stderr: {stderr}")
        return None
    
    print(stdout)
    
    # Extract sync result from output
    sync_result = None
    lines = stdout.split('\n')
    capture_json = False
    json_lines = []
    
    for line in lines:
        if "=== SYNC_RESULT_JSON ===" in line:
            capture_json = True
            continue
        elif "=== END_SYNC_RESULT_JSON ===" in line:
            capture_json = False
            if json_lines:
                try:
                    sync_result = json.loads('\n'.join(json_lines))
                except json.JSONDecodeError as e:
                    print(f"Failed to parse sync result JSON: {e}")
            break
        elif capture_json:
            json_lines.append(line)
    
    return sync_result

def test_file_processing_workflow(fabric_info, github_info):
    """Test 4: Verify files in raw directory and check why they aren't being processed"""
    print("\n" + "=" * 80)
    print("TEST 4: FILE PROCESSING WORKFLOW ANALYSIS")
    print("=" * 80)
    
    if not fabric_info or not github_info:
        print("❌ Cannot test file processing: Missing fabric or GitHub data")
        return None
    
    raw_contents = github_info.get('raw_contents', [])
    
    python_code = f'''
from netbox_hedgehog.models import HedgehogFabric
from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
import inspect

# Get the fabric
fabric = HedgehogFabric.objects.get(id={fabric_info["id"]})
onboarding_service = GitOpsOnboardingService(fabric)
github_client = onboarding_service._get_github_client(fabric.git_repository)

raw_contents = {json.dumps(raw_contents)}
print(f"Analyzing file processing workflow for {{len(raw_contents)}} files in raw directory...")

if not raw_contents:
    print("❌ No files found in raw directory to process")
else:
    # Test each step of the file processing workflow
    print("\\nTesting file processing steps:")
    
    # Step 1: File discovery
    print("1. File discovery...")
    discovered_files = []
    for file_info in raw_contents:
        if file_info.get('type') == 'file':
            discovered_files.append(file_info['name'])
    print(f"✅ Discovered {{len(discovered_files)}} files: {{discovered_files}}")
    
    # Step 2: File content retrieval (test first 3 files)
    print("2. File content retrieval...")
    file_contents = {{}}
    
    for filename in discovered_files[:3]:  # Test first 3 files to avoid rate limits
        try:
            file_path = f"{{fabric.gitops_directory}}/raw/{{filename}}"
            content = github_client.get_file_content(file_path)
            file_contents[filename] = len(content)  # Store length instead of content
            print(f"✅ Retrieved content for {{filename}} ({{len(content)}} bytes)")
        except Exception as e:
            print(f"❌ Failed to retrieve {{filename}}: {{e}}")
    
    # Step 3: Analyze sync implementation
    print("3. Analyzing sync implementation...")
    sync_method = getattr(onboarding_service, 'sync_github_repository', None)
    if sync_method:
        print("✅ Found sync_github_repository method")
        try:
            source_lines = inspect.getsourcelines(sync_method)
            print(f"Method has {{len(source_lines[0])}} lines of code")
            
            # Look for file processing logic in the source
            source_code = ''.join(source_lines[0])
            if 'raw' in source_code.lower():
                print("✅ Found 'raw' references in sync method")
            else:
                print("❌ No 'raw' references found in sync method")
                
            if 'process' in source_code.lower():
                print("✅ Found 'process' references in sync method")
            else:
                print("❌ No 'process' references found in sync method")
                
        except Exception as e:
            print(f"❌ Could not inspect sync method: {{e}}")
    else:
        print("❌ No sync_github_repository method found")

    # Step 4: Check for specific file processing methods
    print("4. Checking for file processing methods...")
    if hasattr(onboarding_service, 'process_raw_files'):
        print("✅ Found process_raw_files method")
    else:
        print("❌ No process_raw_files method found")
    
    if hasattr(onboarding_service, '_process_files_in_directory'):
        print("✅ Found _process_files_in_directory method")
    else:
        print("❌ No _process_files_in_directory method found")

# Store file processing data
print(f"\\n=== FILE_PROCESSING_JSON ===")
file_data = {{
    "discovered_files": discovered_files if 'discovered_files' in locals() else [],
    "file_contents_count": len(file_contents) if 'file_contents' in locals() else 0
}}
print(json.dumps(file_data))
print(f"=== END_FILE_PROCESSING_JSON ===")
'''
    
    stdout, stderr, returncode = run_django_command(python_code)
    
    if returncode != 0:
        print(f"❌ Command failed with return code {returncode}")
        print(f"stderr: {stderr}")
        return None
    
    print(stdout)
    
    # Extract file processing data
    file_data = None
    lines = stdout.split('\n')
    capture_json = False
    json_lines = []
    
    for line in lines:
        if "=== FILE_PROCESSING_JSON ===" in line:
            capture_json = True
            continue
        elif "=== END_FILE_PROCESSING_JSON ===" in line:
            capture_json = False
            if json_lines:
                try:
                    file_data = json.loads('\n'.join(json_lines))
                except json.JSONDecodeError as e:
                    print(f"Failed to parse file processing JSON: {e}")
            break
        elif capture_json:
            json_lines.append(line)
    
    return file_data

def diagnose_root_cause(fabric_info, github_info, sync_result, file_data):
    """Test 5: Identify the root cause preventing file processing and provide solution"""
    print("\n" + "=" * 80)
    print("TEST 5: ROOT CAUSE DIAGNOSIS")
    print("=" * 80)
    
    print("Analyzing all test results to identify root cause...")
    
    issues_found = []
    recommendations = []
    
    # Check fabric configuration
    if not fabric_info:
        issues_found.append("No fabric found for gitops-test-1 repository")
        recommendations.append("Create or configure fabric for the repository")
    elif fabric_info.get("gitops_directory") != "gitops/hedgehog/fabric-1":
        issues_found.append(f"GitOps directory mismatch: {fabric_info.get('gitops_directory')} != gitops/hedgehog/fabric-1")
        recommendations.append("Update fabric gitops_directory to 'gitops/hedgehog/fabric-1'")
    
    # Check GitHub access
    if not github_info:
        issues_found.append("Cannot access GitHub repository")
        recommendations.append("Check GitHub authentication and repository access")
    elif not github_info.get('raw_contents'):
        issues_found.append("No files found in GitHub raw directory")
        recommendations.append("Verify files exist in GitHub at gitops/hedgehog/fabric-1/raw/")
    else:
        raw_file_count = len(github_info.get('raw_contents', []))
        print(f"✅ Found {raw_file_count} files in GitHub raw directory")
    
    # Check sync execution
    if sync_result:
        if not sync_result.get('success'):
            issues_found.append(f"Sync execution failed: {sync_result.get('error')}")
            recommendations.append("Debug sync execution failure")
        elif sync_result.get('files_processed', 0) == 0:
            issues_found.append("Sync completed but no files were processed")
            recommendations.append("Investigate why files in raw directory are not being detected/processed")
        else:
            print(f"✅ Sync processed {sync_result.get('files_processed', 0)} files")
    else:
        issues_found.append("Sync execution could not be tested")
        recommendations.append("Ensure sync methods are available and working")
    
    # Check file processing
    if file_data:
        discovered_count = len(file_data.get('discovered_files', []))
        if discovered_count > 0:
            print(f"✅ File processing discovered {discovered_count} files")
        else:
            issues_found.append("File processing could not discover files")
            recommendations.append("Check file discovery logic in sync process")
    
    # Output diagnosis
    print(f"\n🔍 DIAGNOSIS COMPLETE")
    print(f"Issues found: {len(issues_found)}")
    print(f"Recommendations: {len(recommendations)}")
    
    if issues_found:
        print("\n❌ ISSUES IDENTIFIED:")
        for i, issue in enumerate(issues_found, 1):
            print(f"  {i}. {issue}")
    
    if recommendations:
        print("\n💡 RECOMMENDATIONS:")
        for i, rec in enumerate(recommendations, 1):
            print(f"  {i}. {rec}")
    
    if not issues_found:
        print("\n✅ No obvious issues found. Files should be processing correctly.")
        print("The problem may be in the timing, permissions, or specific processing logic.")
    
    return {
        'issues': issues_found,
        'recommendations': recommendations
    }

def main():
    """Run all tests in sequence"""
    print("CRITICAL MISSION: Test actual FGD synchronization")
    print("Repository: https://github.com/afewell-hh/gitops-test-1.git")
    print("FGD Path: gitops/hedgehog/fabric-1")
    print("Issue: Files in raw directory are not being processed")
    
    # Test 1: Fabric Configuration
    fabric_info = test_fabric_configuration()
    
    # Test 2: GitHub Access
    github_info = test_github_access(fabric_info)
    
    # Test 3: Manual Sync
    sync_result = test_manual_sync(fabric_info, github_info)
    
    # Test 4: File Processing
    file_data = test_file_processing_workflow(fabric_info, github_info)
    
    # Test 5: Root Cause Diagnosis
    diagnosis = diagnose_root_cause(fabric_info, github_info, sync_result, file_data)
    
    print("\n" + "=" * 80)
    print("MISSION COMPLETE")
    print("=" * 80)
    
    return {
        'fabric_info': fabric_info,
        'github_info': github_info,
        'sync_result': sync_result,
        'file_data': file_data,
        'diagnosis': diagnosis
    }

if __name__ == "__main__":
    try:
        result = main()
        print(f"\n✅ Test execution completed")
        
        # Save results to file
        output_file = Path(__file__).parent / "real_gitops_sync_results.json"
        with open(output_file, 'w') as f:
            json.dump(result, f, indent=2)
        print(f"Results saved to: {output_file}")
        
    except Exception as e:
        print(f"\n❌ Test execution failed: {e}")
        import traceback
        traceback.print_exc()