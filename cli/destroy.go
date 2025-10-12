package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func destroyProject(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: clwd destroy <project-name-or-id> [--force]")
	}

	projectNameOrID := args[0]
	force := false

	// Parse flags
	for i := 1; i < len(args); i++ {
		if args[i] == "--force" {
			force = true
		} else {
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}

	// Get project details
	project, err := findProject(projectNameOrID)
	if err != nil {
		return err
	}

	// Confirm destruction unless --force
	if !force {
		fmt.Printf("Warning: This will permanently destroy project '%s'\n", project.Name)
		fmt.Printf("  ID: %s\n", project.ID)
		fmt.Printf("  IP: %s\n", project.ServerIP)
		fmt.Print("\nType the project name to confirm: ")

		reader := bufio.NewReader(os.Stdin)
		confirmation, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read confirmation: %w", err)
		}

		confirmation = strings.TrimSpace(confirmation)
		if confirmation != project.Name {
			return fmt.Errorf("confirmation failed: '%s' does not match '%s'", confirmation, project.Name)
		}
	}

	// Make destroy request
	resp, err := makeAPIRequest("POST", "/v1/projects/"+project.ID+"/destroy", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return handleAPIError(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Message string `json:"message"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	fmt.Printf("✓ Project destroyed: %s\n", project.Name)

	return nil
}
