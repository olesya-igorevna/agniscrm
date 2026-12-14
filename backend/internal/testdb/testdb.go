// Package testdb provides isolated, seeded schemas for PostgreSQL integration tests.
package testdb

import (
	"crypto/rand"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// Open creates a private schema for this test. It never uses public as fallback.
// Tables, sequences and seed records are independent even across test packages.
func Open(t testing.TB) *sqlx.DB {
	t.Helper()
	connection := os.Getenv("TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	admin, err := sqlx.Connect("postgres", connection)
	if err != nil {
		t.Fatal(err)
	}
	var token [12]byte
	if _, err := rand.Read(token[:]); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	schema := fmt.Sprintf("agnis_test_%x", token)
	if _, err := admin.Exec(`CREATE SCHEMA ` + pq.QuoteIdentifier(schema)); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	var db *sqlx.DB
	t.Cleanup(func() {
		if db != nil {
			db.Close()
		}
		if _, err := admin.Exec(`DROP SCHEMA ` + pq.QuoteIdentifier(schema) + ` CASCADE`); err != nil {
			t.Errorf("drop isolated schema: %v", err)
		}
		admin.Close()
	})
	// lib/pq supports both URL and keyword connection strings.
	if strings.HasPrefix(connection, "postgres://") || strings.HasPrefix(connection, "postgresql://") {
		parsed, err := url.Parse(connection)
		if err != nil {
			t.Fatal(err)
		}
		q := parsed.Query()
		q.Set("search_path", schema)
		parsed.RawQuery = q.Encode()
		connection = parsed.String()
	} else {
		connection += " search_path=" + schema
	}
	db, err = sqlx.Connect("postgres", connection)
	if err != nil {
		t.Fatal(err)
	}
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate migration directory")
	}
	paths, err := filepath.Glob(filepath.Join(filepath.Dir(source), "..", "..", "..", "migrations", "*.sql"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("migration files not found: %v", err)
	}
	sort.Strings(paths)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, up, found := strings.Cut(string(data), "-- +goose Up")
		if !found {
			t.Fatalf("missing Up marker: %s", path)
		}
		up, _, _ = strings.Cut(up, "-- +goose Down")
		if _, err := db.Exec(up); err != nil {
			t.Fatalf("apply %s: %v", filepath.Base(path), err)
		}
	}
	return db
}
