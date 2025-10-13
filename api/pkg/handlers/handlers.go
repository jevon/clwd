package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/gorilla/mux"
	"github.com/jevon/clwd/api/pkg/auth"
	"github.com/jevon/clwd/api/pkg/database"
	"github.com/jevon/clwd/api/pkg/dns"
	"github.com/jevon/clwd/api/pkg/models"
	"github.com/jevon/clwd/api/pkg/provider"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	db       *database.DB
	provider provider.Provider
	dns      dns.Provider
}

func New(db *database.DB, provider provider.Provider, dnsProv dns.Provider) *Handler {
	return &Handler{
		db:       db,
		provider: provider,
		dns:      dnsProv,
	}
}

// HealthCheck handles GET /healthz
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Check database connectivity
	if err := h.db.Ping(); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"status": "unhealthy", "error": "Database unavailable"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// Version handles GET /version
func (h *Handler) Version(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"version": "0.1.0-dev"})
}

// Register handles POST /auth/register
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate email format
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(req.Email) {
		respondError(w, "Invalid email format", http.StatusBadRequest)
		return
	}

	// Validate password length
	if len(req.Password) < 8 {
		respondError(w, "Password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	// Check if user already exists
	existingUser, err := h.db.GetUserByEmail(req.Email)
	if err != nil {
		respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if existingUser != nil {
		respondError(w, "Email already registered", http.StatusConflict)
		return
	}

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		respondError(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// Create user
	user := &models.User{
		ID:           generateID(),
		Email:        req.Email,
		PasswordHash: string(passwordHash),
		APIKey:       generateToken(),
		Created:      time.Now(),
	}

	if err := h.db.CreateUser(user); err != nil {
		respondError(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.AuthResponse{
		APIKey: user.APIKey,
		Email:  user.Email,
	})
}

// Login handles POST /auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get user by email
	user, err := h.db.GetUserByEmail(req.Email)
	if err != nil {
		respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if user == nil {
		respondError(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		respondError(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.AuthResponse{
		APIKey: user.APIKey,
		Email:  user.Email,
	})
}

// CreateProject handles POST /v1/projects/init
func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUser(r)
	if user == nil {
		respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.ProjectCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		respondError(w, "Project name is required", http.StatusBadRequest)
		return
	}

	// Set defaults
	if req.Region == "" {
		req.Region = "nbg1"
	}
	if req.Size == "" {
		req.Size = "cx22"
	}

	project := &models.Project{
		ID:             generateID(),
		Name:           req.Name,
		UserID:         user.ID,
		Status:         models.StatusProvisioning,
		Region:         req.Region,
		Size:           req.Size,
		BootstrapToken: generateToken(),
		Created:        time.Now(),
		Updated:        time.Now(),
	}

	// Create server via provider
	serverID, serverIP, err := h.provider.CreateServer(project)
	if err != nil {
		respondError(w, fmt.Sprintf("Failed to create server: %v", err), http.StatusInternalServerError)
		return
	}

	project.ServerID = serverID
	project.ServerIP = serverIP
	project.Status = models.StatusBootstrapping

	// Generate random short string for subdomain uniqueness (4 chars alphanumeric)
	randomSuffix := generateRandomString(4)
	subdomain := fmt.Sprintf("%s.%s", req.Name, randomSuffix)

	// Create DNS record
	ctx := r.Context()
	domain, err := h.dns.CreateRecord(ctx, subdomain, serverIP)
	if err != nil {
		// DNS creation failed - clean up server
		log.Printf("DNS creation failed for project %s, cleaning up server: %v", req.Name, err)
		if destroyErr := h.provider.DeleteServer(serverID); destroyErr != nil {
			log.Printf("Failed to clean up server after DNS error: %v", destroyErr)
		}
		respondError(w, fmt.Sprintf("Failed to create DNS record: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("Created DNS record: %s -> %s", domain, serverIP)
	project.Domain = domain
	project.Subdomain = subdomain

	// Save project to database
	if err := h.db.CreateProject(project); err != nil {
		respondError(w, "Failed to save project", http.StatusInternalServerError)
		return
	}

	// Create bootstrap token
	bootstrapToken := &models.BootstrapToken{
		Token:     project.BootstrapToken,
		ProjectID: project.ID,
		ExpiresAt: time.Now().Add(30 * time.Minute),
		Used:      false,
		Created:   time.Now(),
	}
	if err := h.db.CreateBootstrapToken(bootstrapToken); err != nil {
		respondError(w, "Failed to create bootstrap token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.ProjectResponse{Project: project})
}

// ListProjects handles GET /v1/projects
func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUser(r)
	if user == nil {
		respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	projects, err := h.db.ListProjects(user.ID)
	if err != nil {
		respondError(w, "Failed to list projects", http.StatusInternalServerError)
		return
	}

	if projects == nil {
		projects = []models.Project{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.ProjectListResponse{Projects: projects})
}

// GetProject handles GET /v1/projects/{id}
func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUser(r)
	if user == nil {
		respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	projectID := vars["id"]

	project, err := h.db.GetProject(projectID)
	if err != nil {
		respondError(w, "Failed to get project", http.StatusInternalServerError)
		return
	}

	if project == nil {
		respondError(w, "Project not found", http.StatusNotFound)
		return
	}

	if project.UserID != user.ID {
		respondError(w, "Forbidden", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.ProjectResponse{Project: project})
}

// GetProjectStatus handles GET /v1/projects/{id}/status
func (h *Handler) GetProjectStatus(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUser(r)
	if user == nil {
		respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	projectID := vars["id"]

	project, err := h.db.GetProject(projectID)
	if err != nil {
		respondError(w, "Failed to get project", http.StatusInternalServerError)
		return
	}

	if project == nil {
		respondError(w, "Project not found", http.StatusNotFound)
		return
	}

	if project.UserID != user.ID {
		respondError(w, "Forbidden", http.StatusForbidden)
		return
	}

	ctx := r.Context()

	// Check DNS propagation
	dnsReady := project.DNSReady
	if !dnsReady && project.Domain != "" {
		propagated, err := h.dns.CheckPropagation(ctx, project.Domain, project.ServerIP)
		if err == nil && propagated {
			dnsReady = true
			// Update database
			if err := h.db.UpdateProjectReadiness(projectID, true, false, false); err != nil {
				log.Printf("Failed to update DNS readiness: %v", err)
			}
		}
	}

	// Check HTTP reachability
	httpReady := project.HTTPReady
	if dnsReady && !httpReady && project.Domain != "" {
		if checkHTTP(ctx, project.Domain) {
			httpReady = true
			// Update database
			if err := h.db.UpdateProjectReadiness(projectID, dnsReady, true, false); err != nil {
				log.Printf("Failed to update HTTP readiness: %v", err)
			}
		}
	}

	// Check HTTPS reachability
	httpsReady := project.HTTPSReady
	if httpReady && !httpsReady && project.Domain != "" {
		if checkHTTPS(ctx, project.Domain) {
			httpsReady = true
			// Update database
			if err := h.db.UpdateProjectReadiness(projectID, dnsReady, httpReady, true); err != nil {
				log.Printf("Failed to update HTTPS readiness: %v", err)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"project_id":   project.ID,
		"name":         project.Name,
		"status":       project.Status,
		"domain":       project.Domain,
		"ipv4":         project.ServerIP,
		"dns_ready":    dnsReady,
		"http_ready":   httpReady,
		"https_ready":  httpsReady,
	})
}

// DestroyProject handles POST /v1/projects/{id}/destroy
func (h *Handler) DestroyProject(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUser(r)
	if user == nil {
		respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	projectID := vars["id"]

	project, err := h.db.GetProject(projectID)
	if err != nil {
		respondError(w, "Failed to get project", http.StatusInternalServerError)
		return
	}

	if project == nil {
		respondError(w, "Project not found", http.StatusNotFound)
		return
	}

	if project.UserID != user.ID {
		respondError(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Delete server via provider
	if project.ServerID != "" {
		if err := h.provider.DeleteServer(project.ServerID); err != nil {
			respondError(w, fmt.Sprintf("Failed to delete server: %v", err), http.StatusInternalServerError)
			return
		}
	}

	// Delete DNS record if subdomain exists
	if project.Subdomain != "" {
		ctx := r.Context()
		if err := h.dns.DeleteRecord(ctx, project.Subdomain); err != nil {
			log.Printf("Failed to delete DNS record for %s: %v", project.Domain, err)
			// Don't fail the destroy operation if DNS cleanup fails
		} else {
			log.Printf("Deleted DNS record: %s", project.Domain)
		}
	}

	// Update project status
	project.Status = models.StatusDeleted
	if err := h.db.UpdateProject(project); err != nil {
		respondError(w, "Failed to update project", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Project destroyed successfully"})
}

// GetProjectLogs handles GET /v1/projects/{id}/logs
func (h *Handler) GetProjectLogs(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUser(r)
	if user == nil {
		respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	projectID := vars["id"]

	project, err := h.db.GetProject(projectID)
	if err != nil {
		respondError(w, "Failed to get project", http.StatusInternalServerError)
		return
	}

	if project == nil {
		respondError(w, "Project not found", http.StatusNotFound)
		return
	}

	if project.UserID != user.ID {
		respondError(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Stub implementation: return placeholder logs
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"project_id": projectID,
		"logs":       []string{"Stub: Log aggregation not yet implemented"},
	})
}

// GetBootstrapScript handles GET /bootstrap/{token}
// This endpoint is called by the newly provisioned instance to get its bootstrap script
func (h *Handler) GetBootstrapScript(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	token := vars["token"]

	// Validate bootstrap token
	bootstrapToken, err := h.db.GetBootstrapToken(token)
	if err != nil {
		respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if bootstrapToken == nil {
		respondError(w, "Invalid bootstrap token", http.StatusUnauthorized)
		return
	}

	if bootstrapToken.Used {
		respondError(w, "Bootstrap token already used", http.StatusUnauthorized)
		return
	}

	if time.Now().After(bootstrapToken.ExpiresAt) {
		respondError(w, "Bootstrap token expired", http.StatusUnauthorized)
		return
	}

	// Get project details
	project, err := h.db.GetProject(bootstrapToken.ProjectID)
	if err != nil {
		respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if project == nil {
		respondError(w, "Project not found", http.StatusNotFound)
		return
	}

	// Mark token as used
	if err := h.db.MarkBootstrapTokenUsed(token); err != nil {
		respondError(w, "Failed to mark token as used", http.StatusInternalServerError)
		return
	}

	// Generate bootstrap script
	script := generateBootstrapScript(project)

	w.Header().Set("Content-Type", "text/x-shellscript")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(script))
}

// ReportBootstrapComplete handles POST /bootstrap/{token}/complete
// This endpoint is called by the bootstrap script to report completion
func (h *Handler) ReportBootstrapComplete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	token := vars["token"]

	// Validate bootstrap token
	bootstrapToken, err := h.db.GetBootstrapToken(token)
	if err != nil {
		respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if bootstrapToken == nil {
		respondError(w, "Invalid bootstrap token", http.StatusUnauthorized)
		return
	}

	// Get project
	project, err := h.db.GetProject(bootstrapToken.ProjectID)
	if err != nil {
		respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if project == nil {
		respondError(w, "Project not found", http.StatusNotFound)
		return
	}

	// Update project status to ready
	project.Status = models.StatusReady
	if err := h.db.UpdateProject(project); err != nil {
		respondError(w, "Failed to update project status", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Bootstrap complete"})
}

// Helper functions
func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// generateRandomString generates a random alphanumeric string of given length using crypto/rand
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	rand.Read(b)
	for i := range b {
		b[i] = charset[b[i]%byte(len(charset))]
	}
	return string(b)
}

func respondError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(models.ErrorResponse{Error: message})
}

// Helper function to check HTTP reachability
func checkHTTP(ctx context.Context, domain string) bool {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://%s/", domain), nil)
	if err != nil {
		return false
	}

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode < 500
}

// Helper function to check HTTPS reachability
func checkHTTPS(ctx context.Context, domain string) bool {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("https://%s/", domain), nil)
	if err != nil {
		return false
	}

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode < 500
}

func generateBootstrapScript(project *models.Project) string {
	// This script will be executed by the newly provisioned instance
	// It sets up the environment and reports back to the API
	return fmt.Sprintf(`#!/bin/bash
set -e

# Bootstrap script for project: %s
PROJECT_ID="%s"
PROJECT_NAME="%s"
BOOTSTRAP_TOKEN="%s"
API_URL="${API_URL:-https://api.clwd.run}"

echo "Starting bootstrap for project: $PROJECT_NAME"

# Ensure /app directory has correct permissions
sudo chown -R app:app /app
sudo chmod 755 /app

echo "✓ /app permissions configured"

# Wait for Caddy to be ready
echo "Waiting for Caddy..."
for i in {1..30}; do
    if systemctl is-active --quiet caddy; then
        echo "✓ Caddy is running"
        break
    fi
    sleep 1
done

# Test local health endpoint
if curl -sf http://localhost:80/ > /dev/null 2>&1; then
    echo "✓ Caddy is serving on port 80"
else
    echo "Warning: Caddy health check failed"
fi

# Report bootstrap completion to API
# Note: In M4 we skip this since API is not publicly accessible yet
# This will be enabled in M5 when DNS is configured
# curl -X POST "$API_URL/bootstrap/$BOOTSTRAP_TOKEN/complete"

echo "✓ Bootstrap complete for $PROJECT_NAME"
echo "Project ID: $PROJECT_ID"
echo "Server is ready!"
`, project.Name, project.ID, project.Name, project.BootstrapToken)
}
