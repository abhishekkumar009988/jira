package repositories

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/projectos/api/internal/database"
	apperr "github.com/projectos/api/internal/errors"
)

func openTestDB(t *testing.T) *PostgresRepo {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping live PostgreSQL integration test")
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, dbURL, 10, 1)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	t.Cleanup(pool.Close)

	migDir := "../../../../database/migrations"
	if _, err := database.MigrateUp(ctx, pool, migDir); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	if err := database.Seed(ctx, pool, 0); err != nil {
		t.Fatalf("seed test db: %v", err)
	}
	return NewPostgresRepo(pool)
}

func TestPostgresIntegration_CRUDConflictCounterAndCycles(t *testing.T) {
	repo := openTestDB(t)
	ctx := context.Background()

	// 1. Seeded project lookup
	star, err := repo.GetProject(ctx, database.SeedOrgID, "STAR")
	if err != nil {
		t.Fatalf("GetProject STAR: %v", err)
	}

	// 2. Concurrent work item creation must allocate unique sequential keys (no duplicates)
	const workers = 5
	var wg sync.WaitGroup
	keys := make(chan string, workers)
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			wi, err := repo.CreateWorkItem(ctx, CreateWorkItemParams{
				OrgID:       database.SeedOrgID,
				ActorID:     database.SeedDevID,
				ProjectID:   star.ID,
				WorkTypeKey: "task",
				Summary:     "Concurrent counter test item",
				Priority:    "medium",
				Severity:    "major",
			})
			if err != nil {
				errs <- err
				return
			}
			keys <- wi.Key
		}()
	}
	wg.Wait()
	close(keys)
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent create failed: %v", err)
	}
	seen := map[string]bool{}
	for k := range keys {
		if seen[k] {
			t.Fatalf("duplicate key generated under concurrency: %s", k)
		}
		seen[k] = true
	}

	// 3. Optimistic concurrency conflict (409)
	item, err := repo.GetWorkItem(ctx, database.SeedOrgID, "STAR-501")
	if err != nil {
		t.Fatalf("GetWorkItem STAR-501: %v", err)
	}
	newSummary := item.Summary
	updated, err := repo.UpdateWorkItem(ctx, UpdateWorkItemParams{
		OrgID:      database.SeedOrgID,
		ActorID:    database.SeedDevID,
		WorkItemID: item.ID,
		Summary:    &newSummary,
		Version:    item.Version,
	})
	if err != nil {
		t.Fatalf("expected valid version update to succeed: %v", err)
	}
	if updated.Version != item.Version+1 {
		t.Fatalf("expected version %d, got %d", item.Version+1, updated.Version)
	}
	_, err = repo.UpdateWorkItem(ctx, UpdateWorkItemParams{
		OrgID:      database.SeedOrgID,
		ActorID:    database.SeedDevID,
		WorkItemID: item.ID,
		Summary:    &newSummary,
		Version:    item.Version, // stale version!
	})
	ae, ok := err.(*apperr.AppError)
	if !ok || ae.HTTPStatus != 409 {
		t.Fatalf("expected 409 VERSION_CONFLICT for stale update, got %v", err)
	}

	// 4. Parent-child cycle prevention (DB CHECK + trigger)
	child, err := repo.CreateWorkItem(ctx, CreateWorkItemParams{
		OrgID:       database.SeedOrgID,
		ActorID:     database.SeedDevID,
		ProjectID:   star.ID,
		WorkTypeKey: "subtask",
		Summary:     "Cycle child item",
		Priority:    "low",
		Severity:    "minor",
		ParentID:    &item.ID,
	})
	if err != nil {
		t.Fatalf("create child: %v", err)
	}
	_, err = repo.UpdateWorkItem(ctx, UpdateWorkItemParams{
		OrgID:      database.SeedOrgID,
		ActorID:    database.SeedDevID,
		WorkItemID: item.ID,
		ParentID:   &child.ID,
		Version:    updated.Version,
	})
	if err == nil {
		t.Fatal("expected cycle prevention error when assigning child as parent of its ancestor")
	}

	// 5. Cross-tenant isolation check
	_, err = repo.GetProject(ctx, "00000000-0000-4000-8000-000000000099", "STAR")
	if err == nil {
		t.Fatal("expected cross-tenant project lookup to fail")
	}

	// 6. Search FTS
	res, err := repo.Search(ctx, database.SeedOrgID, "PAN")
	if err != nil || len(res.WorkItems) == 0 {
		t.Fatalf("expected FTS search for PAN to return STAR-501, err=%v count=%d", err, len(res.WorkItems))
	}
}
