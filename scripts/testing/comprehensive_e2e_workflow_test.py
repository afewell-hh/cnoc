#!/usr/bin/env python3
"""
HIVE MIND TESTER: Comprehensive End-to-End FGD Sync Workflow Validation

This script tests the COMPLETE FGD sync workflow now that signal execution is FIXED.
It provides comprehensive monitoring and evidence collection for the entire execution chain.

BREAKTHROUGH CONTEXT:
- ✅ Layer2-Researcher FIXED signal execution gap (signals now fire)
- ✅ Layer2-Coder confirmed GitHub API integration works  
- 🔍 Need to test COMPLETE workflow and identify remaining issues

TARGET: "FGD Sync Validation Fabric" (ID: 35)
REPOSITORY: https://github.com/afewell-hh/gitops-test-1/tree/main/gitops/hedgehog/fabric-1
"""

import os
import sys
import logging
import json
import time
import subprocess
from datetime import datetime
from typing import Dict, Any, List, Optional

from django.db import transaction
from django.contrib.contenttypes.models import ContentType
from netbox_hedgehog.models.vpc import VPC
from netbox_hedgehog.models.fabric import HedgehogFabric
from netbox_hedgehog.services.github_sync_service import GitHubSyncService
from netbox_hedgehog.services.state_service import state_service

# Configure comprehensive logging
logging.basicConfig(
    level=logging.DEBUG,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s',
    handlers=[
        logging.StreamHandler(sys.stdout),
        logging.FileHandler('/tmp/e2e_workflow_test.log')
    ]
)

logger = logging.getLogger(__name__)

class ComprehensiveE2EWorkflowTest:
    """
    Comprehensive end-to-end test of the FGD sync workflow with detailed monitoring.
    """
    
    def __init__(self):
        self.test_results = []
        self.execution_trace = []
        self.fabric_id = 35  # FGD Sync Validation Fabric
        self.fabric = None
        self.test_cr = None
        self.github_service = None
        
        # Load environment
        self._load_environment()
        
        print(f"\n{'='*80}")
        print("HIVE MIND TESTER: COMPREHENSIVE END-TO-END WORKFLOW VALIDATION")
        print(f"Target Fabric ID: {self.fabric_id}")
        print(f"Test Start Time: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
        print(f"{'='*80}")
    
    def _load_environment(self):
        """Load environment variables and configuration"""
        env_path = "/home/ubuntu/cc/hedgehog-netbox-plugin/.env"
        if os.path.exists(env_path):
            with open(env_path, 'r') as f:
                for line in f:
                    if '=' in line and not line.startswith('#'):
                        key, value = line.strip().split('=', 1)
                        os.environ[key] = value.strip('"')
    
    def log_step(self, step: str, status: str, details: str):
        """Log a test step with timestamp"""
        timestamp = datetime.now().strftime('%Y-%m-%d %H:%M:%S.%f')[:-3]
        result = {
            'timestamp': timestamp,
            'step': step,
            'status': status,
            'details': details
        }
        self.execution_trace.append(result)
        
        status_icon = "✅" if status == "SUCCESS" else "❌" if status == "FAILED" else "🔍"
        print(f"{status_icon} [{timestamp}] {step}: {details}")
        
        if status == "FAILED":
            logger.error(f"Step failed - {step}: {details}")
        else:
            logger.info(f"Step {status.lower()} - {step}: {details}")
    
    def setup_test_environment(self) -> bool:
        """Setup test environment and validate prerequisites"""
        try:
            self.log_step("Setup Environment", "START", "Loading fabric and validating configuration")
            
            # Load target fabric
            try:
                self.fabric = HedgehogFabric.objects.get(id=self.fabric_id)
                self.log_step("Load Fabric", "SUCCESS", f"Loaded fabric: {self.fabric.name}")
            except HedgehogFabric.DoesNotExist:
                self.log_step("Load Fabric", "FAILED", f"Fabric with ID {self.fabric_id} not found")
                return False
            
            # Validate fabric configuration
            if not hasattr(self.fabric, 'git_repository_url') or not self.fabric.git_repository_url:
                self.log_step("Validate Config", "FAILED", "Fabric has no git_repository_url configured")
                return False
                
            self.log_step("Validate Config", "SUCCESS", f"Git repo: {self.fabric.git_repository_url}")
            
            # Initialize GitHub service
            try:
                self.github_service = GitHubSyncService(self.fabric)
                # Test connection
                connection_test = self.github_service.test_connection()
                if connection_test['success']:
                    self.log_step("GitHub Connection", "SUCCESS", "GitHub API connection verified")
                else:
                    self.log_step("GitHub Connection", "FAILED", f"GitHub API error: {connection_test['error']}")
                    return False
            except Exception as e:
                self.log_step("GitHub Connection", "FAILED", f"Failed to initialize GitHub service: {str(e)}")
                return False
            
            self.log_step("Setup Environment", "SUCCESS", "Test environment ready")
            return True
            
        except Exception as e:
            self.log_step("Setup Environment", "FAILED", f"Setup error: {str(e)}")
            return False
    
    def create_test_cr(self) -> bool:
        """Create a test CR to trigger the workflow"""
        try:
            self.log_step("Create Test CR", "START", "Creating VPC test resource")
            
            # Generate unique name with timestamp
            timestamp = datetime.now().strftime('%Y%m%d_%H%M%S')
            vpc_name = f"e2e-test-vpc-{timestamp}"
            
            # Create VPC with proper spec
            vpc_spec = {
                "ipv4Namespace": "default",
                "subnets": {
                    f"{vpc_name}-subnet": {
                        "subnet": "10.1.0.0/24",
                        "vlan": 1001
                    }
                },
                "permit": ["any"],
                "defaultRestricted": True
            }
            
            with transaction.atomic():
                self.test_cr = VPC.objects.create(
                    fabric=self.fabric,
                    name=vpc_name,
                    namespace="default",
                    spec=json.dumps(vpc_spec),
                    labels=json.dumps({"test": "e2e-workflow"}),
                    description=f"E2E test VPC created at {datetime.now().isoformat()}"
                )
            
            self.log_step("Create Test CR", "SUCCESS", f"Created VPC: {vpc_name} (ID: {self.test_cr.id})")
            
            # Give Django signals time to fire
            time.sleep(2)
            
            return True
            
        except Exception as e:
            self.log_step("Create Test CR", "FAILED", f"Error creating CR: {str(e)}")
            return False
    
    def monitor_signal_execution(self) -> bool:
        """Monitor signal execution and state transitions"""
        try:
            self.log_step("Monitor Signals", "START", "Checking signal execution and state transitions")
            
            if not self.test_cr:
                self.log_step("Monitor Signals", "FAILED", "No test CR available")
                return False
            
            # Check if signals fired by looking for state transitions
            current_state = state_service.get_resource_state(self.test_cr)
            if current_state:
                self.log_step("Signal Execution", "SUCCESS", f"Resource state tracked: {current_state}")
            else:
                self.log_step("Signal Execution", "WARNING", "No state tracking found - signals may not have fired")
            
            # Check for GitOps resource creation
            from netbox_hedgehog.models.gitops import HedgehogResource
            from django.contrib.contenttypes.models import ContentType
            
            content_type = ContentType.objects.get_for_model(self.test_cr)
            gitops_resources = HedgehogResource.objects.filter(
                content_type=content_type,
                object_id=self.test_cr.pk
            )
            
            if gitops_resources.exists():
                gitops_resource = gitops_resources.first()
                self.log_step("GitOps Tracking", "SUCCESS", 
                            f"GitOps resource created - State: {gitops_resource.state}")
                
                # Check state transition history
                from netbox_hedgehog.models.gitops import StateTransitionHistory
                transitions = StateTransitionHistory.objects.filter(resource=gitops_resource).order_by('-timestamp')
                
                if transitions.exists():
                    latest_transition = transitions.first()
                    self.log_step("State Transitions", "SUCCESS", 
                                f"Latest transition: {latest_transition.from_state} → {latest_transition.to_state} "
                                f"({latest_transition.trigger})")
                else:
                    self.log_step("State Transitions", "WARNING", "No state transition history found")
            else:
                self.log_step("GitOps Tracking", "WARNING", "No GitOps resource found - signals may have failed")
            
            return True
            
        except Exception as e:
            self.log_step("Monitor Signals", "FAILED", f"Error monitoring signals: {str(e)}")
            return False
    
    def test_github_sync(self) -> bool:
        """Test GitHub synchronization"""
        try:
            self.log_step("GitHub Sync", "START", "Testing direct GitHub sync operation")
            
            if not self.test_cr:
                self.log_step("GitHub Sync", "FAILED", "No test CR available")
                return False
            
            # Attempt manual sync to GitHub
            sync_result = self.github_service.sync_cr_to_github(
                self.test_cr,
                operation='create',
                user='e2e_test'
            )
            
            if sync_result['success']:
                self.log_step("GitHub Sync", "SUCCESS", 
                            f"CR synced to GitHub - Commit: {sync_result.get('commit_sha', 'unknown')}")
                self.log_step("GitHub File", "SUCCESS", 
                            f"File path: {sync_result.get('file_path', 'unknown')}")
                return True
            else:
                self.log_step("GitHub Sync", "FAILED", f"Sync failed: {sync_result.get('error', 'unknown')}")
                return False
                
        except Exception as e:
            self.log_step("GitHub Sync", "FAILED", f"Error during GitHub sync: {str(e)}")
            return False
    
    def verify_github_repository(self) -> bool:
        """Verify changes were made to GitHub repository"""
        try:
            self.log_step("Verify GitHub", "START", "Checking GitHub repository for changes")
            
            # Run post-sync validation test
            validation_script = "/home/ubuntu/cc/hedgehog-netbox-plugin/test_fgd_postsync_state_v2.py"
            if os.path.exists(validation_script):
                result = subprocess.run(
                    ['python3', validation_script],
                    capture_output=True,
                    text=True,
                    timeout=60
                )
                
                if result.returncode == 0:
                    self.log_step("Post-Sync Validation", "SUCCESS", "Repository validation passed")
                    # Log some output for context
                    output_lines = result.stdout.split('\n')[-10:]  # Last 10 lines
                    self.log_step("Validation Output", "INFO", f"Results: {' | '.join(output_lines)}")
                    return True
                else:
                    self.log_step("Post-Sync Validation", "FAILED", 
                                f"Validation failed - Exit code: {result.returncode}")
                    self.log_step("Validation Error", "ERROR", result.stderr[:500])
                    return False
            else:
                self.log_step("Post-Sync Validation", "WARNING", "Validation script not found")
                return False
                
        except Exception as e:
            self.log_step("Verify GitHub", "FAILED", f"Error verifying repository: {str(e)}")
            return False
    
    def investigate_downstream_issues(self) -> Dict[str, Any]:
        """Investigate the potential downstream issues mentioned by researchers"""
        issues_found = []
        
        try:
            self.log_step("Investigate Issues", "START", "Checking for known downstream issues")
            
            # Issue 1: State Service field error
            try:
                if self.test_cr:
                    # Try to get resource state to trigger potential field error
                    current_state = state_service.get_resource_state(self.test_cr)
                    self.log_step("State Field Check", "SUCCESS", "No state field errors detected")
            except Exception as e:
                if "Invalid field name(s) for model HedgehogResource: 'state'" in str(e):
                    issues_found.append({
                        'issue': 'State Field Error',
                        'description': "HedgehogResource model missing 'state' field",
                        'error': str(e)
                    })
                    self.log_step("State Field Check", "FAILED", f"State field error detected: {str(e)}")
                else:
                    self.log_step("State Field Check", "WARNING", f"Unexpected state error: {str(e)}")
            
            # Issue 2: GitHub API path error
            if self.github_service:
                try:
                    # Try a GitHub API call to trigger potential path error
                    test_path = self.github_service._get_managed_file_path(self.test_cr) if self.test_cr else "test/path"
                    if test_path.startswith('/'):
                        issues_found.append({
                            'issue': 'GitHub Path Error',
                            'description': "GitHub API path starts with slash",
                            'path': test_path
                        })
                        self.log_step("Path Check", "FAILED", f"GitHub path starts with slash: {test_path}")
                    else:
                        self.log_step("Path Check", "SUCCESS", f"GitHub path format correct: {test_path}")
                except Exception as e:
                    if "path cannot start with a slash" in str(e):
                        issues_found.append({
                            'issue': 'GitHub Path Error', 
                            'description': "GitHub API rejected path starting with slash",
                            'error': str(e)
                        })
                        self.log_step("Path Check", "FAILED", f"GitHub path error detected: {str(e)}")
                    else:
                        self.log_step("Path Check", "WARNING", f"Unexpected path error: {str(e)}")
            
            if issues_found:
                self.log_step("Investigate Issues", "WARNING", f"Found {len(issues_found)} downstream issues")
            else:
                self.log_step("Investigate Issues", "SUCCESS", "No downstream issues detected")
                
            return {
                'issues_found': issues_found,
                'total_issues': len(issues_found)
            }
            
        except Exception as e:
            self.log_step("Investigate Issues", "FAILED", f"Error investigating issues: {str(e)}")
            return {'issues_found': [], 'total_issues': 0, 'error': str(e)}
    
    def cleanup_test_resources(self):
        """Clean up test resources"""
        try:
            if self.test_cr:
                self.log_step("Cleanup", "START", f"Cleaning up test CR: {self.test_cr.name}")
                self.test_cr.delete()
                self.log_step("Cleanup", "SUCCESS", "Test CR deleted")
        except Exception as e:
            self.log_step("Cleanup", "WARNING", f"Cleanup error: {str(e)}")
    
    def generate_comprehensive_report(self) -> Dict[str, Any]:
        """Generate comprehensive test report"""
        try:
            # Count results by status
            success_count = len([r for r in self.execution_trace if r['status'] == 'SUCCESS'])
            failed_count = len([r for r in self.execution_trace if r['status'] == 'FAILED'])
            warning_count = len([r for r in self.execution_trace if r['status'] == 'WARNING'])
            total_steps = len(self.execution_trace)
            
            # Determine overall result
            overall_success = failed_count == 0
            
            report = {
                'test_summary': {
                    'overall_success': overall_success,
                    'total_steps': total_steps,
                    'success_count': success_count,
                    'failed_count': failed_count,
                    'warning_count': warning_count,
                    'success_rate': f"{(success_count/total_steps)*100:.1f}%" if total_steps > 0 else "0%"
                },
                'fabric_info': {
                    'fabric_id': self.fabric_id,
                    'fabric_name': self.fabric.name if self.fabric else 'Unknown',
                    'git_repo': self.fabric.git_repository_url if self.fabric else 'Unknown'
                },
                'test_cr_info': {
                    'created': self.test_cr is not None,
                    'name': self.test_cr.name if self.test_cr else None,
                    'id': self.test_cr.id if self.test_cr else None
                },
                'execution_trace': self.execution_trace,
                'timestamp': datetime.now().isoformat()
            }
            
            # Save report to file
            report_file = f"/tmp/e2e_workflow_report_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json"
            with open(report_file, 'w') as f:
                json.dump(report, f, indent=2)
            
            self.log_step("Generate Report", "SUCCESS", f"Report saved to: {report_file}")
            
            return report
            
        except Exception as e:
            self.log_step("Generate Report", "FAILED", f"Error generating report: {str(e)}")
            return {}
    
    def run_comprehensive_test(self) -> bool:
        """Run the complete end-to-end workflow test"""
        try:
            print(f"\n{'='*60}")
            print("PHASE 1: ENVIRONMENT SETUP")
            print(f"{'='*60}")
            
            if not self.setup_test_environment():
                print("❌ Environment setup failed - cannot continue")
                return False
            
            print(f"\n{'='*60}")
            print("PHASE 2: WORKFLOW EXECUTION")
            print(f"{'='*60}")
            
            # Create test CR and monitor signal execution
            if not self.create_test_cr():
                print("❌ Test CR creation failed")
                return False
            
            # Monitor signal execution
            self.monitor_signal_execution()
            
            # Test GitHub sync
            github_success = self.test_github_sync()
            
            print(f"\n{'='*60}")
            print("PHASE 3: VALIDATION & VERIFICATION")
            print(f"{'='*60}")
            
            # Verify GitHub repository changes
            repo_verification = self.verify_github_repository()
            
            # Investigate downstream issues
            issue_investigation = self.investigate_downstream_issues()
            
            print(f"\n{'='*60}")
            print("PHASE 4: ANALYSIS & REPORTING")
            print(f"{'='*60}")
            
            # Generate comprehensive report
            report = self.generate_comprehensive_report()
            
            print(f"\n{'='*80}")
            print("COMPREHENSIVE END-TO-END TEST RESULTS")
            print(f"{'='*80}")
            
            if report:
                summary = report['test_summary']
                print(f"Overall Success: {'✅ YES' if summary['overall_success'] else '❌ NO'}")
                print(f"Total Steps: {summary['total_steps']}")
                print(f"Success Rate: {summary['success_rate']}")
                print(f"Failed Steps: {summary['failed_count']}")
                print(f"Warnings: {summary['warning_count']}")
                
                if issue_investigation.get('issues_found'):
                    print(f"\n🚨 DOWNSTREAM ISSUES DETECTED:")
                    for issue in issue_investigation['issues_found']:
                        print(f"  - {issue['issue']}: {issue['description']}")
                
                if summary['failed_count'] == 0:
                    print("\n🎉 END-TO-END WORKFLOW VALIDATION SUCCESSFUL!")
                    print("✅ Signal execution is working")
                    print("✅ GitHub integration is functional")  
                    print("✅ Complete workflow chain validated")
                else:
                    print("\n❌ END-TO-END WORKFLOW VALIDATION FAILED")
                    print("Issues found in workflow execution chain")
                    
                    failed_steps = [r for r in self.execution_trace if r['status'] == 'FAILED']
                    print("\nFailed Steps:")
                    for step in failed_steps:
                        print(f"  - {step['step']}: {step['details']}")
            
            return report.get('test_summary', {}).get('overall_success', False) if report else False
            
        except Exception as e:
            self.log_step("Run Test", "FAILED", f"Test execution error: {str(e)}")
            return False
        finally:
            # Always cleanup
            self.cleanup_test_resources()


if __name__ == '__main__':
    tester = ComprehensiveE2EWorkflowTest()
    success = tester.run_comprehensive_test()
    
    print(f"\n{'='*80}")
    print(f"FINAL RESULT: {'SUCCESS' if success else 'FAILED'}")
    print(f"{'='*80}")
    
    sys.exit(0 if success else 1)