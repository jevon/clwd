package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/jevon/clwd/api/pkg/auth"
	"github.com/jevon/clwd/api/pkg/database"
	"github.com/jevon/clwd/api/pkg/dns"
	"github.com/jevon/clwd/api/pkg/handlers"
	"github.com/jevon/clwd/api/pkg/provider"
)

const version = "0.1.0-dev"

func main() {
	// Database setup
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./clwd.db"
	}

	db, err := database.New(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	log.Printf("Database initialized at %s", dbPath)

	// Provider setup
	var prov provider.Provider
	hetznerToken := os.Getenv("HETZNER_TOKEN")
	if hetznerToken != "" {
		prov = provider.NewHetznerProvider(hetznerToken)
		log.Printf("Using Hetzner Cloud provider")
	} else {
		prov = provider.NewStubProvider()
		log.Printf("Using stub provider (set HETZNER_TOKEN to use Hetzner Cloud)")
	}

	// DNS provider setup
	var dnsProv dns.Provider
	cloudflareToken := os.Getenv("CLOUDFLARE_API_TOKEN")
	cloudflareZoneID := os.Getenv("CLOUDFLARE_ZONE_ID")
	clwdDomain := os.Getenv("CLWD_DOMAIN")

	if cloudflareToken != "" && cloudflareZoneID != "" && clwdDomain != "" {
		var err error
		dnsProv, err = dns.NewCloudflareProvider(cloudflareToken, cloudflareZoneID, clwdDomain)
		if err != nil {
			log.Fatalf("Failed to initialize Cloudflare DNS: %v", err)
		}
		log.Printf("Using Cloudflare DNS for domain: %s", clwdDomain)
	} else {
		dnsProv = dns.NewStubProvider()
		log.Printf("Using stub DNS provider (set CLOUDFLARE_API_TOKEN, CLOUDFLARE_ZONE_ID, CLWD_DOMAIN for Cloudflare)")
	}

	// Handlers setup
	h := handlers.New(db, prov, dnsProv)

	// Router setup
	r := mux.NewRouter()

	// Public endpoints (no auth required)
	r.HandleFunc("/healthz", h.HealthCheck).Methods("GET")
	r.HandleFunc("/version", h.Version).Methods("GET")

	// Auth endpoints
	r.HandleFunc("/auth/register", h.Register).Methods("POST")
	r.HandleFunc("/auth/login", h.Login).Methods("POST")

	// Bootstrap endpoints (token-authenticated)
	r.HandleFunc("/bootstrap/{token}", h.GetBootstrapScript).Methods("GET")
	r.HandleFunc("/bootstrap/{token}/complete", h.ReportBootstrapComplete).Methods("POST")

	// API v1 endpoints (auth required)
	api := r.PathPrefix("/v1").Subrouter()
	api.Use(auth.Middleware(db))

	api.HandleFunc("/projects/init", h.CreateProject).Methods("POST")
	api.HandleFunc("/projects", h.ListProjects).Methods("GET")
	api.HandleFunc("/projects/{id}", h.GetProject).Methods("GET")
	api.HandleFunc("/projects/{id}/status", h.GetProjectStatus).Methods("GET")
	api.HandleFunc("/projects/{id}/destroy", h.DestroyProject).Methods("POST")
	api.HandleFunc("/projects/{id}/logs", h.GetProjectLogs).Methods("GET")

	// Server setup
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("clwd API server %s starting on %s", version, addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
