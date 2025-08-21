package main

import (
	"fmt"
	"strings"
)

// Generate the fixes for all CRD handlers to set PageTitle and ContentTemplate correctly
func main() {
	handlers := []struct {
		name        string
		pageName    string
		pageTitle   string
		template    string
		activePage  string
	}{
		{"HandleVPCList", "vpcs", "VPCs", "crds/vpcs_list.html", "vpcs"},
		{"HandleConnectionList", "connections", "Connections", "crds/connections_list.html", "connections"},
		{"HandleSwitchList", "switches", "Switches", "crds/switches_list.html", "switches"},
		{"HandleExternalAttachmentList", "external-attachments", "External Attachments", "crds/external_attachments_list.html", "external-attachments"},
		{"HandleExternalPeeringList", "external-peerings", "External Peerings", "crds/external_peerings_list.html", "external-peerings"},
		{"HandleIPv4NamespaceList", "ipv4-namespaces", "IPv4 Namespaces", "crds/ipv4_namespaces_list.html", "ipv4-namespaces"},
		{"HandleVPCAttachmentList", "vpc-attachments", "VPC Attachments", "crds/vpc_attachments_list.html", "vpc-attachments"},
		{"HandleVPCPeeringList", "vpc-peerings", "VPC Peerings", "crds/vpc_peerings_list.html", "vpc-peerings"},
		{"HandleSwitchGroupList", "switch-groups", "Switch Groups", "crds/switch_groups_list.html", "switch-groups"},
		{"HandleVLANNamespaceList", "vlan-namespaces", "VLAN Namespaces", "crds/vlan_namespaces_list.html", "vlan-namespaces"},
	}

	for _, h := range handlers {
		fmt.Printf("// Fix %s\n", h.name)
		fmt.Printf("OLD: ActivePage: \"crds\",\n")
		fmt.Printf("NEW: ActivePage: \"%s\",\n", h.activePage)
		fmt.Printf("     PageTitle: \"%s\",\n", h.pageTitle)
		fmt.Printf("     ContentTemplate: \"%s\",\n", h.template)
		fmt.Println()
	}
}