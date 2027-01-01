package events

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

// RealtimeChannel is the shared Redis Pub/Sub channel used for cross-process WebSocket fanout.
const RealtimeChannel = "projectos:v1:realtime:events"

// DomainEvent is broadcast over WebSockets, published to Redis Pub/Sub, and stored in outbox_events.
type DomainEvent struct {
	ID             string         `json:"id,omitempty"`
	Type           string         `json:"type"`
	OrganizationID string         `json:"organizationId"`
	ProjectID      string         `json:"projectId,omitempty"`
	EntityType     string         `json:"entityType"`
	EntityID       string         `json:"entityId"`
	EntityVersion  int            `json:"entityVersion,omitempty"`
	CorrelationID  string         `json:"correlationId,omitempty"`
	Source         string         `json:"source,omitempty"`
	Payload        map[string]any `json:"payload"`
	Timestamp      time.Time      `json:"timestamp"`
}

// EnqueueOutbox writes a domain event inside the caller's PostgreSQL transaction (transactional outbox pattern).
func EnqueueOutbox(ctx context.Context, tx pgx.Tx, event DomainEvent) error {
	payloadBytes, err := json.Marshal(event.Payload)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events (organization_id, event_type, aggregate_type, aggregate_id, payload)
		VALUES ($1, $2, $3, $4, $5)
	`, event.OrganizationID, event.Type, event.EntityType, event.EntityID, payloadBytes)
	return err
}
