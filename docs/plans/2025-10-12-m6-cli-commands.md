# M6 CLI Commands Implementation Plan

> **For Claude:** Use `${SUPERPOWERS_SKILLS_ROOT}/skills/collaboration/executing-plans/SKILL.md` to implement this plan task-by-task.

**Goal:** Implement the five core CLI commands (init, list, open, logs, destroy) for managing cloud development environments.

**Architecture:** Sequential implementation with shared API client utilities. Each command is isolated in its own file but shares common authentication and HTTP request handling. All commands require authentication except version/register/login/logout.

**Tech Stack:** Go 1.21+, existing gorilla/mux API, golang.org/x/term for terminal output

---

## Task 1: Shared API Client Infrastructure

**Files:**
- Create: `cli/api.go`
- Modify: `cli/config.go` (add APIURL accessor if needed)

**Step 1: Create api.go with helper functions**

Create `cli/api.go`:

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// getAPIURL returns the API URL from config or environment
func getAPIURL() (string, error) {
	config, err := loadConfig()
	if err != nil {
		return "", err
	}
	if config != nil && config.APIURL != "" {
		return config.APIURL, nil
	}

	apiURL := os.Getenv("CLWD_API_URL")
	if apiURL == "" {
		apiURL = defaultAPIURL
	}
	return apiURL, nil
}

// requireAuth checks if user is logged in and returns config
func requireAuth() (*Config, error) {
	config, err := loadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	if config == nil || config.APIKey == "" {
		return nil, fmt.Errorf("not logged in. Please run 'clwd login <email>' first")
	}

	return config, nil
}

// makeAPIRequest makes an authenticated HTTP request to the API
func makeAPIRequest(method, path string, body interface{}) (*http.Response, error) {
	config, err := requireAuth()
	if err != nil {
		return nil, err
	}

	apiURL, err := getAPIURL()
	if err != nil {
		return nil, err
	}

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, apiURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+config.APIKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{}
	resp, err := http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// handleAPIError reads error response and returns formatted error
func handleAPIError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)

	var errResp struct {
		Error string `json:"error"`
	}

	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error != "" {
		return fmt.Errorf("API error: %s", errResp.Error)
	}

	return fmt.Errorf("API request failed with status %d", resp.StatusCode)
}
```

**Step 2: Build and verify no compilation errors**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds with no errors

**Step 3: Commit**

```bash
git add cli/api.go
git commit -m "feat(cli): add shared API client infrastructure"
```

---

## Task 2: Implement clwd init

**Files:**
- Create: `cli/init.go`
- Modify: `cli/main.go` (add init case to switch statement)

**Step 1: Create init.go with init command**

Create `cli/init.go`:

```go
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
```

**Step 2: Update main.go to handle init command**

Edit `cli/main.go`, add to switch statement after logout case:

```go
	case "init":
		if err := initProject(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
```

**Step 3: Build and test**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds

**Step 4: Test init command (requires API server running)**

Run: `./clwd init test-project --region nbg1 --size cx22`

Expected: Creates project and displays ID, status, IP

**Step 5: Commit**

```bash
git add cli/init.go cli/main.go
git commit -m "feat(cli): implement clwd init command"
```

---

## Task 3: Implement clwd list

**Files:**
- Create: `cli/list.go`
- Modify: `cli/main.go` (add list case)

**Step 1: Create list.go with list command**

Create `cli/list.go`:

```go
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
```

**Step 2: Update main.go to handle list command**

Edit `cli/main.go`, add to switch statement:

```go
	case "list":
		if err := listProjects(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
```

**Step 3: Build and test**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds

**Step 4: Test list command**

Run: `./clwd list`

Expected: Displays table of projects or "No projects found"

**Step 5: Commit**

```bash
git add cli/list.go cli/main.go
git commit -m "feat(cli): implement clwd list command"
```

---

## Task 4: Implement clwd open

**Files:**
- Create: `cli/open.go`
- Modify: `cli/main.go` (add open case)

**Step 1: Create open.go with open command**

Create `cli/open.go`:

```go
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
```

**Step 2: Update main.go to handle open command**

Edit `cli/main.go`, add to switch statement:

```go
	case "open":
		if err := openProject(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
```

**Step 3: Build and test**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds

**Step 4: Test open command with --print flag**

Run: `./clwd open test-project --print`

Expected: Prints SSH command without executing

**Step 5: Commit**

```bash
git add cli/open.go cli/main.go
git commit -m "feat(cli): implement clwd open command"
```

---

## Task 5: Implement clwd logs

**Files:**
- Create: `cli/logs.go`
- Modify: `cli/main.go` (add logs case)

**Step 1: Create logs.go with logs command**

Create `cli/logs.go`:

```go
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
```

**Step 2: Update main.go to handle logs command**

Edit `cli/main.go`, add to switch statement:

```go
	case "logs":
		if err := logsProject(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
```

**Step 3: Build and test**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds

**Step 4: Test logs command**

Run: `./clwd logs test-project`

Expected: Displays logs or "Stub: Log aggregation not yet implemented"

**Step 5: Commit**

```bash
git add cli/logs.go cli/main.go
git commit -m "feat(cli): implement clwd logs command"
```

---

## Task 6: Implement clwd destroy

**Files:**
- Create: `cli/destroy.go`
- Modify: `cli/main.go` (add destroy case)

**Step 1: Create destroy.go with destroy command**

Create `cli/destroy.go`:

```go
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
```

**Step 2: Update main.go to handle destroy command**

Edit `cli/main.go`, add to switch statement:

```go
	case "destroy":
		if err := destroyProject(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
```

**Step 3: Build and test**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds

**Step 4: Test destroy command with --force**

Run: `./clwd destroy test-project --force`

Expected: Destroys project without confirmation

**Step 5: Commit**

```bash
git add cli/destroy.go cli/main.go
git commit -m "feat(cli): implement clwd destroy command"
```

---

## Task 7: Update printUsage in main.go

**Files:**
- Modify: `cli/main.go`

**Step 1: Update printUsage to reflect implemented commands**

The `printUsage()` function already lists these commands, but verify they're accurate. The existing output should be:

```go
func printUsage() {
	fmt.Println("clwd - Cloud Development Environment CLI")
	fmt.Printf("Version: %s\n", version)
	fmt.Println("\nCommands:")
	fmt.Println("  register <email>  Register a new account")
	fmt.Println("  login <email>     Login to your account")
	fmt.Println("  logout            Logout from your account")
	fmt.Println("  init              Create a new cloud development environment")
	fmt.Println("  list              List all environments")
	fmt.Println("  open              SSH into an environment")
	fmt.Println("  logs              View environment logs")
	fmt.Println("  destroy           Destroy an environment")
	fmt.Println("\nRun 'clwd <command> --help' for more information")
}
```

**Step 2: Verify the usage text is correct**

Run: `./clwd`

Expected: Shows help with all commands listed

**Step 3: Commit if changes made**

```bash
git add cli/main.go
git commit -m "docs(cli): update usage text"
```

---

## Task 8: End-to-End Testing

**Step 1: Start API server**

Run: `cd /Users/jevon/Projects/clwd && HETZNER_TOKEN=<token> ./clwd-api`

Expected: API starts on port 8080

**Step 2: Test full workflow**

```bash
# Register/login if needed
./clwd register test@example.com

# Create a project
./clwd init e2e-test --region nbg1 --size cx22

# List projects
./clwd list

# View project details (logs)
./clwd logs e2e-test

# Print SSH command
./clwd open e2e-test --print

# Destroy project
./clwd destroy e2e-test --force

# Verify it's gone
./clwd list
```

Expected: All commands work without errors

**Step 3: Document any issues found**

Create notes of any bugs or UX issues to address in follow-up tasks

**Step 4: Final commit**

```bash
git add .
git commit -m "test: verify M6 CLI commands end-to-end"
```

---

## Completion Checklist

- [ ] Task 1: Shared API client infrastructure (api.go)
- [ ] Task 2: clwd init command
- [ ] Task 3: clwd list command
- [ ] Task 4: clwd open command
- [ ] Task 5: clwd logs command
- [ ] Task 6: clwd destroy command
- [ ] Task 7: Update usage text
- [ ] Task 8: End-to-end testing

---

## Notes

**Authentication:** All commands except version/register/login/logout require authentication. The `requireAuth()` function checks for valid config and API key.

**Error Handling:** Consistent error messages via `handleAPIError()`. All commands exit with code 1 on error.

**Project Lookup:** The `findProject()` function tries ID lookup first, then falls back to name-based search for better UX.

**SSH:** The `open` command uses `exec.Command` to run SSH interactively, inheriting stdin/stdout/stderr for proper terminal experience.

**Testing:** Manual testing with running API server. No unit tests in this task (V1 scope limitation).

**Future Enhancements:**
- Add `--wait` flag to `init` for polling until ready (M7)
- Add `--follow` flag to `logs` for streaming (future)
- Add `--json` output format for scripting (future)
- Better table formatting for `list` (consider tabwriter)
