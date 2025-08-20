#!/usr/bin/env python3
"""
Test script to create and execute a simple fabric sync job using RQ.
"""

import os
import sys
import django
from datetime import datetime

# Configure Django
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')
django.setup()

from django.utils import timezone
from django.db import connection
import django_rq

def simple_fabric_sync_job(fabric_id):
    """Simple RQ job to update fabric last_sync timestamp"""
    print(f"[{datetime.now()}] Starting sync for fabric {fabric_id}")
    
    # Direct database update to test basic functionality
    cursor = connection.cursor()
    
    # Get current fabric state
    cursor.execute("SELECT name, sync_enabled, sync_interval, last_sync FROM netbox_hedgehog_hedgehogfabric WHERE id = %s", [fabric_id])
    row = cursor.fetchone()
    
    if row:
        name, sync_enabled, sync_interval, last_sync = row
        print(f"  Fabric: {name}")
        print(f"  Before - last_sync: {last_sync}")
        
        # Update last_sync timestamp
        now = timezone.now()
        cursor.execute("UPDATE netbox_hedgehog_hedgehogfabric SET last_sync = %s WHERE id = %s", [now, fabric_id])
        
        print(f"  After - last_sync: {now}")
        print(f"[{datetime.now()}] Sync completed for fabric {fabric_id}")
        
        return {
            'success': True,
            'fabric_id': fabric_id,
            'fabric_name': name,
            'sync_timestamp': now.isoformat(),
            'message': f'Successfully updated last_sync for fabric {name}'
        }
    else:
        print(f"  ERROR: Fabric {fabric_id} not found")
        return {
            'success': False,
            'error': f'Fabric {fabric_id} not found'
        }

def test_rq_fabric_sync():
    """Test RQ fabric sync functionality"""
    print("=== RQ FABRIC SYNC TEST ===")
    
    try:
        # Get RQ queue
        queue = django_rq.get_queue('default')
        print(f"RQ Queue: {queue.name}")
        print(f"Queue Length: {len(queue)}")
        
        # Enqueue fabric sync job for fabric ID 35
        fabric_id = 35
        job = queue.enqueue(simple_fabric_sync_job, fabric_id, timeout='30s')
        print(f"Job Enqueued: {job.id}")
        print(f"Job Status: {job.get_status()}")
        
        # Wait for job to complete
        import time
        max_wait = 10  # 10 seconds max
        for i in range(max_wait):
            status = job.get_status()
            print(f"Job Status ({i+1}s): {status}")
            
            if status == 'finished':
                result = job.result
                print(f"Job Result: {result}")
                return True
            elif status == 'failed':
                print(f"Job Failed: {job.exc_info}")
                return False
            
            time.sleep(1)
        
        print("Job did not complete within timeout")
        return False
        
    except Exception as e:
        print(f"Test failed with error: {e}")
        import traceback
        traceback.print_exc()
        return False

if __name__ == "__main__":
    success = test_rq_fabric_sync()
    print(f"\nTest Result: {'SUCCESS' if success else 'FAILED'}")
    sys.exit(0 if success else 1)