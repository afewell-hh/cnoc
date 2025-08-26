#!/usr/bin/env python3
"""
CNOC Documentation Link Validation Tool

Validates all internal markdown links within the /docs/ structure to ensure:
1. Internal links point to valid files
2. Cross-references are properly linked
3. Navigation structure is complete
4. No orphaned files or broken references
"""

import os
import re
import sys
from pathlib import Path
from typing import Dict, List, Set, Tuple

class DocLinkValidator:
    def __init__(self, docs_root: str):
        self.docs_root = Path(docs_root)
        self.all_files: Set[Path] = set()
        self.broken_links: List[Tuple[Path, str, str]] = []
        self.external_links: List[Tuple[Path, str]] = []
        self.missing_files: Set[Path] = set()
        self.orphaned_files: Set[Path] = set()
        
    def scan_files(self):
        """Scan all markdown files in the docs directory"""
        for root, dirs, files in os.walk(self.docs_root):
            for file in files:
                if file.endswith('.md'):
                    file_path = Path(root) / file
                    self.all_files.add(file_path)
        
        print(f"Found {len(self.all_files)} markdown files")
        
    def validate_links(self):
        """Validate all markdown links in all files"""
        link_pattern = re.compile(r'\[([^\]]*)\]\(([^)]+)\)')
        
        for md_file in self.all_files:
            try:
                with open(md_file, 'r', encoding='utf-8') as f:
                    content = f.read()
                
                matches = link_pattern.findall(content)
                for link_text, link_url in matches:
                    self._validate_single_link(md_file, link_text, link_url)
                    
            except Exception as e:
                print(f"Error reading {md_file}: {e}")
    
    def _validate_single_link(self, source_file: Path, link_text: str, link_url: str):
        """Validate a single link"""
        # Skip external links (http/https)
        if link_url.startswith(('http://', 'https://')):
            self.external_links.append((source_file, link_url))
            return
            
        # Skip anchors and fragments
        if link_url.startswith('#'):
            return
            
        # Handle relative paths
        if link_url.startswith('./') or link_url.startswith('../'):
            # Resolve relative to source file directory
            source_dir = source_file.parent
            target_path = (source_dir / link_url).resolve()
        elif link_url.startswith('/'):
            # Absolute path from docs root
            target_path = (self.docs_root.parent / link_url.lstrip('/')).resolve()
        else:
            # Relative to source file directory
            source_dir = source_file.parent
            target_path = (source_dir / link_url).resolve()
        
        # Check if target exists
        if not target_path.exists():
            self.broken_links.append((source_file, link_text, link_url))
            self.missing_files.add(target_path)
    
    def find_orphaned_files(self):
        """Find files that are not referenced by any other file"""
        referenced_files: Set[Path] = set()
        
        # Add main README as always referenced
        main_readme = self.docs_root / "README.md"
        if main_readme.exists():
            referenced_files.add(main_readme)
        
        for md_file in self.all_files:
            try:
                with open(md_file, 'r', encoding='utf-8') as f:
                    content = f.read()
                
                # Find all local file references
                link_pattern = re.compile(r'\[([^\]]*)\]\(([^)]+)\)')
                matches = link_pattern.findall(content)
                
                for _, link_url in matches:
                    if not link_url.startswith(('http://', 'https://', '#')):
                        if link_url.startswith('./') or link_url.startswith('../'):
                            source_dir = md_file.parent
                            target_path = (source_dir / link_url).resolve()
                        else:
                            source_dir = md_file.parent
                            target_path = (source_dir / link_url).resolve()
                        
                        if target_path.exists() and target_path.suffix == '.md':
                            referenced_files.add(target_path)
                            
            except Exception as e:
                print(f"Error reading {md_file}: {e}")
        
        # Find orphaned files
        self.orphaned_files = self.all_files - referenced_files
    
    def generate_report(self) -> str:
        """Generate comprehensive validation report"""
        report = []
        report.append("# CNOC Documentation Structure Validation Report")
        report.append(f"**Generated**: {Path.cwd()}")
        report.append(f"**Validation Date**: 2025-08-26")
        report.append("")
        
        # Summary
        report.append("## Summary")
        report.append(f"- **Total Files**: {len(self.all_files)}")
        report.append(f"- **Broken Links**: {len(self.broken_links)}")
        report.append(f"- **External Links**: {len(self.external_links)}")
        report.append(f"- **Missing Files**: {len(self.missing_files)}")
        report.append(f"- **Orphaned Files**: {len(self.orphaned_files)}")
        report.append("")
        
        # Broken Links Section
        if self.broken_links:
            report.append("## 🚨 Broken Links Found")
            for source, text, url in self.broken_links:
                relative_source = source.relative_to(self.docs_root.parent)
                report.append(f"- **{relative_source}**: `[{text}]({url})`")
            report.append("")
        else:
            report.append("## ✅ No Broken Internal Links")
            report.append("")
        
        # Missing Files Section
        if self.missing_files:
            report.append("## 📁 Missing Referenced Files")
            for missing_file in sorted(self.missing_files):
                try:
                    relative_missing = missing_file.relative_to(self.docs_root.parent)
                    report.append(f"- `{relative_missing}`")
                except ValueError:
                    report.append(f"- `{missing_file}` (outside project)")
            report.append("")
        
        # Orphaned Files Section
        if self.orphaned_files:
            report.append("## 🏝️ Orphaned Files (Not Referenced)")
            for orphan in sorted(self.orphaned_files):
                relative_orphan = orphan.relative_to(self.docs_root.parent)
                report.append(f"- `{relative_orphan}`")
            report.append("")
        
        # External Links Section
        if self.external_links:
            report.append("## 🌐 External Links Found")
            external_by_domain = {}
            for source, url in self.external_links:
                domain = url.split('/')[2] if '://' in url else url
                if domain not in external_by_domain:
                    external_by_domain[domain] = []
                external_by_domain[domain].append((source, url))
            
            for domain in sorted(external_by_domain.keys()):
                report.append(f"### {domain}")
                for source, url in external_by_domain[domain]:
                    relative_source = source.relative_to(self.docs_root.parent)
                    report.append(f"- `{relative_source}`: {url}")
                report.append("")
        
        # File Structure Section
        report.append("## 📂 Documentation Structure")
        self._add_directory_tree(report, self.docs_root, "")
        
        return "\n".join(report)
    
    def _add_directory_tree(self, report: List[str], directory: Path, indent: str):
        """Add directory tree to report"""
        try:
            entries = sorted(directory.iterdir())
            dirs = [e for e in entries if e.is_dir()]
            files = [e for e in entries if e.is_file() and e.suffix == '.md']
            
            # Add directories first
            for subdir in dirs:
                report.append(f"{indent}📁 {subdir.name}/")
                self._add_directory_tree(report, subdir, indent + "  ")
            
            # Add markdown files
            for file in files:
                report.append(f"{indent}📄 {file.name}")
        except PermissionError:
            report.append(f"{indent}❌ Permission denied")

def main():
    docs_root = "/home/ubuntu/cc/cnoc/docs"
    
    if not os.path.exists(docs_root):
        print(f"Error: Documentation directory not found: {docs_root}")
        sys.exit(1)
    
    validator = DocLinkValidator(docs_root)
    
    print("Scanning documentation files...")
    validator.scan_files()
    
    print("Validating internal links...")
    validator.validate_links()
    
    print("Finding orphaned files...")
    validator.find_orphaned_files()
    
    print("Generating report...")
    report = validator.generate_report()
    
    # Write report to file
    report_file = "/home/ubuntu/cc/cnoc/docs_validation_report.md"
    with open(report_file, 'w', encoding='utf-8') as f:
        f.write(report)
    
    print(f"Report generated: {report_file}")
    
    # Print summary to console
    print("\n" + "="*50)
    print("VALIDATION SUMMARY")
    print("="*50)
    print(f"Total Files: {len(validator.all_files)}")
    print(f"Broken Links: {len(validator.broken_links)}")
    print(f"Missing Files: {len(validator.missing_files)}")
    print(f"Orphaned Files: {len(validator.orphaned_files)}")
    print(f"External Links: {len(validator.external_links)}")
    
    if validator.broken_links or validator.missing_files:
        print("\n❌ Issues found - see report for details")
        return 1
    else:
        print("\n✅ All internal links valid")
        return 0

if __name__ == "__main__":
    exit(main())