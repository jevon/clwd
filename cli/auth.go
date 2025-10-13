package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/term"
)

const defaultAPIURL = "http://localhost:8080"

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

func logout() error {
	config, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if config == nil {
		fmt.Println("Not logged in")
		return nil
	}

	if err := clearConfig(); err != nil {
		return fmt.Errorf("failed to clear config: %w", err)
	}

	fmt.Printf("✓ Logged out from %s\n", config.Email)
	return nil
}
