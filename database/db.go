package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"pasty/models"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// InitDB initializes the SQLite database and creates the schema if needed
func InitDB() error {
	// Get user's Application Support directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	// Create app data directory if it doesn't exist
	appDataDir := filepath.Join(homeDir, "Library", "Application Support", "ClipboardManager")
	if err := os.MkdirAll(appDataDir, 0755); err != nil {
		return fmt.Errorf("failed to create app data directory: %w", err)
	}

	// Database file path
	dbPath := filepath.Join(appDataDir, "clipboard.db")

	// Open database connection
	var err2 error
	db, err2 = sql.Open("sqlite3", dbPath)
	if err2 != nil {
		return fmt.Errorf("failed to open database: %w", err2)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Create table if it doesn't exist
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS clipboard_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		content TEXT NOT NULL,
		content_type TEXT DEFAULT 'text',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		preview TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_created_at ON clipboard_items(created_at DESC);
	`

	if _, err := db.Exec(createTableSQL); err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	return nil
}

// SaveClipboardItem saves a new clipboard item to the database
func SaveClipboardItem(content string) error {
	if db == nil {
		return fmt.Errorf("database not initialized")
	}

	// Generate preview
	preview := content
	if len(preview) > 100 {
		preview = preview[:100] + "..."
	}

	// Insert into database
	query := `INSERT INTO clipboard_items (content, content_type, preview) VALUES (?, ?, ?)`
	_, err := db.Exec(query, content, "text", preview)
	if err != nil {
		return fmt.Errorf("failed to save clipboard item: %w", err)
	}

	return nil
}

// GetClipboardItems retrieves recent clipboard items from the database
func GetClipboardItems(limit int) ([]models.ClipboardItem, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	query := `SELECT id, content, content_type, created_at, preview 
	          FROM clipboard_items 
	          ORDER BY created_at DESC 
	          LIMIT ?`

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query clipboard items: %w", err)
	}
	defer rows.Close()

	var items []models.ClipboardItem
	for rows.Next() {
		var item models.ClipboardItem
		var createdAt time.Time
		err := rows.Scan(&item.ID, &item.Content, &item.ContentType, &createdAt, &item.Preview)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		item.SetCreatedAt(createdAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return items, nil
}

// DeleteClipboardItem removes a clipboard item by ID
func DeleteClipboardItem(id int64) error {
	if db == nil {
		return fmt.Errorf("database not initialized")
	}

	query := `DELETE FROM clipboard_items WHERE id = ?`
	_, err := db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete clipboard item: %w", err)
	}

	return nil
}

// ClearAll removes all clipboard items from the database
func ClearAll() error {
	if db == nil {
		return fmt.Errorf("database not initialized")
	}

	query := `DELETE FROM clipboard_items`
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to clear all clipboard items: %w", err)
	}

	return nil
}

// Close closes the database connection
func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
