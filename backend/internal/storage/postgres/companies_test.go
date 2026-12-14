package postgres

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"agnis-crm/internal/entities"

	"github.com/jmoiron/sqlx"
)

func TestCompanyDeadlineAndCancellation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is required for PostgreSQL integration tests")
	}
	db, err := sqlx.Connect("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := New(db, 50*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.ListCompanies(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation, got %v", err)
	}
	tx, err := db.Beginx()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`LOCK TABLE companies IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListCompanies(context.Background()); !errors.Is(err, entities.ErrTimeout) {
		t.Fatalf("want timeout waiting for locked table, got %v", err)
	}
}
