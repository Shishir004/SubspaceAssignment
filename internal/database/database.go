package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// DB wraps the database connection
type DB struct {
	conn *sql.DB
}

// ConnectionRequest represents a sent connection request
type ConnectionRequest struct {
	ID          int64
	ProfileURL  string
	ProfileName string
	SentAt      time.Time
	Accepted    bool
	AcceptedAt  sql.NullTime
}

// Message represents a sent message
type Message struct {
	ID           int64
	ProfileURL   string
	ProfileName  string
	Content      string
	SentAt       time.Time
}

// Initialize creates and initializes the database
func Initialize(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}

	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

// migrate creates the necessary database tables
func (db *DB) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS connection_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			profile_url TEXT NOT NULL UNIQUE,
			profile_name TEXT,
			sent_at DATETIME NOT NULL,
			accepted BOOLEAN DEFAULT 0,
			accepted_at DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			profile_url TEXT NOT NULL,
			profile_name TEXT,
			content TEXT NOT NULL,
			sent_at DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_connection_requests_profile_url ON connection_requests(profile_url)`,
		`CREATE INDEX IF NOT EXISTS idx_connection_requests_sent_at ON connection_requests(sent_at)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_profile_url ON messages(profile_url)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_sent_at ON messages(sent_at)`,
	}

	for _, query := range queries {
		if _, err := db.conn.Exec(query); err != nil {
			return fmt.Errorf("failed to execute migration: %w", err)
		}
	}

	return nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// AddConnectionRequest adds a new connection request record
func (db *DB) AddConnectionRequest(profileURL, profileName string) error {
	query := `INSERT INTO connection_requests (profile_url, profile_name, sent_at) 
	          VALUES (?, ?, ?)`
	_, err := db.conn.Exec(query, profileURL, profileName, time.Now())
	return err
}

// ConnectionRequestExists checks if a connection request already exists for a profile
func (db *DB) ConnectionRequestExists(profileURL string) (bool, error) {
	query := `SELECT COUNT(*) FROM connection_requests WHERE profile_url = ?`
	var count int
	err := db.conn.QueryRow(query, profileURL).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetConnectionRequestsCountToday returns the number of connection requests sent today
func (db *DB) GetConnectionRequestsCountToday() (int, error) {
	query := `SELECT COUNT(*) FROM connection_requests 
	          WHERE DATE(sent_at) = DATE('now')`
	var count int
	err := db.conn.QueryRow(query).Scan(&count)
	return count, err
}

// GetAcceptedConnectionsNotMessaged returns connections that were accepted but not yet messaged
func (db *DB) GetAcceptedConnectionsNotMessaged() ([]ConnectionRequest, error) {
	query := `SELECT cr.id, cr.profile_url, cr.profile_name, cr.accepted_at
	          FROM connection_requests cr
	          LEFT JOIN messages m ON cr.profile_url = m.profile_url
	          WHERE cr.accepted = 1 AND m.id IS NULL
	          ORDER BY cr.accepted_at ASC`
	
	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var connections []ConnectionRequest
	for rows.Next() {
		var conn ConnectionRequest
		err := rows.Scan(&conn.ID, &conn.ProfileURL, &conn.ProfileName, &conn.AcceptedAt)
		if err != nil {
			return nil, err
		}
		connections = append(connections, conn)
	}

	return connections, rows.Err()
}

// MarkConnectionAccepted marks a connection request as accepted
func (db *DB) MarkConnectionAccepted(profileURL string) error {
	query := `UPDATE connection_requests 
	          SET accepted = 1, accepted_at = ? 
	          WHERE profile_url = ?`
	_, err := db.conn.Exec(query, time.Now(), profileURL)
	return err
}

// AddMessage adds a new message record
func (db *DB) AddMessage(profileURL, profileName, content string) error {
	query := `INSERT INTO messages (profile_url, profile_name, content, sent_at) 
	          VALUES (?, ?, ?, ?)`
	_, err := db.conn.Exec(query, profileURL, profileName, content, time.Now())
	return err
}

// GetMessagesCountToday returns the number of messages sent today
func (db *DB) GetMessagesCountToday() (int, error) {
	query := `SELECT COUNT(*) FROM messages WHERE DATE(sent_at) = DATE('now')`
	var count int
	err := db.conn.QueryRow(query).Scan(&count)
	return count, err
}

// MessageExists checks if a message was already sent to a profile
func (db *DB) MessageExists(profileURL string) (bool, error) {
	query := `SELECT COUNT(*) FROM messages WHERE profile_url = ?`
	var count int
	err := db.conn.QueryRow(query, profileURL).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

