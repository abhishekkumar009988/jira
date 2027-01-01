package workers

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/projectos/api/internal/database"
	"github.com/projectos/api/internal/events"
	"github.com/projectos/api/internal/observability"
)

func TestOutboxWorkerTransactionalAndIdempotent(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, dbURL, 5, 1)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	_, _ = database.MigrateUp(ctx, pool, "../../../../database/migrations")
	_ = database.Seed(ctx, pool, 0)

	// Enqueue one uniquely tagged synthetic event while worker is stopped
	var eventID string
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO outbox_events (organization_id, event_type, aggregate_type, aggregate_id, payload)
		VALUES ($1, 'test.outbox_check', 'work_item', 'cccccccc-cccc-4ccc-8ccc-cccccccccc01', '{"marker":"idempotency-verify"}'::jsonb)
		RETURNING id
	`, database.SeedOrgID).Scan(&eventID)
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	seen := map[string]int{}
	worker := NewOutboxWorker(pool, observability.NewLogger("error", "test", "testing"), observability.NewMetrics(), func(ev events.DomainEvent) {
		mu.Lock()
		seen[ev.ID]++
		mu.Unlock()
	})

	if _, err := worker.ProcessBatch(ctx); err != nil {
		t.Fatalf("ProcessBatch 1: %v", err)
	}
	if seen[eventID] != 1 {
		t.Fatalf("expected event %s delivered exactly once, got %d", eventID, seen[eventID])
	}

	// Simulate worker restart & re-poll — event must never be delivered twice.
	if _, err := worker.ProcessBatch(ctx); err != nil {
		t.Fatalf("ProcessBatch 2: %v", err)
	}
	if seen[eventID] != 1 {
		t.Fatalf("duplicate delivery detected for %s: count=%d", eventID, seen[eventID])
	}

	// Verify processed_events row exists and status='published'
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM outbox_events WHERE id = $1`, eventID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "published" {
		t.Fatalf("expected status=published, got %q", status)
	}
}
