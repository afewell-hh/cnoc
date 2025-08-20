#!/usr/bin/env python3
# HIVE MIND RESEARCHER: Actual save test to confirm signals fire

print('🔍 HIVE MIND RESEARCHER: Testing actual VPC save to confirm signals')

try:
    from netbox_hedgehog.models import VPC, HedgehogFabric
    from django.db import transaction
    
    fabric = HedgehogFabric.objects.get(id=35, name='FGD Sync Validation Fabric')
    print(f'✅ Found fabric: {fabric.name}')
    
    # Clean up any existing test VPC
    VPC.objects.filter(fabric=fabric, name='actual-save-test').delete()
    
    print('🚀 Creating VPC via .save() to test signal execution...')
    
    with transaction.atomic():
        vpc = VPC(
            fabric=fabric,
            name='actual-save-test',
            namespace='default',
            spec={
                'ipv4Namespace': 'test-namespace',
                'subnets': ['10.1.0.0/24']
            }
        )
        vpc.save()
        print(f'✅ VPC saved: {vpc.name} (ID: {vpc.id})')
    
    print('✅ Save test completed. Check output above for signal firing evidence.')
    
except Exception as e:
    print(f'❌ Save test failed: {e}')
    import traceback
    traceback.print_exc()