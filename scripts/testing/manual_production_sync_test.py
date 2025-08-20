#!/usr/bin/env python3
"""
MANUAL PRODUCTION SYNC TESTING GUIDE

This script provides comprehensive testing instructions for validating the RQ-based
periodic sync implementation. It generates specific commands that must be run manually
due to Docker permission requirements.

CRITICAL MISSION: Test the RQ-based periodic sync to verify it actually works in
the real NetBox container environment.
"""

import json
from datetime import datetime
import os

class ManualProductionTestGuide:
    """
    Generate comprehensive manual testing guide for production sync validation.
    Provides exact commands to run for real production testing.
    """
    
    def __init__(self):
        self.test_sequence = []
        self.evidence_files = []
    
    def add_test_step(self, step_name, description, commands, validation, evidence_collection):
        """Add a test step to the sequence"""
        step = {
            'step_number': len(self.test_sequence) + 1,
            'step_name': step_name,
            'description': description,
            'commands': commands,
            'validation': validation,
            'evidence_collection': evidence_collection,
            'expected_outcome': None
        }
        self.test_sequence.append(step)
    
    def generate_comprehensive_test_guide(self):
        """Generate the complete manual testing guide"""
        
        print("🚀 COMPREHENSIVE MANUAL PRODUCTION SYNC TESTING GUIDE")
        print("=" * 80)
        print("MISSION: Test RQ-based periodic sync in REAL production environment")
        print("NO THEORETICAL TESTING - Only real validation with actual containers")
        print("=" * 80)
        print()
        
        # Step 1: Container Status Check
        self.add_test_step(
            "Container Status Verification",
            "Verify that NetBox containers are running and accessible",
            [
                "sudo docker ps --format 'table {{.Names}}\\t{{.Status}}\\t{{.Image}}'",
                "sudo docker exec netbox-docker-netbox-1 ps aux | grep python",
                "sudo docker exec netbox-docker-netbox-worker-1 ps aux | grep rqworker"
            ],
            [
                "✅ PASS if: netbox-docker-netbox-1 shows 'Up' or 'healthy' status",
                "✅ PASS if: netbox-docker-netbox-worker-1 shows 'Up' or 'healthy' status",
                "✅ PASS if: Worker container shows rqworker processes running"
            ],
            [
                "Save container status output to: container_status_baseline.txt",
                "Note any container health issues"
            ]
        )
        
        # Step 2: Deployment of Sync Implementation
        self.add_test_step(
            "Deploy RQ Sync Implementation",
            "Deploy the RQ-based periodic sync implementation to containers",
            [
                "# Deploy Celery configuration",
                "sudo docker cp netbox_hedgehog/celery.py netbox-docker-netbox-1:/opt/netbox/netbox/netbox_hedgehog/",
                "",
                "# Deploy RQ tasks",
                "sudo docker cp netbox_hedgehog/tasks/ netbox-docker-netbox-1:/opt/netbox/netbox/netbox_hedgehog/",
                "",
                "# Deploy updated models",
                "sudo docker cp netbox_hedgehog/models/fabric.py netbox-docker-netbox-1:/opt/netbox/netbox/netbox_hedgehog/models/",
                "",
                "# Deploy migration",
                "sudo docker cp netbox_hedgehog/migrations/0023_add_scheduler_enabled_field.py netbox-docker-netbox-1:/opt/netbox/netbox/netbox_hedgehog/migrations/",
                "",
                "# Deploy test script",
                "sudo docker cp container_task_test.py netbox-docker-netbox-1:/opt/netbox/"
            ],
            [
                "✅ PASS if: All copy commands execute without errors",
                "✅ PASS if: Files exist in container after copying"
            ],
            [
                "Record any copy command errors",
                "Verify file timestamps in container"
            ]
        )
        
        # Step 3: Container Restart
        self.add_test_step(
            "Restart Containers for New Implementation",
            "Restart containers to load the new RQ-based sync implementation",
            [
                "# Restart main NetBox container",
                "sudo docker restart netbox-docker-netbox-1",
                "",
                "# Wait for container to come back up (30 seconds)",
                "sleep 30",
                "",
                "# Restart worker container",
                "sudo docker restart netbox-docker-netbox-worker-1", 
                "",
                "# Wait for worker to start (15 seconds)",
                "sleep 15",
                "",
                "# Verify containers are healthy",
                "sudo docker ps | grep netbox-docker"
            ],
            [
                "✅ PASS if: Both containers restart without errors",
                "✅ PASS if: Containers show 'Up' status after restart",
                "✅ PASS if: NetBox web interface accessible at http://localhost:8000"
            ],
            [
                "Record restart times and any error messages",
                "Check container logs for startup issues"
            ]
        )
        
        # Step 4: RQ Worker Plugin Loading Test
        self.add_test_step(
            "Test RQ Worker Plugin Loading",
            "Verify that RQ worker can load the plugin and tasks",
            [
                "# Test RQ worker is running",
                "sudo docker exec netbox-docker-netbox-worker-1 ps aux | grep rqworker",
                "",
                "# Test plugin import in worker",
                'sudo docker exec netbox-docker-netbox-worker-1 python -c "import netbox_hedgehog.tasks.sync_tasks; print(\\'Plugin tasks imported successfully\\')"',
                "",
                "# Test RQ queues setup", 
                'sudo docker exec netbox-docker-netbox-worker-1 python -c "import django_rq; from django.conf import settings; conn = django_rq.get_connection(); print(\\'RQ Queues:\\', list(conn.smembers(\\'rq:queues\\')))"'
            ],
            [
                "✅ PASS if: rqworker processes are visible",
                "✅ PASS if: Plugin tasks import without errors",
                "✅ PASS if: RQ queues are configured"
            ],
            [
                "Save worker process list to: worker_status.txt",
                "Record any import errors",
                "Note available RQ queues"
            ]
        )
        
        # Step 5: Baseline Fabric State Capture
        self.add_test_step(
            "Capture Baseline Fabric State",
            "Record the current state of 'Test Lab K3s Cluster' fabric before testing",
            [
                "# Get current fabric state",
                'sudo docker exec netbox-docker-netbox-1 python /opt/netbox/netbox/manage.py shell -c "',
                "from netbox_hedgehog.models import HedgehogFabric",
                "from django.utils import timezone",
                "fabric = HedgehogFabric.objects.get(name='Test Lab K3s Cluster')",
                "print('=== BASELINE FABRIC STATE ===')",
                "print(f'Fabric ID: {fabric.id}')",
                "print(f'Name: {fabric.name}')", 
                "print(f'Sync Status: {fabric.sync_status}')",
                "print(f'Sync Enabled: {fabric.sync_enabled}')",
                "print(f'Sync Interval: {fabric.sync_interval}')",
                "print(f'Last Sync: {fabric.last_sync}')",
                "print(f'Sync Error: {fabric.sync_error}')",
                "print(f'Connection Status: {fabric.connection_status}')",
                "print(f'Kubernetes Server: {fabric.kubernetes_server}')",
                "print(f'Scheduler Enabled: {getattr(fabric, \"scheduler_enabled\", True)}')",
                'print(f\'Captured At: {timezone.now()}\')"'
            ],
            [
                "✅ PASS if: Fabric 'Test Lab K3s Cluster' is found",
                "✅ PASS if: All fabric properties are displayed", 
                "📝 RECORD: Current sync_status (likely 'never_synced' or 'stale')",
                "📝 RECORD: Last sync timestamp (likely None or old)"
            ],
            [
                "Copy ALL output to: fabric_baseline_state.txt",
                "Note the exact last_sync value",
                "Record current sync_status"
            ]
        )
        
        # Step 6: Manual Sync Execution Test
        self.add_test_step(
            "Execute Manual Sync Test",
            "Execute a manual sync to verify basic functionality works",
            [
                "# Execute manual sync test",
                'sudo docker exec netbox-docker-netbox-1 python /opt/netbox/netbox/manage.py shell -c "',
                "from netbox_hedgehog.models import HedgehogFabric",
                "fabric = HedgehogFabric.objects.get(name='Test Lab K3s Cluster')",
                "print('=== BEFORE SYNC ===')",
                "print(f'Last sync: {fabric.last_sync}')",
                "print(f'Sync status: {fabric.sync_status}')",
                "print('\\n=== EXECUTING SYNC ===')",
                "try:",
                "    from netbox_hedgehog.utils.kubernetes import KubernetesSync",
                "    sync = KubernetesSync(fabric)",
                "    result = sync.sync_fabric()",
                "    print(f'Sync result: {result}')",
                "    fabric.refresh_from_db()",
                "    print('\\n=== AFTER SYNC ===')",
                "    print(f'Last sync: {fabric.last_sync}')",
                "    print(f'Sync status: {fabric.sync_status}')",
                "    print(f'Sync error: {fabric.sync_error}')",
                "except Exception as e:",
                "    print(f'Sync failed: {str(e)}')",
                "    import traceback",
                "    traceback.print_exc()",
                '"'
            ],
            [
                "✅ PASS if: Sync executes without Python errors",
                "✅ PASS if: 'Last sync' timestamp updates to current time", 
                "✅ PASS if: Sync status changes from 'never_synced'",
                "❌ FAIL if: Sync throws exceptions or errors"
            ],
            [
                "Save COMPLETE output to: manual_sync_test_results.txt", 
                "Record before/after last_sync timestamps",
                "Note any sync errors or exceptions"
            ]
        )
        
        # Step 7: RQ Task Queue Test
        self.add_test_step(
            "Test RQ Task Queuing",
            "Test that the master sync scheduler can be queued and executed",
            [
                "# Test RQ task queuing", 
                'sudo docker exec netbox-docker-netbox-1 python /opt/netbox/netbox/manage.py shell -c "',
                "import django_rq",
                "from netbox_hedgehog.tasks.sync_tasks import master_sync_scheduler",
                "print('=== TESTING RQ TASK QUEUING ===')",
                "queue = django_rq.get_queue('default')",
                "print(f'Jobs in queue before: {len(queue)}')",
                "print('\\nQueuing master sync scheduler...')",
                "job = master_sync_scheduler.delay()",
                "print(f'Job queued with ID: {job.id}')",
                "print(f'Job status: {job.get_status()}')",
                "print(f'Jobs in queue after: {len(queue)}')",
                "print('\\nWaiting 10 seconds for job execution...')",
                "import time",
                "time.sleep(10)",
                "job.refresh()",
                "print(f'Job status after wait: {job.get_status()}')",
                "if job.is_finished:",
                "    print(f'Job result: {job.result}')",
                "elif job.is_failed:",
                "    print(f'Job failed: {job.exc_info}')",
                '"'
            ],
            [
                "✅ PASS if: Job is queued successfully with an ID",
                "✅ PASS if: Job status changes from 'queued' to 'started' to 'finished'",
                "✅ PASS if: Job completes without exceptions",
                "📝 RECORD: Job execution results and any fabric processing"
            ],
            [
                "Save output to: rq_task_queue_test.txt",
                "Record job ID and execution status",
                "Note job execution time and results"
            ]
        )
        
        # Step 8: Periodic Sync Bootstrap
        self.add_test_step(
            "Bootstrap Periodic Sync Timer",
            "Set up and verify the 60-second periodic sync timer",
            [
                "# Run container task test script",
                "sudo docker exec netbox-docker-netbox-1 python /opt/netbox/container_task_test.py",
                "",
                "# Check if periodic tasks are configured",
                'sudo docker exec netbox-docker-netbox-1 python /opt/netbox/netbox/manage.py shell -c "',
                "from netbox_hedgehog.celery import app",
                "print('=== PERIODIC TASK CONFIGURATION ===')",
                "for name, task in app.conf.beat_schedule.items():",
                "    print(f'Task: {name}')",
                "    print(f'  Schedule: {task[\"schedule\"]} seconds')",
                "    print(f'  Task Function: {task[\"task\"]}')",
                "    print(f'  Queue: {task.get(\"options\", {}).get(\"queue\", \"default\")}')",
                "    print()",
                '"'
            ],
            [
                "✅ PASS if: Container task test executes successfully",
                "✅ PASS if: 'master-sync-scheduler' task is configured for 60.0 second interval",
                "✅ PASS if: Periodic tasks are registered in beat schedule"
            ],
            [
                "Save container test output to: container_task_test_output.txt", 
                "Record periodic task configurations",
                "Note any task configuration errors"
            ]
        )
        
        # Step 9: 60-Second Timing Validation
        self.add_test_step(
            "60-Second Interval Timing Validation", 
            "Monitor sync execution for 3 minutes to validate 60-second intervals",
            [
                "# Start timing validation (run this command and monitor)",
                '# This creates a monitoring script that runs for 3 minutes',
                'sudo docker exec netbox-docker-netbox-1 python -c "',
                "import time",
                "from datetime import datetime",
                "from netbox_hedgehog.models import HedgehogFabric",
                "fabric = HedgehogFabric.objects.get(name='Test Lab K3s Cluster')",
                "print('=== 60-SECOND TIMING VALIDATION ===')",
                "print(f'Start time: {datetime.now()}')",
                "print(f'Initial last_sync: {fabric.last_sync}')",
                "print('\\nMonitoring sync status every 10 seconds for 3 minutes...')",
                "for i in range(18):  # 18 * 10 = 180 seconds = 3 minutes",
                "    fabric.refresh_from_db()",
                "    current_time = datetime.now()",
                "    print(f'Check {i+1}/18 at {current_time}: last_sync={fabric.last_sync}, status={fabric.sync_status}')",
                "    time.sleep(10)",
                "print('\\n=== TIMING VALIDATION COMPLETE ===')",
                "print(f'End time: {datetime.now()}')",
                '"'
            ],
            [
                "✅ PASS if: Multiple sync events are detected during 3-minute period",
                "✅ PASS if: last_sync timestamps show ~60-second intervals", 
                "✅ PASS if: Sync status updates consistently",
                "📝 OBSERVE: Pattern of sync execution timing"
            ],
            [
                "Save COMPLETE output to: timing_validation_3min.txt",
                "Record all timestamps and sync status changes",
                "Calculate actual intervals between syncs"
            ]
        )
        
        # Step 10: Database State Verification
        self.add_test_step(
            "Verify Database State Changes",
            "Compare current fabric state with baseline to verify sync functionality",
            [
                "# Compare current state with baseline",
                'sudo docker exec netbox-docker-netbox-1 python /opt/netbox/netbox/manage.py shell -c "',
                "from netbox_hedgehog.models import HedgehogFabric",
                "from django.utils import timezone",
                "fabric = HedgehogFabric.objects.get(name='Test Lab K3s Cluster')",
                "print('=== FINAL FABRIC STATE VERIFICATION ===')",
                "print(f'Fabric ID: {fabric.id}')",
                "print(f'Name: {fabric.name}')",
                "print(f'Sync Status: {fabric.sync_status}')",
                "print(f'Last Sync: {fabric.last_sync}')",
                "print(f'Sync Error: {fabric.sync_error}')",
                "print(f'Connection Status: {fabric.connection_status}')",
                "print(f'Scheduler Enabled: {getattr(fabric, \"scheduler_enabled\", True)}')",
                "print()",
                "print('=== CALCULATED STATUS ===')",
                "print(f'Calculated Sync Status: {fabric.calculated_sync_status}')",
                "print(f'Calculated Status Display: {fabric.calculated_sync_status_display}')",
                "print(f'Needs Sync: {fabric.needs_sync()}')",
                "print(f'Health Score: {fabric.calculate_scheduler_health_score()}')",
                "print()",
                "print('=== COMPARISON WITH BASELINE ===')",
                "print('Compare this output with fabric_baseline_state.txt')",
                "print('Look for changes in:')",
                "print('- sync_status (should NOT be \"never_synced\")')",
                "print('- last_sync (should be recent timestamp)')",
                "print('- sync_error (should be empty if successful)')",
                'print(f\'Final verification time: {timezone.now()}\')"'
            ],
            [
                "✅ PASS if: sync_status is NOT 'never_synced'",
                "✅ PASS if: last_sync has a recent timestamp",
                "✅ PASS if: calculated_sync_status shows 'in_sync' or recent activity",
                "✅ PASS if: State changes detected compared to baseline"
            ],
            [
                "Save output to: final_fabric_state_verification.txt",
                "Compare with fabric_baseline_state.txt manually",
                "Document all state changes detected"
            ]
        )
        
        # Step 11: Production Evidence Collection
        self.add_test_step(
            "Collect Production Evidence",
            "Gather comprehensive evidence of sync functionality",
            [
                "# Collect NetBox container logs",
                "sudo docker logs --tail 100 netbox-docker-netbox-1 > netbox_container_logs.txt",
                "",
                "# Collect Worker container logs", 
                "sudo docker logs --tail 100 netbox-docker-netbox-worker-1 > worker_container_logs.txt",
                "",
                "# Get RQ queue status",
                'sudo docker exec netbox-docker-netbox-1 python /opt/netbox/netbox/manage.py shell -c "',
                "import django_rq",
                "conn = django_rq.get_connection()",
                "print('=== RQ SYSTEM STATUS ===')",
                "print(f'RQ Connection: {conn}')",
                "queues = list(conn.smembers('rq:queues'))",
                "print(f'Available Queues: {queues}')",
                "for queue_name in queues:",
                "    queue = django_rq.get_queue(queue_name.decode())",
                "    print(f'Queue {queue_name.decode()}: {len(queue)} jobs')",
                "    for job in queue.jobs[:5]:  # Show first 5 jobs",
                "        print(f'  Job: {job.id} - {job.func_name} - {job.get_status()}')",
                '" > rq_queue_status.txt',
                "",
                "# Get Celery configuration",
                'sudo docker exec netbox-docker-netbox-1 python -c "',
                "from netbox_hedgehog.celery import app",
                "print('=== CELERY CONFIGURATION ===')",
                "print(f'App: {app}')",
                "print(f'Broker URL: {app.conf.broker_url}')",
                "print('Registered Tasks:')",
                "for task_name in sorted(app.tasks.keys()):",
                "    if 'netbox_hedgehog' in task_name:",
                "        print(f'  {task_name}')",
                "print('Beat Schedule:')",
                "for name, config in app.conf.beat_schedule.items():",
                "    print(f'  {name}: {config[\"schedule\"]}s -> {config[\"task\"]}')",
                '" > celery_configuration.txt'
            ],
            [
                "✅ PASS if: All evidence files are generated",
                "✅ PASS if: Container logs show sync activity",
                "✅ PASS if: RQ queues are operational", 
                "✅ PASS if: Celery configuration includes hedgehog tasks"
            ],
            [
                "Verify all evidence files exist:",
                "- netbox_container_logs.txt",
                "- worker_container_logs.txt", 
                "- rq_queue_status.txt",
                "- celery_configuration.txt"
            ]
        )
        
        # Generate test execution guide
        self.generate_test_execution_script()
        
        # Print step-by-step instructions
        print("\n📋 STEP-BY-STEP TEST EXECUTION")
        print("=" * 50)
        
        for step in self.test_sequence:
            print(f"\n🔹 STEP {step['step_number']}: {step['step_name']}")
            print(f"📝 Description: {step['description']}")
            
            print(f"\n💻 COMMANDS TO RUN:")
            for i, command in enumerate(step['commands'], 1):
                if command.strip():  # Skip empty lines
                    if command.startswith('#'):
                        print(f"   {command}")  # Comments
                    else:
                        print(f"   {command}")
            
            print(f"\n✅ VALIDATION CRITERIA:")
            for validation in step['validation']:
                print(f"   {validation}")
            
            print(f"\n📊 EVIDENCE TO COLLECT:")
            for evidence in step['evidence_collection']:
                print(f"   {evidence}")
            
            print("-" * 50)
        
        return self.test_sequence
    
    def generate_test_execution_script(self):
        """Generate a script to run all the test commands"""
        
        script_content = '''#!/bin/bash
# PRODUCTION SYNC TEST EXECUTION SCRIPT
# Auto-generated comprehensive testing commands
# 
# IMPORTANT: Review each command before running!
# Some commands require manual monitoring and validation.

set -e

echo "🚀 STARTING PRODUCTION SYNC TESTING"
echo "================================="

# Create evidence directory
mkdir -p sync_test_evidence
cd sync_test_evidence

echo "📂 Evidence will be collected in: $(pwd)"
echo ""

# Test 1: Container Status
echo "🔹 STEP 1: Container Status Verification"
echo "sudo docker ps --format 'table {{.Names}}\\t{{.Status}}\\t{{.Image}}'" 
sudo docker ps --format 'table {{.Names}}\\t{{.Status}}\\t{{.Image}}' > container_status_baseline.txt
echo "✅ Container status saved to container_status_baseline.txt"
echo ""

# Test 2: Deployment (requires manual confirmation)
echo "🔹 STEP 2: Deploy RQ Sync Implementation"
echo "⚠️  MANUAL STEP: Run the deployment commands from the guide above"
echo "   The files are ready for deployment in the project directory"
echo ""

# Test 3: Container Restart (requires manual confirmation) 
echo "🔹 STEP 3: Container Restart"
echo "⚠️  MANUAL STEP: Restart containers as shown in the guide"
echo ""

# Test 4: Worker Testing
echo "🔹 STEP 4: Test RQ Worker Plugin Loading"
echo "sudo docker exec netbox-docker-netbox-worker-1 ps aux | grep rqworker"
sudo docker exec netbox-docker-netbox-worker-1 ps aux | grep rqworker > worker_status.txt || true
echo "✅ Worker status saved to worker_status.txt" 
echo ""

echo "🎯 REMAINING STEPS REQUIRE MANUAL EXECUTION"
echo "==========================================="
echo "Please follow the detailed guide above for steps 5-11"
echo "These steps require monitoring and manual validation"
echo ""
echo "Evidence collected so far:"
ls -la
echo ""
echo "📄 Continue with the manual steps from the guide above"
'''
        
        with open('/home/ubuntu/cc/hedgehog-netbox-plugin/execute_production_sync_test.sh', 'w') as f:
            f.write(script_content)
        
        os.chmod('/home/ubuntu/cc/hedgehog-netbox-plugin/execute_production_sync_test.sh', 0o755)
        
        print(f"\n📜 EXECUTION SCRIPT GENERATED")
        print(f"Auto-generated script: execute_production_sync_test.sh")
        print(f"Run with: ./execute_production_sync_test.sh")
    
    def generate_final_report_template(self):
        """Generate template for final test results"""
        
        report_template = {
            'test_session': {
                'date': datetime.now().isoformat(),
                'tester': 'ENTER_YOUR_NAME',
                'environment': 'Production NetBox Container',
                'test_target': 'RQ-based Periodic Sync Implementation',
                'test_fabric': 'Test Lab K3s Cluster'
            },
            'test_results': {
                'container_status_check': {'status': 'PENDING', 'notes': ''},
                'deployment_success': {'status': 'PENDING', 'notes': ''},
                'container_restart': {'status': 'PENDING', 'notes': ''},
                'rq_worker_loading': {'status': 'PENDING', 'notes': ''},
                'baseline_capture': {'status': 'PENDING', 'notes': ''},
                'manual_sync_test': {'status': 'PENDING', 'notes': ''},
                'rq_task_queuing': {'status': 'PENDING', 'notes': ''},
                'periodic_sync_bootstrap': {'status': 'PENDING', 'notes': ''},
                'timing_validation': {'status': 'PENDING', 'notes': ''},
                'database_verification': {'status': 'PENDING', 'notes': ''},
                'evidence_collection': {'status': 'PENDING', 'notes': ''}
            },
            'evidence_files': [
                'container_status_baseline.txt',
                'worker_status.txt', 
                'fabric_baseline_state.txt',
                'manual_sync_test_results.txt',
                'rq_task_queue_test.txt',
                'container_task_test_output.txt',
                'timing_validation_3min.txt',
                'final_fabric_state_verification.txt',
                'netbox_container_logs.txt',
                'worker_container_logs.txt',
                'rq_queue_status.txt',
                'celery_configuration.txt'
            ],
            'critical_validations': {
                'sync_status_changed': 'PENDING',
                'last_sync_updated': 'PENDING', 
                'rq_tasks_execute': 'PENDING',
                'sixty_second_intervals': 'PENDING',
                'database_changes_detected': 'PENDING'
            },
            'overall_assessment': 'PENDING',
            'recommendations': []
        }
        
        with open('/home/ubuntu/cc/hedgehog-netbox-plugin/test_results_template.json', 'w') as f:
            json.dump(report_template, f, indent=2)
        
        print(f"\n📊 RESULTS TEMPLATE GENERATED")
        print(f"Fill out results in: test_results_template.json")
        print(f"Use this template to record your test outcomes")

def main():
    """Generate comprehensive manual testing guide"""
    
    guide = ManualProductionTestGuide()
    test_sequence = guide.generate_comprehensive_test_guide()
    guide.generate_final_report_template()
    
    print(f"\n🎯 MANUAL TESTING GUIDE COMPLETE")
    print(f"=" * 50)
    print(f"📋 Total test steps: {len(test_sequence)}")
    print(f"📜 Execution script: execute_production_sync_test.sh")
    print(f"📊 Results template: test_results_template.json")
    print(f"")
    print(f"🚨 CRITICAL REQUIREMENTS:")
    print(f"   1. Follow ALL steps in exact order")
    print(f"   2. Record ALL command outputs")
    print(f"   3. Save evidence files as specified")
    print(f"   4. Compare baseline vs final states")
    print(f"   5. Validate 60-second timing intervals")
    print(f"")
    print(f"✅ SUCCESS CRITERIA:")
    print(f"   - Fabric sync_status changes from 'never_synced'")  
    print(f"   - last_sync updates with recent timestamps")
    print(f"   - RQ tasks queue and execute successfully")
    print(f"   - Periodic sync runs at ~60-second intervals")
    print(f"   - Database state changes are detected and verified")

if __name__ == "__main__":
    main()