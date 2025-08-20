#!/usr/bin/env python3
# HIVE MIND RESEARCHER: Manual signal test

print('🔍 HIVE MIND RESEARCHER: Manual signal test')

try:
    # Import manually and trigger the signal
    from django.db.models.signals import post_save
    from netbox_hedgehog.models import VPC, HedgehogFabric
    import sys

    # Check if we can manually send a signal
    print('Testing manual signal dispatch...')
    
    fabric = HedgehogFabric.objects.get(id=35, name='FGD Sync Validation Fabric')
    
    # Create a VPC without saving
    vpc = VPC(
        fabric=fabric,
        name='manual-signal-test',
        namespace='default',
        spec={'test': 'manual'}
    )
    
    # Get all signal receivers
    from netbox_hedgehog import signals
    print('✅ Signals module imported')
    
    # Check if the receiver function exists
    if hasattr(signals, 'on_crd_saved'):
        print('✅ on_crd_saved function found')
        
        # Call the signal handler directly
        print('🧪 Calling signal handler directly...')
        try:
            signals.on_crd_saved(sender=VPC, instance=vpc, created=True, raw=False)
            print('✅ Direct signal call completed')
        except Exception as e:
            print(f'❌ Direct signal call failed: {e}')
            import traceback
            traceback.print_exc()
    else:
        print('❌ on_crd_saved function not found')
    
    # Try manually sending the signal
    print('🧪 Testing manual signal send...')
    try:
        post_save.send(sender=VPC, instance=vpc, created=True, raw=False)
        print('✅ Manual signal send completed')
    except Exception as e:
        print(f'❌ Manual signal send failed: {e}')
        import traceback
        traceback.print_exc()
        
except Exception as e:
    print(f'❌ Manual signal test failed: {e}')
    import traceback
    traceback.print_exc()