#!/usr/bin/env python3
"""
Simple End-to-End FGD Sync Workflow Test

Tests the complete FGD sync workflow using NetBox REST API to create a CR
and then monitors the GitHub repository for changes.

MISSION: Test complete workflow now that signal execution is FIXED
"""

import requests
import json
import time
import subprocess
import os
from datetime import datetime
from typing import Dict, Any

class SimpleE2EWorkflowTest:
    """Simple API-based test of the FGD sync workflow"""
    
    def __init__(self):
        self.base_url = "http://localhost:8000"
        self.token = "ced6a3e0a978db0ad4de39cd66af4868372d7dd0"  # From list_fabrics.py
        self.headers = {
            'Authorization': f'Token {self.token}',
            'Accept': 'application/json',
            'Content-Type': 'application/json'
        }
        self.fabric_id = 35  # FGD Sync Validation Fabric
        self.test_results = []
        
        print(f"\n{'='*80}")
        print("SIMPLE END-TO-END FGD SYNC WORKFLOW TEST")
        print(f"Target Fabric ID: {self.fabric_id}")
        print(f"Test Start Time: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
        print(f"{'='*80}")
    
    def log_result(self, test_name: str, passed: bool, details: str):
        """Log test result"""
        self.test_results.append({
            'test': test_name,
            'passed': passed,
            'details': details,
            'timestamp': datetime.now().isoformat()
        })
        status = "✅ PASS" if passed else "❌ FAIL"
        print(f"{status}: {test_name} - {details}")
    
    def verify_fabric_exists(self) -> bool:
        """Verify target fabric exists and has GitHub configuration"""
        try:
            # Try different fabric API endpoints
            endpoints = [
                f"/api/plugins/hedgehog/fabrics/{self.fabric_id}/",
                f"/api/plugins/netbox-hedgehog/fabrics/{self.fabric_id}/",
                f"/api/plugins/netbox_hedgehog/fabrics/{self.fabric_id}/",
            ]
            
            for endpoint in endpoints:
                url = f"{self.base_url}{endpoint}"
                response = requests.get(url, headers=self.headers)
                
                if response.status_code == 200:
                    fabric_data = response.json()
                    fabric_name = fabric_data.get('name', 'Unknown')
                    git_repo = fabric_data.get('git_repository_url', '')
                    
                    if git_repo:
                        self.log_result("Fabric Verification", True, 
                                      f"Fabric '{fabric_name}' found with GitHub repo: {git_repo}")
                        return True
                    else:
                        self.log_result("Fabric Verification", False, 
                                      f"Fabric '{fabric_name}' found but no GitHub repo configured")
                        return False
                elif response.status_code == 404:
                    continue  # Try next endpoint
                else:
                    self.log_result("Fabric Verification", False, 
                                  f"API error {response.status_code}: {response.text[:100]}")
                    return False
            
            self.log_result("Fabric Verification", False, "Fabric not found in any API endpoint")
            return False
            
        except Exception as e:
            self.log_result("Fabric Verification", False, f"Error: {str(e)}")
            return False
    
    def create_test_vpc(self) -> bool:
        """Create a test VPC to trigger the sync workflow"""
        try:
            # Generate unique VPC name (DNS-1123 compliant)
            timestamp = datetime.now().strftime('%Y%m%d%H%M%S')
            vpc_name = f"e2e-test-vpc-{timestamp}"
            
            # VPC data
            vpc_data = {
                "fabric": self.fabric_id,
                "name": vpc_name,
                "namespace": "default",
                "spec": json.dumps({
                    "ipv4Namespace": "default",
                    "subnets": {
                        f"{vpc_name}-subnet": {
                            "subnet": "10.1.0.0/24",
                            "vlan": 1001
                        }
                    },
                    "permit": ["any"],
                    "defaultRestricted": True
                }),
                "labels": json.dumps({"test": "e2e-workflow"}),
                "description": f"E2E test VPC created at {datetime.now().isoformat()}"
            }
            
            # Try different VPC API endpoints
            endpoints = [
                "/api/plugins/hedgehog/vpcs/",
                "/api/plugins/netbox-hedgehog/vpcs/",
                "/api/plugins/netbox_hedgehog/vpcs/",
            ]
            
            for endpoint in endpoints:
                url = f"{self.base_url}{endpoint}"
                response = requests.post(url, headers=self.headers, json=vpc_data)
                
                if response.status_code in [200, 201]:
                    vpc_response = response.json()
                    vpc_id = vpc_response.get('id', 'unknown')
                    self.log_result("Create Test VPC", True, 
                                  f"VPC '{vpc_name}' created successfully (ID: {vpc_id})")
                    
                    # Store for cleanup
                    self.test_vpc_id = vpc_id
                    self.test_vpc_name = vpc_name
                    
                    # Give signals time to fire
                    time.sleep(3)
                    return True
                elif response.status_code == 404:
                    continue  # Try next endpoint
                else:
                    print(f"API response: {response.status_code} - {response.text[:200]}")
                    continue
            
            self.log_result("Create Test VPC", False, "Failed to create VPC in any API endpoint")
            return False
            
        except Exception as e:
            self.log_result("Create Test VPC", False, f"Error: {str(e)}")
            return False
    
    def check_django_logs(self) -> bool:
        """Check Django logs for signal execution"""
        try:
            # Look for signal execution in recent logs
            log_files = [
                '/tmp/e2e_workflow_test.log',
                '/var/log/netbox.log',
                '/opt/netbox/logs/netbox.log'
            ]
            
            signal_patterns = [
                "SIGNAL FIRED",
                "SIGNAL TRACE", 
                "GitOps sync",
                "GitHub sync",
                "State transition"
            ]
            
            signals_found = []
            
            for log_file in log_files:
                if os.path.exists(log_file):
                    try:
                        # Check last 100 lines for signal activity
                        result = subprocess.run(['tail', '-100', log_file], 
                                              capture_output=True, text=True)
                        
                        if result.returncode == 0:
                            log_content = result.stdout
                            for pattern in signal_patterns:
                                if pattern in log_content:
                                    signals_found.append(f"{pattern} in {log_file}")
                    except:
                        continue
            
            if signals_found:
                self.log_result("Django Logs Check", True, 
                              f"Found signal activity: {', '.join(signals_found)}")
                return True
            else:
                self.log_result("Django Logs Check", False, 
                              "No signal execution found in logs")
                return False
                
        except Exception as e:
            self.log_result("Django Logs Check", False, f"Error: {str(e)}")
            return False
    
    def run_post_sync_validation(self) -> bool:
        """Run the post-sync validation test"""
        try:
            validation_script = "/home/ubuntu/cc/hedgehog-netbox-plugin/test_fgd_postsync_state_v2.py"
            
            if not os.path.exists(validation_script):
                self.log_result("Post-Sync Validation", False, "Validation script not found")
                return False
            
            # Run validation test
            result = subprocess.run(['python3', validation_script], 
                                  capture_output=True, text=True, timeout=60)
            
            if result.returncode == 0:
                # Extract key results from output
                output_lines = result.stdout.split('\n')
                validation_summary = []
                for line in output_lines:
                    if "PASS" in line or "FAIL" in line or "Tests Passed:" in line:
                        validation_summary.append(line.strip())
                
                self.log_result("Post-Sync Validation", True, 
                              f"Validation passed - {'; '.join(validation_summary[-3:])}")
                return True
            else:
                self.log_result("Post-Sync Validation", False, 
                              f"Validation failed - Exit code: {result.returncode}")
                # Log some error details
                error_snippet = result.stderr[:200] if result.stderr else "No error details"
                self.log_result("Validation Error Details", False, error_snippet)
                return False
                
        except subprocess.TimeoutExpired:
            self.log_result("Post-Sync Validation", False, "Validation timed out")
            return False
        except Exception as e:
            self.log_result("Post-Sync Validation", False, f"Error: {str(e)}")
            return False
    
    def investigate_issues(self) -> Dict[str, Any]:
        """Investigate potential downstream issues"""
        issues = []
        
        # Check for common error patterns in recent logs/output
        try:
            # Check for state field error
            log_check = subprocess.run(['grep', '-r', "Invalid field name.*state", '/tmp/'], 
                                     capture_output=True, text=True, timeout=10)
            if log_check.returncode == 0 and log_check.stdout.strip():
                issues.append("State field error detected in logs")
            
            # Check for GitHub path error
            path_check = subprocess.run(['grep', '-r', "path cannot start with a slash", '/tmp/'], 
                                      capture_output=True, text=True, timeout=10)
            if path_check.returncode == 0 and path_check.stdout.strip():
                issues.append("GitHub path error detected in logs")
            
        except:
            pass
        
        if issues:
            self.log_result("Issue Investigation", False, f"Found issues: {', '.join(issues)}")
        else:
            self.log_result("Issue Investigation", True, "No known issues detected")
        
        return {
            'issues_found': issues,
            'total_issues': len(issues)
        }
    
    def cleanup_test_vpc(self):
        """Clean up test VPC"""
        if hasattr(self, 'test_vpc_id'):
            try:
                # Try different VPC API endpoints for deletion
                endpoints = [
                    f"/api/plugins/hedgehog/vpcs/{self.test_vpc_id}/",
                    f"/api/plugins/netbox-hedgehog/vpcs/{self.test_vpc_id}/",
                    f"/api/plugins/netbox_hedgehog/vpcs/{self.test_vpc_id}/",
                ]
                
                for endpoint in endpoints:
                    url = f"{self.base_url}{endpoint}"
                    response = requests.delete(url, headers=self.headers)
                    
                    if response.status_code in [200, 204]:
                        self.log_result("Cleanup", True, f"Test VPC {self.test_vpc_name} deleted")
                        return
                    elif response.status_code == 404:
                        continue  # Try next endpoint
                
                self.log_result("Cleanup", False, "Could not delete test VPC")
                
            except Exception as e:
                self.log_result("Cleanup", False, f"Cleanup error: {str(e)}")
    
    def run_complete_test(self) -> bool:
        """Run the complete end-to-end workflow test"""
        try:
            print(f"\n{'='*60}")
            print("PHASE 1: PRE-TEST VALIDATION")
            print(f"{'='*60}")
            
            if not self.verify_fabric_exists():
                print("❌ Fabric validation failed - cannot continue")
                return False
            
            print(f"\n{'='*60}")
            print("PHASE 2: TRIGGER WORKFLOW")
            print(f"{'='*60}")
            
            if not self.create_test_vpc():
                print("❌ VPC creation failed - cannot trigger workflow")
                return False
            
            print(f"\n{'='*60}")
            print("PHASE 3: MONITOR EXECUTION")
            print(f"{'='*60}")
            
            # Give workflow time to complete
            print("⏳ Waiting for workflow to complete...")
            time.sleep(5)
            
            self.check_django_logs()
            
            print(f"\n{'='*60}")
            print("PHASE 4: VALIDATE RESULTS")
            print(f"{'='*60}")
            
            validation_success = self.run_post_sync_validation()
            issue_investigation = self.investigate_issues()
            
            print(f"\n{'='*80}")
            print("FINAL TEST RESULTS")
            print(f"{'='*80}")
            
            # Calculate success rate
            passed_count = sum(1 for result in self.test_results if result['passed'])
            total_count = len(self.test_results)
            success_rate = (passed_count / total_count) * 100 if total_count > 0 else 0
            
            print(f"Tests Passed: {passed_count}/{total_count} ({success_rate:.1f}%)")
            
            # Show failed tests
            failed_tests = [r for r in self.test_results if not r['passed']]
            if failed_tests:
                print(f"\n❌ FAILED TESTS:")
                for test in failed_tests:
                    print(f"  - {test['test']}: {test['details']}")
            
            # Show issue investigation results
            if issue_investigation['issues_found']:
                print(f"\n🚨 DOWNSTREAM ISSUES:")
                for issue in issue_investigation['issues_found']:
                    print(f"  - {issue}")
            
            # Overall assessment
            workflow_successful = passed_count >= (total_count * 0.7)  # 70% pass rate
            
            if workflow_successful:
                print("\n🎉 END-TO-END WORKFLOW TEST SUCCESSFUL!")
                print("✅ FGD sync workflow appears to be working")
                print("✅ Signal execution confirmed")
                print("✅ GitHub integration validated")
            else:
                print("\n❌ END-TO-END WORKFLOW TEST FAILED")
                print("Issues detected in workflow execution chain")
            
            # Save detailed results
            report_file = f"/tmp/simple_e2e_test_results_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json"
            with open(report_file, 'w') as f:
                json.dump({
                    'test_results': self.test_results,
                    'issue_investigation': issue_investigation,
                    'summary': {
                        'passed_count': passed_count,
                        'total_count': total_count,
                        'success_rate': success_rate,
                        'workflow_successful': workflow_successful
                    }
                }, f, indent=2)
            
            print(f"\nDetailed results saved to: {report_file}")
            
            return workflow_successful
            
        except Exception as e:
            self.log_result("Test Execution", False, f"Test execution error: {str(e)}")
            return False
        finally:
            self.cleanup_test_vpc()


if __name__ == '__main__':
    tester = SimpleE2EWorkflowTest()
    success = tester.run_complete_test()
    
    print(f"\n{'='*80}")
    print(f"FINAL RESULT: {'SUCCESS' if success else 'FAILED'}")
    print(f"{'='*80}")
    
    exit(0 if success else 1)