#!/usr/bin/env python3
# HIVE MIND RESEARCHER: Debug signal registration

import logging
import sys

# Setup all logging
logging.basicConfig(level=logging.DEBUG)
signal_logger = logging.getLogger('hedgehog.signals.trace')
signal_logger.setLevel(logging.DEBUG)

print('🔍 HIVE MIND RESEARCHER: Debugging signal registration')

try:
    from django.db.models.signals import post_save
    print('✅ Django signals imported successfully')
    
    # List all signal receivers for post_save
    print('\n📋 All post_save signal receivers:')
    receivers = post_save._live_receivers(sender=None)
    for i, (receiver_ref, weak) in enumerate(receivers, 1):
        receiver = receiver_ref() if weak else receiver_ref
        if receiver:
            print(f'{i}. {getattr(receiver, "__qualname__", "unknown")} from {getattr(receiver, "__module__", "unknown")}')
    
    # Check if our signals are registered
    print('\n🔍 Looking for Hedgehog signal handlers...')
    hedgehog_receivers = []
    for receiver_ref, weak in receivers:
        receiver = receiver_ref() if weak else receiver_ref
        if receiver and hasattr(receiver, '__module__') and 'hedgehog' in receiver.__module__:
            hedgehog_receivers.append(receiver)
    
    if hedgehog_receivers:
        print(f'✅ Found {len(hedgehog_receivers)} Hedgehog signal receivers:')
        for r in hedgehog_receivers:
            print(f'  - {r.__qualname__} from {r.__module__}')
    else:
        print('❌ No Hedgehog signal receivers found!')
    
    # Test manual signal import
    print('\n🔧 Testing manual signal import...')
    try:
        from netbox_hedgehog import signals
        print('✅ Hedgehog signals module imported successfully')
        
        # Check if signal handlers are functions
        if hasattr(signals, 'on_crd_saved'):
            print('✅ on_crd_saved function found')
        else:
            print('❌ on_crd_saved function not found')
            
        if hasattr(signals, 'on_fabric_saved'):
            print('✅ on_fabric_saved function found')
        else:
            print('❌ on_fabric_saved function not found')
            
    except Exception as e:
        print(f'❌ Failed to import signals: {e}')
        import traceback
        traceback.print_exc()
    
    # Check app configuration
    print('\n🔧 Checking app configuration...')
    try:
        from django.apps import apps
        app = apps.get_app_config('netbox_hedgehog')
        print(f'✅ App config found: {app.__class__.__name__}')
        print(f'App ready: {app.ready.__doc__ if app.ready.__doc__ else "No docstring"}')
        
    except Exception as e:
        print(f'❌ App config issue: {e}')
    
    # Test with a specific model
    print('\n🔧 Testing VPC model signals...')
    try:
        from netbox_hedgehog.models import VPC
        print('✅ VPC model imported')
        
        # Check VPC post_save receivers
        vpc_receivers_data = post_save._live_receivers(sender=VPC)
        vpc_receivers = []
        for receiver_ref, weak in vpc_receivers_data:
            receiver = receiver_ref() if weak else receiver_ref
            if receiver:
                vpc_receivers.append(receiver)
        
        print(f'VPC-specific post_save receivers: {len(vpc_receivers)}')
        for r in vpc_receivers:
            print(f'  - {getattr(r, "__qualname__", "unknown")} from {getattr(r, "__module__", "unknown")}')
            
    except Exception as e:
        print(f'❌ VPC model test failed: {e}')
        
except Exception as e:
    print(f'❌ Signal registration debug failed: {e}')
    import traceback
    traceback.print_exc()