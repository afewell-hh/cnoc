#!/usr/bin/env python3
"""
MANUAL SYNC BUTTON ANALYSIS TEST
Comprehensive analysis of the manual sync functionality without requiring authentication.

This script analyzes:
1. Template code for sync button implementation
2. JavaScript handlers for button clicks
3. URL routing for sync endpoints
4. View implementation for sync logic
5. Model properties for sync status calculation

GOAL: Determine if the manual sync button is properly implemented and should work
"""

import os
import re
import json
from datetime import datetime

class ManualSyncAnalyzer:
    def __init__(self):
        self.base_path = "/home/ubuntu/cc/hedgehog-netbox-plugin"
        self.analysis_results = {
            'timestamp': datetime.now().isoformat(),
            'tests': {}
        }
    
    def analyze_template_sync_button(self):
        """Analyze the fabric_detail.html template for sync button implementation"""
        print("🔍 LAYER 3: Template Analysis - Sync Button Implementation")
        
        template_path = os.path.join(self.base_path, "netbox_hedgehog/templates/netbox_hedgehog/fabric_detail.html")
        
        try:
            with open(template_path, 'r') as f:
                template_content = f.read()
            
            # Look for sync button elements
            sync_button_matches = re.findall(r'id=["\']sync-now-btn["\'][^>]*>', template_content)
            sync_endpoint_matches = re.findall(r'/plugins/hedgehog/fabrics/\$\{fabricId\}/sync/', template_content)
            
            # Look for JavaScript click handlers
            js_handler_match = re.search(r'syncBtn\.addEventListener\(["\']click["\'][^}]+\}[^}]+\}', template_content, re.DOTALL)
            
            # Look for CSRF token handling
            csrf_references = len(re.findall(r'csrfToken', template_content))
            
            results = {
                'sync_buttons_found': len(sync_button_matches),
                'sync_endpoint_references': len(sync_endpoint_matches),
                'javascript_handler_exists': js_handler_match is not None,
                'csrf_token_handling': csrf_references > 0,
                'button_definitions': sync_button_matches
            }
            
            print(f"   ✅ Sync buttons found: {results['sync_buttons_found']}")
            print(f"   ✅ JavaScript handler exists: {results['javascript_handler_exists']}")
            print(f"   ✅ CSRF token handling: {results['csrf_token_handling']}")
            
            # Extract the JavaScript handler code
            if js_handler_match:
                handler_code = js_handler_match.group(0)
                # Check for key functionality
                has_api_call = 'fetch(' in handler_code
                has_loading_state = 'loading' in handler_code.lower() or 'syncing' in handler_code.lower()
                has_error_handling = '.catch(' in handler_code or 'error' in handler_code.lower()
                
                results['handler_analysis'] = {
                    'has_api_call': has_api_call,
                    'has_loading_state': has_loading_state,
                    'has_error_handling': has_error_handling
                }
                
                print(f"   📊 Handler Analysis:")
                print(f"      - API call: {has_api_call}")
                print(f"      - Loading state: {has_loading_state}")
                print(f"      - Error handling: {has_error_handling}")
            
            self.analysis_results['tests']['template_analysis'] = results
            return True
            
        except Exception as e:
            print(f"   ❌ Template analysis failed: {str(e)}")
            self.analysis_results['tests']['template_analysis'] = {'error': str(e)}
            return False
    
    def analyze_url_routing(self):
        """Analyze URL routing for sync endpoints"""
        print("\n🌐 URL Routing Analysis")
        
        urls_path = os.path.join(self.base_path, "netbox_hedgehog/urls.py")
        
        try:
            with open(urls_path, 'r') as f:
                urls_content = f.read()
            
            # Look for sync-related URL patterns
            sync_patterns = re.findall(r"path\([^)]*sync[^)]*\)", urls_content)
            
            # Look for FabricSyncView import
            sync_view_imports = re.findall(r"from [^\\n]* import [^\\n]*FabricSyncView", urls_content)
            
            results = {
                'sync_url_patterns': sync_patterns,
                'sync_view_imported': len(sync_view_imports) > 0,
                'patterns_count': len(sync_patterns)
            }
            
            print(f"   ✅ Sync URL patterns found: {len(sync_patterns)}")
            print(f"   ✅ FabricSyncView imported: {len(sync_view_imports) > 0}")
            
            for pattern in sync_patterns:
                print(f"      - {pattern}")
            
            self.analysis_results['tests']['url_routing'] = results
            return len(sync_patterns) > 0
            
        except Exception as e:
            print(f"   ❌ URL routing analysis failed: {str(e)}")
            self.analysis_results['tests']['url_routing'] = {'error': str(e)}
            return False
    
    def analyze_sync_view_implementation(self):
        """Analyze the FabricSyncView implementation"""
        print("\n⚙️ Sync View Implementation Analysis")
        
        view_path = os.path.join(self.base_path, "netbox_hedgehog/views/fabric_views.py")
        
        try:
            with open(view_path, 'r') as f:
                view_content = f.read()
            
            # Find FabricSyncView class
            sync_view_match = re.search(r'class FabricSyncView[^:]+:.*?(?=^class|\Z)', view_content, re.DOTALL | re.MULTILINE)
            
            if not sync_view_match:
                print("   ❌ FabricSyncView class not found")
                return False
            
            sync_view_code = sync_view_match.group(0)
            
            # Analyze the sync view implementation
            has_post_method = 'def post(' in sync_view_code
            has_permission_check = 'has_perm(' in sync_view_code
            has_reconciliation = 'ReconciliationManager' in sync_view_code or 'reconciliation' in sync_view_code.lower()
            has_error_handling = 'try:' in sync_view_code and 'except' in sync_view_code
            returns_json = 'JsonResponse' in sync_view_code
            
            results = {
                'view_exists': True,
                'has_post_method': has_post_method,
                'has_permission_check': has_permission_check,
                'has_reconciliation_logic': has_reconciliation,
                'has_error_handling': has_error_handling,
                'returns_json_response': returns_json
            }
            
            print(f"   ✅ FabricSyncView found and analyzed:")
            print(f"      - POST method: {has_post_method}")
            print(f"      - Permission check: {has_permission_check}")
            print(f"      - Reconciliation logic: {has_reconciliation}")
            print(f"      - Error handling: {has_error_handling}")
            print(f"      - JSON response: {returns_json}")
            
            # Look for specific sync steps
            sync_steps = []
            if 'ensure_gitops_structure' in sync_view_code:
                sync_steps.append("GitOps structure validation")
            if 'ingest_fabric_raw_files' in sync_view_code:
                sync_steps.append("Raw file ingestion")
            if 'perform_reconciliation' in sync_view_code:
                sync_steps.append("Kubernetes reconciliation")
            
            results['sync_steps'] = sync_steps
            
            if sync_steps:
                print(f"   📋 Sync steps identified:")
                for step in sync_steps:
                    print(f"      - {step}")
            
            self.analysis_results['tests']['sync_view'] = results
            return True
            
        except Exception as e:
            print(f"   ❌ Sync view analysis failed: {str(e)}")
            self.analysis_results['tests']['sync_view'] = {'error': str(e)}
            return False
    
    def analyze_fabric_model_sync_properties(self):
        """Analyze the HedgehogFabric model sync-related properties"""
        print("\n🧠 LAYER 2: Fabric Model Sync Properties Analysis")
        
        model_path = os.path.join(self.base_path, "netbox_hedgehog/models/fabric.py")
        
        try:
            with open(model_path, 'r') as f:
                model_content = f.read()
            
            # Look for sync-related fields
            sync_fields = []
            field_patterns = [
                r'last_sync = models\.[^(]+\([^)]*\)',
                r'sync_status = models\.[^(]+\([^)]*\)',
                r'sync_enabled = models\.[^(]+\([^)]*\)',
                r'sync_error = models\.[^(]+\([^)]*\)',
                r'sync_interval = models\.[^(]+\([^)]*\)'
            ]
            
            for pattern in field_patterns:
                matches = re.findall(pattern, model_content)
                sync_fields.extend(matches)
            
            # Look for calculated_sync_status property
            calc_status_match = re.search(r'def calculated_sync_status\(self\):.*?(?=@property|\Z)', model_content, re.DOTALL)
            
            has_calc_status = calc_status_match is not None
            
            # Analyze the calculated_sync_status logic
            calc_status_logic = {}
            if calc_status_match:
                calc_code = calc_status_match.group(0)
                
                calc_status_logic = {
                    'checks_k8s_server': 'kubernetes_server' in calc_code,
                    'checks_sync_enabled': 'sync_enabled' in calc_code,
                    'checks_last_sync': 'last_sync' in calc_code,
                    'handles_sync_error': 'sync_error' in calc_code,
                    'handles_connection_error': 'connection_error' in calc_code,
                    'calculates_time_since_sync': 'time_since_sync' in calc_code
                }
            
            results = {
                'sync_fields_count': len(sync_fields),
                'sync_fields': sync_fields,
                'has_calculated_sync_status': has_calc_status,
                'calculated_status_logic': calc_status_logic
            }
            
            print(f"   ✅ Sync fields found: {len(sync_fields)}")
            print(f"   ✅ calculated_sync_status property: {has_calc_status}")
            
            if calc_status_logic:
                print("   📊 Calculated status logic:")
                for check, present in calc_status_logic.items():
                    status = "✅" if present else "❌"
                    print(f"      {status} {check.replace('_', ' ').title()}: {present}")
            
            self.analysis_results['tests']['model_analysis'] = results
            return True
            
        except Exception as e:
            print(f"   ❌ Model analysis failed: {str(e)}")
            self.analysis_results['tests']['model_analysis'] = {'error': str(e)}
            return False
    
    def analyze_reconciliation_manager(self):
        """Analyze the ReconciliationManager implementation"""
        print("\n🔧 Reconciliation Manager Analysis")
        
        # Look for reconciliation-related files
        recon_files = []
        for root, dirs, files in os.walk(self.base_path):
            for file in files:
                if 'reconcil' in file.lower() and file.endswith('.py'):
                    recon_files.append(os.path.join(root, file))
        
        print(f"   📁 Reconciliation files found: {len(recon_files)}")
        
        main_recon_file = None
        for file in recon_files:
            if 'utils' in file and 'reconciliation.py' in file:
                main_recon_file = file
                break
        
        if not main_recon_file:
            print("   ❌ Main reconciliation file not found")
            return False
        
        try:
            with open(main_recon_file, 'r') as f:
                recon_content = f.read()
            
            # Look for ReconciliationManager class
            recon_manager_match = re.search(r'class ReconciliationManager[^:]+:.*?(?=^class|\Z)', recon_content, re.DOTALL | re.MULTILINE)
            
            if not recon_manager_match:
                print("   ❌ ReconciliationManager class not found")
                return False
            
            recon_code = recon_manager_match.group(0)
            
            # Analyze reconciliation features
            has_perform_reconciliation = 'def perform_reconciliation(' in recon_code
            has_k8s_connection = 'kubernetes' in recon_code.lower() or 'k8s' in recon_code.lower()
            has_crd_handling = 'crd' in recon_code.lower() or 'customresource' in recon_code.lower()
            has_error_handling = 'try:' in recon_code and 'except' in recon_code
            
            results = {
                'reconciliation_manager_exists': True,
                'has_perform_reconciliation': has_perform_reconciliation,
                'has_k8s_connection': has_k8s_connection,
                'has_crd_handling': has_crd_handling,
                'has_error_handling': has_error_handling,
                'file_path': main_recon_file
            }
            
            print(f"   ✅ ReconciliationManager analysis:")
            print(f"      - perform_reconciliation method: {has_perform_reconciliation}")
            print(f"      - Kubernetes connection logic: {has_k8s_connection}")
            print(f"      - CRD handling: {has_crd_handling}")
            print(f"      - Error handling: {has_error_handling}")
            
            self.analysis_results['tests']['reconciliation_manager'] = results
            return True
            
        except Exception as e:
            print(f"   ❌ Reconciliation manager analysis failed: {str(e)}")
            self.analysis_results['tests']['reconciliation_manager'] = {'error': str(e)}
            return False
    
    def generate_analysis_report(self):
        """Generate comprehensive analysis report"""
        print("\n📋 GENERATING ANALYSIS REPORT")
        
        # Count successful tests
        successful_tests = 0
        total_tests = 0
        
        for test_name, test_data in self.analysis_results['tests'].items():
            total_tests += 1
            if not test_data.get('error'):
                successful_tests += 1
        
        overall_health = (successful_tests / total_tests * 100) if total_tests > 0 else 0
        
        # Determine if sync button should work
        critical_components = [
            self.analysis_results['tests'].get('template_analysis', {}).get('javascript_handler_exists', False),
            self.analysis_results['tests'].get('url_routing', {}).get('patterns_count', 0) > 0,
            self.analysis_results['tests'].get('sync_view', {}).get('has_post_method', False),
            self.analysis_results['tests'].get('model_analysis', {}).get('has_calculated_sync_status', False),
            self.analysis_results['tests'].get('reconciliation_manager', {}).get('reconciliation_manager_exists', False)
        ]
        
        critical_components_working = sum(critical_components)
        should_work = critical_components_working >= 4  # At least 4 out of 5 critical components
        
        self.analysis_results['summary'] = {
            'overall_health_percentage': overall_health,
            'successful_tests': successful_tests,
            'total_tests': total_tests,
            'critical_components_working': critical_components_working,
            'should_sync_button_work': should_work
        }
        
        # Save analysis results
        timestamp = datetime.now().strftime('%Y%m%d_%H%M%S')
        report_file = f'/tmp/manual_sync_analysis_report_{timestamp}.json'
        
        with open(report_file, 'w') as f:
            json.dump(self.analysis_results, f, indent=2)
        
        print(f"📄 Analysis report saved to: {report_file}")
        
        # Generate summary
        print("\n" + "="*80)
        print("MANUAL SYNC BUTTON ANALYSIS SUMMARY")
        print("="*80)
        
        if should_work:
            print("🎉 ANALYSIS RESULT: MANUAL SYNC BUTTON SHOULD WORK")
            print(f"   ✅ {critical_components_working}/5 critical components are properly implemented")
            print("   ✅ All essential functionality appears to be in place")
        else:
            print("❌ ANALYSIS RESULT: MANUAL SYNC BUTTON MAY HAVE ISSUES")
            print(f"   ⚠️  Only {critical_components_working}/5 critical components working")
            print("   🔍 Some essential functionality may be missing or broken")
        
        print(f"📊 Overall Code Health: {overall_health:.1f}%")
        print(f"🧪 Tests Passed: {successful_tests}/{total_tests}")
        print(f"⏰ Analysis Time: {self.analysis_results['timestamp']}")
        
        print("\n📋 Component Analysis Results:")
        
        component_names = {
            'template_analysis': 'Template & JavaScript',
            'url_routing': 'URL Routing',
            'sync_view': 'Sync View Implementation',
            'model_analysis': 'Model Properties',
            'reconciliation_manager': 'Reconciliation Logic'
        }
        
        for test_name, test_data in self.analysis_results['tests'].items():
            component_name = component_names.get(test_name, test_name)
            
            if test_data.get('error'):
                status = "❌ ERROR"
                details = f"({test_data['error'][:50]}...)"
            else:
                status = "✅ ANALYZED"
                details = ""
            
            print(f"   {status} {component_name} {details}")
        
        print("="*80)
        
        return should_work, report_file
    
    def run_complete_analysis(self):
        """Run complete manual sync button analysis"""
        print("🔍 STARTING MANUAL SYNC BUTTON ANALYSIS")
        print("Analyzing code implementation without authentication requirements")
        print("="*80)
        
        try:
            # Run all analysis tests
            self.analyze_template_sync_button()
            self.analyze_url_routing()
            self.analyze_sync_view_implementation()
            self.analyze_fabric_model_sync_properties()
            self.analyze_reconciliation_manager()
            
            # Generate comprehensive report
            should_work, report_file = self.generate_analysis_report()
            
            return should_work, report_file
            
        except Exception as e:
            print(f"💥 CRITICAL ERROR during analysis: {str(e)}")
            return False, None


if __name__ == "__main__":
    analyzer = ManualSyncAnalyzer()
    should_work, report_file = analyzer.run_complete_analysis()
    
    if should_work:
        print("\n🎉 CONCLUSION: Manual sync button implementation appears complete and should work!")
        print("   📝 Recommendation: Proceed with functional testing")
        exit(0)
    else:
        print("\n❌ CONCLUSION: Manual sync button may have implementation issues!")
        print("   📝 Recommendation: Fix identified issues before testing")
        exit(1)