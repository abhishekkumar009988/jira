package middleware

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/configuration"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/observability"
)

type ctxKey string

const RequestIDKey ctxKey = "request_id"

func RequestIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(RequestIDKey).(string); ok {
		return v
	}
	return "unknown"
}

// RequestID attaches a unique X-Request-Id header to every request/response.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.Header.Get("X-Request-Id"))
		if id == "" || len(id) > 80 {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), RequestIDKey, id)))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

// Hijack supports WebSocket upgrades cleanly.
func (sr *statusRecorder) Flush() {
	if f, ok := sr.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Hijack enables WebSocket upgrades through the logging middleware.
func (sr *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := sr.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("underlying ResponseWriter does not support hijacking")
	}
	return h.Hijack()
}

// StructuredLogger emits structured JSON request logs and updates metrics.
func StructuredLogger(logger *slog.Logger, metrics *observability.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			dur := time.Since(start)
			metrics.ObserveRequest(rec.status, dur)
			logger.Info("http_request",
				slog.String("requestId", RequestIDFromContext(r.Context())),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Float64("durationMs", float64(dur.Microseconds())/1000.0),
			)
		})
	}
}

// Recover catches panics and returns a safe JSON 500 without leaking stack traces.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					reqID := RequestIDFromContext(r.Context())
					logger.Error("panic_recovered",
						slog.String("requestId", reqID),
						slog.Any("panic", rec),
						slog.String("stack", string(debug.Stack())),
					)
					apperr.WriteError(w, apperr.Internal(nil), reqID)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// SecureHeaders applies baseline defensive HTTP security headers.
func SecureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		next.ServeHTTP(w, r)
	})
}

// CORS restricts browser origins strictly to ALLOWED_ORIGINS.
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowed[o] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && allowed[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, X-Request-Id, X-CSRF-Token, X-Dev-User-Id, X-Dev-Org-Id, Idempotency-Key")
				w.Header().Set("Access-Control-Expose-Headers", "X-Request-Id")
				w.Header().Set("Access-Control-Max-Age", "600")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// BodyLimit protects endpoints from oversized payloads.
func BodyLimit(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimiter provides lightweight fixed-window throttling keyed by IP or user/session.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	limit   int
	window  time.Duration
	keyFn   func(r *http.Request) string
	scope   string
}

type bucket struct {
	count   int
	resetAt time.Time
}

func clientIP(r *http.Request) string {
	if fwd := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); fwd != "" {
		if first, _, ok := strings.Cut(fwd, ","); ok {
			return strings.TrimSpace(first)
		}
		return fwd
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// NewRateLimiter creates a per-IP fixed-window limiter.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*bucket),
		limit:   limit,
		window:  window,
		keyFn:   clientIP,
		scope:   "ip",
	}
}

// NewScopedRateLimiter creates a fixed-window limiter using a custom key function (e.g., authenticated user/session).
func NewScopedRateLimiter(scope string, limit int, window time.Duration, keyFn func(r *http.Request) string) *RateLimiter {
	if keyFn == nil {
		keyFn = clientIP
	}
	return &RateLimiter{
		buckets: make(map[string]*bucket),
		limit:   limit,
		window:  window,
		keyFn:   keyFn,
		scope:   scope,
	}
}

// AuthOrSessionKey scopes ordinary business API traffic by session cookie / dev user so users sharing an office NAT IP get independent quotas.
func AuthOrSessionKey(r *http.Request) string {
	if c, err := r.Cookie("projectos_session"); err == nil && c.Value != "" {
		if len(c.Value) > 16 {
			return "sess:" + c.Value[:16]
		}
		return "sess:" + c.Value
	}
	if u := strings.TrimSpace(r.Header.Get("X-Dev-User-Id")); u != "" {
		return "dev:" + u
	}
	return "ip:" + clientIP(r)
}

func isAuthSensitivePath(p string) bool {
	prefixes := []string{
		"/api/v1/auth/login",
		"/api/v1/auth/register",
		"/api/v1/auth/forgot-password",
		"/api/v1/auth/reset-password",
		"/api/v1/auth/verify-email",
		"/api/v1/auth/resend-verification",
		"/api/v1/auth/mfa/verify",
		"/api/v1/auth/passkeys/login",
	}
	for _, pref := range prefixes {
		if strings.HasPrefix(p, pref) {
			return true
		}
	}
	return false
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health/live" || r.URL.Path == "/health/ready" || r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		key := rl.keyFn(r)
		now := time.Now()
		rl.mu.Lock()
		b, ok := rl.buckets[key]
		if !ok || now.After(b.resetAt) {
			b = &bucket{count: 0, resetAt: now.Add(rl.window)}
			rl.buckets[key] = b
		}
		b.count++
		over := b.count > rl.limit
		remaining := rl.limit - b.count
		if remaining < 0 {
			remaining = 0
		}
		retryAfter := int(time.Until(b.resetAt).Seconds()) + 1
		if retryAfter < 1 {
			retryAfter = 1
		}
		rl.mu.Unlock()
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(rl.limit))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		if over {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			apperr.WriteError(w, &apperr.AppError{
				HTTPStatus: http.StatusTooManyRequests,
				Code:       "RATE_LIMITED",
				Message:    fmt.Sprintf("Too many requests (%s limit). Please retry in %d second(s).", rl.scope, retryAfter),
			}, RequestIDFromContext(r.Context()))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// DualRateLimit enforces a strict per-IP limit on authentication endpoints,
// an independent per-user/session limit on authenticated business APIs (safe behind shared office NAT),
// and a high per-IP safety ceiling against abusive flooding.
func DualRateLimit(authPerIP, apiPerUser, ipCeiling int, window time.Duration) func(http.Handler) http.Handler {
	authRL := NewScopedRateLimiter("auth", authPerIP, window, clientIP)
	apiRL := NewScopedRateLimiter("api", apiPerUser, window, AuthOrSessionKey)
	ceilingRL := NewScopedRateLimiter("ip_ceiling", ipCeiling, window, clientIP)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/health/live" || r.URL.Path == "/health/ready" || r.URL.Path == "/metrics" {
				next.ServeHTTP(w, r)
				return
			}
			if isAuthSensitivePath(r.URL.Path) {
				authRL.Middleware(next).ServeHTTP(w, r)
				return
			}
			// Long-lived WebSocket upgrades are protected by the global IP ceiling and auth middleware,
			// so rapid REST refreshes don't block legitimate realtime reconnects.
			if r.URL.Path == "/api/v1/realtime" {
				ceilingRL.Middleware(next).ServeHTTP(w, r)
				return
			}
			ceilingRL.Middleware(apiRL.Middleware(next)).ServeHTTP(w, r)
		})
	}
}

// DevIdentity hydrates the caller Actor ONLY in development/testing mode.
// Outside dev/test it fails closed with 401 UNAUTHORIZED (real auth lands in Phase 3).
func DevIdentity(cfg *configuration.Config, pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := RequestIDFromContext(r.Context())
			if !cfg.IsDevOrTest() {
				apperr.WriteError(w, apperr.Unauthorized("Authentication is required. Development identity access is disabled outside development/testing."), reqID)
				return
			}

			orgID := cfg.DevDefaultOrgID
			userID := cfg.DevDefaultUserID
			if cfg.EnableDevIdentityHeader {
				if hOrg := strings.TrimSpace(r.Header.Get("X-Dev-Org-Id")); hOrg != "" {
					orgID = hOrg
				}
				if hUser := strings.TrimSpace(r.Header.Get("X-Dev-User-Id")); hUser != "" {
					userID = hUser
				}
			}

			if _, err := uuid.Parse(orgID); err != nil {
				apperr.WriteError(w, apperr.BadRequest("Invalid X-Dev-Org-Id UUID."), reqID)
				return
			}
			if _, err := uuid.Parse(userID); err != nil {
				apperr.WriteError(w, apperr.BadRequest("Invalid X-Dev-User-Id UUID."), reqID)
				return
			}

			var membershipID, roleKey, roleName string
			err := pool.QueryRow(r.Context(), `
				SELECT m.id, r.key, r.name
				FROM memberships m
				INNER JOIN roles r ON r.id = m.role_id
				WHERE m.organization_id = $1
				  AND m.user_id = $2
				  AND m.deleted_at IS NULL
				  AND m.status = 'active'
			`, orgID, userID).Scan(&membershipID, &roleKey, &roleName)
			if err != nil {
				apperr.WriteError(w, apperr.Forbidden("Development user does not have an active membership in the requested organization."), reqID)
				return
			}

			actor := authorization.Actor{
				UserID:       userID,
				OrgID:        orgID,
				MembershipID: membershipID,
				RoleKey:      roleKey,
				RoleName:     roleName,
				Capabilities: authorization.CapabilitiesForRole(roleKey),
				DevMode:      true,
			}
			next.ServeHTTP(w, r.WithContext(authorization.WithActor(r.Context(), actor)))
		})
	}
}
