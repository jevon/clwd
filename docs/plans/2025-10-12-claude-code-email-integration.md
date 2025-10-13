# Claude Code Email Integration Implementation Plan

> **For Claude:** Use `${SUPERPOWERS_SKILLS_ROOT}/skills/collaboration/executing-plans/SKILL.md` to implement this plan task-by-task.

**Goal:** Integrate Claude Code email auto-detection into authentication flow while requiring Claude Code to be installed.

**Architecture:** Add helper function to read email from `~/.claude.json`, update register/login commands to auto-populate email, add validation that Claude Code is installed.

**Tech Stack:** Go 1.21+, existing auth.go infrastructure

---

## Task 1: Add getClaudeEmail() Helper Function

**Files:**
- Modify: `cli/auth.go`

**Step 1: Add import for encoding/json**

The file already has json imported, verify it's there.

**Step 2: Add getClaudeEmail() function**

Add this function to `cli/auth.go`:

```go
func getClaudeEmail() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	claudeJSON := filepath.Join(home, ".claude.json")
	data, err := os.ReadFile(claudeJSON)
	if err != nil {
		return "", fmt.Errorf("Claude Code not found\n\nclwd requires Claude Code to be installed.\nInstall from: https://claude.com/code")
	}

	var claudeConfig struct {
		OAuthAccount struct {
			EmailAddress string `json:"emailAddress"`
		} `json:"oauthAccount"`
	}

	if err := json.Unmarshal(data, &claudeConfig); err != nil {
		return "", fmt.Errorf("invalid Claude Code configuration")
	}

	if claudeConfig.OAuthAccount.EmailAddress == "" {
		return "", fmt.Errorf("no email found in Claude Code configuration")
	}

	return claudeConfig.OAuthAccount.EmailAddress, nil
}
```

**Step 3: Build and verify compilation**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds with no errors

**Step 4: Commit**

```bash
git add cli/auth.go
git commit -m "feat(cli): add Claude Code email detection"
```

---

## Task 2: Update register() Function

**Files:**
- Modify: `cli/auth.go` (register function)

**Step 1: Update register() to support optional email argument**

Replace the existing `register(email string)` function signature and implementation:

```go
func register(args []string) error {
	var email string

	// If email provided as argument, use it
	if len(args) > 0 {
		email = args[0]
	} else {
		// Otherwise, read from Claude Code
		claudeEmail, err := getClaudeEmail()
		if err != nil {
			return err
		}
		email = claudeEmail
		fmt.Printf("Reading email from Claude Code: %s\n", email)
	}

	fmt.Print("Create password (min 8 chars): ")
	password, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}

	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}

	fmt.Print("Confirm password: ")
	confirmPassword, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}

	if string(password) != string(confirmPassword) {
		return fmt.Errorf("passwords do not match")
	}

	// Prepare request
	reqBody, err := json.Marshal(map[string]string{
		"email":    email,
		"password": string(password),
	})
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// Send request
	apiURL := os.Getenv("CLWD_API_URL")
	if apiURL == "" {
		apiURL = defaultAPIURL
	}

	resp, err := http.Post(apiURL+"/auth/register", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("failed to register: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		var errResp map[string]string
		if err := json.Unmarshal(body, &errResp); err == nil {
			return fmt.Errorf("registration failed: %s", errResp["error"])
		}
		return fmt.Errorf("registration failed with status %d", resp.StatusCode)
	}

	// Parse response
	var authResp struct {
		APIKey string `json:"api_key"`
		Email  string `json:"email"`
	}
	if err := json.Unmarshal(body, &authResp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	// Save config
	config := &Config{
		APIKey: authResp.APIKey,
		APIURL: apiURL,
		Email:  authResp.Email,
	}
	if err := saveConfig(config); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("✓ Successfully registered as %s\n", email)
	return nil
}
```

**Step 2: Build and verify compilation**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds

**Step 3: Commit**

```bash
git add cli/auth.go
git commit -m "feat(cli): update register to auto-detect email from Claude Code"
```

---

## Task 3: Update login() Function

**Files:**
- Modify: `cli/auth.go` (login function)

**Step 1: Update login() to support optional email argument**

Replace the existing `login(email string)` function:

```go
func login(args []string) error {
	var email string

	// If email provided as argument, use it
	if len(args) > 0 {
		email = args[0]
	} else {
		// Otherwise, read from Claude Code
		claudeEmail, err := getClaudeEmail()
		if err != nil {
			return err
		}
		email = claudeEmail
		fmt.Printf("Reading email from Claude Code: %s\n", email)
	}

	fmt.Print("Password: ")
	password, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}

	// Prepare request
	reqBody, err := json.Marshal(map[string]string{
		"email":    email,
		"password": string(password),
	})
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// Send request
	apiURL := os.Getenv("CLWD_API_URL")
	if apiURL == "" {
		apiURL = defaultAPIURL
	}

	resp, err := http.Post(apiURL+"/auth/login", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("failed to login: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		if err := json.Unmarshal(body, &errResp); err == nil {
			return fmt.Errorf("login failed: %s", errResp["error"])
		}
		return fmt.Errorf("login failed with status %d", resp.StatusCode)
	}

	// Parse response
	var authResp struct {
		APIKey string `json:"api_key"`
		Email  string `json:"email"`
	}
	if err := json.Unmarshal(body, &authResp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	// Save config
	config := &Config{
		APIKey: authResp.APIKey,
		APIURL: apiURL,
		Email:  authResp.Email,
	}
	if err := saveConfig(config); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("✓ Successfully logged in as %s\n", email)
	return nil
}
```

**Step 2: Build and verify compilation**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds

**Step 3: Commit**

```bash
git add cli/auth.go
git commit -m "feat(cli): update login to auto-detect email from Claude Code"
```

---

## Task 4: Update main.go Command Handlers

**Files:**
- Modify: `cli/main.go`

**Step 1: Update register command handler**

Change the register case in main.go from:

```go
case "register":
	if len(os.Args) < 3 {
		fmt.Println("Usage: clwd register <email>")
		os.Exit(1)
	}
	if err := register(os.Args[2]); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
```

To:

```go
case "register":
	if err := register(os.Args[2:]); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
```

**Step 2: Update login command handler**

Change the login case in main.go from:

```go
case "login":
	if len(os.Args) < 3 {
		fmt.Println("Usage: clwd login <email>")
		os.Exit(1)
	}
	if err := login(os.Args[2]); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
```

To:

```go
case "login":
	if err := login(os.Args[2:]); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
```

**Step 3: Update printUsage() help text**

Update the register and login descriptions in printUsage():

```go
func printUsage() {
	fmt.Println("clwd - Cloud Development Environment CLI")
	fmt.Printf("Version: %s\n", version)
	fmt.Println("\nCommands:")
	fmt.Println("  register [email]    Register a new account (email auto-detected from Claude Code)")
	fmt.Println("  login [email]       Login to your account (email auto-detected from Claude Code)")
	fmt.Println("  logout              Logout from your account")
	fmt.Println("  init <name>         Create a new cloud development environment")
	fmt.Println("  list                List all environments")
	fmt.Println("  open <name>         SSH into an environment")
	fmt.Println("  logs <name>         View environment logs")
	fmt.Println("  destroy <name>      Destroy an environment")
	fmt.Println("  whoami              Show current user")
	fmt.Println("  version             Show version")
}
```

**Step 4: Build and verify compilation**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds

**Step 5: Commit**

```bash
git add cli/main.go
git commit -m "feat(cli): update register/login command handlers for optional email"
```

---

## Task 5: Add whoami Command

**Files:**
- Modify: `cli/main.go`

**Step 1: Add whoami function**

Add this function to `cli/main.go`:

```go
func whoami() error {
	config, err := loadConfig()
	if err != nil {
		return err
	}
	if config == nil {
		return fmt.Errorf("not logged in")
	}
	fmt.Printf("Logged in as: %s\n", config.Email)
	fmt.Printf("API Key: %s...\n", config.APIKey[:12])
	return nil
}
```

**Step 2: Add whoami case to switch statement**

Add this case after the version case in main():

```go
case "whoami":
	if err := whoami(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
```

**Step 3: Build and verify compilation**

Run: `cd /Users/jevon/Projects/clwd && go build -o clwd ./cli`

Expected: Build succeeds

**Step 4: Test whoami command**

Run: `./clwd whoami`

Expected: Shows current logged-in user or "not logged in" error

**Step 5: Commit**

```bash
git add cli/main.go
git commit -m "feat(cli): add whoami command to show current user"
```

---

## Task 6: End-to-End Testing

**Step 1: Test register with auto-detected email**

Run: `./clwd logout` (if logged in)
Run: `./clwd register`

Expected: Reads email from Claude Code, prompts for password

**Step 2: Test register with manual email**

Run: `./clwd logout`
Run: `./clwd register test@example.com`

Expected: Uses provided email, prompts for password

**Step 3: Test login with auto-detected email**

Run: `./clwd logout`
Run: `./clwd login`

Expected: Reads email from Claude Code, prompts for password

**Step 4: Test login with manual email**

Run: `./clwd logout`
Run: `./clwd login test@example.com`

Expected: Uses provided email, prompts for password

**Step 5: Test whoami command**

Run: `./clwd whoami`

Expected: Shows current user email and API key prefix

**Step 6: Test Claude Code validation**

Temporarily rename `~/.claude.json` to test error handling:
Run: `mv ~/.claude.json ~/.claude.json.bak`
Run: `./clwd logout`
Run: `./clwd register`

Expected: Error message about Claude Code not found

Restore: `mv ~/.claude.json.bak ~/.claude.json`

**Step 7: Document results**

Create notes of any bugs or UX issues found

**Step 8: Final commit**

```bash
git add .
git commit -m "test: verify Claude Code email integration end-to-end"
```

---

## Completion Checklist

- [ ] Task 1: Add getClaudeEmail() helper function
- [ ] Task 2: Update register() function
- [ ] Task 3: Update login() function
- [ ] Task 4: Update main.go command handlers
- [ ] Task 5: Add whoami command
- [ ] Task 6: End-to-end testing

---

## Notes

**Claude Code Detection:** The implementation reads `~/.claude.json` and extracts the `oauthAccount.emailAddress` field. If the file doesn't exist or the field is missing, clear error messages guide the user to install Claude Code.

**Backwards Compatibility:** The email argument is now optional for both register and login commands. If provided, it overrides the auto-detected email.

**Error Handling:** All error paths include helpful messages pointing users to https://claude.com/code if Claude Code is not detected.

**Security:** Password is still required, preventing account impersonation even if someone creates a fake `~/.claude.json` file.
