package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"syscall"

	"golang.org/x/term"
)

const defaultAPIURL = "http://localhost:8080"

func register(email string) error {
	fmt.Print("Password: ")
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

	fmt.Printf("✓ Successfully registered and logged in as %s\n", email)
	return nil
}

func login(email string) error {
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
