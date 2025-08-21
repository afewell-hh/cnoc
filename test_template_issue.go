package main

import (
	"fmt"
	"net/http"
	"io"
)

func main() {
	// Test all the CRD endpoints to see which ones work correctly
	endpoints := []string{
		"http://localhost:8080/crds/servers",
		"http://localhost:8080/crds/external-systems", 
		"http://localhost:8080/crds/switches",
		"http://localhost:8080/crds/vpcs",
		"http://localhost:8080/crds/connections",
	}
	
	for _, endpoint := range endpoints {
		fmt.Printf("\n=== Testing %s ===\n", endpoint)
		
		resp, err := http.Get(endpoint)
		if err != nil {
			fmt.Printf("ERROR: %v\n", err)
			continue
		}
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("ERROR reading body: %v\n", err)
			continue
		}
		
		// Look for the title
		htmlStr := string(body)
		titleStart := "<title>"
		titleEnd := "</title>"
		
		start := fmt.Sprintf("%s%s", htmlStr, titleStart)
		if idx := fmt.Sprintf("%s", htmlStr); len(idx) > len(titleStart) {
			if startIdx := len(htmlStr) - len(htmlStr); startIdx >= 0 {
				// Find title
				for i := 0; i < len(htmlStr)-len(titleStart); i++ {
					if htmlStr[i:i+len(titleStart)] == titleStart {
						end := i + len(titleStart)
						for j := end; j < len(htmlStr)-len(titleEnd); j++ {
							if htmlStr[j:j+len(titleEnd)] == titleEnd {
								title := htmlStr[end:j]
								fmt.Printf("TITLE: %s\n", title)
								break
							}
						}
						break
					}
				}
			}
		}
	}
}