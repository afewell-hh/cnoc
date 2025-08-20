#!/usr/bin/env python3
"""
Debug Fabric GitOps Paths

This script investigates why the GitOps ingestion is not working by examining:
1. How fabric path resolution works
2. Where the system is looking for files vs where they actually are
3. Whether GitHub integration is working properly
"""

import os
import sys
import tempfile
from pathlib import Path
import subprocess

# Add project root to path for imports
project_root = Path(__file__).parent
sys.path.insert(0, str(project_root))

# Import the GitOps services to understand path resolution
try:
    from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService
    from netbox_hedgehog.services.github_push_service import GitHubPushService
    services_available = True
except ImportError as e:
    print(f"⚠️ Cannot import services: {e}")
    services_available = False

def check_environment_variables():
    """Check relevant environment variables"""
    print("🔍 Environment Variables:")
    env_vars = [
        'GIT_TEST_REPOSITORY',
        'TEST_FABRIC_GITOPS_DIRECTORY', 
        'GITHUB_TOKEN',
        'NETBOX_URL',
        'NETBOX_TOKEN'
    ]
    
    for var in env_vars:
        value = os.environ.get(var, 'NOT SET')
        if 'TOKEN' in var and value != 'NOT SET':
            value = f"{value[:10]}..." # Mask tokens
        print(f"   {var}: {value}")
    print()

def check_local_directories():
    """Check what local directories exist"""
    print("📁 Local Directory Investigation:")
    
    # Check /tmp/hedgehog-repos
    tmp_path = Path("/tmp/hedgehog-repos")
    if tmp_path.exists():
        print(f"   Found: {tmp_path}")
        for item in tmp_path.rglob("*"):
            if item.is_file() and item.suffix.lower() in ['.yaml', '.yml']:
                print(f"      📄 {item}")
            elif item.is_dir():
                print(f"      📁 {item}/")
    else:
        print(f"   ❌ {tmp_path} does not exist")
    
    # Check /var/lib/hedgehog
    var_path = Path("/var/lib/hedgehog")
    if var_path.exists():
        print(f"   Found: {var_path}")
        for item in var_path.rglob("*"):
            if item.is_file() and item.suffix.lower() in ['.yaml', '.yml']:
                print(f"      📄 {item}")
            elif item.is_dir():
                print(f"      📁 {item}/")
    else:
        print(f"   ❌ {var_path} does not exist")
    print()

def test_github_clone():
    """Test cloning the actual GitHub repository"""
    print("🔄 GitHub Repository Test:")
    
    repo_url = os.environ.get('GIT_TEST_REPOSITORY', '')
    if not repo_url:
        print("   ❌ No GIT_TEST_REPOSITORY environment variable")
        return
    
    print(f"   Repository: {repo_url}")
    
    # Create temporary directory for cloning
    with tempfile.TemporaryDirectory() as temp_dir:
        clone_path = Path(temp_dir) / "test-clone"
        
        try:
            # Clone the repository
            print(f"   🔄 Cloning to {clone_path}...")
            result = subprocess.run(
                ['git', 'clone', repo_url, str(clone_path)],
                capture_output=True,
                text=True,
                timeout=30
            )
            
            if result.returncode == 0:
                print("   ✅ Clone successful")
                
                # Check for YAML files in gitops directory
                gitops_path = clone_path / "gitops" / "hedgehog" / "fabric-1"
                if gitops_path.exists():
                    print(f"   📁 Found GitOps directory: {gitops_path}")
                    
                    yaml_files = []
                    for item in gitops_path.rglob("*"):
                        if item.is_file() and item.suffix.lower() in ['.yaml', '.yml']:
                            yaml_files.append(item)
                            print(f"      📄 {item.name} ({item.stat().st_size} bytes)")
                    
                    if yaml_files:
                        print(f"   ✅ Found {len(yaml_files)} YAML files that should be ingested")
                        
                        # Show content of first file as example
                        if yaml_files:
                            try:
                                with open(yaml_files[0], 'r') as f:
                                    content = f.read()[:200]  # First 200 chars
                                    print(f"   📄 Sample content from {yaml_files[0].name}:")
                                    print(f"      {content}...")
                            except Exception as e:
                                print(f"   ⚠️ Could not read {yaml_files[0].name}: {e}")
                    else:
                        print("   ❌ No YAML files found in GitOps directory")
                else:
                    print(f"   ❌ GitOps directory not found: {gitops_path}")
            else:
                print(f"   ❌ Clone failed: {result.stderr}")
                
        except subprocess.TimeoutExpired:
            print("   ❌ Clone timeout (30s)")
        except Exception as e:
            print(f"   ❌ Clone error: {e}")
    print()

def test_path_resolution():
    """Test how the GitOps services resolve paths"""
    print("🔍 Path Resolution Test:")
    
    if not services_available:
        print("   ❌ Services not available for testing")
        return
    
    # Create a mock fabric object
    class MockFabric:
        def __init__(self):
            self.name = "test-fabric"
            self.git_repository_url = os.environ.get('GIT_TEST_REPOSITORY', '')
            self.git_path = "gitops/hedgehog/fabric-1"
    
    mock_fabric = MockFabric()
    
    try:
        # Test GitOpsOnboardingService path resolution
        service = GitOpsOnboardingService(mock_fabric)
        base_path = service._get_base_directory_path()
        print(f"   GitOpsOnboardingService base path: {base_path}")
        
        # Test if path exists
        if base_path.exists():
            print(f"   ✅ Base path exists")
            # Look for YAML files
            yaml_files = list(base_path.rglob("*.yaml")) + list(base_path.rglob("*.yml"))
            print(f"   📄 Found {len(yaml_files)} YAML files")
            for yaml_file in yaml_files[:5]:  # Show first 5
                print(f"      - {yaml_file}")
        else:
            print(f"   ❌ Base path does not exist")
            print(f"   🔍 Parent exists: {base_path.parent.exists()}")
            
    except Exception as e:
        print(f"   ❌ Path resolution error: {e}")
    print()

def analyze_the_problem():
    """Analyze why ingestion is not working"""
    print("🔍 Problem Analysis:")
    print("   Based on the evidence:")
    print("   1. ✅ GitHub repo contains YAML files in root of fabric-1/")
    print("   2. ✅ Directory structure exists (raw/, managed/, etc.)")
    print("   3. ❌ Files are NOT being moved from root to raw/ during init")
    print("   4. ❌ Local directories don't contain the GitHub files")
    print()
    print("   🎯 ROOT CAUSE HYPOTHESIS:")
    print("   - System creates directory structure in GitHub")
    print("   - But initialization scans LOCAL directories, not GitHub")  
    print("   - Pre-existing files are in GitHub, not local")
    print("   - Fix needs to fetch from GitHub BEFORE scanning")
    print()

def main():
    """Main debug execution"""
    print("🔍 GitOps Path Resolution Debug")
    print("=" * 50)
    
    check_environment_variables()
    check_local_directories()
    test_github_clone()
    test_path_resolution()
    analyze_the_problem()
    
    print("🎯 CONCLUSION:")
    print("   The GitOps fix requires GitHub integration to:")
    print("   1. Clone/fetch the repository during initialization")
    print("   2. Scan GitHub files, not just local directories")
    print("   3. Move files within GitHub repository structure")
    print("   4. Push changes back to GitHub")

if __name__ == '__main__':
    main()