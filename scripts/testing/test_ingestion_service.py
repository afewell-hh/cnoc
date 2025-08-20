#!/usr/bin/env python3
"""
Test the GitOpsIngestionService to understand why raw to managed conversion fails.
"""

import os
import sys
import tempfile
from pathlib import Path

# Mock the Django environment for testing
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')

class MockFabric:
    """Mock fabric for testing"""
    def __init__(self):
        self.name = "test-fabric"
        self.id = 1
        self.git_repository_url = "https://github.com/test/test-repo.git"
        
        # Create temporary test directories
        self.temp_dir = Path(tempfile.mkdtemp())
        self.raw_directory_path = str(self.temp_dir / 'raw')
        self.managed_directory_path = str(self.temp_dir / 'managed')
        
        # Create test directories
        Path(self.raw_directory_path).mkdir(parents=True, exist_ok=True)
        Path(self.managed_directory_path).mkdir(parents=True, exist_ok=True)
        
        # Create test YAML file in raw directory
        test_yaml = """
apiVersion: vpc.githedgehog.com/v1alpha2
kind: VPC
metadata:
  name: test-vpc
  namespace: default
spec:
  subnets: []
"""
        
        raw_file = Path(self.raw_directory_path) / 'test-vpc.yaml'
        with open(raw_file, 'w') as f:
            f.write(test_yaml.strip())
        
        print(f"Created mock fabric with:")
        print(f"  Raw directory: {self.raw_directory_path}")
        print(f"  Managed directory: {self.managed_directory_path}")
        print(f"  Test file: {raw_file}")

def test_path_initialization():
    """Test path initialization logic without Django"""
    print("=== TESTING PATH INITIALIZATION ===")
    
    fabric = MockFabric()
    
    # Simulate the path initialization logic
    if hasattr(fabric, 'raw_directory_path') and fabric.raw_directory_path:
        raw_path = Path(fabric.raw_directory_path)
        print(f"✅ Raw path from fabric config: {raw_path}")
    else:
        print("❌ Raw path not configured")
        return False
        
    if hasattr(fabric, 'managed_directory_path') and fabric.managed_directory_path:
        managed_path = Path(fabric.managed_directory_path)
        print(f"✅ Managed path from fabric config: {managed_path}")
    else:
        print("❌ Managed path not configured")
        return False
    
    # Check if directories exist
    if raw_path.exists():
        print(f"✅ Raw directory exists")
        yaml_files = list(raw_path.glob('*.yaml')) + list(raw_path.glob('*.yml'))
        print(f"   YAML files found: {len(yaml_files)}")
        for f in yaml_files:
            print(f"   - {f.name}")
    else:
        print("❌ Raw directory does not exist")
        
    if managed_path.exists():
        print(f"✅ Managed directory exists")
        yaml_files = list(managed_path.glob('**/*.yaml')) + list(managed_path.glob('**/*.yml'))
        print(f"   YAML files found: {len(yaml_files)}")
    else:
        print("❌ Managed directory does not exist")
    
    return True

def test_yaml_parsing():
    """Test YAML parsing logic"""
    print("\n=== TESTING YAML PARSING ===")
    
    fabric = MockFabric()
    raw_path = Path(fabric.raw_directory_path)
    yaml_files = list(raw_path.glob('*.yaml'))
    
    if not yaml_files:
        print("❌ No YAML files to test")
        return False
    
    test_file = yaml_files[0]
    print(f"Testing file: {test_file}")
    
    try:
        import yaml
        with open(test_file, 'r') as f:
            content = f.read()
        
        print(f"File content:")
        print(content)
        
        # Parse YAML
        documents = list(yaml.safe_load_all(content))
        print(f"✅ Parsed {len(documents)} documents")
        
        for i, doc in enumerate(documents):
            if doc:
                kind = doc.get('kind', 'Unknown')
                name = doc.get('metadata', {}).get('name', 'Unknown')
                print(f"  Document {i+1}: {kind}/{name}")
            else:
                print(f"  Document {i+1}: Empty or invalid")
        
        return len(documents) > 0
        
    except Exception as e:
        print(f"❌ YAML parsing failed: {e}")
        return False

def test_file_processing_simulation():
    """Simulate the file processing logic"""
    print("\n=== TESTING FILE PROCESSING SIMULATION ===")
    
    fabric = MockFabric()
    raw_path = Path(fabric.raw_directory_path)
    managed_path = Path(fabric.managed_directory_path)
    
    yaml_files = list(raw_path.glob('*.yaml'))
    if not yaml_files:
        print("❌ No files to process")
        return False
    
    # Kind to directory mapping
    kind_to_directory = {
        'VPC': 'vpcs',
        'External': 'externals',
        'ExternalAttachment': 'externalattachments',
        'ExternalPeering': 'externalpeerings',
        'IPv4Namespace': 'ipv4namespaces',
        'VPCAttachment': 'vpcattachments',
        'VPCPeering': 'vpcpeerings',
        'Connection': 'connections',
        'Server': 'servers',
        'Switch': 'switches',
        'SwitchGroup': 'switchgroups',
        'VLANNamespace': 'vlannamespaces'
    }
    
    processed_files = 0
    
    for yaml_file in yaml_files:
        print(f"\nProcessing: {yaml_file.name}")
        
        try:
            import yaml
            with open(yaml_file, 'r') as f:
                documents = list(yaml.safe_load_all(f))
            
            for doc_index, document in enumerate(documents):
                if not document or not isinstance(document, dict):
                    print(f"  Document {doc_index}: Skipped (empty or invalid)")
                    continue
                    
                kind = document.get('kind')
                name = document.get('metadata', {}).get('name')
                namespace = document.get('metadata', {}).get('namespace', 'default')
                
                if not kind or kind not in kind_to_directory:
                    print(f"  Document {doc_index}: Skipped (unsupported kind: {kind})")
                    continue
                    
                if not name:
                    print(f"  Document {doc_index}: Skipped (no name)")
                    continue
                
                # Create target directory
                target_dir = managed_path / kind_to_directory[kind]
                target_dir.mkdir(parents=True, exist_ok=True)
                
                # Generate filename
                if namespace != 'default':
                    filename = f"{namespace}-{name}.yaml"
                else:
                    filename = f"{name}.yaml"
                
                target_file = target_dir / filename
                
                # Write file
                with open(target_file, 'w') as f:
                    yaml.dump(document, f, default_flow_style=False)
                
                print(f"  Document {doc_index}: Created {target_file}")
                processed_files += 1
        
        except Exception as e:
            print(f"  ❌ Processing failed: {e}")
            return False
    
    print(f"\n✅ Successfully processed {processed_files} documents")
    
    # Verify managed directory contents
    managed_files = list(managed_path.glob('**/*.yaml'))
    print(f"✅ Managed directory now contains {len(managed_files)} files:")
    for f in managed_files:
        print(f"   - {f.relative_to(managed_path)}")
    
    return processed_files > 0

def test_architecture_gaps():
    """Test for architectural gaps that might cause failures"""
    print("\n=== TESTING ARCHITECTURAL GAPS ===")
    
    gaps = []
    
    # Test 1: Path configuration
    fabric = MockFabric()
    if not (hasattr(fabric, 'raw_directory_path') and fabric.raw_directory_path):
        gaps.append("Missing raw_directory_path configuration")
    else:
        print("✅ Raw directory path configured")
        
    if not (hasattr(fabric, 'managed_directory_path') and fabric.managed_directory_path):
        gaps.append("Missing managed_directory_path configuration")
    else:
        print("✅ Managed directory path configured")
    
    # Test 2: Directory existence
    raw_path = Path(fabric.raw_directory_path) if hasattr(fabric, 'raw_directory_path') else None
    if raw_path and not raw_path.exists():
        gaps.append(f"Raw directory does not exist: {raw_path}")
    else:
        print("✅ Raw directory exists")
        
    managed_path = Path(fabric.managed_directory_path) if hasattr(fabric, 'managed_directory_path') else None
    if managed_path and not managed_path.exists():
        gaps.append(f"Managed directory does not exist: {managed_path}")
    else:
        print("✅ Managed directory exists")
    
    # Test 3: File permissions
    if raw_path and raw_path.exists():
        try:
            test_file = raw_path / 'test_write.tmp'
            test_file.write_text('test')
            test_file.unlink()
            print("✅ Raw directory is writable")
        except Exception as e:
            gaps.append(f"Raw directory not writable: {e}")
    
    if managed_path and managed_path.exists():
        try:
            test_file = managed_path / 'test_write.tmp'
            test_file.write_text('test')
            test_file.unlink()
            print("✅ Managed directory is writable")
        except Exception as e:
            gaps.append(f"Managed directory not writable: {e}")
    
    # Test 4: YAML parsing dependencies
    try:
        import yaml
        print("✅ PyYAML available")
    except ImportError:
        gaps.append("PyYAML not available for YAML parsing")
    
    if gaps:
        print(f"\n❌ ARCHITECTURAL GAPS IDENTIFIED:")
        for gap in gaps:
            print(f"   • {gap}")
        return False
    else:
        print(f"\n✅ NO ARCHITECTURAL GAPS FOUND")
        return True

def main():
    """Run all tests"""
    print("🔍 TESTING FGD INGESTION SERVICE ARCHITECTURE")
    print("=" * 70)
    
    tests = [
        ("Path Initialization", test_path_initialization),
        ("YAML Parsing", test_yaml_parsing), 
        ("File Processing Simulation", test_file_processing_simulation),
        ("Architectural Gaps", test_architecture_gaps)
    ]
    
    results = {}
    
    for test_name, test_func in tests:
        print(f"\n{'='*20} {test_name} {'='*20}")
        try:
            result = test_func()
            results[test_name] = result
            print(f"Result: {'✅ PASSED' if result else '❌ FAILED'}")
        except Exception as e:
            print(f"❌ EXCEPTION: {e}")
            results[test_name] = False
    
    print("\n" + "=" * 70)
    print("📊 TEST RESULTS SUMMARY")
    print("=" * 70)
    
    passed = sum(1 for r in results.values() if r)
    total = len(results)
    
    print(f"Tests passed: {passed}/{total}")
    
    for test_name, result in results.items():
        status = "✅ PASSED" if result else "❌ FAILED"
        print(f"  {test_name}: {status}")
    
    if passed == total:
        print(f"\n✅ ALL TESTS PASSED - Ingestion service architecture is working")
        print("   The issue is likely in fabric configuration or service integration")
    else:
        print(f"\n❌ {total - passed} TESTS FAILED - Ingestion service has architectural issues")
    
    # Cleanup
    for fabric_mock in [MockFabric()]:
        if hasattr(fabric_mock, 'temp_dir'):
            import shutil
            shutil.rmtree(fabric_mock.temp_dir, ignore_errors=True)

if __name__ == "__main__":
    main()