package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/projectos/api/internal/events"
	"github.com/redis/go-redis/v9"
)

// ErrBusUnavailable is returned when Redis Pub/Sub cannot accept a publication.
var ErrBusUnavailable = errors.New("realtime event bus unavailable")

// EventBus publishes and subscribes to domain events across API and worker processes.
type EventBus struct {
	client     *redis.Client
	channel    string
	logger     *slog.Logger
	onFallback func(events.DomainEvent)

	mu            sync.RWMutex
	degraded      atomic.Bool
	subscribed    atomic.Bool
	lastErr       string
	publishedCnt  atomic.Int64
	receivedCnt   atomic.Int64
	failedPubCnt  atomic.Int64
	reconnectCnt  atomic.Int64
}

// NewEventBus creates a shared Redis Pub/Sub event bus.
// If redisURL is empty, Status() reports "disabled" and Publish falls back to onFallback when provided.
func NewEventBus(redisURL string, logger *slog.Logger, onFallback func(events.DomainEvent)) *EventBus {
	b := &EventBus{
		channel:    events.RealtimeChannel,
		logger:     logger,
		onFallback: onFallback,
	}
	if redisURL == "" {
		return b
	}
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		b.setDegraded(err)
		logger.Warn("invalid REDIS_URL for event bus; local fallback active", slog.String("error", err.Error()))
		return b
	}
	opts.DialTimeout = 2 * time.Second
	opts.ReadTimeout = 3 * time.Second
	opts.WriteTimeout = 2 * time.Second
	opts.MaxRetries = 2
	b.client = redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := b.client.Ping(ctx).Err(); err != nil {
		b.setDegraded(err)
		logger.Warn("event bus redis unreachable at startup; will retry automatically", slog.String("error", err.Error()))
	} else {
		b.clearDegraded()
		logger.Info("realtime event bus connected to redis", slog.String("channel", b.channel))
	}
	return b
}

// NewEventBusFromClient wraps an existing *redis.Client (useful for tests).
func NewEventBusFromClient(client *redis.Client, channel string, logger *slog.Logger, onFallback func(events.DomainEvent)) *EventBus {
	if channel == "" {
		channel = events.RealtimeChannel
	}
	return &EventBus{
		client:     client,
		channel:    channel,
		logger:     logger,
		onFallback: onFallback,
	}
}

func (b *EventBus) setDegraded(err error) {
	b.degraded.Store(true)
	b.mu.Lock()
	if err != nil {
		b.lastErr = err.Error()
	}
	b.mu.Unlock()
}

func (b *EventBus) clearDegraded() {
	b.degraded.Store(false)
	b.mu.Lock()
	b.lastErr = ""
	b.mu.Unlock()
}

// Status returns "disabled", "degraded", or "ok".
func (b *EventBus) Status() string {
	if b == nil || b.client == nil {
		return "disabled"
	}
	if b.degraded.Load() {
		return "degraded"
	}
	return "ok"
}

// Diagnostics exposes counters for /health/ready and diagnostics screens.
func (b *EventBus) Diagnostics() map[string]any {
	b.mu.RLock()
	lastErr := b.lastErr
	b.mu.RUnlock()
	return map[string]any{
		"status":         b.Status(),
		"channel":        b.channel,
		"published":      b.publishedCnt.Load(),
		"received":       b.receivedCnt.Load(),
		"failedPublish":  b.failedPubCnt.Load(),
		"reconnectCount": b.reconnectCnt.Load(),
		"lastError":      lastErr,
	}
}

// Publish broadcasts ev via Redis Pub/Sub so every subscribed API instance delivers it.
// If Redis is disabled, it calls onFallback directly.
// If Redis is configured but unreachable, it calls onFallback (when set, e.g. single-node API continuity)
// and returns an error so an outbox worker can retain the event for retry when Redis recovers.
func (b *EventBus) Publish(ctx context.Context, ev events.DomainEvent) error {
	if b == nil || b.client == nil {
		if b != nil && b.onFallback != nil {
			b.onFallback(ev)
		}
		return nil
	}
	data, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	pubCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := b.client.Publish(pubCtx, b.channel, data).Err(); err != nil {
		b.failedPubCnt.Add(1)
		b.setDegraded(err)
		if b.onFallback != nil {
			b.onFallback(ev)
		}
		return err
	}
	b.clearDegraded()
	b.publishedCnt.Add(1)
	return nil
}

// Subscribe listens on the shared Redis Pub/Sub channel until ctx is cancelled,
// automatically reconnecting and resubscribing with bounded exponential backoff.
// Safe to call once per API instance; duplicate calls return immediately.
func (b *EventBus) Subscribe(ctx context.Context, handler func(events.DomainEvent)) {
	if b == nil || b.client == nil || handler == nil {
		return
	}
	if !b.subscribed.CompareAndSwap(false, true) {
		return
	}
	defer b.subscribed.Store(false)

	backoff := 250 * time.Millisecond
	const maxBackoff = 5 * time.Second
	firstAttempt := true

	for {
		if ctx.Err() != nil {
			return
		}
		pubsub := b.client.Subscribe(ctx, b.channel)
		// Wait for confirmation that subscription is active.
		subCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err := pubsub.Receive(subCtx)
		cancel()
		if err != nil {
			_ = pubsub.Close()
			b.setDegraded(err)
			if ctx.Err() != nil {
				return
			}
			b.logger.Warn("realtime event bus subscribe failed; retrying", slog.String("error", err.Error()), slog.Duration("backoff", backoff))
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff = minDuration(backoff*2, maxBackoff)
			continue
		}

		b.clearDegraded()
		if !firstAttempt {
			b.reconnectCnt.Add(1)
			b.logger.Info("realtime event bus reconnected and resubscribed", slog.String("channel", b.channel))
		} else {
			b.logger.Info("realtime event bus subscribed", slog.String("channel", b.channel))
		}
		firstAttempt = false
		backoff = 250 * time.Millisecond

		ch := pubsub.Channel()
		alive := true
		for alive {
			select {
			case <-ctx.Done():
				_ = pubsub.Close()
				return
			case msg, ok := <-ch:
				if !ok {
					b.setDegraded(ErrBusUnavailable)
					alive = false
					break
				}
				var ev events.DomainEvent
				if err := json.Unmarshal([]byte(msg.Payload), &ev); err != nil {
					b.logger.Warn("failed to unmarshal pubsub realtime event", slog.String("error", err.Error()))
					continue
				}
				b.receivedCnt.Add(1)
				handler(ev)
			}
		}
		_ = pubsub.Close()
		if ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = minDuration(backoff*2, maxBackoff)
	}
}

// Close closes the underlying Redis client cleanly.
func (b *EventBus) Close() error {
	if b == nil || b.client == nil {
		return nil
	}
	return b.client.Close()
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
