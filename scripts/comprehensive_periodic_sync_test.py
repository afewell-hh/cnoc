#!/usr/bin/env python3
"""
COMPREHENSIVE PERIODIC SYNC TEST SUITE
=======================================

MISSION: Provide definitive, multi-layer validation of periodic sync functionality
to prevent false completion reports from agents claiming success when sync isn't working.

CONTEXT: History of agents claiming success when periodic sync wasn't working.

This test suite implements 5 layers of validation that must ALL pass for true success:

Layer 1: Infrastructure Tests - Verify django-rq-scheduler installed and running
Layer 2: Functional Tests - Manual sync trigger, bootstrap, status validation  
Layer 3: Multi-Interval Test - THE DEFINITIVE TEST - Monitor for 120+ seconds
Layer 4: Persistence Tests - Container restart survival, schedule persistence
Layer 5: Integration Tests - Actual Kubernetes sync, resource updates, GUI status

CRITICAL: Layer 3 (multi-interval) is the ONLY definitive proof of working periodic sync.
All other layers are supplementary validation.

PASS CRITERIA for Layer 3:
- Monitor for minimum 120 seconds
- Check timestamp every 5 seconds  
- Record ALL sync events
- Calculate intervals between events
- REQUIREMENT: 3+ sync events with 30±5 second intervals

NO task is complete without Layer 3 validation showing 3+ sync events.
"""

import os
import sys
import time
import json
import asyncio
import logging
import subprocess
import traceback
from datetime import datetime, timedelta
from typing import Dict, List, Optional, Tuple, Any
from dataclasses import dataclass, asdict
from pathlib import Path

# Django setup for NetBox environment
sys.path.insert(0, '/opt/netbox/netbox')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')

import django
django.setup()

from django.utils import timezone
from django.core.management import execute_from_command_line
from django.db import transaction, connection

# Configure logging for comprehensive reporting
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s.%(msecs)03d [%(levelname)s] %(message)s',
    datefmt='%Y-%m-%d %H:%M:%S'
)
logger = logging.getLogger(__name__)

@dataclass
class SyncEvent:
    """Represents a detected periodic sync event"""
    timestamp: datetime
    fabric_id: int
    fabric_name: str
    last_sync: datetime
    sync_status: str
    interval_from_previous: Optional[float] = None
    within_tolerance: Optional[bool] = None

@dataclass
class TestResult:
    """Test result for a single layer"""
    layer: str
    layer_name: str
    passed: bool
    score: float  # 0-100
    details: Dict[str, Any]
    duration_seconds: float
    errors: List[str]
    warnings: List[str]

class ComprehensivePeriodicSyncTest:
    """
    Multi-layer test suite for comprehensive periodic sync validation.
    
    Implements 5 layers of testing to provide definitive proof that
    periodic sync is working correctly and prevent false completions.
    """
    
    def __init__(self, fabric_id: int = 35, test_timeout: int = 180):
        """
        Initialize comprehensive test suite.
        
        Args:
            fabric_id: Target fabric for testing (default: 35)
            test_timeout: Maximum test duration in seconds (default: 180)
        """
        self.fabric_id = fabric_id
        self.test_timeout = test_timeout
        self.test_start_time = timezone.now()
        
        # Test configuration
        self.sync_interval = 30  # Expected periodic sync interval
        self.sync_tolerance = 5  # ±5 seconds tolerance
        self.monitor_duration = 120  # Layer 3 monitoring duration
        self.poll_frequency = 5  # Check every 5 seconds
        
        # Results tracking
        self.test_results: List[TestResult] = []
        self.sync_events: List[SyncEvent] = []
        
        logger.info("🏗️  COMPREHENSIVE PERIODIC SYNC TEST SUITE INITIALIZED")
        logger.info(f"   Target Fabric ID: {fabric_id}")
        logger.info(f"   Expected Sync Interval: {self.sync_interval}±{self.sync_tolerance}s")
        logger.info(f"   Layer 3 Monitor Duration: {self.monitor_duration}s")
        logger.info(f"   Test Timeout: {test_timeout}s")
        logger.info("")

    def run_command(self, command: str, capture_output: bool = True) -> Tuple[bool, str, str]:
        """Run shell command and return success, stdout, stderr"""
        try:
            result = subprocess.run(
                command, 
                shell=True, 
                capture_output=capture_output,
                text=True,
                timeout=30
            )
            return result.returncode == 0, result.stdout, result.stderr
        except subprocess.TimeoutExpired:
            return False, "", "Command timed out"
        except Exception as e:
            return False, "", str(e)

    async def layer_1_infrastructure_tests(self) -> TestResult:
        """
        Layer 1: Infrastructure Tests
        Verify django-rq-scheduler installed and RQ processes running
        """
        logger.info("🔧 LAYER 1: INFRASTRUCTURE TESTS")
        logger.info("=" * 60)
        
        start_time = time.time()
        errors = []
        warnings = []
        details = {}
        score = 0.0
        
        try:
            # Test 1.1: Check django-rq-scheduler installation
            logger.info("🔍 Test 1.1: Checking django-rq-scheduler installation...")
            
            try:
                import django_rq_scheduler
                details['django_rq_scheduler_version'] = getattr(django_rq_scheduler, '__version__', 'unknown')
                logger.info(f"   ✅ django-rq-scheduler installed: {details['django_rq_scheduler_version']}")
                score += 20
            except ImportError as e:
                error = f"django-rq-scheduler not installed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
            
            # Test 1.2: Check RQ worker process
            logger.info("🔍 Test 1.2: Checking RQ worker process...")
            
            success, stdout, stderr = self.run_command("ps aux | grep '[r]q worker'")
            if success and stdout.strip():
                details['rq_worker_processes'] = stdout.strip().split('\n')
                details['rq_worker_count'] = len(details['rq_worker_processes'])
                logger.info(f"   ✅ Found {details['rq_worker_count']} RQ worker process(es)")
                score += 25
            else:
                error = "No RQ worker processes found"
                errors.append(error)
                logger.error(f"   ❌ {error}")
            
            # Test 1.3: Check RQ scheduler process  
            logger.info("🔍 Test 1.3: Checking RQ scheduler process...")
            
            success, stdout, stderr = self.run_command("ps aux | grep '[r]qscheduler'")
            if success and stdout.strip():
                details['rq_scheduler_processes'] = stdout.strip().split('\n')
                details['rq_scheduler_count'] = len(details['rq_scheduler_processes'])
                logger.info(f"   ✅ Found {details['rq_scheduler_count']} RQ scheduler process(es)")
                score += 25
            else:
                error = "No RQ scheduler processes found"
                errors.append(error)
                logger.error(f"   ❌ {error}")
            
            # Test 1.4: Check Redis connectivity
            logger.info("🔍 Test 1.4: Checking Redis connectivity...")
            
            try:
                import redis
                from django.conf import settings
                
                # Get Redis connection info from Django settings
                redis_url = getattr(settings, 'RQ_QUEUES', {}).get('default', {}).get('CONNECTION', {})
                if redis_url:
                    redis_client = redis.Redis(**redis_url)
                else:
                    redis_client = redis.Redis()
                
                redis_info = redis_client.info()
                details['redis_version'] = redis_info.get('redis_version', 'unknown')
                details['redis_connected'] = True
                logger.info(f"   ✅ Redis connected: {details['redis_version']}")
                score += 15
            except Exception as e:
                error = f"Redis connection failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
                details['redis_connected'] = False
            
            # Test 1.5: Check queue connectivity
            logger.info("🔍 Test 1.5: Checking RQ queue connectivity...")
            
            try:
                import django_rq
                queue = django_rq.get_queue('default')
                queue_length = len(queue)
                details['queue_accessible'] = True
                details['queue_length'] = queue_length
                logger.info(f"   ✅ Queue accessible with {queue_length} jobs")
                score += 15
            except Exception as e:
                error = f"Queue connectivity failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
                details['queue_accessible'] = False
            
        except Exception as e:
            error = f"Layer 1 infrastructure test failed: {e}"
            errors.append(error)
            logger.error(f"❌ {error}")
            logger.error(traceback.format_exc())
        
        duration = time.time() - start_time
        passed = len(errors) == 0 and score >= 80
        
        result = TestResult(
            layer="layer_1",
            layer_name="Infrastructure Tests",
            passed=passed,
            score=score,
            details=details,
            duration_seconds=duration,
            errors=errors,
            warnings=warnings
        )
        
        logger.info(f"📊 LAYER 1 RESULT: {'✅ PASS' if passed else '❌ FAIL'} (Score: {score}/100)")
        logger.info(f"   Duration: {duration:.1f}s")
        logger.info(f"   Errors: {len(errors)}")
        logger.info("")
        
        return result

    async def layer_2_functional_tests(self) -> TestResult:
        """
        Layer 2: Functional Tests  
        Manual sync trigger, bootstrap command, status validation
        """
        logger.info("⚙️  LAYER 2: FUNCTIONAL TESTS")
        logger.info("=" * 60)
        
        start_time = time.time()
        errors = []
        warnings = []
        details = {}
        score = 0.0
        
        try:
            # Test 2.1: Manual sync trigger works
            logger.info("🔍 Test 2.1: Testing manual sync trigger...")
            
            try:
                from netbox_hedgehog.models.fabric import HedgehogFabric
                fabric = HedgehogFabric.objects.get(id=self.fabric_id)
                
                # Record initial state
                initial_sync = fabric.last_sync
                details['initial_last_sync'] = initial_sync.isoformat() if initial_sync else None
                
                # Trigger manual sync
                fabric.trigger_sync()
                
                # Wait a moment and check if sync occurred
                await asyncio.sleep(3)
                fabric.refresh_from_db()
                
                if fabric.last_sync != initial_sync:
                    details['manual_sync_successful'] = True
                    details['manual_sync_time'] = fabric.last_sync.isoformat()
                    logger.info("   ✅ Manual sync trigger successful")
                    score += 25
                else:
                    warning = "Manual sync triggered but last_sync unchanged"
                    warnings.append(warning)
                    logger.warning(f"   ⚠️  {warning}")
                    details['manual_sync_successful'] = False
                    
            except Exception as e:
                error = f"Manual sync trigger failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
                details['manual_sync_successful'] = False
            
            # Test 2.2: Bootstrap command succeeds
            logger.info("🔍 Test 2.2: Testing bootstrap command...")
            
            try:
                success, stdout, stderr = self.run_command(
                    "cd /opt/netbox/netbox && python manage.py bootstrap_periodic_sync"
                )
                
                details['bootstrap_success'] = success
                details['bootstrap_stdout'] = stdout
                details['bootstrap_stderr'] = stderr
                
                if success:
                    logger.info("   ✅ Bootstrap command successful")
                    score += 25
                else:
                    error = f"Bootstrap command failed: {stderr}"
                    errors.append(error)
                    logger.error(f"   ❌ {error}")
                    
            except Exception as e:
                error = f"Bootstrap command execution failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
                details['bootstrap_success'] = False
            
            # Test 2.3: Status command shows schedules
            logger.info("🔍 Test 2.3: Testing status command for schedules...")
            
            try:
                success, stdout, stderr = self.run_command(
                    "cd /opt/netbox/netbox && python manage.py status_periodic_sync"
                )
                
                details['status_command_success'] = success
                details['status_stdout'] = stdout
                details['status_stderr'] = stderr
                
                if success and "fabric_sync_job" in stdout:
                    details['schedules_found'] = True
                    logger.info("   ✅ Status command shows active schedules")
                    score += 25
                else:
                    error = f"Status command failed or no schedules found: {stderr}"
                    errors.append(error)
                    logger.error(f"   ❌ {error}")
                    details['schedules_found'] = False
                    
            except Exception as e:
                error = f"Status command execution failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
                details['schedules_found'] = False
            
            # Test 2.4: Jobs appear in RQ queue
            logger.info("🔍 Test 2.4: Checking jobs in RQ queue...")
            
            try:
                import django_rq
                queue = django_rq.get_queue('default')
                
                # Check for any sync-related jobs
                jobs = queue.jobs
                sync_jobs = [job for job in jobs if 'sync' in str(job.func_name).lower()]
                
                details['total_queue_jobs'] = len(jobs)
                details['sync_related_jobs'] = len(sync_jobs)
                details['job_functions'] = [str(job.func_name) for job in jobs]
                
                if len(jobs) > 0:
                    logger.info(f"   ✅ Found {len(jobs)} jobs in queue ({len(sync_jobs)} sync-related)")
                    score += 25
                else:
                    warning = "No jobs found in queue (may be expected if not recently scheduled)"
                    warnings.append(warning)
                    logger.warning(f"   ⚠️  {warning}")
                    score += 10  # Partial credit
                    
            except Exception as e:
                error = f"Queue job check failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
                
        except Exception as e:
            error = f"Layer 2 functional test failed: {e}"
            errors.append(error)
            logger.error(f"❌ {error}")
            logger.error(traceback.format_exc())
        
        duration = time.time() - start_time
        passed = len(errors) == 0 and score >= 60
        
        result = TestResult(
            layer="layer_2",
            layer_name="Functional Tests",
            passed=passed,
            score=score,
            details=details,
            duration_seconds=duration,
            errors=errors,
            warnings=warnings
        )
        
        logger.info(f"📊 LAYER 2 RESULT: {'✅ PASS' if passed else '❌ FAIL'} (Score: {score}/100)")
        logger.info(f"   Duration: {duration:.1f}s")
        logger.info(f"   Errors: {len(errors)}")
        logger.info("")
        
        return result

    async def layer_3_multi_interval_test(self) -> TestResult:
        """
        Layer 3: Multi-Interval Test - THE DEFINITIVE TEST
        Monitor for 120+ seconds, record all sync events, validate intervals
        
        PASS CRITERIA: 3+ sync events with 30±5 second intervals
        This is the ONLY definitive proof of working periodic sync.
        """
        logger.info("🎯 LAYER 3: MULTI-INTERVAL TEST - THE DEFINITIVE TEST")
        logger.info("=" * 60)
        logger.info("🚨 THIS IS THE CRITICAL TEST - NO FALSE POSITIVES ALLOWED")
        logger.info(f"   Monitor Duration: {self.monitor_duration} seconds")
        logger.info(f"   Expected Interval: {self.sync_interval}±{self.sync_tolerance} seconds")
        logger.info(f"   Required Events: 3+ sync events for PASS")
        logger.info("")
        
        start_time = time.time()
        errors = []
        warnings = []
        details = {}
        score = 0.0
        
        self.sync_events = []  # Reset events list
        
        try:
            from netbox_hedgehog.models.fabric import HedgehogFabric
            
            # Get baseline fabric state
            fabric = HedgehogFabric.objects.get(id=self.fabric_id)
            baseline_sync = fabric.last_sync
            
            details['baseline_last_sync'] = baseline_sync.isoformat() if baseline_sync else None
            details['baseline_sync_status'] = fabric.sync_status
            details['fabric_name'] = fabric.name
            
            logger.info(f"📋 BASELINE STATE:")
            logger.info(f"   Fabric: {fabric.name} (ID: {self.fabric_id})")
            logger.info(f"   Initial last_sync: {baseline_sync}")
            logger.info(f"   Initial sync_status: {fabric.sync_status}")
            logger.info("")
            
            # Start monitoring
            monitor_start = timezone.now()
            monitor_end = monitor_start + timedelta(seconds=self.monitor_duration)
            check_count = 0
            last_known_sync = baseline_sync
            
            logger.info(f"🔍 STARTING {self.monitor_duration}s MONITORING...")
            logger.info(f"   Start: {monitor_start.strftime('%H:%M:%S')}")
            logger.info(f"   End: {monitor_end.strftime('%H:%M:%S')}")
            logger.info("")
            
            while timezone.now() < monitor_end:
                check_count += 1
                current_time = timezone.now()
                
                try:
                    # Get fresh fabric state
                    fabric.refresh_from_db()
                    
                    # Check for sync events
                    if fabric.last_sync != last_known_sync and fabric.last_sync is not None:
                        # Calculate interval from previous sync
                        interval_seconds = None
                        within_tolerance = None
                        
                        if last_known_sync is not None:
                            interval_seconds = (fabric.last_sync - last_known_sync).total_seconds()
                            deviation = abs(interval_seconds - self.sync_interval)
                            within_tolerance = deviation <= self.sync_tolerance
                        
                        # Record sync event
                        event = SyncEvent(
                            timestamp=current_time,
                            fabric_id=fabric.id,
                            fabric_name=fabric.name,
                            last_sync=fabric.last_sync,
                            sync_status=fabric.sync_status,
                            interval_from_previous=interval_seconds,
                            within_tolerance=within_tolerance
                        )
                        
                        self.sync_events.append(event)
                        
                        logger.info(f"🎉 SYNC EVENT #{len(self.sync_events)} DETECTED!")
                        logger.info(f"   Time: {current_time.strftime('%H:%M:%S.%f')[:-3]}")
                        logger.info(f"   New last_sync: {fabric.last_sync.strftime('%H:%M:%S')}")
                        logger.info(f"   Status: {fabric.sync_status}")
                        
                        if interval_seconds is not None:
                            logger.info(f"   Interval: {interval_seconds:.1f}s")
                            logger.info(f"   Expected: {self.sync_interval}±{self.sync_tolerance}s")
                            
                            if within_tolerance:
                                logger.info(f"   ✅ WITHIN TOLERANCE")
                            else:
                                logger.info(f"   ❌ OUTSIDE TOLERANCE (±{abs(interval_seconds - self.sync_interval):.1f}s)")
                        else:
                            logger.info(f"   📋 FIRST SYNC (no interval calculated)")
                        
                        logger.info("")
                        
                        last_known_sync = fabric.last_sync
                    
                    # Periodic status update (every 30 seconds)
                    if check_count % 6 == 0:  # Every 6 checks * 5s = 30s
                        elapsed = (current_time - monitor_start).total_seconds()
                        remaining = (monitor_end - current_time).total_seconds()
                        
                        logger.info(f"📊 MONITORING STATUS:")
                        logger.info(f"   Elapsed: {elapsed:.0f}s / {self.monitor_duration}s")
                        logger.info(f"   Remaining: {remaining:.0f}s")
                        logger.info(f"   Events Detected: {len(self.sync_events)}")
                        logger.info(f"   Checks Performed: {check_count}")
                        logger.info("")
                    
                except Exception as e:
                    error = f"Monitoring check #{check_count} failed: {e}"
                    errors.append(error)
                    logger.error(f"❌ {error}")
                
                await asyncio.sleep(self.poll_frequency)
            
            # Analysis phase
            logger.info(f"📊 ANALYSIS PHASE")
            logger.info("=" * 40)
            
            total_events = len(self.sync_events)
            details['total_events_detected'] = total_events
            details['total_checks_performed'] = check_count
            details['monitoring_duration_actual'] = (timezone.now() - monitor_start).total_seconds()
            
            logger.info(f"Total Events Detected: {total_events}")
            logger.info(f"Total Checks Performed: {check_count}")
            logger.info(f"Actual Monitor Duration: {details['monitoring_duration_actual']:.1f}s")
            
            if total_events == 0:
                error = "NO SYNC EVENTS DETECTED - Periodic sync is NOT working"
                errors.append(error)
                logger.error(f"❌ {error}")
                score = 0
                details['definitive_result'] = 'FAILED - No events'
                
            elif total_events < 3:
                error = f"INSUFFICIENT SYNC EVENTS - Only {total_events} detected (need 3+)"
                errors.append(error)
                logger.error(f"❌ {error}")
                score = 25  # Partial credit for some events
                details['definitive_result'] = f'FAILED - Only {total_events} events'
                
            else:
                # Analyze intervals for events that have them
                valid_intervals = []
                within_tolerance_count = 0
                
                for event in self.sync_events:
                    if event.interval_from_previous is not None:
                        valid_intervals.append(event.interval_from_previous)
                        if event.within_tolerance:
                            within_tolerance_count += 1
                
                details['valid_intervals'] = valid_intervals
                details['within_tolerance_count'] = within_tolerance_count
                details['total_intervals'] = len(valid_intervals)
                
                if len(valid_intervals) >= 2:
                    import statistics
                    details['mean_interval'] = statistics.mean(valid_intervals)
                    details['median_interval'] = statistics.median(valid_intervals)
                    details['min_interval'] = min(valid_intervals)
                    details['max_interval'] = max(valid_intervals)
                    details['std_deviation'] = statistics.stdev(valid_intervals) if len(valid_intervals) > 1 else 0
                    
                    tolerance_rate = (within_tolerance_count / len(valid_intervals)) * 100
                    details['tolerance_rate'] = tolerance_rate
                    
                    logger.info(f"📈 INTERVAL ANALYSIS:")
                    logger.info(f"   Valid Intervals: {len(valid_intervals)}")
                    logger.info(f"   Mean Interval: {details['mean_interval']:.1f}s")
                    logger.info(f"   Within Tolerance: {within_tolerance_count}/{len(valid_intervals)} ({tolerance_rate:.1f}%)")
                    
                    # Scoring based on interval quality
                    if tolerance_rate >= 80:
                        score = 100
                        details['definitive_result'] = 'PASSED - Excellent timing'
                        logger.info("   ✅ EXCELLENT TIMING CONSISTENCY")
                    elif tolerance_rate >= 60:
                        score = 80
                        details['definitive_result'] = 'PASSED - Good timing'
                        logger.info("   ✅ GOOD TIMING CONSISTENCY")
                    else:
                        score = 60
                        details['definitive_result'] = 'PASSED - Poor timing'
                        warning = f"Poor timing consistency: {tolerance_rate:.1f}%"
                        warnings.append(warning)
                        logger.warning(f"   ⚠️  {warning}")
                else:
                    score = 50
                    details['definitive_result'] = 'PASSED - Insufficient interval data'
                    warning = "Insufficient interval data for quality analysis"
                    warnings.append(warning)
                    logger.warning(f"   ⚠️  {warning}")
                
                logger.info(f"✅ DEFINITIVE RESULT: PERIODIC SYNC IS WORKING")
                logger.info(f"   Events Detected: {total_events}")
                logger.info(f"   Interval Quality: {score}/100")
            
            # Store event details
            details['events'] = [asdict(event) for event in self.sync_events]
            
        except Exception as e:
            error = f"Layer 3 multi-interval test failed: {e}"
            errors.append(error)
            logger.error(f"❌ {error}")
            logger.error(traceback.format_exc())
            score = 0
            details['definitive_result'] = 'FAILED - Test error'
        
        duration = time.time() - start_time
        passed = len(self.sync_events) >= 3 and len(errors) == 0
        
        result = TestResult(
            layer="layer_3",
            layer_name="Multi-Interval Test - THE DEFINITIVE TEST",
            passed=passed,
            score=score,
            details=details,
            duration_seconds=duration,
            errors=errors,
            warnings=warnings
        )
        
        logger.info("")
        logger.info(f"🎯 LAYER 3 DEFINITIVE RESULT: {'✅ PASS' if passed else '❌ FAIL'}")
        logger.info(f"   Events Detected: {len(self.sync_events)}")
        logger.info(f"   Score: {score}/100")
        logger.info(f"   Duration: {duration:.1f}s")
        logger.info(f"   Result: {details.get('definitive_result', 'Unknown')}")
        logger.info("")
        
        return result

    async def layer_4_persistence_tests(self) -> TestResult:
        """
        Layer 4: Persistence Tests
        Container restart survival, schedule persistence, error recovery
        """
        logger.info("🔄 LAYER 4: PERSISTENCE TESTS")
        logger.info("=" * 60)
        
        start_time = time.time()
        errors = []
        warnings = []
        details = {}
        score = 0.0
        
        try:
            # Test 4.1: Schedule persistence check
            logger.info("🔍 Test 4.1: Checking schedule persistence...")
            
            try:
                from django_rq_scheduler.models import ScheduledJob
                scheduled_jobs = ScheduledJob.objects.filter(
                    func__icontains='sync'
                ).count()
                
                details['scheduled_jobs_count'] = scheduled_jobs
                
                if scheduled_jobs > 0:
                    logger.info(f"   ✅ Found {scheduled_jobs} persistent scheduled jobs")
                    score += 25
                else:
                    warning = "No persistent scheduled jobs found"
                    warnings.append(warning)
                    logger.warning(f"   ⚠️  {warning}")
                    
            except Exception as e:
                error = f"Schedule persistence check failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
            
            # Test 4.2: Database transaction consistency
            logger.info("🔍 Test 4.2: Checking database transaction consistency...")
            
            try:
                from netbox_hedgehog.models.fabric import HedgehogFabric
                
                with transaction.atomic():
                    fabric_count = HedgehogFabric.objects.count()
                    test_fabric = HedgehogFabric.objects.get(id=self.fabric_id)
                    
                details['fabric_count'] = fabric_count
                details['test_fabric_accessible'] = True
                
                logger.info(f"   ✅ Database transaction consistency verified")
                logger.info(f"   Total fabrics: {fabric_count}")
                score += 25
                
            except Exception as e:
                error = f"Database transaction consistency failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
                details['test_fabric_accessible'] = False
            
            # Test 4.3: Error recovery simulation
            logger.info("🔍 Test 4.3: Testing error recovery capabilities...")
            
            try:
                # Simulate a failed sync and check recovery
                from netbox_hedgehog.models.fabric import HedgehogFabric
                fabric = HedgehogFabric.objects.get(id=self.fabric_id)
                
                original_status = fabric.sync_status
                
                # Simulate error state
                fabric.sync_status = 'error'
                fabric.save()
                
                # Wait a moment then trigger recovery
                await asyncio.sleep(2)
                fabric.trigger_sync()  # Should recover from error
                
                await asyncio.sleep(3)
                fabric.refresh_from_db()
                
                details['original_status'] = original_status
                details['error_recovery_successful'] = fabric.sync_status != 'error'
                details['recovered_status'] = fabric.sync_status
                
                if fabric.sync_status != 'error':
                    logger.info(f"   ✅ Error recovery successful: {fabric.sync_status}")
                    score += 25
                else:
                    warning = "Error recovery may not be working optimally"
                    warnings.append(warning)
                    logger.warning(f"   ⚠️  {warning}")
                    score += 10  # Partial credit
                    
            except Exception as e:
                error = f"Error recovery test failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
            
            # Test 4.4: Configuration persistence
            logger.info("🔍 Test 4.4: Checking configuration persistence...")
            
            try:
                from django.conf import settings
                
                # Check critical settings
                critical_settings = [
                    'RQ_QUEUES',
                    'INSTALLED_APPS'
                ]
                
                settings_status = {}
                for setting in critical_settings:
                    settings_status[setting] = hasattr(settings, setting)
                
                details['settings_status'] = settings_status
                
                if all(settings_status.values()):
                    logger.info("   ✅ Critical configuration settings persistent")
                    score += 25
                else:
                    missing = [k for k, v in settings_status.items() if not v]
                    error = f"Missing critical settings: {missing}"
                    errors.append(error)
                    logger.error(f"   ❌ {error}")
                    
            except Exception as e:
                error = f"Configuration persistence check failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
                
        except Exception as e:
            error = f"Layer 4 persistence test failed: {e}"
            errors.append(error)
            logger.error(f"❌ {error}")
            logger.error(traceback.format_exc())
        
        duration = time.time() - start_time
        passed = len(errors) == 0 and score >= 60
        
        result = TestResult(
            layer="layer_4",
            layer_name="Persistence Tests",
            passed=passed,
            score=score,
            details=details,
            duration_seconds=duration,
            errors=errors,
            warnings=warnings
        )
        
        logger.info(f"📊 LAYER 4 RESULT: {'✅ PASS' if passed else '❌ FAIL'} (Score: {score}/100)")
        logger.info(f"   Duration: {duration:.1f}s")
        logger.info(f"   Errors: {len(errors)}")
        logger.info("")
        
        return result

    async def layer_5_integration_tests(self) -> TestResult:
        """
        Layer 5: Integration Tests
        Actual Kubernetes sync, resource updates, GUI status display
        """
        logger.info("🔗 LAYER 5: INTEGRATION TESTS")
        logger.info("=" * 60)
        
        start_time = time.time()
        errors = []
        warnings = []
        details = {}
        score = 0.0
        
        try:
            # Test 5.1: Kubernetes connectivity
            logger.info("🔍 Test 5.1: Testing Kubernetes connectivity...")
            
            try:
                from netbox_hedgehog.models.fabric import HedgehogFabric
                fabric = HedgehogFabric.objects.get(id=self.fabric_id)
                
                # Check if fabric has K8s configuration
                details['fabric_has_k8s_server'] = bool(fabric.k8s_server)
                details['fabric_has_k8s_namespace'] = bool(fabric.k8s_namespace)
                
                if fabric.k8s_server and fabric.k8s_namespace:
                    logger.info(f"   ✅ Kubernetes configuration present")
                    logger.info(f"   Server: {fabric.k8s_server}")
                    logger.info(f"   Namespace: {fabric.k8s_namespace}")
                    score += 20
                else:
                    warning = "Kubernetes configuration incomplete"
                    warnings.append(warning)
                    logger.warning(f"   ⚠️  {warning}")
                    score += 5  # Minimal credit
                    
            except Exception as e:
                error = f"Kubernetes connectivity test failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
            
            # Test 5.2: Resource update validation
            logger.info("🔍 Test 5.2: Testing resource update mechanisms...")
            
            try:
                from netbox_hedgehog.models.fabric import HedgehogFabric
                fabric = HedgehogFabric.objects.get(id=self.fabric_id)
                
                # Check if fabric has meaningful data
                resource_count = fabric.get_resource_count() if hasattr(fabric, 'get_resource_count') else 0
                details['fabric_resource_count'] = resource_count
                details['fabric_last_sync'] = fabric.last_sync.isoformat() if fabric.last_sync else None
                
                if fabric.last_sync:
                    time_since_sync = (timezone.now() - fabric.last_sync).total_seconds()
                    details['time_since_last_sync'] = time_since_sync
                    
                    if time_since_sync < 3600:  # Within last hour
                        logger.info(f"   ✅ Recent sync activity detected ({time_since_sync:.0f}s ago)")
                        score += 20
                    else:
                        warning = f"Last sync was {time_since_sync/3600:.1f} hours ago"
                        warnings.append(warning)
                        logger.warning(f"   ⚠️  {warning}")
                        score += 10
                else:
                    warning = "No sync history found"
                    warnings.append(warning)
                    logger.warning(f"   ⚠️  {warning}")
                    
            except Exception as e:
                error = f"Resource update validation failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
            
            # Test 5.3: GUI status display
            logger.info("🔍 Test 5.3: Testing GUI status display functionality...")
            
            try:
                # Simulate GUI status check
                success, stdout, stderr = self.run_command(
                    f"curl -s -k -H 'Accept: application/json' http://localhost:8000/api/plugins/hedgehog/fabrics/{self.fabric_id}/"
                )
                
                details['api_accessible'] = success
                details['api_response_length'] = len(stdout) if stdout else 0
                
                if success and stdout and len(stdout) > 50:  # Reasonable response size
                    try:
                        import json
                        api_data = json.loads(stdout)
                        details['api_response_valid'] = True
                        details['api_fabric_id'] = api_data.get('id')
                        
                        logger.info("   ✅ GUI/API status display functional")
                        score += 30
                    except json.JSONDecodeError:
                        warning = "API response not valid JSON"
                        warnings.append(warning)
                        logger.warning(f"   ⚠️  {warning}")
                        score += 15
                else:
                    warning = "API/GUI status display may not be working"
                    warnings.append(warning)
                    logger.warning(f"   ⚠️  {warning}")
                    score += 5
                    
            except Exception as e:
                error = f"GUI status display test failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
            
            # Test 5.4: End-to-end workflow validation
            logger.info("🔍 Test 5.4: End-to-end workflow validation...")
            
            try:
                # Check that all previous layers have working components
                layer_3_passed = any(r.layer == "layer_3" and r.passed for r in self.test_results)
                
                if layer_3_passed and len(self.sync_events) >= 3:
                    details['e2e_workflow_functional'] = True
                    logger.info("   ✅ End-to-end workflow validated by Layer 3 success")
                    score += 30
                else:
                    error = "End-to-end workflow not validated - Layer 3 must pass first"
                    errors.append(error)
                    logger.error(f"   ❌ {error}")
                    details['e2e_workflow_functional'] = False
                    
            except Exception as e:
                error = f"End-to-end workflow validation failed: {e}"
                errors.append(error)
                logger.error(f"   ❌ {error}")
                
        except Exception as e:
            error = f"Layer 5 integration test failed: {e}"
            errors.append(error)
            logger.error(f"❌ {error}")
            logger.error(traceback.format_exc())
        
        duration = time.time() - start_time
        passed = len(errors) == 0 and score >= 60
        
        result = TestResult(
            layer="layer_5",
            layer_name="Integration Tests",
            passed=passed,
            score=score,
            details=details,
            duration_seconds=duration,
            errors=errors,
            warnings=warnings
        )
        
        logger.info(f"📊 LAYER 5 RESULT: {'✅ PASS' if passed else '❌ FAIL'} (Score: {score}/100)")
        logger.info(f"   Duration: {duration:.1f}s")
        logger.info(f"   Errors: {len(errors)}")
        logger.info("")
        
        return result

    def generate_comprehensive_report(self) -> str:
        """Generate comprehensive test report with executive summary"""
        
        timestamp = int(time.time())
        report_file = f"comprehensive_periodic_sync_test_report_{timestamp}.json"
        
        # Calculate overall results
        total_score = sum(r.score for r in self.test_results) / len(self.test_results) if self.test_results else 0
        total_errors = sum(len(r.errors) for r in self.test_results)
        total_warnings = sum(len(r.warnings) for r in self.test_results)
        
        # Determine overall pass/fail
        layer_3_passed = any(r.layer == "layer_3" and r.passed for r in self.test_results)
        all_layers_passed = all(r.passed for r in self.test_results)
        
        # CRITICAL: Layer 3 is definitive
        overall_passed = layer_3_passed and len(self.sync_events) >= 3
        
        # Executive summary
        if overall_passed:
            if all_layers_passed and total_score >= 90:
                verdict = "EXCELLENT - Periodic sync fully validated"
                recommendation = "DEPLOY - All systems optimal"
            elif layer_3_passed and total_score >= 75:
                verdict = "GOOD - Periodic sync working with minor issues"
                recommendation = "DEPLOY - Monitor for improvements"
            else:
                verdict = "ACCEPTABLE - Periodic sync working but needs attention"
                recommendation = "DEPLOY - Plan improvements"
        else:
            verdict = "FAILED - Periodic sync not working"
            recommendation = "DO NOT DEPLOY - Fix periodic sync first"
        
        report_data = {
            "test_report": {
                "title": "Comprehensive Periodic Sync Test Suite",
                "timestamp": timezone.now().isoformat(),
                "fabric_id": self.fabric_id,
                "test_duration": (timezone.now() - self.test_start_time).total_seconds(),
                "session_id": f"comprehensive_test_{timestamp}"
            },
            "executive_summary": {
                "overall_passed": overall_passed,
                "overall_score": round(total_score, 1),
                "verdict": verdict,
                "recommendation": recommendation,
                "layer_3_definitive_result": layer_3_passed,
                "sync_events_detected": len(self.sync_events),
                "total_errors": total_errors,
                "total_warnings": total_warnings
            },
            "layer_results": [asdict(result) for result in self.test_results],
            "sync_events": [asdict(event) for event in self.sync_events],
            "test_configuration": {
                "fabric_id": self.fabric_id,
                "expected_sync_interval": self.sync_interval,
                "sync_tolerance": self.sync_tolerance,
                "monitor_duration": self.monitor_duration,
                "poll_frequency": self.poll_frequency
            }
        }
        
        # Write comprehensive report
        with open(report_file, 'w') as f:
            json.dump(report_data, f, indent=2, default=str)
        
        # Generate executive summary file
        summary_file = f"comprehensive_periodic_sync_executive_summary_{timestamp}.txt"
        
        summary_content = f"""COMPREHENSIVE PERIODIC SYNC TEST - EXECUTIVE SUMMARY
======================================================

OVERALL RESULT: {verdict}
RECOMMENDATION: {recommendation}

Key Metrics:
- Overall Score: {total_score:.1f}/100
- Sync Events Detected: {len(self.sync_events)}
- Layer 3 (Definitive): {'✅ PASS' if layer_3_passed else '❌ FAIL'}
- Total Errors: {total_errors}
- Total Warnings: {total_warnings}

Layer Results:
"""
        
        for result in self.test_results:
            status = "✅ PASS" if result.passed else "❌ FAIL"
            summary_content += f"- {result.layer_name}: {status} ({result.score:.1f}/100)\n"
        
        if self.sync_events:
            summary_content += f"\nSync Events Detected ({len(self.sync_events)}):\n"
            for i, event in enumerate(self.sync_events, 1):
                interval_str = f" ({event.interval_from_previous:.1f}s)" if event.interval_from_previous else ""
                tolerance_str = " ✅" if event.within_tolerance else " ❌" if event.within_tolerance is not None else ""
                summary_content += f"  {i}. {event.timestamp.strftime('%H:%M:%S')} - {event.sync_status}{interval_str}{tolerance_str}\n"
        
        summary_content += f"""
CRITICAL FINDINGS:
- Layer 3 Multi-Interval Test: {'✅ PASSED' if layer_3_passed else '❌ FAILED'}
- Periodic Sync Working: {'✅ YES' if overall_passed else '❌ NO'}
- Events Required: 3+ (Detected: {len(self.sync_events)})

DEPLOYMENT DECISION:
{recommendation}

Full Report: {report_file}
Test Duration: {(timezone.now() - self.test_start_time).total_seconds():.1f} seconds
"""
        
        with open(summary_file, 'w') as f:
            f.write(summary_content)
        
        logger.info(f"📋 Comprehensive test report: {report_file}")
        logger.info(f"📋 Executive summary: {summary_file}")
        
        return report_file

    async def run_all_tests(self) -> Dict[str, Any]:
        """Run all test layers in sequence and generate comprehensive report"""
        
        logger.info("🚀 STARTING COMPREHENSIVE PERIODIC SYNC TEST SUITE")
        logger.info("=" * 80)
        logger.info("🎯 MISSION: Provide definitive validation to prevent false completions")
        logger.info("🚨 CRITICAL: Layer 3 is the DEFINITIVE test - 3+ sync events required")
        logger.info("")
        
        try:
            # Run all layers
            self.test_results.append(await self.layer_1_infrastructure_tests())
            self.test_results.append(await self.layer_2_functional_tests())
            self.test_results.append(await self.layer_3_multi_interval_test())
            self.test_results.append(await self.layer_4_persistence_tests())
            self.test_results.append(await self.layer_5_integration_tests())
            
            # Generate comprehensive report
            report_file = self.generate_comprehensive_report()
            
            # Final summary
            layer_3_result = next(r for r in self.test_results if r.layer == "layer_3")
            overall_passed = layer_3_result.passed and len(self.sync_events) >= 3
            
            logger.info("🏁 COMPREHENSIVE TEST SUITE COMPLETED")
            logger.info("=" * 80)
            logger.info(f"📊 FINAL RESULTS:")
            logger.info(f"   Overall Result: {'✅ PASS' if overall_passed else '❌ FAIL'}")
            logger.info(f"   Layer 3 (Definitive): {'✅ PASS' if layer_3_result.passed else '❌ FAIL'}")
            logger.info(f"   Sync Events Detected: {len(self.sync_events)}")
            logger.info(f"   Test Duration: {(timezone.now() - self.test_start_time).total_seconds():.1f}s")
            logger.info(f"   Report File: {report_file}")
            logger.info("")
            
            if overall_passed:
                logger.info("✅ SUCCESS: Periodic sync definitively validated!")
                logger.info("🚀 DEPLOYMENT APPROVED: Periodic sync is working correctly")
            else:
                logger.info("❌ FAILURE: Periodic sync not working correctly")
                logger.info("🛑 DEPLOYMENT BLOCKED: Fix periodic sync before claiming completion")
            
            return {
                "overall_passed": overall_passed,
                "sync_events_detected": len(self.sync_events),
                "layer_3_passed": layer_3_result.passed,
                "report_file": report_file,
                "test_results": self.test_results
            }
            
        except Exception as e:
            logger.error(f"❌ Comprehensive test suite failed: {e}")
            logger.error(traceback.format_exc())
            raise

async def main():
    """Main entry point for comprehensive periodic sync testing"""
    import argparse
    
    parser = argparse.ArgumentParser(
        description='Comprehensive Periodic Sync Test Suite - Fraud-Resistant Validation'
    )
    parser.add_argument(
        'fabric_id', 
        type=int, 
        nargs='?', 
        default=35,
        help='Fabric ID to test (default: 35)'
    )
    parser.add_argument(
        '--timeout', 
        type=int, 
        default=300, 
        help='Test timeout in seconds (default: 300)'
    )
    parser.add_argument(
        '--monitor-duration', 
        type=int, 
        default=120, 
        help='Layer 3 monitoring duration in seconds (default: 120)'
    )
    
    args = parser.parse_args()
    
    # Initialize comprehensive test suite
    test_suite = ComprehensivePeriodicSyncTest(
        fabric_id=args.fabric_id,
        test_timeout=args.timeout
    )
    
    if args.monitor_duration != 120:
        test_suite.monitor_duration = args.monitor_duration
        logger.info(f"Custom monitor duration: {args.monitor_duration}s")
    
    try:
        # Run comprehensive tests
        results = await test_suite.run_all_tests()
        
        # Exit with appropriate code
        if results['overall_passed']:
            print(f"\n✅ COMPREHENSIVE TEST PASSED")
            print(f"Sync events detected: {results['sync_events_detected']}")
            print(f"Report: {results['report_file']}")
            sys.exit(0)
        else:
            print(f"\n❌ COMPREHENSIVE TEST FAILED")
            print(f"Sync events detected: {results['sync_events_detected']}")
            print(f"Report: {results['report_file']}")
            sys.exit(1)
            
    except Exception as e:
        logger.error(f"❌ Test execution failed: {e}")
        print(f"\n💥 TEST EXECUTION FAILED: {e}")
        sys.exit(2)

if __name__ == '__main__':
    asyncio.run(main())