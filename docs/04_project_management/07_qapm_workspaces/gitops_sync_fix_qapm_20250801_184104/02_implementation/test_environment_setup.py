#!/usr/bin/env python3
"""
Test Environment Setup for GitOps Sync Fix

This script prepares a controlled test environment for validating
GitOps synchronization functionality with real GitHub repository.

Usage:
    python test_environment_setup.py --setup
    python test_environment_setup.py --validate
    python test_environment_setup.py --cleanup
"""

import os
import sys
import json
import yaml
import shutil
import tempfile
from pathlib import Path
from typing import Dict, Any, List, Optional
from datetime import datetime

# Add the Django project to Python path
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')

import django
django.setup()

from netbox_hedgehog.services.gitops_onboarding_service import GitOpsOnboardingService


class GitOpsSyncTestEnvironment:
    """Test environment for GitOps sync validation."""
    
    def __init__(self):
        self.test_workspace = Path("/tmp/gitops_sync_test")
        self.test_files = []
        self.setup_timestamp = datetime.now().isoformat()
        
    def setup_test_environment(self) -> Dict[str, Any]:
        """Setup controlled test environment with known files."""
        result = {
            'success': False,
            'timestamp': self.setup_timestamp,
            'test_workspace': str(self.test_workspace),
            'created_files': [],
            'errors': []
        }
        
        try:
            # Create test workspace
            self.test_workspace.mkdir(parents=True, exist_ok=True)
            
            # Create test YAML files for validation
            test_files = self._create_test_yaml_files()
            result['created_files'] = test_files
            
            # Create GitHub simulation directory
            github_sim = self._create_github_simulation()
            result['github_simulation'] = github_sim
            
            # Create fabric test configuration
            fabric_config = self._create_fabric_test_config()
            result['fabric_config'] = fabric_config
            
            result['success'] = True
            result['message'] = f"Test environment setup complete: {len(test_files)} files created"
            
            return result
            
        except Exception as e:
            result['errors'].append(f"Setup failed: {str(e)}")
            return result
    
    def _create_test_yaml_files(self) -> List[Dict[str, Any]]:
        """Create test YAML files with known valid and invalid content."""
        test_files = []
        
        # Valid Hedgehog Server CR
        valid_server = {
            'apiVersion': 'fabric.githedgehog.com/v1alpha2',
            'kind': 'Server',
            'metadata': {
                'name': 'test-server-01',
                'namespace': 'default'
            },
            'spec': {
                'profile': 'default'
            }
        }
        
        # Valid Hedgehog Switch CR
        valid_switch = {
            'apiVersion': 'fabric.githedgehog.com/v1alpha2',
            'kind': 'Switch',
            'metadata': {
                'name': 'test-switch-01',
                'namespace': 'default'
            },
            'spec': {
                'profile': 'default',
                'role': 'spine'
            }
        }
        
        # Invalid YAML (bad syntax)
        invalid_yaml_content = """
apiVersion: fabric.githedgehog.com/v1alpha2
kind: Server
metadata:
  name: invalid-server
  namespace: default
spec:
  profile: default
  # Missing closing bracket
  invalid: [unclosed
"""
        
        # Valid YAML but not Hedgehog CR
        non_hedgehog_cr = {
            'apiVersion': 'v1',
            'kind': 'ConfigMap',
            'metadata': {
                'name': 'test-config',
                'namespace': 'default'
            },
            'data': {
                'key': 'value'
            }
        }
        
        # Create files
        files_to_create = [
            ('valid_server.yaml', valid_server, 'valid_hedgehog_cr'),
            ('valid_switch.yaml', valid_switch, 'valid_hedgehog_cr'),
            ('invalid_syntax.yaml', invalid_yaml_content, 'invalid_yaml'),
            ('non_hedgehog.yaml', non_hedgehog_cr, 'valid_yaml_non_hedgehog')
        ]
        
        for filename, content, file_type in files_to_create:
            file_path = self.test_workspace / filename
            
            if file_type == 'invalid_yaml':
                # Write raw string for invalid YAML
                with open(file_path, 'w') as f:
                    f.write(content)
            else:
                # Write proper YAML
                with open(file_path, 'w') as f:
                    yaml.safe_dump(content, f, default_flow_style=False)
            
            test_files.append({
                'filename': filename,
                'path': str(file_path),
                'type': file_type,
                'size': file_path.stat().st_size
            })
        
        return test_files
    
    def _create_github_simulation(self) -> Dict[str, Any]:
        """Create a directory structure that simulates GitHub repository."""
        github_sim = self.test_workspace / 'github_simulation'
        github_sim.mkdir(exist_ok=True)
        
        # Create fabric directory structure
        fabric_dir = github_sim / 'gitops' / 'hedgehog' / 'test-fabric'
        fabric_dir.mkdir(parents=True, exist_ok=True)
        
        # Create raw directory with test files
        raw_dir = fabric_dir / 'raw'
        raw_dir.mkdir(exist_ok=True)
        
        # Copy test files to raw directory
        simulation_files = []
        for test_file in self.test_files:
            source = Path(test_file['path'])
            dest = raw_dir / test_file['filename']
            shutil.copy2(source, dest)
            simulation_files.append(str(dest))
        
        return {
            'github_root': str(github_sim),
            'fabric_path': str(fabric_dir),
            'raw_path': str(raw_dir),
            'files': simulation_files
        }
    
    def _create_fabric_test_config(self) -> Dict[str, Any]:
        """Create test fabric configuration."""
        config = {
            'fabric_name': 'test-fabric',
            'fabric_id': 'test-fabric-001',
            'git_repository_url': 'https://github.com/test-org/test-repo.git',
            'gitops_directory': 'gitops/hedgehog/test-fabric',
            'gitops_initialized': False,
            'test_environment': True,
            'created_at': self.setup_timestamp
        }
        
        config_path = self.test_workspace / 'fabric_config.json'
        with open(config_path, 'w') as f:
            json.dump(config, f, indent=2)
        
        return config
    
    def validate_test_environment(self) -> Dict[str, Any]:
        """Validate that test environment is properly setup."""
        validation = {
            'valid': True,
            'checks': [],
            'errors': [],
            'warnings': []
        }
        
        # Check workspace exists
        if self.test_workspace.exists():
            validation['checks'].append(f"✓ Test workspace exists: {self.test_workspace}")
        else:
            validation['valid'] = False
            validation['errors'].append(f"✗ Test workspace missing: {self.test_workspace}")
        
        # Check test files exist
        expected_files = ['valid_server.yaml', 'valid_switch.yaml', 'invalid_syntax.yaml', 'non_hedgehog.yaml']
        for filename in expected_files:
            file_path = self.test_workspace / filename
            if file_path.exists():
                validation['checks'].append(f"✓ Test file exists: {filename}")
            else:
                validation['valid'] = False
                validation['errors'].append(f"✗ Test file missing: {filename}")
        
        # Check GitHub simulation
        github_sim = self.test_workspace / 'github_simulation'
        if github_sim.exists():
            validation['checks'].append("✓ GitHub simulation directory exists")
        else:
            validation['valid'] = False
            validation['errors'].append("✗ GitHub simulation directory missing")
        
        return validation
    
    def cleanup_test_environment(self) -> Dict[str, Any]:
        """Clean up test environment."""
        cleanup_result = {
            'success': False,
            'removed_files': [],
            'errors': []
        }
        
        try:
            if self.test_workspace.exists():
                # List files before removal
                for item in self.test_workspace.rglob('*'):
                    if item.is_file():
                        cleanup_result['removed_files'].append(str(item))
                
                # Remove entire workspace
                shutil.rmtree(self.test_workspace)
                
                cleanup_result['success'] = True
                cleanup_result['message'] = f"Removed {len(cleanup_result['removed_files'])} files"
            else:
                cleanup_result['success'] = True
                cleanup_result['message'] = "Test workspace already clean"
            
            return cleanup_result
            
        except Exception as e:
            cleanup_result['errors'].append(f"Cleanup failed: {str(e)}")
            return cleanup_result


def main():
    """Main function for command-line usage."""
    import argparse
    
    parser = argparse.ArgumentParser(description='GitOps Sync Test Environment Setup')
    parser.add_argument('action', choices=['setup', 'validate', 'cleanup'],
                       help='Action to perform')
    parser.add_argument('--verbose', '-v', action='store_true',
                       help='Verbose output')
    
    args = parser.parse_args()
    
    env = GitOpsSyncTestEnvironment()
    
    if args.action == 'setup':
        result = env.setup_test_environment()
        print(f"Setup {'successful' if result['success'] else 'failed'}")
        if args.verbose:
            print(json.dumps(result, indent=2))
        
    elif args.action == 'validate':
        result = env.validate_test_environment()
        print(f"Environment {'valid' if result['valid'] else 'invalid'}")
        if args.verbose:
            print(json.dumps(result, indent=2))
        
    elif args.action == 'cleanup':
        result = env.cleanup_test_environment()
        print(f"Cleanup {'successful' if result['success'] else 'failed'}")
        if args.verbose:
            print(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()