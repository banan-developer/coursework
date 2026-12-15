package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var ErrNotEmpty = errors.New("database is not empty: demo data were not inserted")

// SeedDemo only fills an empty lab database. Re-running never overwrites accounts.
func SeedDemo(db *sql.DB, script, adminPassword, userPassword string) error {
	for _, password := range []string{adminPassword, userPassword} {
		if len(password) < 8 || len(password) > 72 {
			return fmt.Errorf("demo passwords must contain 8 to 72 bytes")
		}
	}
	adminHash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	userHash, err := bcrypt.GenerateFromPassword([]byte(userPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"users", "chats", "friends", "users_has_chats", "messeges", "wall", "interactions"} {
		var count int
		if err := tx.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return ErrNotEmpty
		}
	}
	if _, err := tx.Exec("SET @lab_admin_hash = ?, @lab_user_hash = ?", string(adminHash), string(userHash)); err != nil {
		return err
	}
	// This fixed seed file contains only simple statements, with no semicolons in values.
	for i, statement := range strings.Split(script, ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := tx.Exec(statement); err != nil {
			return fmt.Errorf("demo statement %d: %w", i+1, err)
		}
	}
	return tx.Commit()
}
