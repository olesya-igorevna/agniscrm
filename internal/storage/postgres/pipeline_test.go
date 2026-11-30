package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"agnis-crm/internal/domain"

	"github.com/jmoiron/sqlx"
)

func TestConcurrentStagePositions(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	db, err := sqlx.Connect("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := New(db, 3*time.Second)
	ctx := context.Background()
	position := 2
	var wg sync.WaitGroup
	ids := make(chan int64, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			created, err := s.CreateStage(ctx, domain.StageInput{Name: fmt.Sprintf("Concurrent stage %d", i), Position: &position, Outcome: "open"})
			if err != nil {
				t.Error(err)
				return
			}
			ids <- created.ID
		}(i)
	}
	wg.Wait()
	close(ids)
	defer func() {
		for id := range ids {
			if err := s.DeleteStage(ctx, id); err != nil {
				t.Error(err)
			}
		}
	}()
	stages, err := s.ListStages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(stages); i++ {
		if stages[i].Position <= stages[i-1].Position {
			t.Fatalf("duplicate/out-of-order positions: %+v", stages)
		}
	}
	if len(ids) != 8 {
		t.Fatalf("created only %d stages", len(ids))
	}
}
func TestPipelineContext(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	db, err := sqlx.Connect("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := New(db, 50*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.ListDeals(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation, got %v", err)
	}
	tx, err := db.Beginx()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`LOCK TABLE stages IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateStage(context.Background(), domain.StageInput{Name: "Timed out", Outcome: "open"}); !errors.Is(err, domain.ErrTimeout) {
		t.Fatalf("want timeout, got %v", err)
	}
}
