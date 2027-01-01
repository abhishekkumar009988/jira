package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/projectos/api/internal/events"
	"github.com/projectos/api/internal/observability"
)

type subscriber struct {
	orgID     string
	userID    string
	sessionID string
	roleKey   string
	send      chan []byte
	cancel    context.CancelFunc
}

// Hub manages tenant- and authorization-aware WebSocket connections with duplicate and stale-version guards.
type Hub struct {
	mu      sync.RWMutex
	orgs    map[string]map[*subscriber]struct{}
	logger  *slog.Logger
	metrics *observability.Metrics

	dedupMu     sync.Mutex
	seenIDs     map[string]struct{}
	seenOrder   []string
	maxSeen     int
	lastVersion map[string]int
}

func NewHub(logger *slog.Logger, metrics *observability.Metrics) *Hub {
	return &Hub{
		orgs:        make(map[string]map[*subscriber]struct{}),
		logger:      logger,
		metrics:     metrics,
		seenIDs:     make(map[string]struct{}, 256),
		seenOrder:   make([]string, 0, 256),
		maxSeen:     1024,
		lastVersion: make(map[string]int, 256),
	}
}

// acceptEvent enforces idempotent event delivery (by event ID) and rejects out-of-order stale versions.
func (h *Hub) acceptEvent(event events.DomainEvent) bool {
	h.dedupMu.Lock()
	defer h.dedupMu.Unlock()

	if event.ID != "" {
		if _, dup := h.seenIDs[event.ID]; dup {
			return false
		}
		if len(h.seenOrder) >= h.maxSeen {
			oldest := h.seenOrder[0]
			h.seenOrder = h.seenOrder[1:]
			delete(h.seenIDs, oldest)
		}
		h.seenIDs[event.ID] = struct{}{}
		h.seenOrder = append(h.seenOrder, event.ID)
	}

	if event.EntityType != "" && event.EntityID != "" && event.EntityVersion > 0 {
		vkey := event.OrganizationID + ":" + event.EntityType + ":" + event.EntityID
		if prev, ok := h.lastVersion[vkey]; ok && event.EntityVersion < prev {
			return false
		}
		h.lastVersion[vkey] = event.EntityVersion
	}
	return true
}

// Broadcast publishes a domain event ONLY to authorized sockets belonging to event.OrganizationID.
// Duplicate event IDs and out-of-order older entity versions are suppressed.
// Internal comments and private internal metadata are never delivered to client/guest connections.
// Cross-instance revocation control events immediately terminate matching active sockets.
func (h *Hub) Broadcast(event events.DomainEvent) {
	if !h.acceptEvent(event) {
		return
	}

	// Cross-instance session/user revocation propagation via Redis Pub/Sub.
	switch event.Type {
	case "session.revoked":
		if sid, ok := event.Payload["sessionId"].(string); ok && sid != "" {
			h.RevokeSession(sid)
		}
		return
	case "member.suspended", "member.offboarded", "member.removed":
		if uid, ok := event.Payload["userId"].(string); ok && uid != "" {
			h.RevokeUser(event.OrganizationID, uid)
		}
	}

	isInternalComment := false
	if event.Type == "comment.created" && event.Payload != nil {
		if internal, ok := event.Payload["isInternal"].(bool); ok && internal {
			isInternalComment = true
		}
	}

	data, err := json.Marshal(event)
	if err != nil {
		h.logger.Error("failed to marshal realtime event", slog.String("error", err.Error()))
		return
	}

	h.mu.RLock()
	subs := h.orgs[event.OrganizationID]
	for sub := range subs {
		if isInternalComment && (sub.roleKey == "client" || sub.roleKey == "guest") {
			continue
		}
		select {
		case sub.send <- data:
		default:
			// Slow consumer dropped rather than blocking publisher.
		}
	}
	h.mu.RUnlock()
}

// RevokeSession forcefully terminates all active WebSocket connections tied to a revoked session.
func (h *Hub) RevokeSession(sessionID string) {
	if sessionID == "" {
		return
	}
	h.mu.RLock()
	var cancels []context.CancelFunc
	for _, subs := range h.orgs {
		for sub := range subs {
			if sub.sessionID == sessionID && sub.cancel != nil {
				cancels = append(cancels, sub.cancel)
			}
		}
	}
	h.mu.RUnlock()
	for _, fn := range cancels {
		fn()
	}
}

// RevokeUser forcefully terminates all active WebSocket connections for a suspended/offboarded user in an org.
func (h *Hub) RevokeUser(orgID, userID string) {
	h.mu.RLock()
	var cancels []context.CancelFunc
	for sub := range h.orgs[orgID] {
		if sub.userID == userID && sub.cancel != nil {
			cancels = append(cancels, sub.cancel)
		}
	}
	h.mu.RUnlock()
	for _, fn := range cancels {
		fn()
	}
}

// ServeConn registers a WebSocket connection for orgID until context closes (kept for compatibility).
func (h *Hub) ServeConn(ctx context.Context, orgID string, conn *websocket.Conn) {
	h.ServeAuthConn(ctx, orgID, "", "", "developer", conn)
}

// ServeAuthConn registers an authorization-aware WebSocket connection.
func (h *Hub) ServeAuthConn(ctx context.Context, orgID, userID, sessionID, roleKey string, conn *websocket.Conn) {
	connCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sub := &subscriber{
		orgID:     orgID,
		userID:    userID,
		sessionID: sessionID,
		roleKey:   roleKey,
		send:      make(chan []byte, 32),
		cancel:    cancel,
	}
	h.mu.Lock()
	if h.orgs[orgID] == nil {
		h.orgs[orgID] = make(map[*subscriber]struct{})
	}
	h.orgs[orgID][sub] = struct{}{}
	if h.metrics != nil {
		h.metrics.WSConnections.Add(1)
	}
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		if subs, ok := h.orgs[orgID]; ok {
			delete(subs, sub)
			if len(subs) == 0 {
				delete(h.orgs, orgID)
			}
		}
		if h.metrics != nil {
			h.metrics.WSConnections.Add(-1)
		}
		h.mu.Unlock()
		_ = conn.Close(websocket.StatusNormalClosure, "closing")
	}()

	welcome, _ := json.Marshal(events.DomainEvent{
		Type:           "connection.established",
		OrganizationID: orgID,
		EntityType:     "session",
		EntityID:       orgID,
		Payload:        map[string]any{"status": "connected"},
		Timestamp:      time.Now().UTC(),
	})
	_ = conn.Write(connCtx, websocket.MessageText, welcome)

	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		for {
			if _, _, err := conn.Read(connCtx); err != nil {
				return
			}
		}
	}()

	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-connCtx.Done():
			return
		case <-readDone:
			return
		case msg := <-sub.send:
			wctx, wcancel := context.WithTimeout(connCtx, 5*time.Second)
			err := conn.Write(wctx, websocket.MessageText, msg)
			wcancel()
			if err != nil {
				return
			}
		case <-heartbeat.C:
			pctx, pcancel := context.WithTimeout(connCtx, 5*time.Second)
			err := conn.Ping(pctx)
			pcancel()
			if err != nil {
				return
			}
		}
	}
}
