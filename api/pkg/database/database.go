package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/jevon/clwd/api/pkg/models"
)

type DB struct {
	conn *sql.DB
}

func New(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) Ping() error {
	return db.conn.Ping()
}

func (db *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		api_key TEXT UNIQUE NOT NULL,
		created DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS projects (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		user_id TEXT NOT NULL,
		status TEXT NOT NULL,
		server_ip TEXT,
		server_id TEXT,
		region TEXT NOT NULL,
		size TEXT NOT NULL,
		bootstrap_token TEXT,
		domain TEXT,
		subdomain TEXT,
		dns_ready BOOLEAN DEFAULT 0,
		http_ready BOOLEAN DEFAULT 0,
		https_ready BOOLEAN DEFAULT 0,
		created DATETIME NOT NULL,
		updated DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS bootstrap_tokens (
		token TEXT PRIMARY KEY,
		project_id TEXT NOT NULL,
		expires_at DATETIME NOT NULL,
		used BOOLEAN NOT NULL DEFAULT 0,
		created DATETIME NOT NULL,
		FOREIGN KEY (project_id) REFERENCES projects(id)
	);

	CREATE INDEX IF NOT EXISTS idx_projects_user_id ON projects(user_id);
	CREATE INDEX IF NOT EXISTS idx_projects_status ON projects(status);
	CREATE INDEX IF NOT EXISTS idx_bootstrap_tokens_project_id ON bootstrap_tokens(project_id);
	`

	_, err := db.conn.Exec(schema)
	return err
}

// User operations
func (db *DB) CreateUser(user *models.User) error {
	_, err := db.conn.Exec(
		"INSERT INTO users (id, email, password_hash, api_key, created) VALUES (?, ?, ?, ?, ?)",
		user.ID, user.Email, user.PasswordHash, user.APIKey, user.Created,
	)
	return err
}

func (db *DB) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := db.conn.QueryRow(
		"SELECT id, email, password_hash, api_key, created FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.APIKey, &user.Created)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (db *DB) GetUserByAPIKey(apiKey string) (*models.User, error) {
	var user models.User
	err := db.conn.QueryRow(
		"SELECT id, email, password_hash, api_key, created FROM users WHERE api_key = ?",
		apiKey,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.APIKey, &user.Created)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Project operations
func (db *DB) CreateProject(project *models.Project) error {
	_, err := db.conn.Exec(
		`INSERT INTO projects (id, name, user_id, status, server_ip, server_id, region, size, bootstrap_token, domain, subdomain, dns_ready, http_ready, https_ready, created, updated)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		project.ID, project.Name, project.UserID, project.Status, project.ServerIP,
		project.ServerID, project.Region, project.Size, project.BootstrapToken,
		project.Domain, project.Subdomain, project.DNSReady, project.HTTPReady, project.HTTPSReady,
		project.Created, project.Updated,
	)
	return err
}

func (db *DB) GetProject(id string) (*models.Project, error) {
	var project models.Project
	err := db.conn.QueryRow(
		`SELECT id, name, user_id, status, server_ip, server_id, region, size, bootstrap_token, domain, subdomain, dns_ready, http_ready, https_ready, created, updated
		 FROM projects WHERE id = ?`,
		id,
	).Scan(
		&project.ID, &project.Name, &project.UserID, &project.Status, &project.ServerIP,
		&project.ServerID, &project.Region, &project.Size, &project.BootstrapToken,
		&project.Domain, &project.Subdomain, &project.DNSReady, &project.HTTPReady, &project.HTTPSReady,
		&project.Created, &project.Updated,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (db *DB) ListProjects(userID string) ([]models.Project, error) {
	rows, err := db.conn.Query(
		`SELECT id, name, user_id, status, server_ip, server_id, region, size, bootstrap_token, domain, subdomain, dns_ready, http_ready, https_ready, created, updated
		 FROM projects WHERE user_id = ? ORDER BY created DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(
			&p.ID, &p.Name, &p.UserID, &p.Status, &p.ServerIP, &p.ServerID,
			&p.Region, &p.Size, &p.BootstrapToken, &p.Domain, &p.Subdomain,
			&p.DNSReady, &p.HTTPReady, &p.HTTPSReady, &p.Created, &p.Updated,
		); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	return projects, rows.Err()
}

func (db *DB) UpdateProject(project *models.Project) error {
	project.Updated = time.Now()
	_, err := db.conn.Exec(
		`UPDATE projects SET status = ?, server_ip = ?, server_id = ?, updated = ?
		 WHERE id = ?`,
		project.Status, project.ServerIP, project.ServerID, project.Updated, project.ID,
	)
	return err
}

func (db *DB) DeleteProject(id string) error {
	_, err := db.conn.Exec("DELETE FROM projects WHERE id = ?", id)
	return err
}

func (db *DB) UpdateProjectReadiness(projectID string, dnsReady, httpReady, httpsReady bool) error {
	query := `
		UPDATE projects
		SET dns_ready = ?, http_ready = ?, https_ready = ?
		WHERE id = ?
	`
	_, err := db.conn.Exec(query, dnsReady, httpReady, httpsReady, projectID)
	return err
}

// Bootstrap token operations
func (db *DB) CreateBootstrapToken(token *models.BootstrapToken) error {
	_, err := db.conn.Exec(
		"INSERT INTO bootstrap_tokens (token, project_id, expires_at, used, created) VALUES (?, ?, ?, ?, ?)",
		token.Token, token.ProjectID, token.ExpiresAt, token.Used, token.Created,
	)
	return err
}

func (db *DB) GetBootstrapToken(token string) (*models.BootstrapToken, error) {
	var bt models.BootstrapToken
	err := db.conn.QueryRow(
		"SELECT token, project_id, expires_at, used, created FROM bootstrap_tokens WHERE token = ?",
		token,
	).Scan(&bt.Token, &bt.ProjectID, &bt.ExpiresAt, &bt.Used, &bt.Created)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &bt, nil
}

func (db *DB) MarkBootstrapTokenUsed(token string) error {
	_, err := db.conn.Exec(
		"UPDATE bootstrap_tokens SET used = 1 WHERE token = ?",
		token,
	)
	return err
}
