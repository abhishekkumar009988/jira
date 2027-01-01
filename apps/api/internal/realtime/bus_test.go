package realtime

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/projectos/api/internal/events"
	"github.com/projectos/api/internal/observability"
	"github.com/redis/go-redis/v9"
)

func TestEventBusWorkerFanoutTwoAPIInstances(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	logger := observability.NewLogger("error", "test", "testing")
	redisURL := "redis://" + mr.Addr() + "/0"

	// Simulate standalone worker + two independent API instances
	workerBus := NewEventBus(redisURL, logger, nil)
	defer func() { _ = workerBus.Close() }()

	api1Hub := NewHub(logger, observability.NewMetrics())
	api2Hub := NewHub(logger, observability.NewMetrics())
	api1Bus := NewEventBus(redisURL, logger, api1Hub.Broadcast)
	api2Bus := NewEventBus(redisURL, logger, api2Hub.Broadcast)
	defer func() { _ = api1Bus.Close(); _ = api2Bus.Close() }()

	sub1A := &subscriber{orgID: "org-alpha", roleKey: "developer", send: make(chan []byte, 4)}
	sub1Client := &subscriber{orgID: "org-alpha", roleKey: "client", send: make(chan []byte, 4)}
	sub1Beta := &subscriber{orgID: "org-beta", roleKey: "developer", send: make(chan []byte, 4)}
	sub2A := &subscriber{orgID: "org-alpha", roleKey: "developer", send: make(chan []byte, 4)}

	api1Hub.mu.Lock()
	api1Hub.orgs["org-alpha"] = map[*subscriber]struct{}{sub1A: {}, sub1Client: {}}
	api1Hub.orgs["org-beta"] = map[*subscriber]struct{}{sub1Beta: {}}
	api1Hub.mu.Unlock()

	api2Hub.mu.Lock()
	api2Hub.orgs["org-alpha"] = map[*subscriber]struct{}{sub2A: {}}
	api2Hub.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go api1Bus.Subscribe(ctx, api1Hub.Broadcast)
	go api2Bus.Subscribe(ctx, api2Hub.Broadcast)
	// Duplicate Subscribe call must be a safe no-op.
	go api1Bus.Subscribe(ctx, api1Hub.Broadcast)
	time.Sleep(100 * time.Millisecond)

	// 1. Standalone worker publishes STAR-502 work_item.moved (v2)
	ev := events.DomainEvent{
		ID:             "ev-star502-v2",
		Type:           "work_item.moved",
		OrganizationID: "org-alpha",
		EntityType:     "work_item",
		EntityID:       "star-502",
		EntityVersion:  2,
		Source:         "worker",
		Payload:        map[string]any{"key": "STAR-502", "version": float64(2)},
		Timestamp:      time.Now().UTC(),
	}
	if err := workerBus.Publish(ctx, ev); err != nil {
		t.Fatalf("worker publish: %v", err)
	}

	// Both API instances receive the event
	for name, ch := range map[string]chan []byte{"api1-alpha": sub1A.send, "api2-alpha": sub2A.send} {
		select {
		case msg := <-ch:
			if len(msg) == 0 {
				t.Fatalf("%s received empty msg", name)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s did not receive worker-published event", name)
		}
	}

	// Cross-org isolation: org-beta MUST NOT receive org-alpha event
	select {
	case msg := <-sub1Beta.send:
		t.Fatalf("tenant leak to org-beta: %s", string(msg))
	case <-time.After(80 * time.Millisecond):
	}

	// 2. Duplicate event ID MUST be suppressed
	_ = workerBus.Publish(ctx, ev)
	select {
	case msg := <-sub1A.send:
		t.Fatalf("duplicate event was delivered: %s", string(msg))
	case <-time.After(80 * time.Millisecond):
	}

	// 3. Out-of-order older version (v1 < v2) MUST be rejected
	stale := ev
	stale.ID = "ev-star502-v1"
	stale.EntityVersion = 1
	_ = workerBus.Publish(ctx, stale)
	select {
	case msg := <-sub1A.send:
		t.Fatalf("stale out-of-order event delivered: %s", string(msg))
	case <-time.After(80 * time.Millisecond):
	}

	// 4. Internal comment privacy: client MUST NOT receive isInternal comment
	_ = <-sub1Client.send // drain initial work_item.moved
	internalEv := events.DomainEvent{
		ID:             "ev-internal-comment",
		Type:           "comment.created",
		OrganizationID: "org-alpha",
		EntityType:     "work_item",
		EntityID:       "star-502",
		Source:         "worker",
		Payload:        map[string]any{"isInternal": true, "body": "secret staff note"},
		Timestamp:      time.Now().UTC(),
	}
	_ = workerBus.Publish(ctx, internalEv)
	select {
	case <-sub1A.send:
	case <-time.After(2 * time.Second):
		t.Fatal("developer should receive internal comment")
	}
	select {
	case msg := <-sub1Client.send:
		t.Fatalf("privacy leak: client received internal comment: %s", string(msg))
	case <-time.After(80 * time.Millisecond):
	}
}

func TestEventBusRevocationAndOutageFallback(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	logger := observability.NewLogger("error", "test", "testing")
	redisURL := "redis://" + mr.Addr() + "/0"

	hub := NewHub(logger, observability.NewMetrics())
	fallbackHits := 0
	bus := NewEventBus(redisURL, logger, func(ev events.DomainEvent) {
		fallbackHits++
		hub.Broadcast(ev)
	})
	defer func() { _ = bus.Close() }()

	subCtx, subCancel := context.WithCancel(context.Background())
	sub := &subscriber{orgID: "org-alpha", userID: "user-1", sessionID: "sess-1", roleKey: "developer", send: make(chan []byte, 4), cancel: subCancel}
	hub.mu.Lock()
	hub.orgs["org-alpha"] = map[*subscriber]struct{}{sub: {}}
	hub.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go bus.Subscribe(ctx, hub.Broadcast)
	time.Sleep(100 * time.Millisecond)

	// Cross-instance session revocation immediately cancels socket context
	_ = bus.Publish(ctx, events.DomainEvent{
		ID:             "ev-revoke-sess1",
		Type:           "session.revoked",
		OrganizationID: "org-alpha",
		EntityType:     "session",
		EntityID:       "sess-1",
		Payload:        map[string]any{"sessionId": "sess-1"},
		Timestamp:      time.Now().UTC(),
	})
	select {
	case <-subCtx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("expected session.revoked event to cancel subscriber context")
	}

	// Simulate Redis outage: Publish must return error, mark degraded, and fire local fallback
	mr.Close()
	time.Sleep(50 * time.Millisecond)
	pubErr := bus.Publish(ctx, events.DomainEvent{
		ID:             "ev-during-outage",
		Type:           "work_item.updated",
		OrganizationID: "org-alpha",
		EntityType:     "work_item",
		EntityID:       "star-503",
		Timestamp:      time.Now().UTC(),
	})
	if pubErr == nil {
		t.Fatal("expected publish error during Redis outage")
	}
	if bus.Status() != "degraded" {
		t.Fatalf("expected degraded status during outage, got %q", bus.Status())
	}
	if fallbackHits != 1 {
		t.Fatalf("expected 1 local fallback hit during outage, got %d", fallbackHits)
	}

	// Verify disabled mode when no Redis URL is configured
	disabled := NewEventBusFromClient((*redis.Client)(nil), "", logger, nil)
	if disabled.Status() != "disabled" {
		t.Fatalf("expected disabled status, got %q", disabled.Status())
	}
}
