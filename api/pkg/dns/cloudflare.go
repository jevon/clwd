package dns

import (
	"context"
	"fmt"
	"net"

	"github.com/cloudflare/cloudflare-go"
)

type CloudflareProvider struct {
	client *cloudflare.API
	zoneID string
	domain string // e.g., "clwd.ai"
}

func NewCloudflareProvider(apiToken, zoneID, domain string) (*CloudflareProvider, error) {
	client, err := cloudflare.NewWithAPIToken(apiToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create Cloudflare client: %w", err)
	}

	return &CloudflareProvider{
		client: client,
		zoneID: zoneID,
		domain: domain,
	}, nil
}

func (c *CloudflareProvider) CreateRecord(ctx context.Context, subdomain, ipv4 string) (string, error) {
	fullDomain := fmt.Sprintf("%s.%s", subdomain, c.domain)

	params := cloudflare.CreateDNSRecordParams{
		Type:    "A",
		Name:    fullDomain,
		Content: ipv4,
		TTL:     300,
		Proxied: cloudflare.BoolPtr(false), // No orange cloud - direct to origin
	}

	_, err := c.client.CreateDNSRecord(ctx, cloudflare.ZoneIdentifier(c.zoneID), params)
	if err != nil {
		return "", fmt.Errorf("failed to create DNS record: %w", err)
	}

	return fullDomain, nil
}

func (c *CloudflareProvider) DeleteRecord(ctx context.Context, subdomain string) error {
	fullDomain := fmt.Sprintf("%s.%s", subdomain, c.domain)

	// List records to find the one to delete
	records, _, err := c.client.ListDNSRecords(ctx, cloudflare.ZoneIdentifier(c.zoneID), cloudflare.ListDNSRecordsParams{
		Name: fullDomain,
		Type: "A",
	})
	if err != nil {
		return fmt.Errorf("failed to list DNS records: %w", err)
	}

	if len(records) == 0 {
		// Already deleted or never existed - idempotent
		return nil
	}

	// Delete the first matching record
	err = c.client.DeleteDNSRecord(ctx, cloudflare.ZoneIdentifier(c.zoneID), records[0].ID)
	if err != nil {
		return fmt.Errorf("failed to delete DNS record: %w", err)
	}

	return nil
}

func (c *CloudflareProvider) CheckPropagation(ctx context.Context, domain, expectedIP string) (bool, error) {
	// Use net.LookupIP to check DNS resolution
	ips, err := net.LookupIP(domain)
	if err != nil {
		// DNS not yet propagated
		return false, nil
	}

	// Check if any resolved IP matches expected
	for _, ip := range ips {
		if ip.String() == expectedIP {
			return true, nil
		}
	}

	return false, nil
}
