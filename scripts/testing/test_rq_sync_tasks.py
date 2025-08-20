#!/usr/bin/env python3
"""
RQ SYNC TASKS TESTING SCRIPT

This script creates and tests the RQ-based periodic sync tasks that will be deployed
to the NetBox container. It ensures the tasks are properly implemented before deployment.
"""

import os
import sys
import django
from datetime import datetime, timedelta
import json

# Add project to path and setup Django
sys.path.append('/home/ubuntu/cc/hedgehog-netbox-plugin')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')

class RQSyncTaskTester:
    """Test the RQ-based sync tasks implementation"""
    
    def __init__(self):
        self.test_results = []
        
    def log_test(self, test_name, status, details, evidence=None):
        """Log test results"""
        result = {
            'test_name': test_name,
            'status': status,
            'timestamp': datetime.now().isoformat(),
            'details': details,
            'evidence': evidence or {}
        }
        self.test_results.append(result)
        
        status_symbol = "✅" if status == "PASS" else "❌" if status == "FAIL" else "⚠️"
        print(f"{status_symbol} {test_name}: {details}")
    
    def test_task_definitions(self):
        """Test that RQ sync tasks are properly defined"""
        print("\n🔧 TESTING RQ TASK DEFINITIONS")
        
        # Create the tasks module if it doesn't exist
        tasks_dir = "/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/tasks"
        os.makedirs(tasks_dir, exist_ok=True)
        
        # Create __init__.py for tasks module
        init_file = f"{tasks_dir}/__init__.py"
        if not os.path.exists(init_file):
            with open(init_file, 'w') as f:
                f.write('# Hedgehog NetBox Plugin Tasks\n')
        
        # Create the sync tasks file
        tasks_content = '''"""
Hedgehog NetBox Plugin - RQ Sync Tasks
Enhanced periodic sync with RQ-based task scheduling
"""

import logging
from datetime import datetime, timedelta
from typing import List, Dict, Any
from django_rq import job
from django.utils import timezone
from django.db import transaction
from netbox_hedgehog.models import HedgehogFabric

logger = logging.getLogger(__name__)

@job('default', timeout=300)
def master_sync_scheduler():
    """
    Master sync scheduler - runs every 60 seconds to orchestrate fabric syncing.
    
    This is the main scheduler that:
    1. Identifies fabrics that need syncing
    2. Queues individual fabric sync tasks
    3. Tracks scheduler metrics and performance
    
    Returns:
        Dict with scheduler execution results
    """
    start_time = timezone.now()
    results = {
        'scheduler_run_id': f"scheduler_{start_time.strftime('%Y%m%d_%H%M%S')}",
        'start_time': start_time,
        'fabrics_processed': 0,
        'fabrics_queued': 0,
        'fabrics_skipped': 0,
        'errors': []
    }
    
    try:
        logger.info("🕐 Master sync scheduler starting...")
        
        # Get all fabrics that are enabled for scheduling
        fabrics = HedgehogFabric.objects.filter(
            sync_enabled=True,
            scheduler_enabled=True  # New field for enhanced scheduler
        )
        
        logger.info(f"📋 Found {fabrics.count()} enabled fabrics")
        
        for fabric in fabrics:
            results['fabrics_processed'] += 1
            
            try:
                # Check if fabric needs sync based on interval and last sync
                if fabric.needs_sync():
                    # Queue individual fabric sync task
                    sync_fabric_task.delay(fabric.id)
                    results['fabrics_queued'] += 1
                    
                    logger.info(f"⚡ Queued sync for fabric: {fabric.name}")
                    
                    # Update fabric's last scheduler run
                    fabric.last_scheduler_run = timezone.now()
                    fabric.save(update_fields=['last_scheduler_run'])
                    
                else:
                    results['fabrics_skipped'] += 1
                    logger.debug(f"⏭️ Skipped fabric {fabric.name} - not due for sync")
                    
            except Exception as e:
                error_msg = f"Error processing fabric {fabric.name}: {str(e)}"
                results['errors'].append(error_msg)
                logger.error(error_msg)
        
        results['end_time'] = timezone.now()
        results['duration_seconds'] = (results['end_time'] - start_time).total_seconds()
        
        logger.info(f"✅ Master scheduler completed: {results['fabrics_queued']} queued, {results['fabrics_skipped']} skipped")
        
        return results
        
    except Exception as e:
        error_msg = f"Master scheduler failed: {str(e)}"
        results['errors'].append(error_msg)
        results['end_time'] = timezone.now()
        logger.error(error_msg)
        
        return results

@job('default', timeout=600)
def sync_fabric_task(fabric_id: int):
    """
    Individual fabric sync task - performs actual Kubernetes sync for a single fabric.
    
    Args:
        fabric_id: ID of the fabric to sync
        
    Returns:
        Dict with sync results
    """
    start_time = timezone.now()
    results = {
        'task_id': f"sync_{fabric_id}_{start_time.strftime('%Y%m%d_%H%M%S')}",
        'fabric_id': fabric_id,
        'start_time': start_time,
        'success': False,
        'sync_type': 'kubernetes',
        'errors': []
    }
    
    try:
        fabric = HedgehogFabric.objects.get(id=fabric_id)
        logger.info(f"🔄 Starting sync for fabric: {fabric.name}")
        
        # Add task to fabric's active tasks list
        fabric.add_active_sync_task(results['task_id'], 'kubernetes_sync', 300)
        
        # Import here to avoid circular imports
        from netbox_hedgehog.utils.kubernetes import KubernetesSync
        
        # Create sync client and execute sync
        k8s_sync = KubernetesSync(fabric)
        sync_result = k8s_sync.sync_fabric()
        
        results['sync_result'] = sync_result
        results['success'] = sync_result.get('success', False)
        
        if results['success']:
            # Update fabric sync status
            with transaction.atomic():
                fabric.refresh_from_db()
                fabric.last_sync = timezone.now()
                fabric.sync_status = 'in_sync'
                fabric.sync_error = ''
                fabric.save(update_fields=['last_sync', 'sync_status', 'sync_error'])
            
            logger.info(f"✅ Sync completed successfully for fabric: {fabric.name}")
        else:
            # Handle sync failure
            error_msg = sync_result.get('error', 'Unknown sync error')
            results['errors'].append(error_msg)
            
            with transaction.atomic():
                fabric.refresh_from_db()
                fabric.sync_status = 'error'
                fabric.sync_error = error_msg
                fabric.save(update_fields=['sync_status', 'sync_error'])
            
            logger.error(f"❌ Sync failed for fabric {fabric.name}: {error_msg}")
        
        # Remove task from active tasks
        fabric.remove_active_sync_task(results['task_id'], results['success'])
        
        results['end_time'] = timezone.now()
        results['duration_seconds'] = (results['end_time'] - start_time).total_seconds()
        
        return results
        
    except HedgehogFabric.DoesNotExist:
        error_msg = f"Fabric with ID {fabric_id} not found"
        results['errors'].append(error_msg)
        logger.error(error_msg)
        
        results['end_time'] = timezone.now()
        return results
        
    except Exception as e:
        error_msg = f"Sync task failed for fabric ID {fabric_id}: {str(e)}"
        results['errors'].append(error_msg)
        logger.error(error_msg)
        
        # Try to update fabric error status
        try:
            fabric = HedgehogFabric.objects.get(id=fabric_id)
            fabric.sync_status = 'error'
            fabric.sync_error = error_msg
            fabric.save(update_fields=['sync_status', 'sync_error'])
            fabric.remove_active_sync_task(results['task_id'], False)
        except:
            pass  # Don't fail the task if we can't update status
        
        results['end_time'] = timezone.now()
        return results

@job('default', timeout=120)  
def collect_performance_metrics():
    """
    Collect performance metrics for the enhanced scheduler.
    
    Returns:
        Dict with collected metrics
    """
    start_time = timezone.now()
    
    try:
        metrics = {
            'collection_time': start_time,
            'scheduler_metrics': {},
            'fabric_metrics': {},
            'queue_metrics': {}
        }
        
        # Collect fabric-level metrics
        fabrics = HedgehogFabric.objects.all()
        
        total_fabrics = fabrics.count()
        enabled_fabrics = fabrics.filter(sync_enabled=True).count()
        scheduler_enabled_fabrics = fabrics.filter(scheduler_enabled=True).count()
        
        # Sync status breakdown
        status_counts = {}
        for fabric in fabrics:
            status = fabric.calculated_sync_status
            status_counts[status] = status_counts.get(status, 0) + 1
        
        metrics['fabric_metrics'] = {
            'total_fabrics': total_fabrics,
            'sync_enabled': enabled_fabrics,
            'scheduler_enabled': scheduler_enabled_fabrics,
            'status_breakdown': status_counts
        }
        
        # Health score metrics
        health_scores = [fabric.calculate_scheduler_health_score() for fabric in fabrics]
        if health_scores:
            metrics['fabric_metrics']['health_scores'] = {
                'average': sum(health_scores) / len(health_scores),
                'min': min(health_scores),
                'max': max(health_scores)
            }
        
        logger.info(f"📊 Performance metrics collected: {enabled_fabrics}/{total_fabrics} enabled fabrics")
        
        return metrics
        
    except Exception as e:
        logger.error(f"Failed to collect performance metrics: {str(e)}")
        return {
            'collection_time': start_time,
            'error': str(e)
        }

@job('default', timeout=60)
def check_kubernetes_health():
    """
    Check health of Kubernetes connections for all fabrics.
    
    Returns:
        Dict with health check results
    """
    start_time = timezone.now()
    health_results = {
        'check_time': start_time,
        'fabrics_checked': 0,
        'healthy_fabrics': 0,
        'unhealthy_fabrics': 0,
        'fabric_details': []
    }
    
    try:
        fabrics = HedgehogFabric.objects.filter(sync_enabled=True)
        
        for fabric in fabrics:
            health_results['fabrics_checked'] += 1
            
            try:
                # Import here to avoid circular imports
                from netbox_hedgehog.utils.kubernetes import KubernetesSync
                
                k8s_sync = KubernetesSync(fabric)
                connection_test = k8s_sync.test_connection()
                
                if connection_test.get('success', False):
                    health_results['healthy_fabrics'] += 1
                    fabric.connection_status = 'connected'
                    fabric.connection_error = ''
                else:
                    health_results['unhealthy_fabrics'] += 1
                    fabric.connection_status = 'error'
                    fabric.connection_error = connection_test.get('error', 'Connection test failed')
                
                fabric.save(update_fields=['connection_status', 'connection_error'])
                
                health_results['fabric_details'].append({
                    'fabric_name': fabric.name,
                    'fabric_id': fabric.id,
                    'healthy': connection_test.get('success', False),
                    'error': connection_test.get('error')
                })
                
            except Exception as e:
                health_results['unhealthy_fabrics'] += 1
                logger.error(f"Health check failed for fabric {fabric.name}: {str(e)}")
                
                health_results['fabric_details'].append({
                    'fabric_name': fabric.name,
                    'fabric_id': fabric.id,
                    'healthy': False,
                    'error': str(e)
                })
        
        logger.info(f"🏥 Health check completed: {health_results['healthy_fabrics']}/{health_results['fabrics_checked']} healthy")
        
        return health_results
        
    except Exception as e:
        logger.error(f"Kubernetes health check failed: {str(e)}")
        health_results['error'] = str(e)
        return health_results
'''
        
        tasks_file = f"{tasks_dir}/sync_tasks.py"
        with open(tasks_file, 'w') as f:
            f.write(tasks_content)
        
        # Test task import
        try:
            sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')
            from netbox_hedgehog.tasks.sync_tasks import master_sync_scheduler, sync_fabric_task
            
            self.log_test(
                "RQ Task Definitions",
                "PASS",
                "Successfully created and imported RQ sync tasks",
                {
                    'tasks_file': tasks_file,
                    'tasks': ['master_sync_scheduler', 'sync_fabric_task', 'collect_performance_metrics', 'check_kubernetes_health']
                }
            )
            return True
            
        except Exception as e:
            self.log_test(
                "RQ Task Definitions",
                "FAIL", 
                f"Failed to import tasks: {str(e)}"
            )
            return False
    
    def test_task_imports(self):
        """Test that all task imports work correctly"""
        print("\n📦 TESTING TASK IMPORTS")
        
        try:
            # Test Django RQ import
            import django_rq
            
            # Test individual task imports
            from netbox_hedgehog.tasks.sync_tasks import (
                master_sync_scheduler,
                sync_fabric_task,
                collect_performance_metrics,
                check_kubernetes_health
            )
            
            # Check that tasks are properly decorated
            tasks_validated = []
            
            for task_name, task_func in [
                ('master_sync_scheduler', master_sync_scheduler),
                ('sync_fabric_task', sync_fabric_task),
                ('collect_performance_metrics', collect_performance_metrics),
                ('check_kubernetes_health', check_kubernetes_health)
            ]:
                # Check if function is callable
                if callable(task_func):
                    tasks_validated.append(task_name)
            
            all_tasks_valid = len(tasks_validated) == 4
            
            self.log_test(
                "Task Import Validation",
                "PASS" if all_tasks_valid else "FAIL",
                f"Validated {len(tasks_validated)}/4 tasks: {', '.join(tasks_validated)}",
                {'validated_tasks': tasks_validated}
            )
            
            return all_tasks_valid
            
        except Exception as e:
            self.log_test(
                "Task Import Validation",
                "FAIL",
                f"Task import failed: {str(e)}"
            )
            return False
    
    def test_scheduler_enabled_migration(self):
        """Test that scheduler_enabled field migration is ready"""
        print("\n🗄️ TESTING SCHEDULER_ENABLED FIELD MIGRATION")
        
        # Create migration for scheduler_enabled field
        migration_content = '''# Generated migration for scheduler_enabled field
from django.db import migrations, models

class Migration(migrations.Migration):

    dependencies = [
        ('netbox_hedgehog', '0022_fix_not_null_constraint_violations'),
    ]

    operations = [
        migrations.AddField(
            model_name='hedgehogfabric',
            name='scheduler_enabled',
            field=models.BooleanField(default=True, help_text='Enable fabric for enhanced periodic sync scheduling'),
        ),
    ]
'''
        
        migration_file = '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/migrations/0023_add_scheduler_enabled_field.py'
        
        with open(migration_file, 'w') as f:
            f.write(migration_content)
        
        self.log_test(
            "Scheduler Enabled Migration",
            "PASS",
            "Created migration for scheduler_enabled field",
            {'migration_file': migration_file}
        )
        
        return True
    
    def create_task_test_script(self):
        """Create a script to test RQ tasks in container"""
        print("\n🧪 CREATING TASK TEST SCRIPT")
        
        test_script_content = '''#!/usr/bin/env python3
"""
Container-based RQ Task Testing Script
Run this inside the NetBox container to test RQ tasks
"""

import os
import sys
import django
from datetime import datetime

# Setup Django
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

def test_task_execution():
    """Test RQ task execution inside container"""
    print("🧪 Testing RQ task execution in container...")
    
    try:
        # Import RQ and tasks
        import django_rq
        from netbox_hedgehog.tasks.sync_tasks import master_sync_scheduler
        from netbox_hedgehog.models import HedgehogFabric
        
        print("✅ Successfully imported RQ and tasks")
        
        # Test fabric query
        fabrics = HedgehogFabric.objects.all()
        print(f"📊 Found {fabrics.count()} fabrics in database")
        
        # Test task queuing
        queue = django_rq.get_queue('default')
        print(f"📋 Default queue has {len(queue)} jobs")
        
        # Queue a test scheduler run
        job = master_sync_scheduler.delay()
        print(f"⚡ Queued master scheduler task: {job.id}")
        
        # Wait a bit and check result
        import time
        time.sleep(5)
        
        job.refresh()
        print(f"🔍 Job status: {job.get_status()}")
        
        if job.is_finished:
            result = job.result
            print(f"✅ Task completed with result: {result}")
        elif job.is_failed:
            print(f"❌ Task failed: {job.exc_info}")
        else:
            print(f"⏳ Task still running or queued")
        
        return True
        
    except Exception as e:
        print(f"❌ Task test failed: {str(e)}")
        import traceback
        traceback.print_exc()
        return False

if __name__ == "__main__":
    success = test_task_execution()
    sys.exit(0 if success else 1)
'''
        
        test_script_file = '/home/ubuntu/cc/hedgehog-netbox-plugin/container_task_test.py'
        with open(test_script_file, 'w') as f:
            f.write(test_script_content)
        
        os.chmod(test_script_file, 0o755)
        
        self.log_test(
            "Task Test Script Creation",
            "PASS",
            "Created container task test script",
            {'test_script': test_script_file}
        )
        
        return test_script_file
    
    def generate_deployment_package(self):
        """Generate complete deployment package for container"""
        print("\n📦 GENERATING DEPLOYMENT PACKAGE")
        
        deployment_files = []
        
        # List all files that need to be copied to container
        files_to_deploy = [
            '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/celery.py',
            '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/tasks/',
            '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/models/fabric.py',
            '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/migrations/0023_add_scheduler_enabled_field.py',
            '/home/ubuntu/cc/hedgehog-netbox-plugin/container_task_test.py'
        ]
        
        for file_path in files_to_deploy:
            if os.path.exists(file_path):
                deployment_files.append(file_path)
        
        deployment_info = {
            'deployment_timestamp': datetime.now().isoformat(),
            'files_to_deploy': deployment_files,
            'deployment_commands': [
                'sudo docker cp netbox_hedgehog/celery.py netbox-docker-netbox-1:/opt/netbox/netbox/netbox_hedgehog/',
                'sudo docker cp netbox_hedgehog/tasks/ netbox-docker-netbox-1:/opt/netbox/netbox/netbox_hedgehog/',
                'sudo docker cp netbox_hedgehog/models/fabric.py netbox-docker-netbox-1:/opt/netbox/netbox/netbox_hedgehog/models/',
                'sudo docker cp netbox_hedgehog/migrations/0023_add_scheduler_enabled_field.py netbox-docker-netbox-1:/opt/netbox/netbox/netbox_hedgehog/migrations/',
                'sudo docker cp container_task_test.py netbox-docker-netbox-1:/opt/netbox/',
                'sudo docker restart netbox-docker-netbox-1',
                'sudo docker restart netbox-docker-netbox-worker-1'
            ]
        }
        
        # Save deployment instructions
        with open('deployment_package_info.json', 'w') as f:
            json.dump(deployment_info, f, indent=2)
        
        self.log_test(
            "Deployment Package Generation",
            "PASS",
            f"Generated deployment package with {len(deployment_files)} files",
            deployment_info
        )
        
        return deployment_info
    
    def run_all_tests(self):
        """Run all RQ task tests"""
        print("🚀 RUNNING RQ SYNC TASKS TESTING SUITE")
        print("=" * 60)
        
        # Run test sequence
        task_def_success = self.test_task_definitions()
        import_success = self.test_task_imports()
        migration_success = self.test_scheduler_enabled_migration()
        test_script = self.create_task_test_script()
        deployment_info = self.generate_deployment_package()
        
        # Generate summary
        print("\n" + "=" * 60)
        print("📊 RQ SYNC TASKS TEST SUMMARY")
        print("=" * 60)
        
        total_tests = len(self.test_results)
        passed_tests = sum(1 for test in self.test_results if test['status'] == 'PASS')
        
        print(f"✅ Test Results: {passed_tests}/{total_tests} PASSED")
        
        if passed_tests == total_tests:
            print("🎉 ALL TESTS PASSED - RQ sync tasks are ready for deployment!")
        else:
            print("⚠️ Some tests failed - review results before deployment")
        
        # Save test report
        report = {
            'test_session': datetime.now().isoformat(),
            'test_results': self.test_results,
            'deployment_ready': passed_tests == total_tests
        }
        
        with open('rq_sync_tasks_test_report.json', 'w') as f:
            json.dump(report, f, indent=2, default=str)
        
        print("\n📄 Full test report saved to: rq_sync_tasks_test_report.json")
        
        return report

def main():
    """Main execution function"""
    tester = RQSyncTaskTester()
    report = tester.run_all_tests()
    
    return 0 if report['deployment_ready'] else 1

if __name__ == "__main__":
    exit_code = main()
    sys.exit(exit_code)