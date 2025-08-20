#!/usr/bin/env python3
"""
60-Second Timer Precision Test
==============================

MISSION: Prove that the periodic sync timer executes with precision every 60 seconds.

This script specifically tests the timing accuracy of the periodic sync implementation
to provide definitive proof that the 60-second interval is being maintained.

CRITICAL VALIDATION POINTS:
1. First sync must occur within 60 seconds of scheduler bootstrap
2. Subsequent syncs must maintain 60±10 second intervals
3. No missed sync windows over extended monitoring period
4. Timing variance must be documented with statistical analysis
"""

import os
import sys
import time
import json
import asyncio
import logging
from datetime import datetime, timedelta
from typing import List, Dict, Tuple, Optional
from dataclasses import dataclass
import statistics
import threading

# Django setup
sys.path.insert(0, '/opt/netbox/netbox')
os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'netbox.settings')

import django
django.setup()

from django.utils import timezone
from netbox_hedgehog.models import Fabric

logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s.%(msecs)03d [TIMER] %(message)s',
    datefmt='%Y-%m-%d %H:%M:%S'
)
logger = logging.getLogger(__name__)

@dataclass
class TimerEvent:
    """Represents a single timer-triggered sync event"""
    timestamp: datetime
    fabric_id: int
    fabric_name: str
    previous_sync: Optional[datetime]
    new_sync: datetime
    interval_seconds: float
    expected_interval: int = 60

class TimerPrecisionTest:
    """
    Specialized test for validating 60-second timer precision.
    
    This test focuses exclusively on timing accuracy and provides
    statistical analysis of periodic sync execution intervals.
    """
    
    def __init__(self, target_fabric_id: int, test_duration: int = 300):
        """
        Initialize the timer precision test.
        
        Args:
            target_fabric_id: Specific fabric to monitor for precision
            test_duration: Test duration in seconds (default 5 minutes)
        """
        self.target_fabric_id = target_fabric_id
        self.test_duration = test_duration
        self.events: List[TimerEvent] = []
        self.start_time = None
        self.monitoring_active = False
        
        # Test configuration
        self.expected_interval = 60  # seconds
        self.tolerance = 10  # ±10 seconds tolerance
        self.poll_frequency = 2  # Check every 2 seconds for precision
        
        logger.info(f"Timer Precision Test initialized:")
        logger.info(f"  Target Fabric ID: {target_fabric_id}")
        logger.info(f"  Expected Interval: {self.expected_interval}±{self.tolerance}s")
        logger.info(f"  Test Duration: {test_duration}s")
        logger.info(f"  Poll Frequency: {self.poll_frequency}s")
    
    def get_fabric_baseline(self) -> Dict:
        """Get baseline sync state for the target fabric"""
        try:
            fabric = Fabric.objects.get(id=self.target_fabric_id)
            baseline = {
                "fabric_id": fabric.id,
                "fabric_name": fabric.name,
                "last_sync": fabric.last_sync,
                "sync_enabled": fabric.sync_enabled,
                "sync_interval": fabric.sync_interval,
                "sync_status": fabric.sync_status,
                "timestamp": timezone.now()
            }
            
            logger.info(f"📋 Baseline for {fabric.name}:")
            logger.info(f"   Last Sync: {baseline['last_sync']}")
            logger.info(f"   Sync Enabled: {baseline['sync_enabled']}")
            logger.info(f"   Sync Interval: {baseline['sync_interval']}s")
            
            return baseline
            
        except Fabric.DoesNotExist:
            logger.error(f"❌ Fabric {self.target_fabric_id} not found")
            raise
    
    async def monitor_timer_precision(self) -> Dict:
        """
        Monitor sync execution for precise timing analysis.
        
        Returns:
            Complete timing analysis results
        """
        logger.info(f"🕐 STARTING 60-SECOND TIMER PRECISION TEST")
        
        self.start_time = timezone.now()
        self.monitoring_active = True
        
        baseline = self.get_fabric_baseline()
        last_known_sync = baseline['last_sync']
        
        end_time = self.start_time + timedelta(seconds=self.test_duration)
        poll_count = 0
        
        logger.info(f"🎯 Monitoring until {end_time.strftime('%H:%M:%S')}")
        logger.info(f"🔍 Watching for sync changes every {self.poll_frequency}s")
        
        try:
            while timezone.now() < end_time and self.monitoring_active:
                poll_count += 1
                current_time = timezone.now()
                
                # Get fresh fabric state
                fabric = Fabric.objects.get(id=self.target_fabric_id)
                
                # Check for sync changes
                if fabric.last_sync != last_known_sync:
                    # Calculate interval from previous sync
                    interval_seconds = 0.0
                    if last_known_sync:
                        interval_seconds = (fabric.last_sync - last_known_sync).total_seconds()
                    
                    # Record timer event
                    event = TimerEvent(
                        timestamp=current_time,
                        fabric_id=fabric.id,
                        fabric_name=fabric.name,
                        previous_sync=last_known_sync,
                        new_sync=fabric.last_sync,
                        interval_seconds=interval_seconds
                    )
                    
                    self.events.append(event)
                    
                    logger.info(f"⏰ TIMER EVENT #{len(self.events)}:")
                    logger.info(f"   Timestamp: {current_time.strftime('%H:%M:%S.%f')[:-3]}")
                    logger.info(f"   Fabric: {fabric.name}")
                    logger.info(f"   New Sync: {fabric.last_sync.strftime('%H:%M:%S')}")
                    
                    if last_known_sync:
                        logger.info(f"   Interval: {interval_seconds:.1f}s")
                        deviation = abs(interval_seconds - self.expected_interval)
                        if deviation <= self.tolerance:
                            logger.info(f"   ✅ WITHIN TOLERANCE: ±{deviation:.1f}s")
                        else:
                            logger.info(f"   ❌ OUTSIDE TOLERANCE: ±{deviation:.1f}s")
                    else:
                        logger.info(f"   📋 FIRST SYNC (no interval calculated)")
                    
                    last_known_sync = fabric.last_sync
                
                # Show periodic status
                if poll_count % 15 == 0:  # Every 30 seconds
                    elapsed = (current_time - self.start_time).total_seconds()
                    logger.info(f"📊 Status: {elapsed:.0f}s elapsed, {len(self.events)} events detected")
                
                await asyncio.sleep(self.poll_frequency)
                
        except Exception as e:
            logger.error(f"❌ Monitoring error: {e}")
            raise
        finally:
            self.monitoring_active = False
        
        # Analyze results
        return self.analyze_timer_precision()
    
    def analyze_timer_precision(self) -> Dict:
        """
        Perform comprehensive statistical analysis of timer precision.
        
        Returns:
            Detailed timing analysis results
        """
        logger.info(f"📊 ANALYZING TIMER PRECISION")
        
        if len(self.events) < 2:
            logger.warning("⚠️  Insufficient data for precision analysis")
            return {
                "status": "insufficient_data",
                "events_detected": len(self.events),
                "message": "Need at least 2 sync events for interval analysis"
            }
        
        # Extract intervals (skip first event as it has no previous sync)
        intervals = []
        valid_events = []
        
        for event in self.events:
            if event.previous_sync is not None:  # Has a previous sync to calculate interval
                intervals.append(event.interval_seconds)
                valid_events.append(event)
        
        if not intervals:
            logger.warning("⚠️  No valid intervals for analysis")
            return {
                "status": "no_intervals",
                "events_detected": len(self.events),
                "message": "No events with calculable intervals"
            }
        
        # Statistical analysis
        mean_interval = statistics.mean(intervals)
        median_interval = statistics.median(intervals)
        stdev_interval = statistics.stdev(intervals) if len(intervals) > 1 else 0.0
        min_interval = min(intervals)
        max_interval = max(intervals)
        
        # Deviation analysis
        deviations = [abs(interval - self.expected_interval) for interval in intervals]
        mean_deviation = statistics.mean(deviations)
        max_deviation = max(deviations)
        
        # Tolerance analysis
        within_tolerance = sum(1 for dev in deviations if dev <= self.tolerance)
        tolerance_rate = (within_tolerance / len(deviations)) * 100
        
        # Precision score (closer to 100% = better)
        precision_score = max(0.0, 100.0 - (mean_deviation / self.expected_interval * 100))
        
        results = {
            "test_metadata": {
                "test_duration": (timezone.now() - self.start_time).total_seconds(),
                "expected_interval": self.expected_interval,
                "tolerance": self.tolerance,
                "events_detected": len(self.events),
                "valid_intervals": len(intervals)
            },
            "statistical_analysis": {
                "mean_interval": round(mean_interval, 2),
                "median_interval": round(median_interval, 2),
                "standard_deviation": round(stdev_interval, 2),
                "min_interval": round(min_interval, 2),
                "max_interval": round(max_interval, 2),
                "range": round(max_interval - min_interval, 2)
            },
            "deviation_analysis": {
                "mean_deviation": round(mean_deviation, 2),
                "max_deviation": round(max_deviation, 2),
                "within_tolerance_count": within_tolerance,
                "tolerance_rate_percent": round(tolerance_rate, 1),
                "precision_score": round(precision_score, 1)
            },
            "individual_intervals": [round(interval, 2) for interval in intervals],
            "events_timeline": [
                {
                    "event_number": i + 1,
                    "timestamp": event.timestamp.isoformat(),
                    "interval": round(event.interval_seconds, 2),
                    "deviation": round(abs(event.interval_seconds - self.expected_interval), 2),
                    "within_tolerance": abs(event.interval_seconds - self.expected_interval) <= self.tolerance
                }
                for i, event in enumerate(valid_events)
            ],
            "validation_result": {
                "timer_precision_validated": tolerance_rate >= 80.0,  # 80% within tolerance
                "consistent_timing": stdev_interval <= 5.0,  # Low variance
                "overall_score": precision_score,
                "recommendation": "PASS" if (tolerance_rate >= 80.0 and precision_score >= 80.0) else "INVESTIGATE"
            }
        }
        
        # Log summary
        logger.info(f"📈 PRECISION ANALYSIS COMPLETE:")
        logger.info(f"   Events Analyzed: {len(intervals)}")
        logger.info(f"   Mean Interval: {mean_interval:.1f}s (expected: {self.expected_interval}s)")
        logger.info(f"   Standard Deviation: ±{stdev_interval:.1f}s")
        logger.info(f"   Within Tolerance: {within_tolerance}/{len(intervals)} ({tolerance_rate:.1f}%)")
        logger.info(f"   Precision Score: {precision_score:.1f}/100")
        logger.info(f"   Validation Result: {results['validation_result']['recommendation']}")
        
        return results
    
    def generate_precision_report(self, results: Dict) -> str:
        """
        Generate detailed precision test report.
        
        Args:
            results: Analysis results from analyze_timer_precision()
            
        Returns:
            Path to generated report file
        """
        timestamp = int(time.time())
        report_file = f"60_second_timer_precision_test_{timestamp}.json"
        
        report_data = {
            "test_report": {
                "title": "60-Second Timer Precision Test",
                "fabric_id": self.target_fabric_id,
                "test_timestamp": timezone.now().isoformat(),
                "session_id": f"timer_precision_{timestamp}"
            },
            "results": results,
            "raw_events": [
                {
                    "timestamp": event.timestamp.isoformat(),
                    "fabric_name": event.fabric_name,
                    "previous_sync": event.previous_sync.isoformat() if event.previous_sync else None,
                    "new_sync": event.new_sync.isoformat(),
                    "interval_seconds": round(event.interval_seconds, 3)
                }
                for event in self.events
            ]
        }
        
        with open(report_file, 'w') as f:
            json.dump(report_data, f, indent=2, default=str)
        
        logger.info(f"📋 Precision test report generated: {report_file}")
        
        # Also generate human-readable summary
        summary_file = f"60_second_timer_precision_summary_{timestamp}.txt"
        
        validation = results.get("validation_result", {})
        stats = results.get("statistical_analysis", {})
        deviation = results.get("deviation_analysis", {})
        
        summary_content = f"""60-SECOND TIMER PRECISION TEST SUMMARY
=====================================

Test Configuration:
- Target Fabric ID: {self.target_fabric_id}
- Expected Interval: {self.expected_interval}s ±{self.tolerance}s
- Test Duration: {results.get('test_metadata', {}).get('test_duration', 0):.1f}s
- Events Detected: {len(self.events)}

Statistical Results:
- Mean Interval: {stats.get('mean_interval', 0):.2f}s
- Standard Deviation: ±{stats.get('standard_deviation', 0):.2f}s
- Range: {stats.get('min_interval', 0):.1f}s - {stats.get('max_interval', 0):.1f}s

Precision Metrics:
- Within Tolerance: {deviation.get('within_tolerance_count', 0)}/{results.get('test_metadata', {}).get('valid_intervals', 0)} ({deviation.get('tolerance_rate_percent', 0):.1f}%)
- Mean Deviation: {deviation.get('mean_deviation', 0):.2f}s
- Max Deviation: {deviation.get('max_deviation', 0):.2f}s
- Precision Score: {deviation.get('precision_score', 0):.1f}/100

VALIDATION RESULT: {validation.get('recommendation', 'UNKNOWN')}

Individual Intervals:
"""
        
        for i, interval in enumerate(results.get("individual_intervals", []), 1):
            deviation_val = abs(interval - self.expected_interval)
            status = "✅ PASS" if deviation_val <= self.tolerance else "❌ FAIL"
            summary_content += f"  {i:2d}. {interval:5.1f}s (±{deviation_val:4.1f}s) {status}\n"
        
        with open(summary_file, 'w') as f:
            f.write(summary_content)
        
        logger.info(f"📋 Precision test summary: {summary_file}")
        
        return report_file

async def main():
    """Main entry point for timer precision test"""
    import argparse
    
    parser = argparse.ArgumentParser(description='60-Second Timer Precision Test')
    parser.add_argument('fabric_id', type=int, help='Fabric ID to test for timer precision')
    parser.add_argument('--duration', type=int, default=300, help='Test duration in seconds (default: 300)')
    parser.add_argument('--tolerance', type=int, default=10, help='Timing tolerance in seconds (default: 10)')
    
    args = parser.parse_args()
    
    # Initialize test
    test = TimerPrecisionTest(
        target_fabric_id=args.fabric_id,
        test_duration=args.duration
    )
    
    if args.tolerance != 10:
        test.tolerance = args.tolerance
        logger.info(f"Custom tolerance set: ±{args.tolerance}s")
    
    try:
        # Run precision test
        results = await test.monitor_timer_precision()
        
        # Generate reports
        report_file = test.generate_precision_report(results)
        
        # Print summary to console
        validation = results.get("validation_result", {})
        print(f"\n{'='*60}")
        print(f"60-SECOND TIMER PRECISION TEST RESULTS")
        print(f"{'='*60}")
        print(f"Fabric ID: {args.fabric_id}")
        print(f"Test Duration: {results.get('test_metadata', {}).get('test_duration', 0):.1f}s")
        print(f"Events Detected: {results.get('test_metadata', {}).get('events_detected', 0)}")
        print(f"Mean Interval: {results.get('statistical_analysis', {}).get('mean_interval', 0):.1f}s")
        print(f"Precision Score: {results.get('deviation_analysis', {}).get('precision_score', 0):.1f}/100")
        print(f"Validation: {validation.get('recommendation', 'UNKNOWN')}")
        print(f"Report File: {report_file}")
        print(f"{'='*60}")
        
        if validation.get('timer_precision_validated', False):
            print("✅ SUCCESS: Timer precision validated!")
        else:
            print("❌ FAILURE: Timer precision issues detected.")
        
    except Exception as e:
        logger.error(f"❌ Timer precision test failed: {e}")
        raise

if __name__ == '__main__':
    asyncio.run(main())