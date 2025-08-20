#!/usr/bin/env python3
"""
Quick validation test for the periodic sync monitoring setup.

This script validates that the monitoring environment is properly configured
and can access the required Django models before running the full monitoring test.
"""

import sys
import os

# Add Django settings
sys.path.append('/opt/netbox/netbox')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')

try:
    import django
    django.setup()
    print("✅ Django setup successful")
except Exception as e:
    print(f"❌ Django setup failed: {e}")
    sys.exit(1)

try:
    from hedgehog_netbox_plugin.models import HiveOrchestrationStatus
    print("✅ HiveOrchestrationStatus model import successful")
except Exception as e:
    print(f"❌ Model import failed: {e}")
    sys.exit(1)

try:
    from django.utils import timezone
    from django.db import transaction
    print("✅ Django utilities import successful")
except Exception as e:
    print(f"❌ Django utilities import failed: {e}")
    sys.exit(1)

# Test database access
try:
    with transaction.atomic():
        hive_status = HiveOrchestrationStatus.objects.filter(
            orchestration_type='fabric'
        ).first()
        
        if hive_status:
            print(f"✅ Found fabric orchestration status:")
            print(f"   - last_sync: {hive_status.last_sync}")
            print(f"   - status: {hive_status.status}")
            print(f"   - orchestration_type: {hive_status.orchestration_type}")
        else:
            print("⚠️  No fabric orchestration status found")
            print("   This is expected if fabric sync hasn't run yet")
            
except Exception as e:
    print(f"❌ Database access failed: {e}")
    sys.exit(1)

print("\n🎉 Setup validation complete!")
print("✅ The periodic sync monitor is ready to run")
print("\nNext steps:")
print("1. Run: ./scripts/run_periodic_sync_monitor.sh")
print("2. Or: python scripts/monitoring/monitor_periodic_sync.py")