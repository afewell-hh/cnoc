#!/usr/bin/env python3
"""
Direct Sync API Tester
Bypasses authentication and directly calls sync endpoints
Date: August 11, 2025
"""

import requests
import json
import time
import subprocess
from datetime import datetime
import logging

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

class DirectSyncAPITester:
    def __init__(self):
        self.netbox_url = "http://localhost:8000"
        self.fabric_id = 35
        self.session = requests.Session()
        
        # Disable CSRF and session authentication for direct testing
        self.session.headers.update({
            'User-Agent': 'Direct-Sync-Tester/1.0',
            'Accept': 'application/json, text/html, */*',
            'X-Requested-With': 'XMLHttpRequest'
        })
        
        self.results = {
            "test_start": datetime.now().isoformat(),
            "sync_attempts": [],
            "javascript_simulation": {},
            "error_capture": {},
            "evidence": {}
        }
        
    def get_fabric_page_context(self):
        """Get fabric page context without authentication"""
        logger.info("📄 Getting fabric page context...")
        
        try:
            # Try to access page directly
            response = self.session.get(f"{self.netbox_url}/plugins/hedgehog/fabrics/{self.fabric_id}/")
            
            if response.status_code == 200:
                content = response.text
                
                # Extract any CSRF tokens or session data that might be available
                csrf_match = re.search(r'name="csrfmiddlewaretoken" value="([^"]+)"', content)
                if csrf_match:
                    self.session.headers['X-CSRFToken'] = csrf_match.group(1)
                    
                # Extract any JavaScript configuration
                js_config_match = re.search(r'window\.fabric_config\s*=\s*({[^}]+})', content)
                if js_config_match:
                    try:
                        js_config = json.loads(js_config_match.group(1))
                        self.results["javascript_simulation"]["config"] = js_config
                    except:
                        pass
                        
                self.results["javascript_simulation"]["page_accessible"] = True
                return True
            else:
                logger.warning(f"⚠️ Fabric page returned {response.status_code}")
                self.results["javascript_simulation"]["page_accessible"] = False
                return False
                
        except Exception as e:
            logger.error(f"❌ Failed to get fabric page context: {e}")
            return False
            
    def simulate_triggerSync_function(self):
        """Simulate the triggerSync(35) JavaScript function"""
        logger.info("⚡ Simulating triggerSync(35) function...")
        
        # Based on typical GitOps sync patterns, try common endpoints
        sync_attempts = []
        
        endpoints_to_try = [
            # Direct sync endpoint
            {
                "name": "triggerSync_direct",
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/sync/",
                "method": "POST",
                "data": {"action": "sync"}
            },
            # Git sync specific
            {
                "name": "triggerSync_git",
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/git-sync/",
                "method": "POST",
                "data": {"sync_type": "git"}
            },
            # AJAX sync call
            {
                "name": "triggerSync_ajax",
                "url": f"/plugins/hedgehog/api/fabrics/{self.fabric_id}/sync/",
                "method": "POST",
                "data": {"fabric_id": self.fabric_id}
            },
            # RESTful API
            {
                "name": "triggerSync_api",
                "url": f"/api/plugins/hedgehog/fabrics/{self.fabric_id}/actions/sync/",
                "method": "POST",
                "data": {}
            }
        ]
        
        for attempt in endpoints_to_try:
            logger.info(f"🔍 Testing: {attempt['name']} -> {attempt['url']}")
            
            full_url = f"{self.netbox_url}{attempt['url']}"
            
            try:
                start_time = time.time()
                
                if attempt["method"] == "POST":
                    response = self.session.post(full_url, json=attempt["data"], timeout=30)
                else:
                    response = self.session.get(full_url, timeout=30)
                    
                duration = time.time() - start_time
                
                result = {
                    "name": attempt["name"],
                    "url": attempt["url"],
                    "method": attempt["method"],
                    "status_code": response.status_code,
                    "response_time": duration,
                    "response_size": len(response.text),
                    "content_type": response.headers.get("content-type", ""),
                    "timestamp": datetime.now().isoformat()
                }
                
                # Capture response content for analysis
                if response.status_code == 200:
                    result["response_preview"] = response.text[:1000]
                    result["success"] = True
                    logger.info(f"✅ {attempt['name']} succeeded: {response.status_code}")
                elif response.status_code in [400, 401, 403, 404, 405]:
                    result["error_content"] = response.text[:1000]
                    result["success"] = False
                    logger.warning(f"⚠️ {attempt['name']} failed: {response.status_code}")
                elif response.status_code >= 500:
                    result["error_content"] = response.text[:1000]
                    result["success"] = False
                    result["server_error"] = True
                    logger.error(f"❌ {attempt['name']} server error: {response.status_code}")
                    
                sync_attempts.append(result)
                
                # If we get a successful response, try to extract more details
                if response.status_code == 200:
                    self.analyze_sync_response(response, attempt["name"])
                    
            except requests.exceptions.Timeout:
                sync_attempts.append({
                    "name": attempt["name"],
                    "url": attempt["url"],
                    "error": "timeout",
                    "success": False
                })
                logger.warning(f"⏰ {attempt['name']} timed out")
                
            except Exception as e:
                sync_attempts.append({
                    "name": attempt["name"],
                    "url": attempt["url"],
                    "error": str(e),
                    "success": False
                })
                logger.error(f"❌ {attempt['name']} failed: {e}")
                
        self.results["sync_attempts"] = sync_attempts
        
        # Summary
        successful_attempts = [a for a in sync_attempts if a.get("success")]
        failed_attempts = [a for a in sync_attempts if not a.get("success")]
        
        logger.info(f"📊 Sync simulation complete: {len(successful_attempts)} successful, {len(failed_attempts)} failed")
        
        return len(successful_attempts) > 0
        
    def simulate_syncFromFabric_function(self):
        """Simulate the syncFromFabric(35) JavaScript function"""
        logger.info("⚡ Simulating syncFromFabric(35) function...")
        
        fabric_sync_attempts = []
        
        endpoints_to_try = [
            {
                "name": "syncFromFabric_direct",
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/fabric-sync/",
                "method": "POST",
                "data": {"sync_type": "fabric", "fabric_id": self.fabric_id}
            },
            {
                "name": "syncFromFabric_k8s",
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/k8s-sync/",
                "method": "POST",
                "data": {"action": "sync_from_fabric"}
            },
            {
                "name": "syncFromFabric_apply",
                "url": f"/plugins/hedgehog/fabrics/{self.fabric_id}/apply/",
                "method": "POST",
                "data": {"operation": "sync"}
            }
        ]
        
        for attempt in endpoints_to_try:
            logger.info(f"🔍 Testing: {attempt['name']} -> {attempt['url']}")
            
            full_url = f"{self.netbox_url}{attempt['url']}"
            
            try:
                start_time = time.time()
                response = self.session.post(full_url, json=attempt["data"], timeout=30)
                duration = time.time() - start_time
                
                result = {
                    "name": attempt["name"],
                    "url": attempt["url"],
                    "status_code": response.status_code,
                    "response_time": duration,
                    "response_size": len(response.text),
                    "timestamp": datetime.now().isoformat()
                }
                
                if response.status_code == 200:
                    result["response_preview"] = response.text[:1000]
                    result["success"] = True
                    logger.info(f"✅ {attempt['name']} succeeded")
                else:
                    result["error_content"] = response.text[:1000]
                    result["success"] = False
                    logger.warning(f"⚠️ {attempt['name']} failed: {response.status_code}")
                    
                fabric_sync_attempts.append(result)
                
            except Exception as e:
                fabric_sync_attempts.append({
                    "name": attempt["name"],
                    "url": attempt["url"],
                    "error": str(e),
                    "success": False
                })
                logger.error(f"❌ {attempt['name']} failed: {e}")
                
        self.results["sync_attempts"].extend(fabric_sync_attempts)
        return any(a.get("success") for a in fabric_sync_attempts)
        
    def analyze_sync_response(self, response, attempt_name):
        """Analyze a successful sync response"""
        logger.info(f"🔬 Analyzing response from {attempt_name}...")
        
        content = response.text
        analysis = {
            "attempt_name": attempt_name,
            "content_type": response.headers.get("content-type", ""),
            "is_json": "application/json" in response.headers.get("content-type", ""),
            "is_html": "text/html" in response.headers.get("content-type", ""),
            "contains_error": "error" in content.lower(),
            "contains_success": "success" in content.lower(),
            "contains_sync": "sync" in content.lower(),
            "response_length": len(content)
        }
        
        # If JSON, try to parse
        if analysis["is_json"]:
            try:
                json_data = response.json()
                analysis["json_structure"] = {
                    "keys": list(json_data.keys()) if isinstance(json_data, dict) else "not_dict",
                    "has_status": "status" in json_data if isinstance(json_data, dict) else False,
                    "has_message": "message" in json_data if isinstance(json_data, dict) else False,
                    "has_error": "error" in json_data if isinstance(json_data, dict) else False
                }
                
                # Extract key information
                if isinstance(json_data, dict):
                    if "error" in json_data:
                        analysis["extracted_error"] = json_data["error"]
                    if "message" in json_data:
                        analysis["extracted_message"] = json_data["message"]
                    if "status" in json_data:
                        analysis["extracted_status"] = json_data["status"]
                        
            except:
                analysis["json_parse_error"] = True
                
        # If HTML, extract key elements
        if analysis["is_html"]:
            import re
            
            # Look for error messages
            error_matches = re.findall(r'<[^>]*class="[^"]*(?:error|alert|danger)[^"]*"[^>]*>(.*?)</', content, re.DOTALL)
            if error_matches:
                analysis["html_errors"] = [re.sub(r'<[^>]+>', '', error).strip() for error in error_matches]
                
            # Look for success messages
            success_matches = re.findall(r'<[^>]*class="[^"]*(?:success|alert-success)[^"]*"[^>]*>(.*?)</', content, re.DOTALL)
            if success_matches:
                analysis["html_success"] = [re.sub(r'<[^>]+>', '', success).strip() for success in success_matches]
                
        self.results["error_capture"][attempt_name] = analysis
        
    def capture_system_state(self):
        """Capture current system state"""
        logger.info("🖥️ Capturing system state...")
        
        state = {
            "timestamp": datetime.now().isoformat(),
            "processes": {},
            "network": {},
            "logs": {}
        }
        
        # Check for NetBox processes
        try:
            result = subprocess.run(["ps", "aux"], capture_output=True, text=True, timeout=5)
            netbox_processes = [line for line in result.stdout.split('\n') if 'netbox' in line.lower() or 'django' in line.lower()]
            state["processes"]["netbox_related"] = netbox_processes
        except:
            state["processes"]["check_failed"] = True
            
        # Check network connections on port 8000
        try:
            result = subprocess.run(["netstat", "-tlnp"], capture_output=True, text=True, timeout=5)
            port_listeners = [line for line in result.stdout.split('\n') if ':8000' in line]
            state["network"]["port_8000"] = port_listeners
        except:
            state["network"]["check_failed"] = True
            
        # Try to get container logs if available
        try:
            result = subprocess.run(["sudo", "docker", "logs", "--tail", "20", "netbox"], capture_output=True, text=True, timeout=10)
            if result.returncode == 0:
                state["logs"]["netbox_container"] = result.stdout
        except:
            state["logs"]["container_check"] = "not_available"
            
        self.results["evidence"]["system_state"] = state
        
    def generate_final_report(self):
        """Generate comprehensive final report"""
        logger.info("📋 Generating final report...")
        
        self.results["test_end"] = datetime.now().isoformat()
        
        # Analyze all attempts
        all_attempts = self.results["sync_attempts"]
        successful_attempts = [a for a in all_attempts if a.get("success")]
        failed_attempts = [a for a in all_attempts if not a.get("success")]
        server_error_attempts = [a for a in all_attempts if a.get("server_error")]
        
        summary = {
            "total_attempts": len(all_attempts),
            "successful_attempts": len(successful_attempts),
            "failed_attempts": len(failed_attempts),
            "server_errors": len(server_error_attempts),
            "success_rate": f"{len(successful_attempts)/len(all_attempts)*100:.1f}%" if all_attempts else "0%"
        }
        
        # Extract key findings
        findings = []
        
        if successful_attempts:
            findings.append(f"✅ {len(successful_attempts)} sync endpoints are functional")
            for attempt in successful_attempts:
                findings.append(f"   • {attempt['name']}: {attempt['url']} (HTTP {attempt['status_code']})")
                
        if server_error_attempts:
            findings.append(f"❌ {len(server_error_attempts)} endpoints returned server errors")
            for attempt in server_error_attempts:
                findings.append(f"   • {attempt['name']}: HTTP {attempt['status_code']}")
                
        # Extract specific error messages
        error_messages = []
        for attempt_name, analysis in self.results["error_capture"].items():
            if analysis.get("extracted_error"):
                error_messages.append(f"{attempt_name}: {analysis['extracted_error']}")
            elif analysis.get("html_errors"):
                for error in analysis["html_errors"]:
                    error_messages.append(f"{attempt_name}: {error}")
                    
        # Determine root cause
        if len(successful_attempts) > 0:
            root_cause = "Sync endpoints are accessible and functional"
        elif len(server_error_attempts) > 0:
            root_cause = "Server-side errors preventing sync execution"
        elif len(failed_attempts) == len(all_attempts):
            root_cause = "All sync endpoints returned client errors (likely authentication/authorization)"
        else:
            root_cause = "Mixed results - some endpoints may be functional"
            
        self.results["summary"] = summary
        self.results["findings"] = findings
        self.results["error_messages"] = error_messages
        self.results["root_cause"] = root_cause
        
        # Save report
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        report_path = f"direct_sync_api_test_report_{timestamp}.json"
        
        with open(report_path, 'w') as f:
            json.dump(self.results, f, indent=2)
            
        logger.info(f"✅ Final report saved: {report_path}")
        return self.results
        
    def run_complete_test(self):
        """Run the complete direct API test"""
        logger.info("🚀 Starting Direct Sync API Test")
        logger.info("=" * 50)
        
        try:
            # Get context
            self.get_fabric_page_context()
            
            # Test triggerSync function
            trigger_success = self.simulate_triggerSync_function()
            
            # Test syncFromFabric function  
            fabric_success = self.simulate_syncFromFabric_function()
            
            # Capture system state
            self.capture_system_state()
            
            # Generate report
            return self.generate_final_report()
            
        except Exception as e:
            logger.error(f"❌ Test failed: {e}")
            self.results["fatal_error"] = str(e)
            return self.generate_final_report()

def main():
    """Main execution"""
    import re  # Import here to avoid issues
    
    tester = DirectSyncAPITester()
    results = tester.run_complete_test()
    
    print("\n" + "=" * 50)
    print("🎯 DIRECT SYNC API TEST RESULTS")
    print("=" * 50)
    
    summary = results.get("summary", {})
    root_cause = results.get("root_cause", "Unknown")
    findings = results.get("findings", [])
    error_messages = results.get("error_messages", [])
    
    print(f"📊 Total Attempts: {summary.get('total_attempts', 0)}")
    print(f"✅ Successful: {summary.get('successful_attempts', 0)}")
    print(f"❌ Failed: {summary.get('failed_attempts', 0)}")
    print(f"🔥 Server Errors: {summary.get('server_errors', 0)}")
    print(f"📈 Success Rate: {summary.get('success_rate', '0%')}")
    
    print(f"\n🔍 ROOT CAUSE:")
    print(f"   {root_cause}")
    
    if findings:
        print(f"\n📋 KEY FINDINGS:")
        for finding in findings:
            print(f"   {finding}")
            
    if error_messages:
        print(f"\n❌ ERROR MESSAGES CAPTURED:")
        for msg in error_messages[:5]:  # Limit to first 5
            print(f"   • {msg}")
            
    return results

if __name__ == "__main__":
    main()