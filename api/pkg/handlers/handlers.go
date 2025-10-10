package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/jevon/clwd/api/pkg/auth"
	"github.com/jevon/clwd/api/pkg/database"
	"github.com/jevon/clwd/api/pkg/models"
	"github.com/jevon/clwd/api/pkg/provider"
)

type Handler struct {
	db       *database.DB
	provider provider.Provider
}

func New(db *database.DB, provider provider.Provider) *Handler {
	return &Handler{
		db:       db,
		provider: provider,
	}
}

// HealthCheck handles GET /healthz
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// Version handles GET /version
func (h *Handler) Version(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"version": "0.1.0-dev"})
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

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": string(project.Status)})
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

func respondError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(models.ErrorResponse{Error: message})
}
