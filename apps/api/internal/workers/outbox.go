package workers

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/projectos/api/internal/events"
	"github.com/projectos/api/internal/observability"
)

// OutboxPublisher receives dispatched domain events (e.g., realtime hub or future message bus).
type OutboxPublisher func(event events.DomainEvent)

// OutboxPublisherErr dispatches a domain event and returns an error if publication failed so the row can be retried.
type OutboxPublisherErr func(ctx context.Context, event events.DomainEvent) error

// OutboxWorker polls outbox_events using FOR UPDATE SKIP LOCKED and publishes with retry on failure.
type OutboxWorker struct {
	pool       *pgxpool.Pool
	logger     *slog.Logger
	metrics    *observability.Metrics
	publish    OutboxPublisher
	publishErr OutboxPublisherErr
	source     string
	interval   time.Duration
	batchSize  int
	wakeCh     chan struct{}
}

func NewOutboxWorker(pool *pgxpool.Pool, logger *slog.Logger, metrics *observability.Metrics, publish OutboxPublisher) *OutboxWorker {
	return &OutboxWorker{
		pool:      pool,
		logger:    logger,
		metrics:   metrics,
		publish:   publish,
		source:    "dispatcher",
		interval:  250 * time.Millisecond,
		batchSize: 50,
		wakeCh:    make(chan struct{}, 1),
	}
}

// NewOutboxWorkerWithPublisher creates an outbox worker that retries rows if publishErr returns an error.
func NewOutboxWorkerWithPublisher(pool *pgxpool.Pool, source string, logger *slog.Logger, metrics *observability.Metrics, publishErr OutboxPublisherErr) *OutboxWorker {
	if source == "" {
		source = "dispatcher"
	}
	return &OutboxWorker{
		pool:       pool,
		logger:     logger,
		metrics:    metrics,
		publishErr: publishErr,
		source:     source,
		interval:   250 * time.Millisecond,
		batchSize:  50,
		wakeCh:     make(chan struct{}, 1),
	}
}

// Notify triggers an immediate outbox dispatch cycle without waiting for the polling tick.
// Safe to call concurrently from HTTP handlers after DB commit.
func (w *OutboxWorker) Notify() {
	if w == nil || w.wakeCh == nil {
		return
	}
	select {
	case w.wakeCh <- struct{}{}:
	default:
	}
}

// Run loops until ctx is cancelled, waking immediately on Notify() or every fallback interval.
func (w *OutboxWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	w.logger.Info("outbox worker started", slog.Duration("interval", w.interval))
	flush := func() {
		for {
			n, err := w.ProcessBatch(ctx)
			if err != nil {
				w.logger.Warn("outbox batch failed", slog.String("error", err.Error()))
				return
			}
			if n > 0 {
				w.logger.Debug("outbox batch dispatched", slog.Int("count", n))
			}
			if n < w.batchSize {
				return
			}
		}
	}
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("outbox worker stopped")
			return
		case <-w.wakeCh:
			flush()
		case <-ticker.C:
			flush()
		}
	}
}

// ProcessBatch atomically claims pending events, records processed_events idempotency, and marks published.
func (w *OutboxWorker) ProcessBatch(ctx context.Context) (int, error) {
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT id, organization_id, event_type, aggregate_type, aggregate_id, payload, created_at
		FROM outbox_events
		WHERE status = 'pending' AND available_at <= NOW()
		ORDER BY available_at ASC
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	`, w.batchSize)
	if err != nil {
		return 0, err
	}

	type rawEvent struct {
		id, orgID, evType, aggType, aggID string
		payload                           []byte
		createdAt                         time.Time
	}
	var batch []rawEvent
	for rows.Next() {
		var re rawEvent
		if err := rows.Scan(&re.id, &re.orgID, &re.evType, &re.aggType, &re.aggID, &re.payload, &re.createdAt); err != nil {
			rows.Close()
			return 0, err
		}
		batch = append(batch, re)
	}
	rows.Close()

	if len(batch) == 0 {
		return 0, tx.Commit(ctx)
	}

	dispatched := 0
	for _, re := range batch {
		var payload map[string]any
		_ = json.Unmarshal(re.payload, &payload)
		ev := events.DomainEvent{
			ID:             re.id,
			Type:           re.evType,
			OrganizationID: re.orgID,
			EntityType:     re.aggType,
			EntityID:       re.aggID,
			Source:         w.source,
			Payload:        payload,
			Timestamp:      re.createdAt.UTC(),
		}
		if payload != nil {
			if pid, ok := payload["projectId"].(string); ok {
				ev.ProjectID = pid
			}
			if ver, ok := payload["version"].(float64); ok {
				ev.EntityVersion = int(ver)
			}
		}

		// Idempotent consumer guard: only publish if not already claimed by outbox_dispatcher.
		var alreadyProcessed bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM processed_events WHERE consumer_name='outbox_dispatcher' AND event_id=$1)`, re.id).Scan(&alreadyProcessed)

		if !alreadyProcessed {
			var pubErr error
			if w.publishErr != nil {
				pubErr = w.publishErr(ctx, ev)
			} else if w.publish != nil {
				w.publish(ev)
			}
			if pubErr != nil {
				// Publication failed (e.g., Redis outage): retain as pending with bounded exponential backoff.
				_, _ = tx.Exec(ctx, `
					UPDATE outbox_events
					SET attempts = attempts + 1,
					    last_error = $2,
					    available_at = NOW() + make_interval(secs => LEAST((attempts + 1) * 2, 30))
					WHERE id = $1
				`, re.id, pubErr.Error())
				if w.metrics != nil {
					w.metrics.OutboxFailed.Add(1)
				}
				w.logger.Warn("outbox publish failed; scheduled retry",
					slog.String("eventId", re.id),
					slog.String("source", w.source),
					slog.String("error", pubErr.Error()),
				)
				continue
			}

			if _, err := tx.Exec(ctx, `
				INSERT INTO processed_events (consumer_name, event_id)
				VALUES ('outbox_dispatcher', $1)
				ON CONFLICT DO NOTHING
			`, re.id); err != nil {
				return dispatched, err
			}
		}

		_, err = tx.Exec(ctx, `
			UPDATE outbox_events
			SET status = 'published', published_at = NOW(), attempts = attempts + 1, last_error = NULL
			WHERE id = $1
		`, re.id)
		if err != nil {
			return dispatched, err
		}
		dispatched++
		if w.metrics != nil {
			w.metrics.OutboxPublished.Add(1)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return dispatched, err
	}
	return dispatched, nil
}
