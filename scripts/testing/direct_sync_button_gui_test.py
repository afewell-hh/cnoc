#!/usr/bin/env python3
"""
Direct GUI Sync Button Testing Framework
Production Validation Agent - Interactive Sync Testing
Date: August 11, 2025

This framework simulates actual user clicking of the sync button
and captures all error messages, network requests, and backend processes.
"""

import json
import time
import threading
import subprocess
import requests
from datetime import datetime
from pathlib import Path
from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
from selenium.webdriver.chrome.options import Options
from selenium.common.exceptions import TimeoutException, WebDriverException
import logging

# Configure logging
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

class DirectSyncButtonTester:
    def __init__(self):
        self.netbox_url = "http://localhost:8000"
        self.fabric_id = 35
        self.fabric_url = f"{self.netbox_url}/plugins/hedgehog/fabrics/{self.fabric_id}/"
        self.driver = None
        self.results = {
            "test_start": datetime.now().isoformat(),
            "authentication": {},
            "gui_elements": {},
            "sync_execution": {},
            "error_messages": {},
            "network_requests": {},
            "backend_logs": {},
            "screenshots": []
        }
        
    def setup_browser(self):
        """Setup Chrome browser with monitoring capabilities"""
        logger.info("🌐 Setting up Chrome browser...")
        
        chrome_options = Options()
        chrome_options.add_argument("--headless=false")  # Run visible for debugging
        chrome_options.add_argument("--disable-web-security")
        chrome_options.add_argument("--disable-features=VizDisplayCompositor")
        chrome_options.add_argument("--window-size=1920,1080")
        chrome_options.add_argument("--no-sandbox")
        
        # Enable network logging
        chrome_options.add_argument("--enable-logging")
        chrome_options.add_argument("--log-level=0")
        chrome_options.add_experimental_option("useAutomationExtension", False)
        chrome_options.add_experimental_option("excludeSwitches", ["enable-automation"])
        
        # Enable performance logging to capture network requests
        chrome_options.set_capability('goog:loggingPrefs', {
            'performance': 'ALL',
            'browser': 'ALL',
            'driver': 'ALL'
        })
        
        try:
            self.driver = webdriver.Chrome(options=chrome_options)
            self.driver.implicitly_wait(10)
            logger.info("✅ Chrome browser initialized successfully")
            return True
        except Exception as e:
            logger.error(f"❌ Failed to initialize Chrome: {e}")
            # Fallback to headless mode
            chrome_options.add_argument("--headless")
            try:
                self.driver = webdriver.Chrome(options=chrome_options)
                logger.info("✅ Chrome browser initialized in headless mode")
                return True
            except Exception as e2:
                logger.error(f"❌ Complete browser setup failure: {e2}")
                return False
                
    def authenticate_to_netbox(self):
        """Authenticate to NetBox using available credentials"""
        logger.info("🔐 Authenticating to NetBox...")
        
        try:
            # Navigate to NetBox login page
            login_url = f"{self.netbox_url}/login/"
            self.driver.get(login_url)
            
            # Take screenshot of login page
            screenshot_path = f"login_page_{int(time.time())}.png"
            self.driver.save_screenshot(screenshot_path)
            self.results["screenshots"].append(screenshot_path)
            
            # Check if already logged in
            if "logout" in self.driver.page_source.lower():
                logger.info("✅ Already authenticated to NetBox")
                self.results["authentication"]["status"] = "already_logged_in"
                return True
                
            # Look for login form
            login_form = self.driver.find_element(By.TAG_NAME, "form")
            if not login_form:
                logger.error("❌ Login form not found")
                self.results["authentication"]["error"] = "login_form_not_found"
                return False
                
            # Try default credentials
            credentials = [
                ("admin", "admin"),
                ("netbox", "netbox"),
                ("admin", "password"),
                ("root", "admin")
            ]
            
            for username, password in credentials:
                try:
                    # Clear any existing values
                    username_field = self.driver.find_element(By.NAME, "username")
                    password_field = self.driver.find_element(By.NAME, "password")
                    
                    username_field.clear()
                    password_field.clear()
                    
                    username_field.send_keys(username)
                    password_field.send_keys(password)
                    
                    # Submit form
                    submit_button = self.driver.find_element(By.CSS_SELECTOR, "button[type='submit'], input[type='submit']")
                    submit_button.click()
                    
                    time.sleep(2)  # Wait for response
                    
                    # Check if login successful
                    if "logout" in self.driver.page_source.lower() or "dashboard" in self.driver.current_url:
                        logger.info(f"✅ Successfully logged in with {username}/{password}")
                        self.results["authentication"]["status"] = "success"
                        self.results["authentication"]["credentials"] = f"{username}/*****"
                        return True
                        
                except Exception as e:
                    logger.warning(f"⚠️ Failed login attempt {username}/{password}: {e}")
                    continue
                    
            # If all credentials failed, try to find alternative auth methods
            logger.error("❌ All login attempts failed")
            self.results["authentication"]["status"] = "failed"
            self.results["authentication"]["error"] = "all_credentials_failed"
            return False
            
        except Exception as e:
            logger.error(f"❌ Authentication error: {e}")
            self.results["authentication"]["error"] = str(e)
            return False
            
    def navigate_to_fabric_page(self):
        """Navigate to the specific fabric detail page"""
        logger.info(f"🗺️ Navigating to fabric page: {self.fabric_url}")
        
        try:
            self.driver.get(self.fabric_url)
            time.sleep(3)  # Wait for page load
            
            # Take screenshot of fabric page
            screenshot_path = f"fabric_page_{int(time.time())}.png"
            self.driver.save_screenshot(screenshot_path)
            self.results["screenshots"].append(screenshot_path)
            
            # Verify we're on the correct page
            page_title = self.driver.title
            page_source = self.driver.page_source
            
            self.results["gui_elements"]["page_title"] = page_title
            self.results["gui_elements"]["page_loaded"] = "fabric" in page_title.lower()
            
            if "404" in page_source or "not found" in page_source.lower():
                logger.error("❌ Fabric page not found (404)")
                self.results["gui_elements"]["error"] = "page_not_found"
                return False
                
            if "error" in page_source.lower():
                logger.warning("⚠️ Error messages found on page")
                # Extract error messages
                error_elements = self.driver.find_elements(By.CSS_SELECTOR, ".alert-danger, .error, .bg-danger")
                errors = [elem.text for elem in error_elements if elem.text.strip()]
                self.results["gui_elements"]["page_errors"] = errors
                
            logger.info("✅ Successfully navigated to fabric page")
            return True
            
        except Exception as e:
            logger.error(f"❌ Failed to navigate to fabric page: {e}")
            self.results["gui_elements"]["navigation_error"] = str(e)
            return False
            
    def locate_sync_button(self):
        """Locate the sync button on the page"""
        logger.info("🔍 Locating sync button...")
        
        # Multiple selectors to find sync buttons
        sync_selectors = [
            "button[onclick*='triggerGitSync']",
            "button[onclick*='syncFabric']", 
            "button.btn-sync",
            "button:contains('Sync Now')",
            "button:contains('Sync')",
            "[data-action='sync']",
            ".sync-button",
            "button[id*='sync']"
        ]
        
        found_buttons = []
        
        for selector in sync_selectors:
            try:
                buttons = self.driver.find_elements(By.CSS_SELECTOR, selector)
                for button in buttons:
                    if button.is_displayed() and button.is_enabled():
                        found_buttons.append({
                            "selector": selector,
                            "element": button,
                            "text": button.text,
                            "onclick": button.get_attribute("onclick"),
                            "id": button.get_attribute("id"),
                            "class": button.get_attribute("class")
                        })
            except Exception as e:
                logger.debug(f"Selector {selector} failed: {e}")
                continue
                
        # Also check for any button containing sync text
        try:
            all_buttons = self.driver.find_elements(By.TAG_NAME, "button")
            for button in all_buttons:
                button_text = button.text.lower()
                if "sync" in button_text and button.is_displayed():
                    found_buttons.append({
                        "selector": "text_search",
                        "element": button,
                        "text": button.text,
                        "onclick": button.get_attribute("onclick"),
                        "id": button.get_attribute("id"),
                        "class": button.get_attribute("class")
                    })
        except Exception as e:
            logger.debug(f"Button text search failed: {e}")
            
        self.results["gui_elements"]["sync_buttons_found"] = len(found_buttons)
        self.results["gui_elements"]["sync_buttons_details"] = [
            {k: v for k, v in btn.items() if k != "element"} 
            for btn in found_buttons
        ]
        
        if found_buttons:
            logger.info(f"✅ Found {len(found_buttons)} sync buttons")
            return found_buttons[0]["element"]  # Return first found button
        else:
            logger.error("❌ No sync buttons found")
            return None
            
    def monitor_network_requests(self):
        """Monitor network requests during sync operation"""
        logger.info("📡 Starting network request monitoring...")
        
        # Get performance logs
        logs = self.driver.get_log('performance')
        
        network_requests = []
        for log in logs:
            message = json.loads(log['message'])
            if message['message']['method'] == 'Network.responseReceived':
                response = message['message']['params']['response']
                network_requests.append({
                    'url': response['url'],
                    'status': response['status'],
                    'statusText': response['statusText'],
                    'headers': response['headers'],
                    'mimeType': response['mimeType']
                })
                
        self.results["network_requests"]["captured"] = network_requests
        return network_requests
        
    def monitor_javascript_errors(self):
        """Monitor JavaScript console errors"""
        logger.info("🔧 Monitoring JavaScript errors...")
        
        try:
            # Get browser logs
            logs = self.driver.get_log('browser')
            
            js_errors = []
            for log in logs:
                if log['level'] == 'SEVERE':
                    js_errors.append({
                        'timestamp': log['timestamp'],
                        'level': log['level'],
                        'message': log['message']
                    })
                    
            self.results["error_messages"]["javascript_errors"] = js_errors
            logger.info(f"📊 Found {len(js_errors)} JavaScript errors")
            return js_errors
            
        except Exception as e:
            logger.warning(f"⚠️ Could not capture JavaScript errors: {e}")
            return []
            
    def monitor_backend_processes(self):
        """Monitor backend processes and container logs"""
        logger.info("🖥️ Monitoring backend processes...")
        
        def capture_logs():
            try:
                # Try to capture Docker logs
                result = subprocess.run(
                    ["sudo", "docker", "logs", "--tail", "50", "netbox"], 
                    capture_output=True, text=True, timeout=10
                )
                if result.returncode == 0:
                    self.results["backend_logs"]["netbox_container"] = result.stdout
                else:
                    self.results["backend_logs"]["netbox_error"] = result.stderr
                    
            except subprocess.TimeoutExpired:
                self.results["backend_logs"]["timeout"] = "Docker logs timeout"
            except Exception as e:
                self.results["backend_logs"]["error"] = str(e)
                
            # Try to check RQ processes
            try:
                result = subprocess.run(
                    ["ps", "aux"], 
                    capture_output=True, text=True, timeout=5
                )
                rq_processes = [line for line in result.stdout.split('\n') if 'rq' in line.lower()]
                self.results["backend_logs"]["rq_processes"] = rq_processes
            except Exception as e:
                self.results["backend_logs"]["rq_check_error"] = str(e)
                
        # Start background thread to monitor
        monitor_thread = threading.Thread(target=capture_logs)
        monitor_thread.start()
        return monitor_thread
        
    def execute_sync_button_test(self):
        """Execute the actual sync button click test"""
        logger.info("🎯 Executing sync button click test...")
        
        # Start monitoring
        monitor_thread = self.monitor_backend_processes()
        
        # Capture initial state
        initial_network = self.monitor_network_requests()
        initial_js_errors = self.monitor_javascript_errors()
        
        # Find sync button
        sync_button = self.locate_sync_button()
        if not sync_button:
            logger.error("❌ Cannot execute test - no sync button found")
            self.results["sync_execution"]["status"] = "failed"
            self.results["sync_execution"]["error"] = "no_sync_button"
            return False
            
        try:
            # Take screenshot before clicking
            pre_click_screenshot = f"pre_sync_click_{int(time.time())}.png"
            self.driver.save_screenshot(pre_click_screenshot)
            self.results["screenshots"].append(pre_click_screenshot)
            
            # Record button details
            self.results["sync_execution"]["button_text"] = sync_button.text
            self.results["sync_execution"]["button_onclick"] = sync_button.get_attribute("onclick")
            
            logger.info(f"🖱️ Clicking sync button: '{sync_button.text}'")
            
            # Click the button
            sync_button.click()
            
            # Wait for response
            time.sleep(5)
            
            # Take screenshot after clicking
            post_click_screenshot = f"post_sync_click_{int(time.time())}.png"
            self.driver.save_screenshot(post_click_screenshot)
            self.results["screenshots"].append(post_click_screenshot)
            
            # Capture any new error messages on page
            try:
                error_elements = self.driver.find_elements(By.CSS_SELECTOR, ".alert, .error, .notification, .toast")
                error_messages = []
                for elem in error_elements:
                    if elem.is_displayed() and elem.text.strip():
                        error_messages.append({
                            "text": elem.text,
                            "class": elem.get_attribute("class"),
                            "element_html": elem.get_attribute("outerHTML")
                        })
                        
                self.results["error_messages"]["page_errors"] = error_messages
                
                if error_messages:
                    logger.warning(f"⚠️ Found {len(error_messages)} error messages after sync")
                    for msg in error_messages:
                        logger.warning(f"   Error: {msg['text']}")
                        
            except Exception as e:
                logger.warning(f"Could not capture page errors: {e}")
                
            # Check for JavaScript errors after click
            post_click_js_errors = self.monitor_javascript_errors()
            new_js_errors = [err for err in post_click_js_errors if err not in initial_js_errors]
            self.results["error_messages"]["new_javascript_errors"] = new_js_errors
            
            # Capture network requests after click
            post_click_network = self.monitor_network_requests()
            new_network_requests = [req for req in post_click_network if req not in initial_network]
            self.results["network_requests"]["sync_requests"] = new_network_requests
            
            # Check page source for sync status changes
            page_source_after = self.driver.page_source
            self.results["sync_execution"]["page_source_contains_error"] = "error" in page_source_after.lower()
            self.results["sync_execution"]["page_source_contains_success"] = "success" in page_source_after.lower()
            
            # Wait for backend monitoring to complete
            monitor_thread.join(timeout=10)
            
            self.results["sync_execution"]["status"] = "completed"
            self.results["sync_execution"]["timestamp"] = datetime.now().isoformat()
            
            logger.info("✅ Sync button test completed")
            return True
            
        except Exception as e:
            logger.error(f"❌ Sync button test failed: {e}")
            self.results["sync_execution"]["status"] = "failed"
            self.results["sync_execution"]["error"] = str(e)
            return False
            
    def generate_comprehensive_report(self):
        """Generate comprehensive test report"""
        logger.info("📋 Generating comprehensive test report...")
        
        self.results["test_end"] = datetime.now().isoformat()
        
        # Analyze results
        analysis = {
            "authentication_successful": self.results["authentication"].get("status") == "success",
            "page_loaded_successfully": self.results["gui_elements"].get("page_loaded", False),
            "sync_button_found": self.results["gui_elements"].get("sync_buttons_found", 0) > 0,
            "sync_executed": self.results["sync_execution"].get("status") == "completed",
            "errors_encountered": len(self.results["error_messages"].get("page_errors", [])) > 0,
            "javascript_errors": len(self.results["error_messages"].get("javascript_errors", [])) > 0,
            "network_requests_made": len(self.results["network_requests"].get("sync_requests", [])) > 0
        }
        
        # Determine root cause
        if not analysis["authentication_successful"]:
            root_cause = "Authentication failure - cannot access NetBox"
        elif not analysis["page_loaded_successfully"]:
            root_cause = "Page loading failure - fabric page not accessible"
        elif not analysis["sync_button_found"]:
            root_cause = "UI Issue - sync button not found on page"
        elif not analysis["sync_executed"]:
            root_cause = "JavaScript/UI failure - button click failed"
        elif analysis["errors_encountered"]:
            root_cause = "Backend/API error during sync execution"
        elif analysis["javascript_errors"]:
            root_cause = "Frontend JavaScript errors preventing sync"
        elif not analysis["network_requests_made"]:
            root_cause = "No network requests made - button might not be functional"
        else:
            root_cause = "Sync executed but needs further investigation"
            
        self.results["analysis"] = analysis
        self.results["root_cause"] = root_cause
        
        # Save report
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        report_path = f"direct_sync_button_test_report_{timestamp}.json"
        
        with open(report_path, 'w') as f:
            json.dump(self.results, f, indent=2)
            
        logger.info(f"✅ Comprehensive report saved: {report_path}")
        
        return self.results
        
    def cleanup(self):
        """Clean up resources"""
        if self.driver:
            self.driver.quit()
            logger.info("🧹 Browser cleanup completed")
            
    def run_complete_test(self):
        """Run the complete sync button test"""
        logger.info("🚀 Starting Direct Sync Button GUI Test")
        logger.info("=" * 60)
        
        try:
            # Setup
            if not self.setup_browser():
                return self.generate_comprehensive_report()
                
            # Authenticate
            if not self.authenticate_to_netbox():
                return self.generate_comprehensive_report()
                
            # Navigate
            if not self.navigate_to_fabric_page():
                return self.generate_comprehensive_report()
                
            # Execute test
            self.execute_sync_button_test()
            
            # Generate report
            return self.generate_comprehensive_report()
            
        finally:
            self.cleanup()

def main():
    """Main entry point"""
    tester = DirectSyncButtonTester()
    results = tester.run_complete_test()
    
    print("\n" + "=" * 60)
    print("🎯 DIRECT SYNC BUTTON TEST RESULTS")
    print("=" * 60)
    
    analysis = results.get("analysis", {})
    root_cause = results.get("root_cause", "Unknown")
    
    print(f"📊 Authentication: {'✅' if analysis.get('authentication_successful') else '❌'}")
    print(f"📊 Page Loading: {'✅' if analysis.get('page_loaded_successfully') else '❌'}")
    print(f"📊 Sync Button Found: {'✅' if analysis.get('sync_button_found') else '❌'}")
    print(f"📊 Sync Executed: {'✅' if analysis.get('sync_executed') else '❌'}")
    print(f"📊 Errors Found: {'❌' if analysis.get('errors_encountered') else '✅'}")
    
    print(f"\n🔍 ROOT CAUSE: {root_cause}")
    
    # Display key error messages
    error_messages = results.get("error_messages", {})
    if error_messages.get("page_errors"):
        print(f"\n❌ PAGE ERRORS:")
        for error in error_messages["page_errors"]:
            print(f"   • {error.get('text', 'Unknown error')}")
            
    if error_messages.get("javascript_errors"):
        print(f"\n❌ JAVASCRIPT ERRORS:")
        for error in error_messages["javascript_errors"]:
            print(f"   • {error.get('message', 'Unknown error')}")
    
    print(f"\n📸 Screenshots: {len(results.get('screenshots', []))}")
    print(f"🌐 Network Requests: {len(results.get('network_requests', {}).get('sync_requests', []))}")
    
    return results

if __name__ == "__main__":
    main()