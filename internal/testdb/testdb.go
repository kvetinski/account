//go:build integration

// Package testdb supplies isolated fixtures for the PostgreSQL integration suites.
package testdb

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func validURI(uri string) bool {
	u, err := url.Parse(uri)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return false
	}
	// lib/pq also accepts a database override in the query string.
	return u.Path == "/account_test" && !u.Query().Has("dbname")
}

func Open(t *testing.T) *sql.DB {
	t.Helper()

	uri := os.Getenv("TEST_POSTGRES_URI")
	if !validURI(uri) {
		t.Fatal("set TEST_POSTGRES_URI to a migrated account_test database or use make test-up-int-down")
	}

	db, err := sql.Open("postgres", uri)
	if err != nil {
		t.Fatal("cannot open account_test, check TEST_POSTGRES_URI")
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var name string
	if err := db.QueryRowContext(ctx, "SELECT current_database()").Scan(&name); err != nil || name != "account_test" {
		t.Fatal("cannot verify connection to account_test, check TEST_POSTGRES_URI")
	}
	return db
}

// CleanupAccount removes only this test's row, even after a soft delete.
func CleanupAccount(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.ExecContext(ctx, "DELETE FROM accounts WHERE id = $1", id); err != nil {
			t.Errorf("clean up account %s: %v", id, err)
		}
	})
}

func Phone() string {
	return fmt.Sprintf("+1%014d", rand.Int64N(100_000_000_000_000))
}

func Nick() string {
	return fmt.Sprintf("@test_%016x", rand.Uint64())
}
