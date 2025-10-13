package models

import "time"

type ProjectStatus string

const (
	StatusProvisioning ProjectStatus = "provisioning"
	StatusBootstrapping ProjectStatus = "bootstrapping"
	StatusReady        ProjectStatus = "ready"
	StatusError        ProjectStatus = "error"
	StatusDeleted      ProjectStatus = "deleted"
)

type Project struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	UserID          string        `json:"user_id"`
	Status          ProjectStatus `json:"status"`
	ServerIP        string        `json:"server_ip,omitempty"`
	ServerID        string        `json:"server_id,omitempty"`
	Region          string        `json:"region"`
	Size            string        `json:"size"`
	BootstrapToken  string        `json:"-"` // Never expose in API
	Domain          string        `json:"domain,omitempty"`
	Subdomain       string        `json:"subdomain,omitempty"`
	DNSReady        bool          `json:"dns_ready"`
	HTTPReady       bool          `json:"http_ready"`
	HTTPSReady      bool          `json:"https_ready"`
	Created         time.Time     `json:"created"`
	Updated         time.Time     `json:"updated"`
}

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // Never expose in API
	APIKey       string    `json:"-"` // Never expose in API
	Created      time.Time `json:"created"`
}

type BootstrapToken struct {
	Token     string    `json:"token"`
	ProjectID string    `json:"project_id"`
	ExpiresAt time.Time `json:"expires_at"`
	Used      bool      `json:"used"`
	Created   time.Time `json:"created"`
}

type ProjectCreateRequest struct {
	Name    string `json:"name"`
	Region  string `json:"region,omitempty"`
	Size    string `json:"size,omitempty"`
}

type ProjectResponse struct {
	Project *Project `json:"project"`
}

type ProjectListResponse struct {
	Projects []Project `json:"projects"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	APIKey string `json:"api_key"`
	Email  string `json:"email"`
}
