package dns

import (
	"context"
	"fmt"
	"log"
)

type StubProvider struct {
	records map[string]string // subdomain -> IP
}

func NewStubProvider() *StubProvider {
	return &StubProvider{
		records: make(map[string]string),
	}
}

func (s *StubProvider) CreateRecord(ctx context.Context, subdomain, ipv4 string) (string, error) {
	domain := fmt.Sprintf("%s.clwd.ai", subdomain)
	s.records[subdomain] = ipv4
	log.Printf("[STUB DNS] Created A record: %s -> %s", domain, ipv4)
	return domain, nil
}

func (s *StubProvider) DeleteRecord(ctx context.Context, subdomain string) error {
	delete(s.records, subdomain)
	log.Printf("[STUB DNS] Deleted A record: %s.clwd.ai", subdomain)
	return nil
}

func (s *StubProvider) CheckPropagation(ctx context.Context, domain, expectedIP string) (bool, error) {
	// Stub always returns true immediately
	log.Printf("[STUB DNS] Checking propagation for %s (expected %s): true", domain, expectedIP)
	return true, nil
}
