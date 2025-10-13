package dns

import "context"

// Provider defines the interface for DNS operations
type Provider interface {
	// CreateRecord creates an A record for subdomain pointing to ipv4
	// subdomain: full subdomain e.g., "myproject.a231" (will become "myproject.a231.clwd.ai")
	// ipv4: e.g., "1.2.3.4"
	// Returns full domain (e.g., "myproject.a231.clwd.ai") and error
	CreateRecord(ctx context.Context, subdomain, ipv4 string) (string, error)

	// DeleteRecord deletes the A record for subdomain
	// subdomain: full subdomain e.g., "myproject.a231"
	DeleteRecord(ctx context.Context, subdomain string) error

	// CheckPropagation verifies DNS record is resolvable
	CheckPropagation(ctx context.Context, domain, expectedIP string) (bool, error)
}
