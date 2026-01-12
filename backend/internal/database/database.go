package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

var db *sql.DB

func Init() error {
	// connection values come from .env file (loaded via godotenv in main.go)
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")

	// validate required fields
	if host == "" || user == "" || password == "" || dbname == "" {
		return fmt.Errorf("missing database configuration - check your .env file")
	}
	if port == "" {
		port = "5432"
	}
	if sslmode == "" {
		sslmode = "disable"
	}

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode,
	)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// verify connection works
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// create tables if they don't exist
	if err := createTables(); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	return nil
}

func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

func GetDB() *sql.DB {
	return db
}

func createTables() error {
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	integrationsTable := `
	CREATE TABLE IF NOT EXISTS integrations (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id),
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		endpoint TEXT NOT NULL,
		api_key TEXT,
		status TEXT DEFAULT 'active',
		description TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err := db.Exec(usersTable); err != nil {
		return err
	}

	if _, err := db.Exec(integrationsTable); err != nil {
		return err
	}

	return nil
}

// SeedDemoData creates demo integrations for a user with public APIs
func SeedDemoData(userID int64) error {
	// check if user already has integrations
	var count int
	db.QueryRow("SELECT COUNT(*) FROM integrations WHERE user_id = $1", userID).Scan(&count)
	if count > 0 {
		return nil // already seeded
	}

	demoIntegrations := []struct {
		name        string
		intType     string
		endpoint    string
		description string
	}{
		{
			name:        "JSONPlaceholder",
			intType:     "api_key",
			endpoint:    "https://jsonplaceholder.typicode.com/posts",
			description: "Fake REST API for testing. Try GET to fetch posts.",
		},
		{
			name:        "HTTPBin",
			intType:     "webhook",
			endpoint:    "https://httpbin.org/post",
			description: "HTTP testing service. Echoes back your request data.",
		},
		{
			name:        "Cat Facts",
			intType:     "api_key",
			endpoint:    "https://catfact.ninja/fact",
			description: "Random cat facts API. Simple GET request.",
		},
		{
			name:        "Dog CEO",
			intType:     "api_key",
			endpoint:    "https://dog.ceo/api/breeds/image/random",
			description: "Random dog images API. Returns a random dog picture URL.",
		},
		{
			name:        "ReqRes Users",
			intType:     "api_key",
			endpoint:    "https://reqres.in/api/users",
			description: "Fake user API. Supports GET, POST, PUT, DELETE.",
		},
	}

	for _, demo := range demoIntegrations {
		_, err := db.Exec(`
			INSERT INTO integrations (user_id, name, type, endpoint, description, status)
			VALUES ($1, $2, $3, $4, $5, 'active')`,
			userID, demo.name, demo.intType, demo.endpoint, demo.description)
		if err != nil {
			return err
		}
	}

	return nil
}
