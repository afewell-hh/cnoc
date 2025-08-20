#!/usr/bin/env python3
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
