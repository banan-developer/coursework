package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Open connects to the selected database. It never creates or changes tables.
func Open() (*sql.DB, error) {
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required")
	}
	cfg := mysql.NewConfig()
	cfg.User = envOr("DB_USER", "messenger_lab")
	cfg.Passwd = password
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(envOr("DB_HOST", "127.0.0.1"), envOr("DB_PORT", "3308"))
	cfg.DBName = envOr("DB_NAME", "messanger_lab4_part2")
	cfg.Params = map[string]string{"charset": "utf8mb4"}
	cfg.Timeout = 5 * time.Second
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("cannot connect to database %s: %w", cfg.DBName, err)
	}
	return db, nil
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// CheckSchema reports a missing migration instead of changing the database on startup.
func CheckSchema(db *sql.DB) error {
	for _, query := range []string{
		"SELECT access_role, avatar_url FROM users LIMIT 0",
		"SELECT friend_user_id FROM friends LIMIT 0",
		"SELECT created_at, created_by, avatar_url FROM chats LIMIT 0",
		"SELECT attachment_name, attachment_type, attachment_size FROM messeges LIMIT 0",
		"SELECT message_id, wall_id, friend_id FROM interactions LIMIT 0",
	} {
		rows, err := db.Query(query)
		if err != nil {
			return fmt.Errorf("lab schema is missing (see db/lab4/01_schema.sql): %w", err)
		}
		rows.Close()
	}
	return nil
}
