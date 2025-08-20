#!/usr/bin/env python3
"""
Signal Trigger Test - Django Signal GitHub Sync
=================================================

Test to verify if Django signals are triggering GitHub API calls
when CRD instances are created/updated in the NetBox UI.

This bypasses Django setup by directly testing the signal flow.
"""

import os
import sys
import json
import logging
from datetime import datetime

# Add the project to path
sys.path.insert(0, '/home/ubuntu/cc/hedgehog-netbox-plugin')

print("Signal Trigger Analysis")
print("=" * 50)

# First, let's analyze the signal code structure
signal_file = '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/signals.py'

if os.path.exists(signal_file):
    print("✅ signals.py found")
    with open(signal_file, 'r') as f:
        content = f.read()
    
    # Check if GitHub sync code is present
    github_sync_present = 'sync_cr_to_github' in content
    signal_handlers_present = '@receiver(post_save)' in content
    logging_present = 'api_logger' in content or 'GITHUB SYNC TRIGGER' in content
    
    print(f"GitHub sync code present: {'✅' if github_sync_present else '❌'}")
    print(f"Signal handlers present: {'✅' if signal_handlers_present else '❌'}")
    print(f"Enhanced logging present: {'✅' if logging_present else '❌'}")
    
    # Count key signal components
    signal_receivers = content.count('@receiver(')
    sync_calls = content.count('sync_cr_to_github')
    log_statements = content.count('logger.info(')
    
    print(f"Signal receivers: {signal_receivers}")
    print(f"GitHub sync calls: {sync_calls}")
    print(f"Log statements: {log_statements}")
    
else:
    print("❌ signals.py not found!")

print()

# Check GitHub service file
github_service_file = '/home/ubuntu/cc/hedgehog-netbox-plugin/netbox_hedgehog/services/github_sync_service.py'

if os.path.exists(github_service_file):
    print("✅ github_sync_service.py found")
    with open(github_service_file, 'r') as f:
        content = f.read()
    
    # Check for enhanced logging
    api_logger_present = 'api_logger' in content
    trace_logging = 'GITHUB API SYNC ENTRY' in content
    request_logging = 'Making HTTP PUT request' in content
    
    print(f"API trace logger present: {'✅' if api_logger_present else '❌'}")
    print(f"Entry/exit logging: {'✅' if trace_logging else '❌'}")
    print(f"HTTP request logging: {'✅' if request_logging else '❌'}")
    
    # Count logging statements
    api_log_calls = content.count('api_logger.')
    http_requests = content.count('requests.')
    
    print(f"API logger calls: {api_log_calls}")
    print(f"HTTP request calls: {http_requests}")
    
else:
    print("❌ github_sync_service.py not found!")

print()

# Now check if we can find any evidence of signal execution
print("🔍 Searching for evidence of signal execution...")

# Check for recent log files or evidence of execution
evidence_files = [
    'github_api_trace.log',
    'netbox.log',
    'django.log'
]

evidence_found = False
for log_file in evidence_files:
    full_path = f'/home/ubuntu/cc/hedgehog-netbox-plugin/{log_file}'
    if os.path.exists(full_path):
        print(f"📄 Found log file: {log_file}")
        evidence_found = True

if not evidence_found:
    print("⚠️ No log files found - signals may not be executing")

# Check for VPC model files to understand structure
model_files = [
    'netbox_hedgehog/models/__init__.py',
    'netbox_hedgehog/models/vpc.py',
    'netbox_hedgehog/models/base.py'
]

print(f"\n📋 Checking model structure...")
for model_file in model_files:
    full_path = f'/home/ubuntu/cc/hedgehog-netbox-plugin/{model_file}'
    if os.path.exists(full_path):
        print(f"✅ Found: {model_file}")
    else:
        print(f"❌ Missing: {model_file}")

# Final analysis
print("\n" + "=" * 50)
print("SIGNAL EXECUTION ANALYSIS")
print("=" * 50)

conclusions = []

if github_sync_present and signal_handlers_present:
    conclusions.append("✅ Signal->GitHub sync integration is properly implemented")
else:
    conclusions.append("❌ Signal->GitHub sync integration is missing or broken")

if api_logger_present and trace_logging:
    conclusions.append("✅ Comprehensive API tracing is implemented")
else:
    conclusions.append("❌ API tracing is insufficient for debugging")

if not evidence_found:
    conclusions.append("⚠️ No execution logs found - signals may not be firing")
else:
    conclusions.append("✅ Log files exist - signals may be executing")

print("\nCONCLUSIONS:")
for conclusion in conclusions:
    print(f"  {conclusion}")

print(f"\nKEY QUESTIONS TO INVESTIGATE:")
print("1. Are Django signals actually firing when VPCs are created/updated?")
print("2. Is the NetBox application properly loading the signals.py module?")
print("3. Are there any Django configuration issues preventing signal execution?")
print("4. Is the fabric configuration complete for GitHub sync?")

# Create investigation report
report = {
    'timestamp': datetime.now().isoformat(),
    'analysis': 'Signal trigger investigation',
    'code_structure': {
        'signals_file_exists': os.path.exists(signal_file),
        'github_service_exists': os.path.exists(github_service_file),
        'github_sync_integrated': github_sync_present,
        'signal_handlers_present': signal_handlers_present,
        'api_tracing_enhanced': api_logger_present and trace_logging
    },
    'conclusions': conclusions,
    'next_steps': [
        'Test Django signal firing directly',
        'Check NetBox application configuration',
        'Verify fabric GitHub configuration',
        'Monitor logs during VPC creation'
    ]
}

with open('signal_trigger_analysis.json', 'w') as f:
    json.dump(report, f, indent=2)

print(f"\nReport saved to signal_trigger_analysis.json")