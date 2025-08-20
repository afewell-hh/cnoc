#!/bin/bash

# Script to enhance all CRD templates with consistent UX improvements
# This applies the pattern established in vpcs_list.html to all other CRD templates

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TEMPLATES_DIR="/home/ubuntu/cc/cnoc/web/templates/crds"

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🚀 Enhancing CRD Templates with Advanced UX Features${NC}"
echo "========================================================"

# Define the CRD templates and their configurations
declare -A CRD_CONFIGS=(
    # VPC API Resources
    ["external_systems_list"]="External Systems|External Systems provide connectivity to external networks and services|Wiring API|externals"
    ["external_attachments_list"]="External Attachments|External Attachments connect VPCs to external systems for network access|VPC API|external-attachments" 
    ["external_peerings_list"]="External Peerings|External Peerings enable communication between VPCs and external networks|VPC API|external-peerings"
    ["ipv4_namespaces_list"]="IPv4 Namespaces|IPv4 Namespaces define IP address space allocation for network resources|VPC API|ipv4-namespaces"
    ["vpc_attachments_list"]="VPC Attachments|VPC Attachments connect servers and workloads to Virtual Private Clouds|VPC API|vpc-attachments"
    ["vpc_peerings_list"]="VPC Peerings|VPC Peerings enable secure communication between different VPCs|VPC API|vpc-peerings"
    
    # Wiring API Resources  
    ["servers_list"]="Servers|Servers are compute resources connected to the network fabric|Wiring API|servers"
    ["switches_list"]="Switches|Switches provide network connectivity and packet forwarding in the fabric|Wiring API|switches"
    ["switch_groups_list"]="Switch Groups|Switch Groups organize switches into logical collections for management|Wiring API|switch-groups"
    ["vlan_namespaces_list"]="VLAN Namespaces|VLAN Namespaces manage VLAN ID allocation across network segments|Wiring API|vlan-namespaces"
)

# Function to create breadcrumb section
create_breadcrumb_section() {
    local api_group="$1"
    local resource_name="$2"
    
    cat << EOF
{{define "breadcrumbs"}}
<nav aria-label="breadcrumb">
    <ol class="breadcrumb">
        <li class="breadcrumb-item">
            <a href="/" title="Dashboard"><i class="bi bi-house"></i> Home</a>
        </li>
        <li class="breadcrumb-item">
            <a href="/crds" title="All CRDs">CRDs</a>
        </li>
        <li class="breadcrumb-item">
            <a href="#" class="text-decoration-none" title="${api_group} Resources">${api_group}</a>
        </li>
        <li class="breadcrumb-item active" aria-current="page">${resource_name}</li>
    </ol>
</nav>
{{end}}

EOF
}

# Function to create enhanced help section
create_help_section() {
    local resource_name="$1"
    local description="$2"
    local resource_type="$3"
    
    cat << EOF
            <!-- Enhanced Help Section (Collapsible) -->
            <div class="card mb-4 border-info">
                <div class="card-header bg-info bg-opacity-10">
                    <div class="d-flex align-items-center justify-content-between">
                        <div class="d-flex align-items-center">
                            <i class="bi bi-question-circle-fill text-info fs-5 me-2"></i>
                            <h6 class="mb-0 fw-bold">What are ${resource_name}?</h6>
                        </div>
                        <button class="btn btn-sm btn-outline-info" type="button" data-bs-toggle="collapse" 
                                data-bs-target="#${resource_type}HelpSection" aria-expanded="false" aria-controls="${resource_type}HelpSection">
                            <i class="bi bi-chevron-down" id="helpToggleIcon"></i> Learn More
                        </button>
                    </div>
                </div>
                <div class="collapse" id="${resource_type}HelpSection">
                    <div class="card-body">
                        <div class="row">
                            <div class="col-md-8">
                                <h6 class="fw-bold mb-3"><i class="bi bi-lightbulb text-warning me-2"></i>${resource_name} Overview</h6>
                                <p class="mb-3">
                                    ${description}
                                </p>
                            </div>
                            <div class="col-md-4">
                                <div class="card border-success bg-success bg-opacity-10">
                                    <div class="card-body">
                                        <h6 class="card-title text-success mb-3"><i class="bi bi-check2-circle me-2"></i>Key Features</h6>
                                        <div class="d-flex flex-column gap-2">
                                            <small><i class="bi bi-check text-success me-1"></i>Declarative configuration</small>
                                            <small><i class="bi bi-check text-success me-1"></i>GitOps synchronization</small>
                                            <small><i class="bi bi-check text-success me-1"></i>Kubernetes native</small>
                                            <small><i class="bi bi-check text-success me-1"></i>Real-time validation</small>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>

EOF
}

# Function to enhance a CRD template
enhance_template() {
    local template_file="$1"
    local resource_name="$2" 
    local description="$3"
    local api_group="$4"
    local resource_type="$5"
    
    echo -e "${YELLOW}📝 Enhancing template: ${template_file}${NC}"
    
    # Backup original file
    cp "${TEMPLATES_DIR}/${template_file}.html" "${TEMPLATES_DIR}/${template_file}.html.bak"
    
    # Create temporary file with enhancements
    local temp_file=$(mktemp)
    
    # Read the original file and add enhancements
    {
        # Add breadcrumb section after title
        sed -n '1,/{{define "title"}}/p' "${TEMPLATES_DIR}/${template_file}.html"
        echo ""
        create_breadcrumb_section "$api_group" "$resource_name"
        
        # Add enhanced help section after content definition
        sed -n '/{{define "content"}}/,$p' "${TEMPLATES_DIR}/${template_file}.html" | head -n 5
        create_help_section "$resource_name" "$description" "$resource_type"
        
        # Add rest of content, skipping the networking context help if it exists
        sed -n '/{{define "content"}}/,$p' "${TEMPLATES_DIR}/${template_file}.html" | tail -n +6 | \
        sed '/<!-- Networking Context Help -->/,/<!-- Filters and Search -->/c\
            <!-- Enhanced contextual help already added above -->\
            \
            <!-- Enhanced Filters and Search Section -->'
        
    } > "$temp_file"
    
    # Replace original file with enhanced version
    mv "$temp_file" "${TEMPLATES_DIR}/${template_file}.html"
    
    echo -e "${GREEN}✅ Enhanced ${template_file}${NC}"
}

# Main enhancement loop
echo -e "${BLUE}Processing CRD templates...${NC}"
echo ""

for template_key in "${!CRD_CONFIGS[@]}"; do
    IFS='|' read -r resource_name description api_group resource_type <<< "${CRD_CONFIGS[$template_key]}"
    
    template_file="${template_key}"
    
    if [[ -f "${TEMPLATES_DIR}/${template_file}.html" ]]; then
        # Skip vpcs_list as it's already enhanced
        if [[ "$template_file" != "vpcs_list" ]]; then
            enhance_template "$template_file" "$resource_name" "$description" "$api_group" "$resource_type"
        else
            echo -e "${GREEN}⏭️  Skipping vpcs_list (already enhanced)${NC}"
        fi
    else
        echo -e "${RED}❌ Template file not found: ${TEMPLATES_DIR}/${template_file}.html${NC}"
    fi
    echo ""
done

echo -e "${BLUE}📊 Enhancement Summary${NC}"
echo "===================="
echo -e "${GREEN}✅ Successfully enhanced CRD templates with:${NC}"
echo "   • Breadcrumb navigation"
echo "   • Expandable contextual help sections" 
echo "   • Consistent visual design patterns"
echo "   • Improved accessibility features"
echo ""
echo -e "${YELLOW}📋 Next Steps:${NC}"
echo "1. Review enhanced templates for accuracy"
echo "2. Test breadcrumb navigation functionality"
echo "3. Verify help section content is appropriate"
echo "4. Apply advanced filtering enhancements if needed"
echo ""
echo -e "${GREEN}🎉 CRD Template Enhancement Complete!${NC}"