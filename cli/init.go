package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"time"
)

type initOptions struct {
	name   string
	region string
	size   string
}

func initProject(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: clwd init <project-name> [--region <region>] [--size <size>]")
	}

	opts := initOptions{
		name:   args[0],
		region: "nbg1", // default
		size:   "cx22", // default
	}

	// Parse flags
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--region":
			if i+1 >= len(args) {
				return fmt.Errorf("--region requires a value")
			}
			opts.region = args[i+1]
			i++
		case "--size":
			if i+1 >= len(args) {
				return fmt.Errorf("--size requires a value")
			}
			opts.size = args[i+1]
			i++
		default:
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}

	// Make API request
	reqBody := map[string]string{
		"name":   opts.name,
		"region": opts.region,
		"size":   opts.size,
	}

	resp, err := makeAPIRequest("POST", "/v1/projects/init", reqBody)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return handleAPIError(resp)
	}

	// Parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Project struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Status   string `json:"status"`
			ServerIP string `json:"server_ip"`
			Domain   string `json:"domain"`
		} `json:"project"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	fmt.Printf("✓ Project '%s' created successfully!\n", result.Project.Name)
	fmt.Printf("  ID: %s\n", result.Project.ID)
	fmt.Printf("  IP: %s\n", result.Project.ServerIP)
	if result.Project.Domain != "" {
		fmt.Printf("  Domain: %s (propagating...)\n", result.Project.Domain)
	}

	fmt.Printf("\nConnecting via IP address (SSH)...\n")
	fmt.Printf("Domain will be ready when you exit this session.\n\n")

	// SSH into the server
	cmd := exec.Command("ssh", "app@"+result.Project.ServerIP)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh failed: %w", err)
	}

	// SSH session ended - check if HTTPS is ready
	fmt.Printf("\n\nChecking domain readiness...\n")

	// Poll status for up to 30 seconds
	httpsReady := false
	domain := result.Project.Domain
	for i := 0; i < 6; i++ {
		statusResp, err := makeAPIRequest("GET", fmt.Sprintf("/v1/projects/%s/status", result.Project.ID), nil)
		if err != nil {
			fmt.Printf("Warning: Failed to check status: %v\n", err)
			break
		}
		defer statusResp.Body.Close()

		if statusResp.StatusCode == http.StatusOK {
			statusBody, err := io.ReadAll(statusResp.Body)
			if err == nil {
				var status map[string]interface{}
				if err := json.Unmarshal(statusBody, &status); err == nil {
					if d, ok := status["domain"].(string); ok {
						domain = d
					}
					if ready, ok := status["https_ready"].(bool); ok && ready {
						httpsReady = true
						break
					}
				}
			}
		}
		statusResp.Body.Close()

		if i < 5 {
			time.Sleep(5 * time.Second)
		}
	}

	// Display preview URL
	if httpsReady && domain != "" {
		fmt.Printf("\n✓ Preview: https://%s\n", domain)
	} else if domain != "" {
		fmt.Printf("\n✓ Preview: http://%s (HTTPS pending)\n", domain)
		fmt.Printf("  Run 'clwd status %s' to check HTTPS availability\n", result.Project.Name)
	}

	return nil
}
