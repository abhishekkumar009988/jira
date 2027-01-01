package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/projectos/api/internal/observability"
)

func TestRedisCacheFullLifecycleAndFallback(t *testing.T) {
	mr := miniredis.RunT(t)
	logger := observability.NewLogger("error", "test", "testing")
	metrics := observability.NewMetrics()
	c := New("redis://"+mr.Addr()+"/0", logger, metrics)
	defer func() { _ = c.Close() }()

	ctx := context.Background()
	type payload struct {
		Total int    `json:"total"`
		Org   string `json:"org"`
	}

	orgA := DashboardSummaryKey("org-a")
	orgB := DashboardSummaryKey("org-b")

	// 1. Initial cache miss
	var out payload
	if c.GetJSON(ctx, orgA, &out) {
		t.Fatal("expected initial cache miss")
	}
	if metrics.CacheMisses.Load() != 1 {
		t.Fatalf("expected 1 miss, got %d", metrics.CacheMisses.Load())
	}

	// 2. Set & hit + tenant isolation
	if err := c.SetJSON(ctx, orgA, payload{Total: 5, Org: "org-a"}, 30*time.Second); err != nil {
		t.Fatalf("SetJSON orgA: %v", err)
	}
	if err := c.SetJSON(ctx, orgB, payload{Total: 99, Org: "org-b"}, 30*time.Second); err != nil {
		t.Fatalf("SetJSON orgB: %v", err)
	}
	if !c.GetJSON(ctx, orgA, &out) || out.Total != 5 || out.Org != "org-a" {
		t.Fatalf("expected cache hit for orgA with Total=5, got %+v", out)
	}
	if metrics.CacheHits.Load() != 1 {
		t.Fatalf("expected 1 hit, got %d", metrics.CacheHits.Load())
	}

	// 3. Organization-scoped invalidation must not wipe org-b
	c.InvalidateDashboard(ctx, "org-a")
	if c.GetJSON(ctx, orgA, &out) {
		t.Fatal("expected orgA to be invalidated")
	}
	var outB payload
	if !c.GetJSON(ctx, orgB, &outB) || outB.Total != 99 {
		t.Fatal("expected orgB cache to remain isolated and intact")
	}

	// 4. Project-scoped key invalidation also clears org dashboard summary
	projKey := ProjectCacheKey("org-a", "proj-1")
	_ = c.SetJSON(ctx, orgA, payload{Total: 6, Org: "org-a"}, 30*time.Second)
	_ = c.SetJSON(ctx, projKey, payload{Total: 1, Org: "org-a"}, 30*time.Second)
	c.InvalidateProject(ctx, "org-a", "proj-1")
	if c.GetJSON(ctx, projKey, &out) || c.GetJSON(ctx, orgA, &out) {
		t.Fatal("expected both project and org dashboard keys to be invalidated")
	}

	// 5. TTL expiration
	_ = c.SetJSON(ctx, "projectos:v1:ttl-test", payload{Total: 42}, 5*time.Second)
	mr.FastForward(6 * time.Second)
	if c.GetJSON(ctx, "projectos:v1:ttl-test", &out) {
		t.Fatal("expected key to expire after TTL")
	}

	// 6. Stop Redis -> verify graceful fallback (no panic, returns false)
	addr := mr.Addr()
	mr.Close()
	if err := c.Ping(ctx); err == nil {
		t.Fatal("expected Ping error when Redis stopped")
	}
	if c.GetJSON(ctx, orgB, &outB) {
		t.Fatal("expected graceful false fallback when Redis stopped")
	}

	// 7. Restart Redis on same address -> verify recovery
	mr2 := miniredis.NewMiniRedis()
	if err := mr2.StartAddr(addr); err != nil {
		t.Fatalf("restart miniredis: %v", err)
	}
	defer mr2.Close()
	if err := c.Ping(ctx); err != nil {
		t.Fatalf("expected Ping recovery after Redis restart: %v", err)
	}
	if err := c.SetJSON(ctx, orgA, payload{Total: 7, Org: "org-a"}, 30*time.Second); err != nil {
		t.Fatalf("expected SetJSON recovery: %v", err)
	}
	if !c.GetJSON(ctx, orgA, &out) || out.Total != 7 {
		t.Fatalf("expected recovered cache hit Total=7, got %+v", out)
	}
}
