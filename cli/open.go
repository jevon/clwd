package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
)

func openProject(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: clwd open <project-name-or-id> [--print]")
	}

	projectNameOrID := args[0]
	printOnly := false

	// Parse flags
	for i := 1; i < len(args); i++ {
		if args[i] == "--print" {
			printOnly = true
		} else {
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}

	// Get project details
	project, err := findProject(projectNameOrID)
	if err != nil {
		return err
	}

	if project.ServerIP == "" {
		return fmt.Errorf("project %s has no IP address yet", project.Name)
	}

	sshCommand := fmt.Sprintf("ssh app@%s", project.ServerIP)

	if printOnly {
		fmt.Println(sshCommand)
		return nil
	}

	// Execute SSH
	fmt.Printf("Connecting to %s (%s)...\n", project.Name, project.ServerIP)

	cmd := exec.Command("ssh", "app@"+project.ServerIP)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh failed: %w", err)
	}

	return nil
}

func findProject(nameOrID string) (*projectInfo, error) {
	// First try to get by ID
	resp, err := makeAPIRequest("GET", "/v1/projects/"+nameOrID, nil)
	if err == nil && resp.StatusCode == http.StatusOK {
		defer resp.Body.Close()
		return parseProject(resp)
	}
	if resp != nil {
		resp.Body.Close()
	}

	// If not found by ID, list all projects and find by name
	resp, err = makeAPIRequest("GET", "/v1/projects", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, handleAPIError(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Projects []projectInfo `json:"projects"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Find by name
	for _, p := range result.Projects {
		if p.Name == nameOrID {
			return &p, nil
		}
	}

	return nil, fmt.Errorf("project not found: %s", nameOrID)
}

type projectInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	ServerIP string `json:"server_ip"`
	Region   string `json:"region"`
	Size     string `json:"size"`
}

func parseProject(resp *http.Response) (*projectInfo, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Project projectInfo `json:"project"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result.Project, nil
}
