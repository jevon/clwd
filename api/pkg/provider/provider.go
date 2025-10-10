package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/jevon/clwd/api/pkg/models"
)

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

// HetznerProvider implements Provider interface for Hetzner Cloud
type HetznerProvider struct {
	client *hcloud.Client
}

func NewHetznerProvider(token string) *HetznerProvider {
	return &HetznerProvider{
		client: hcloud.NewClient(hcloud.WithToken(token)),
	}
}

func (p *HetznerProvider) CreateServer(project *models.Project) (string, string, error) {
	ctx := context.Background()

	// Get snapshot by ID (created in M1: snapshot ID 323788435)
	// TODO: Make snapshot ID configurable via environment variable
	snapshot, _, err := p.client.Image.GetByID(ctx, 323788435)
	if err != nil {
		return "", "", fmt.Errorf("failed to get snapshot: %w", err)
	}
	if snapshot == nil {
		return "", "", fmt.Errorf("snapshot ID 323788435 not found")
	}

	// Get server type
	serverType, _, err := p.client.ServerType.GetByName(ctx, project.Size)
	if err != nil {
		return "", "", fmt.Errorf("failed to get server type: %w", err)
	}
	if serverType == nil {
		return "", "", fmt.Errorf("server type '%s' not found", project.Size)
	}

	// Get location
	location, _, err := p.client.Location.GetByName(ctx, project.Region)
	if err != nil {
		return "", "", fmt.Errorf("failed to get location: %w", err)
	}
	if location == nil {
		return "", "", fmt.Errorf("location '%s' not found", project.Region)
	}

	// Create cloud-init user-data with embedded bootstrap script
	// M4: Bootstrap script embedded in cloud-init
	// M5: Will update to download from API endpoint when DNS is configured
	userData := fmt.Sprintf(`#cloud-config
write_files:
  - path: /var/log/clwd-bootstrap.log
    owner: root:root
    permissions: '0644'
    content: |
      Bootstrap starting for project: %s

runcmd:
  - |
    #!/bin/bash
    set -e
    echo "Starting bootstrap for project: %s" | tee -a /var/log/clwd-bootstrap.log

    # Ensure /app directory has correct permissions
    chown -R app:app /app
    chmod 755 /app
    echo "✓ /app permissions configured" | tee -a /var/log/clwd-bootstrap.log

    # Wait for Caddy to be ready
    echo "Waiting for Caddy..." | tee -a /var/log/clwd-bootstrap.log
    for i in {1..30}; do
        if systemctl is-active --quiet caddy; then
            echo "✓ Caddy is running" | tee -a /var/log/clwd-bootstrap.log
            break
        fi
        sleep 1
    done

    # Test local health endpoint
    if curl -sf http://localhost:80/ > /dev/null 2>&1; then
        echo "✓ Caddy is serving on port 80" | tee -a /var/log/clwd-bootstrap.log
    else
        echo "Warning: Caddy health check failed" | tee -a /var/log/clwd-bootstrap.log
    fi

    echo "✓ Bootstrap complete for %s" | tee -a /var/log/clwd-bootstrap.log
    echo "Project ID: %s" | tee -a /var/log/clwd-bootstrap.log
    echo "Server is ready!" | tee -a /var/log/clwd-bootstrap.log
`, project.Name, project.Name, project.Name, project.ID)

	// Create server
	result, _, err := p.client.Server.Create(ctx, hcloud.ServerCreateOpts{
		Name:       fmt.Sprintf("clwd-%s", project.ID),
		ServerType: serverType,
		Image:      snapshot,
		Location:   location,
		UserData:   userData,
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to create server: %w", err)
	}

	serverID := fmt.Sprintf("%d", result.Server.ID)

	// Poll until server is running (with timeout)
	timeout := time.After(5 * time.Minute)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return serverID, "", fmt.Errorf("timeout waiting for server to become running")
		case <-ticker.C:
			server, _, err := p.client.Server.GetByID(ctx, result.Server.ID)
			if err != nil {
				return serverID, "", fmt.Errorf("failed to get server status: %w", err)
			}

			if server.Status == hcloud.ServerStatusRunning {
				// Server is running, get public IPv4
				if server.PublicNet.IPv4.IP != nil {
					return serverID, server.PublicNet.IPv4.IP.String(), nil
				}
				return serverID, "", fmt.Errorf("server running but no IPv4 address assigned")
			}
		}
	}
}

func (p *HetznerProvider) DeleteServer(serverID string) error {
	ctx := context.Background()

	// Parse server ID
	var id int64
	_, err := fmt.Sscanf(serverID, "%d", &id)
	if err != nil {
		return fmt.Errorf("invalid server ID: %w", err)
	}

	// Get server (to check if it exists)
	server, _, err := p.client.Server.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get server: %w", err)
	}

	// Idempotent: if server doesn't exist, consider it already deleted
	if server == nil {
		return nil
	}

	// Delete server
	_, _, err = p.client.Server.DeleteWithResult(ctx, server)
	if err != nil {
		return fmt.Errorf("failed to delete server: %w", err)
	}

	return nil
}

func (p *HetznerProvider) GetServerStatus(serverID string) (string, error) {
	ctx := context.Background()

	// Parse server ID
	var id int64
	_, err := fmt.Sscanf(serverID, "%d", &id)
	if err != nil {
		return "", fmt.Errorf("invalid server ID: %w", err)
	}

	// Get server
	server, _, err := p.client.Server.GetByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("failed to get server: %w", err)
	}

	if server == nil {
		return "deleted", nil
	}

	return string(server.Status), nil
}
