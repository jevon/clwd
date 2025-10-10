package provider

import "github.com/jevon/clwd/api/pkg/models"

// Provider defines the interface for cloud provider operations
type Provider interface {
	// CreateServer creates a new server instance
	CreateServer(project *models.Project) (serverID string, serverIP string, err error)

	// DeleteServer deletes a server instance
	DeleteServer(serverID string) error

	// GetServerStatus retrieves the current status of a server
	GetServerStatus(serverID string) (string, error)
}

// StubProvider implements Provider interface for testing without actual cloud resources
type StubProvider struct{}

func NewStubProvider() *StubProvider {
	return &StubProvider{}
}

func (p *StubProvider) CreateServer(project *models.Project) (string, string, error) {
	// Stub implementation: return fake server details
	return "stub-server-12345", "192.0.2.1", nil
}

func (p *StubProvider) DeleteServer(serverID string) error {
	// Stub implementation: always succeeds
	return nil
}

func (p *StubProvider) GetServerStatus(serverID string) (string, error) {
	// Stub implementation: always return running
	return "running", nil
}
