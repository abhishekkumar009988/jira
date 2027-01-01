package observability

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// NewLogger creates a structured JSON slog logger.
func NewLogger(level string, service string, env string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	return slog.New(handler).With(
		slog.String("service", service),
		slog.String("env", env),
	)
}

// Metrics tracks lightweight in-process HTTP and cache counters exposed in Prometheus text format.
type Metrics struct {
	RequestsTotal   atomic.Int64
	ErrorsTotal     atomic.Int64
	CacheHits       atomic.Int64
	CacheMisses     atomic.Int64
	WSConnections   atomic.Int64
	OutboxPublished atomic.Int64
	OutboxFailed    atomic.Int64
	mu              sync.Mutex
	latencySumMs    float64
	latencyCount    int64
}

func NewMetrics() *Metrics {
	return &Metrics{}
}

func (m *Metrics) ObserveRequest(status int, d time.Duration) {
	m.RequestsTotal.Add(1)
	if status >= 500 {
		m.ErrorsTotal.Add(1)
	}
	m.mu.Lock()
	m.latencySumMs += float64(d.Microseconds()) / 1000.0
	m.latencyCount++
	m.mu.Unlock()
}

func (m *Metrics) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		sum := m.latencySumMs
		count := m.latencyCount
		m.mu.Unlock()

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w,
			"# HELP projectos_http_requests_total Total HTTP requests handled.\n"+
				"# TYPE projectos_http_requests_total counter\n"+
				"projectos_http_requests_total %d\n"+
				"# HELP projectos_http_errors_total Total HTTP 5xx responses.\n"+
				"# TYPE projectos_http_errors_total counter\n"+
				"projectos_http_errors_total %d\n"+
				"# HELP projectos_http_request_duration_ms_sum Sum of HTTP request durations in milliseconds.\n"+
				"# TYPE projectos_http_request_duration_ms_sum counter\n"+
				"projectos_http_request_duration_ms_sum %.3f\n"+
				"# HELP projectos_http_request_duration_ms_count Count of observed HTTP requests.\n"+
				"# TYPE projectos_http_request_duration_ms_count counter\n"+
				"projectos_http_request_duration_ms_count %d\n"+
				"# HELP projectos_cache_hits_total Redis cache hits.\n"+
				"# TYPE projectos_cache_hits_total counter\n"+
				"projectos_cache_hits_total %d\n"+
				"# HELP projectos_cache_misses_total Redis cache misses.\n"+
				"# TYPE projectos_cache_misses_total counter\n"+
				"projectos_cache_misses_total %d\n"+
				"# HELP projectos_ws_connections Active WebSocket connections.\n"+
				"# TYPE projectos_ws_connections gauge\n"+
				"projectos_ws_connections %d\n"+
				"# HELP projectos_outbox_published_total Outbox events published.\n"+
				"# TYPE projectos_outbox_published_total counter\n"+
				"projectos_outbox_published_total %d\n",
			m.RequestsTotal.Load(),
			m.ErrorsTotal.Load(),
			sum,
			count,
			m.CacheHits.Load(),
			m.CacheMisses.Load(),
			m.WSConnections.Load(),
			m.OutboxPublished.Load(),
		)
	}
}
