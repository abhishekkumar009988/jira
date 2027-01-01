package realtime

import (
	"testing"

	"github.com/projectos/api/internal/events"
	"github.com/projectos/api/internal/observability"
)

func TestHubTenantIsolation(t *testing.T) {
	hub := NewHub(observability.NewLogger("error", "test", "testing"), observability.NewMetrics())
	subA := &subscriber{orgID: "org-a", send: make(chan []byte, 4)}
	subB := &subscriber{orgID: "org-b", send: make(chan []byte, 4)}

	hub.mu.Lock()
	hub.orgs["org-a"] = map[*subscriber]struct{}{subA: {}}
	hub.orgs["org-b"] = map[*subscriber]struct{}{subB: {}}
	hub.mu.Unlock()

	hub.Broadcast(events.DomainEvent{
		Type:           "work_item.updated",
		OrganizationID: "org-a",
		EntityType:     "work_item",
		EntityID:       "item-1",
		Payload:        map[string]any{"key": "STAR-501"},
	})

	select {
	case msg := <-subA.send:
		if len(msg) == 0 {
			t.Fatal("expected non-empty message for org-a")
		}
	default:
		t.Fatal("expected org-a subscriber to receive event")
	}

	select {
	case msg := <-subB.send:
		t.Fatalf("tenant leak: org-b received org-a event: %s", string(msg))
	default:
		// expected
	}
}
