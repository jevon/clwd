package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// httpClient is a shared HTTP client with timeout to prevent resource leaks
var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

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

// makeAPIRequest makes an authenticated HTTP request to the API.
// The caller MUST close the response body when finished.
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

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// handleAPIError reads error response and returns formatted error
func handleAPIError(resp *http.Response) error {
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var errResp struct {
		Error string `json:"error"`
	}

	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error != "" {
		return fmt.Errorf("API error: %s", errResp.Error)
	}

	return fmt.Errorf("API request failed with status %d", resp.StatusCode)
}
