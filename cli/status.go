package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func statusProject(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: clwd status <name>")
	}

	projectName := args[0]

	// Get project ID by name
	project, err := findProject(projectName)
	if err != nil {
		return err
	}

	// Get project status
	resp, err := makeAPIRequest("GET", fmt.Sprintf("/v1/projects/%s/status", project.ID), nil)
	if err != nil {
		return fmt.Errorf("failed to get project status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return handleAPIError(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	var status map[string]interface{}
	if err := json.Unmarshal(body, &status); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	// Display status
	fmt.Printf("Project: %s\n", status["name"])
	fmt.Printf("Status: %s\n", status["status"])
	fmt.Printf("Domain: %s\n", status["domain"])
	fmt.Printf("IP: %s\n", status["ipv4"])
	fmt.Printf("\nReadiness:\n")
	fmt.Printf("  DNS:   %v\n", status["dns_ready"])
	fmt.Printf("  HTTP:  %v\n", status["http_ready"])
	fmt.Printf("  HTTPS: %v\n", status["https_ready"])

	// Display preview URL if ready
	if httpsReady, ok := status["https_ready"].(bool); ok && httpsReady {
		if domain, ok := status["domain"].(string); ok && domain != "" {
			fmt.Printf("\n✓ Preview: https://%s\n", domain)
		}
	} else if httpReady, ok := status["http_ready"].(bool); ok && httpReady {
		if domain, ok := status["domain"].(string); ok && domain != "" {
			fmt.Printf("\n✓ Preview: http://%s (HTTPS pending)\n", domain)
		}
	}

	return nil
}
