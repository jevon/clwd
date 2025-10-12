package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func logsProject(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: clwd logs <project-name-or-id>")
	}

	projectNameOrID := args[0]

	// Get project to find ID
	project, err := findProject(projectNameOrID)
	if err != nil {
		return err
	}

	// Fetch logs
	resp, err := makeAPIRequest("GET", "/v1/projects/"+project.ID+"/logs", nil)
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
		ProjectID string   `json:"project_id"`
		Logs      []string `json:"logs"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	fmt.Printf("Logs for project: %s\n", project.Name)
	fmt.Println("---")

	if len(result.Logs) == 0 {
		fmt.Println("No logs available")
		return nil
	}

	for _, log := range result.Logs {
		fmt.Println(log)
	}

	return nil
}
