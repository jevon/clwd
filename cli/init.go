package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
		} `json:"project"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	fmt.Printf("✓ Project created: %s\n", result.Project.Name)
	fmt.Printf("  ID: %s\n", result.Project.ID)
	fmt.Printf("  Status: %s\n", result.Project.Status)
	fmt.Printf("  IP: %s\n", result.Project.ServerIP)
	fmt.Printf("\nRun 'clwd list' to see all projects\n")

	return nil
}
