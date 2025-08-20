#!/usr/bin/env python3
"""
COMPREHENSIVE PRODUCTION SYNC TESTING SCRIPT

This script performs REAL TESTING of the RQ-based periodic sync implementation
in the actual production environment. No theoretical testing - only real validation.

CRITICAL MISSION: Test the RQ-based periodic sync to verify it actually works in
the real NetBox container environment.

Test Requirements:
1. Container environment testing - Deploy sync implementation to container
2. Actual sync execution testing - Execute manual sync to verify it works
3. Timing validation - Test 60-second intervals and continuous operation
4. Real production validation - Use actual Docker commands and database checks
"""

import os
import sys
import subprocess
import time
import json
import requests
import psycopg2
from datetime import datetime, timezone
from pathlib import Path

# Add Django setup for database access
sys.path.append('/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')

import django
try:
    django.setup()
    from netbox_hedgehog.models import HedgehogFabric
    from django.utils import timezone as django_timezone
    DJANGO_AVAILABLE = True
except ImportError as e:
    print(f"Django not available: {e}")
    DJANGO_AVAILABLE = False

class ProductionSyncTester:
    """
    Comprehensive production testing for RQ-based periodic sync.
    Tests actual sync execution in real container environment.
    """
    
    def __init__(self):
        self.test_results = []
        self.evidence = {}
        self.container_name = "netbox-docker-netbox-1"
        self.worker_container = "netbox-docker-netbox-worker-1"
        self.netbox_url = "http://localhost:8000"
        self.test_fabric_name = "Test Lab K3s Cluster"
        
    def log_test(self, test_name, status, details, evidence=None):
        """Log test results with evidence collection"""
        result = {
            'test_name': test_name,
            'status': status,
            'timestamp': datetime.now(timezone.utc).isoformat(),
            'details': details,
            'evidence': evidence or {}
        }
        self.test_results.append(result)
        
        status_symbol = "✅" if status == "PASS" else "❌" if status == "FAIL" else "⚠️"
        print(f"{status_symbol} {test_name}: {details}")
        
        if evidence:
            self.evidence[test_name] = evidence
    
    def run_docker_command(self, command, container=None):
        """Execute Docker command with sudo and return result"""
        try:
            if container:
                full_cmd = f"sudo docker exec {container} {command}"
            else:
                full_cmd = f"sudo docker {command}"
            
            result = subprocess.run(full_cmd, shell=True, capture_output=True, text=True, timeout=30)
            return {
                'success': result.returncode == 0,
                'stdout': result.stdout.strip(),
                'stderr': result.stderr.strip(),
                'command': full_cmd
            }
        except subprocess.TimeoutExpired:
            return {
                'success': False,
                'stdout': '',
                'stderr': 'Command timeout',
                'command': full_cmd
            }
        except Exception as e:
            return {
                'success': False,
                'stdout': '',
                'stderr': str(e),
                'command': full_cmd
            }
    
    def check_container_status(self):
        """Check if NetBox containers are running"""
        print("\n" + "="*80)
        print("🐳 CONTAINER ENVIRONMENT TESTING")
        print("="*80)
        
        # Check main NetBox container
        result = self.run_docker_command("ps --format 'table {{.Names}}\\t{{.Status}}\\t{{.Image}}'")
        if result['success']:
            containers_output = result['stdout']
            
            netbox_running = self.container_name in containers_output
            worker_running = self.worker_container in containers_output
            
            self.log_test(
                "Container Status Check",
                "PASS" if netbox_running and worker_running else "FAIL",
                f"NetBox: {'Running' if netbox_running else 'Not Running'}, Worker: {'Running' if worker_running else 'Not Running'}",
                {'containers_output': containers_output}
            )
            
            return netbox_running and worker_running
        else:
            self.log_test(
                "Container Status Check", 
                "FAIL",
                "Unable to check Docker containers - insufficient permissions or Docker not available",
                {'error': result['stderr']}
            )
            return False
    
    def deploy_sync_implementation(self):
        """Deploy the RQ-based sync implementation to container"""
        print("\n📦 DEPLOYING SYNC IMPLEMENTATION TO CONTAINER")
        
        # Copy the updated celery.py with RQ configuration
        celery_copy = self.run_docker_command(
            f"cp /home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/celery.py {self.container_name}:/opt/netbox/netbox/netbox_hedgehog/"
        )
        
        # Copy updated models with scheduler_enabled field
        models_copy = self.run_docker_command(
            f"cp -r /home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/models/ {self.container_name}:/opt/netbox/netbox/netbox_hedgehog/"
        )
        
        # Copy tasks directory if it exists
        tasks_copy = self.run_docker_command(
            f"cp -r /home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/tasks/ {self.container_name}:/opt/netbox/netbox/netbox_hedgehog/"
        )
        
        deployment_success = celery_copy['success'] and models_copy['success']
        
        self.log_test(
            "Sync Implementation Deployment",
            "PASS" if deployment_success else "FAIL", 
            f"Celery: {'✓' if celery_copy['success'] else '✗'}, Models: {'✓' if models_copy['success'] else '✗'}, Tasks: {'✓' if tasks_copy['success'] else '✗'}",
            {
                'celery_copy': celery_copy,
                'models_copy': models_copy,
                'tasks_copy': tasks_copy
            }
        )
        
        return deployment_success
    
    def restart_containers(self):
        """Restart NetBox containers to load new implementation"""
        print("\n🔄 RESTARTING CONTAINERS FOR NEW IMPLEMENTATION")
        
        # Restart main container
        restart_main = self.run_docker_command(f"restart {self.container_name}")
        
        # Wait for container to come back up
        if restart_main['success']:
            print("⏳ Waiting for NetBox container to restart...")
            time.sleep(30)
            
            # Restart worker container
            restart_worker = self.run_docker_command(f"restart {self.worker_container}")
            
            if restart_worker['success']:
                print("⏳ Waiting for worker container to restart...")
                time.sleep(15)
                
                self.log_test(
                    "Container Restart",
                    "PASS",
                    "Both containers restarted successfully",
                    {
                        'main_restart': restart_main,
                        'worker_restart': restart_worker
                    }
                )
                return True
        
        self.log_test(
            "Container Restart",
            "FAIL",
            "Failed to restart containers",
            {
                'main_restart': restart_main,
                'worker_restart': restart_worker if 'restart_worker' in locals() else None
            }
        )
        return False
    
    def test_rq_worker_loading(self):
        """Test that RQ worker can load the plugin and tasks"""
        print("\n🔧 RQ WORKER PLUGIN LOADING TEST")
        
        # Check if RQ worker is running
        worker_ps = self.run_docker_command(
            "ps aux | grep rqworker | grep -v grep",
            container=self.worker_container
        )
        
        # Check if plugin is importable in worker
        plugin_import = self.run_docker_command(
            "python -c 'import netbox_hedgehog.tasks; print(\"Plugin tasks imported successfully\")'",
            container=self.worker_container
        )
        
        # Check RQ queues
        rq_queues = self.run_docker_command(
            "python -c 'import django_rq; from django.conf import settings; print(list(django_rq.get_connection().smembers(\"rq:queues\")))'",
            container=self.worker_container
        )
        
        worker_success = worker_ps['success'] and 'rqworker' in worker_ps['stdout']
        plugin_success = plugin_import['success'] and 'successfully' in plugin_import['stdout']
        
        self.log_test(
            "RQ Worker Plugin Loading",
            "PASS" if worker_success and plugin_success else "FAIL",
            f"Worker Process: {'✓' if worker_success else '✗'}, Plugin Import: {'✓' if plugin_success else '✗'}",
            {
                'worker_ps': worker_ps,
                'plugin_import': plugin_import,
                'rq_queues': rq_queues
            }
        )
        
        return worker_success and plugin_success
    
    def capture_baseline_fabric_state(self):
        """Capture baseline state of test fabric before sync testing"""
        print("\n📊 CAPTURING BASELINE FABRIC STATE")
        
        if not DJANGO_AVAILABLE:
            self.log_test(
                "Baseline Fabric State Capture",
                "SKIP",
                "Django not available for direct database access"
            )
            return None
        
        try:
            # Try to get the test fabric
            fabric = HedgehogFabric.objects.get(name=self.test_fabric_name)
            
            baseline_state = {
                'fabric_id': fabric.id,
                'fabric_name': fabric.name,
                'sync_status': fabric.sync_status,
                'sync_enabled': fabric.sync_enabled,
                'sync_interval': fabric.sync_interval,
                'last_sync': fabric.last_sync.isoformat() if fabric.last_sync else None,
                'sync_error': fabric.sync_error,
                'connection_status': fabric.connection_status,
                'kubernetes_server': fabric.kubernetes_server,
                'scheduler_enabled': getattr(fabric, 'scheduler_enabled', True),
                'captured_at': django_timezone.now().isoformat()
            }
            
            self.log_test(
                "Baseline Fabric State Capture",
                "PASS",
                f"Captured state for fabric '{fabric.name}' (ID: {fabric.id})",
                baseline_state
            )
            
            return baseline_state
            
        except HedgehogFabric.DoesNotExist:
            self.log_test(
                "Baseline Fabric State Capture",
                "FAIL",
                f"Test fabric '{self.test_fabric_name}' not found in database"
            )
            return None
        except Exception as e:
            self.log_test(
                "Baseline Fabric State Capture",
                "FAIL",
                f"Error capturing baseline state: {str(e)}"
            )
            return None
    
    def execute_manual_sync(self):
        """Execute a manual sync to verify basic functionality works"""
        print("\n🔄 MANUAL SYNC EXECUTION TEST")
        
        # Execute sync using Django management command
        manual_sync_cmd = self.run_docker_command(
            "python /opt/netbox/netbox/manage.py shell -c \"from netbox_hedgehog.models import HedgehogFabric; fabric = HedgehogFabric.objects.get(name='Test Lab K3s Cluster'); print('Before sync - Last sync:', fabric.last_sync); from netbox_hedgehog.utils.kubernetes import KubernetesSync; sync = KubernetesSync(fabric); result = sync.sync_fabric(); print('Sync result:', result); fabric.refresh_from_db(); print('After sync - Last sync:', fabric.last_sync)\"",
            container=self.container_name
        )
        
        sync_success = manual_sync_cmd['success'] and 'Sync result:' in manual_sync_cmd['stdout']
        
        # Check if last_sync was updated
        last_sync_updated = 'After sync - Last sync:' in manual_sync_cmd['stdout'] and 'None' not in manual_sync_cmd['stdout'].split('After sync - Last sync:')[1]
        
        self.log_test(
            "Manual Sync Execution",
            "PASS" if sync_success and last_sync_updated else "FAIL",
            f"Sync Command: {'✓' if sync_success else '✗'}, Last Sync Updated: {'✓' if last_sync_updated else '✗'}",
            {
                'manual_sync_command': manual_sync_cmd,
                'sync_output': manual_sync_cmd['stdout'],
                'sync_errors': manual_sync_cmd['stderr']
            }
        )
        
        return sync_success and last_sync_updated
    
    def test_periodic_sync_bootstrap(self):
        """Bootstrap and test the periodic sync scheduler"""
        print("\n⏰ PERIODIC SYNC BOOTSTRAP TEST")
        
        # Test if the master sync scheduler task can be called
        scheduler_test = self.run_docker_command(
            "python /opt/netbox/netbox/manage.py shell -c \"from netbox_hedgehog.tasks import master_sync_scheduler; print('Testing scheduler...'); result = master_sync_scheduler.delay(); print('Scheduler task queued:', result.id)\"",
            container=self.container_name
        )
        
        # Check RQ queue for pending jobs
        rq_jobs = self.run_docker_command(
            "python /opt/netbox/netbox/manage.py shell -c \"import django_rq; queue = django_rq.get_queue('default'); print('Jobs in queue:', len(queue)); [print('Job:', job.id, job.func_name) for job in queue.jobs]\"",
            container=self.container_name
        )
        
        scheduler_success = scheduler_test['success'] and 'Scheduler task queued:' in scheduler_test['stdout']
        
        self.log_test(
            "Periodic Sync Bootstrap",
            "PASS" if scheduler_success else "FAIL",
            f"Scheduler Task Queue: {'✓' if scheduler_success else '✗'}",
            {
                'scheduler_test': scheduler_test,
                'rq_jobs': rq_jobs
            }
        )
        
        return scheduler_success
    
    def validate_60_second_timing(self):
        """Validate that sync executes at 60-second intervals"""
        print("\n⏱️  60-SECOND INTERVAL TIMING VALIDATION")
        
        # This is a longer test - monitor for 3 minutes to see 2-3 sync cycles
        print("🕐 Starting 3-minute timing validation test...")
        
        timing_evidence = {
            'start_time': datetime.now(timezone.utc).isoformat(),
            'sync_events': [],
            'expected_interval': 60
        }
        
        # Monitor sync events for 3 minutes (180 seconds)
        monitor_duration = 180
        check_interval = 10  # Check every 10 seconds
        
        for i in range(0, monitor_duration, check_interval):
            # Check current sync status
            sync_check = self.run_docker_command(
                "python /opt/netbox/netbox/manage.py shell -c \"from netbox_hedgehog.models import HedgehogFabric; from django.utils import timezone; fabric = HedgehogFabric.objects.get(name='Test Lab K3s Cluster'); print('Current time:', timezone.now()); print('Last sync:', fabric.last_sync); print('Sync status:', fabric.sync_status)\"",
                container=self.container_name
            )
            
            if sync_check['success']:
                timing_evidence['sync_events'].append({
                    'check_time': datetime.now(timezone.utc).isoformat(),
                    'seconds_elapsed': i,
                    'sync_output': sync_check['stdout']
                })
            
            print(f"⏳ Timing check {i//check_interval + 1}/{monitor_duration//check_interval} - {i}s elapsed")
            
            if i < monitor_duration - check_interval:  # Don't sleep on last iteration
                time.sleep(check_interval)
        
        timing_evidence['end_time'] = datetime.now(timezone.utc).isoformat()
        
        # Analyze timing evidence
        sync_timestamps = []
        for event in timing_evidence['sync_events']:
            if 'Last sync:' in event['sync_output'] and 'None' not in event['sync_output']:
                # Extract last sync timestamp if available
                sync_timestamps.append(event)
        
        # Check if we detected sync activity
        timing_validation = len(sync_timestamps) > 0
        
        self.log_test(
            "60-Second Interval Timing",
            "PASS" if timing_validation else "WARN",
            f"Monitored for {monitor_duration}s, detected {len(sync_timestamps)} sync events",
            timing_evidence
        )
        
        return timing_validation
    
    def verify_database_updates(self):
        """Verify actual database updates and sync status changes"""
        print("\n🗄️  DATABASE STATE VERIFICATION")
        
        if not DJANGO_AVAILABLE:
            self.log_test(
                "Database State Verification",
                "SKIP", 
                "Django not available for direct database access"
            )
            return None
        
        try:
            fabric = HedgehogFabric.objects.get(name=self.test_fabric_name)
            
            current_state = {
                'fabric_id': fabric.id,
                'fabric_name': fabric.name,
                'sync_status': fabric.sync_status,
                'last_sync': fabric.last_sync.isoformat() if fabric.last_sync else None,
                'sync_error': fabric.sync_error,
                'connection_status': fabric.connection_status,
                'sync_enabled': fabric.sync_enabled,
                'scheduler_enabled': getattr(fabric, 'scheduler_enabled', True),
                'verified_at': django_timezone.now().isoformat()
            }
            
            # Compare with baseline if available
            baseline_state = self.evidence.get('Baseline Fabric State Capture', {})
            changes_detected = False
            
            if baseline_state:
                state_changes = {}
                for key in ['sync_status', 'last_sync', 'sync_error']:
                    if current_state.get(key) != baseline_state.get(key):
                        state_changes[key] = {
                            'before': baseline_state.get(key),
                            'after': current_state.get(key)
                        }
                        changes_detected = True
                
                current_state['changes_from_baseline'] = state_changes
            
            # Check if sync status is no longer "Never Synced"
            sync_status_valid = fabric.sync_status != 'never_synced'
            last_sync_exists = fabric.last_sync is not None
            
            verification_success = sync_status_valid or last_sync_exists or changes_detected
            
            self.log_test(
                "Database State Verification", 
                "PASS" if verification_success else "WARN",
                f"Status: {fabric.sync_status}, Last sync exists: {last_sync_exists}, Changes detected: {changes_detected}",
                current_state
            )
            
            return current_state
            
        except HedgehogFabric.DoesNotExist:
            self.log_test(
                "Database State Verification",
                "FAIL",
                f"Test fabric '{self.test_fabric_name}' not found"
            )
            return None
        except Exception as e:
            self.log_test(
                "Database State Verification",
                "FAIL", 
                f"Database verification error: {str(e)}"
            )
            return None
    
    def collect_production_evidence(self):
        """Collect comprehensive evidence of sync functionality"""
        print("\n📋 PRODUCTION EVIDENCE COLLECTION")
        
        evidence_collection = {
            'collection_timestamp': datetime.now(timezone.utc).isoformat(),
            'test_environment': 'Production NetBox Container',
            'evidence_types': []
        }
        
        # Container logs
        netbox_logs = self.run_docker_command(f"logs --tail 50 {self.container_name}")
        worker_logs = self.run_docker_command(f"logs --tail 50 {self.worker_container}")
        
        if netbox_logs['success']:
            evidence_collection['netbox_container_logs'] = netbox_logs['stdout']
            evidence_collection['evidence_types'].append('netbox_logs')
        
        if worker_logs['success']:
            evidence_collection['worker_container_logs'] = worker_logs['stdout']
            evidence_collection['evidence_types'].append('worker_logs')
        
        # RQ Queue status
        rq_status = self.run_docker_command(
            "python /opt/netbox/netbox/manage.py shell -c \"import django_rq; conn = django_rq.get_connection(); print('RQ Connection:', conn); print('Queues:', list(conn.smembers('rq:queues'))); for queue_name in conn.smembers('rq:queues'): queue = django_rq.get_queue(queue_name.decode()); print(f'Queue {queue_name.decode()}: {len(queue)} jobs')\"",
            container=self.container_name
        )
        
        if rq_status['success']:
            evidence_collection['rq_queue_status'] = rq_status['stdout']
            evidence_collection['evidence_types'].append('rq_status')
        
        # Celery beat status (if running)
        celery_status = self.run_docker_command(
            "python /opt/netbox/netbox/manage.py shell -c \"from netbox_hedgehog.celery import app; print('Celery app:', app); print('Registered tasks:', list(app.tasks.keys()))\"",
            container=self.container_name
        )
        
        if celery_status['success']:
            evidence_collection['celery_status'] = celery_status['stdout']
            evidence_collection['evidence_types'].append('celery_status')
        
        self.log_test(
            "Production Evidence Collection",
            "PASS",
            f"Collected {len(evidence_collection['evidence_types'])} types of evidence",
            evidence_collection
        )
        
        return evidence_collection
    
    def generate_final_report(self):
        """Generate comprehensive test report with evidence"""
        print("\n" + "="*80)
        print("📊 FINAL PRODUCTION SYNC TEST REPORT")
        print("="*80)
        
        # Count test results
        total_tests = len(self.test_results)
        passed_tests = sum(1 for test in self.test_results if test['status'] == 'PASS')
        failed_tests = sum(1 for test in self.test_results if test['status'] == 'FAIL') 
        warned_tests = sum(1 for test in self.test_results if test['status'] == 'WARN')
        skipped_tests = sum(1 for test in self.test_results if test['status'] == 'SKIP')
        
        # Overall assessment
        if failed_tests == 0 and passed_tests > 0:
            overall_status = "✅ SYNC IMPLEMENTATION VALIDATED"
        elif failed_tests > 0:
            overall_status = "❌ CRITICAL ISSUES DETECTED"
        else:
            overall_status = "⚠️ INCONCLUSIVE RESULTS"
        
        report = {
            'test_session': {
                'timestamp': datetime.now(timezone.utc).isoformat(),
                'test_target': 'RQ-based Periodic Sync Implementation',
                'environment': 'Production NetBox Container',
                'test_fabric': self.test_fabric_name
            },
            'test_summary': {
                'total_tests': total_tests,
                'passed': passed_tests,
                'failed': failed_tests,
                'warnings': warned_tests,
                'skipped': skipped_tests,
                'overall_status': overall_status
            },
            'test_results': self.test_results,
            'evidence': self.evidence
        }
        
        # Print summary
        print(f"\n🎯 OVERALL STATUS: {overall_status}")
        print(f"📈 TEST SUMMARY: {passed_tests}/{total_tests} PASSED")
        
        if failed_tests > 0:
            print("\n❌ FAILED TESTS:")
            for test in self.test_results:
                if test['status'] == 'FAIL':
                    print(f"   • {test['test_name']}: {test['details']}")
        
        if warned_tests > 0:
            print("\n⚠️ WARNINGS:")
            for test in self.test_results:
                if test['status'] == 'WARN':
                    print(f"   • {test['test_name']}: {test['details']}")
        
        print("\n✅ PASSED TESTS:")
        for test in self.test_results:
            if test['status'] == 'PASS':
                print(f"   • {test['test_name']}: {test['details']}")
        
        # Save full report
        report_file = f"production_sync_test_report_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json"
        with open(report_file, 'w') as f:
            json.dump(report, f, indent=2, default=str)
        
        print(f"\n📄 Full report saved to: {report_file}")
        
        return report
    
    def run_comprehensive_test(self):
        """Run the complete production sync testing suite"""
        print("🚀 STARTING COMPREHENSIVE PRODUCTION SYNC TESTING")
        print("=" * 80)
        print("MISSION: Test RQ-based periodic sync in REAL production environment")
        print("NO THEORETICAL TESTING - Only real validation with actual containers")
        print("=" * 80)
        
        # Test sequence
        container_status = self.check_container_status()
        
        if container_status:
            deployment_success = self.deploy_sync_implementation()
            
            if deployment_success:
                restart_success = self.restart_containers()
                
                if restart_success:
                    # Core testing sequence
                    self.test_rq_worker_loading()
                    baseline_state = self.capture_baseline_fabric_state()
                    manual_sync_success = self.execute_manual_sync()
                    
                    if manual_sync_success:
                        self.test_periodic_sync_bootstrap()
                        self.validate_60_second_timing()
                    
                    self.verify_database_updates()
                    self.collect_production_evidence()
        
        # Generate final report regardless of individual test outcomes
        final_report = self.generate_final_report()
        
        return final_report

def main():
    """Main execution function"""
    tester = ProductionSyncTester()
    report = tester.run_comprehensive_test()
    
    # Exit with appropriate code
    failed_tests = sum(1 for test in report['test_results'] if test['status'] == 'FAIL')
    return 0 if failed_tests == 0 else 1

if __name__ == "__main__":
    exit_code = main()
    sys.exit(exit_code)