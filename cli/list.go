package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func listProjects(args []string) error {
	resp, err := makeAPIRequest("GET", "/v1/projects", nil)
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
		Projects []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Status   string `json:"status"`
			ServerIP string `json:"server_ip"`
			Region   string `json:"region"`
			Size     string `json:"size"`
			Created  string `json:"created"`
		} `json:"projects"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Projects) == 0 {
		fmt.Println("No projects found. Run 'clwd init <name>' to create one.")
		return nil
	}

	// Print table header
	fmt.Println("NAME                 STATUS          REGION  SIZE   IP              ID")
	fmt.Println(strings.Repeat("-", 85))

	// Print each project
	for _, p := range result.Projects {
		fmt.Printf("%-20s %-15s %-7s %-6s %-15s %s\n",
			truncate(p.Name, 20),
			p.Status,
			p.Region,
			p.Size,
			p.ServerIP,
			truncate(p.ID, 12)+"...",
		)
	}

	return nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
